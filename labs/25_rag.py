"""Lab 25: RAG——先检索，再回答

实验目标：
- 用词袋向量做一个小型文档索引
- 用余弦相似度召回 Top-K 文档
- 观察“检索错了，后面全错”的连锁反应

用法：
    uv run python labs/25_rag.py
"""

import math
import sys
from collections import Counter
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


DOCUMENTS = [
    ("doc-1", "LLM-Lab 用 pretrain、SFT、DPO 三个阶段训练小模型。"),
    ("doc-2", "LoRA 冻结底座，只训练低秩矩阵 A 和 B。"),
    ("doc-3", "RAG 先从知识库检索文档，再把文档放进上下文。"),
    ("doc-4", "DPO 用 chosen/rejected 偏好对，不需要奖励模型。"),
    ("doc-5", "KV Cache 缓存历史 Key/Value，减少重复计算。"),
]


def tokenize(text: str) -> list[str]:
    return [token for token in text.lower().replace("，", " ").replace("。", " ").split() if token]


def vectorize(text: str, vocabulary: list[str]) -> list[float]:
    counts = Counter(tokenize(text))
    return [float(counts.get(word, 0)) for word in vocabulary]


def cosine(a: list[float], b: list[float]) -> float:
    dot = sum(x * y for x, y in zip(a, b))
    norm_a = math.sqrt(sum(x * x for x in a))
    norm_b = math.sqrt(sum(y * y for y in b))
    return dot / (norm_a * norm_b) if norm_a and norm_b else 0.0


def retrieve(query: str, top_k: int = 2) -> list[tuple[float, str, str]]:
    vocabulary = sorted({word for _, text in DOCUMENTS for word in tokenize(text)})
    query_vector = vectorize(query, vocabulary)
    scored = [
        (cosine(query_vector, vectorize(text, vocabulary)), doc_id, text)
        for doc_id, text in DOCUMENTS
    ]
    return sorted(scored, reverse=True)[:top_k]


def main():
    configure_console_output()
    print("=" * 62)
    print("  Lab 25: RAG 检索增强")
    print("=" * 62)
    print()
    queries = ["LoRA 怎么省参数？", "DPO 需要奖励模型吗？", "如何缓存历史 Key Value？"]
    for query in queries:
        print(f"  Query: {query}")
        for score, doc_id, text in retrieve(query):
            print(f"    {doc_id}  score={score:.3f}  {text}")
        print()
    print("结论：RAG 的上限首先由召回率决定；")
    print("      检索不到正确文档，生成模型只能凭空编造。")


if __name__ == "__main__":
    main()
