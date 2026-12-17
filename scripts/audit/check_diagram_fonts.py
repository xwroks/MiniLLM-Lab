"""全量核对：所有图表文字与数学公式是否按基线放大 2px。

基线见 `diagram_font_baseline.json`：2026-12-15 字号统一 +2px 前的字号清单。
检查范围：
- 104 张外链 SVG 图集（docs/v1/diagrams）；
- 68 张章节内联 SVG（docs/v1/content/*.md）；
- Three.js 图表运行时的 14 条 font-size（docs/v1/charts/runtime.css）。

判定：
1. 每个基线字号 `v` 在现图中都必须出现对应 `v + 2`，缺失即失败；
2. 现图中新增字号只能来自目标字号集合（拆分换行等排版调整允许）；
3. 图集源字号 ≥ 14px，内联图源字号 ≥ 11px，运行时 ≥ 13px；
4. 数学公式类文字逐条统计，最低字号不得低于 13px；
5. 图形外框（viewBox / rect）不参与放大，本脚本只核对字号。

Run with `--check` for CI-style non-zero exit.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import xml.etree.ElementTree as ET
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
DIAGRAMS = ROOT / "docs" / "v1" / "diagrams"
RUNTIME_CSS = ROOT / "docs" / "v1" / "charts" / "runtime.css"
BASELINE = Path(__file__).resolve().parent / "diagram_font_baseline.json"

SVG = "{http://www.w3.org/2000/svg}"
SVG_RE = re.compile(r"<svg\b[^>]*>.*?</svg>", re.S)
FONT_RE = re.compile(r'font-size\s*[:=]\s*"?([0-9.]+)')
FORMULA_RE = re.compile(r"[=≈⊙⊕Σπβσληαγ×^−]|\([^)]*\)\s*[+−]")

EXTERNAL_MIN = 14.0
INLINE_MIN = 11.0
RUNTIME_MIN = 13.0
FORMULA_MIN = 13.0
DELTA = 2.0
TOLERANCE = 0.05


def font_sizes(text: str) -> list[float]:
    return [float(value) for value in FONT_RE.findall(text)]


def svg_blocks(text: str) -> list[str]:
    return SVG_RE.findall(text)


def source_for(key: str) -> tuple[str, str] | None:
    """返回 (kind, svg_text_or_css)；key 来自基线清单。"""
    if key.startswith("docs/v1/diagrams/"):
        path = ROOT / key
        return ("svg", path.read_text(encoding="utf-8")) if path.is_file() else None
    if key.startswith("runtime_css"):
        return ("css", RUNTIME_CSS.read_text(encoding="utf-8"))
    if "#svg" in key:
        name, index = key.rsplit("#svg", 1)
        path = CONTENT / name
        if not path.is_file():
            return None
        blocks = svg_blocks(path.read_text(encoding="utf-8"))
        number = int(index)
        if not 1 <= number <= len(blocks):
            return None
        return ("svg", blocks[number - 1])
    return None


def _class_fonts(root: ET.Element) -> dict[str, float]:
    css = "".join(el.text or "" for el in root.iter(f"{SVG}style"))
    rules: dict[str, float] = {}
    for match in re.finditer(r"([^{}]+)\{([^{}]*)\}", css):
        size = re.search(r"font-size\s*:\s*([0-9.]+)", match.group(2))
        if not size:
            continue
        for selector in match.group(1).split(","):
            part = selector.strip()
            if part.startswith("."):
                name = part[1:].split(":")[0].split()[0]
                if name:
                    rules[name] = float(size.group(1))
    return rules


def resolved_texts(svg_text: str) -> list[tuple[str, float]]:
    """解析 SVG 内每段文字最终生效的字号（行内 → 属性 → class → 继承）。"""
    root = ET.fromstring(svg_text)
    class_sizes = _class_fonts(root)
    result: list[tuple[str, float]] = []

    def walk(el: ET.Element, inherited: float) -> None:
        size = inherited
        for class_name in (el.get("class") or "").split():
            if class_name in class_sizes:
                size = class_sizes[class_name]
        style = re.search(r"font-size\s*:\s*([0-9.]+)", el.get("style") or "")
        if style:
            size = float(style.group(1))
        if el.get("font-size"):
            try:
                size = float(el.get("font-size"))
            except ValueError:
                pass
        if el.tag == f"{SVG}text":
            content = "".join(el.itertext()).strip()
            if content:
                result.append((content, size))
        for child in el:
            walk(child, size)

    root_size = 16.0
    if root.get("font-size"):
        try:
            root_size = float(root.get("font-size"))
        except ValueError:
            pass
    for class_name in (root.get("class") or "").split():
        if class_name in class_sizes:
            root_size = class_sizes[class_name]
    for child in root:
        walk(child, root_size)
    return result


def check_baseline(manifest: dict) -> list[str]:
    problems: list[str] = []
    sections = (
        ("external", "外部图集"),
        ("inline", "内联 SVG"),
        ("runtime_css", "运行时 CSS"),
    )
    for section, label in sections:
        items = manifest.get(section)
        if section == "runtime_css":
            pairs = [("runtime_css", items)]
        else:
            pairs = [(f"docs/v1/diagrams/{name}", values) for name, values in items.items()]
            if section == "inline":
                pairs = [(name, values) for name, values in items.items()]
        for key, base_values in pairs:
            resolved = source_for(key)
            if resolved is None:
                problems.append(f"[{label}] 找不到当前源：{key}")
                continue
            _, content = resolved
            current = font_sizes(content)
            base = [float(value) for value in base_values]
            expected = Counter(round(value + DELTA, 4) for value in base)
            actual = Counter(round(value, 4) for value in current)
            missing = expected - actual
            if missing:
                problems.append(
                    f"[{label}] {key} 缺少 +2 字号: "
                    f"{dict(sorted(missing.items()))}（基线 {sorted(set(base))}）"
                )
            extras = actual - expected
            invalid_extras = {key: count for key, count in extras.items() if key not in expected}
            if invalid_extras:
                problems.append(
                    f"[{label}] {key} 出现未按 +2 规则的新字号: "
                    f"{dict(sorted(invalid_extras.items()))}"
                )
    return problems


def check_floors(manifest: dict) -> tuple[list[str], dict[str, object]]:
    problems: list[str] = []
    ext_min = float("inf")
    inline_min = float("inf")
    runtime_min = float("inf")
    for name in manifest["external"]:
        current = font_sizes((DIAGRAMS / name).read_text(encoding="utf-8"))
        if current:
            ext_min = min(ext_min, min(current))
            if min(current) < EXTERNAL_MIN - TOLERANCE:
                problems.append(
                    f"[字号下限] 外链图 {name} 最小 {min(current):g}px < {EXTERNAL_MIN:g}px"
                )
    for key in manifest["inline"]:
        resolved = source_for(key)
        if not resolved:
            continue
        current = font_sizes(resolved[1])
        if current:
            inline_min = min(inline_min, min(current))
            if min(current) < INLINE_MIN - TOLERANCE:
                problems.append(
                    f"[字号下限] 内联图 {key} 最小 {min(current):g}px < {INLINE_MIN:g}px"
                )
    runtime = font_sizes(RUNTIME_CSS.read_text(encoding="utf-8"))
    if runtime:
        runtime_min = min(runtime)
        if runtime_min < RUNTIME_MIN - TOLERANCE:
            problems.append(f"[字号下限] runtime.css 最小 {runtime_min:g}px < {RUNTIME_MIN:g}px")
    summary = {
        "external_min": ext_min,
        "inline_min": inline_min,
        "runtime_min": runtime_min,
    }
    return problems, summary


def check_formulas() -> tuple[list[str], dict[str, object]]:
    problems: list[str] = []
    formulas: list[tuple[str, str, float]] = []
    texts = 0
    for path in sorted(DIAGRAMS.glob("*.svg")):
        for content, size in resolved_texts(path.read_text(encoding="utf-8")):
            texts += 1
            if FORMULA_RE.search(content):
                formulas.append((f"docs/v1/diagrams/{path.name}", content, size))
    for page in sorted(CONTENT.glob("*.md")):
        for index, block in enumerate(svg_blocks(page.read_text(encoding="utf-8")), 1):
            if "<text" not in block:
                continue
            for content, size in resolved_texts(block):
                texts += 1
                if FORMULA_RE.search(content):
                    formulas.append((f"{page.name}#svg{index}", content, size))
    formula_min = min((size for _, _, size in formulas), default=0.0)
    for source, content, size in formulas:
        if size < FORMULA_MIN - TOLERANCE:
            problems.append(f"[公式字号] {source}「{content[:30]}」{size:g}px < {FORMULA_MIN:g}px")
    return problems, {
        "texts": texts,
        "formulas": len(formulas),
        "formula_min": formula_min,
        "formula_sizes": Counter(size for _, _, size in formulas),
    }


def _frame_digest(svg_text: str) -> str:
    """对 viewBox 与非文字图形元素取指纹，确认图表框 / 连线 / 画布未被放大。"""
    root = ET.fromstring(svg_text)
    parts = ["viewBox=" + root.get("viewBox", "")]
    for el in root.iter():
        tag = el.tag.split("}")[-1]
        if tag in {"text", "style", "title", "desc"}:
            continue
        attrs = []
        for key, value in sorted(el.attrib.items()):
            if key == "font-size":
                continue
            if key == "style":
                value = re.sub(r"font-size\s*:\s*[0-9.]+px\s*;?", "", value).strip()
            attrs.append(f"{key}={value}")
        parts.append(f"{tag}:" + ";".join(attrs))
    return hashlib.sha256("\n".join(parts).encode("utf-8")).hexdigest()[:16]


def _css_frame_digest(css_text: str) -> str:
    normalized = re.sub(r"font-size:\s*[0-9.]+px", "font-size: X", css_text)
    return hashlib.sha256(normalized.encode("utf-8")).hexdigest()[:16]


def check_frames(manifest: dict) -> list[str]:
    problems: list[str] = []
    frames = manifest.get("frames", {})
    if not frames:
        return ["基线清单缺少 frames，无法核对图表框是否被放大"]
    for name, expected in frames.get("external", {}).items():
        path = DIAGRAMS / name
        if not path.is_file():
            problems.append(f"[外框] 找不到图集文件：{name}")
            continue
        actual = _frame_digest(path.read_text(encoding="utf-8"))
        if actual != expected:
            problems.append(f"[外框] 外链图 {name} 的 viewBox / 图形框被改动")
    for key, expected in frames.get("inline", {}).items():
        resolved = source_for(key)
        if not resolved:
            problems.append(f"[外框] 找不到内联图：{key}")
            continue
        actual = _frame_digest(resolved[1])
        if actual != expected:
            problems.append(f"[外框] 内联图 {key} 的 viewBox / 图形框被改动")
    runtime_expected = frames.get("runtime_css")
    if runtime_expected:
        actual = _css_frame_digest(RUNTIME_CSS.read_text(encoding="utf-8"))
        if actual != runtime_expected:
            problems.append("[外框] runtime.css 除 font-size 外的布局规则被改动")
    return problems


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="有违规项时返回非零")
    args = parser.parse_args()

    manifest = json.loads(BASELINE.read_text(encoding="utf-8"))
    problems = check_baseline(manifest)
    floor_problems, floor_summary = check_floors(manifest)
    formula_problems, formula_summary = check_formulas()
    frame_problems = check_frames(manifest)
    problems.extend(floor_problems)
    problems.extend(formula_problems)
    problems.extend(frame_problems)

    diagrams = len(manifest["external"]) + len(manifest["inline"])
    declarations = (
        sum(len(values) for values in manifest["external"].values())
        + sum(len(values) for values in manifest["inline"].values())
        + len(manifest["runtime_css"])
    )
    print(
        f"diagram fonts: {diagrams} diagrams "
        f"(external {len(manifest['external'])}, inline {len(manifest['inline'])}), "
        f"baseline font-size declarations {declarations}"
    )
    print(
        f"floors: external min={floor_summary['external_min']:g}px, "
        f"inline min={floor_summary['inline_min']:g}px, "
        f"runtime min={floor_summary['runtime_min']:g}px"
    )
    sizes = formula_summary["formula_sizes"]
    print(
        f"formulas: {formula_summary['formulas']} formula-like texts out of "
        f"{formula_summary['texts']} text elements; min={formula_summary['formula_min']:g}px; "
        f"distribution={dict(sorted(sizes.items()))}"
    )
    if problems:
        print(f"\nFAILED: {len(problems)} problem(s)")
        for problem in problems[:40]:
            print(f"  {problem}")
        if len(problems) > 40:
            print(f"  … and {len(problems) - 40} more")
        if args.check:
            return 1
    else:
        print(
            "\nOK: every baseline font-size declaration has its +2px counterpart, "
            "all floors pass, and all chart frames stay unchanged."
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
