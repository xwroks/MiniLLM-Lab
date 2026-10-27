"""不依赖网络和 GPU 的核心链路集成测试。"""

from __future__ import annotations

import sys
import tempfile
from pathlib import Path

import torch
from fastapi.testclient import TestClient
from transformers import AutoTokenizer

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_train_resume_evaluate_generate_and_api_on_cpu():
    from llm_lab.api import create_app
    from llm_lab.evaluation import Evaluator
    from llm_lab.inference import GenerationEngine, GenerationRequest
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM
    from llm_lab.training import (
        CheckpointCompatibility,
        CheckpointManager,
        PretrainStrategy,
        Trainer,
    )

    torch.manual_seed(7)
    tokenizer = AutoTokenizer.from_pretrained(str(ROOT_DIR / "llm_lab" / "model"))
    model = LLMForCausalLM(
        LLMConfig(
            hidden_size=16,
            num_layers=1,
            num_heads=2,
            num_kv_heads=1,
            vocab_size=len(tokenizer),
            max_seq_len=64,
        )
    )
    batches = [
        (torch.tensor([[1, 4, 5, 2]]), torch.tensor([[-100, 4, 5, 2]])),
        (torch.tensor([[1, 6, 7, 2]]), torch.tensor([[-100, 6, 7, 2]])),
    ]
    compatibility = CheckpointCompatibility("cfg", "tok", "data", "pretrain")
    with tempfile.TemporaryDirectory() as directory:
        manager = CheckpointManager(Path(directory) / "checkpoints")
        optimizer = torch.optim.AdamW(model.parameters(), lr=1e-3)
        first = Trainer(
            model,
            optimizer,
            None,
            PretrainStrategy(),
            batches,
            manager,
            compatibility,
            epochs=1,
            device="cpu",
        ).fit(max_updates=1)
        assert first.state.status == "interrupted"

        optimizer2 = torch.optim.AdamW(model.parameters(), lr=1e-3)
        resumed = Trainer(
            model,
            optimizer2,
            None,
            PretrainStrategy(),
            batches,
            manager,
            compatibility,
            epochs=1,
            device="cpu",
        ).fit(resume_from=manager.latest_path())
        assert resumed.state.status == "completed"

        evaluated = Evaluator(Path(directory) / "evaluation").evaluate(
            model, batches, PretrainStrategy()
        )
        assert evaluated.metrics["loss"] > 0
        engine = GenerationEngine(model, tokenizer)
        generated = engine.generate(GenerationRequest(prompt="你好", max_tokens=2, seed=3))
        assert generated.completion_tokens <= 2

        client = TestClient(create_app(engine, "tiny-cpu"))
        response = client.post(
            "/v1/chat/completions",
            json={
                "messages": [{"role": "user", "content": "你好"}],
                "max_tokens": 1,
            },
        )
        assert response.status_code == 200
        assert response.json()["usage"]["completion_tokens"] <= 1


if __name__ == "__main__":
    test_train_resume_evaluate_generate_and_api_on_cpu()
    print("[PASS] CPU end-to-end core path")
