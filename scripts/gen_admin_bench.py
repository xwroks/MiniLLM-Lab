#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""生成管理端查询基准库：100 用户 / 1 万成交 / 2 万决策。

只写入独立的 data/admin_bench.db，不触碰 data/aiguling.db。
用法：
  python scripts/gen_admin_bench.py --force
  python scripts/gen_admin_bench.py --db data/admin_bench.db --force
"""
import argparse
import os
import random
import sqlite3
import sys
from datetime import datetime, timedelta

USERS = 100
TRADES = 10_000
DECISIONS = 20_000
CODES = ["sh600036", "sh601318", "sh601398", "sh600519", "sh600276",
         "sz000333", "sz000858", "sz002594", "sz300750", "sz000001"]


def init_schema(cur):
    cur.executescript("""
    CREATE TABLE IF NOT EXISTS users(
      id INTEGER PRIMARY KEY, username TEXT UNIQUE, nickname TEXT, role TEXT DEFAULT 'user',
      status TEXT DEFAULT 'active', mode TEXT DEFAULT 'manual', created_at TEXT);
    CREATE TABLE IF NOT EXISTS accounts(
      user_id INTEGER PRIMARY KEY, cash REAL, invested_capital REAL, total_assets REAL, updated_at TEXT);
    CREATE TABLE IF NOT EXISTS positions(
      user_id INTEGER, code TEXT, name TEXT, shares INTEGER, avg_cost REAL, current_price REAL,
      market_value REAL, profit REAL, profit_pct REAL, PRIMARY KEY(user_id, code));
    CREATE TABLE IF NOT EXISTS trades(
      id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, code TEXT, name TEXT, side TEXT,
      shares INTEGER, price REAL, amount REAL, commission REAL, stamp_tax REAL, reason TEXT,
      source TEXT, order_id INTEGER DEFAULT 0, decision_id INTEGER DEFAULT 0, time TEXT);
    CREATE TABLE IF NOT EXISTS decision_logs(
      id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, date TEXT, code TEXT, action TEXT,
      shares INTEGER, price REAL, score REAL, reason TEXT, status TEXT, executed INTEGER, created_at TEXT);
    CREATE TABLE IF NOT EXISTS daily_rankings(
      date TEXT, user_id INTEGER, nickname TEXT, equity REAL, prev_equity REAL, net_flow REAL,
      day_pnl REAL, day_return REAL, trades INTEGER, rank INTEGER, abnormal INTEGER,
      PRIMARY KEY(date, user_id));
    CREATE INDEX IF NOT EXISTS idx_bench_trades_time ON trades(time);
    CREATE INDEX IF NOT EXISTS idx_bench_decisions_date ON decision_logs(date);
    """)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--db", default="data/admin_bench.db")
    ap.add_argument("--force", action="store_true")
    args = ap.parse_args()
    if os.path.exists(args.db) and not args.force:
        sys.exit("目标库已存在；确认覆盖请加 --force")
    if os.path.abspath(args.db).lower().endswith("aiguling.db"):
        sys.exit("拒绝写入生产库 data/aiguling.db")
    os.makedirs(os.path.dirname(os.path.abspath(args.db)), exist_ok=True)
    if args.force and os.path.exists(args.db):
        os.remove(args.db)
    db = sqlite3.connect(args.db)
    cur = db.cursor()
    init_schema(cur)
    rnd = random.Random(460)
    now = datetime.now().replace(microsecond=0)
    users, accounts, positions = [], [], []
    for i in range(1, USERS + 1):
        uid = i + 1
        users.append((uid, f"bench{i:03d}", f"基准用户{i:03d}", "user", "active",
                      rnd.choice(["manual", "advise", "auto"]),
                      (now - timedelta(days=rnd.randint(1, 180))).isoformat(sep=" ")))
        cash = round(rnd.uniform(10_000, 500_000), 2)
        accounts.append((uid, cash, 500_000.0, cash, now.isoformat(sep=" ")))
        for code in rnd.sample(CODES, rnd.randint(2, 6)):
            shares = rnd.randint(1, 20) * 100
            cost = round(rnd.uniform(5, 200), 2)
            positions.append((uid, code, code, shares, cost, cost, shares * cost, 0.0, 0.0))

    trade_rows = []
    for i in range(TRADES):
        uid = rnd.randint(2, USERS + 1)
        code = rnd.choice(CODES)
        price = round(rnd.uniform(5, 300), 2)
        shares = rnd.randint(1, 30) * 100
        side = rnd.choice(["buy", "sell"])
        amount = round(price * shares, 2)
        ts = now - timedelta(minutes=rnd.randint(0, 60 * 24 * 30))
        trade_rows.append((uid, code, code, side, shares, price, amount,
                           round(max(5, amount * 0.00025), 2), 0.0, "bench",
                           rnd.choice(["legacy", "manual_limit", "pending_order", "ai_auto"]),
                           rnd.randint(0, 500), rnd.randint(0, DECISIONS), ts.isoformat(sep=" ")))

    decision_rows = []
    for i in range(DECISIONS):
        uid = rnd.randint(2, USERS + 1)
        code = rnd.choice(CODES)
        day = (now - timedelta(days=rnd.randint(0, 60))).strftime("%Y-%m-%d")
        decision_rows.append((uid, day, code, rnd.choice(["buy", "sell"]), rnd.randint(1, 20) * 100,
                              round(rnd.uniform(5, 300), 2), round(rnd.uniform(0, 5), 2),
                              "bench decision", rnd.choice(["done", "blocked"]),
                              rnd.choice([0, 1]), day + " 10:00:00"))

    cur.executemany("INSERT INTO users VALUES(?,?,?,?,?,?,?)", users)
    cur.executemany("INSERT INTO accounts VALUES(?,?,?,?,?)", accounts)
    cur.executemany("INSERT INTO positions VALUES(?,?,?,?,?,?,?,?,?)", positions)
    cur.executemany("INSERT INTO trades(user_id,code,name,side,shares,price,amount,commission,stamp_tax,reason,source,order_id,decision_id,time) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)", trade_rows)
    cur.executemany("INSERT INTO decision_logs(user_id,date,code,action,shares,price,score,reason,status,executed,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)", decision_rows)

    equity_base = 500_000.0
    ranks = []
    for d in range(30):
        day = (now - timedelta(days=d)).strftime("%Y-%m-%d")
        for uid in range(2, USERS + 2):
            ret = rnd.uniform(-0.03, 0.03)
            equity = equity_base * (1 + ret)
            ranks.append((day, uid, f"基准用户{uid-1:03d}", round(equity, 2), equity_base,
                          0.0, round(equity - equity_base, 2), round(ret * 100, 6),
                          rnd.randint(0, 20), 0, 0))
    # 按日排名
    by_day = {}
    for row in ranks:
        by_day.setdefault(row[0], []).append(row)
    final_ranks = []
    for day, rows in by_day.items():
        rows.sort(key=lambda x: x[7], reverse=True)
        for idx, row in enumerate(rows, 1):
            final_ranks.append(row[:9] + (idx, 0))
    cur.executemany("INSERT INTO daily_rankings VALUES(?,?,?,?,?,?,?,?,?,?,?)", final_ranks)
    db.commit()
    print(f"OK {args.db}: users={USERS} trades={TRADES} decisions={DECISIONS} rankings={len(final_ranks)}")
    db.close()


if __name__ == "__main__":
    main()
