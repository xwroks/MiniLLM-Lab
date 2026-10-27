"""SSE 流式协议与资源清理测试。"""

from __future__ import annotations

import json
import sys
from pathlib import Path

from fastapi.testclient import TestClient

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class TrackingIterator:
    def __init__(self):
        from llm_lab.inference import GenerationChunk

        self.values = iter(
            [
                GenerationChunk("你", 1),
                GenerationChunk("好", 2),
                GenerationChunk("", finish_reason="stop"),
            ]
        )
        self.closed = False

    def __iter__(self):
        return self

    def __next__(self):
        return next(self.values)

    def close(self):
        self.closed = True


class StreamEngine:
    def __init__(self):
        self.iterator = None

    def stream(self, request):
        self.iterator = TrackingIterator()
        return self.iterator


def test_sse_protocol_and_generator_cleanup():
    from llm_lab.api import create_app

    engine = StreamEngine()
    client = TestClient(create_app(engine, "tiny"))
    response = client.post(
        "/v1/chat/completions",
        json={
            "messages": [{"role": "user", "content": "你好"}],
            "stream": True,
        },
    )
    assert response.status_code == 200
    data_lines = [line[6:] for line in response.text.splitlines() if line.startswith("data: ")]
    assert data_lines[-1] == "[DONE]"
    chunks = [json.loads(line) for line in data_lines[:-1]]
    assert chunks[0]["choices"][0]["delta"] == {"role": "assistant"}
    assert "".join(chunk["choices"][0]["delta"].get("content", "") for chunk in chunks) == "你好"
    assert chunks[-1]["choices"][0]["finish_reason"] == "stop"
    assert engine.iterator.closed is True


def test_stream_failure_is_sanitized_and_slot_is_reusable():
    from llm_lab.api import create_app
    from llm_lab.inference import GenerationChunk

    class Failing:
        def __init__(self):
            self.calls = 0

        def stream(self, request):
            self.calls += 1
            if self.calls == 1:

                def broken():
                    yield GenerationChunk("首", 1)
                    raise RuntimeError("secret traceback")

                return broken()
            return iter([GenerationChunk("次", 2), GenerationChunk("", finish_reason="stop")])

    engine = Failing()
    client = TestClient(create_app(engine, "tiny", max_concurrency=1))
    first = client.post(
        "/v1/chat/completions",
        json={"messages": [{"role": "user", "content": "x"}], "stream": True},
    )
    assert '"error"' in first.text
    assert "traceback" not in first.text
    second = client.post(
        "/v1/chat/completions",
        json={"messages": [{"role": "user", "content": "x"}], "stream": True},
    )
    assert "次" in second.text and second.text.rstrip().endswith("data: [DONE]")


if __name__ == "__main__":
    tests = [
        test_sse_protocol_and_generator_cleanup,
        test_stream_failure_is_sanitized_and_slot_is_reusable,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} streaming API tests")
