"""
Step 6 example: resumable training (five-piece set + atomic write + bit-for-bit comparison).

Usage:
    uv run python docs/build/examples-en/step06_resume.py
"""

from __future__ import annotations

import hashlib
import tempfile
from pathlib import Path

import torch
import torch.nn as nn

SEED = 3
STEPS = 12
INTERRUPT_AT = 6
BATCH = 8
DATA_N = 64


def build_data():
    x = torch.linspace(-2.0, 2.0, DATA_N).unsqueeze(1)
    y = 3.0 * x - 1.5 + 0.1 * torch.sin(5.0 * x)
    batches = [(x[i : i + BATCH], y[i : i + BATCH]) for i in range(0, DATA_N, BATCH)]
    return batches


def build_model() -> nn.Module:
    return nn.Sequential(nn.Linear(1, 16), nn.Tanh(), nn.Dropout(0.1), nn.Linear(16, 1))


def make_optim(model: nn.Module):
    optimizer = torch.optim.SGD(model.parameters(), lr=0.01, momentum=0.9)
    scheduler = torch.optim.lr_scheduler.StepLR(optimizer, step_size=4, gamma=0.5)
    return optimizer, scheduler


def train_steps(model, optimizer, scheduler, batches, start: int, steps: int) -> list[float]:
    model.train()
    losses = []
    position = start
    for _ in range(steps):
        xb, yb = batches[position % len(batches)]
        loss = nn.functional.mse_loss(model(xb), yb)
        optimizer.zero_grad(set_to_none=True)
        loss.backward()
        optimizer.step()
        scheduler.step()
        losses.append(round(float(loss.detach()), 8))
        position += 1
    return losses


def data_fingerprint(batches) -> str:
    digest = hashlib.sha256()
    for xb, yb in batches:
        digest.update(xb.numpy().tobytes())
        digest.update(yb.numpy().tobytes())
    return digest.hexdigest()[:10]


def save(path: Path, model, optimizer, scheduler, position: int, step: int, fingerprint: str):
    payload = {
        "model": model.state_dict(),
        "optimizer": optimizer.state_dict(),
        "scheduler": scheduler.state_dict(),
        "rng": torch.get_rng_state(),
        "position": position,
        "step": step,
        "fingerprint": fingerprint,
    }
    temporary = path.with_name(path.name + ".tmp")
    torch.save(payload, temporary)
    temporary.replace(path)


def load(path: Path, expected: str):
    payload = torch.load(path, map_location="cpu", weights_only=True)
    if payload.get("fingerprint") != expected:
        raise ValueError("Fingerprint mismatch; refusing to load")
    return payload


def main() -> int:
    print("=" * 62)
    print("  Step 6: Resumability")
    print("=" * 62)
    print()

    batches = build_data()
    fingerprint = data_fingerprint(batches)

    # [1] Baseline: 12 steps in one go
    torch.manual_seed(SEED)
    base_model = build_model()
    base_opt, base_sched = make_optim(base_model)
    baseline = train_steps(base_model, base_opt, base_sched, batches, 0, STEPS)
    print(f"[1] Baseline loss: {baseline[0]:.6f} → {baseline[-1]:.6f}")

    # [2] Save halfway through
    torch.manual_seed(SEED)
    model = build_model()
    opt, sched = make_optim(model)
    train_steps(model, opt, sched, batches, 0, INTERRUPT_AT)

    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "step6.pth"
        save(path, model, opt, sched, INTERRUPT_AT, INTERRUPT_AT, fingerprint)
        print(f"[2] Checkpoint {path.stat().st_size / 1024:.0f} KB (five-piece set + fingerprint)")

        # [3] Resume and finish
        payload = load(path, fingerprint)
        # Deliberately wrong seed, proving recovery relies on the RNG inside the checkpoint
        torch.manual_seed(999)
        resumed_model = build_model()
        resumed_model.load_state_dict(payload["model"])
        resumed_opt, resumed_sched = make_optim(resumed_model)
        resumed_opt.load_state_dict(payload["optimizer"])
        resumed_sched.load_state_dict(payload["scheduler"])
        torch.set_rng_state(payload["rng"])

        resumed = train_steps(
            resumed_model,
            resumed_opt,
            resumed_sched,
            batches,
            payload["position"],
            STEPS - INTERRUPT_AT,
        )

        deltas = [abs(a - b) for a, b in zip(baseline[INTERRUPT_AT:], resumed, strict=True)]
        max_delta = max(deltas)
        print(f"[3] Resume vs continuous: max diff {max_delta:.2e}")
        assert max_delta < 1e-8, "Resuming should match step by step"

        # [4] Counterexample: restore only the model weights
        partial = build_model()
        partial.load_state_dict(payload["model"])
        partial_opt, partial_sched = make_optim(partial)
        torch.manual_seed(123)
        partial_losses = train_steps(
            partial, partial_opt, partial_sched, batches, payload["position"], 3
        )
        partial_delta = max(
            abs(a - b) for a, b in zip(baseline[INTERRUPT_AT:][:3], partial_losses, strict=True)
        )
        print(f"[4] Weights only: first-step deviation {partial_delta:.2e}")
        assert partial_delta > 1e-3, "Omitting optimizer/scheduler/RNG should diverge"

        # [5] Fingerprint guard
        rejected = False
        try:
            load(path, "deadbeef00")
        except ValueError:
            rejected = True
        print(f"[5] Fingerprint mismatch: {'load refused' if rejected else 'unexpectedly passed'}")
        assert rejected

    print()
    print(
        "✅ Resumability passed: five-piece set complete, atomic write, "
        "bit-for-bit match, fingerprint guard works"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
