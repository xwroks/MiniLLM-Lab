"""数据预处理的纯逻辑层：样本解析、确定性切分与 token 落盘缓冲。

本模块不读取可被测试替换的路径常量：输出目录、验证集比例与桶数全部由调用方
显式传入，``llm_lab/data/prepare.py`` 负责把当前配置注入进来。
"""

from __future__ import annotations

import hashlib
import json
from collections.abc import Sequence
from pathlib import Path

import numpy as np
from transformers import AutoTokenizer

from llm_lab.data import fingerprint_tokenizer_directory
from llm_lab.hashing import sha256_file

PROJECT_ROOT = Path(__file__).resolve().parent.parent.parent
MODEL_DIR = PROJECT_ROOT / "llm_lab" / "model"


def _tokenizer_fingerprint(tokenizer: AutoTokenizer) -> str:
    path = getattr(tokenizer, "name_or_path", None) or (PROJECT_ROOT / "llm_lab" / "model")
    return fingerprint_tokenizer_directory(path)


def is_val_sample(content: str, *, fraction: float, buckets: int) -> bool:
    """按**训练内容**的确定性哈希判断它是否属于验证集。

    早期版本哈希的是整条 jsonl 记录：同一段文本只要 id/meta 不同就会被分到
    不同 split，训练集里就混进了验证集的样本，验证指标会偏乐观。
    只哈希真正进入训练的内容，重复文本必然落在同一个 split。
    """
    digest = hashlib.sha256(content.encode("utf-8")).hexdigest()
    return int(digest, 16) % buckets < int(fraction * buckets)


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


def _save_val_indices(
    indices: list[int], file_name: str, processed_dir: Path, fraction: float
) -> dict:
    """把验证集中的样本下标（升序）写入 uint32 索引文件，并返回 meta 里的 split 字段。"""
    array = np.asarray(sorted(indices), dtype="<u4")
    array.tofile(processed_dir / file_name)
    return {
        "method": "sha256-content-5pct",
        "val_fraction": fraction,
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
