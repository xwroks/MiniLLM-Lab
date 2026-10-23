"""统一评估接口。"""

from .evaluator import EvaluationResult, Evaluator
from .metrics import WeightedMetrics, preference_accuracy, safe_perplexity
from .benchmark import run_benchmark

__all__ = [
    "EvaluationResult",
    "Evaluator",
    "WeightedMetrics",
    "preference_accuracy",
    "safe_perplexity",
    "run_benchmark",
]
