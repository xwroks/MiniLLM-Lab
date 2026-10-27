"""同步 docs/v1/HISTORY.md 的版本锚点与当前状态。

用法::

    uv run python docs\\v1\\sync_history.py 1.22.16 "本次调整说明" --commit 11103c6

只做四处机械替换，不改写历史描述文字。
"""

from __future__ import annotations

import argparse
import re
from pathlib import Path

HISTORY = Path(__file__).resolve().parent / "HISTORY.md"
VERSION = Path(__file__).resolve().parent / "VERSION"

ANCHOR_LINE = re.compile(r"^> 版本锚点：.*$", re.M)
TABLE_ROW = re.compile(
    r"^\| `(?P<version>[\d.]+)` \| (?P<date>[\d-]+) \| (?P<commit>[^|]+) \| (?P<note>.*) \|$", re.M
)


def main() -> None:
    parser = argparse.ArgumentParser(description="同步 HISTORY 版本锚点与当前状态")
    parser.add_argument("version", help="目标版本号，例如 1.22.16")
    parser.add_argument("note", help="该版本的简短说明")
    parser.add_argument("--commit", default="本次调整", help="锚点提交（默认「本次调整」）")
    parser.add_argument("--date", default="2026-10-27", help="发布日期")
    args = parser.parse_args()

    version = args.version
    text = HISTORY.read_text(encoding="utf-8")

    # 1) 顶部锚点链
    match = ANCHOR_LINE.search(text)
    if not match:
        raise SystemExit("HISTORY.md 缺少「版本锚点」行")
    line = match.group(0)
    if f"`{version}`" not in line:
        text = text.replace(line, f"{line} → `{version}`。", 1)

    # 2) 锚点表格：插到最后一行之后
    rows = list(TABLE_ROW.finditer(text))
    if not rows:
        raise SystemExit("HISTORY.md 找不到版本锚点表格")
    last = rows[-1]
    if last.group("version") != version:
        new_row = f"| `{version}` | {args.date} | {args.commit} | {args.note} |"
        insert_at = last.end()
        text = text[:insert_at] + "\n" + new_row + text[insert_at:]

    # 3) 当前状态区块
    current = VERSION.read_text(encoding="utf-8").strip()
    if current != version:
        print(f"[warn] VERSION 是 {current}，与参数 {version} 不一致，仍按参数写入 HISTORY")
    text = re.sub(r"^- 当前版本：\*\*[\d.]+\*\*$", f"- 当前版本：**{version}**", text, flags=re.M)
    text = re.sub(r"^- Git 标签：\*\*v[\d.]+\*\*$", f"- Git 标签：**v{version}**", text, flags=re.M)
    text = re.sub(
        r"^- Python 包版本：\*\*[\d.]+\*\*$", f"- Python 包版本：**{version}**", text, flags=re.M
    )
    text = re.sub(
        r"^- 前端包版本：\*\*[\d.]+\*\*$", f"- 前端包版本：**{version}**", text, flags=re.M
    )
    text = re.sub(r"递增到 `[\d.]+`", f"递增到 `{version}`", text)
    text = re.sub(r"^> 当前版本 `[\d.]+`", f"> 当前版本 `{version}`", text, flags=re.M)

    HISTORY.write_text(text, encoding="utf-8", newline="")
    print(f"HISTORY synced to {version}")


if __name__ == "__main__":
    main()
