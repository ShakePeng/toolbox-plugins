"""检查原生插件源码用到的系统能力是否已在 manifest.json 中声明。

宿主没有系统级沙箱，这里只覆盖插件常用的 MyGo 与系统接口，打包时拦截
“用了却没声明”的情况；绕过接口直接调用系统 API 的用法仍需发布前人工审核。
"""
import json
import re
from pathlib import Path

PERMISSIONS = {p["id"] for p in json.loads(
    (Path(__file__).resolve().parents[1] / "sdk/permissions.json").read_text(encoding="utf-8")
)}

USAGE = {
    "clipboard": r"mygo\.Clipboard\.",
    "files": r"mygo\.Dialog\.(?:Open|Save)\(|\.DroppedFiles\(|os\.UserHomeDir\(",
    "network": r'"net/http"|netproxy\.',
    "screen": r"\.CapturePage\(|CG(?:Window|Preflight|Display)|screencapture",
    "openExternal": r"mygo\.Shell\.(?:OpenExternal|OpenPath)",
    "accessibility": r"AXUIElement|AXIsProcessTrusted",
}


def used(root: Path) -> set[str]:
    source = "\n".join(
        path.read_text(encoding="utf-8")
        for path in sorted(root.rglob("*.go"))
        if not path.name.endswith("_test.go") and "build" not in path.parts
    )
    return {name for name, pattern in USAGE.items() if re.search(pattern, source)}


def check(manifest: dict, root: Path) -> None:
    declared = manifest.get("permissions", [])
    if not isinstance(declared, list) or any(not isinstance(p, str) or p not in PERMISSIONS for p in declared) or len(set(declared)) != len(declared):
        raise ValueError("插件权限声明无效")
    if manifest.get("type") in ("search", "project") and declared:
        raise ValueError("配置插件不能声明权限")
    missing = used(root) - set(declared)
    if missing:
        raise ValueError("存在未声明的权限：" + "、".join(sorted(missing)))
