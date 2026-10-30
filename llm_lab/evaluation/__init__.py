"""统一评估接口。"""

from .benchmark import run_benchmark
from .evaluator import EvaluationResult, Evaluator
from .metrics import PERPLEXITY_LIMIT, WeightedMetrics, preference_accuracy, safe_perplexity

__all__ = [
    "EvaluationResult",
    "Evaluator",
    "PERPLEXITY_LIMIT",
    "WeightedMetrics",
    "preference_accuracy",
    "safe_perplexity",
    "run_benchmark",
]
