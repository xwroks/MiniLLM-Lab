"""图表体系测试：vendor 共享、站点产物、清单与数据快照。

对应设计文档 docs/superpowers/specs/2026-11-18-threejs-charts-design.md。
"""

from __future__ import annotations

import importlib.util
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
VENDOR = ROOT / "docs" / "v1" / "vendor"
DEMOS = ROOT / "docs" / "v1" / "demos"
CHARTS = ROOT / "docs" / "v1" / "charts"
CHART_MODULES = CHARTS / "charts"
CHART_DATA = CHARTS / "data"


def _load_export_module():
    """加载 scripts/export_chart_data.py（它不在包里，按路径导入）。"""
    path = ROOT / "scripts" / "export_chart_data.py"
    spec = importlib.util.spec_from_file_location("_export_chart_data", path)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def test_three_js_is_shared_vendor():
    """three.js 提升为 docs/v1/vendor/，演示页不再自带副本。"""
    assert (VENDOR / "three.min.js").is_file(), "docs/v1/vendor/three.min.js 缺失"
    assert not (DEMOS / "vendor").exists(), "demos/vendor 应该已被提升到 docs/v1/vendor/"
    text = (DEMOS / "vector-3d.html").read_text(encoding="utf-8")
    assert 'src="../vendor/three.min.js"' in text, "vector-3d.html 应引用共享 vendor"


def test_build_emits_chart_assets_and_data_table(tmp_path):
    """含图章节页要带上运行时脚本、数据 js 与内联数据表。"""
    from docs.v1.build import build_site

    out = tmp_path / "site"
    build_site(out_dir=out)

    assert (out / "charts" / "runtime.js").is_file()
    assert (out / "charts" / "data" / "loss-curves.js").is_file()

    page = (out / "ch8.html").read_text(encoding="utf-8")
    assert re.search(r'src="charts/runtime\.js\?v=[0-9a-f]{10}"', page)
    assert 'data-chart="loss-curves"' in page
    assert "chart-data" in page
    bundle = (out / "charts" / "data" / "loss-curves.js").read_text(encoding="utf-8")
    assert "LLMLabChartData" in bundle


def test_runtime_has_no_persistent_render_loop():
    """运行时只能按需渲染，不能常驻 rAF（门禁 F17 的先期检查）。"""
    text = (CHARTS / "runtime.js").read_text(encoding="utf-8")
    assert "setAnimationLoop" not in text
    assert text.count("requestAnimationFrame(") <= 3


def test_chart_data_snapshots_are_fresh():
    """数据快照必须与 lab 当前的输出逐字节一致。"""
    module = _load_export_module()
    assert module.check_all(module.collect()) == []


def test_every_chart_has_data_and_module():
    """每个登记的图表都要有数据快照与模块。"""
    module = _load_export_module()
    for chart_id in module.CHART_SOURCES:
        assert (CHART_DATA / f"{chart_id}.json").is_file(), f"{chart_id} 缺少数据快照"
        assert (CHART_MODULES / f"{chart_id}.js").is_file(), f"{chart_id} 缺少图表模块"
