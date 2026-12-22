"""
数据预处理模块

功能：
1. 读取本地 JSONL；缺失时自动从内置双来源下载并转换为项目约定文件名
2. 根据用户配置自动子集化（miniature = 1万条，standard = 全量）
3. tokenize 成 memmap .bin 文件，训练时直接 mmap 读取

教学点：
- 数据预处理是训练前的必经步骤
- tokenize 把文字变成模型能处理的数字 id
- memmap 让大数据不需要全部加载到内存
"""

import os
from pathlib import Path

from transformers import AutoTokenizer

from core.config_schema import DEFAULT_DATASET_FILES
from llm_lab.data import downloader, prepare_helpers, prepare_stages

# 项目根目录
ROOT_DIR = Path(__file__).resolve().parent.parent.parent
DATA_DIR = ROOT_DIR / "data"
RAW_DIR = DATA_DIR / "raw"
PROCESSED_DIR = DATA_DIR / "processed"

# 可选覆盖数据集 ID：通过环境变量 LLM_LAB_DATASET_ID 指定
# 默认留空时，自动从内置的 ModelScope / Hugging Face 双来源下载
DATASET_ID = os.environ.get("LLM_LAB_DATASET_ID", "").strip()

# 数据集文件名（默认值；实际以 user_config.yaml 的 data.files 为准）
DATASET_FILES = dict(DEFAULT_DATASET_FILES)

# 预处理阶段的固定顺序：训练依赖 pretrain → sft → dpo
VALID_STAGES = ("pretrain", "sft", "dpo")

# 子集化大小（miniature 档位）
MINIATURE_SIZE = {
    "pretrain": 10000,  # 1 万条预训练数据
    "sft": 5000,  # 5 千条 SFT 数据
    "dpo": 1000,  # 1 千条 DPO 数据
}

# ============================================================
# train/val 划分
#
# 教学点：评估必须用「模型没见过」的数据（validation set），
# 否则得到的 loss 只反映记忆能力，不能反映泛化能力。
#
# 划分方式：按样本内容的 sha256 哈希确定性切分——
# - 同一份源数据无论重跑多少次 prepare，划分结果都一致；
# - 与样本的文件内顺序无关，新增/删除样本不会整体错位；
# - 每个 stage 独立写一个 val 索引文件（uint32，升序），
#   训练读取补集、评估读取 val 子集（见 llm_lab/data/datasets.py）。
# ============================================================
VAL_FRACTION = 0.05  # 验证集比例：miniature 档下约 500/250/50 条，足够稳定
_VAL_HASH_BUCKETS = 10_000  # 哈希桶数，VAL_FRACTION * 10000 = 500 个桶落入 val


def resolve_raw_dir(raw_dir: str | Path | None = None) -> Path:
    """把配置里的原始数据目录解析成绝对路径（相对路径按项目根目录计算）。"""
    if raw_dir is None:
        return RAW_DIR
    path = Path(raw_dir).expanduser()
    return path if path.is_absolute() else ROOT_DIR / path


def normalize_stages(stages: str | list[str] | tuple[str, ...] | None = None) -> tuple[str, ...]:
    """把 --stages 的输入规范成去重、按训练顺序排列的阶段元组。

    支持三种写法：
    - None：三个阶段全选（保持旧行为）
    - "pretrain,sft" / "pretrain sft"
    - ["pretrain", "sft"]
    """
    if stages is None:
        return VALID_STAGES

    raw_items = [stages] if isinstance(stages, str) else list(stages)
    items: list[str] = []
    for item in raw_items:
        if not isinstance(item, str):
            raise TypeError("stages 必须是字符串或字符串列表")
        items.extend(
            part.strip().lower() for part in item.replace(",", " ").split() if part.strip()
        )

    if not items:
        raise ValueError(f"至少选择一个预处理阶段，可选：{', '.join(VALID_STAGES)}")

    unknown = sorted({item for item in items if item not in VALID_STAGES})
    if unknown:
        raise ValueError(f"未知的预处理阶段：{', '.join(unknown)}；可选：{', '.join(VALID_STAGES)}")

    selected = set(items)
    return tuple(stage for stage in VALID_STAGES if stage in selected)


