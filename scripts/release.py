"""从本地 Mac 批量发布插件，按文件恢复中断的上传。"""
import argparse
import fcntl
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import time

from package_plugin import TAG, PLATFORMS, catalog_entries, load
from release_index import entry_for, update

REPO = "ShakePeng/toolbox-plugins"
INDEX = Path("store/index.json")
CACHE = Path(".dev/releases")


def run(*args, cwd=None):
    return subprocess.check_output(args, cwd=cwd, text=True).strip()


def read(path):
    return json.loads(path.read_text())


def select(names, preview=False):
    versions = {p["id"]: p["version"] for p in catalog_entries(read(INDEX))}
    tags = []
    for name in dict.fromkeys(names or sorted(p.parent.name for p in Path("plugins").glob("*/manifest.json"))):
        if not names and name == "example":
            continue
        if not TAG.fullmatch(name + "/v0.0.0"):
            raise ValueError(f"插件 ID 无效：{name}")
        root = Path("plugins") / name
        manifest = read(root / "manifest.json")
        config = manifest if manifest.get("type") in ("project", "search") else read(root / "mygo.json")
        tag = f"{name}/v{config['version']}"
        if versions.get(name) == config["version"] and not (preview and names):
            print(f"{tag} 已在商店索引中，跳过")
            continue
        load(tag)
        tags.append(tag)
    return tags


def prepare(work, tag, commit, resume, preview):
    target = CACHE / tag
    marker = target / "commit"
    if not preview and marker.exists():
        if not resume or marker.read_text() != commit:
            raise ValueError(f"{tag} 已有缓存，请在原提交运行 --resume")
    else:
        if resume and run("git", "ls-remote", "origin", "refs/tags/" + tag):
            raise ValueError(f"{tag} 已有远端 Tag，缺少原始发布缓存，无法续传")
        print(f"构建 {tag}", flush=True)
        subprocess.run([sys.executable, "-B", "scripts/package_plugin.py", tag], cwd=work, check=True)
        source = work / ".dev/packages" / tag
        if preview:
            return source
        target.mkdir(parents=True, exist_ok=True)
        shutil.copytree(source, target, dirs_exist_ok=True)
        marker.write_text(commit)
    entry = entry_for(target / "index.json", tag)
    if "releaseNotes" in entry and (target / "release-notes.md").read_text(encoding="utf-8").strip() != entry["releaseNotes"]:
        raise ValueError(f"{tag} 发布说明与候选索引不一致")
    for platform in PLATFORMS:
        asset = entry["assets"][platform]
        archive = target / Path(asset["url"]).name
        if hashlib.sha256(archive.read_bytes()).hexdigest() != asset["sha256"]:
            raise ValueError(f"{archive} 校验失败，停止发布")
    return target


def gh(*args):
    return run("gh", "release", *args, "--repo", REPO)


def release_info(tag):
    result = subprocess.run(["gh", "release", "view", tag, "--repo", REPO,
                             "--json", "isDraft,assets"], text=True, capture_output=True)
    if result.returncode:
        if result.stderr.strip().lower() == "release not found":
            return None
        raise RuntimeError(f"{tag} 查询失败：{result.stderr.strip()}")
    return json.loads(result.stdout)


def publish(tag, target, commit, resume):
    ref = "refs/tags/" + tag
    remote = run("git", "ls-remote", "origin", ref)
    if remote:
        if not resume or remote.split()[0] != commit:
            raise ValueError(f"{tag} 已存在，请核对提交和续传状态")
    else:
        run("git", "push", "origin", f"{commit}:{ref}")
    info = release_info(tag)
    if info is None:
        gh("create", tag, "--verify-tag", "--draft", "--latest=false",
           "--title", tag, "--notes-file", target / "release-notes.md")
        info = {"isDraft": True, "assets": []}
    elif not resume:
        raise ValueError(f"{tag} 已有 Release，停止发布")

    assets = entry_for(target / "index.json", tag)["assets"]
    for asset in assets.values():
        name = Path(asset["url"]).name
        existing = next((a for a in info["assets"] if a["name"] == name), None)
        if existing is None and info["isDraft"]:
            gh("upload", tag, target / name)
            continue
        if not existing or existing["size"] != asset["size"]:
            raise ValueError(f"{tag} 远端文件缺失或大小不一致：{name}")
        digest = existing.get("digest")
        if not digest:
            with tempfile.TemporaryDirectory() as tmp:
                gh("download", tag, "--pattern", name, "--dir", tmp)
                digest = "sha256:" + hashlib.sha256((Path(tmp) / name).read_bytes()).hexdigest()
        if digest != "sha256:" + asset["sha256"]:
            raise ValueError(f"{tag} 远端文件校验失败：{name}")
    if info["isDraft"]:
        gh("edit", tag, "--draft=false", "--latest=false")
    print(f"{tag} 上传完成")


