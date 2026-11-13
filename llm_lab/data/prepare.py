"""
数据预处理模块

功能：
1. 读取本地 JSONL，或从 LLM_LAB_DATASET_ID 指定的数据集下载
2. 根据用户配置自动子集化（miniature = 1万条，standard = 全量）
3. tokenize 成 memmap .bin 文件，训练时直接 mmap 读取

教学点：
- 数据预处理是训练前的必经步骤
- tokenize 把文字变成模型能处理的数字 id
- memmap 让大数据不需要全部加载到内存
"""

import hashlib
import json
import os
from collections.abc import Sequence
from pathlib import Path

import numpy as np
from tqdm import tqdm
from transformers import AutoTokenizer

from core.config_schema import DEFAULT_DATASET_FILES
from llm_lab.data import fingerprint_tokenizer_directory
from llm_lab.hashing import sha256_file

# 项目根目录
ROOT_DIR = Path(__file__).resolve().parent.parent.parent
DATA_DIR = ROOT_DIR / "data"
RAW_DIR = DATA_DIR / "raw"
PROCESSED_DIR = DATA_DIR / "processed"

# 可选数据集 ID：通过环境变量 LLM_LAB_DATASET_ID 指定
# 未配置时，prepare 只读取 data/raw/ 中用户自己放入的 JSONL
DATASET_ID = os.environ.get("LLM_LAB_DATASET_ID", "").strip()

# 数据集文件名（默认值；实际以 user_config.yaml 的 data.files 为准）
DATASET_FILES = dict(DEFAULT_DATASET_FILES)

# 预处理阶段的固定顺序：训练依赖 pretrain → sft → dpo
VALID_STAGES = ("pretrain", "sft", "dpo")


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


def _tokenizer_fingerprint(tokenizer: AutoTokenizer) -> str:
    path = getattr(tokenizer, "name_or_path", None) or (ROOT_DIR / "llm_lab" / "model")
    return fingerprint_tokenizer_directory(path)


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


def _is_val_sample(content: str) -> bool:
    """按**训练内容**的确定性哈希判断它是否属于验证集。

    早期版本哈希的是整条 jsonl 记录：同一段文本只要 id/meta 不同就会被分到
    不同 split，训练集里就混进了验证集的样本，验证指标会偏乐观。
    只哈希真正进入训练的内容，重复文本必然落在同一个 split。
    """
    digest = hashlib.sha256(content.encode("utf-8")).hexdigest()
    return int(digest, 16) % _VAL_HASH_BUCKETS < int(VAL_FRACTION * _VAL_HASH_BUCKETS)


def _source_fingerprint(path: Path) -> str:
    """原始数据文件的 sha256。

    写进 meta 之后，checkpoint 的数据指纹就能反映"数据本身换了"：
    之前只哈希 meta（stage/count/seq_len/source 文件名），同形状的另一个
    数据集会得到完全相同的 meta，恢复训练不会被拦下。
    """
    try:
        return sha256_file(path)
    except OSError:
        return ""


def _content_key(token_ids: Sequence[int]) -> str:
    """把 token 序列变成稳定的切分键。

    用 token 而不是原始文本：同一段文本在不同 chat template 下可能得到不同
    token，但"训练时实际喂给模型的内容"才是应该保持同 split 的东西。
    """
    return ",".join(str(int(token)) for token in token_ids)


def _pretrain_tokens(text: str, tokenizer, seq_len: int) -> list[int]:
    """预训练样本的 token 序列：BOS + 正文（截断）+ EOS。

    实现与切分键共用这一份，避免为了算切分键把每条样本再 tokenize 一遍。
    """
    tokens = tokenizer(
        text,
        add_special_tokens=False,
        truncation=True,
        max_length=seq_len - 2,
    ).input_ids
    tokens = [tokenizer.bos_token_id] + tokens + [tokenizer.eos_token_id]
    return tokens[:seq_len]


