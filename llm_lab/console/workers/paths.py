"""将控制面路径别名解析到项目允许根目录。"""

from __future__ import annotations

from pathlib import Path


def resolve_config_ref(alias: str | None) -> Path | None:
    if alias is None:
        return None
    root = Path.cwd().resolve()
    mapping = {
        "user": root / "user_config.yaml",
        # 默认配置随定义放在 core/，不是 llm_lab/config/ 的再导出目录。
        "default": root / "core" / "default_config.yaml",
    }
    try:
        return mapping[alias]
    except KeyError as exc:
        raise ValueError("未知配置别名") from exc


def resolve_output_ref(reference: str | None) -> Path | None:
    if reference is None:
        return None
    root = (Path.cwd() / "runs").resolve(strict=False)
    candidate = (Path.cwd() / reference).resolve(strict=False)
    if candidate != root and root not in candidate.parents:
        raise ValueError("输出路径超出 runs 根目录")
    return candidate