def push_index(work, tags):
    # 仅在临时克隆中合并，发生并发推送时基于最新 main 重做整批合并。
    paths = [INDEX, *(Path("plugins") / tag.split("/")[0] / "CHANGELOG.md" for tag in tags)]
    paths.extend(Path("store/details") / (tag.split("/")[0] + ".json") for tag in tags)
    for attempt in range(5):
        run("git", "fetch", "--no-tags", "origin", "main", cwd=work)
        run("git", "checkout", "--detach", "FETCH_HEAD", cwd=work)
        for tag in tags:
            update(CACHE / tag / "index.json", work / INDEX, tag)
        run("git", "add", "--", *paths, cwd=work)
        if not run("git", "diff", "--cached", "--", *paths, cwd=work):
            return
        run("git", "commit", "-m", "chore: 发布插件 " + "、".join(tags), "--", *paths, cwd=work)
        try:
            run("git", "push", "origin", "HEAD:main", cwd=work)
            return
        except subprocess.CalledProcessError:
            if attempt == 4:
                raise
            time.sleep(attempt + 1)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("plugins", nargs="*", help="一个或多个插件 ID")
    parser.add_argument("--all", action="store_true", help="所有待发布插件，跳过 example")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--dry-run", action="store_true", help="仅在临时目录构建检查")
    mode.add_argument("--resume", action="store_true", help="复用原提交的发布缓存并补传缺失文件")
    args = parser.parse_args()
    if args.all == bool(args.plugins):
        parser.error("请指定插件 ID 或 --all，不能同时使用")
    CACHE.mkdir(parents=True, exist_ok=True)
    with (CACHE / ".lock").open("w") as lock, tempfile.TemporaryDirectory() as tmp:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        if not args.dry_run and run("git", "status", "--porcelain"):
            raise ValueError("请先提交本地改动，构建只使用已提交的文件")
        commit = run("git", "rev-parse", "HEAD")
        tags = select(args.plugins, args.dry_run)
        if not tags:
            print("没有待发布的插件")
            return
        if not args.dry_run:
            origin = run("git", "remote", "get-url", "--push", "origin")
            if origin.removesuffix(".git") not in (f"https://github.com/{REPO}", f"git@github.com:{REPO}"):
                raise ValueError("origin 与插件下载仓库不一致")
            if run("git", "branch", "--show-current") != "main":
                raise ValueError("请在 main 分支发布")
            run("git", "fetch", "--no-tags", "origin", "main")
            if args.resume:
                run("git", "merge-base", "--is-ancestor", commit, "FETCH_HEAD")
            elif run("git", "rev-parse", "FETCH_HEAD") != commit:
                raise ValueError("请先同步本地与远端 main")
            run("gh", "auth", "status", "--hostname", "github.com")
        work = Path(tmp) / "toolbox-plugins"
        if args.dry_run:
            # 演练包含尚未提交的改动，但不复制本地构建目录和发布缓存。
            files = run("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
            for name in files.split("\0"):
                if name and Path(name).is_file():
                    (work / name).parent.mkdir(parents=True, exist_ok=True)
                    shutil.copy2(name, work / name)
        else:
            run("git", "clone", "--quiet", "--local", ".", work)
        run(sys.executable, "-B", "-m", "unittest", "discover", "-s", "scripts", cwd=work)
        modules = [f"./plugins/{t.split('/')[0]}" for t in tags]
        run("go", "work", "init", ".", *(m for m in modules if (work / m / "go.mod").exists()), cwd=work)
        run("go", "work", "edit", "-replace=github.com/ShakePeng/toolbox/sdk=./sdk", cwd=work)
        if args.dry_run:
            # 允许对已发布版本演练打包，不参与正式索引合并。
            (work / INDEX).write_text('{"plugins":[]}')
        for tag in tags:
            prepare(work, tag, commit, args.resume, args.dry_run)
        if args.dry_run:
            print("构建检查通过，未发布")
            return
        for tag in tags:
            publish(tag, CACHE / tag, commit, args.resume)
        run("git", "remote", "set-url", "origin", origin, cwd=work)
        push_index(work, tags)
        print("商店索引已更新，请用 git pull --ff-only 同步本地 main")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.CalledProcessError) as error:
        sys.exit(f"发布流程停止：{error}")
