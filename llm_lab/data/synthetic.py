"""生成极小规模的合成语料，让完整三阶段流程能在几分钟内跑通。

真实训练数据约 4GB，零基础读者往往卡在"先下载数据"这一步。这里用一套
**封闭词表 + 高度规律模板** 的玩具语料，体积只有几百 KB，但足以让
pretrain → SFT → DPO 都产生可见的 loss 下降与行为变化。

语料是一个"天气播报"小世界：

- pretrain：``北京 今天 晴 气温 二十 度`` 这类短句的排列组合；
- SFT：``用户：北京今天天气怎么样？ → 助手：北京今天晴，气温二十度。``
- DPO：同一 prompt 下，信息完整的回答（chosen）对比敷衍回答（rejected）。

生成是**确定性的**（固定 seed），同样的参数永远得到同样的文件。
"""

from __future__ import annotations

import json
import random
from pathlib import Path

CITIES = ["北京", "上海", "广州", "深圳", "杭州", "成都", "武汉", "西安"]
WEATHERS = ["晴", "多云", "阴", "小雨", "大雨", "雪"]
TEMPS = ["五", "八", "十二", "十五", "十八", "二十", "二十四", "二十八", "三十"]
PERIODS = ["今天", "明天", "后天"]

# 合成语料的默认规模：足够让 loss 明显下降，又能在几分钟内跑完
DEFAULT_COUNTS = {"pretrain": 3000, "sft": 600, "dpo": 300}

PROMPT_TEMPLATES = [
    "{city}{period}天气怎么样？",
    "帮我查一下{city}{period}的天气",
    "{city}{period}会下雨吗？",
    "介绍一下{city}{period}的天气",
]

GOOD_ANSWER = "{city}{period}{weather}，气温{temp}度。"
BAD_ANSWER = "不知道。"


def _pretrain_sentence(rng: random.Random) -> str:
    city = rng.choice(CITIES)
    period = rng.choice(PERIODS)
    weather = rng.choice(WEATHERS)
    temp = rng.choice(TEMPS)
    return f"{city} {period} {weather} 气温 {temp} 度"


def _sft_pair(rng: random.Random) -> dict:
    city = rng.choice(CITIES)
    period = rng.choice(PERIODS)
    weather = rng.choice(WEATHERS)
    temp = rng.choice(TEMPS)
    prompt = rng.choice(PROMPT_TEMPLATES).format(city=city, period=period)
    answer = GOOD_ANSWER.format(city=city, period=period, weather=weather, temp=temp)
    return {
        "messages": [
            {"role": "user", "content": prompt},
            {"role": "assistant", "content": answer},
        ]
    }


def _dpo_pair(rng: random.Random) -> dict:
    city = rng.choice(CITIES)
    period = rng.choice(PERIODS)
    weather = rng.choice(WEATHERS)
    temp = rng.choice(TEMPS)
    prompt = rng.choice(PROMPT_TEMPLATES).format(city=city, period=period)
    return {
        "prompt": prompt,
        "chosen": GOOD_ANSWER.format(city=city, period=period, weather=weather, temp=temp),
        "rejected": BAD_ANSWER,
    }


def _write_jsonl(path: Path, rows: list[dict]) -> None:
    with path.open("w", encoding="utf-8", newline="\n") as handle:
        for row in rows:
            handle.write(json.dumps(row, ensure_ascii=False) + "\n")


def generate_synthetic_corpus(
    directory: str | Path,
    *,
    counts: dict[str, int] | None = None,
    seed: int = 42,
) -> dict[str, Path]:
    """生成 pretrain / sft / dpo 三个 JSONL 文件，返回路径字典。"""
    root = Path(directory)
    root.mkdir(parents=True, exist_ok=True)
    sizes = dict(DEFAULT_COUNTS)
    if counts:
        sizes.update({key: int(value) for key, value in counts.items()})

    rng = random.Random(seed)

    pretrain = [{"text": _pretrain_sentence(rng)} for _ in range(sizes["pretrain"])]
    sft = [_sft_pair(rng) for _ in range(sizes["sft"])]
    dpo = [_dpo_pair(rng) for _ in range(sizes["dpo"])]

    paths = {
        "pretrain": root / "pretrain.jsonl",
        "sft": root / "sft.jsonl",
        "dpo": root / "dpo.jsonl",
    }
    _write_jsonl(paths["pretrain"], pretrain)
    _write_jsonl(paths["sft"], sft)
    _write_jsonl(paths["dpo"], dpo)
    return paths
