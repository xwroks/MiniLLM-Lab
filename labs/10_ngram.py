"""
Lab 10: N-gram 语言模型——大模型的祖先

实验目标：
- 理解语言模型：预测下一个词的概率
- 学会 Unigram / Bigram / Trigram
- 用统计方法实现一个简单的语言模型
- 理解 N-gram 的局限（无法处理长距离依赖）

用法：
    uv run python labs/10_ngram.py
"""

import sys
from pathlib import Path
from collections import defaultdict

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


def main():
    configure_console_output()
    print("=" * 60)
    print("  Lab 10: N-gram 语言模型")
    print("=" * 60)
    print()
    print("在神经网络出现之前，人们用统计方法做语言模型。")
    print("N-gram 就是最经典的方法，也是理解大模型的起点。")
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
    print(f"  词频:")
    for word, count in sorted(unigram.items(), key=lambda x: -x[1]):
        print(f"    {word}: {count}次, 概率={count/total:.2%}")
    print()
    print("  Unigram 不考虑上下文，只看词本身出现频率。")
    print("  问题：无法区分我喜欢吃 和 他喜欢吃。")
    print()

    # [3] Bigram
    print("[3] Bigram——看前一个词")
    print()
    bigram = defaultdict(lambda: defaultdict(int))
    for i in range(len(corpus) - 1):
        bigram[corpus[i]][corpus[i+1]] += 1

    print("  Bigram 统计（前一个词 → 下一个词）:")
    for prev, nexts in bigram.items():
        total_prev = sum(nexts.values())
        next_str = ", ".join(f"{w}({c}/{total_prev}={c/total_prev:.0%})" for w, c in nexts.items())
        print(f"    {prev} → {next_str}")
    print()
    print("  预测: P(吃 | 喜欢) = 2/3 = 67%")
    print("  比 Unigram 聪明了，会看上下文了！")
    print()

    # [4] Trigram
    print("[4] Trigram——看前两个词")
    print()
    trigram = defaultdict(lambda: defaultdict(int))
    for i in range(len(corpus) - 2):
        key = (corpus[i], corpus[i+1])
        trigram[key][corpus[i+2]] += 1

    print("  Trigram 统计（前两个词 → 下一个词）:")
    for prev, nexts in trigram.items():
        total_prev = sum(nexts.values())
        next_str = ", ".join(f"{w}({c}/{total_prev})" for w, c in nexts.items())
        print(f"    {' '.join(prev)} → {next_str}")
    print()
    print("  预测: P(苹果 | 我 喜欢 吃) = 1/2 = 50%")
    print("  看得更远，预测更准。")
    print()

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

    # [6] 从 N-gram 到大模型
    print("[6] 从 N-gram 到大模型")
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
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. 语言模型 = 预测下一个词的概率")
    print("  2. Unigram 不看上下文，Bigram 看前1个，Trigram 看前2个")
    print("  3. N 越大预测越准，但数据越稀疏")
    print("  4. N-gram 无法处理长距离依赖和词义相似性")
    print()
    print("  💡 关键理解：")
    print("     - 大模型和 N-gram 做的是同一件事")
    print("     - 大模型用神经网络替代了统计表")
    print("     - 理解 N-gram 是理解大模型的第一步")
    print()
    print("  👉 下一步：跑 labs/11_word_embedding.py，看看词怎么变成向量")
    print()


if __name__ == "__main__":
    main()
