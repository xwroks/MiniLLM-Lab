"""从 `git tag` 与 `history_notes.yaml` 生成 `HISTORY.md` 的机械部分。

`HISTORY.md` 里有两处是纯机械数据，以前每发一版都要手改四遍：

1. 顶部「版本锚点」链
2. 「一、版本锚点」表格
3. 「五、当前状态」里的版本号与标签

现在统一由本脚本生成，数据源只有两个：

- `git tag`：给出版本、日期、锚点提交；
- `docs/v1/history_notes.yaml`：给出每个版本的一句话说明。

注意：HISTORY 记录的是**共享代码版**（`pyproject.toml`），不是 V1 教程版
（`docs/v1/VERSION`）。两者独立演进，教程版不会因为代码发布而变动。

用法::

    uv run python docs/v1/sync_history.py            # 按 git tag 重新生成
    uv run python docs/v1/sync_history.py --check    # 只检查是否最新（CI 用）

阶段划分、逐提交明细这些**叙述性内容**不在生成范围内，仍然是手写的。
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

import yaml

TUTORIAL_DIR = Path(__file__).resolve().parent
PROJECT_ROOT = TUTORIAL_DIR.parents[1]
HISTORY = TUTORIAL_DIR / "HISTORY.md"
NOTES = TUTORIAL_DIR / "history_notes.yaml"
PYPROJECT = PROJECT_ROOT / "pyproject.toml"


@dataclass(frozen=True)
class Anchor:
    version: str
    date: str
    sha: str | None
    note: str


def code_version() -> str:
    """返回共享代码版号（pyproject.toml 的 version）。"""
    text = PYPROJECT.read_text(encoding="utf-8")
    match = re.search(r'(?m)^version = "([^"]+)"', text)
    if not match:
        raise SystemExit("pyproject.toml 缺少 version 字段")
    return match.group(1)


def git_tags() -> dict[str, tuple[str, str]]:
    """返回 {版本: (标签日期, 短提交号)}；只认 vX.Y.Z 形式的标签。"""
    result = subprocess.run(
        [
            "git",
            "for-each-ref",
            "--sort=creatordate",
            "--format=%(refname:short)|%(creatordate:short)|%(objectname:short)",
            "refs/tags",
        ],
        cwd=PROJECT_ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        check=False,
    )
    if result.returncode != 0:
        raise SystemExit("无法读取 git tag：请确认在 Git 仓库内运行")

    tags: dict[str, tuple[str, str]] = {}
    for line in result.stdout.splitlines():
        name, date, sha = line.split("|")
        if re.fullmatch(r"v\d+\.\d+\.\d+", name):
            tags[name[1:]] = (date, sha)
    return tags


def load_anchors() -> list[Anchor]:
    """合并 notes 与 git tag：tag 存在时以 tag 的日期和提交为准。

    例外是**当前版本**：它可能还没打标签，也可能刚打完标签、提交号又被 amend
    改写。若把当前版本的提交号写进 HISTORY，就会陷入「写文件 → 提交 → 打标签 →
    提交号变了」的循环。所以当前版本固定渲染 `—`，等下一次发版时再回填。

    日期必须来自 `history_notes.yaml` 或 Git tag，**不能用 `date.today()` 兜底**：
    否则同一批无 tag 版本会在每次同步时被改写成当天日期，既让历史时间线漂移，
    也让“今天必须等于上次同步日期”的测试每天变红。
    """
    raw = yaml.safe_load(NOTES.read_text(encoding="utf-8")) or []
    tags = git_tags()
    current = code_version()

    anchors: list[Anchor] = []
    for item in raw:
        version = str(item["version"])
        date = str(item.get("date") or "")
        sha = item.get("sha")
        tagged = tags.get(version)
        if tagged is not None:
            date = tagged[0]
            if version != current:
                sha = tagged[1]
        if version == current:
            sha = None
        if not date:
            raise SystemExit(
                f"版本 {version} 没有 Git 标签，也没有在 {NOTES.name} 里登记日期；"
                "请补 date 字段，避免历史日期随同步当天漂移"
            )
        anchors.append(
            Anchor(
                version=version,
                date=date,
                sha=str(sha) if sha else None,
                note=str(item.get("note") or "—"),
            )
        )

    missing = sorted(set(tags) - {anchor.version for anchor in anchors}, key=_version_key)
    if missing:
        raise SystemExit(
            f"以下 Git 标签没有对应的说明，请先补进 {NOTES.name}:\n  " + "\n  ".join(missing)
        )
    return anchors


def _version_key(version: str) -> tuple[int, int, int]:
    return tuple(int(part) for part in version.split("."))  # type: ignore[return-value]


def anchor_chain(anchors: list[Anchor]) -> str:
    return " → ".join(f"`{anchor.version}`" for anchor in anchors)


def anchor_table(anchors: list[Anchor]) -> str:
    lines = ["| 版本 | 日期 | 锚点提交 | 说明 |", "|---|---|---|---|"]
    for anchor in anchors:
        sha = f"`{anchor.sha}`" if anchor.sha else "—"
        lines.append(f"| `{anchor.version}` | {anchor.date} | {sha} | {anchor.note} |")
    return "\n".join(lines)


def replace_block(text: str, heading: str, body: str) -> str:
    """把 `## <heading>` 之后到下一个 `## ` 之前的内容替换成 body。"""
    pattern = re.compile(
        rf"(?ms)(^## {re.escape(heading)}\r?\n)(.*?)(?=^## |\Z)",
    )
    match = pattern.search(text)
    if not match:
        raise SystemExit(f"HISTORY.md 缺少小节：## {heading}")
    return text[: match.start(2)] + body + text[match.end(2) :]


def render(text: str, anchors: list[Anchor], version: str) -> str:
    # 1) 顶部版本锚点链
    chain = anchor_chain(anchors)
    text, count = re.subn(r"(?m)^> 版本锚点：.*$", f"> 版本锚点：{chain}。", text, count=1)
    if count != 1:
        raise SystemExit("HISTORY.md 缺少「版本锚点」行")

    # 2) 顶部覆盖范围（首末提交日期 + 提交总数）
    first_date, last_date, total = _commit_span()
    text, count = re.subn(
        r"(?m)^> 覆盖范围：.*$",
        f"> 覆盖范围：{first_date} 至 {last_date}，共 **{total} 次 Git 提交**"
        "（截至当前版本锚点）。",
        text,
        count=1,
    )
    if count != 1:
        raise SystemExit("HISTORY.md 缺少「覆盖范围」行")

    # 3) 顶部「当前版本」说明
    text, count = re.subn(
        r"(?m)^> 当前版本 `[^`]+`.*$",
        f"> 当前版本 `{version}` 由 `history_notes.yaml` 与 `git tag` 自动汇总。",
        text,
        count=1,
    )
    if count != 1:
        raise SystemExit("HISTORY.md 缺少「当前版本」说明行")

    # 4) 锚点表格
    table = (
        "\n"
        + anchor_table(anchors)
        + "\n\n"
        + "> 「锚点提交」为 `—` 的是未打标签的历史版本或当前版本；"
        "当前版本即使已打标签也不写提交号，下一次发版时自动回填。\n\n"
    )
    text = replace_block(text, "一、版本锚点", table)

    # 5) 当前状态
    tag_line = (
        f"- Git 标签：**v{version}**"
        if version in git_tags()
        else "- Git 标签：**未打标签（当前版本）**"
    )
    status = f"""
