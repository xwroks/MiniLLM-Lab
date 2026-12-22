"""术语一致性审计：双语术语数据源、章节术语卡与正文规范用词。

检查范围：
1. ``docs/v1/data/glossary.json`` 结构完整、ID/术语唯一、双语字段齐全、关联引用有效；
2. ``chapter_terms`` 覆盖全部章节，且每章恰好 5 个不重复术语；
3. 每章「本章术语卡」与 ``chapter_terms`` 一一对应，并链接到词典页锚点；
4. 正文与图注不再使用已规定的核心术语中文替代词（代码、SVG、标题与术语卡除外）；
5. 中文版章节主标题遵循中文优先、`主题：一句话说明` 的写法，避免单独名词标题。
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v1" / "content"
GLOSSARY_DATA = ROOT / "docs" / "v1" / "data" / "glossary.json"
CJK = re.compile(r"[\u3400-\u4dbf\u4e00-\u9fff]")
FENCED = re.compile(r"```.*?```", re.S)
SVG = re.compile(r"<svg\b.*?</svg>", re.S | re.I)
INLINE_CODE = re.compile(r"`[^`\n]+`")
HTML_TAG = re.compile(r"<[^>]+>")
LINK_URL = re.compile(r"\]\([^)]*\)")

# 正文中不再作为主词使用的中文替代；术语卡与代码/图表属性不在检查范围。
FORBIDDEN_SUBSTITUTES = {
    "损失函数": "Loss",
    "交叉熵": "Cross-Entropy",
    "困惑度": "Perplexity",
    "反向传播": "Backpropagation",
    "计算图": "Computation Graph",
    "学习率": "Learning Rate",
    "过拟合": "Overfitting",
    "全连接层": "Fully Connected Layer",
    "词元": "Token",
    "分词器": "Tokenizer",
    "词表": "Vocabulary",
    "位置编码": "Positional Encoding",
    "上下文窗口": "Context Window",
    "注意力": "Attention",
    "因果掩码": "Causal Mask",
    "残差连接": "Residual Connection",
    "层归一化": "LayerNorm",
    "前馈网络": "FFN",
    "预训练": "Pretraining",
    "微调": "Fine-Tuning",
    "监督微调": "SFT",
    "偏好对齐": "Alignment",
    "奖励模型": "Reward Model",
    "规模定律": "Scaling Law",
    "混合专家": "MoE",
    "低秩适配": "LoRA",
    "键值缓存": "KV Cache",
    "检索增强生成": "RAG",
    "切块": "Chunking",
    "智能体": "Agent",
    "工具调用": "Tool Calling",
    "提示注入": "Prompt Injection",
    "红队": "Red Teaming",
    "幻觉": "Hallucination",
    "多模态": "Multimodal",
}


def chapter_ids() -> list[str]:
    ids = []
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        match = re.search(r"^id:\s*(\S+)\s*$", text, flags=re.M)
        if not match:
            raise ValueError(f"{path.name}: frontmatter 缺 id")
        ids.append(match.group(1))
    return ids


def strip_prose(text: str) -> str:
    """去掉 frontmatter、标题、术语卡、代码、SVG 与 HTML 后的正文。"""
    body = text.split("---", 2)[2] if text.startswith("---") else text
    body = re.sub(r"^## 本章术语卡\n.*?(?=^## |\Z)", "", body, flags=re.S | re.M)
    body = re.sub(r"(?m)^#{1,6} .*$", "", body)
    body = FENCED.sub("", body)
    body = SVG.sub("", body)
    body = INLINE_CODE.sub("", body)
    body = LINK_URL.sub("]", body)
    body = HTML_TAG.sub("", body)
    return body


def main() -> int:
    problems: list[str] = []
    data = json.loads(GLOSSARY_DATA.read_text(encoding="utf-8"))
    entries = data.get("entries", [])
    chapter_terms = data.get("chapter_terms", {})
    if not entries:
        problems.append("glossary.json 缺少 entries")
    by_id = {entry["id"]: entry for entry in entries}
    if len(by_id) != len(entries):
        problems.append("glossary.json 有重复 ID")
    terms = [entry["term"] for entry in entries]
    if len(terms) != len(set(terms)):
        problems.append("glossary.json 有重复主术语")

    levels = set(data.get("level_labels", {}))
    categories = set(data.get("category_labels", {}))
    if len(categories) != 8:
        problems.append(f"glossary.json 分类数量异常: {len(categories)}")

    for entry in entries:
        eid = entry.get("id", "<missing>")
        for key in (
            "id",
            "term",
            "aliases",
            "category",
            "level",
            "chapters",
            "related",
            "zh",
            "en",
        ):
            if key not in entry:
                problems.append(f"{eid}: 缺少字段 {key}")
        if entry.get("level") not in levels:
            problems.append(f"{eid}: 非法 level {entry.get('level')!r}")
        if entry.get("category") not in categories:
            problems.append(f"{eid}: 未登记分类 {entry.get('category')!r}")
        for loc in ("zh", "en"):
            section = entry.get(loc, {})
            for key in ("definition", "role"):
                if not str(section.get(key, "")).strip():
                    problems.append(f"{eid}: {loc}.{key} 为空")
            if loc == "en":
                joined = " ".join(
                    str(section.get(k, "")) for k in ("definition", "role", "pitfall")
                )
                if CJK.search(joined):
                    problems.append(f"{eid}: 英文字段含中文")
        for rid in entry.get("related", []):
            if rid not in by_id:
                problems.append(f"{eid}: related 引用了不存在术语 {rid}")

    ids = chapter_ids()
    if set(chapter_terms) != set(ids):
        missing = sorted(set(ids) - set(chapter_terms))
        extra = sorted(set(chapter_terms) - set(ids))
        problems.append(f"chapter_terms 章节集合不一致: 缺 {missing}，多 {extra}")

    total_cards = 0
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        cid_match = re.search(r"^id:\s*(\S+)\s*$", text, flags=re.M)
        if not cid_match:
            continue
        cid = cid_match.group(1)
        title_match = re.search(r"^title:\s*(.+?)\s*$", text, flags=re.M)
        if not title_match:
            problems.append(f"{path.name}: 缺少主标题")
        else:
            title = title_match.group(1).strip()
            if not CJK.search(title) or "：" not in title:
                problems.append(
                    f"{path.name}: 主标题需中文优先并使用「主题：一句话说明」写法，避免单独名词：{title}"
                )
        expected_ids = chapter_terms.get(cid, [])
        if len(expected_ids) != 5 or len(set(expected_ids)) != 5:
            problems.append(f"{path.name}: chapter_terms 需为 5 个不重复术语")
        for tid in expected_ids:
            if tid not in by_id:
                problems.append(f"{path.name}: chapter_terms 引用了不存在术语 {tid}")
        section = re.search(r"^## 本章术语卡\n(.*?)(?=^## |\Z)", text, flags=re.S | re.M)
        if not section:
            problems.append(f"{path.name}: 缺术语卡小节")
            continue
        cards = re.findall(
            r"^- \*\*(.+?)\*\*：(.*?)\[词典\]\(\.\./site/glossary\.html#term-([a-z0-9-]+)\)\s*$",
            section.group(1),
            flags=re.M,
        )
        total_cards += len(cards)
        card_ids = [card_id for _term, _body, card_id in cards]
        if card_ids != expected_ids:
            problems.append(
                f"{path.name}: 术语卡顺序/锚点与 chapter_terms 不一致: {card_ids} != {expected_ids}"
            )
        card_terms = [term for term, _body, _card_id in cards]
        if len(card_terms) != len(set(card_terms)):
            problems.append(f"{path.name}: 术语卡重复")
        for tid in card_ids:
            if tid not in by_id:
                problems.append(f"{path.name}: 术语卡锚点未登记 {tid}")
        if any(not body.strip() for _term, body, _card_id in cards):
            problems.append(f"{path.name}: 术语卡缺定义/作用说明")

        prose = strip_prose(text)
        for phrase, canonical in FORBIDDEN_SUBSTITUTES.items():
            if phrase in prose:
                line = text[: text.find(phrase)].count("\n") + 1
                problems.append(
                    f"{path.name}: 正文仍用中文替代「{phrase}」→ 请用 {canonical}（约第 {line} 行）"
                )

    if problems:
        for problem in problems:
            print(f"[TERM] {problem}")
        return 1
    print(
        f"OK: 术语体系检查通过（{len(entries)} 个双语术语，"
        f"{len(chapter_terms)} 章映射，{total_cards} 张术语卡）"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