class _TokenBuffer:
    """按样本顺序把 token 序列平铺记录下来，最后落成变长二进制。

    为什么是变长而不是定宽：定宽要么按配置上界存（短文本语料里九成以上
    是 padding），要么按数据最长样本存（异构语料里每个 batch 都在补齐）。
    变长存储 + 每个 batch 按 batch 内最长补齐，两头都省掉了——这正是
    工程课里「tokens.bin + index」的写法。

    为了只 tokenize 一次，这里先平铺写盘，扫描结束再改名成正式文件。
    """

    def __init__(self, directory: Path, prefix: str, array_count: int = 2):
        self.directory = directory
        # 临时文件带 .tmp 后缀：控制台的产物索引会跳过 .tmp，不会把它们当产物
        self.paths = [directory / f".{prefix}_{index}.flat.tmp" for index in range(array_count)]
        # 上一次 prepare 中途失败可能留下平铺临时文件，先清掉
        for path in self.paths:
            path.unlink(missing_ok=True)
        self._handles = [path.open("wb") for path in self.paths]
        self.lengths: list[int] = []

    def add(self, arrays: Sequence[Sequence[int]]) -> None:
        """追加一条样本的若干条等长数组。"""
        length = len(arrays[0])
        for array, handle in zip(arrays, self._handles, strict=True):
            np.asarray(array, dtype=np.int32).tofile(handle)
        self.lengths.append(length)

    @property
    def width(self) -> int:
        return max(self.lengths) if self.lengths else 0

    @property
    def total_tokens(self) -> int:
        return sum(self.lengths)

    def flush(self) -> None:
        for handle in self._handles:
            handle.flush()

    def close(self) -> None:
        for handle in self._handles:
            if not handle.closed:
                handle.close()

    def discard(self) -> None:
        """关闭并删除平铺临时文件（成功或失败都要调用）。"""
        self.close()
        for path in self.paths:
            path.unlink(missing_ok=True)

    def finalize(self, targets: Sequence[Path], offsets_path: Path) -> None:
        """把平铺文件改名成正式文件，并写出 offsets（uint32，长度 count+1）。"""
        self.flush()
        self.close()
        for source, target in zip(self.paths, targets, strict=True):
            source.replace(target)
        offsets = np.zeros(len(self.lengths) + 1, dtype="<u4")
        if self.lengths:
            offsets[1:] = np.cumsum(np.asarray(self.lengths, dtype=np.uint64))
        offsets.tofile(offsets_path)


def _save_val_indices(indices: list[int], file_name: str) -> dict:
    """把验证集中的样本下标（升序）写入 uint32 索引文件，并返回 meta 里的 split 字段。"""
    array = np.asarray(sorted(indices), dtype="<u4")
    array.tofile(PROCESSED_DIR / file_name)
    return {
        "method": "sha256-content-5pct",
        "val_fraction": VAL_FRACTION,
        "val_count": int(array.size),
        "indices_file": file_name,
        "indices_dtype": "<u4",
    }


def _resolve_document_ids(tokenizer) -> tuple[int, int, int]:
    """解析 BOS / EOS / PAD id。

    预训练用 BOS/EOS 标记文档边界——如果 tokenizer 没有它们，宁可明确报错，
    也不要静默把 None 混进 token 序列（那会在 memmap 写入时抛出难以定位的错）。
    """
    bos_id = tokenizer.bos_token_id
    eos_id = tokenizer.eos_token_id
    if bos_id is None or eos_id is None:
        raise ValueError(
            "当前 tokenizer 缺少 bos_token_id / eos_token_id；"
            "预训练依赖它们标记文档边界，请更换 tokenizer 或补齐特殊符号定义"
        )
    pad_id = tokenizer.pad_token_id if tokenizer.pad_token_id is not None else 0
    return bos_id, eos_id, pad_id


def _first_text(sample: dict, keys: tuple[str, ...]) -> str:
    """按顺序返回第一个非空字符串字段，找不到时返回空串。"""
    for key in keys:
        value = sample.get(key)
        if isinstance(value, str) and value.strip():
            return value.strip()
    return ""


def _sample_text(sample: dict) -> str:
    """提取预训练文本：优先 ``text``，兼容 ``input`` + ``output`` 语料。"""
    text = sample.get("text")
    if isinstance(text, str) and text.strip():
        return text
    parts = [
        value
        for value in (
            _first_text(sample, ("input",)),
            _first_text(sample, ("output",)),
        )
        if value
    ]
    return "\n".join(parts)


def _sample_conversations(sample: dict) -> list[dict]:
    """提取 SFT 对话：支持 conversations/messages 和单轮 input/output。"""
    conversations = sample.get("conversations") or sample.get("messages")
    if isinstance(conversations, list) and conversations:
        return [msg for msg in conversations if isinstance(msg, dict)]

    response = _first_text(sample, ("output", "response", "answer"))
    if not response:
        return []

    instruction = _first_text(sample, ("instruction", "query", "prompt"))
    extra_input = _first_text(sample, ("input",))
    if instruction:
        user_text = f"{instruction}\n\n{extra_input}" if extra_input else instruction
    else:
        user_text = extra_input
    if not user_text:
        return []

    return [
        {"role": "user", "content": user_text},
        {"role": "assistant", "content": response},
    ]


