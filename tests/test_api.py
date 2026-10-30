"""Chat Completions 非流式 API 测试。"""

from __future__ import annotations

import sys
from pathlib import Path

from fastapi.testclient import TestClient

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class FakeEngine:
    def generate(self, request):
        from llm_lab.inference import GenerationResult

        assert request.messages[-1]["content"] == "你好"
        return GenerationResult("世界", [10, 11], 5, 2, "stop")


def test_health_and_non_streaming_response():
    from llm_lab import __version__
    from llm_lab.api import create_app

    client = TestClient(create_app(FakeEngine(), "tiny-model"))
    assert client.get("/health").json() == {
        "status": "ok",
        "model": "tiny-model",
        "version": __version__,
        "max_concurrency": 1,
    }
    response = client.post(
        "/v1/chat/completions",
        json={
            "model": "ignored-client-name",
            "messages": [{"role": "user", "content": "你好"}],
            "max_tokens": 8,
        },
    )
    assert response.status_code == 200
    body = response.json()
    assert body["model"] == "tiny-model"
    assert body["choices"][0]["message"] == {"role": "assistant", "content": "世界"}
    assert body["choices"][0]["finish_reason"] == "stop"
    assert body["usage"] == {"prompt_tokens": 5, "completion_tokens": 2, "total_tokens": 7}


def test_schema_rejects_invalid_requests_and_tolerates_unknown_fields():
    from llm_lab.api import create_app

    client = TestClient(create_app(FakeEngine(), "tiny-model"))
    invalid = [
        {"messages": []},
        {"messages": [{"role": "tool", "content": "x"}]},
        {"messages": [{"role": "user", "content": ""}]},
        {"messages": [{"role": "user", "content": "x"}], "temperature": 2.1},
        {"messages": [{"role": "user", "content": "x"}], "top_p": 0},
        {"messages": [{"role": "user", "content": "x"}], "max_tokens": 0},
    ]
    for payload in invalid:
        assert client.post("/v1/chat/completions", json=payload).status_code == 422

    # 外部客户端常带 frequency_penalty / tools 等本项目不支持的参数:
    # 公开兼容端点选择忽略未知字段(对外宽松),而不是 422 拒绝
    tolerated = client.post(
        "/v1/chat/completions",
        json={
            "messages": [{"role": "user", "content": "你好"}],
            "frequency_penalty": 0.5,
            "tools": [],
            "unknown": True,
        },
    )
    assert tolerated.status_code == 200


def test_generation_value_error_maps_to_400():
    from llm_lab.api import create_app

    class FailingEngine:
        def generate(self, request):
            raise ValueError("上下文过长")

    response = TestClient(create_app(FailingEngine(), "tiny")).post(
        "/v1/chat/completions",
        json={"messages": [{"role": "user", "content": "太长"}]},
    )
    assert response.status_code == 400
    assert response.json()["detail"] == "上下文过长"


if __name__ == "__main__":
    tests = [
        test_health_and_non_streaming_response,
        test_schema_rejects_invalid_requests_and_tolerates_unknown_fields,
        test_generation_value_error_maps_to_400,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} API tests")
