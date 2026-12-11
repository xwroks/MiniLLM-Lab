#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""v6.8.0 验收：品种规则、组合风控、运维开关、榜单覆盖。"""
import json
import os
import sys
import time

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "scripts"))
from p5_common import BASE, ADMIN, make_op, call, register_temp_user, admin_login, purge_user

R = []


def rec(name, ok, detail):
    R.append({"item": name, "ok": bool(ok), "detail": detail})
    print("[%s] %s %s" % ("PASS" if ok else "FAIL", name, json.dumps(detail, ensure_ascii=False)[:240]))


def main():
    admin = make_op()
    admin_login(admin)
    op = make_op()
    uname, uid, _pw = register_temp_user(op, "qa68")
    try:
        st, d, _ = call(op, BASE, "/api/health")
        rec("health 6.8.0", st == 200 and d.get("version") == "6.8.0", d)

        st, d, _ = call(op, BASE, "/api/instrument/spec?code=sh511010")
        rec("ETF 债券子类 T+0", st == 200 and d.get("spec", {}).get("t0") is True, d)

        st, d, _ = call(op, BASE, "/api/instrument/spec?code=sh510300")
        rec("股票型 ETF T+1", st == 200 and d.get("spec", {}).get("t0") is False, d)

        st, d, _ = call(op, BASE, "/api/instrument/spec?code=sh113050&conv=10&stock_price=14&bond_price=130&years=3")
        ev = [e.get("label") for e in (d.get("cb", {}) or {}).get("events", [])]
        rec("可转债条款测算", st == 200 and d.get("spec", {}).get("kind") == "cb" and "强制赎回" in ev, {"limit": d.get("limit_pct"), "events": ev, "conv": d.get("cb", {}).get("conversion_value")})

        st, d, _ = call(op, BASE, "/api/risk/portfolio")
        rec("组合风控接口", st == 200 and d.get("ok") is True and "risk_units" in d, {k: d.get(k) for k in ("heat_r", "drawdown_pct", "risk_units", "max_risk_r")})

        st, d, _ = call(admin, ADMIN, "/api/admin/ops/risk")
        rec("管理端组合风控汇总", st == 200 and d.get("ok") is True and "rows" in d, {"status": st, "resp": d})

        st, d, _ = call(admin, ADMIN, "/api/admin/v46/market/rank?board=etf&tab=all&size=10")
        rec("榜单 ETF 板块可用", st == 200 and isinstance(d.get("result"), dict), {"count": len((d.get("result") or {}).get("rows") or []), "err": d.get("error")})

        st, d, _ = call(admin, ADMIN, "/api/admin/ops/circuit")
        rec("熔断状态可读", st == 200 and d.get("ok") is True, d.get("state"))

        st, d, _ = call(admin, ADMIN, "/api/admin/ops/circuit", method="POST", body={"action": "lock", "minutes": 1})
        rec("人工熔断锁定", st == 200 and d.get("halt"), d.get("halt"))
        st, pv, _ = call(op, BASE, "/api/orders/preview", method="POST", body={"code": "sh600000", "side": "buy", "action": "open", "order_type": "market", "shares": 100})
        prev = pv.get("preview") or {}
        msg = json.dumps(pv, ensure_ascii=False)
        blocked = st == 200 and (prev.get("shares") == 0 or "熔断" in msg)
        rec("熔断期买入被拦截", blocked, {"shares": prev.get("shares"), "reason": prev.get("reason") or prev.get("blocked_reason") or msg[:160]})
        st, d, _ = call(admin, ADMIN, "/api/admin/ops/circuit", method="POST", body={"action": "unlock", "confirm": "解除熔断"})
        rec("人工熔断解除", st == 200 and not d.get("halt"), d.get("halt"))

        st, d, _ = call(admin, ADMIN, "/api/admin/ops/fault", method="POST", body={"rate": 100, "seconds": 3, "delay_ms": 0})
        rec("故障注入开启", st == 200 and d.get("active") is True, d)
        st, d, _ = call(op, BASE, "/api/data")
        rec("故障注入生效", d.get("injected") is True, {"status": st, "code": d.get("code")})
        time.sleep(4)
        st, d, _ = call(op, BASE, "/api/data")
        rec("故障注入自动过期", d.get("injected") is not True, {"status": st, "has_data": bool(d.get("stocks") or d.get("account"))})
        call(admin, ADMIN, "/api/admin/ops/fault", method="POST", body={"rate": 0, "seconds": 0})
    finally:
        call(op, BASE, "/api/logout", method="POST")
        purge_user(admin, uid, uname)
    bad = [x for x in R if not x["ok"]]
    print("RESULT %d/%d pass" % (len(R) - len(bad), len(R)))
    with open(os.path.join("logs", "_qa_v680.json"), "w", encoding="utf-8") as f:
        json.dump(R, f, ensure_ascii=False, indent=2)
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