def _split_assistant_tail(conversation: list) -> tuple[list[dict], str]:
    """把对话拆成 prompt 消息列表和最后一条 assistant 回复文本。"""
    messages = [msg for msg in conversation if isinstance(msg, dict)]
    if not messages:
        return [], ""
    index = len(messages) - 1
    while index >= 0 and messages[index].get("role") != "assistant":
        index -= 1
    if index < 0:
        return messages, ""
    return messages[:index], str(messages[index].get("content", ""))


def _sample_preference_pair(sample: dict) -> tuple[list[dict], str, str]:
    """把各种 DPO 记录统一成 (prompt 消息列表, chosen 文本, rejected 文本)。"""
    chosen = sample.get("chosen")
    rejected = sample.get("rejected")

    # 完整对话格式：chosen/rejected 各是一整段对话
    if isinstance(chosen, list) and isinstance(rejected, list):
        chosen_prompt, chosen_text = _split_assistant_tail(chosen)
        rejected_prompt, rejected_text = _split_assistant_tail(rejected)
        return chosen_prompt or rejected_prompt, chosen_text, rejected_text

    # 字符串格式：prompt 来自 conversations / prompt / input
    prompt_value = sample.get("conversations")
    if not isinstance(prompt_value, list):
        prompt_value = sample.get("prompt", sample.get("instruction", sample.get("input")))
    if isinstance(prompt_value, str):
        prompt = [{"role": "user", "content": prompt_value.strip()}] if prompt_value.strip() else []
    elif isinstance(prompt_value, list):
        prompt = [msg for msg in prompt_value if isinstance(msg, dict)]
        if prompt and prompt[-1].get("role") == "assistant":
            prompt = prompt[:-1]
    else:
        prompt = []

    chosen_text = chosen.strip() if isinstance(chosen, str) else ""
    rejected_text = rejected.strip() if isinstance(rejected, str) else ""
    return prompt, chosen_text, rejected_text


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

    # 如果已经存在，直接返回
    if target_path.exists():
        print(f"  [{stage}] 数据已存在: {target_path.name}")
        return target_path
    if offline:
        raise FileNotFoundError(f"离线模式缺少 {target_path}；请把对应 JSONL 文件放入 {directory}")
    if not DATASET_ID:
        raise FileNotFoundError(
            f"缺少 {target_path}。请把 JSONL 放入 {directory}，"
            "或设置 LLM_LAB_DATASET_ID 指向兼容数据集后重试。"
        )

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


def count_jsonl(path: Path, limit: int | None = None) -> int:
    """
    统计 jsonl 文件的行数

    Args:
        path: 文件路径
        limit: 最多统计多少行（如果是子集化，只需要前 N 行）

    Returns:
        行数
    """
    count = 0
    with open(path, encoding="utf-8") as f:
        for i, line in enumerate(f):
            if limit is not None and i >= limit:
                break
            if line.strip():
                count += 1
    return count


def iter_jsonl(path: Path, limit: int | None = None):
    """
    逐行读取 jsonl 文件

    Args:
        path: 文件路径
        limit: 最多读多少行

    Yields:
        每一行的 JSON 字典
    """
    with open(path, encoding="utf-8") as f:
        for i, line in enumerate(f):
            if limit is not None and i >= limit:
                break
            if line.strip():
                yield json.loads(line)


