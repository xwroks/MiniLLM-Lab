#!/usr/bin/env python3
"""Convert the live SQLite schema of aiguling.db into MySQL 8 DDL.

Generates pkg/store/mysql_schema.go with []string schemaMySQLStatements.
The SQLite schema (pkg/store/sqlite.go) stays untouched for unit tests.
"""
from __future__ import annotations

import argparse
import json
import re
import sqlite3
from pathlib import Path

# MySQL 8 reserved words that appear as identifiers in the SQLite schema.
RESERVED = {"key", "rank", "trigger", "rows"}

# Partial unique indexes in SQLite are emulated with STORED generated columns.
PARTIAL_INDEX_REPLACEMENT = {
    "idx_orders_idem": "CREATE UNIQUE INDEX idx_orders_idem ON orders(user_id, idem_key)",
    "idx_auto_runs_active": "CREATE UNIQUE INDEX idx_auto_runs_active ON auto_runs(active_user_key)",
    "idx_orders_oco": "CREATE INDEX idx_orders_oco ON orders(user_id, oco_group)",
}

# MySQL 查询路径补充索引：日期/时间字段收紧类型后才能建立，因此只通过迁移创建，
# 不放进 schemaMySQLStatements，避免旧库在字段仍为 LONGTEXT 时建索引失败。
EXTRA_INDEXES = [
    ("ai_traces", "idx_ai_traces_user_date", "CREATE INDEX idx_ai_traces_user_date ON ai_traces(user_id, date, id)"),
    ("ai_traces", "idx_ai_traces_created", "CREATE INDEX idx_ai_traces_created ON ai_traces(created_at, id)"),
    ("decision_logs", "idx_decision_logs_user_date", "CREATE INDEX idx_decision_logs_user_date ON decision_logs(user_id, date, id)"),
    ("decision_logs", "idx_decision_logs_date", "CREATE INDEX idx_decision_logs_date ON decision_logs(date, id)"),
    ("preopen_plans", "idx_preopen_plans_user_date", "CREATE INDEX idx_preopen_plans_user_date ON preopen_plans(user_id, date, id)"),
    ("audit_logs", "idx_audit_logs_time", "CREATE INDEX idx_audit_logs_time ON audit_logs(created_at, id)"),
    ("audit_logs", "idx_audit_logs_action_time", "CREATE INDEX idx_audit_logs_action_time ON audit_logs(action, created_at)"),
    ("user_login_events", "idx_login_events_success_time", "CREATE INDEX idx_login_events_success_time ON user_login_events(success, created_at)"),
    ("system_logs", "idx_system_logs_user_time", "CREATE INDEX idx_system_logs_user_time ON system_logs(user_id, created_at, id)"),
    ("ai_advice", "idx_advice_user_date", "CREATE INDEX idx_advice_user_date ON ai_advice(user_id, date, id)"),
    ("trades", "idx_trades_user_time", "CREATE INDEX idx_trades_user_time ON trades(user_id, time, id)"),
    ("trades", "idx_trades_time", "CREATE INDEX idx_trades_time ON trades(time, id)"),
    ("orders", "idx_orders_user_time", "CREATE INDEX idx_orders_user_time ON orders(user_id, created_at, id)"),
    ("decision_records", "idx_decision_records_user_ts", "CREATE INDEX idx_decision_records_user_ts ON decision_records(user_id, ts, id)"),
    ("market_source_events", "idx_market_source_events_observed", "CREATE INDEX idx_market_source_events_observed ON market_source_events(observed_at, id)"),
]

