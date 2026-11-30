"""
Lab 01: 向量——把世界变成数字

实验目标：
- 理解向量就是一串数字，每个数字代表一个特征维度
- 学会向量加法、点积、余弦相似度、欧氏距离
- 用 7 种动物的例子，证明「猫和老虎比猫和金鱼更像」

用法：
    uv run python labs/01_vector.py
"""

import torch
from _common import (
    banner,
    check,
    configure_console_output,
    display_values,
    expect,
    key_points,
    next_step,
)

# 7 种动物的词向量：4 个语义维度（大小、凶猛、会飞、水生）。
# 放在模块级，实验脚本与图表导出共用同一份数据，避免两处各写一遍。
ANIMALS = {
    "猫": [0.25, 0.20, 0.0, 0.0],
    "狗": [0.45, 0.50, 0.0, 0.0],
    "老虎": [0.90, 0.85, 0.0, 0.0],
    # 大型鲨鱼（如大白鲨）比老虎更长更重，是全表体型最大的一种。
    "鲨鱼": [0.95, 0.75, 0.0, 1.0],
    # 兔子和猫的体型非常接近；部分品种的兔子甚至比一般家猫更大。
    "兔子": [0.26, 0.05, 0.0, 0.0],
    "鸟": [0.15, 0.10, 1.0, 0.0],
    "金鱼": [0.05, 0.02, 0.0, 1.0],
}


def cosine_similarity(a: torch.Tensor, b: torch.Tensor) -> float:
    """余弦相似度：两个向量方向越接近，值越接近 1。范围 [-1, 1]。"""
    return torch.dot(a, b) / (a.norm() * b.norm() + 1e-8)


