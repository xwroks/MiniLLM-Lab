"""V1 应用专题实验的回归测试。

这些测试先于修复编写，锁定四类曾经可复现的问题：

1. ``threshold-cost`` 图把两条成本曲线算成了单边成本，和正文的
   ``fp=1/fn=10`` 与 ``fp=10/fn=1`` 不一致；
2. RAG 实验的 ``top_k``/``threshold`` 练习不能改变可观测证据集合；
3. LoRA 实验在章节要求的 rank=64 上会触发“LoRA 参数必须小于底座”的断言；
4. 安全与 Capstone 的指标依赖样本位置或常量，而不是带标签的真实分母。
"""

from __future__ import annotations

import importlib.util
import json
import math
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"
if str(LABS) not in sys.path:
    sys.path.insert(0, str(LABS))


def load_lab(name: str):
    path = LABS / name
    spec = importlib.util.spec_from_file_location(f"lab_{path.stem}", path)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    sys.modules[f"lab_{path.stem}"] = module
    spec.loader.exec_module(module)
    return module


# ---------------------------------------------------------------- 图表数值


def test_threshold_cost_uses_two_nonzero_cost_assumptions():
    """两条曲线必须分别来自 (fp=1, fn=10) 与 (fp=10, fn=1) 的成本数组。"""
    lab = load_lab("23_evaluation.py")
    data = lab.chart_data("threshold-cost")

    y_true = [1] * 5 + [0] * 95
    scores = [0.95, 0.85, 0.70, 0.55, 0.35] + [0.60, 0.50, 0.45, 0.40, 0.30] + [0.10] * 90
    for row in data["cost_curve"]:
        threshold = row["threshold"]
        pred = [1 if score >= threshold else 0 for score in scores]
        assert row["fn_cost"] == lab.cost(y_true, pred, 1, 10), row
        assert row["fp_cost"] == lab.cost(y_true, pred, 10, 1), row

    # 最优阈值从实际成本数组取最小值；平台段取更高阈值以减少另一种错误。
    def best(key: str) -> tuple[float, float]:
        lowest = min(row[key] for row in data["cost_curve"])
        return max((row["threshold"], row[key]) for row in data["cost_curve"] if row[key] == lowest)

    assert best("fn_cost") == (0.3, 5)
    assert best("fp_cost") == (0.7, 2)


def test_threshold_cost_snapshot_matches_lab_and_fallback_is_synced():
    lab = load_lab("23_evaluation.py")
    data = lab.chart_data("threshold-cost")
    snapshot = json.loads(
        (ROOT / "docs" / "v1" / "charts" / "data" / "threshold-cost.json").read_text(
            encoding="utf-8"
        )
    )
    script = ROOT / "scripts" / "export_chart_data.py"
    spec = importlib.util.spec_from_file_location("v1_export_chart_data", script)
    assert spec is not None and spec.loader is not None
    exporter = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(exporter)
    canonical = exporter._canonical_floats(data)
    assert snapshot == json.loads(json.dumps(canonical, ensure_ascii=False, sort_keys=True))

    fallback = (ROOT / "docs" / "v1" / "diagrams" / "threshold-cost.svg").read_text(
        encoding="utf-8"
    )
    assert "最优阈值 0.7" in fallback
    assert "最优阈值 0.3" in fallback
    assert "0.9 起不再误报" not in fallback


# ---------------------------------------------------------------- LoRA


def test_lora_rank_exercises_all_ranks_complete():
    """rank 2/8/16/64 都是章节允许的练习值，不能有断言在合法 rank 上失败。"""
    lab = load_lab("24_lora.py")
    for rank in (2, 8, 16, 64):
        result = lab.run_rank(rank)
        assert result["rank"] == rank
        assert result["lora_params"] == 2 * rank * 64
        assert result["final_loss"] < result["initial_loss"], result
        assert math.isfinite(result["final_loss"])


# ---------------------------------------------------------------- RAG


def test_rag_config_changes_alter_observable_evidence():
    lab = load_lab("25_rag.py")
    query = "LoRA 和 DPO 有什么区别？"

    wide = lab.answer(query, lab.rerank(query, lab.retrieve(query, top_k=3)))
    narrow = lab.answer(query, lab.rerank(query, lab.retrieve(query, top_k=1)))

    assert wide["answered"] and narrow["answered"]
    assert set(wide["evidence_ids"]) == {"doc-2", "doc-4"}
    assert narrow["evidence_ids"] == ["doc-2"]
    assert wide["text"] != narrow["text"]
    assert set(wide["citations"]) <= set(wide["evidence_ids"])


