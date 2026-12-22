"""V1 素材与图表数据：共享图集保持一致，副本与源一致。"""

from __future__ import annotations

import re
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
V1 = ROOT / "docs" / "v1"


def test_v1_diagrams_follow_shared_sources_except_learning_map():
    shared = sorted((ROOT / "docs" / "diagrams").glob("*.svg"))
    v1 = sorted((V1 / "diagrams").glob("*.svg"))
    assert {path.name for path in shared} <= {path.name for path in v1}
    for path in v1:
        text = path.read_text(encoding="utf-8")
        ET.fromstring(text)
        assert "prefers-reduced-motion" in text, f"V1 图表缺少降级: {path.name}"
        assert ('role="img"' in text and 'aria-label="' in text) or "<title" in text, (
            f"V1 图表缺少无障碍名: {path.name}"
        )
    for path in shared:
        target = V1 / "diagrams" / path.name
        if path.name == "learning-map.svg":
            text = target.read_text(encoding="utf-8")
            assert "49 章学习路线" in text
            for label in (
                "语言模型演进 · 12–16",
                "Transformer 与分词",
                "注意力 / 多头 / 分词 · 17–20",
                "训练与推理 · 21–28",
                "全景与前沿 · 29–30",
                "评估与扩展 · 31–35",
                "工程与项目 · 36–38",
                "MiniLLM-Lab设计与实现 · 39–48",
                "基础补强 49",
            ):
                assert label in text, f"V1 学习路线图未同步章节序号: {label}"
            assert "prefers-reduced-motion" in text
            ET.fromstring(text)
            assert re.search(r'role="img"', text) and re.search(r'aria-label="', text)
            continue
        assert target.read_bytes() == path.read_bytes(), f"V1 图表与共享源不一致: {path.name}"


def test_v1_site_assets_match_sources():
    for name in ("diagrams", "demos", "assets", "vendor"):
        src_dir = V1 / name
        dst_dir = V1 / "site" / name
        if not src_dir.is_dir():
            continue
        for src in sorted(src_dir.rglob("*")):
            if not src.is_file():
                continue
            dst = dst_dir / src.relative_to(src_dir)
            assert dst.is_file(), f"V1 站点缺少素材: {dst.relative_to(V1)}"
            if name == "demos" and src.suffix == ".html":
                # 构建时会为站点 demo 的 CSS/JS 引用追加内容哈希（?v=...）以规避缓存，
                # 去掉查询串后再与源文件逐字比较。
                def strip_version(text: str) -> str:
                    return re.sub(r"\?v=[0-9a-f]{10}", "", text)

                assert strip_version(dst.read_text(encoding="utf-8")) == strip_version(
                    src.read_text(encoding="utf-8")
                ), f"V1 站点素材过期: {dst.relative_to(V1)}"
            else:
                assert dst.read_bytes() == src.read_bytes(), (
                    f"V1 站点素材过期: {dst.relative_to(V1)}"
                )


def test_v1_chart_data_has_snapshot_per_registered_chart():
    """每张登记的图表都要有数据快照，且站点副本与源一致。"""
    import importlib.util

    script = ROOT / "scripts" / "export_chart_data.py"
    spec = importlib.util.spec_from_file_location("v1_export_chart_data", script)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)

    data_dir = V1 / "charts" / "data"
    for chart_id in module.CHART_SOURCES:
        assert (data_dir / f"{chart_id}.json").is_file(), f"缺少图表数据快照: {chart_id}"
    for src in sorted(data_dir.glob("*.json")):
        dst = V1 / "site" / "charts" / "data" / src.name
        assert dst.is_file(), f"站点缺少图表数据: {dst.relative_to(V1)}"
        assert dst.read_bytes() == src.read_bytes(), f"站点图表数据过期: {dst.relative_to(V1)}"


def reference_corpus() -> str:
    """所有可能引用素材的文本：章节源、教程文档、根文档与构建脚本。"""
    parts: list[str] = []
    for pattern in (
        "docs/v1/content/*.md",
        "docs/v1/*.md",
        "docs/*.md",
        "docs/build/content/*.md",
        "docs/v1/site/*.html",
    ):
        for path in sorted(ROOT.glob(pattern)):
            parts.append(path.read_text(encoding="utf-8", errors="replace"))
    for path in (ROOT / "README.md", V1 / "build.py"):
        if path.is_file():
            parts.append(path.read_text(encoding="utf-8", errors="replace"))
    return "\n".join(parts)


def test_every_diagram_is_referenced():
    corpus = reference_corpus()
    diagrams = ROOT / "docs" / "diagrams"
    orphans = sorted(path.name for path in diagrams.glob("*.svg") if path.name not in corpus)
    assert orphans == [], f"以下图示没有任何章节引用: {orphans}"


def test_every_asset_is_referenced():
    corpus = reference_corpus()
    orphans = sorted(
        path.name
        for path in (V1 / "assets").iterdir()
        if path.is_file() and path.name not in corpus
    )
    assert orphans == [], f"以下素材没有任何章节引用: {orphans}"


def test_every_demo_is_referenced():
    corpus = reference_corpus()
    orphans = sorted(path.name for path in (V1 / "demos").glob("*.html") if path.name not in corpus)
    assert orphans == [], f"以下交互演示没有任何章节引用: {orphans}"


def test_every_referenced_diagram_exists():
    """反向检查：章节里写了图，文件就必须在。"""
    corpus = reference_corpus()
    diagrams = ROOT / "docs" / "diagrams"
    missing = []
    for name in set(re.findall(r"diagrams/([\w.-]+\.svg)", corpus)):
        if not (diagrams / name).is_file():
            missing.append(name)
    assert missing == [], f"章节引用了不存在的图示: {sorted(missing)}"
