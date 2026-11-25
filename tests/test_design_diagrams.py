"""十章教学图：每章一张自包含动画 SVG，且都引用了它。"""

from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v2" / "content"
DIAGRAMS = ROOT / "docs" / "diagrams"

FIGURES = {
    34: "design-requirements.svg",
    35: "design-layers.svg",
    36: "design-runnable.svg",
    37: "design-data.svg",
    38: "design-training.svg",
    39: "design-recovery.svg",
    40: "design-evaluation.svg",
    41: "design-serving.svg",
    42: "design-control.svg",
    43: "design-release.svg",
}


def test_each_design_chapter_has_an_animated_figure():
    for number, name in FIGURES.items():
        svg = (DIAGRAMS / name).read_text(encoding="utf-8")
        assert 'class="flow"' in svg, f"{name} 缺少流动箭头"
        assert "prefers-reduced-motion" in svg, f"{name} 未处理减少动画偏好"
        assert 'class="pulse"' in svg, f"{name} 缺少节点呼吸"
        # 箭头动画只保留虚线流动，不再挂沿路径移动的实心圆点。
        assert "<animateMotion" not in svg, f"{name} 仍有沿箭头移动的圆点"

        chapter = (CONTENT / f"ch{number}.md").read_text(encoding="utf-8")
        assert f"../diagrams/{name}" in chapter, f"ch{number} 未引用 {name}"
        assert "<figcaption" in chapter, f"ch{number} 图片缺少图注"