def preprocess_pretrain(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
) -> dict:
    """
    预处理预训练数据

    把文本 tokenize 成 input_ids 和 labels，存成 memmap .bin

    Args:
        source_path: 原始 jsonl 文件路径
        tokenizer: 分词器
        seq_len: 序列长度
        subset_size: 子集大小（None = 全量）

    Returns:
        元信息字典（包含样本数、文件路径等）
    """
    PROCESSED_DIR.mkdir(parents=True, exist_ok=True)

    # 统计样本数
    count = count_jsonl(source_path, limit=subset_size)
    print(f"  [pretrain] 共 {count} 条样本")

    # 创建输出文件路径（变长布局：token 平铺 + offsets 索引）
    input_ids_path = PROCESSED_DIR / "pretrain_input_ids.bin"
    labels_path = PROCESSED_DIR / "pretrain_labels.bin"
    offsets_path = PROCESSED_DIR / "pretrain_offsets.bin"
    lengths_path = PROCESSED_DIR / "pretrain_lengths.bin"

    # 校验 tokenizer 必须有 bos/eos（缺失时给出明确报错）
    _resolve_document_ids(tokenizer)
    buffer = _TokenBuffer(PROCESSED_DIR, "pretrain")
    skipped = 0
    write_idx = 0  # 紧凑写入下标：空白文本被跳过，不占行
    val_indices = []  # 属于验证集的样本，其行号
    try:
        for sample in tqdm(
            iter_jsonl(source_path, limit=subset_size),
            total=count,
            desc="预训练数据 tokenize",
        ):
            text = _sample_text(sample)

            # 空白文本只会产出 [BOS, EOS] 的两 token 序列，不构成有效训练信号
            if not text.strip():
                skipped += 1
                continue

            # tokenize（切分键复用同一份 token 序列，不重复 tokenize）
            tokens = _pretrain_tokens(text, tokenizer, seq_len)

            # labels：按「位置」而非「id 值」决定是否计算 loss
            # （如果按值判断，恰好等于 pad_id 的真实 token 会被错误遮蔽）
            # 这里只写有效部分，padding 区在摊平时统一填 -100。
            buffer.add([tokens, tokens])

            if _is_val_sample(_content_key(tokens)):
                val_indices.append(write_idx)
            write_idx += 1

        if write_idx == 0:
            raise ValueError(f"预训练数据有效样本数为 0（扫描 {count} 条），无法继续")

        # 变长落盘：token 平铺 + offsets 索引（第 i 条 = [offsets[i], offsets[i+1])）
        width = buffer.width
        buffer.finalize([input_ids_path, labels_path], offsets_path)
        lengths_mm = np.memmap(lengths_path, dtype=np.int32, mode="w+", shape=(write_idx,))
        lengths_mm[:] = np.asarray(buffer.lengths, dtype=np.int32)
        lengths_mm.flush()
        del lengths_mm
    finally:
        buffer.discard()

    if skipped > 0:
        print(f"  [pretrain] 跳过了 {skipped} 条空白文本")
    print(
        f"  [pretrain] 有效写入 {write_idx} 条（共扫描 {count} 条），"
        f"最长 {width} token（配置上界 {seq_len}）"
    )

    if write_idx > 20 and len(val_indices) == 0:
        print("  [pretrain] ⚠ 验证集为空（样本过少），评估将不可用")

    meta = {
        "format_version": 1,
        "layout": "ragged",
        "stage": "pretrain",
        "count": write_idx,
        "valid_count": write_idx,
        "skipped_count": skipped,
        "seq_len": width,
        "configured_seq_len": seq_len,
        "total_tokens": int(sum(buffer.lengths)),
        "source": source_path.name,
        "source_fingerprint": _source_fingerprint(source_path),
        "tokenizer_fingerprint": _tokenizer_fingerprint(tokenizer),
        "split": _save_val_indices(val_indices, "pretrain_val_indices.bin"),
        "files": {
            "input_ids": input_ids_path.name,
            "labels": labels_path.name,
            "offsets": offsets_path.name,
            "lengths": lengths_path.name,
        },
        "input_ids_file": input_ids_path.name,
        "labels_file": labels_path.name,
    }

    # 保存元信息
    meta_path = PROCESSED_DIR / "pretrain_meta.json"
    with open(meta_path, "w", encoding="utf-8") as f:
        json.dump(meta, f, ensure_ascii=False, indent=2)

    return meta


