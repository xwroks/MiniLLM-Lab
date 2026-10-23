"""数据清单与 Dataset；重型 Torch Dataset 按需加载。"""

from .manifest import DataManifest, fingerprint_tokenizer_directory

__all__ = [
    "DataManifest",
    "DPODataset",
    "MemmapDataset",
    "LengthBucketBatchSampler",
    "padding_tokens",
    "fingerprint_tokenizer_directory",
]


def __getattr__(name: str):
    if name in {"DPODataset", "MemmapDataset"}:
        from .datasets import DPODataset, MemmapDataset

        return {"DPODataset": DPODataset, "MemmapDataset": MemmapDataset}[name]
    if name in {"LengthBucketBatchSampler", "padding_tokens"}:
        from .batching import LengthBucketBatchSampler, padding_tokens

        return {
            "LengthBucketBatchSampler": LengthBucketBatchSampler,
            "padding_tokens": padding_tokens,
        }[name]
    raise AttributeError(name)
