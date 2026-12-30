"""从插件说明和已归档版本生成商店详情，未发布记录不进入版本列表。"""
import json
from pathlib import Path
import re

from changelog import sections


def generate(repo, entry):
    plugin = entry["id"]
    root = repo / "plugins" / plugin
    readme = root / "README.md"
    description = entry.get("description") or entry.get("name", plugin)
    features, usage = [], ""
    if readme.exists():
        intro, _, rest = readme.read_text(encoding="utf-8").partition("## 主要功能")
        description = intro.partition("\n")[2].strip() or description
        items, _, usage = rest.partition("## 使用方式")
        features = [line[2:].strip() for line in items.splitlines() if line.startswith("- ")]
    log = root / "CHANGELOG.md"
    notes = sections(log)
    dates = dict(re.findall(r"^## +\[([0-9.]+)\] - ([0-9-]+)", log.read_text(encoding="utf-8"), re.M))
    versions = [{"version": v, "date": dates.get(v, ""), "releaseNotes": body}
                for v, body in notes.items() if v != "Unreleased"]
    data = {"id": plugin, "description": description, "features": features,
            "usage": usage.strip(), "versions": versions}
    out = repo / "store" / "details" / (plugin + ".json")
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    from package_plugin import catalog_entries
    repo = Path(__file__).resolve().parents[1]
    for item in catalog_entries(json.loads((repo / "store/index.json").read_text(encoding="utf-8"))):
        generate(repo, item)