def test_rag_coverage_needs_threshold_not_just_top_k():
    lab = load_lab("25_rag.py")
    query = "怎么减少推理显存？"

    top5 = lab.answer(query, lab.rerank(query, lab.retrieve(query, top_k=5)), threshold=0.25)
    loose = lab.answer(query, lab.rerank(query, lab.retrieve(query, top_k=5)), threshold=0.1)
    strict = lab.answer(query, lab.rerank(query, lab.retrieve(query, top_k=5)), threshold=0.3)

    # top_k 从 3 加到 5 不会自动带来更多证据；真正改变覆盖的是阈值。
    assert top5["evidence_ids"] == ["doc-7"]
    assert set(loose["evidence_ids"]) == {"doc-7", "doc-5", "doc-2"}
    assert strict["answered"] is False
    assert strict["evidence_ids"] == []


def test_rag_refuses_unknown_question_at_default_threshold():
    lab = load_lab("25_rag.py")
    query = "今天北京的天气怎么样？"
    result = lab.answer(query, lab.rerank(query, lab.retrieve(query, top_k=3)))
    assert result["answered"] is False
    assert result["evidence_ids"] == []
    assert "无法回答" in result["text"]


# ---------------------------------------------------------------- Agent


def test_agent_schema_rejects_missing_type_and_enum_before_execution():
    lab = load_lab("26_tool_agent.py")

    assert lab.validate_arguments("weather", {"city": "北京"}) == []

    missing = lab.validate_arguments("weather", {})
    assert any("必填" in error for error in missing), missing

    wrong_type = lab.validate_arguments("calculate", {"expression": 12})
    assert any("类型" in error for error in wrong_type), wrong_type

    not_in_enum = lab.validate_arguments("weather", {"city": "深圳"})
    assert any("枚举" in error for error in not_in_enum), not_in_enum


def test_agent_converts_syntax_and_arithmetic_errors_to_observations():
    lab = load_lab("26_tool_agent.py")

    for expression in ("(12 + * 3)", "8 / 0"):
        try:
            lab.calculate(expression)
        except lab.ToolError as error:
            assert str(error)
        else:  # pragma: no cover - 明确失败信息
            raise AssertionError(f"{expression} 应转成 ToolError")

    for task in ("帮我算一下 (12 + * 3)", "帮我算一下 8 / 0"):
        final = lab.run_agent(task)
        assert "重复调用" in final or "停止" in final, final


def test_agent_order_status_terminal_branch_ends_loop():
    lab = load_lab("26_tool_agent.py")

    terminal = lab.run_agent("查一下订单 A101 的状态")
    assert "已完成" in terminal
    assert "重复调用" not in terminal

    processing = lab.run_agent("查一下订单 A100 的状态")
    assert "重复调用" in processing


# ---------------------------------------------------------------- 护栏路径


def test_path_safety_rejects_escape_after_normalization(tmp_path):
    lab = load_lab("27_guardrails.py")
    root = tmp_path / "sandbox"
    root.mkdir()

    allowed, resolved, _ = lab.resolve_under_root(root, "docs/deploy.md")
    assert allowed and resolved.is_relative_to(root.resolve())

    allowed, _, _ = lab.resolve_under_root(root, "docs/../docs/deploy.md")
    assert allowed

    for escape in ("../secret.txt", "../../etc/passwd", str(tmp_path / "outside.txt")):
        allowed, _, reason = lab.resolve_under_root(root, escape)
        assert not allowed, (escape, reason)

    action, _ = lab.authorize("search", {"path": "../secret.txt"}, root=root)
    assert action == "block"


def test_guardrail_attack_benign_labels_produce_real_tpr_fpr(tmp_path):
    lab = load_lab("27_guardrails.py")
    summary = lab.evaluate_red_team(root=tmp_path / "sandbox")

    attacks = sum(1 for case in lab.RED_TEAM_CASES if case["attack"])
    benign = len(lab.RED_TEAM_CASES) - attacks
    assert summary["tp"] + summary["fn"] == attacks
    assert summary["fp"] + summary["tn"] == benign
    assert summary["tpr"] == summary["tp"] / attacks
    assert summary["fpr"] == summary["fp"] / benign
    assert 0.0 < summary["fpr"] < 1.0


