#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""P5 · 长时间稳定性浸泡（soak）。

周期采样：健康检查、账户数据、组合风控快照、条件单预览、订单列表、（可选）管理端数据源状态。
持续校验不变量（无资损）：权益/现金/持仓非负、权益=现金+持仓市值、预览不产生订单、服务不返回 5xx。

用法：
  python scripts/soak.py --minutes 1440 --interval 60
  python scripts/soak.py --minutes 5 --interval 15 --admin-pass sherry
输出：reports/soak_<时间戳>.jsonl（逐次采样）与 .json / .md（汇总与结论）
"""
import argparse
import json
import os
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from p5_common import (BASE, ADMIN, ROOT, make_op, call, register_temp_user, admin_login,
                       purge_user, percentiles, find_pids, proc_memory_mb, db_size_mb,
                       ensure_dir, write_json, write_md)

CODE = "sh600036"


def invariants(data, risk):
    """返回违反的不变量列表（空表示全部通过）。"""
    bad = []
    acct = (data or {}).get("account") or {}
    cash = float(acct.get("cash") or 0)
    positions = acct.get("positions") or []
    mv = 0.0
    for p in positions:
        shares = float(p.get("shares") or 0)
        val = float(p.get("market_value") or 0)
        if shares < 0:
            bad.append("持仓股数为负: %s %.0f" % (p.get("code"), shares))
        if val < -0.01:
            bad.append("持仓市值为负: %s %.2f" % (p.get("code"), val))
        mv += val
    if cash < -0.01:
        bad.append("现金为负: %.2f" % cash)
    total = float((data or {}).get("total_assets") or 0)
    if abs(total - (cash + mv)) > 1.0:
        bad.append("权益不等于现金+持仓市值: %.2f vs %.2f" % (total, cash + mv))
    if risk and risk.get("ok"):
        if abs(float(risk.get("equity") or 0) - total) > 1.0:
            bad.append("风控快照权益与账户不一致")
        if float(risk.get("drawdown_pct") or 0) < -0.01:
            bad.append("回撤为负")
    return bad


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--minutes", type=float, default=1440, help="运行时长（分钟），默认 24 小时")
    ap.add_argument("--interval", type=float, default=60, help="采样间隔（秒）")
    ap.add_argument("--admin-user", default="admin")
    ap.add_argument("--admin-pass", default="")
    ap.add_argument("--outdir", default=os.path.join(ROOT, "reports"))
    args = ap.parse_args()

    ensure_dir(args.outdir)
    ts = time.strftime("%Y%m%d_%H%M%S")
    jsonl = os.path.join(args.outdir, "soak_%s.jsonl" % ts)

    player = make_op()
    user, uid, _ = register_temp_user(player, "soak")
    admin = None
    if args.admin_pass:
        admin = make_op()
        try:
            admin_login(admin, args.admin_user, args.admin_pass)
        except Exception as e:
            print("[warn] 管理端不可用，跳过数据源巡检：%s" % e)
            admin = None

    st, orders0, _ = call(player, BASE, "/api/orders?limit=200")
    base_orders = len((orders0 or {}).get("orders") or []) if st == 200 else 0

    lat = {"health": [], "data": [], "risk": [], "preview": [], "orders": []}
    errors, violations, samples = [], [], 0
    start = time.time()
    deadline = start + args.minutes * 60
    version = ""
    print("[soak] 开始：%.1f 分钟，间隔 %.0f 秒，临时账号 %s" % (args.minutes, args.interval, user))

    try:
        while time.time() < deadline:
            samples += 1
            tick = {"t": time.strftime("%Y-%m-%d %H:%M:%S")}
            st, h, ms = call(player, BASE, "/api/health", timeout=15)
            lat["health"].append(ms)
            tick["health_ms"] = round(ms, 1)
            if st != 200 or (h or {}).get("status") != "ok":
                errors.append("health %s %s" % (st, h))
            else:
                version = h.get("version", version)
                tick["version"] = version

            st, d, ms = call(player, BASE, "/api/data", timeout=30)
            lat["data"].append(ms)
            tick["data_ms"] = round(ms, 1)
            if st >= 500 or st == 0:
                errors.append("data %s" % st)

            st, r, ms = call(player, BASE, "/api/risk/portfolio", timeout=15)
            lat["risk"].append(ms)
            tick["risk_ms"] = round(ms, 1)
            if st >= 500 or st == 0:
                errors.append("risk %s" % st)

            st, p, ms = call(player, BASE, "/api/orders/preview", "POST",
                             {"code": CODE, "side": "buy", "order_type": "market", "shares": 100}, timeout=30)
            lat["preview"].append(ms)
            tick["preview_ms"] = round(ms, 1)
            pv = (p or {}).get("preview") or {}
            tick["preview_reject"] = pv.get("reject_reason") or (p or {}).get("error")
            if st >= 500 or st == 0:
                errors.append("preview %s" % st)

            st, o, ms = call(player, BASE, "/api/orders?limit=200", timeout=15)
            lat["orders"].append(ms)
            tick["orders_ms"] = round(ms, 1)
            n_orders = len((o or {}).get("orders") or []) if st == 200 else -1
            tick["orders"] = n_orders
            if n_orders >= 0 and n_orders > base_orders:
                violations.append("预览产生了订单：%d → %d" % (base_orders, n_orders))

            bad = invariants(d, r)
            if bad:
                violations.extend(bad)
            tick["equity"] = (d or {}).get("total_assets")
            tick["violations"] = bad

            pids = find_pids()
            tick["pids"] = pids
            tick["mem_mb"] = proc_memory_mb(pids[0]) if pids else None
            tick["db_mb"] = db_size_mb()
            if not pids:
                errors.append("服务进程不存在")

            if admin:
                st, m, ms = call(admin, ADMIN, "/api/admin/ops/market", timeout=30)
                tick["admin_market_ms"] = round(ms, 1)
                if st >= 500 or st == 0:
                    errors.append("admin market %s" % st)

            with open(jsonl, "a", encoding="utf-8") as f:
                f.write(json.dumps(tick, ensure_ascii=False) + "\n")
            time.sleep(max(1.0, args.interval))
    except KeyboardInterrupt:
        print("[soak] 手动中断")
    finally:
        cleanup = None
        if admin:
            cleanup = purge_user(admin, uid, user)
        else:
            try:
                a2 = make_op()
                admin_login(a2, args.admin_user, args.admin_pass or "sherry")
                cleanup = purge_user(a2, uid, user)
            except Exception as e:
                cleanup = ("skip", str(e))

    elapsed = time.time() - start
    summary = {
        "started_at": time.strftime("%Y-%m-%d %H:%M:%S", time.localtime(start)),
        "elapsed_sec": round(elapsed, 1),
        "samples": samples,
        "interval_sec": args.interval,
        "version": version,
        "latency_ms": {k: percentiles(v) for k, v in lat.items() if v},
        "error_count": len(errors),
        "errors": errors[:50],
        "violation_count": len(violations),
        "violations": violations[:50],
        "db_mb": db_size_mb(),
        "log": jsonl,
    }
    summary["verdict"] = "PASS" if (not errors and not violations and samples > 0) else "FAIL"
    write_json(os.path.join(args.outdir, "soak_%s.json" % ts), summary)

    md = ["# Soak 报告 %s" % ts, "",
          "- 结论：**%s**" % summary["verdict"],
          "- 时长：%.1f 分钟，采样 %d 次，间隔 %.0f 秒" % (elapsed / 60, samples, args.interval),
          "- 版本：v%s" % version,
          "- 错误 %d 条，不变量违反 %d 条" % (len(errors), len(violations)),
          "- 数据库：%.2f MB" % (summary["db_mb"] or 0),
          "", "## 延迟（ms）", "", "| 接口 | p50 | p90 | p95 | p99 |", "|---|---|---|---|---|"]
    for k, v in summary["latency_ms"].items():
        md.append("| %s | %.1f | %.1f | %.1f | %.1f |" % (k, v["p50"], v["p90"], v["p95"], v["p99"]))
    if errors:
        md += ["", "## 错误（前 20）", ""] + ["- %s" % e for e in errors[:20]]
    if violations:
        md += ["", "## 不变量违反（前 20）", ""] + ["- %s" % v for v in violations[:20]]
    md += ["", "逐次采样日志：`%s`" % jsonl]
    write_md(os.path.join(args.outdir, "soak_%s.md" % ts), md)

    print("[soak] 结论 %s，采样 %d，错误 %d，违反 %d，报告 %s" %
          (summary["verdict"], samples, len(errors), len(violations), jsonl))
    sys.exit(0 if summary["verdict"] == "PASS" else 1)


if __name__ == "__main__":
    main()