# 大字段分层：仅真正可能很长的 JSON/文本保留 TEXT 家族，其余全部收紧为 VARCHAR/CHAR。
MEDIUMTEXT_COLUMNS = {
    "raw_json", "trades_json", "trading_json", "decisions_json", "config_json",
    "before_json", "after_json", "assessment_json", "logs_json", "data_json",
    "prior_context", "metrics_json", "payload", "snapshot_json", "review_rejects_json",
}
TEXT_COLUMNS = {
    "summary", "llm_comment", "detail", "message", "error", "fallback", "body", "content",
    "signals_json", "evidence_json", "impact_json", "risk_json", "quote_json",
    "changes_json", "fees_json", "counts_json", "universe_json", "body_json",
    "result_json", "reasons_json", "rejects_json", "suggested_json", "tool_calls_json",
}
VARCHAR512_COLUMNS = {
    "reason", "exit_reason", "thesis", "risks", "invalidation", "resolve_note",
    "paused_reason", "delete_reason", "reject_reason", "note", "gate_reason",
    "signals", "result", "llm_fallback", "value", "base_url", "url", "endpoint",
    "api_key_enc", "probe_path",
}
HASH_COLUMNS = {"row_hash", "prev_hash", "prompt_hash", "code_hash"}
TS_EXTRA_COLUMNS = {"time", "ts", "valid_from", "valid_until"}
ENUM_COLUMNS = {
    "status", "mode", "action", "actor", "side", "role", "type", "kind", "level",
    "severity", "health", "outcome", "outcome_status", "category", "source", "channel",
    "board", "regime", "strategy", "tier", "capability", "lang", "market_state",
    "order_type", "time_in_force", "trigger", "trigger_type", "risk_level", "delete_mode",
    "from_mode", "to_mode", "from_status", "to_status", "before_status", "after_status",
    "previous_status", "gate_status", "reasoning_effort", "ref_type", "primary_source",
}
NAME_COLUMNS = {
    "name", "title", "industry", "model", "model_deep", "model_light", "provider",
    "nickname", "avatar", "requester", "approver", "operator", "reviewed_by",
    "changed_by", "resolved_by", "deleted_by_name", "lease_owner", "session", "resource",
}
SHORT_COLUMNS = {
    "password_hash", "salt", "secret", "evidence", "prompt_version", "username",
    "ip", "user", "idempotency_key",
}


def is_timestamp_col(col: str) -> bool:
    return col.endswith("_at") or col in TS_EXTRA_COLUMNS


def is_date_col(col: str) -> bool:
    return col == "date" or col == "day" or col.endswith("_date") or col.endswith("_day")


def mysql_type_for(tname: str, col: str, raw_type: str, is_key: bool) -> str:
    """按语义收紧 MySQL 字段类型，避免把 SQLite TEXT 全部映射为 LONGTEXT。"""
    if raw_type == "INTEGER":
        return "BIGINT"
    if raw_type == "REAL":
        return "DOUBLE"
    if raw_type != "TEXT":
        return raw_type
    c = col.lower()
    if tname == "app_state" and c in ("namespace", "ref_key", "item_key"):
        return "VARCHAR(64)"
    if is_timestamp_col(c):
        # 历史数据同时存在 19 位与 RFC3339 25 位格式，保持字符串语义但收紧长度。
        return "VARCHAR(32)"
    if is_date_col(c):
        return "VARCHAR(10)"
    if c.endswith("_json"):
        return "MEDIUMTEXT"
    if c in MEDIUMTEXT_COLUMNS:
        return "MEDIUMTEXT"
    if c in TEXT_COLUMNS:
        return "TEXT"
    if c in HASH_COLUMNS:
        return "VARCHAR(80)"
    if c in VARCHAR512_COLUMNS:
        return "VARCHAR(512)"
    if c in ENUM_COLUMNS:
        return "VARCHAR(64)"
    if c in NAME_COLUMNS:
        return "VARCHAR(128)"
    if c in SHORT_COLUMNS:
        if c in ("password_hash", "salt", "secret", "idempotency_key"):
            return "VARCHAR(191)"
        if c in ("ip", "user"):
            return "VARCHAR(64)"
        return "VARCHAR(128)"
    if c == "code" or c.endswith("_code"):
        return "VARCHAR(32)"
    if c.endswith("_id"):
        return "VARCHAR(64)"
    if c.endswith("_by") or c.endswith("_name"):
        return "VARCHAR(64)"
    if is_key:
        return "VARCHAR(191)"
    return "VARCHAR(191)"