def preprocess_sft(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
) -> dict:
    """
    预处理 SFT（监督微调）数据

    SFT 数据是对话格式，loss 只计算在 assistant 的回复上。
    user 说的话 labels 设为 -100（不计算 loss）。

    教学点：
    - 我们只想让模型学习"怎么回答"，不想让它学习"怎么提问"
    - 所以 user 部分的 loss 要 mask 掉

    Args:
        source_path: 原始 jsonl 文件路径
        tokenizer: 分词器
        seq_len: 序列长度
        subset_size: 子集大小

    Returns:
        元信息字典
    """
    PROCESSED_DIR.mkdir(parents=True, exist_ok=True)

    count = count_jsonl(source_path, limit=subset_size)
    print(f"  [sft] 共 {count} 条样本")

    input_ids_path = PROCESSED_DIR / "sft_input_ids.bin"
    labels_path = PROCESSED_DIR / "sft_labels.bin"
    offsets_path = PROCESSED_DIR / "sft_offsets.bin"
    lengths_path = PROCESSED_DIR / "sft_lengths.bin"

    buffer = _TokenBuffer(PROCESSED_DIR, "sft")

    skipped = 0
    write_idx = 0  # 紧凑写入下标：被跳过的无效样本不占行，避免全零行污染训练
    val_indices = []  # 属于验证集的样本行号
    for sample in tqdm(
        iter_jsonl(source_path, limit=subset_size),
        total=count,
        desc="SFT 数据 tokenize",
    ):
        conversations = _sample_conversations(sample)
        if not conversations:
            skipped += 1
            continue

        # 用"差值法"精确标记 assistant 回复的位置
        # 思路：逐步累积对话，每加一条 assistant 回复，
        #       新增的 token 就是需要计算 loss 的部分
        all_input_ids = []
        all_labels = []
        history = []
        prefix_broken = False

        for msg in conversations:
            role = msg.get("role", "user")
            content = msg.get("content", "")
            history.append({"role": role, "content": content})

            if role != "assistant":
                continue

            # 编码"到这条 assistant 回复为止"的完整对话
            full_text = tokenizer.apply_chat_template(
                history, tokenize=False, add_generation_prompt=False
            )
            full_tokens = tokenizer(full_text, add_special_tokens=False).input_ids

            # 编码"到这条 assistant 回复之前"的对话（prompt 部分）
            prompt_history = history[:-1]
            prompt_text = tokenizer.apply_chat_template(
                prompt_history, tokenize=False, add_generation_prompt=True
            )
            prompt_tokens = tokenizer(prompt_text, add_special_tokens=False).input_ids

            # 内容断言：差值法成立的前提是「full 严格以 prompt 为前缀」
            # 「累积的 all_input_ids 严格以 prompt 为前缀」。
            # 没有这对断言，跨边界 BPE 合并/模板差异会静默错位 user/assistant
            # 的 loss 掩码——损失数值看不出异常，但标签是错的。
            if (
                full_tokens[: len(prompt_tokens)] != prompt_tokens
                or prompt_tokens[: len(all_input_ids)] != all_input_ids
            ):
                prefix_broken = True
                break

            # 补齐 prompt 部分中新增长的 token（多轮对话中间的 user 消息）
            if len(prompt_tokens) > len(all_input_ids):
                gap = prompt_tokens[len(all_input_ids) :]
                all_input_ids.extend(gap)
                all_labels.extend([-100] * len(gap))

            # 新增的 assistant 回复 token（labels 正常计算）
            new_tokens = full_tokens[len(prompt_tokens) :]
            all_input_ids.extend(new_tokens)
            all_labels.extend(new_tokens)

        if not all_input_ids:
            # 整条对话没有 assistant 回复，或前缀断言失败
            if prefix_broken:
                print("  [sft] ⚠ 检测到 chat template 前缀错位，样本已跳过")
            skipped += 1
            continue

        # 截断
        all_input_ids = all_input_ids[:seq_len]
        all_labels = all_labels[:seq_len]

        # 截断可能把 assistant 回复整个切掉（长 prompt 场景），labels 全为 -100。
        # 训练侧要求 labels[:, 1:] 至少有一个有效目标（logits 需要移一位才能对齐），
        # 所以这里同样按 [1:] 检查——在数据准备阶段就拦截，而不是几小时训练后崩溃。
        if not any(t != -100 for t in all_labels[1:]):
            skipped += 1
            continue

        if _is_val_sample(_content_key(all_input_ids)):
            val_indices.append(write_idx)

        # 只写有效部分：padding 在 batch 阶段按 batch 内最长补齐
        buffer.add([all_input_ids, all_labels])
        write_idx += 1

    if write_idx == 0:
        raise ValueError(f"SFT 数据有效样本数为 0（扫描 {count} 条），无法继续")

    if skipped > 0:
        print(f"  [sft] 跳过了 {skipped} 条无效样本（空对话/前缀错位/labels 全被截断）")
    width = buffer.width
    buffer.finalize([input_ids_path, labels_path], offsets_path)
    lengths_mm = np.memmap(lengths_path, dtype=np.int32, mode="w+", shape=(write_idx,))
    lengths_mm[:] = np.asarray(buffer.lengths, dtype=np.int32)
    lengths_mm.flush()
    del lengths_mm
    buffer.discard()
    print(
        f"  [sft] 有效写入 {write_idx} 条（共扫描 {count} 条），"
        f"最长 {width} token（配置上界 {seq_len}）"
    )

    meta = {
        "format_version": 1,
        "layout": "ragged",
        "stage": "sft",
        "count": write_idx,
        "valid_count": write_idx,
        "skipped_count": skipped,
        "seq_len": width,
        "configured_seq_len": seq_len,
        "total_tokens": int(sum(buffer.lengths)),
        "source": source_path.name,
        "source_fingerprint": _source_fingerprint(source_path),
        "tokenizer_fingerprint": _tokenizer_fingerprint(tokenizer),
        "split": _save_val_indices(val_indices, "sft_val_indices.bin"),
        "files": {
            "input_ids": input_ids_path.name,
            "labels": labels_path.name,
            "offsets": offsets_path.name,
            "lengths": lengths_path.name,
        },
        "input_ids_file": input_ids_path.name,
        "labels_file": labels_path.name,
    }

    meta_path = PROCESSED_DIR / "sft_meta.json"
    with open(meta_path, "w", encoding="utf-8") as f:
        json.dump(meta, f, ensure_ascii=False, indent=2)

    return meta


