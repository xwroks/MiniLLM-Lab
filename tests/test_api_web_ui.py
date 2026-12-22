"""内置轻量聊天 WebUI 与流式 token 用量测试。"""

from __future__ import annotations

import json
import sys
from pathlib import Path

from fastapi.testclient import TestClient

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class StreamEngine:
    def count_prompt_tokens(self, request):
        return 5

    def stream(self, request):
        from llm_lab.inference import GenerationChunk

        yield GenerationChunk("你", 1)
        yield GenerationChunk("好", 2)
        yield GenerationChunk(
            "",
            finish_reason="stop",
            prompt_tokens=5,
            completion_tokens=2,
        )


def _sse_payloads(text: str):
    lines = [line[6:] for line in text.splitlines() if line.startswith("data: ")]
    assert lines[-1] == "[DONE]"
    return [json.loads(line) for line in lines[:-1]]


def test_root_serves_self_contained_chat_ui():
    from llm_lab.api import create_app

    client = TestClient(create_app(StreamEngine(), "tiny-ui"))
    response = client.get("/")
    assert response.status_code == 200
    assert response.headers["content-type"].startswith("text/html")
    assert response.headers["cache-control"] == "no-cache, must-revalidate"
    assert response.headers["x-content-type-options"] == "nosniff"
    assert response.headers["referrer-policy"] == "no-referrer"

    html = response.text
    for marker in [
        "MiniLLM-Lab · 轻量对话",
        'data-theme="dark"',
        "新建对话",
        "搜索会话",
        "导出全部",
        "清空记录",
        "重新生成",
        "停止生成",
        "systemPrompt",
        "max_tokens",
        "stream_options",
        "include_usage",
        "localStorage",
        "conversationUsage",
        "/v1/chat/completions",
    ]:
        assert marker in html, f"WebUI 缺少关键标记: {marker}"
    assert "<script src=" not in html
    assert '<link rel="stylesheet"' not in html

    # 页面路由不应影响既有健康检查与接口文档开关
    health = client.get("/health")
    assert health.status_code == 200
    assert health.json()["model"] == "tiny-ui"


def test_stream_usage_chunk_is_opt_in_and_totals_tokens():
    from llm_lab.api import create_app

    client = TestClient(create_app(StreamEngine(), "tiny-ui"))

    with_usage = client.post(
        "/v1/chat/completions",
        json={
            "messages": [{"role": "user", "content": "你好"}],
            "stream": True,
            "stream_options": {"include_usage": True},
        },
    )
    assert with_usage.status_code == 200
    chunks = _sse_payloads(with_usage.text)
    assert (
        "".join(
            chunk["choices"][0]["delta"].get("content", "") for chunk in chunks if chunk["choices"]
        )
        == "你好"
    )
    usage_chunk = chunks[-1]
    assert usage_chunk["choices"] == []
    assert usage_chunk["usage"] == {
        "prompt_tokens": 5,
        "completion_tokens": 2,
        "total_tokens": 7,
    }
    finish_chunk = chunks[-2]
    assert finish_chunk["choices"][0]["finish_reason"] == "stop"

    without_usage = client.post(
        "/v1/chat/completions",
        json={
            "messages": [{"role": "user", "content": "你好"}],
            "stream": True,
        },
    )
    assert without_usage.status_code == 200
    plain_chunks = _sse_payloads(without_usage.text)
    assert all("usage" not in chunk for chunk in plain_chunks)
    assert plain_chunks[-1]["choices"][0]["finish_reason"] == "stop"


if __name__ == "__main__":
    tests = [
        test_root_serves_self_contained_chat_ui,
        test_stream_usage_chunk_is_opt_in_and_totals_tokens,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} web UI API tests")
