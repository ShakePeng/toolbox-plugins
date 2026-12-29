"""按插件版本提取发布说明，正式合并索引时归档对应的未发布记录。"""
from datetime import datetime, timedelta, timezone
from pathlib import Path
import re


def sections(path):
    text = path.read_text(encoding="utf-8")
    parts = re.split(r"^## +", text, flags=re.MULTILINE)
    if len(parts) < 2 or parts[1].split("\n", 1)[0].strip() != "[Unreleased]":
        raise ValueError(f"{path} 缺少首个 ## [Unreleased] 小节")
    result = {}
    for part in parts[1:]:
        heading, _, body = part.partition("\n")
        match = re.fullmatch(r"\[(Unreleased|\d+\.\d+\.\d+)\](?: - \d{4}-\d{2}-\d{2})?", heading.strip())
        if not match or match[1] in result:
            raise ValueError(f"{path} 版本标题无效或重复：{heading}")
        result[match[1]] = body.strip()
    return result


def release_notes(root, version):
    path = root / "CHANGELOG.md"
    changes = sections(path)
    notes = changes.get(version, changes["Unreleased"])
    if not notes or not re.search(r"^(?:- |\* )\S", notes, re.MULTILINE):
        raise ValueError(f"{path} 缺少 {version} 的更新条目")
    return notes


def archive(repo, entry):
    version = entry["version"]
    path = repo / "plugins" / entry["id"] / "CHANGELOG.md"
    changes = sections(path)
    notes = entry["releaseNotes"]
    if changes.get(version, changes["Unreleased"]) != notes:
        raise ValueError(f"{path} 与候选包的更新说明不一致，请核对后再归档")
    if version in changes:
        return
    # 按北京时间归档，保留旧版本正文及日期，重试时不重复插入。
    today = datetime.now(timezone(timedelta(hours=8))).date()
    text = path.read_text(encoding="utf-8")
    history = re.split(r"^## +", text, maxsplit=2, flags=re.MULTILINE)
    archived = f"{history[0]}## [Unreleased]\n\n## [{version}] - {today}\n\n{notes}\n"
    if len(history) == 3:
        archived += "\n## " + history[2]
    path.write_text(archived, encoding="utf-8")
