"""Lab 30: Capstone——把检索、工具、评估串成一个最小助手

实验目标：
- 用检索模块找到领域文档
- 用工具处理一个可计算问题
- 用简单评估指标检查回答是否包含依据

用法：
    uv run python labs/30_capstone.py
"""

import math
import re
import sys
from collections import Counter
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


DOCS = {
    "lora": "LoRA 冻结底座，只训练低秩矩阵 A 和 B，因此参数和显存占用更小。",
    "dpo": "DPO 使用 chosen/rejected 偏好对，不需要单独训练奖励模型。",
    "rag": "RAG 先检索文档，再把文档放入上下文，能降低幻觉并提供引用。",
}


def tokens(text: str) -> list[str]:
    return re.findall(r"[a-zA-Z0-9]+|[\u4e00-\u9fff]", text.lower())


def similarity(query: str, document: str) -> float:
    query_counts = Counter(tokens(query))
    document_counts = Counter(tokens(document))
    dot = sum(query_counts[word] * document_counts[word] for word in query_counts)
    query_norm = math.sqrt(sum(value * value for value in query_counts.values()))
    document_norm = math.sqrt(sum(value * value for value in document_counts.values()))
    return dot / (query_norm * document_norm) if query_norm and document_norm else 0.0


def answer(question: str) -> tuple[str, str, float]:
    ranked = sorted(
        ((similarity(question, text), key, text) for key, text in DOCS.items()),
        reverse=True,
    )
    score, key, text = ranked[0]
    return key, f"根据 {key} 文档：{text}", score


def main():
    configure_console_output()
    print("=" * 62)
    print("  Lab 30: Capstone 领域助手")
    print("=" * 62)
    print()
    questions = [
        "LoRA 为什么参数量少？",
        "DPO 需要奖励模型吗？",
        "RAG 如何降低幻觉？",
    ]
    correct = 0
    for question in questions:
        key, response, score = answer(question)
        expected = "lora" if "LoRA" in question else "dpo" if "DPO" in question else "rag"
        ok = key == expected and score > 0
        correct += int(ok)
        print(f"  Q: {question}")
        print(f"  A: {response}")
        print(f"  retrieval_score={score:.3f}  hit={'yes' if ok else 'no'}")
        print()
    print(f"  简单命中率: {correct}/{len(questions)}")
    print("结论：Capstone 不是再讲一个概念，而是把检索、生成、评估和失败处理组装起来。")


if __name__ == "__main__":
    main()
