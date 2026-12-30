import os
from contextlib import contextmanager
import shutil
import tempfile
import unittest
from pathlib import Path
from zipfile import ZipFile
import json
import hashlib
from package_plugin import load, merge, package, PLATFORMS


# macOS 自带的 Python 3.9 没有 contextlib.chdir。
@contextmanager
def chdir(path):
    previous = Path.cwd()
    os.chdir(path)
    try:
        yield
    finally:
        os.chdir(previous)


class PackageTest(unittest.TestCase):
    def test_invalid_tag(self):
        for value in ("../v1.0.0", "file-diff/v1.0", "example/v01.0.0", "example/v1"):
            with self.assertRaises(ValueError):
                load(value)

    def test_merge(self):
        old = {"id": "a", "version": "1.2.0"}
        other = {"id": "b", "version": "1.0.0"}
        index = {"plugins": [other, old]}
        latest = dict(old, version="1.10.0")
        self.assertEqual(merge(index, latest)["plugins"], [latest, other])
        for value in (dict(old, version="1.1.0"), dict(old, name="覆盖")):
            with self.assertRaises(ValueError):
                merge(index, value)

    def test_packaging(self):
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            root = Path("plugins/demo")
            root.mkdir(parents=True)
            (root / "manifest.json").write_text('{"id":"demo"}')
            (root / "mygo.json").write_text('{"name":"Demo","version":"1.0.0"}')
            Path("store").mkdir()
            Path("store/index.json").write_text('{"plugins":[]}')
            for platform, name in zip(PLATFORMS, ("Demo.app/Contents/MacOS/Demo", "Demo.exe")):
                exe = root / "build" / platform / name
                exe.parent.mkdir(parents=True)
                exe.write_text("sample")
            log = root / "CHANGELOG.md"
            log.write_text("# 更新日志\n\n## [Unreleased]\n")
            with self.assertRaisesRegex(ValueError, "缺少 1.0.0"):
                package("demo/v1.0.0", Path("out"))
            log.write_text("## [Unreleased]\n\n- 新增功能\n\n## [0.9.0] - 2026-01-01\n\n- 旧功能\n")
            package("demo/v1.0.0", Path("out"))
            entry = json.loads(Path("out/index.json").read_text())["plugins"][0]
            self.assertEqual(entry["releaseNotes"], "- 新增功能")
            self.assertEqual(Path("out/release-notes.md").read_text().strip(), entry["releaseNotes"])
            self.assertNotIn("[1.0.0]", log.read_text())
            for asset in entry["assets"].values():
                archive = Path("out") / Path(asset["url"]).name
                self.assertEqual(asset["sha256"], hashlib.sha256(archive.read_bytes()).hexdigest())
                with ZipFile(archive) as z:
                    self.assertEqual(z.read(asset["entry"]), b"sample")

    def test_config_plugins(self):
        for plugin in ("web-search", "vscode", "trae", "fork"):
            source = Path("plugins", plugin, "manifest.json").resolve()
            with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
                # 使用独立索引，避免与已发布版本冲突。
                root = Path("plugins", plugin)
                root.mkdir(parents=True)
                shutil.copyfile(source, root / "manifest.json")
                version = json.loads(source.read_text())["version"]
                (root / "CHANGELOG.md").write_text(f"## [Unreleased]\n\n- 下一版\n\n## [{version}] - 2026-01-01\n\n- 当前版本\n")
                Path("store").mkdir()
                Path("store/index.json").write_text('{"plugins":[]}')
                package(f"{plugin}/v{version}", Path(tmp))
                entry = json.loads(Path("index.json").read_text())["plugins"][0]
                self.assertEqual(entry["releaseNotes"], "- 当前版本")
                self.assertEqual(entry["category"], "search" if plugin == "web-search" else "productivity")
                for platform in PLATFORMS:
                    with ZipFile(Path(tmp) / f"{plugin}-{version}-{platform}.zip") as z:
                        self.assertEqual(z.namelist(), ["manifest.json"])
                        self.assertEqual(json.loads(z.read("manifest.json"))["id"], plugin)

    def test_invalid_category(self):
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            root = Path("plugins/demo")
            root.mkdir(parents=True)
            for category in ("custom", ["ai", "image"], "", None):
                (root / "manifest.json").write_text(json.dumps({"category": category}))
                with self.assertRaisesRegex(ValueError, "插件分类无效"):
                    load("demo/v1.0.0")

    def test_permissions(self):
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            root = Path("plugins/demo")
            root.mkdir(parents=True)
            (root / "main.go").write_text('package main\n\nimport _ "net/http"\n')
            (root / "mygo.json").write_text('{"name":"Demo","version":"1.0.0"}')
            (root / "manifest.json").write_text('{"id":"demo","permissions":["network"]}')
            self.assertEqual(load("demo/v1.0.0")[0], root)
            (root / "manifest.json").write_text('{"id":"demo","permissions":["files"]}')
            with self.assertRaisesRegex(ValueError, "未声明的权限"):
                load("demo/v1.0.0")
            (root / "manifest.json").write_text('{"id":"demo","permissions":["network","microphone","shell"]}')
            self.assertEqual(load("demo/v1.0.0")[0], root)
            for bad in ('["unknownPermission"]', '["files","files"]', '"files"'):
                (root / "manifest.json").write_text(f'{{"id":"demo","permissions":{bad}}}')
                with self.assertRaisesRegex(ValueError, "权限声明无效"):
                    load("demo/v1.0.0")


