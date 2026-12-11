#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""P5 · 混沌与安全测试。

默认只跑安全子集（不改动服务状态）：
  S1 未登录访问受保护接口        S2 玩家令牌访问管理端
  S3 非法参数洪泛（不得 5xx）    S4 越权读取他人订单
  S5 幂等/重复请求               S6 无效行情代码
  S7 并发冲突（预览 + 账户读）
破坏性场景需显式开启：
  --allow-place  交易时段内真实下单验证幂等
  --allow-dblock 持有数据库独占锁 5 秒，验证服务降级不崩溃
  --allow-kill   杀进程后验证自动/脚本拉起与恢复

用法：
  python scripts/chaos.py
  python scripts/chaos.py --allow-kill --allow-dblock
"""
import argparse
import json
import os
import sqlite3
import subprocess
import sys
import threading
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from p5_common import (BASE, ADMIN, ROOT, make_op, call, register_temp_user, admin_login,
                       purge_user, find_pids, ensure_dir, write_json, write_md)

RESULTS = []


def record(name, status, detail):
    RESULTS.append({"scenario": name, "status": status, "detail": detail})
    print("[chaos] %-28s %-5s %s" % (name, status, detail if isinstance(detail, str) else json.dumps(detail, ensure_ascii=False)[:160]))


def s1_unauth():
    op = make_op()
    bad = []
    for base, path in [(BASE, "/api/data"), (BASE, "/api/orders"), (BASE, "/api/risk/portfolio"),
                       (ADMIN, "/api/admin/ops/dashboard")]:
        st, d, _ = call(op, base, path)
        if st not in (401, 403):
            bad.append("%s → %s" % (path, st))
    record("S1 未登录访问受保护接口", "PASS" if not bad else "FAIL", bad or "全部返回 401/403")


def s2_player_to_admin(player):
    bad = []
    for path in ["/api/admin/ops/dashboard", "/api/admin/users", "/api/admin/config"]:
        st, d, _ = call(player, ADMIN, path)
        if st not in (401, 403):
            bad.append("%s → %s" % (path, st))
    record("S2 玩家令牌访问管理端", "PASS" if not bad else "FAIL", bad or "全部返回 401/403")


def s3_bad_params(player):
    payloads = [
        {"code": "sh600036", "side": "buy", "order_type": "market", "shares": -100},
        {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 150},
        {"code": "sh600036", "side": "hold", "order_type": "market", "shares": 100},
        {"code": "sh600036", "side": "buy", "order_type": "swap", "shares": 100},
        {"code": "", "side": "buy", "order_type": "market", "shares": 100},
        {"code": "sh600036", "side": "buy", "order_type": "limit", "shares": 100},
        {"code": "sh600036", "side": "buy", "order_type": "limit", "shares": 100, "limit_price": -1},
        {"code": "sh600036", "side": "buy", "order_type": "limit", "shares": 100, "limit_price": 1e9},
        {"code": "sh600036", "side": "buy", "order_type": "stop", "shares": 100, "trigger_price": 0},
        {"code": "sh600036", "side": "buy", "order_type": "trailing_stop", "shares": 100, "trail_pct": 999},
        {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 100, "time_in_force": "forever"},
        {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 10 ** 9},
        {"code": "sh600036'; DROP TABLE orders;--", "side": "buy", "order_type": "market", "shares": 100},
        {"code": "../../etc/passwd", "side": "buy", "order_type": "market", "shares": 100},
        {},
    ]
    bad, codes = [], {}
    for body in payloads:
        st, d, _ = call(player, BASE, "/api/orders/preview", "POST", body)
        codes[st] = codes.get(st, 0) + 1
        if st == 0 or st >= 500:
            bad.append({"body": body, "status": st, "resp": d})
            continue
        pv = (d or {}).get("preview") or {}
        rejected = bool(pv.get("reject_reason")) or bool((d or {}).get("error")) or st >= 400
        if not rejected:
            bad.append({"body": body, "status": st, "resp": "未被拒绝"})
    record("S3 非法参数洪泛", "PASS" if not bad else "FAIL",
           bad or "15 组非法参数均被结构化拒绝且无 5xx，状态分布 %s" % json.dumps(codes))


def s4_cross_user(player_a, player_b, uid_a):
    st, mine, _ = call(player_a, BASE, "/api/orders?limit=50")
    st2, theirs, _ = call(player_b, BASE, "/api/orders?limit=50&user_id=%d" % uid_a)
    a_ids = {o.get("id") for o in (mine or {}).get("orders") or []}
    b_ids = {o.get("id") for o in (theirs or {}).get("orders") or []}
    leak = a_ids & b_ids
    record("S4 越权读取他人订单", "PASS" if not leak else "FAIL",
           "无泄漏" if not leak else "泄漏订单 %s" % sorted(leak)[:5])


def s5_idempotency(player, allow_place):
    st, d, _ = call(player, BASE, "/api/data")
    trading_open = bool((d or {}).get("trading_open"))
    # 重复预览不得产生订单
    body = {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 100}
    st0, o0, _ = call(player, BASE, "/api/orders?limit=200")
    n0 = len((o0 or {}).get("orders") or [])
    for _ in range(5):
        call(player, BASE, "/api/orders/preview", "POST", body)
    st1, o1, _ = call(player, BASE, "/api/orders?limit=200")
    n1 = len((o1 or {}).get("orders") or [])
    if n1 != n0:
        record("S5 幂等/重复请求", "FAIL", "重复预览产生订单 %d → %d" % (n0, n1))
        return
    if not allow_place or not trading_open:
        record("S5 幂等/重复请求", "SKIP",
               "重复预览无副作用（%d→%d）；真实下单幂等未验证（%s）" %
               (n0, n1, "未开启 --allow-place" if not allow_place else "非交易时段"))
        return
    key = "chaos-%d" % int(time.time())
    req = {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 100, "idempotency_key": key}
    st_a, a, _ = call(player, BASE, "/api/orders", "POST", req)
    st_b, b, _ = call(player, BASE, "/api/orders", "POST", req)
    ida, idb = (a or {}).get("order", {}).get("id") or (a or {}).get("id"), (b or {}).get("order", {}).get("id") or (b or {}).get("id")
    ok = ida is not None and ida == idb
    record("S5 幂等/重复请求", "PASS" if ok else "FAIL",
           "相同 idempotency_key 返回同一订单 %s / %s" % (ida, idb))


def s6_bad_quote(player):
    bad = []
    for code in ["sh999999", "sz000000", "abcdef", "sh60003", "sh600036x"]:
        st, d, _ = call(player, BASE, "/api/orders/preview", "POST",
                        {"code": code, "side": "buy", "order_type": "market", "shares": 100})
        if st == 0 or st >= 500:
            bad.append({"code": code, "status": st, "resp": d})
            continue
        pv = (d or {}).get("preview") or {}
        rejected = bool(pv.get("reject_reason")) or bool((d or {}).get("error")) or st >= 400
        if not rejected:
            bad.append({"code": code, "status": st, "resp": "未被拒绝"})
    # 合法代码的等价写法（裸代码、带空格）应被规范化并正常预览。
    norm_ok = True
    for code in ["600036", "sh600036 "]:
        st, d, _ = call(player, BASE, "/api/orders/preview", "POST",
                        {"code": code, "side": "buy", "order_type": "market", "shares": 100})
        if st != 200 or (d or {}).get("error"):
            norm_ok = False
            bad.append({"code": code, "status": st, "resp": "等价写法未被接受"})
    record("S6 无效行情代码", "PASS" if not bad else "FAIL",
           bad or "无效代码均被结构化拒绝（无 5xx）；等价写法规范化%s" % ("正常" if norm_ok else "异常"))


def s7_concurrency(player):
    errs = []
    lock = threading.Lock()

    def preview_worker():
        for _ in range(20):
            st, d, _ = call(player, BASE, "/api/orders/preview", "POST",
                            {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 100})
            if st == 0 or st >= 500:
                with lock:
                    errs.append("preview %s" % st)

    def data_worker():
        for _ in range(20):
            st, d, _ = call(player, BASE, "/api/data")
            if st == 0 or st >= 500:
                with lock:
                    errs.append("data %s" % st)
            acct = (d or {}).get("account") or {}
            if float(acct.get("cash") or 0) < -0.01:
                with lock:
                    errs.append("现金为负")

    ts = [threading.Thread(target=preview_worker) for _ in range(8)] + \
         [threading.Thread(target=data_worker) for _ in range(4)]
    for t in ts:
        t.start()
    for t in ts:
        t.join()
    record("S7 并发冲突", "PASS" if not errs else "FAIL", errs[:10] or "12 线程 × 20 次并发无 5xx、无负现金")


def s8_db_lock(player, allow):
    """持有写锁（BEGIN IMMEDIATE）3 秒，验证服务降级但不崩溃，释放后完全恢复。

    注意：服务自身持有长连接，外部无法取得 EXCLUSIVE 锁，因此改用 IMMEDIATE（阻塞其他写入者）。
    """
    if not allow:
        record("S8 数据库写锁竞争", "SKIP", "未开启 --allow-dblock")
        return
    dbp = os.path.join(ROOT, "data", "aiguling.db")
    conn = sqlite3.connect(dbp, timeout=1, isolation_level=None)
    held, during = False, []
    try:
        conn.execute("BEGIN IMMEDIATE")
        held = True
        for _ in range(3):
            st, h, _ = call(player, BASE, "/api/health", timeout=10)
            st2, d, _ = call(player, BASE, "/api/orders/preview", "POST",
                             {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 100},
                             timeout=15)
            during.append({"health": st, "preview": st2})
            time.sleep(1)
    except sqlite3.OperationalError as e:
        record("S8 数据库写锁竞争", "SKIP", "无法取得写锁（服务占用）：%s" % e)
        conn.close()
        return
    finally:
        if held:
            try:
                conn.execute("ROLLBACK")
            except Exception:
                pass
        conn.close()
    time.sleep(2)
    st, h, _ = call(player, BASE, "/api/health", timeout=10)
    st2, d, _ = call(player, BASE, "/api/orders/preview", "POST",
                     {"code": "sh600036", "side": "buy", "order_type": "market", "shares": 100}, timeout=15)
    crashed = any(x["health"] == 0 for x in during)
    recovered = st == 200 and st2 == 200 and not (d or {}).get("error")
    ok = (not crashed) and recovered
    record("S8 数据库写锁竞争", "PASS" if ok else "FAIL",
           "持锁期间 %s（允许 503 降级，不允许连接中断）；释放后 health=%s preview=%s" %
           (json.dumps(during), st, st2))


def s9_kill(player, allow):
    if not allow:
        record("S9 杀进程与恢复", "SKIP", "未开启 --allow-kill")
        return
    pids = find_pids()
    if not pids:
        record("S9 杀进程与恢复", "FAIL", "未找到服务进程")
        return
    for pid in pids:
        subprocess.run(["taskkill", "/F", "/PID", str(pid)], capture_output=True)
    time.sleep(3)
    st, _, _ = call(player, BASE, "/api/health", timeout=5)
    down = st == 0
    # 恢复：优先等待守护进程自动拉起（最多 30 秒），否则调用 start.bat
    recovered = False
    for _ in range(15):
        time.sleep(2)
        st, h, _ = call(player, BASE, "/api/health", timeout=5)
        if st == 200:
            recovered = True
            break
    how = "守护进程自动拉起"
    if not recovered:
        # 不捕获管道：start.bat 会拉起隐藏后台进程，继承管道会导致等待阻塞。
        logf = os.path.join(ROOT, "logs", "_chaos_start.log")
        with open(logf, "w", encoding="utf-8") as f:
            subprocess.Popen(["cmd", "/c", os.path.join(ROOT, "start.bat")],
                             stdout=f, stderr=f, cwd=ROOT)
        for _ in range(30):
            time.sleep(2)
            st, h, _ = call(player, BASE, "/api/health", timeout=5)
            if st == 200:
                recovered = True
                how = "start.bat 拉起"
                break
    record("S9 杀进程与恢复", "PASS" if recovered else "FAIL",
           "kill %s 后服务不可用=%s，恢复=%s（%s）" % (pids, down, recovered, how))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--allow-place", action="store_true")
    ap.add_argument("--allow-dblock", action="store_true")
    ap.add_argument("--allow-kill", action="store_true")
    ap.add_argument("--admin-pass", default="sherry")
    ap.add_argument("--outdir", default=os.path.join(ROOT, "reports"))
    args = ap.parse_args()
    ensure_dir(args.outdir)
    ts = time.strftime("%Y%m%d_%H%M%S")

    a = make_op()
    user_a, uid_a, _ = register_temp_user(a, "chaosA")
    b = make_op()
    user_b, uid_b, _ = register_temp_user(b, "chaosB")

    try:
        s1_unauth()
        s2_player_to_admin(a)
        s3_bad_params(a)
        s4_cross_user(a, b, uid_a)
        s5_idempotency(a, args.allow_place)
        s6_bad_quote(a)
        s7_concurrency(a)
        s8_db_lock(a, args.allow_dblock)
        s9_kill(a, args.allow_kill)
    finally:
        try:
            admin = make_op()
            admin_login(admin, "admin", args.admin_pass)
            purge_user(admin, uid_a, user_a)
            purge_user(admin, uid_b, user_b)
        except Exception as e:
            print("[warn] 清理临时账号失败：%s" % e)

    fails = [r for r in RESULTS if r["status"] == "FAIL"]
    summary = {"time": ts, "results": RESULTS,
               "verdict": "PASS" if not fails else "FAIL",
               "flags": {"allow_place": args.allow_place, "allow_dblock": args.allow_dblock,
                         "allow_kill": args.allow_kill}}
    write_json(os.path.join(args.outdir, "chaos_%s.json" % ts), summary)
    md = ["# 混沌与安全测试报告 %s" % ts, "",
          "- 结论：**%s**（FAIL %d / 共 %d）" % (summary["verdict"], len(fails), len(RESULTS)),
          "- 开关：place=%s dblock=%s kill=%s" % (args.allow_place, args.allow_dblock, args.allow_kill),
          "", "| 场景 | 结果 | 说明 |", "|---|---|---|"]
    for r in RESULTS:
        detail = r["detail"] if isinstance(r["detail"], str) else json.dumps(r["detail"], ensure_ascii=False)
        md.append("| %s | %s | %s |" % (r["scenario"], r["status"], detail.replace("|", "/")))
    write_md(os.path.join(args.outdir, "chaos_%s.md" % ts), md)
    print("[chaos] 结论 %s，FAIL %d，报告 reports/chaos_%s.md" % (summary["verdict"], len(fails), ts))
    sys.exit(0 if not fails else 1)


if __name__ == "__main__":
    main()
