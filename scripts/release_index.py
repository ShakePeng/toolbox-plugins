"""把候选条目合并进正式商店索引 store/index.json。"""
import json
import sys
from pathlib import Path

from changelog import archive
from plugin_details import generate
from package_plugin import TAG, catalog_entries, merge


def entry_for(candidate, tag):
    match = TAG.fullmatch(tag)
    if not match:
        raise ValueError("Tag 必须为 插件ID/v主版本.次版本.修订号")
    plugin, version = match.groups()
    catalog = json.loads(Path(candidate).read_text())
    entries = [p for p in catalog_entries(catalog) if p["id"] == plugin]
    if len(entries) != 1 or entries[0]["version"] != version:
        raise ValueError("候选索引与 Tag 不匹配")
    return entries[0]


def published(candidate, repo_index, tag):
    entry = entry_for(candidate, tag)
    index = json.loads(Path(repo_index).read_text())
    return any(p["id"] == entry["id"] and p == entry for p in catalog_entries(index))


def update(candidate, repo_index, tag):
    entry = entry_for(candidate, tag)
    index = json.loads(Path(repo_index).read_text())
    data = merge(index, entry)
    # 旧宿主遇到未知权限会拒绝整份索引，正式发布时只向它展示兼容条目。
    legacy = {"clipboard", "files", "network", "screen", "openExternal", "accessibility"}
    plugins = data["plugins"]
    data = {"plugins": []}
    for plugin in plugins:
        key = "plugins" if legacy.issuperset(plugin.get("permissions", [])) else "extendedPlugins"
        data.setdefault(key, []).append(plugin)
    # 单独演练合并到临时 index.json 时不改动仓库日志。
    if "releaseNotes" in entry and Path(repo_index).parts[-2:] == ("store", "index.json"):
        archive(Path(repo_index).parent.parent, entry)
        generate(Path(repo_index).parent.parent, entry)
    Path(repo_index).write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")
    return data


if __name__ == "__main__":
    args = sys.argv[1:]
    check = bool(args and args[0] == "--published")
    if check:
        args = args[1:]
    if len(args) != 3:
        print("用法：release_index.py [--published] <候选索引> <store/index.json> <tag>", file=sys.stderr)
        sys.exit(2)
    if check:
        sys.exit(0 if published(*args) else 1)
    update(*args)