class ReleaseIndexTest(unittest.TestCase):
    def _candidate(self, tmp, version="1.0.0"):
        path = Path(tmp) / f"candidate-{version}.json"
        entry = {"id": "demo", "name": "示例", "keyword": "demo", "apiVersion": 1, "version": version,
                 "assets": {}}
        path.write_text(json.dumps({"plugins": [entry]}))
        return path

    def test_update(self):
        from release_index import published, update
        with tempfile.TemporaryDirectory() as tmp:
            index = Path(tmp) / "index.json"
            index.write_text(json.dumps({"plugins": [{"id": "other", "version": "0.1.0"}]}))
            candidate = self._candidate(tmp)
            data = update(candidate, index, "demo/v1.0.0")
            self.assertEqual([p["id"] for p in data["plugins"]], ["demo", "other"])
            self.assertEqual(json.loads(index.read_text()), data)
            # 幂等：重复合并同一条目结果不变。
            self.assertEqual(update(candidate, index, "demo/v1.0.0"), data)
            with self.assertRaisesRegex(ValueError, "禁止降级"):
                update(self._candidate(tmp, "0.9.0"), index, "demo/v0.9.0")
            with self.assertRaisesRegex(ValueError, "不匹配"):
                update(candidate, index, "demo/v2.0.0")
            self.assertTrue(published(candidate, index, "demo/v1.0.0"))

    def test_extended_permissions(self):
        from release_index import published, update
        with tempfile.TemporaryDirectory() as tmp:
            index = Path(tmp) / "index.json"
            index.write_text('{"plugins":[{"id":"other","version":"1.0.0"}]}')
            candidate = self._candidate(tmp)
            data = json.loads(candidate.read_text())
            data["plugins"][0]["permissions"] = ["files", "microphone"]
            candidate.write_text(json.dumps(data))
            result = update(candidate, index, "demo/v1.0.0")
            self.assertEqual([p["id"] for p in result["plugins"]], ["other"])
            self.assertEqual(result["extendedPlugins"], data["plugins"])
            self.assertTrue(published(candidate, index, "demo/v1.0.0"))
            result = update(self._candidate(tmp, "1.1.0"), index, "demo/v1.1.0")
            self.assertNotIn("extendedPlugins", result)

    def test_archive(self):
        from release_index import update
        with tempfile.TemporaryDirectory() as tmp:
            index = Path(tmp) / "store/index.json"
            index.parent.mkdir()
            index.write_text('{"plugins":[]}')
            log = Path(tmp) / "plugins/demo/CHANGELOG.md"
            log.parent.mkdir(parents=True)
            candidate = self._candidate(tmp)
            data = json.loads(candidate.read_text())
            data["plugins"][0]["releaseNotes"] = "- 更新"
            candidate.write_text(json.dumps(data))
            log.write_text("## [Unreleased]\n\n- 不同的修改\n")
            with self.assertRaisesRegex(ValueError, "不一致"):
                update(candidate, index, "demo/v1.0.0")
            self.assertEqual(json.loads(index.read_text()), {"plugins": []})
            old = "## [0.9.0] - 2026-01-01\n\n- 旧功能\n"
            log.write_text("# 更新日志\n\n## [Unreleased]\n\n- 更新\n\n" + old)
            update(candidate, index, "demo/v1.0.0")
            detail = json.loads((index.parent / "details/demo.json").read_text())
            self.assertEqual([v["version"] for v in detail["versions"]], ["1.0.0", "0.9.0"])
            self.assertEqual(detail["versions"][1]["date"], "2026-01-01")
            saved = log.read_text()
            self.assertIn("## [Unreleased]\n\n## [1.0.0] - ", saved)
            self.assertTrue(saved.endswith(old))
            update(candidate, index, "demo/v1.0.0")
            self.assertEqual(log.read_text(), saved)
