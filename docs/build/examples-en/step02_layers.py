"""
Step 2 example: guard the dependency direction with one check.

Usage:
    uv run python docs/build/examples-en/step02_layers.py

The example uses a virtual directory tree: entry → application → core; arrows may only point down.
The script checks two trees (one clean, one with a deliberate reverse import) to prove the checker really catches violations.
"""

from __future__ import annotations

import re

# A smaller layer number is lower; dependencies may only point from higher layers to lower layers
LAYERS = {"core": 0, "app": 1, "entry": 2}

CLEAN = {
    "core/config.py": ["import json"],
    "core/hardware.py": ["from core.config import load"],
    "app/data.py": ["from core.config import load"],
    "app/training.py": ["from core.hardware import plan", "from app.data import batches"],
    "entry/cli.py": ["from app.training import train"],
}

BROKEN = dict(CLEAN)
# Deliberately make the core layer depend on the application layer: core imports app
BROKEN["core/config.py"] = ["from app.training import Trainer"]

IMPORT_RE = re.compile(r"^(?:from|import)\s+([\w.]+)")


def module_path(statement: str) -> str | None:
    match = IMPORT_RE.match(statement.strip())
    if not match:
        return None
    target = match.group(1)
    return target.replace(".", "/") + ".py"


def layer_of(path: str) -> int | None:
    head = path.split("/", 1)[0]
    return LAYERS.get(head)


def find_violations(tree: dict[str, list[str]]) -> list[tuple[str, str, str]]:
    """Return [(source file, imported file, explanation)]."""
    violations = []
    for source, statements in tree.items():
        source_layer = layer_of(source)
        if source_layer is None:
            continue
        for statement in statements:
            target = module_path(statement)
            if target is None or target not in tree:
                continue
            target_layer = layer_of(target)
            if target_layer is None:
                continue
            if target_layer > source_layer:
                reason = (
                    "the core layer must not depend on the application layer; "
                    "move shared types down to core"
                    if source_layer == 0
                    else "the application layer must not depend on an upper layer"
                )
                violations.append((source, target, reason))
    return violations


def render(name: str, tree: dict[str, list[str]]) -> int:
    violations = find_violations(tree)
    print(f"[{name}] {len(tree)} files, {len(violations)} violations")
    for source, target, reason in violations:
        print(f"  ✗ {source} → {target} ({reason})")
    if not violations:
        print("  ✅ Dependency direction is correct")
    print()
    return len(violations)


def main() -> int:
    print("=" * 62)
    print("  Step 2: Layering check")
    print("=" * 62)
    print()

    clean = render("clean tree", CLEAN)
    broken = render("reverse-dependency tree", BROKEN)

    assert clean == 0, "The clean tree should have no violations"
    assert broken == 1, f"The reverse-dependency tree should report 1 violation, got {broken}"
    assert any(source == "core/config.py" for source, _, _ in find_violations(BROKEN))

    print("✅ Checker works: the clean tree passes and the reverse import is caught")
    print("   In a real project, this check is a pytest case (tests/test_package_layers.py)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
