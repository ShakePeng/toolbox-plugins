import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import release


@patch("builtins.print", new=lambda *args, **kwargs: None)
class ReleaseTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.cache = self.root / "cache"
        cache = patch.object(release, "CACHE", self.cache)
        cache.start()
        self.addCleanup(cache.stop)
        self.tags = ["fork/v1.0.0", "trae/v1.0.0"]
        for tag in self.tags:
            directory = self.cache / tag
            directory.mkdir(parents=True)
            (directory / "release-notes.md").write_text("- 更新\n")
            (directory / "commit").write_text("abc")
            assets = {}
            for platform in release.PLATFORMS:
                name = platform + ".zip"
                (directory / name).write_bytes(b"zip")
                assets[platform] = {"url": name, "size": 3, "sha256": hashlib.sha256(b"zip").hexdigest()}
            entry = {"id": tag.split("/")[0], "version": "1.0.0", "assets": assets, "releaseNotes": "- 更新"}
            log = self.root / "plugins" / entry["id"] / "CHANGELOG.md"
            log.parent.mkdir(parents=True)
            log.write_text("## [Unreleased]\n\n- 更新\n")
            (directory / "index.json").write_text(json.dumps({"plugins": [entry]}))

    @patch("release.gh")
    @patch("release.release_info")
    @patch("release.run", return_value="abc refs/tags/fork/v1.0.0")
    def test_resume(self, run, info, gh):
        tag = self.tags[0]
        target = release.prepare(self.root, tag, "abc", True, False)
        assets = [{"name": p + ".zip", "size": 3, "digest": "sha256:" + hashlib.sha256(b"zip").hexdigest()}
                  for p in release.PLATFORMS]
        info.return_value = {"isDraft": True, "assets": assets[:1]}
        release.publish(tag, target, "abc", True)
        self.assertEqual([c.args[0] for c in gh.call_args_list], ["upload", "edit"])
        self.assertEqual(gh.call_args_list[0].args[2].name, "windows-amd64.zip")
        gh.reset_mock()
        info.return_value = {"isDraft": False, "assets": assets}
        release.publish(tag, target, "abc", True)
        gh.assert_not_called()
        assets[0]["digest"] = "sha256:bad"
        with self.assertRaisesRegex(ValueError, "校验失败"):
            release.publish(tag, target, "abc", True)
        gh.assert_not_called()

    @patch("release.gh")
    @patch("release.release_info", return_value=None)
    @patch("release.run", return_value="")
    def test_first_upload_interrupted(self, run, info, gh):
        tag = self.tags[0]
        gh.side_effect = ["", "", RuntimeError("网络中断")]
        with self.assertRaisesRegex(RuntimeError, "网络中断"):
            release.publish(tag, self.cache / tag, "abc", False)
        run.assert_called_with("git", "push", "origin", "abc:refs/tags/" + tag)
        self.assertEqual([c.args[0] for c in gh.call_args_list], ["create", "upload", "upload"])
        self.assertIn("--draft", gh.call_args_list[0].args)
        self.assertEqual(gh.call_args_list[0].args[-2:], ("--notes-file", self.cache / tag / "release-notes.md"))

    def test_bad_cache(self):
        tag = self.tags[0]
        with self.assertRaisesRegex(ValueError, "原提交"):
            release.prepare(self.root, tag, "other", True, False)
        notes = self.cache / tag / "release-notes.md"
        notes.write_text("- 另一份说明")
        with self.assertRaisesRegex(ValueError, "发布说明"):
            release.prepare(self.root, tag, "abc", True, False)
        notes.write_text("- 更新\n")
        (self.cache / tag / "darwin-arm64.zip").write_bytes(b"bad")
        with self.assertRaisesRegex(ValueError, "校验失败"):
            release.prepare(self.root, tag, "abc", True, False)

    @patch("release.time.sleep")
    @patch("release.run")
    def test_batch_retry(self, run, sleep):
        index = self.root / release.INDEX
        index.parent.mkdir()
        index.write_text('{"plugins":[]}')
        pushes = []

        def git(_, command, *args, **kwargs):
            if command == "push":
                pushes.append(release.read(index))
                if len(pushes) == 1:
                    index.write_text('{"plugins":[{"id":"other","version":"1.0.0"}]}')
                    raise subprocess.CalledProcessError(1, "push")
            return "changed"

        run.side_effect = git
        release.push_index(self.root, self.tags)
        self.assertEqual(len(pushes), 2)
        self.assertEqual([p["id"] for p in pushes[1]["plugins"]], ["fork", "other", "trae"])

    def test_selection(self):
        with patch.object(Path, "glob", return_value=[Path("plugins/example/manifest.json")]):
            self.assertEqual(release.select([]), [])
        self.assertEqual(len(release.select(["fork", "fork", "trae"], preview=True)), 2)