def preprocess_dpo(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
) -> dict:
    """
    预处理 DPO（偏好对齐）数据

    DPO 数据包含：
    - prompt：对话历史（问题）
    - chosen：更好的回答
    - rejected：更差的回答

    教学点：
    - DPO 不是教模型"说什么"，而是教模型"哪个回答更好"
    - 我们让 chosen 的概率变高，rejected 的概率变低

    Args:
        source_path: 原始 jsonl 文件路径
        tokenizer: 分词器
        seq_len: 序列长度
        subset_size: 子集大小

    Returns:
        元信息字典
    """
    PROCESSED_DIR.mkdir(parents=True, exist_ok=True)

    count = count_jsonl(source_path, limit=subset_size)
    print(f"  [dpo] 共 {count} 条偏好对")

    # DPO 需要 4 个 token 文件 + 2 份 offsets（chosen 与 rejected 长度不同）
    chosen_input_path = PROCESSED_DIR / "dpo_chosen_input_ids.bin"
    chosen_labels_path = PROCESSED_DIR / "dpo_chosen_labels.bin"
    chosen_offsets_path = PROCESSED_DIR / "dpo_chosen_offsets.bin"
    rejected_input_path = PROCESSED_DIR / "dpo_rejected_input_ids.bin"
    rejected_labels_path = PROCESSED_DIR / "dpo_rejected_labels.bin"
    rejected_offsets_path = PROCESSED_DIR / "dpo_rejected_offsets.bin"
    lengths_path = PROCESSED_DIR / "dpo_lengths.bin"

    chosen_buffer = _TokenBuffer(PROCESSED_DIR, "dpo_chosen")
    rejected_buffer = _TokenBuffer(PROCESSED_DIR, "dpo_rejected")
    skipped = 0
    write_idx = 0  # 紧凑写入下标：格式不符被跳过的样本不占行，避免零行进入 DPO 损失
    val_indices = []  # 属于验证集的偏好对行号（chosen/rejected 共用同一 split）

    def encode_pair(prompt_messages: list, response_content: str):
        """编码一对 (prompt, response)，返回 input_ids 和 labels（只对 response 计 loss）"""
        # 编码 prompt
        prompt_text = tokenizer.apply_chat_template(
            prompt_messages, tokenize=False, add_generation_prompt=True
        )
        prompt_tokens = tokenizer(prompt_text, add_special_tokens=False).input_ids

        # 编码 response
        response_text = response_content
        response_tokens = tokenizer(response_text, add_special_tokens=False).input_ids
        if tokenizer.eos_token_id is not None:
            response_tokens.append(tokenizer.eos_token_id)

        input_ids = prompt_tokens + response_tokens
        # prompt 部分 labels=-100，response 部分正常
        labels = [-100] * len(prompt_tokens) + response_tokens

        # 截断（padding 在 batch 阶段按 batch 内最长补齐）
        input_ids = input_ids[:seq_len]
        labels = labels[:seq_len]
        return input_ids, labels, len(input_ids)

    for sample in tqdm(
        iter_jsonl(source_path, limit=subset_size),
        total=count,
        desc="DPO 数据 tokenize",
    ):
        # 支持两类格式：
        # 1. 完整对话：{"chosen": [{user}, {assistant}], "rejected": [...]}
        # 2. prompt 字段 + 字符串：{"input": "...", "chosen": "...", "rejected": "..."}
        prompt_messages, chosen_text, rejected_text = _sample_preference_pair(sample)

        if not chosen_text or not rejected_text or not prompt_messages:
            skipped += 1
            continue

        chosen_input, chosen_labels, chosen_len = encode_pair(prompt_messages, chosen_text)
        rejected_input, rejected_labels, rejected_len = encode_pair(prompt_messages, rejected_text)

        # 截断可能把回复整个切掉（长 prompt 场景），labels 全为 -100。
        # 训练侧对 chosen/rejected 两侧都要求 labels[:, 1:] 至少有一个有效目标，
        # 这里在数据准备阶段就拦截，而不是训练到中途崩溃。
        if not any(t != -100 for t in chosen_labels[1:]) or not any(
            t != -100 for t in rejected_labels[1:]
        ):
            skipped += 1
            continue

        if _is_val_sample(_content_key(chosen_input) + _content_key(rejected_input)):
            val_indices.append(write_idx)

        chosen_buffer.add([chosen_input, chosen_labels])
        rejected_buffer.add([rejected_input, rejected_labels])
        write_idx += 1

    if write_idx == 0:
        raise ValueError(f"DPO 数据有效偏好对数为 0（扫描 {count} 条），无法继续")

    if skipped > 0:
        print(f"  [dpo] 跳过了 {skipped} 条无效偏好对（格式不符/labels 全被截断）")

    # chosen 与 rejected 各自平铺 + 各自的 offsets（两侧长度不同，不能共用）
    width = max(chosen_buffer.width, rejected_buffer.width)
    chosen_buffer.finalize([chosen_input_path, chosen_labels_path], chosen_offsets_path)
    rejected_buffer.finalize([rejected_input_path, rejected_labels_path], rejected_offsets_path)
    lengths_mm = np.memmap(lengths_path, dtype=np.int32, mode="w+", shape=(write_idx,))
    lengths_mm[:] = np.maximum(
        np.asarray(chosen_buffer.lengths, dtype=np.int32),
        np.asarray(rejected_buffer.lengths, dtype=np.int32),
    )
    lengths_mm.flush()
    del lengths_mm
    chosen_buffer.discard()
    rejected_buffer.discard()
    print(
        f"  [dpo] 有效写入 {write_idx} 条（共扫描 {count} 条），"
        f"最长 {width} token（配置上界 {seq_len}）"
    )

    meta = {
        "format_version": 1,
        "layout": "ragged",
        "stage": "dpo",
        "count": write_idx,
        "valid_count": write_idx,
        "skipped_count": skipped,
        "seq_len": width,
        "configured_seq_len": seq_len,
        "total_tokens": int(sum(chosen_buffer.lengths) + sum(rejected_buffer.lengths)),
        "chosen_total_tokens": int(sum(chosen_buffer.lengths)),
        "rejected_total_tokens": int(sum(rejected_buffer.lengths)),
        "source": source_path.name,
        "source_fingerprint": _source_fingerprint(source_path),
        "tokenizer_fingerprint": _tokenizer_fingerprint(tokenizer),
        "split": _save_val_indices(val_indices, "dpo_val_indices.bin"),
        "files": {
            "chosen_input_ids": chosen_input_path.name,
            "chosen_labels": chosen_labels_path.name,
            "chosen_offsets": chosen_offsets_path.name,
            "rejected_input_ids": rejected_input_path.name,
            "rejected_labels": rejected_labels_path.name,
            "rejected_offsets": rejected_offsets_path.name,
            "lengths": lengths_path.name,
        },
        "chosen_input_ids_file": chosen_input_path.name,
        "chosen_labels_file": chosen_labels_path.name,
        "rejected_input_ids_file": rejected_input_path.name,
        "rejected_labels_file": rejected_labels_path.name,
    }

    meta_path = PROCESSED_DIR / "dpo_meta.json"
    with open(meta_path, "w", encoding="utf-8") as f:
        json.dump(meta, f, ensure_ascii=False, indent=2)

    return meta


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
    )
