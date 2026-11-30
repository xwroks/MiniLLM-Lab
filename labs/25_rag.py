"""Lab 25: RAG——召回、重排、带引用生成

实验目标：
- 用字符 bigram + 词袋做一个小型中文文档索引
- 用余弦相似度召回 Top-K，再用 rerank 重排
- 让 generate 使用所有过阈值的证据块，并给每个块标注来源
- 观察“召回错了，后面全错”“候选不够时重排救不回来”和“没有依据就拒答”

边界说明：本实验的“向量”是词表计数（单字 + 字符 bigram）的词面向量，
rerank 是词面覆盖率 + 标题命中，不是神经 embedding，也不是 cross-encoder。
它用来演示检索/重排/拒答的控制流，不代表生产 embedding 模型的能力。

用法：
    uv run python labs/25_rag.py
"""

import math
import re
from collections import Counter

from _common import configure_console_output

DOCUMENTS = [
    {
        "id": "doc-1",
        "title": "训练流程",
        "text": "MiniLLM-Lab 用 pretrain、SFT、DPO 三个阶段训练小模型。",
    },
    {
        "id": "doc-2",
        "title": "LoRA",
        "text": "LoRA 冻结底座，只训练低秩矩阵 A 和 B，因此参数量和显存占用更小。",
    },
    {
        "id": "doc-3",
        "title": "RAG",
        "text": "RAG 先从知识库检索文档，再把文档放进上下文，并给出来源引用。",
    },
    {
        "id": "doc-4",
        "title": "DPO",
        "text": "DPO 用 chosen/rejected 偏好对，不需要单独训练奖励模型。",
    },
    {"id": "doc-5", "title": "KV Cache", "text": "KV Cache 缓存历史 Key/Value，减少重复计算。"},
    {"id": "doc-6", "title": "SFT", "text": "SFT 用指令-回答对微调模型，只对回答部分计算 loss。"},
    {"id": "doc-7", "title": "量化", "text": "量化把 fp16 权重压到 int8 或 4bit，用更小显存推理。"},
    {
        "id": "doc-8",
        "title": "Agent",
        "text": "Agent 通过工具调用完成计算和查询，失败时把错误作为观察。",
    },
]


def tokenize(text: str) -> list[str]:
    """中文没有空格，按单字 + 相邻 bigram 切；英文数字按词切。"""
    text = text.lower()
    words = re.findall(r"[a-z0-9]+", text)
    chars = re.findall(r"[一-鿿]", text)
    bigrams = ["".join(pair) for pair in zip(chars, chars[1:])]
    return words + chars + bigrams


def vectorize(text: str, vocabulary: list[str]) -> list[float]:
    counts = Counter(tokenize(text))
    return [float(counts.get(word, 0)) for word in vocabulary]


def cosine(a: list[float], b: list[float]) -> float:
    dot = sum(x * y for x, y in zip(a, b))
    norm_a = math.sqrt(sum(x * x for x in a))
    norm_b = math.sqrt(sum(y * y for y in b))
    return dot / (norm_a * norm_b) if norm_a and norm_b else 0.0


def retrieve(query: str, top_k: int = 3) -> list[tuple[float, dict]]:
    corpus = [document["title"] + " " + document["text"] for document in DOCUMENTS]
    vocabulary = sorted({token for text in corpus for token in tokenize(text)})
    query_vector = vectorize(query, vocabulary)
    scored = [
        (cosine(query_vector, vectorize(text, vocabulary)), document)
        for text, document in zip(corpus, DOCUMENTS)
    ]
    return sorted(scored, key=lambda pair: pair[0], reverse=True)[:top_k]


def terms(text: str) -> set[str]:
    """只保留有信息的词：英文词和中文 bigram，丢掉单字噪声。"""
    return {token for token in tokenize(text) if len(token) > 1}


def rerank(query: str, candidates: list[tuple[float, dict]]) -> list[tuple[float, dict]]:
    """用“词面覆盖率 + 标题命中”模拟 cross-encoder 重排。"""
    query_terms = terms(query)
    rescored = []
    for recall_score, document in candidates:
        doc_terms = terms(document["title"] + " " + document["text"])
        coverage = len(query_terms & doc_terms) / max(len(query_terms), 1)
        title_bonus = 0.5 if terms(document["title"]) & query_terms else 0.0
        rescored.append((coverage + title_bonus, document, recall_score))
    return sorted(rescored, key=lambda item: item[0], reverse=True)


def select_evidence(
    reranked: list[tuple[float, dict]], threshold: float = 0.25
) -> list[tuple[float, dict, float]]:
    """保留所有 rerank 分数达到阈值的块，而不是只取第一条。"""
    return [item for item in reranked if item[0] >= threshold]


