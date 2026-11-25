"""
Lab 10: N-gram 语言模型——大模型的祖先

实验目标：
- 理解语言模型：预测下一个词的概率
- 学会 Unigram / Bigram / Trigram
- 用统计方法实现一个简单的语言模型
- 用验证集困惑度体会「n 不是越大越好」
- 理解 N-gram 的局限（无法处理长距离依赖）

用法：
    uv run python labs/10_ngram.py
"""

import math
from collections import defaultdict

from _common import banner, check, configure_console_output, expect, key_points, next_step


def main():
    configure_console_output()
    banner("Lab 10: N-gram 语言模型")
    print("统计语言模型时代，N-gram 是代表性方法，也是理解大模型的起点。")
    print()

    # [1] 什么是语言模型
    print("[1] 什么是语言模型？")
    print()
    print("  语言模型的任务：给定前面的词，预测下一个词的概率。")
    print("  P(下一个词 | 前面的词)")
    print()
    print("  例如：P(能 | 人工智) 应该很高，P(吃 | 人工智) 应该很低。")
    print()

    # [2] Unigram
    print("[2] Unigram——只看词本身的频率")
    print()
    corpus = ["我", "喜欢", "吃", "苹果", "我", "喜欢", "吃", "香蕉", "他", "喜欢", "苹果"]
    unigram = defaultdict(int)
    for word in corpus:
        unigram[word] += 1
    total = len(corpus)
    print(f"  语料: {' '.join(corpus)}")
    print("  词频:")
    for word, count in sorted(unigram.items(), key=lambda x: -x[1]):
        print(f"    {word}: {count}次, 概率={count / total:.2%}")
    print()
    print("  Unigram 不考虑上下文，只看词本身出现频率。")
    print("  问题：无法区分我喜欢吃 和 他喜欢吃。")
    print()

    # [3] Bigram
    print("[3] Bigram——看前一个词")
    print()
    bigram = defaultdict(lambda: defaultdict(int))
    for i in range(len(corpus) - 1):
        bigram[corpus[i]][corpus[i + 1]] += 1

    print("  Bigram 统计（前一个词 → 下一个词）:")
    for prev, nexts in bigram.items():
        total_prev = sum(nexts.values())
        next_str = ", ".join(
            f"{w}({c}/{total_prev}={c / total_prev:.0%})" for w, c in nexts.items()
        )
        print(f"    {prev} → {next_str}")
    print()
    print("  预测: P(吃 | 喜欢) = 2/3 = 67%")
    print("  比 Unigram 聪明了，会看上下文了！")
    print()
    # 硬编码的预测值必须与真实统计一致
    check(
        bigram["喜欢"]["吃"] == 2 and sum(bigram["喜欢"].values()) == 3,
        "P(吃 | 喜欢) = 2/3 与语料统计一致",
    )

    # [4] Trigram
    print("[4] Trigram——看前两个词")
    print()
    trigram = defaultdict(lambda: defaultdict(int))
    for i in range(len(corpus) - 2):
        key = (corpus[i], corpus[i + 1])
        trigram[key][corpus[i + 2]] += 1

    print("  Trigram 统计（前两个词 → 下一个词）:")
    for prev, nexts in trigram.items():
        total_prev = sum(nexts.values())
        next_str = ", ".join(f"{w}({c}/{total_prev})" for w, c in nexts.items())
        print(f"    {' '.join(prev)} → {next_str}")
    print()
    print("  预测: P(苹果 | 喜欢 吃) = 1/2 = 50%")
    print("  Trigram 能看到两个词的上下文：同样的「吃」，前面是「喜欢」时")
    print("  苹果和香蕉各出现一次，所以单看这两个词仍然无法消歧——")
    print("  这正是 N-gram 的天花板：它只能数频次，不理解语义。")
    print()
    check(
        trigram[("喜欢", "吃")]["苹果"] == 1 and sum(trigram[("喜欢", "吃")].values()) == 2,
        "P(苹果 | 喜欢 吃) = 1/2 与语料统计一致",
    )
    check(
        len(trigram[("喜欢", "吃")]) == 2,
        "「喜欢 吃」后面有苹果/香蕉两种可能，说明更长的上下文并未消歧",
    )

    # [5] N-gram 的局限
    print("[5] N-gram 的局限")
    print()
    print("  1. 数据稀疏：N越大，组合越多，很多组合从没出现过")
    print("     比如 我 昨天 在 学校 吃 后面接什么？语料里可能没有")
    print()
    print("  2. 无法理解长距离依赖：")
    print("     句子开头的主语，可能影响句子末尾的动词")
    print("     N-gram 只能看前 N-1 个词，看不到那么远")
    print()
    print("  3. 无法理解词义相似：")
    print("     吃苹果 和 吃香蕉，N-gram 认为完全不同")
    print("     但神经网络知道苹果和香蕉都是水果")
    print()

    # [6] 用验证集困惑度选 n
    print("[6] 用验证集困惑度选 n")
    print()
    print("  上下文越长，条件事件越稀疏；n 是否更好，要看验证集困惑度。")
    print("  验证句: 我 喜欢 吃 梨（「梨」在训练语料里没出现）")
    print()
    val = ["我", "喜欢", "吃", "梨"]
    vocab_size = len(set(corpus) | set(val))
    print(f"  统一词表（训练 ∪ 验证）大小: {vocab_size}")
    print("  平滑口径：add-one，(count + 1) / (上下文计数 + V)；")
    print("  上下文不足或从未见过时按空上下文处理，概率 1/V。")
    print()

    def ngram_counts(order):
        counts = defaultdict(lambda: defaultdict(int))
        for i in range(len(corpus) - order + 1):
            context = () if order == 1 else tuple(corpus[i : i + order - 1])
            counts[context][corpus[i + order - 1]] += 1
        return counts

    def validation_ppl(order):
        counts = ngram_counts(order)
        log_prob = 0.0
        for i, word in enumerate(val):
            if order == 1:
                context = ()
            elif i >= order - 1:
                context = tuple(val[i - order + 1 : i])
            else:
                context = None
            if context is None:
                prob = 1 / vocab_size
            else:
                seen = counts.get(context, {})
                total = sum(seen.values())
                prob = (seen.get(word, 0) + 1) / (total + vocab_size)
            log_prob += math.log(prob)
        return math.exp(-log_prob / len(val))

    ppl_by_order = {order: validation_ppl(order) for order in (1, 2, 3)}
    names = {1: "Unigram", 2: "Bigram", 3: "Trigram"}
    for order, ppl in ppl_by_order.items():
        print(f"  {names[order]:<8} 验证集困惑度: {ppl:.2f}")
    print()
    check(
        ppl_by_order[2] < ppl_by_order[3],
        "验证集困惑度 Bigram < Trigram：n 更大不一定更好",
    )
    print("  结论：n 由验证集困惑度决定，而不是「上下文越长越准」。")
    print("  训练集计数会随 n 增大而变稀疏，训练困惑度下降不代表验证泛化更好。")
    print()

    # [7] 从 N-gram 到大模型
    print("[7] 从 N-gram 到大模型")
    print()
    print("  N-gram 的思路和大模型完全一样：都是预测下一个词。")
    print("  区别在于：")
    print()
    print("  N-gram: 用统计表存概率，表的大小随 N 指数增长")
    print("  大模型: 用神经网络算概率，参数共享，能泛化")
    print()
    print("  大模型的注意力机制（Lab 13）解决了长距离依赖问题，")
    print("  词向量（Lab 11）解决了词义相似性问题。")
    print()

    # 自检
    expect(
        [
            "语言模型 = 预测下一个词的概率",
            "Unigram 不看上下文，Bigram 看前1个，Trigram 看前2个",
            "N 越大上下文越长，但组合越稀疏；要看验证集困惑度选 N",
            "N-gram 无法处理长距离依赖和词义相似性",
        ]
    )
    key_points(
        [
            "大模型和 N-gram 做的是同一件事",
            "大模型用神经网络替代了统计表",
            "理解 N-gram 是理解大模型的第一步",
        ]
    )
    print()
    next_step("跑 labs/11_word_embedding.py，看看词怎么变成向量")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：Unigram / Bigram / Trigram 的统计与平滑对照。

    口径与正文 [2][3][4] 一致：同一份语料、同一套计数；
    平滑用正文说的「加 1 平滑」：(count + 1) / (总数 + 词表大小)。
    """
    corpus = ["我", "喜欢", "吃", "苹果", "我", "喜欢", "吃", "香蕉", "他", "喜欢", "苹果"]
    unigram = defaultdict(int)
    for word in corpus:
        unigram[word] += 1
    bigram = defaultdict(lambda: defaultdict(int))
    for i in range(len(corpus) - 1):
        bigram[corpus[i]][corpus[i + 1]] += 1
    trigram = defaultdict(lambda: defaultdict(int))
    for i in range(len(corpus) - 2):
        trigram[(corpus[i], corpus[i + 1])][corpus[i + 2]] += 1

    vocab = len(unigram)
    after = ["吃", "苹果", "香蕉", "梨"]  # 「梨」是语料里没出现过的候选
    counts = [bigram["喜欢"].get(word, 0) for word in after]
    total = sum(bigram["喜欢"].values())
    raw = [count / total for count in counts]
    add_one = [(count + 1) / (total + vocab) for count in counts]

    return {
        "id": chart_id or "ngram-window",
        "corpus": corpus,
        "unigram": dict(unigram),
        "bigram_next": dict(bigram["喜欢"]),
        "trigram_next": dict(trigram[("喜欢", "吃")]),
        "vocab_size": vocab,
        "smoothing": {
            "candidates": after,
            "counts": counts,
            "raw": [round(value, 6) for value in raw],
            "add_one": [round(value, 6) for value in add_one],
        },
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """在 `corpus` 末尾追加 `"我", "喜欢", "吃", "梨"` 四个词"""
EXPECT = """Bigram/Trigram 概率表变化，稀疏性仍在"""
