# -*- coding: utf-8 -*-
"""按日期区间切片日线回测缓存，保留预热区间，供 cmd/backtest 做分年度/样本外验证。"""
import json
import sys


def main() -> int:
    if len(sys.argv) != 5:
        print("usage: backtest_period_slice.py <src.json> <dst.json> <start:YYYY-MM-DD> <end:YYYY-MM-DD>")
        return 2
    src, dst, start, end = sys.argv[1:5]
    with open(src, "r", encoding="utf-8") as f:
        data = json.load(f)
    bars = {}
    for code, rows in data.get("bars", {}).items():
        keep = [r for r in rows if start <= r.get("date", "") <= end]
        if keep:
            bars[code] = keep
    out = dict(data)
    out["bars"] = bars
    out["index"] = [r for r in data.get("index", []) if start <= r.get("date", "") <= end]
    meta = dict(out.get("meta") or {})
    meta["slice_start"] = start
    meta["slice_end"] = end
    meta["slice_stocks"] = len(bars)
    out["meta"] = meta
    with open(dst, "w", encoding="utf-8") as f:
        json.dump(out, f, ensure_ascii=False)
    print(f"wrote {dst}: stocks={len(bars)} index={len(out['index'])} range={start}..{end}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
