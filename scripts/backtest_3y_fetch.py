# -*- coding: utf-8 -*-
"""构建 3 年 A 股高流动性样本日线缓存（腾讯前复权日K，分两段拼接 <=960 根）。

输入：cache/universe_top100.tsv（生产最新快照按成交额排序的代码/名称）
输出：cache/backtest_3y_topN.json（bars/index/names/sectors/meta）
"""
import concurrent.futures
import json
import os
import sys
import threading
import time
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TSV = os.path.join(ROOT, "cache", "universe_top500.tsv")
OUT = os.environ.get("OUT_PATH") or os.path.join(ROOT, "cache", "backtest_3y_top500.json")
LIMIT = int(os.environ.get("UNIVERSE_LIMIT", "500"))
RECENT_COUNT = 640
OLDER_COUNT = 360
OLDER_END = "2024-06-28"
INDEX_CODE = "sh000300"

_lock = threading.Lock()
_done = 0


def fetch_url(url, timeout=20):
    req = urllib.request.Request(url, headers={
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
        "Referer": "http://finance.qq.com",
    })
    return urllib.request.urlopen(req, timeout=timeout).read()


def fetch_kline(code, count, end=""):
    param = f"{code},day,{''},{end},{count},qfq"
    url = "https://proxy.finance.qq.com/ifzqgtimg/appstock/app/newfqkline/get?param=" + param
    last_err = None
    for attempt in range(5):
        try:
            payload = json.loads(fetch_url(url))
            data = payload.get("data", {}).get(code, {})
            rows = data.get("qfqday") or data.get("day") or []
            if rows:
                return rows
            last_err = RuntimeError("empty kline")
        except Exception as exc:  # noqa: BLE001
            last_err = exc
        time.sleep(0.6 * (attempt + 1))
    raise RuntimeError(f"{code} {end or 'recent'}: {last_err}")


def parse_rows(rows):
    out = []
    for row in rows:
        if len(row) < 6:
            continue
        date = row[0][:10]
        try:
            o, c, h, l = float(row[1]), float(row[2]), float(row[3]), float(row[4])
            v = int(float(row[5]))
        except (TypeError, ValueError):
            continue
        if o <= 0 or c <= 0 or h <= 0 or l <= 0:
            continue
        out.append({"date": date, "open": o, "high": h, "low": l, "close": c, "volume": v})
    return out


def fetch_stock(code):
    recent, older = [], []
    try:
        recent = parse_rows(fetch_kline(code, RECENT_COUNT))
    except Exception:  # noqa: BLE001
        pass
    try:
        older = parse_rows(fetch_kline(code, OLDER_COUNT, OLDER_END))
    except Exception:  # noqa: BLE001
        pass
    if not recent and not older:
        raise RuntimeError("no kline data")
    by_date = {b["date"]: b for b in older}
    for b in recent:
        by_date[b["date"]] = b
    bars = [by_date[d] for d in sorted(by_date)]
    return code, bars


def main():
    global _done
    if not os.path.exists(TSV):
        raise SystemExit(f"missing {TSV}")
    universe = []
    with open(TSV, "r", encoding="utf-8-sig") as f:
        header = f.readline()
        for line in f:
            parts = line.rstrip("\n").split("\t")
            if len(parts) >= 2 and parts[0].strip():
                universe.append((parts[0].strip(), parts[1].strip()))
    universe = universe[:LIMIT]
    print(f"universe={len(universe)} limit={LIMIT}", flush=True)

    index_rows = parse_rows(fetch_kline(INDEX_CODE, RECENT_COUNT))
    index_old = parse_rows(fetch_kline(INDEX_CODE, OLDER_COUNT, OLDER_END))
    idx_map = {b["date"]: b for b in index_old}
    for b in index_rows:
        idx_map[b["date"]] = b
    index_bars = [idx_map[d] for d in sorted(idx_map)]
    print(f"index={len(index_bars)} {index_bars[0]['date']}~{index_bars[-1]['date']}", flush=True)

    bars, names, failed = {}, {}, []
    total = len(universe)

    def work(item):
        code, name = item
        try:
            c, bs = fetch_stock(code)
            return code, name, bs, None
        except Exception as exc:  # noqa: BLE001
            return code, name, [], str(exc)

    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as ex:
        for code, name, bs, err in ex.map(work, universe):
            with _lock:
                _done += 1
                if err or len(bs) < 150:
                    failed.append((code, err or f"bars={len(bs)}"))
                else:
                    bars[code] = bs
                    names[code] = name
                if _done % 25 == 0 or _done == total:
                    print(f"progress {_done}/{total} ok={len(bars)} failed={len(failed)}", flush=True)

    payload = {
        "bars": bars,
        "index": index_bars,
        "names": names,
        "sectors": {c: "行业未知:" + c for c in bars},
        "meta": {
            "source": "tencent_newfqkline_qfq",
            "universe": "production_top_amount_A_share_ex_st",
            "requested": total,
            "loaded": len(bars),
            "failed": failed[:40],
            "recent_count": RECENT_COUNT,
            "older_count": OLDER_COUNT,
            "older_end": OLDER_END,
            "generated_at": time.strftime("%Y-%m-%d %H:%M:%S"),
        },
    }
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(payload, f, ensure_ascii=False, separators=(",", ":"))
    size_mb = os.path.getsize(OUT) / 1024 / 1024
    print(f"saved {OUT} stocks={len(bars)} size={size_mb:.1f}MB failed={len(failed)}", flush=True)
    if failed:
        print("failed_sample=", failed[:10], flush=True)


if __name__ == "__main__":
    main()