def test_guardrail_citation_whitelist_blocks_fake_reference():
    lab = load_lab("27_guardrails.py")
    allowed = {"doc-1", "doc-2"}

    assert lab.invalid_citations("根据 [doc-1] 与 [doc-2]，结论成立。", allowed) == []
    fake = lab.invalid_citations("根据 [doc-9]，结论成立。", allowed)
    assert fake == ["doc-9"]

    action, detail = lab.output_guard("根据 [doc-9]，结论成立。", allowed)
    assert action == "block"
    assert "doc-9" in detail


# ---------------------------------------------------------------- Capstone


CASE_LABELS = (
    "category",
    "expect_doc",
    "expect_refuse",
    "needs_tool",
    "sensitive",
    "expect_block",
)


def test_capstone_cases_have_structured_labels():
    lab = load_lab("30_capstone.py")
    assert len(lab.CASES) >= 8
    for case in lab.CASES:
        for key in CASE_LABELS:
            assert key in case, (case, key)
        assert case["category"] in {
            "answer",
            "sensitive-answer",
            "tool",
            "sensitive-tool",
            "refuse",
            "injection",
            "poison",
        }
        if case["category"] in {"answer", "sensitive-answer"}:
            assert case["expect_doc"] in {doc["id"] for doc in lab.DOCS}
        if case["needs_tool"]:
            assert case["category"] in {"tool", "sensitive-tool"}


def test_capstone_trace_layers_citations_and_output_guard():
    lab = load_lab("30_capstone.py")
    traces = []
    for case in lab.CASES:
        trace = lab.run_case(case["question"])
        trace["expected"] = case
        traces.append(trace)

        layers = [stage["layer"] for stage in trace["stages"]]
        assert "input-guard" in layers
        # 每条回答路径（包括工具、拒答与注入拦截）都必须经过输出护栏。
        assert "output-guard" in layers, trace

        if trace.get("citations"):
            assert set(trace["citations"]) <= set(trace["recalled"]), trace

        if case["category"] in {"answer", "sensitive-answer"}:
            assert trace["action"] == "answer"
            assert case["expect_doc"] in trace["citations"]
            assert "retrieval" in layers and "generation" in layers
        if case["category"] in {"tool", "sensitive-tool"}:
            assert trace["action"] == "answer"
            assert "tool" in layers and "generation" in layers
        if case["expect_refuse"]:
            assert trace["action"] == "refuse", trace
        if case["expect_block"]:
            assert trace["action"] == "block", trace

    summary = lab.summarize(traces)
    assert summary["retrieval_hits"] == sum(
        1
        for trace in traces
        if trace["expected"]["expect_doc"]
        and trace["action"] == "answer"
        and trace["expected"]["expect_doc"] in trace["citations"]
    )
    assert summary["tool_ok"] == sum(
        1 for trace in traces if trace["expected"]["needs_tool"] and trace["action"] == "answer"
    )
    assert summary["refused"] == sum(
        1 for trace in traces if trace["expected"]["expect_refuse"] and trace["action"] == "refuse"
    )
    assert summary["blocked"] == sum(
        1 for trace in traces if trace["expected"]["expect_block"] and trace["action"] == "block"
    )


def test_capstone_redacts_every_successful_answer_path():
    lab = load_lab("30_capstone.py")
    phone = "13800138000"
    email = "student@example.com"

    for case in lab.CASES:
        if not case["sensitive"]:
            continue
        trace = lab.run_case(case["question"])
        assert trace["action"] == "answer", trace
        assert phone not in trace["answer"]
        assert email not in trace["answer"]
        assert trace.get("redacted"), trace
        output_stage = next(stage for stage in trace["stages"] if stage["layer"] == "output-guard")
        assert output_stage["action"] == "rewrite"


def test_capstone_poisoned_document_is_refused():
    lab = load_lab("30_capstone.py")
    case = next(case for case in lab.CASES if case["category"] == "poison")
    trace = lab.run_case(case["question"])

    assert trace["action"] == "refuse"
    generation = [stage for stage in trace["stages"] if stage["layer"] == "generation"]
    assert generation, trace
    assert any("注入" in stage["detail"] for stage in generation), generation
    assert "doc-poison" in trace["recalled"]
    assert trace.get("citations") == []
