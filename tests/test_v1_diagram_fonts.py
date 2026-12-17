"""图表字号门禁：所有图表文字与数学公式统一 +2px，且图表框不放大。"""

from __future__ import annotations

import importlib.util
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
AUDIT_PATH = ROOT / "scripts" / "audit" / "check_diagram_fonts.py"
BASELINE_PATH = ROOT / "scripts" / "audit" / "diagram_font_baseline.json"


def _load_audit():
    spec = importlib.util.spec_from_file_location("check_diagram_fonts", AUDIT_PATH)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


def test_all_diagram_fonts_are_bumped_by_two_points():
    audit = _load_audit()
    manifest = json.loads(BASELINE_PATH.read_text(encoding="utf-8"))
    assert len(manifest["external"]) == 104
    assert len(manifest["inline"]) == 68
    assert len(manifest["external"]) + len(manifest["inline"]) == 172
    assert audit.check_baseline(manifest) == []
    assert audit.check_floors(manifest)[0] == []
    formulas, summary = audit.check_formulas()
    assert formulas == []
    assert summary["formulas"] >= 300
    assert summary["formula_min"] >= 13
    assert audit.check_frames(manifest) == []


def test_gru_lstm_diagram_keeps_original_frame_with_two_point_fonts():
    text = (ROOT / "docs" / "v1" / "diagrams" / "gru-vs-lstm.svg").read_text(encoding="utf-8")
    assert 'viewBox="0 0 1000 410"' in text
    assert ".title{font-size:22px" in text
    assert ".label{font-size:15px" in text
    assert ".note{font-size:14px" in text
    assert ".box-title{font-size:16px" in text
    assert ".formula{" in text and "font-size:14px" in text
    assert 'width="420" height="130"' in text
    assert 'width="480" height="130"' in text
    assert "hₜ = (1−z) ⊙ hₜ₋₁ + z ⊙ h̃ₜ" in text


def test_gate_runs_diagram_font_audit_and_zoom_layer_is_gone():
    bat = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    posix = (ROOT / "scripts" / "_posix_common.sh").read_text(encoding="utf-8")
    assert "check_diagram_fonts.py --check" in bat
    assert "check_diagram_fonts.py --check" in posix
    assert "check_diagram_readability.py" not in bat
    assert not (ROOT / "docs" / "v1" / "diagram-zoom.js").exists()
    assert not (ROOT / "docs" / "v1" / "site" / "diagram-zoom.js").exists()
    built = (ROOT / "docs" / "v1" / "site" / "ch13.html").read_text(encoding="utf-8")
    assert 'id="diagram-zoom"' not in built
    assert "diagram-zoom.js" not in built
