from __future__ import annotations

import json

import pytest

from llm_lab.data.convert import (
    ConversionError,
    ConversionOptions,
    convert_file,
    normalize_record,
)


def write_jsonl(path, rows, *, bom=False):
    text = "\n".join(json.dumps(row, ensure_ascii=False) for row in rows) + "\n"
    path.write_text(text, encoding="utf-8-sig" if bom else "utf-8")
    return path


def read_jsonl(path):
    return [
        json.loads(line) for line in path.read_text(encoding="utf-8").splitlines() if line.strip()
    ]


def test_pretrain_skips_blank_and_dedupes(tmp_path):
    source = write_jsonl(
        tmp_path / "pre.jsonl",
        [
            {"text": "第一条"},
            {"text": "第一条"},
            {"text": "   "},
            {"text": "第二条"},
        ],
    )
    output = tmp_path / "out.jsonl"

    stats = convert_file(
        source,
        output,
        options=ConversionOptions(stage="pretrain", dedupe=True),
    )

    assert stats.read == 4
    assert stats.selected == 2
    assert stats.duplicates == 1
    assert stats.skipped == 1
    assert read_jsonl(output) == [{"text": "第一条"}, {"text": "第二条"}]


def test_without_dedupe_repeated_records_are_kept(tmp_path):
    """默认不开 --dedupe：重复记录必须原样保留。

    开启去重时才计算哈希并记录 seen；关闭时不做这些额外工作。
    """
    source = write_jsonl(
        tmp_path / "pre.jsonl",
        [{"text": "重复"}, {"text": "重复"}, {"text": "另一条"}],
    )
    output = tmp_path / "out.jsonl"

    stats = convert_file(
        source,
        output,
        options=ConversionOptions(stage="pretrain", dedupe=False),
    )

    assert stats.selected == 3
    assert stats.duplicates == 0
    assert read_jsonl(output) == [{"text": "重复"}, {"text": "重复"}, {"text": "另一条"}]


def test_pretrain_reads_bom_and_limit_stops_early(tmp_path):
    source = write_jsonl(
        tmp_path / "pre.jsonl",
        [{"text": f"text-{index}"} for index in range(10)],
        bom=True,
    )
    output = tmp_path / "out.jsonl"

    stats = convert_file(
        source,
        output,
        options=ConversionOptions(stage="pretrain"),
        limit=3,
    )

    assert stats.written == 3
    assert stats.read == 3
    assert len(read_jsonl(output)) == 3


def test_pretrain_accepts_input_output_records(tmp_path):
    source = write_jsonl(tmp_path / "pre.jsonl", [{"input": "故事开头", "output": "故事续写"}])
    output = tmp_path / "out.jsonl"

    convert_file(source, output, options=ConversionOptions(stage="pretrain"))

    assert read_jsonl(output) == [{"text": "故事开头\n故事续写"}]


def test_sft_supports_messages_and_instruction_formats(tmp_path):
    source = write_jsonl(
        tmp_path / "sft.jsonl",
        [
            {
                "messages": [
                    {"from": "human", "value": "1+1"},
                    {"from": "gpt", "value": "2"},
                ]
            },
            {
                "instruction": "解释过拟合",
                "input": "给初学者",
                "output": "过拟合是记住训练集。",
            },
        ],
    )
    output = tmp_path / "out.jsonl"

    convert_file(source, output, options=ConversionOptions(stage="sft"))
    rows = read_jsonl(output)

    assert rows[0]["conversations"] == [
        {"role": "user", "content": "1+1"},
        {"role": "assistant", "content": "2"},
    ]
    assert rows[1]["conversations"][0]["content"] == "解释过拟合\n\n给初学者"
    assert rows[1]["conversations"][-1] == {
        "role": "assistant",
        "content": "过拟合是记住训练集。",
    }


def test_sft_accepts_input_output_records(tmp_path):
    source = write_jsonl(tmp_path / "sft.jsonl", [{"input": "问题", "output": "回答"}])
    output = tmp_path / "out.jsonl"

    convert_file(source, output, options=ConversionOptions(stage="sft"))

    assert read_jsonl(output) == [
        {
            "conversations": [
                {"role": "user", "content": "问题"},
                {"role": "assistant", "content": "回答"},
            ]
        }
    ]


