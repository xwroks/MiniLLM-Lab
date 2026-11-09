"""版本化预处理数据清单。"""

from __future__ import annotations

import hashlib
import json
from dataclasses import asdict, dataclass
from pathlib import Path


@dataclass(frozen=True)
class DataManifest:
    """处理产物的版本化清单：形状、token 数、指纹与 train/val 划分。"""

    format_version: int
    stage: str
    count: int
    seq_len: int
    files: dict[str, str]
    tokenizer_fingerprint: str
    source: str
    skipped_count: int = 0
    lengths_file: str | None = None
    split: dict | None = None
    # 原始 jsonl 的 sha256：数据指纹据此判断"数据本身换了"
    source_fingerprint: str | None = None
    # 落盘布局：ragged（token 平铺 + offsets）或 fixed（旧版定宽）
    layout: str = "fixed"
    # 变长布局下的 token 总数（fixed 布局为空）
    total_tokens: int | None = None

    @classmethod
    def load(cls, path: str | Path) -> DataManifest:
        manifest_path = Path(path)
        try:
            raw = json.loads(manifest_path.read_text(encoding="utf-8"))
            if not isinstance(raw, dict):
                raise ValueError(f"清单顶层应为对象，实际是 {type(raw).__name__}")
            # 只取本 schema 认可的字段：prepare 的 meta 还携带 valid_count、
            # input_ids_file 之类训练侧冗余键，按 json.loads 原样解包会误报损坏
            known = {
                key: value
                for key, value in raw.items()
                if key in {field.name for field in cls.__dataclass_fields__.values()}
            }
            manifest = cls(**known)
        except (OSError, TypeError, ValueError, json.JSONDecodeError) as exc:
            raise ValueError(f"数据清单损坏或字段不完整: {manifest_path}: {exc}") from exc
        if manifest.format_version != 1 or manifest.count < 0 or manifest.seq_len <= 0:
            raise ValueError(f"数据清单字段非法: {manifest_path}")
        return manifest

    def save(self, path: str | Path) -> None:
        target = Path(path)
        target.parent.mkdir(parents=True, exist_ok=True)
        temp = target.with_suffix(target.suffix + ".tmp")
        temp.write_text(json.dumps(asdict(self), ensure_ascii=False, indent=2), encoding="utf-8")
        temp.replace(target)

    def validate(
        self,
        expected_stage: str,
        seq_len: int,
        tokenizer_fingerprint: str,
    ) -> None:
        errors: list[str] = []
        if self.stage != expected_stage:
            errors.append(f"stage: {self.stage} != {expected_stage}")
        if self.seq_len != seq_len:
            errors.append(f"seq_len: {self.seq_len} != {seq_len}")
        if self.tokenizer_fingerprint != tokenizer_fingerprint:
            errors.append("tokenizer fingerprint 不一致")
        if errors:
            raise ValueError("数据清单与训练配置不兼容:\n- " + "\n- ".join(errors))


def fingerprint_tokenizer_directory(path: str | Path) -> str:
    """基于 tokenizer 文件内容生成与路径、时间戳无关的指纹。"""
    directory = Path(path)
    digest = hashlib.sha256()
    files = sorted(
        item
        for item in directory.iterdir()
        if item.is_file() and item.name.startswith("tokenizer") and item.suffix == ".json"
    )
    if not files:
        raise FileNotFoundError(f"目录中没有 tokenizer JSON 文件: {directory}")
    for item in files:
        digest.update(item.name.encode("utf-8"))
        digest.update(b"\0")
        digest.update(item.read_bytes())
        digest.update(b"\0")
    return digest.hexdigest()
