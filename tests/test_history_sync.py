"""HISTORY.md 的版本锚点必须与 git tag 一致，不能手工漂移。

以前每发一版要手改 HISTORY.md 的四处（锚点链、表格行、当前状态、顶部说明），
漏一处或写错一个提交号都不会有人发现。现在这些机械部分由
`docs/v1/sync_history.py` 从 `git tag` + `history_notes.yaml` 生成，
这里负责校验生成结果确实和仓库现状一致。
"""

from __future__ import annotations

import subprocess
import sys
from datetime import date as RealDate
from pathlib import Path

import yaml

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
    current = sync_history.code_version()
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


def test_current_status_matches_code_version():
    version = sync_history.code_version()
    tags = sync_history.git_tags()
    text = history_text()
    expected_tag = (
        f"- Git 标签：**v{version}**" if version in tags else "- Git 标签：**未打标签（当前版本）**"
    )
    for line in (
        f"- 当前版本：**{version}**",
        expected_tag,
        f"- Python 包版本：**{version}**",
        f"- 前端包版本：**{version}**",
    ):
        assert line in text, f"HISTORY 的当前状态缺少「{line}」"
    if version not in tags:
        assert f"- Git 标签：**v{version}**" not in text, (
            "当前版本没有 Git tag 时，HISTORY 不能声称它已经有标签"
        )


def test_untagged_versions_have_explicit_notes_dates():
    """无 tag 的版本必须把日期写进 history_notes.yaml，不能靠“今天”兜底。

    否则同步脚本每天都会把同一批历史行改写成当天日期：既让门禁随日期变红，
    也会悄悄篡改历史时间线。
    """
    notes = yaml.safe_load(sync_history.NOTES.read_text(encoding="utf-8")) or []
    tags = sync_history.git_tags()
    missing = [
        str(item["version"])
        for item in notes
        if not item.get("date") and str(item["version"]) not in tags
    ]
    assert missing == [], "以下无 tag 版本缺少显式日期，会退化成“今天”：\n  " + "\n  ".join(missing)


def test_anchor_dates_do_not_follow_wall_clock(monkeypatch):
    """同一天之外运行同步，不能改变任何历史日期。"""
    baseline = [anchor.date for anchor in sync_history.load_anchors()]

    class FrozenDate:
        @classmethod
        def today(cls):
            return RealDate(2099, 1, 1)

    monkeypatch.setattr(sync_history, "_date", FrozenDate, raising=False)
    assert [anchor.date for anchor in sync_history.load_anchors()] == baseline


def test_commit_span_stops_at_current_version_anchor():
    """覆盖范围只统计到当前版本的锚点提交，不随之后的开发提交漂移。"""
    version = sync_history.code_version()
    tags = sync_history.git_tags()
    if version in tags:
        ref = f"v{version}"
    else:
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
            cwd=ROOT,
            capture_output=True,
            text=True,
            encoding="utf-8",
        )
        lines = result.stdout.strip().splitlines()
        ref = lines[0] if lines else "HEAD"

    expected_total = int(
        subprocess.run(
            ["git", "rev-list", "--count", ref],
            cwd=ROOT,
            capture_output=True,
            text=True,
            encoding="utf-8",
            check=True,
        ).stdout.strip()
    )
    expected_last = subprocess.run(
        ["git", "log", "-1", "--format=%cs", ref],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        check=True,
    ).stdout.strip()

    _, last_date, total = sync_history._commit_span()
    assert total == expected_total, "覆盖提交数应停在当前版本锚点"
    assert last_date == expected_last, "覆盖范围截止日期应停在当前版本锚点"


def test_render_is_idempotent():
    anchors = sync_history.load_anchors()
    version = sync_history.code_version()
    once = sync_history.render(history_text(), anchors, version)
    twice = sync_history.render(once, anchors, version)
    assert once == twice
