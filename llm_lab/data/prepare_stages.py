"""三阶段预处理的实现体：pretrain / SFT / DPO 的 tokenize 与落盘。

输出目录、验证集判定与比例由 ``llm_lab/data/prepare.py`` 显式注入，
因此测试对 ``prepare.PROCESSED_DIR`` 等模块属性的替换仍然生效。
"""

from __future__ import annotations

import json
from collections.abc import Callable
from pathlib import Path

import numpy as np
from tqdm import tqdm
from transformers import AutoTokenizer

from llm_lab.data.prepare_helpers import (
    _content_key,
    _pretrain_tokens,
    _resolve_document_ids,
    _sample_conversations,
    _sample_preference_pair,
    _sample_text,
    _save_val_indices,
    _source_fingerprint,
    _TokenBuffer,
    _tokenizer_fingerprint,
    count_jsonl,
    iter_jsonl,
)


def preprocess_pretrain(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
    *,
    processed_dir: Path,
    is_val_sample: Callable[[str], bool],
    val_fraction: float,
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
    processed_dir.mkdir(parents=True, exist_ok=True)

    # 统计样本数
    count = count_jsonl(source_path, limit=subset_size)
    print(f"  [pretrain] 共 {count} 条样本")

    # 创建输出文件路径（变长布局：token 平铺 + offsets 索引）
    input_ids_path = processed_dir / "pretrain_input_ids.bin"
    labels_path = processed_dir / "pretrain_labels.bin"
    offsets_path = processed_dir / "pretrain_offsets.bin"
    lengths_path = processed_dir / "pretrain_lengths.bin"

    # 校验 tokenizer 必须有 bos/eos（缺失时给出明确报错）
    _resolve_document_ids(tokenizer)
    buffer = _TokenBuffer(processed_dir, "pretrain")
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

            if is_val_sample(_content_key(tokens)):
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
        "split": _save_val_indices(
            val_indices, "pretrain_val_indices.bin", processed_dir, val_fraction
        ),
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
    meta_path = processed_dir / "pretrain_meta.json"
    with open(meta_path, "w", encoding="utf-8") as f:
        json.dump(meta, f, ensure_ascii=False, indent=2)

    return meta


def preprocess_sft(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
    *,
    processed_dir: Path,
    is_val_sample: Callable[[str], bool],
    val_fraction: float,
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
    processed_dir.mkdir(parents=True, exist_ok=True)

    count = count_jsonl(source_path, limit=subset_size)
    print(f"  [sft] 共 {count} 条样本")

    input_ids_path = processed_dir / "sft_input_ids.bin"
    labels_path = processed_dir / "sft_labels.bin"
    offsets_path = processed_dir / "sft_offsets.bin"
    lengths_path = processed_dir / "sft_lengths.bin"

    buffer = _TokenBuffer(processed_dir, "sft")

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

        if is_val_sample(_content_key(all_input_ids)):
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
        "split": _save_val_indices(val_indices, "sft_val_indices.bin", processed_dir, val_fraction),
        "files": {
            "input_ids": input_ids_path.name,
            "labels": labels_path.name,
            "offsets": offsets_path.name,
            "lengths": lengths_path.name,
        },
        "input_ids_file": input_ids_path.name,
        "labels_file": labels_path.name,
    }

    meta_path = processed_dir / "sft_meta.json"
    with open(meta_path, "w", encoding="utf-8") as f:
        json.dump(meta, f, ensure_ascii=False, indent=2)

    return meta


def preprocess_dpo(
    source_path: Path,
    tokenizer: AutoTokenizer,
    seq_len: int,
    subset_size: int | None = None,
    *,
    processed_dir: Path,
    is_val_sample: Callable[[str], bool],
    val_fraction: float,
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
    processed_dir.mkdir(parents=True, exist_ok=True)

    count = count_jsonl(source_path, limit=subset_size)
    print(f"  [dpo] 共 {count} 条偏好对")

    # DPO 需要 4 个 token 文件 + 2 份 offsets（chosen 与 rejected 长度不同）
    chosen_input_path = processed_dir / "dpo_chosen_input_ids.bin"
    chosen_labels_path = processed_dir / "dpo_chosen_labels.bin"
    chosen_offsets_path = processed_dir / "dpo_chosen_offsets.bin"
    rejected_input_path = processed_dir / "dpo_rejected_input_ids.bin"
    rejected_labels_path = processed_dir / "dpo_rejected_labels.bin"
    rejected_offsets_path = processed_dir / "dpo_rejected_offsets.bin"
    lengths_path = processed_dir / "dpo_lengths.bin"

    chosen_buffer = _TokenBuffer(processed_dir, "dpo_chosen")
    rejected_buffer = _TokenBuffer(processed_dir, "dpo_rejected")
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

        if is_val_sample(_content_key(chosen_input) + _content_key(rejected_input)):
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
        "split": _save_val_indices(val_indices, "dpo_val_indices.bin", processed_dir, val_fraction),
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

    meta_path = processed_dir / "dpo_meta.json"
    with open(meta_path, "w", encoding="utf-8") as f:
        json.dump(meta, f, ensure_ascii=False, indent=2)

    return meta
