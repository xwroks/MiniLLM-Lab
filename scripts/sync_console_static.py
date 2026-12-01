"""把前端构建产物同步到 ``llm_lab/console/static``（随 wheel 分发）。

Windows 批处理、Linux 脚本与发布流程共用这一个实现，避免三处各写一套
拷贝逻辑、彼此漂移：

- ``scripts/build_console.bat`` / ``scripts/linux/build_console.sh`` /
  ``scripts/macos/build_console.sh``：构建后同步；
- ``scripts/release.py``：发布前同步（前端依赖已安装时自动执行）。

安全约束：

- 只允许写入 ``<repo>/llm_lab/console/static`` 这一个目录，且只清理它
  自己的内容，不触碰仓库其它路径；
- 目标目录必须是仓库内解析后的真实路径，防止路径被改写后写到别处；
- 同步完成后逐文件比对 SHA256，确保拷贝结果与构建产物完全一致。

用法::

    uv run python scripts/sync_console_static.py            # 同步
    uv run python scripts/sync_console_static.py --check     # 只校验是否已同步
"""

from __future__ import annotations

import argparse
import hashlib
import shutil
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONSOLE_ROOT = ROOT / "console"
DIST_ROOT = CONSOLE_ROOT / "dist"
STATIC_ROOT = ROOT / "llm_lab" / "console" / "static"


def _fail(message: str) -> None:
    print(f"[FAIL] {message}", file=sys.stderr)
    raise SystemExit(1)


def resolve_static_root(root: Path = ROOT) -> Path:
    """确认静态资源目标就是 ``<repo>/llm_lab/console/static``。"""
    expected = (root / "llm_lab" / "console" / "static").resolve()
    if expected != STATIC_ROOT.resolve():
        _fail(f"静态资源目标目录异常: {expected}")
    if not expected.is_relative_to(root.resolve()):
        _fail(f"静态资源目标目录不在仓库内: {expected}")
    return expected


def file_digests(directory: Path) -> dict[str, str]:
    """返回 ``相对路径 -> SHA256``；目录不存在时返回空表。"""
    if not directory.is_dir():
        return {}
    digests: dict[str, str] = {}
    for path in sorted(directory.rglob("*")):
        if not path.is_file():
            continue
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        digests[path.relative_to(directory).as_posix()] = digest
    return digests


def diff_digests(source: dict[str, str], target: dict[str, str]) -> list[str]:
    problems = []
    for name in sorted(set(source) | set(target)):
        if name not in source:
            problems.append(f"静态资源多出文件: {name}")
        elif name not in target:
            problems.append(f"静态资源缺少文件: {name}")
        elif source[name] != target[name]:
            problems.append(f"静态资源内容不一致: {name}")
    return problems


def sync(dist: Path = DIST_ROOT, static: Path = STATIC_ROOT) -> None:
    if not (dist / "index.html").is_file():
        _fail(f"前端构建产物缺失: {dist / 'index.html'}（请先在 console/ 执行 npm run build）")
    static.mkdir(parents=True, exist_ok=True)
    for child in static.iterdir():
        if child.is_dir() and not child.is_symlink():
            shutil.rmtree(child)
        else:
            child.unlink()
    shutil.copytree(dist, static, dirs_exist_ok=True)
    problems = diff_digests(file_digests(dist), file_digests(static))
    if problems:
        for problem in problems:
            print(f"[FAIL] {problem}", file=sys.stderr)
        raise SystemExit(1)
    print(f"已同步 {len(file_digests(static))} 个静态资源到 {static}")


def check() -> int:
    if not DIST_ROOT.is_dir():
        _fail(f"没有前端构建产物: {DIST_ROOT}（请先在 console/ 执行 npm run build）")
    problems = diff_digests(file_digests(DIST_ROOT), file_digests(STATIC_ROOT))
    if problems:
        for problem in problems:
            print(f"[FAIL] {problem}", file=sys.stderr)
        print("静态资源与构建产物不一致，请运行: uv run python scripts/sync_console_static.py")
        return 1
    print(f"静态资源与构建产物一致（{len(file_digests(STATIC_ROOT))} 个文件）")
    return 0


def main() -> None:
    parser = argparse.ArgumentParser(description="同步前端构建产物到 llm_lab/console/static")
    parser.add_argument("--check", action="store_true", help="只校验是否已同步，不写入")
    args = parser.parse_args()

    resolve_static_root()
    if args.check:
        raise SystemExit(check())
    sync()


if __name__ == "__main__":
    main()