def download_dataset(
    stage: str,
    offline: bool = False,
    dataset_files: dict[str, str] | None = None,
    raw_dir: str | Path | None = None,
) -> Path:
    """
    定位（必要时下载）某个阶段的原始数据

    Args:
        stage: 数据阶段 (pretrain / sft / dpo)
        offline: 禁止下载，仅使用本地文件
        dataset_files: 阶段 → 文件名的映射；None 用模块默认值
        raw_dir: 原始数据目录；None 用 data/raw

    Returns:
        本地文件路径
    """
    files = DATASET_FILES if dataset_files is None else dataset_files
    if stage not in files:
        raise ValueError(f"数据配置缺少阶段 {stage!r} 的文件名")
    file_name = files[stage]
    if Path(file_name).name != file_name:
        raise ValueError(f"data.files.{stage} 只能是文件名，不能包含目录: {file_name}")

    directory = resolve_raw_dir(raw_dir)
    directory.mkdir(parents=True, exist_ok=True)
    target_path = directory / file_name

    # 如果已经存在且非空，直接返回（绝不覆盖用户本地语料）
    if target_path.exists() and target_path.stat().st_size > 0:
        print(f"  [{stage}] 数据已存在: {target_path.name}")
        return target_path
    if offline:
        raise FileNotFoundError(f"离线模式缺少 {target_path}；请把对应 JSONL 文件放入 {directory}")

    # 环境变量显式指定了自定义数据集时，保留旧的 ModelScope 单源行为
    if DATASET_ID:
        print(f"  [{stage}] 正在从配置的数据集下载 {file_name} ...")
        print("  (首次下载可能需要较长时间，请耐心等待)")
        try:
            from modelscope.hub.file_download import dataset_file_download

            downloaded = dataset_file_download(
                dataset_id=DATASET_ID,
                file_path=file_name,
                local_dir=str(directory),
            )
            return Path(downloaded)
        except ImportError as exc:
            raise ImportError("未安装 modelscope，请先运行: uv sync") from exc

    print(f"  [{stage}] 本地缺少 {target_path.name}，自动从内置镜像下载 ...")
    return downloader.download_default_dataset(stage, target_path)


def load_tokenizer(tokenizer_path: str | None = None) -> AutoTokenizer:
    """
    加载分词器

    Args:
        tokenizer_path: 分词器路径，默认用项目自带的

    Returns:
        AutoTokenizer 对象
    """
    if tokenizer_path is None:
        # 默认用项目自带的 tokenizer（在 model/ 目录下）
        tokenizer_path = str(ROOT_DIR / "llm_lab" / "model")

    return AutoTokenizer.from_pretrained(tokenizer_path)


def preprocess_pretrain(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
) -> dict:
    """预处理预训练数据（实现见 ``prepare_stages``，配置从本模块注入）。"""
    return prepare_stages.preprocess_pretrain(
        source_path,
        tokenizer,
        seq_len,
        subset_size,
        processed_dir=PROCESSED_DIR,
        is_val_sample=_is_val_sample,
        val_fraction=VAL_FRACTION,
    )


def preprocess_sft(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
) -> dict:
    """预处理 SFT 数据（实现见 ``prepare_stages``，配置从本模块注入）。"""
    return prepare_stages.preprocess_sft(
        source_path,
        tokenizer,
        seq_len,
        subset_size,
        processed_dir=PROCESSED_DIR,
        is_val_sample=_is_val_sample,
        val_fraction=VAL_FRACTION,
    )


def preprocess_dpo(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
) -> dict:
    """预处理 DPO 数据（实现见 ``prepare_stages``，配置从本模块注入）。"""
    return prepare_stages.preprocess_dpo(
        source_path,
        tokenizer,
        seq_len,
        subset_size,
        processed_dir=PROCESSED_DIR,
        is_val_sample=_is_val_sample,
        val_fraction=VAL_FRACTION,
    )


# 测试与教学脚本直接使用这些私有名；实现已下沉到 prepare_helpers，这里保留同名入口。
_content_key = prepare_helpers._content_key
_pretrain_tokens = prepare_helpers._pretrain_tokens
_sample_text = prepare_helpers._sample_text
_sample_conversations = prepare_helpers._sample_conversations
_sample_preference_pair = prepare_helpers._sample_preference_pair


def _is_val_sample(content: str) -> bool:
    """按训练内容的确定性哈希判断是否属于验证集（比例与桶数取当前模块配置）。"""
    return prepare_helpers.is_val_sample(content, fraction=VAL_FRACTION, buckets=_VAL_HASH_BUCKETS)


