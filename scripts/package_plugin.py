"""为指定插件打包。构建产物和候选索引独立于已发布索引。"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
from zipfile import ZipFile, ZIP_DEFLATED

try:
    from changelog import release_notes
    from check_permissions import check as check_permissions
except ImportError:
    from .changelog import release_notes
    from .check_permissions import check as check_permissions

TAG = re.compile(r"([a-z][a-z0-9-]{0,63})/v((?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))")
PLATFORMS = ("darwin-arm64", "windows-amd64")


def load(tag):
    match = TAG.fullmatch(tag)
    if not match:
        raise ValueError("Tag 必须为 插件ID/v主版本.次版本.修订号")
    plugin, version = match.groups()
    root = Path("plugins") / plugin
    manifest = json.loads((root / "manifest.json").read_text())
    categories = Path(__file__).resolve().parents[1] / "sdk" / "categories.json"
    if "category" in manifest and manifest["category"] not in [
        c["id"] for c in json.loads(categories.read_text(encoding="utf-8"))
    ]:
        raise ValueError("插件分类无效，请使用 SDK 预定义分类")
    check_permissions(manifest, root)
    if manifest.get("type") in ("search", "project"):
        if manifest["id"] != plugin or manifest["version"] != version:
            raise ValueError("Tag 与配置插件不匹配")
        return root, None, manifest
    config = json.loads((root / "mygo.json").read_text())
    if manifest["id"] != plugin or config["version"] != version:
        raise ValueError("Tag 和插件 ID 或版本不一致")
    name = config["name"]
    if not re.fullmatch(r"[a-zA-Z0-9 -]+", name):
        raise ValueError("不支持的构建名")
    return root, name, {**manifest, "version": version}


def catalog_entries(index):
    return index["plugins"] + index.get("extendedPlugins", [])


def merge(index, entry):
    items = {item["id"]: item for item in catalog_entries(index)}
    old = items.get(entry["id"])
    if old:
        current = tuple(map(int, old["version"].split(".")))
        incoming = tuple(map(int, entry["version"].split(".")))
        if incoming < current or (incoming == current and old != entry):
            raise ValueError("禁止降级或覆盖已发布的同版本产物")
    items[entry["id"]] = entry
    return {"plugins": [items[key] for key in sorted(items)]}


def package(tag, output):
    root, name, entry = load(tag)
    entry["releaseNotes"] = release_notes(root, entry["version"])
    entry["assets"] = {}
    output.mkdir(parents=True, exist_ok=True)
    (output / "release-notes.md").write_text(entry["releaseNotes"] + "\n", encoding="utf-8")
    for platform in PLATFORMS:
        if name is None:
            base = root
            binary = "manifest.json"
            files = [root / binary]
        else:
            base = root / "build" / platform
            binary = name + ".exe"
            if platform == "darwin-arm64":
                binary = f"{name}.app/Contents/MacOS/{name}"
            if not (base / binary).is_file():
                raise FileNotFoundError(binary)
            files = sorted((base / (name + ".app")).rglob("*")) if platform == "darwin-arm64" else [base / binary]
        archive = output / f"{entry['id']}-{entry['version']}-{platform}.zip"
        with ZipFile(archive, "w", ZIP_DEFLATED) as z:
            for file in files:
                if file.is_symlink():
                    raise ValueError("插件包不接受符号链接")
                if file.is_file():
                    z.write(file, file.relative_to(base))
        entry["assets"][platform] = {
            "entry": binary, "size": archive.stat().st_size,
            "sha256": hashlib.sha256(archive.read_bytes()).hexdigest(),
            "url": f"https://github.com/ShakePeng/toolbox-plugins/releases/download/{tag}/{archive.name}",
        }
    index = json.loads(Path("store/index.json").read_text())
    data = merge(index, entry)
    (output / "index.json").write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("tag")
    parser.add_argument("--sign", default="-", help="macOS 本地签名身份，默认临时签名")
    args = parser.parse_args()
    directory, name, metadata = load(args.tag)
    for command in () if name is None else (["go", "test", "./..."], ["go", "tool", "mygo", "vet", "."],
                    ["go", "tool", "mygo", "build", "-platform", "darwin/arm64,windows/amd64",
                     "-sign", args.sign, "-skip-installer"]):
        subprocess.run(command, cwd=directory, check=True)
    target = Path(".dev/packages") / args.tag
    package(args.tag, target)
    print(f"候选产物位于 {target}")