def test_dpo_supports_string_and_conversation_formats(tmp_path):
    source = write_jsonl(
        tmp_path / "dpo.jsonl",
        [
            {
                "prompt": "什么是梯度下降？",
                "chosen": "沿负梯度方向更新参数。",
                "rejected": "随便猜。",
            },
            {
                "chosen": [
                    {"role": "user", "content": "你好"},
                    {"role": "assistant", "content": "你好！"},
                ],
                "rejected": [
                    {"role": "user", "content": "你好"},
                    {"role": "assistant", "content": "走开。"},
                ],
            },
        ],
    )
    output = tmp_path / "out.jsonl"

    convert_file(source, output, options=ConversionOptions(stage="dpo"))
    rows = read_jsonl(output)

    assert rows[0]["chosen"][-1]["content"] == "沿负梯度方向更新参数。"
    assert rows[0]["rejected"][-1]["content"] == "随便猜。"
    assert rows[1]["chosen"][0]["role"] == "user"


def test_dpo_accepts_input_prompt_with_string_answers(tmp_path):
    source = write_jsonl(
        tmp_path / "dpo.jsonl",
        [{"input": "问题", "chosen": "好答案", "rejected": "差答案"}],
    )
    output = tmp_path / "out.jsonl"

    convert_file(source, output, options=ConversionOptions(stage="dpo"))
    row = read_jsonl(output)[0]

    assert row["chosen"] == [
        {"role": "user", "content": "问题"},
        {"role": "assistant", "content": "好答案"},
    ]
    assert row["rejected"][-1] == {"role": "assistant", "content": "差答案"}


def test_dpo_rejects_different_prompts(tmp_path):
    source = write_jsonl(
        tmp_path / "dpo.jsonl",
        [
            {
                "chosen": [
                    {"role": "user", "content": "问题 A"},
                    {"role": "assistant", "content": "好答案"},
                ],
                "rejected": [
                    {"role": "user", "content": "问题 B"},
                    {"role": "assistant", "content": "坏答案"},
                ],
            }
        ],
    )

    stats = convert_file(
        source,
        tmp_path / "out.jsonl",
        options=ConversionOptions(stage="dpo"),
        dry_run=True,
    )
    assert stats.selected == 0
    assert "prompt 不一致" in next(iter(stats.reasons))


def test_strict_mode_fails_on_first_invalid_record(tmp_path):
    source = write_jsonl(tmp_path / "bad.jsonl", [{"text": "  "}])

    with pytest.raises(ConversionError, match="为空"):
        convert_file(
            source,
            tmp_path / "out.jsonl",
            options=ConversionOptions(stage="pretrain", strict=True),
            dry_run=True,
        )


def test_refuses_to_overwrite_without_force(tmp_path):
    source = write_jsonl(tmp_path / "pre.jsonl", [{"text": "数据"}])
    output = write_jsonl(tmp_path / "out.jsonl", [{"text": "旧数据"}])

    with pytest.raises(ConversionError, match="--force"):
        convert_file(source, output, options=ConversionOptions(stage="pretrain"))

    convert_file(
        source,
        output,
        options=ConversionOptions(stage="pretrain"),
        force=True,
    )
    assert read_jsonl(output) == [{"text": "数据"}]


def test_shuffle_with_limit_is_deterministic(tmp_path):
    source = write_jsonl(
        tmp_path / "pre.jsonl",
        [{"text": f"text-{index}"} for index in range(20)],
    )

    first = tmp_path / "first.jsonl"
    second = tmp_path / "second.jsonl"
    options = ConversionOptions(stage="pretrain")
    convert_file(source, first, options=options, limit=5, shuffle=True, seed=7)
    convert_file(source, second, options=options, limit=5, shuffle=True, seed=7)

    assert read_jsonl(first) == read_jsonl(second)
    assert len(read_jsonl(first)) == 5


def test_reads_json_array_and_directory(tmp_path):
    source_dir = tmp_path / "source"
    source_dir.mkdir()
    (source_dir / "a.json").write_text(
        json.dumps([{"text": "A"}, {"text": "B"}], ensure_ascii=False),
        encoding="utf-8",
    )
    write_jsonl(source_dir / "b.jsonl", [{"text": "C"}])

    output = tmp_path / "out.jsonl"
    stats = convert_file(
        source_dir,
        output,
        options=ConversionOptions(stage="pretrain"),
    )

    assert stats.read == 3
    assert [row["text"] for row in read_jsonl(output)] == ["A", "B", "C"]


def test_normalize_record_instruction_and_unknown_role():
    record = normalize_record(
        {"instruction": "问题", "output": "回答"},
        ConversionOptions(stage="sft"),
    )
    assert record["conversations"][-1]["role"] == "assistant"

    with pytest.raises(ConversionError, match="不支持的消息角色"):
        normalize_record(
            {
                "messages": [
                    {"role": "tool", "content": "x"},
                    {"role": "assistant", "content": "y"},
                ]
            },
            ConversionOptions(stage="sft"),
        )
