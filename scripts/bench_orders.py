#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""P5 · 订单链路压测（只压预览与只读接口，不产生真实订单）。

默认混合：70% 条件单预览、15% 订单列表、15% 组合风控快照。
验收口径：P99 < 200ms、错误率 ≤ 1%（可用 --p99 / --max-error 调整）。

用法：
  python scripts/bench_orders.py --requests 10000 --concurrency 20
  python scripts/bench_orders.py --requests 2000 --concurrency 10 --code sh600036
"""
import argparse
import json
import os
import sys
import threading
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from p5_common import (BASE, ROOT, make_op, call, register_temp_user, admin_login, purge_user,
                       percentiles, ensure_dir, write_json, write_md)

CODE_DEFAULT = "sh600036"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--requests", type=int, default=10000)
    ap.add_argument("--concurrency", type=int, default=20)
    ap.add_argument("--warmup", type=int, default=30)
    ap.add_argument("--code", default=CODE_DEFAULT)
    ap.add_argument("--p99", type=float, default=200.0, help="P99 阈值（ms）")
    ap.add_argument("--max-error", type=float, default=0.01, help="错误率阈值（0.01=1%）")
    ap.add_argument("--admin-pass", default="sherry")
    ap.add_argument("--outdir", default=os.path.join(ROOT, "reports"))
    args = ap.parse_args()

    ensure_dir(args.outdir)
    ts = time.strftime("%Y%m%d_%H%M%S")

    # 每个线程独立会话（独立 Cookie），模拟多用户并发。
    sessions = [make_op() for _ in range(args.concurrency)]
    user, uid, password = register_temp_user(sessions[0], "bench")
    for op in sessions[1:]:
        st, d, _ = call(op, BASE, "/api/login", "POST", {"username": user, "password": password})
        if st != 200:
            raise RuntimeError("压测会话登录失败: %s %s" % (st, d))

    lat, lock = [], threading.Lock()
    codes = {}
    errors = []

    def one(op, i):
        r = i % 20
        if r < 14:
            path, method, body = "/api/orders/preview", "POST", {
                "code": args.code, "side": "buy", "order_type": "market", "shares": 100}
        elif r < 17:
            path, method, body = "/api/orders?limit=20", "GET", None
        else:
            path, method, body = "/api/risk/portfolio", "GET", None
        st, payload, ms = call(op, BASE, path, method, body, timeout=30)
        with lock:
            lat.append(ms)
            codes[st] = codes.get(st, 0) + 1
            if st == 0 or st >= 500:
                errors.append("%s %s %s" % (path, st, payload))

    # 预热
    for i in range(args.warmup):
        one(sessions[i % args.concurrency], i)

    lat.clear()
    codes.clear()
    errors.clear()

    counter = {"i": 0}

    def worker(op):
        while True:
            with lock:
                if counter["i"] >= args.requests:
                    return
                i = counter["i"]
                counter["i"] += 1
            one(op, i)

    t0 = time.time()
    threads = [threading.Thread(target=worker, args=(sessions[i],)) for i in range(args.concurrency)]
    for t in threads:
        t.start()
    for t in threads:
        t.join()
    elapsed = time.time() - t0

    # 确认压测没有产生真实订单
    st, o, _ = call(sessions[0], BASE, "/api/orders?limit=200")
    orders = len((o or {}).get("orders") or []) if st == 200 else -1

    try:
        admin = make_op()
        admin_login(admin, "admin", args.admin_pass)
        purge_user(admin, uid, user)
    except Exception as e:
        print("[warn] 清理临时账号失败：%s" % e)

    p = percentiles(lat, (50, 90, 95, 99))
    rps = round(len(lat) / elapsed, 1) if elapsed > 0 else 0
    err_rate = len(errors) / max(1, len(lat))
    summary = {
        "requests": len(lat), "concurrency": args.concurrency, "elapsed_sec": round(elapsed, 2),
        "rps": rps, "latency_ms": p, "max_ms": round(max(lat), 2) if lat else 0,
        "status_hist": codes, "error_count": len(errors), "error_rate": round(err_rate, 4),
        "errors": errors[:30], "orders_created": orders,
        "thresholds": {"p99_ms": args.p99, "max_error_rate": args.max_error},
    }
    ok = p["p99"] <= args.p99 and err_rate <= args.max_error and orders <= 0
    summary["verdict"] = "PASS" if ok else "FAIL"
    write_json(os.path.join(args.outdir, "bench_%s.json" % ts), summary)

    md = ["# 订单链路压测报告 %s" % ts, "",
          "- 结论：**%s**" % summary["verdict"],
          "- 请求 %d，并发 %d，耗时 %.1fs，吞吐 %.1f rps" % (len(lat), args.concurrency, elapsed, rps),
          "- 延迟：p50 %.1f / p90 %.1f / p95 %.1f / p99 %.1f / max %.1f ms" %
          (p["p50"], p["p90"], p["p95"], p["p99"], summary["max_ms"]),
          "- 错误 %d（%.2f%%），状态码分布 %s" % (len(errors), err_rate * 100, json.dumps(codes, ensure_ascii=False)),
          "- 压测期间新增订单：%d（应为 0）" % orders,
          "- 阈值：P99 ≤ %.0fms，错误率 ≤ %.2f%%" % (args.p99, args.max_error * 100)]
    if errors:
        md += ["", "## 错误（前 20）", ""] + ["- %s" % e for e in errors[:20]]
    write_md(os.path.join(args.outdir, "bench_%s.md" % ts), md)

    print("[bench] 结论 %s：%d 请求 / %.1f rps / p99 %.1fms / 错误 %.2f%% / 新增订单 %d" %
          (summary["verdict"], len(lat), rps, p["p99"], err_rate * 100, orders))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
