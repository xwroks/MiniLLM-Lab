"""HISTORY.md 的版本锚点必须与 git tag 一致，不能手工漂移。

以前每发一版要手改 HISTORY.md 的四处（锚点链、表格行、当前状态、顶部说明），
漏一处或写错一个提交号都不会有人发现。现在这些机械部分由
`docs/v1/sync_history.py` 从 `git tag` + `history_notes.yaml` 生成，
这里负责校验生成结果确实和仓库现状一致。
"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
TUTORIAL = ROOT / "docs" / "v1"

sys.path.insert(0, str(TUTORIAL))
import sync_history  # noqa: E402


def history_text() -> str:
    return sync_history.HISTORY.read_text(encoding="utf-8")


def test_every_git_tag_is_documented():
    tags = sync_history.git_tags()
    anchors = {anchor.version for anchor in sync_history.load_anchors()}
    missing = sorted(set(tags) - anchors)
    assert missing == [], f"以下 Git 标签没有出现在 HISTORY 的版本锚点表: {missing}"


def test_anchor_rows_match_git_tags():
    anchors = sync_history.load_anchors()
    tags = sync_history.git_tags()
    current = (TUTORIAL / "VERSION").read_text(encoding="utf-8").strip()
    text = history_text()
    for anchor in anchors:
        assert f"| `{anchor.version}` |" in text, f"HISTORY 缺少 {anchor.version} 的行"
        if anchor.version == current:
            # 当前版本不写提交号（见 sync_history.load_anchors 的说明）
            assert f"| `{anchor.version}` | {anchor.date} | — |" in text
            continue
        if anchor.version in tags:
            date, sha = tags[anchor.version]
            expected = f"| `{anchor.version}` | {date} | `{sha}` |"
            assert expected in text, f"{anchor.version} 的日期/提交与 Git 标签不符"


def test_anchor_chain_lists_every_version_in_order():
    anchors = sync_history.load_anchors()
    text = history_text()
    chain = " → ".join(f"`{anchor.version}`" for anchor in anchors)
    assert chain in text, "顶部「版本锚点」链与锚点表不一致"


def test_history_has_no_leftover_placeholders():
    """历史遗留的「本次调整」占位符必须彻底清掉。"""
    assert "本次调整" not in history_text()


def test_current_status_matches_version_file():
    version = (TUTORIAL / "VERSION").read_text(encoding="utf-8").strip()
    text = history_text()
    for line in (
        f"- 当前版本：**{version}**",
        f"- Git 标签：**v{version}**",
        f"- Python 包版本：**{version}**",
        f"- 前端包版本：**{version}**",
    ):
        assert line in text, f"HISTORY 的当前状态缺少「{line}」"


def test_render_is_idempotent():
    anchors = sync_history.load_anchors()
    version = (TUTORIAL / "VERSION").read_text(encoding="utf-8").strip()
    once = sync_history.render(history_text(), anchors, version)
    twice = sync_history.render(once, anchors, version)
    assert once == twice