def old_mysql_type_for(col: str, raw_type: str, is_key: bool) -> str:
    if raw_type == "INTEGER":
        return "BIGINT"
    if raw_type == "REAL":
        return "DOUBLE"
    if raw_type == "TEXT":
        return "VARCHAR(191)" if is_key else "LONGTEXT"
    return raw_type


def split_top(text: str, sep: str = ",") -> list[str]:
    parts, buf = [], []
    depth = 0
    quote = None
    i = 0
    while i < len(text):
        ch = text[i]
        if quote:
            buf.append(ch)
            if ch == quote:
                if i + 1 < len(text) and text[i + 1] == quote:
                    buf.append(text[i + 1])
                    i += 2
                    continue
                quote = None
        elif ch in ("'", '"', "`"):
            quote = ch
            buf.append(ch)
        elif ch == "(":
            depth += 1
            buf.append(ch)
        elif ch == ")":
            depth -= 1
            buf.append(ch)
        elif ch == sep and depth == 0:
            parts.append("".join(buf))
            buf = []
        else:
            buf.append(ch)
        i += 1
    if "".join(buf).strip():
        parts.append("".join(buf))
    return [p.strip() for p in parts if p.strip()]


def unquote_ident(name: str) -> str:
    name = name.strip()
    if len(name) >= 2 and name[0] in ('"', "`") and name[-1] == name[0]:
        return name[1:-1]
    return name


def q_ident(name: str) -> str:
    raw = unquote_ident(name)
    if raw.lower() in RESERVED or not re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", raw):
        return "`" + raw + "`"
    return raw


def quote_list(cols: str) -> str:
    out = []
    for part in split_top(cols):
        m = re.match(r"(`?[\w]+`?)(\s+(?:ASC|DESC))?$", part.strip(), re.I)
        if m:
            out.append(q_ident(m.group(1)) + (m.group(2) or ""))
        else:
            out.append(part.strip())
    return ", ".join(out)