def answer(query: str, reranked: list[tuple[float, dict]], threshold: float = 0.25) -> dict:
    """按阈值组装证据集合，逐块标注来源；没有证据时拒答。"""
    evidence = select_evidence(reranked, threshold)
    evidence_ids = [document["id"] for _, document, _ in evidence]
    if not evidence:
        return {
            "answered": False,
            "evidence_ids": [],
            "citations": [],
            "text": "没有找到足够相关的依据，无法回答。请补充文档或换个问法。",
        }

    lines = [f"答案：根据检索到的 {len(evidence)} 块证据："]
    for score, document, _ in evidence:
        lines.append(f"- [{document['id']}]《{document['title']}》：{document['text']}")
    citations = "、".join(
        f"{document['id']}（rerank={score:.2f}）" for score, document, _ in evidence
    )
    lines.append(f"依据：{citations}")
    return {
        "answered": True,
        "evidence_ids": evidence_ids,
        "citations": evidence_ids,
        "text": "\n".join(lines),
    }


def generate(query: str, reranked: list[tuple[float, dict]], threshold: float = 0.25) -> dict:
    """按阈值生成回答；练习要求调整的就是这里的默认值。"""
    return answer(query, reranked, threshold)


def main():
    configure_console_output()
    print("=" * 66)
    print("  Lab 25: RAG 检索增强")
    print("=" * 66)
    print()
    print("  说明：本实验用词表计数（单字 + 字符 bigram）构造词面向量，")
    print("        rerank 是词面覆盖率 + 标题命中，不是神经 embedding/cross-encoder。")
    print()

    queries = [
        "LoRA 微调为什么省显存？",
        "DPO 需要奖励模型吗？",
        "如何缓存历史 Key Value？",
        "LoRA 和 DPO 有什么区别？",
        "怎么减少推理显存？",
        "今天北京的天气怎么样？",
    ]
    for query in queries:
        print(f"  Query: {query}")
        candidates = retrieve(query, top_k=3)
        print("  召回:")
        for score, document in candidates:
            print(f"    {document['id']}  score={score:.3f}  {document['title']}")

        reranked = rerank(query, candidates)
        print("  重排:")
        for score, document, recall_score in reranked:
            print(
                f"    {document['id']}  rerank={score:.2f}  (召回 {recall_score:.3f})  "
                f"{document['title']}"
            )

        result = generate(query, reranked)
        print(f"  生成（证据块 {len(result['evidence_ids'])} 个）:")
        for line in result["text"].splitlines():
            print(f"    {line}")
        print()

    print("  对比实验（阈值与 top_k 的真实差异）:")
    boundary = "怎么减少推理显存？"
    for top_k, threshold in ((1, 0.25), (3, 0.25), (5, 0.25), (5, 0.3), (5, 0.1)):
        candidates = retrieve(boundary, top_k=top_k)
        result = answer(boundary, rerank(boundary, candidates), threshold=threshold)
        print(
            f"    top_k={top_k} threshold={threshold:.2f} -> "
            f"证据={result['evidence_ids'] or '拒答'}"
        )
    print("  top_k 只扩大候选；能否形成多条证据由 rerank 分数和阈值共同决定。")
    print()

    print("结论：RAG 的上限首先由召回率决定；rerank 只能在候选里挑，")
    print("      候选里没有正确文档时，正确行为是拒答，而不是让模型编造。")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：召回与重排对同一批候选的两种排序。

    口径与正文一致：同一套 retrieve / rerank / 同一份语料，
    图上的名次与分数就是脚本跑出来的名次与分数。
    这里的向量仍是词表计数，不是神经 embedding；图只说明排序控制流。
    """
    query = "LoRA 微调为什么省显存？"
    corpus = [document["title"] + " " + document["text"] for document in DOCUMENTS]
    vocabulary = sorted({token for text in corpus for token in tokenize(text)})
    query_vector = vectorize(query, vocabulary)
    scored = [
        (cosine(query_vector, vectorize(text, vocabulary)), document)
        for text, document in zip(corpus, DOCUMENTS)
    ]
    scored.sort(key=lambda pair: pair[0], reverse=True)
    recall_order = [
        {"id": document["id"], "title": document["title"], "score": round(score, 6)}
        for score, document in scored
    ]
    reranked = rerank(query, [(score, document) for score, document in scored[:3]])
    rerank_order = [
        {"id": document["id"], "title": document["title"], "score": round(score, 6)}
        for score, document, _ in reranked
    ]
    return {
        "id": "rag-chunk-recall",
        "query": query,
        "recall_order": recall_order,
        "rerank_order": rerank_order,
        "recall_top3": [row["id"] for row in recall_order[:3]],
        "rerank_top1": rerank_order[0]["id"] if rerank_order else "",
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `top_k` 从 `3` 改成 `1` / `5`，或把 `threshold` 从 `0.25` 改成 `0.1` / `0.3`"""
EXPECT = """候选范围与证据集合变化：top_k 只改候选，阈值决定哪些块能进入回答"""