def prepare_all(
    dataset_size: str = "miniature",
    seq_len: int | None = None,
    seq_lens: dict | None = None,
    offline: bool = False,
    stages: str | list[str] | tuple[str, ...] | None = None,
    dataset_files: dict[str, str] | None = None,
    raw_dir: str | Path | None = None,
    synthetic: bool = False,
    synthetic_seed: int = 42,
) -> dict:
    """
    预处理数据

    Args:
        dataset_size: 数据量档位 (miniature / standard)
        seq_len: 统一序列长度（三阶段相同）；给了 seq_lens 则以它为准
        seq_lens: 各阶段独立序列长度，形如 {"pretrain":512,"sft":512,"dpo":512}
        offline: 禁止下载，仅使用本地文件
        stages: 只处理指定阶段；None 表示三个阶段全处理
        dataset_files: 阶段 → 语料文件名；None 用 user_config.yaml 的 data.files
        raw_dir: 原始数据目录；None 用 user_config.yaml 的 data.raw_dir
        synthetic: 先生成一份极小的合成语料再处理，不需要下载 4GB 数据
        synthetic_seed: 合成语料的随机种子

    Returns:
        各阶段的元信息
    """
    selected = normalize_stages(stages)
    files = DATASET_FILES if dataset_files is None else dataset_files
    directory = resolve_raw_dir(raw_dir)

    if synthetic:
        from .synthetic import DEFAULT_COUNTS, generate_synthetic_corpus

        directory = directory / "synthetic"
        generate_synthetic_corpus(
            directory,
            counts={stage: DEFAULT_COUNTS[stage] for stage in selected},
            seed=synthetic_seed,
        )
        print("=" * 60)
        print("  已生成合成语料（无需下载真实数据）")
        print("=" * 60)
        print(f"目录: {directory}")
        for stage in selected:
            size_kb = (directory / files[stage]).stat().st_size / 1024
            print(f"  {stage}: {files[stage]} ({size_kb:.0f} KB)")
        print()

    # 各阶段独立 seq_len；没给就用统一的 seq_len
    if seq_lens is None:
        sl = seq_len if seq_len is not None else 512
        seq_lens = {"pretrain": sl, "sft": sl, "dpo": sl}

    print("=" * 60)
    print("  数据预处理")
    print("=" * 60)
    print(f"数据量档位: {dataset_size}")
    print(f"数据目录: {directory}")
    print("语料文件: " + ", ".join(f"{stage}={files[stage]}" for stage in selected))
    print(f"序列长度: {seq_lens}")
    print(f"预处理阶段: {' → '.join(selected)}")
    print()

    # 确定子集大小
    if dataset_size == "miniature":
        subset_sizes = MINIATURE_SIZE
    else:
        subset_sizes = {"pretrain": None, "sft": None, "dpo": None}

    tokenizer = load_tokenizer()

    preprocessors = {
        "pretrain": preprocess_pretrain,
        "sft": preprocess_sft,
        "dpo": preprocess_dpo,
    }
    labels = {"pretrain": "预训练数据", "sft": "SFT 数据", "dpo": "DPO 数据"}

    results = {}
    for index, stage in enumerate(selected, start=1):
        print(f"\n[{index}/{len(selected)}] {labels[stage]}...")
        source_path = download_dataset(
            stage,
            offline=offline or synthetic,
            dataset_files=files,
            raw_dir=directory,
        )
        results[stage] = preprocessors[stage](
            source_path, tokenizer, seq_lens[stage], subset_sizes[stage]
        )

    validate_prepared_outputs(seq_lens, stages=selected)

    print("\n" + "=" * 60)
    print("  ✅ 数据预处理完成")
    print("=" * 60)
    for stage in selected:
        total = int(results[stage]["count"])
        val_count = int(results[stage].get("split", {}).get("val_count", 0))
        print(f"  [{stage}] 共 {total} 条 → 训练集 {total - val_count} 条 + 验证集 {val_count} 条")
    print(f"\n预处理后的数据保存在: {PROCESSED_DIR}")
    print("评估（MiniLLM-Lab evaluate）默认使用验证集，以此衡量泛化能力")

    return results


def validate_prepared_outputs(
    seq_lens: dict[str, int],
    stages: str | list[str] | tuple[str, ...] | None = None,
) -> None:
    """确认指定阶段的输出完整且与配置序列长度一致。"""
    from llm_lab.readiness.checks import validate_stage_data

    for stage in normalize_stages(stages):
        result = validate_stage_data(stage, PROCESSED_DIR, int(seq_lens[stage]))
        if result.status == "fail":
            raise ValueError(result.message)


if __name__ == "__main__":
    from core.config import load_config

    cfg = load_config()
    # 每个阶段用自己配置的 seq_len，避免维度不匹配
    prepare_all(
        dataset_size=cfg.dataset_size,
        seq_lens={
            "pretrain": cfg.pretrain.seq_len,
            "sft": cfg.sft.seq_len,
            "dpo": cfg.dpo.seq_len,
        },
        offline=not cfg.data.auto_download,
        dataset_files=cfg.data.files,
        raw_dir=cfg.data.raw_dir,
    )