def euclidean_distance(a: torch.Tensor, b: torch.Tensor) -> float:
    """欧氏距离：两个向量端点之间的直线距离，越小越相似。"""
    return torch.norm(a - b).item()


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 01: 向量——把世界变成数字")
    print("计算机只认识数字。向量就是一串数字，用来表示任何事物。")
    print("大模型里，每个词、每个字都用一个向量来表示。")
    print()

    # [1] 什么是向量：7 种动物的 4 维向量
    print("[1] 什么是向量？7 种动物的 4 维表示")
    print()
    print("  4 个维度：[大小, 凶猛, 会飞, 水生]，取值 0~1")
    print()

    cat = torch.tensor(ANIMALS["猫"])  # 小，有点凶，不会飞，不水生
    dog = torch.tensor(ANIMALS["狗"])  # 中等，比较凶，不会飞，不水生
    tiger = torch.tensor(ANIMALS["老虎"])  # 大，很凶，不会飞，不水生
    shark = torch.tensor(ANIMALS["鲨鱼"])  # 最大，很凶，不会飞，水生
    rabbit = torch.tensor(ANIMALS["兔子"])  # 和猫差不多大，温顺，不会飞，不水生
    bird = torch.tensor(ANIMALS["鸟"])  # 小，温顺，会飞，不水生
    fish = torch.tensor(ANIMALS["金鱼"])  # 很小，温顺，不会飞，水生

    animals = [
        ("猫", cat),
        ("狗", dog),
        ("老虎", tiger),
        ("鲨鱼", shark),
        ("兔子", rabbit),
        ("鸟", bird),
        ("金鱼", fish),
    ]
    # PyTorch 默认用 float32 存小数：0.2 在二进制里无法精确表示，
    # 直接打印会带一长串尾巴。display_values 只在显示时保留 2 位，计算仍用原值。
    for name, vec in animals:
        print(f"  {name:4s} = {display_values(vec.tolist())}")
    print()
    print("  规律：猫、狗、老虎都是陆地哺乳动物（前两维递增，后两维为0）")
    print("       鲨鱼和金鱼都是水生（第4维为1），但大小和凶猛度不同")
    print("       鸟的「会飞」维度是1，和其他动物区分开")
    print()

    # [2] 向量加法：把特征组合在一起
    print("[2] 向量加法——对应位置相加")
    print()
    print("  猫 + 老虎 =", display_values((cat + tiger).tolist()))
    print("  含义：比老虎还大还凶的「超级猫科动物」")
    print()
    print("  鸟 + 金鱼 =", display_values((bird + fish).tolist()))
    print("  含义：既会飞又会水的「飞鱼」——向量能组合出自然界不存在的概念")
    print()
    print("  经典类比：国王 - 男人 + 女人 ≈ 女王")
    print("  说明向量空间里藏着语义关系")
    print()

    # [3] 点积：对应位置相乘再相加
    print("[3] 点积——对应位置相乘再相加")
    print()
    pairs = [
        ("猫", "老虎", cat, tiger),
        ("猫", "狗", cat, dog),
        ("猫", "兔子", cat, rabbit),
        ("猫", "金鱼", cat, fish),
        ("老虎", "鲨鱼", tiger, shark),
    ]
    for n1, n2, v1, v2 in pairs:
        dot = torch.dot(v1, v2)
        print(f"  {n1}·{n2} = {dot.item():.4f}")
    print()
    print("  点积越大，两个向量越「同向」。")
    print("  注意：老虎·鲨鱼(1.493) > 猫·老虎(0.395)，因为老虎和鲨鱼的向量更长")
    print("  → 点积受向量长度影响，不公平！")
    print()

    # [4] 余弦相似度：只看方向，不看长度
    print("[4] 余弦相似度——只看方向，不看长度")
    print()
    print("  公式：cos(a,b) = a·b / (|a| × |b|)，范围 [-1, 1]")
    print()
    for n1, n2, v1, v2 in pairs:
        cos = cosine_similarity(v1, v2)
        print(f"  cos({n1}, {n2}) = {cos:.4f}")
    print()
    print("  猫和老虎的余弦相似度(0.997)最高，因为它们都是陆地食肉动物")
    print("  余弦相似度消除了长度影响，只比较方向——这是大模型的标准做法")
    print()

    # [5] 欧氏距离：端点之间的直线距离
    print("[5] 欧氏距离——两个向量端点之间的直线距离")
    print()
    print("  公式：dist(a,b) = √((a₁-b₁)² + (a₂-b₂)² + ...)")
    print()
    dist_pairs = [("猫", "老虎", cat, tiger), ("猫", "狗", cat, dog), ("猫", "兔子", cat, rabbit)]
    for n1, n2, v1, v2 in dist_pairs:
        dist = euclidean_distance(v1, v2)
        print(f"  距离({n1}, {n2}) = {dist:.3f}")
    print()
    print("  欧氏距离看「绝对位置差」，余弦相似度看「方向差」")
    print("  大模型用词向量时，通常用余弦相似度")
    print()

    # [6] 高维向量
    print("[6] 高维向量——大模型里用 256~4096 维")
    print()
    high_dim = torch.randn(512)
    print("  创建了一个 512 维向量（大模型的典型配置）")
    print(f"  前 5 维: {display_values(high_dim[:5].tolist(), 3)}")
    print(f"  向量长度（模）: {high_dim.norm():.2f}")
    print()
    print("  本项目教学模型: 256 维 | GPT-2: 768 维 | GPT-3: 12288 维")
    print("  维度越高，能表达的特征越细腻，但计算量也越大")
    print("  这些特征不是人为指定的，是模型自己从数据中学出来的")
    print()

    # [7] 缩放向量：方向不变，长度按比例变
    print("[7] 缩放向量——余弦不变，距离按比例放大")
    scaled_cat = cat * 10
    scaled_tiger = tiger * 10
    base_cos = cosine_similarity(cat, tiger)
    scaled_cos = cosine_similarity(scaled_cat, scaled_tiger)
    base_dist = euclidean_distance(cat, tiger)
    scaled_dist = euclidean_distance(scaled_cat, scaled_tiger)
    print(f"  cos(猫, 老虎) = {base_cos:.4f}")
    print(f"  cos(10×猫, 10×老虎) = {scaled_cos:.4f}")
    print(f"  距离(猫, 老虎) = {base_dist:.3f}")
    print(f"  距离(10×猫, 10×老虎) = {scaled_dist:.3f}")
    print("  两个向量一起放大：余弦只看夹角，所以不变；欧氏距离按比例放大 10 倍。")
    check(abs(base_cos - scaled_cos) < 1e-6, "缩放不改变余弦相似度")
    check(abs(scaled_dist - 10 * base_dist) < 1e-3, "缩放 10 倍后欧氏距离放大 10 倍")
    print()

    # 自检
    # 自校验：语义相近的向量，余弦相似度必须更高
    check(
        cosine_similarity(cat, tiger) > cosine_similarity(cat, fish),
        "猫与老虎的余弦相似度高于猫与金鱼",
    )
    check(
        abs(cosine_similarity(cat, cat) - 1.0) < 1e-6,
        "向量与自身的余弦相似度为 1",
    )
    expect(
        [
            "7 种动物各用 4 个数字表示，语义相近的向量也相近",
            "向量加法 = 对应位置相加，能组合出新概念",
            "点积 = 对应位置相乘再相加，但受长度影响",
            "余弦相似度消除长度影响，猫和老虎最像(0.997)",
            "欧氏距离衡量绝对位置差",
            "大模型用 256~4096 维高维向量",
        ]
    )
    key_points(
        [
            "大模型把每个词都变成一个高维向量",
            "语义相近的词，向量方向也相近",
            "余弦相似度是计算「词义相近」的核心工具",
        ]
    )
    print()
    next_step("跑 labs/02_matrix.py，看看矩阵怎么把一组数字变成另一组")


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：词向量、余弦相似度，以及 one-hot 与稠密向量的对照。

    口径与正文一致：同一份 ANIMALS、同一个 cosine_similarity，
    图上的数就是实验脚本跑出来的数。
    """
    if chart_id == "vector-evolution":
        # 词表编号 → one-hot → 稠密向量：用猫、老虎、金鱼三只演示这条演化线。
        words = ["猫", "老虎", "金鱼"]
        vocab = len(words)
        one_hot = [
            {"word": word, "vector": [1.0 if i == k else 0.0 for i in range(vocab)]}
            for k, word in enumerate(words)
        ]
        dense = [{"word": word, "vector": ANIMALS[word][:3]} for word in words]
        return {
            "id": "vector-evolution",
            "vocab": vocab,
            "words": words,
            "token_ids": list(range(vocab)),
            "one_hot": one_hot,
            "dense": dense,
        }

    names = list(ANIMALS)
    pairs = []
    for i in range(len(names)):
        for j in range(i + 1, len(names)):
            a = torch.tensor(ANIMALS[names[i]])
            b = torch.tensor(ANIMALS[names[j]])
            pairs.append([names[i], names[j], round(float(cosine_similarity(a, b)), 6)])
    return {
        "id": "vector-similarity",
        "dimensions": ["大小", "凶猛", "会飞", "水生"],
        "vectors": ANIMALS,
        "pairs": pairs,
    }


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把金鱼向量的第 1 维从 `0.05` 改成 `0.9`"""
EXPECT = """猫–金鱼余弦相似度明显上升"""