- 时间线覆盖提交：**{total}**
- 版本管理：**Git**（本地仓库，无远端）
- 当前版本：**{version}**
{tag_line}
- Python 包版本：**{version}**
- 前端包版本：**{version}**
- 作者：彭涛
- 版本单一来源：`pyproject.toml`（共享代码版）；V1 教程版见 `docs/v1/VERSION`
- 常用命令：

```bat
uv run python scripts\\bump_code_version.py patch --note "一句话说明"
uv run python docs\\v1\\build.py
```

每次修改后先递增版本、再重建站点；版本演进由 `git tag` 与
`docs/v1/history_notes.yaml` 自动汇总（`uv run python docs\\v1\\sync_history.py`）。
"""
    text = replace_block(text, "五、当前状态", status)
    return text


def _current_version_ref() -> str:
    """返回当前版本的锚点引用：有 tag 用 tag，否则用首次写入该版号的提交。

    版本号的首次写入提交是发布动作的一部分，之后的开发提交不应改变
    HISTORY 的覆盖范围，否则每次 commit 都会让 HISTORY 过期。
    """
    version = code_version()
    if version in git_tags():
        return f"v{version}"
    result = subprocess.run(
        [
            "git",
            "log",
            "-S",
            f'version = "{version}"',
            "--format=%H",
            "--reverse",
            "--",
            "pyproject.toml",
        ],
        cwd=PROJECT_ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        check=False,
    )
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    return lines[0] if lines else "HEAD"


def _commit_span() -> tuple[str, str, int]:
    """返回 (首次提交日期, 当前版本锚点日期, 提交总数)。

    只统计到当前版本的锚点提交，不把版本发布后的开发提交算进 HISTORY；
    这样同一条历史在不同日期、不同 HEAD 上都能得到相同结果。
    """
    result = subprocess.run(
        [
            "git",
            "log",
            "--reverse",
            "--format=%ad|%cd",
            "--date=short",
            _current_version_ref(),
        ],
        cwd=PROJECT_ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        check=False,
    )
    if result.returncode != 0:
        return "—", "—", 0
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    if not lines:
        return "—", "—", 0
    first = lines[0].split("|")[0]
    last = lines[-1].split("|")[1]
    return first, last, len(lines)


def main() -> None:
    parser = argparse.ArgumentParser(description="从 git tag 生成 HISTORY.md 的机械部分")
    parser.add_argument("--check", action="store_true", help="只检查是否为最新，不写文件")
    args = parser.parse_args()

    anchors = load_anchors()
    version = code_version()
    current = HISTORY.read_text(encoding="utf-8")
    updated = render(current, anchors, version)

    if args.check:
        if updated != current:
            raise SystemExit(
                "HISTORY.md 与 git tag 不一致，请运行: uv run python docs/v1/sync_history.py"
            )
        print("HISTORY.md 是最新的")
        return

    if updated == current:
        print("HISTORY.md 已是最新，无需修改")
        return
    HISTORY.write_text(updated, encoding="utf-8", newline="")
    print(f"HISTORY.md synced to {version}（{len(anchors)} 个版本锚点）")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError) as exc:
        print(f"错误: {exc}", file=sys.stderr)
        raise SystemExit(1) from exc