def parse_index_columns(sql: str) -> tuple[str, str, str] | None:
    m = re.match(
        r"CREATE\s+(UNIQUE\s+)?INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?(\w+)\s+ON\s+(\w+)\s*\(([^)]*)\)(.*)$",
        sql.strip(),
        re.I | re.S,
    )
    if not m:
        return None
    unique = bool(m.group(1))
    name, table, cols, tail = m.group(2), m.group(3), m.group(4), m.group(5).strip()
    return ("UNIQUE " if unique else "", name, f"{table}::{cols}::{tail}")


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--db", default="data/aiguling.db")
    ap.add_argument("--go-out", default="pkg/store/mysql_schema.go")
    ap.add_argument("--sql-out", default="")
    args = ap.parse_args()

    conn = sqlite3.connect(f"file:{args.db}?mode=ro", uri=True)
    rows = conn.execute(
        "SELECT type,name,tbl_name,sql FROM sqlite_master WHERE sql IS NOT NULL "
        "ORDER BY CASE type WHEN 'table' THEN 0 ELSE 1 END, name"
    ).fetchall()
    conn.close()

    table_sql: list[tuple[str, str]] = []
    index_sql: list[tuple[str, str]] = []
    for typ, name, _tbl, sql in rows:
        if name == "sqlite_sequence":
            continue
        if typ == "table":
            table_sql.append((name, sql.strip()))
        elif typ == "index":
            index_sql.append((name, sql.strip()))

    parsed_indexes = {}
    for name, sql in index_sql:
        info = parse_index_columns(sql)
        if info:
            parsed_indexes[name] = info

    # Collect columns that participate in primary keys, unique constraints or indexes.
    key_cols: dict[str, set[str]] = {}
    for tname, sql in table_sql:
        m = re.match(r"CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?[`\"]?(\w+)[`\"]?\s*\((.*)\)\s*$", sql, re.I | re.S)
        assert m, f"cannot parse table {tname}: {sql[:120]}"
        body = m.group(2)
        cols = key_cols.setdefault(tname, set())
        for item in split_top(body):
            up = item.upper()
            km = re.match(r"(?:PRIMARY\s+KEY|UNIQUE)\s*\((.*?)\)", item, re.I | re.S)
            if km:
                for c in split_top(km.group(1)):
                    cols.add(unquote_ident(re.sub(r"\s+(ASC|DESC)$", "", c.strip(), flags=re.I)))
                continue
            if up.startswith(("FOREIGN KEY", "CHECK", "CONSTRAINT")):
                continue
            cname = unquote_ident(item.split()[0])
            if re.search(r"\bPRIMARY\s+KEY\b|\bUNIQUE\b", item, re.I):
                cols.add(cname)
    for name, (_uniq, _iname, spec) in parsed_indexes.items():
        table, cols, _tail = spec.split("::", 2)
        for part in split_top(cols):
            c = re.sub(r"\s+(ASC|DESC)$", "", part.strip(), flags=re.I)
            if re.fullmatch(r"`?[A-Za-z_]\w*`?", c):
                key_cols.setdefault(table, set()).add(unquote_ident(c))

    out_stmts: list[str] = []
    alter_groups: list[dict] = []

    for tname, sql in table_sql:
        m = re.match(r"CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?[`\"]?(\w+)[`\"]?\s*\((.*)\)\s*$", sql, re.I | re.S)
        assert m
        body = m.group(2)
        new_items: list[str] = []
        changes: list[dict] = []
        for item in split_top(body):
            upper = item.upper()
            if re.match(r"(PRIMARY\s+KEY|UNIQUE|FOREIGN\s+KEY|CHECK|CONSTRAINT)\b", upper):
                if upper.startswith("PRIMARY KEY") or upper.startswith("UNIQUE"):
                    pm = re.match(r"(PRIMARY\s+KEY|UNIQUE)\s*\((.*?)\)(.*)$", item, re.I | re.S)
                    if pm:
                        item = f"{pm.group(1)}({quote_list(pm.group(2))}){pm.group(3)}"
                new_items.append(item)
                continue
            tokens = item.split(None, 2)
            if len(tokens) < 2:
                new_items.append(item)
                continue
            raw_col, raw_type = tokens[0], tokens[1].upper()
            rest = tokens[2] if len(tokens) > 2 else ""
            col = unquote_ident(raw_col)
            key = col in key_cols.get(tname, set())
            old_type = old_mysql_type_for(col, raw_type, key)
            mysql_type = mysql_type_for(tname, col, raw_type, key)
            if mysql_type in ("TEXT", "MEDIUMTEXT", "LONGTEXT"):
                # MySQL 8 requires expression defaults for TEXT/BLOB types.
                rest = re.sub(
                    r"\bDEFAULT\s+('(?:[^']|'')*'|CURRENT_TIMESTAMP)(?=\s|,|\)|$)",
                    lambda mm: "DEFAULT (" + mm.group(1) + ")",
                    rest,
                    flags=re.I,
                )
            else:
                # MySQL 8 中 CURRENT_TIMESTAMP 默认值需写成表达式形式，VARCHAR 才能使用。
                rest = re.sub(
                    r"\bDEFAULT\s+(CURRENT_TIMESTAMP)(?=\s|,|\)|$)",
                    "DEFAULT (CURRENT_TIMESTAMP)",
                    rest,
                    flags=re.I,
                )
            rest = re.sub(r"\bPRIMARY\s+KEY\s+AUTOINCREMENT\b", "PRIMARY KEY AUTO_INCREMENT", rest, flags=re.I)
            line = f"{q_ident(col)} {mysql_type}"
            if rest:
                line += " " + rest
            new_items.append(line)
            if old_type.upper() != mysql_type.upper():
                # ALTER MODIFY 不能带内联 PRIMARY KEY/UNIQUE，否则会重复建约束；
                # 原主键/唯一索引会保留，主键列需显式补回 NOT NULL。
                inline_pk = bool(re.search(r"\bPRIMARY\s+KEY\b", rest, re.I))
                alter_rest = re.sub(r"\b(PRIMARY\s+KEY|UNIQUE)\b", "", rest, flags=re.I)
                alter_rest = re.sub(r"\s+", " ", alter_rest).strip()
                if inline_pk and not re.search(r"\bNOT\s+NULL\b", alter_rest, re.I):
                    alter_rest = (alter_rest + " NOT NULL").strip()
                alter_line = f"{q_ident(col)} {mysql_type}"
                if alter_rest:
                    alter_line += " " + alter_rest
                changes.append({
                    "column": col,
                    "target": mysql_type.lower(),
                    "definition": alter_line,
                })
        if tname == "orders":
            new_items.append("idem_key VARCHAR(191) GENERATED ALWAYS AS (NULLIF(idempotency_key,'')) STORED")
        if tname == "auto_runs":
            new_items.append("active_user_key BIGINT GENERATED ALWAYS AS (CASE WHEN status='running' THEN user_id ELSE NULL END) STORED")
        if changes:
            alter_groups.append({"table": tname, "columns": changes})
        create = (
            f"CREATE TABLE IF NOT EXISTS {q_ident(tname)} (\n\t"
            + ",\n\t".join(new_items)
            + "\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci"
        )
        out_stmts.append(create)

    for name, sql in index_sql:
        if name in PARTIAL_INDEX_REPLACEMENT:
            out_stmts.append(PARTIAL_INDEX_REPLACEMENT[name])
            continue
        info = parse_index_columns(sql)
        assert info, f"cannot parse index {name}: {sql}"
        uniq, _iname, spec = info
        table, cols, tail = spec.split("::", 2)
        # Drop any SQLite partial-index WHERE clause; none of the remaining indexes are partial.
        out_stmts.append(f"CREATE {uniq}INDEX {q_ident(name)} ON {q_ident(table)}({quote_list(cols)})")

    header = (
        "package store\n\n"
        "// Code generated from the live SQLite schema (schema_version=37) by\n"
        "// scripts/schema_sqlite_to_mysql.py. DO NOT EDIT BY HAND.\n"
        "var schemaMySQLStatements = []string{\n"
    )
    body = "".join("\t" + json.dumps(stmt, ensure_ascii=False) + ",\n" for stmt in out_stmts)
    extra = (
        "\n}\n\n"
        "// mysqlSchemaColumnSpec 描述存量 MySQL 库需要收紧的列类型。\n"
        "type mysqlSchemaColumnSpec struct {\n"
        "\tColumn     string\n"
        "\tTargetType string\n"
        "\tDefinition string\n"
        "}\n\n"
        "// mysqlSchemaAlterGroup 按表聚合 ALTER，避免每列重建一次表。\n"
        "type mysqlSchemaAlterGroup struct {\n"
        "\tTable   string\n"
        "\tColumns []mysqlSchemaColumnSpec\n"
        "}\n\n"
        "var mysqlSchemaAlterGroups = []mysqlSchemaAlterGroup{\n"
    )
    groups_code = []
    for group in alter_groups:
        cols_code = "".join(
            "\t\t\t{Column: " + json.dumps(c["column"]) +
            ", TargetType: " + json.dumps(c["target"]) +
            ", Definition: " + json.dumps(c["definition"], ensure_ascii=False) + "},\n"
            for c in group["columns"]
        )
        groups_code.append(
            "\t{Table: " + json.dumps(group["table"]) + ", Columns: []mysqlSchemaColumnSpec{\n" +
            cols_code + "\t}},\n"
        )
    extra += "".join(groups_code)
    extra += (
        "}\n\n"
        "type mysqlIndexDef struct {\n"
        "\tTable string\n"
        "\tName  string\n"
        "\tDDL   string\n"
        "}\n\n"
        "var mysqlOptimizationIndexes = []mysqlIndexDef{\n"
    )
    for table, name, ddl in EXTRA_INDEXES:
        extra += (
            "\t{Table: " + json.dumps(table) + ", Name: " + json.dumps(name) +
            ", DDL: " + json.dumps(ddl, ensure_ascii=False) + "},\n"
        )
    extra += "}\n"
    Path(args.go_out).write_text(header + body + extra, encoding="utf-8")

    if args.sql_out:
        Path(args.sql_out).write_text(";\n".join(out_stmts) + ";\n", encoding="utf-8")
    print(f"generated {len(table_sql)} tables, {len(index_sql)} indexes, {len(alter_groups)} alter groups -> {args.go_out}")


if __name__ == "__main__":
    main()