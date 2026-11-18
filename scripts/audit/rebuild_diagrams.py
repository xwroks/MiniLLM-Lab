"""从干净基线重建图集，并重放全部图表改动。

流程：
1. 44 张已跟踪图还原到 HEAD
2. 42 张新图用生成器重建 + 7 张迁移图从 HEAD 的 docs/v1/assets 取回
3. 重放动画清理流水线（去透明度 → 去几何动效 → 去内联 → 去循环 → 回补虚线流动）
4. 补无障碍名、清理遗留循环动效
5. 重放三处语义修复
6. 运行版面规整（带自检回滚）
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SVG_DIR = ROOT / "docs" / "diagrams"
PY = ROOT / ".venv" / "Scripts" / "python.exe"

MIGRATED = [
    "agent-loop",
    "capstone-loop",
    "eval-threshold",
    "long-context",
    "quantization-flow",
    "rag-flow",
    "safety-layers",
]


def run(*args: str, cwd: Path | None = None) -> None:
    cmd = [str(PY), *args]
    result = subprocess.run(cmd, cwd=cwd or ROOT, capture_output=True, text=True)
    tail = (result.stdout or result.stderr).strip().splitlines()
    if result.returncode != 0:
        print(f"  ! {' '.join(args)} 失败", file=sys.stderr)
        print((result.stdout or "") + (result.stderr or ""), file=sys.stderr)
        raise SystemExit(1)
    print(f"  ✓ {' '.join(args[:2])} {tail[-1] if tail else ''}")


def main() -> int:
    print("1) 还原已跟踪图")
    subprocess.run(
        ["git", "checkout", "--", "docs/diagrams"],
        cwd=ROOT,
        check=True,
        capture_output=True,
    )

    print("2) 重建新图与迁移图")
    for script in (
        "build_new_diagrams.py",
        "build_diagrams_batch_a.py",
        "build_diagrams_batch_b.py",
        "build_diagrams_batch_c.py",
    ):
        run("scripts/audit/" + script)
    for name in MIGRATED:
        src = subprocess.run(
            ["git", "show", f"HEAD:docs/v1/assets/{name}.svg"],
            cwd=ROOT,
            check=True,
            capture_output=True,
        )
        (SVG_DIR / f"{name}.svg").write_bytes(src.stdout)
    print(f"  ✓ 图集共 {len(list(SVG_DIR.glob('*.svg')))} 张")

    print("3) 重放动画清理")
    for script in (
        "remove_opacity_animations.py",
        "remove_motion_animations.py",
        "remove_motion_inline.py",
        "remove_looping_animations.py",
        "restore_flow_animation.py",
    ):
        run("scripts/audit/" + script)

    print("4) 无障碍名与遗留动效")
    run("scripts/audit/fix_accessibility_and_motion.py")

    print("5) 语义修复")
    run("scripts/audit/replay_semantic_fixes.py")

    print("6) 版面规整")
    run("scripts/audit/normalize_layout.py", "--apply")

    print("\n完成")
    return 0


if __name__ == "__main__":
    sys.exit(main())
