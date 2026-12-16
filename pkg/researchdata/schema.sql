-- =====================================================================
-- AI股灵 P1-01 研究数据仓库 schema（data/research.db）
-- 依据 docs/DATA_SPEC.md §3 与 reports/sprint0/data/target_schema_draft.sql。
-- 本库由数据管线独占写入；不写生产 data/aiguling.db。
-- 幂等：所有对象 IF NOT EXISTS；InitSchema 可重复执行。
-- 单位：价格/指数=元；volume=股；amount=元；比例=百分数（limit_pct 为小数）。
-- =====================================================================

-- ---------- 0. 治理 ----------
CREATE TABLE IF NOT EXISTS data_ingest_run (
    run_id        TEXT PRIMARY KEY,
    dataset       TEXT NOT NULL,
    source        TEXT NOT NULL,
    mode          TEXT NOT NULL DEFAULT 'backfill',
    params_json   TEXT NOT NULL DEFAULT '{}',
    started_at    TEXT NOT NULL,
    finished_at   TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'running', -- running|ok|partial|failed
    rows_ok       INTEGER NOT NULL DEFAULT 0,
    rows_fail     INTEGER NOT NULL DEFAULT 0,
    error         TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS data_ingest_part (
    run_id        TEXT NOT NULL,
    code          TEXT NOT NULL,
    date_from     TEXT NOT NULL,
    date_to       TEXT NOT NULL,
    source        TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT 'ok', -- ok|failed|skipped
    rows          INTEGER NOT NULL DEFAULT 0,
    attempts      INTEGER NOT NULL DEFAULT 1,
    error         TEXT NOT NULL DEFAULT '',
    raw_sha256    TEXT NOT NULL DEFAULT '', -- 本次抓取原始响应 SHA-256（证据链；P1-01 追加列）
    finished_at   TEXT NOT NULL,
    PRIMARY KEY (run_id, code, date_from, date_to)
);

CREATE TABLE IF NOT EXISTS dataset_snapshot (
    snapshot_id       TEXT PRIMARY KEY,
    name              TEXT NOT NULL,
    spec_version      TEXT NOT NULL,
    built_at          TEXT NOT NULL,
    as_of_trade_date  TEXT NOT NULL,
    coverage_start    TEXT NOT NULL,
    coverage_end      TEXT NOT NULL,
    manifest_json     TEXT NOT NULL,
    manifest_sha256   TEXT NOT NULL,
    export_path       TEXT NOT NULL DEFAULT '',
    notes             TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS data_quality_report (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    snapshot_id   TEXT NOT NULL,
    check_id      TEXT NOT NULL,
    dataset       TEXT NOT NULL,
    scope         TEXT NOT NULL DEFAULT 'all',
    threshold     TEXT NOT NULL,
    observed      TEXT NOT NULL,
    status        TEXT NOT NULL, -- pass|warn|fail|info
    detail_json   TEXT NOT NULL DEFAULT '{}',
    created_at    TEXT NOT NULL,
    UNIQUE (snapshot_id, check_id, scope)
);

-- ---------- 1. 交易日历 ----------
CREATE TABLE IF NOT EXISTS mkt_trading_calendar (
    date       TEXT PRIMARY KEY, -- YYYY-MM-DD
    is_open    INTEGER NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    source     TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);

-- ---------- 2. 证券主数据 / 名称历史 / 日频状态 ----------
CREATE TABLE IF NOT EXISTS mkt_security (
    code          TEXT PRIMARY KEY,
    code6         TEXT NOT NULL,
    exchange      TEXT NOT NULL, -- sh|sz|bj
    board         TEXT NOT NULL, -- main|gem|star|bse
    name          TEXT NOT NULL DEFAULT '',
    list_date     TEXT NOT NULL DEFAULT '',
    delist_date   TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'listed', -- listed|delisted|suspended
    is_st         INTEGER NOT NULL DEFAULT 0,
    total_shares  REAL NOT NULL DEFAULT 0,
    float_shares  REAL NOT NULL DEFAULT 0,
    industry      TEXT NOT NULL DEFAULT '',
    region        TEXT NOT NULL DEFAULT '',
    concepts_json TEXT NOT NULL DEFAULT '[]',
    limit_pct     REAL NOT NULL DEFAULT 0.10, -- 小数：0.10/0.20/0.30（主板/双创/北交所；主板 ST 实测 10%，旧 0.05 已修正见 st_rule_audit）
    source        TEXT NOT NULL DEFAULT '',
    updated_at    TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_mkt_security_board ON mkt_security(board);

CREATE TABLE IF NOT EXISTS mkt_security_name_history (
    code       TEXT NOT NULL,
    name       TEXT NOT NULL,
    start_date TEXT NOT NULL,
    end_date   TEXT NOT NULL DEFAULT '',
    is_st      INTEGER NOT NULL DEFAULT 0,
    source     TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (code, start_date, name)
);

CREATE TABLE IF NOT EXISTS mkt_security_status (
    date             TEXT NOT NULL,
    code             TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'normal',
    is_suspended     INTEGER NOT NULL DEFAULT 0,
    is_st            INTEGER NOT NULL DEFAULT 0,
    no_limit         INTEGER NOT NULL DEFAULT 0,
    limit_pct        REAL NOT NULL DEFAULT 0.10,
    limit_up_price   REAL NOT NULL DEFAULT 0,
    limit_down_price REAL NOT NULL DEFAULT 0,
    list_days        INTEGER NOT NULL DEFAULT 0,
    source           TEXT NOT NULL DEFAULT '',
    confidence       TEXT NOT NULL DEFAULT 'observed',
    PRIMARY KEY (date, code)
);

-- ---------- 3. 日线（raw + 复权因子 + 可选源前复权） ----------
CREATE TABLE IF NOT EXISTS mkt_daily_bar (
    code        TEXT NOT NULL,
    date        TEXT NOT NULL,
    open        REAL NOT NULL,
    high        REAL NOT NULL,
    low         REAL NOT NULL,
    close       REAL NOT NULL,
    pre_close   REAL NOT NULL DEFAULT 0,
    volume      REAL NOT NULL DEFAULT 0, -- 股
    amount      REAL NOT NULL DEFAULT 0, -- 元
    turnover    REAL NOT NULL DEFAULT 0, -- %
    pct_chg     REAL NOT NULL DEFAULT 0, -- %
    adj_factor  REAL NOT NULL DEFAULT 1, -- 后复权累计因子（P1-01a 占位=1；P1-01b 回填）
    is_final    INTEGER NOT NULL DEFAULT 1,
    source      TEXT NOT NULL,
    fetched_at  TEXT NOT NULL,
    PRIMARY KEY (code, date)
);
CREATE INDEX IF NOT EXISTS idx_mkt_daily_bar_date ON mkt_daily_bar(date);

CREATE TABLE IF NOT EXISTS mkt_daily_bar_qfq (
    code       TEXT NOT NULL,
    date       TEXT NOT NULL,
    open REAL NOT NULL, high REAL NOT NULL, low REAL NOT NULL, close REAL NOT NULL,
    volume     REAL NOT NULL DEFAULT 0,
    amount     REAL NOT NULL DEFAULT 0,
    adj_asof   TEXT NOT NULL,
    source     TEXT NOT NULL,
    fetched_at TEXT NOT NULL,
    PRIMARY KEY (code, date, adj_asof)
);

CREATE TABLE IF NOT EXISTS mkt_adj_factor (
    code       TEXT NOT NULL,
    date       TEXT NOT NULL,
    adj_factor REAL NOT NULL,
    method     TEXT NOT NULL DEFAULT 'total_return',
    base_date  TEXT NOT NULL DEFAULT '',
    source     TEXT NOT NULL DEFAULT '',
    verified   INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (code, date)
);

-- ---------- 4. 公司行为 ----------
CREATE TABLE IF NOT EXISTS mkt_corporate_action (
    code              TEXT NOT NULL,
    ex_date           TEXT NOT NULL,
    action_type       TEXT NOT NULL, -- dividend|cash|bonus|split|rights|other
    cash_per_share    REAL NOT NULL DEFAULT 0,
    share_ratio       REAL NOT NULL DEFAULT 0,
    record_date       TEXT NOT NULL DEFAULT '',
    announce_date     TEXT NOT NULL DEFAULT '',
    source            TEXT NOT NULL DEFAULT '',
    raw_json          TEXT NOT NULL DEFAULT '{}',
    PRIMARY KEY (code, ex_date, action_type, source)
);

-- ---------- 5. 指数日线 ----------
CREATE TABLE IF NOT EXISTS mkt_index_bar (
    code       TEXT NOT NULL,
    date       TEXT NOT NULL,
    open REAL NOT NULL, high REAL NOT NULL, low REAL NOT NULL, close REAL NOT NULL,
    pre_close  REAL NOT NULL DEFAULT 0,
    volume     REAL NOT NULL DEFAULT 0, -- 股（源为手时×100）
    amount     REAL NOT NULL DEFAULT 0, -- 元（源为万元时×10000）
    pct_chg    REAL NOT NULL DEFAULT 0,
    source     TEXT NOT NULL,
    fetched_at TEXT NOT NULL,
    PRIMARY KEY (code, date)
);
CREATE INDEX IF NOT EXISTS idx_mkt_index_bar_date ON mkt_index_bar(date);

-- ---------- 6. 全市场 EOD 快照 / 情绪 / 涨停池 / 板块 / 资金流（后续阶段写入） ----------
CREATE TABLE IF NOT EXISTS mkt_market_snapshot (
    date           TEXT NOT NULL,
    code           TEXT NOT NULL,
    name           TEXT NOT NULL DEFAULT '',
    open           REAL NOT NULL DEFAULT 0,
    high           REAL NOT NULL DEFAULT 0,
    low            REAL NOT NULL DEFAULT 0,
    close          REAL NOT NULL DEFAULT 0,
    prev_close     REAL NOT NULL DEFAULT 0,
    pct            REAL NOT NULL DEFAULT 0,
    volume         REAL NOT NULL DEFAULT 0,
    amount         REAL NOT NULL DEFAULT 0,
    turnover       REAL NOT NULL DEFAULT 0,
    pe             REAL NOT NULL DEFAULT 0,
    pb             REAL NOT NULL DEFAULT 0,
    total_cap      REAL NOT NULL DEFAULT 0,
    float_cap      REAL NOT NULL DEFAULT 0,
    volume_ratio   REAL NOT NULL DEFAULT 0,
    pct60          REAL NOT NULL DEFAULT 0,
    ytd            REAL NOT NULL DEFAULT 0,
    industry       TEXT NOT NULL DEFAULT '',
    concepts_json  TEXT NOT NULL DEFAULT '[]',
    is_st          INTEGER NOT NULL DEFAULT 0,
    is_new         INTEGER NOT NULL DEFAULT 0,
    is_halt        INTEGER NOT NULL DEFAULT 0,
    limit_up       INTEGER NOT NULL DEFAULT 0,
    limit_down     INTEGER NOT NULL DEFAULT 0,
    broken         INTEGER NOT NULL DEFAULT 0,
    main_inflow    REAL NOT NULL DEFAULT 0,
    main_inflow_ratio REAL NOT NULL DEFAULT 0,
    flow_json      TEXT NOT NULL DEFAULT '',
    source         TEXT NOT NULL DEFAULT '',
    captured_at    TEXT NOT NULL,
    PRIMARY KEY (date, code)
);
CREATE INDEX IF NOT EXISTS idx_mkt_snapshot_date ON mkt_market_snapshot(date);

CREATE TABLE IF NOT EXISTS mkt_market_breadth_daily (
    date              TEXT PRIMARY KEY,
    universe          INTEGER NOT NULL DEFAULT 0,
    up                INTEGER NOT NULL DEFAULT 0,
    down              INTEGER NOT NULL DEFAULT 0,
    flat              INTEGER NOT NULL DEFAULT 0,
    limit_up          INTEGER NOT NULL DEFAULT 0,
    limit_down        INTEGER NOT NULL DEFAULT 0,
    broken            INTEGER NOT NULL DEFAULT 0,
    seal_rate         REAL NOT NULL DEFAULT 0,
    median_pct        REAL NOT NULL DEFAULT 0,
    amount            REAL NOT NULL DEFAULT 0,
    temperature       INTEGER NOT NULL DEFAULT 0,
    formula_version   TEXT NOT NULL DEFAULT 'emotion-v1',
    is_eod            INTEGER NOT NULL DEFAULT 1,
    computed_at       TEXT NOT NULL,
    source            TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS mkt_sector_daily (
    date              TEXT NOT NULL,
    sector_kind       TEXT NOT NULL,
    sector_code       TEXT NOT NULL,
    sector_name       TEXT NOT NULL DEFAULT '',
    pct               REAL NOT NULL DEFAULT 0,
    amount            REAL NOT NULL DEFAULT 0,
    main_inflow       REAL NOT NULL DEFAULT 0,
    up                INTEGER NOT NULL DEFAULT 0,
    down              INTEGER NOT NULL DEFAULT 0,
    member_count      INTEGER NOT NULL DEFAULT 0,
    leader_code       TEXT NOT NULL DEFAULT '',
    leader_name       TEXT NOT NULL DEFAULT '',
    leader_pct        REAL NOT NULL DEFAULT 0,
    source            TEXT NOT NULL DEFAULT '',
    fetched_at        TEXT NOT NULL,
    PRIMARY KEY (date, sector_kind, sector_code)
);

CREATE TABLE IF NOT EXISTS mkt_sector_member (
    sector_kind     TEXT NOT NULL,
    sector_code     TEXT NOT NULL,
    sector_name     TEXT NOT NULL DEFAULT '',
    code            TEXT NOT NULL,
    effective_from  TEXT NOT NULL DEFAULT '',
    effective_to    TEXT NOT NULL DEFAULT '',
    confidence      TEXT NOT NULL DEFAULT 'observed',
    source          TEXT NOT NULL DEFAULT '',
    fetched_at      TEXT NOT NULL,
    PRIMARY KEY (sector_kind, sector_code, code, effective_from)
);

CREATE TABLE IF NOT EXISTS mkt_fund_flow_daily (
    date         TEXT NOT NULL,
    code         TEXT NOT NULL,
    main_net     REAL NOT NULL DEFAULT 0,
    super_net    REAL NOT NULL DEFAULT 0,
    big_net      REAL NOT NULL DEFAULT 0,
    mid_net      REAL NOT NULL DEFAULT 0,
    small_net    REAL NOT NULL DEFAULT 0,
    main_ratio   REAL NOT NULL DEFAULT 0,
    super_ratio  REAL NOT NULL DEFAULT 0,
    big_ratio    REAL NOT NULL DEFAULT 0,
    mid_ratio    REAL NOT NULL DEFAULT 0,
    small_ratio  REAL NOT NULL DEFAULT 0,
    close        REAL NOT NULL DEFAULT 0,
    pct_chg      REAL NOT NULL DEFAULT 0,
    source       TEXT NOT NULL DEFAULT 'eastmoney',
    fetched_at   TEXT NOT NULL,
    PRIMARY KEY (date, code)
);

CREATE TABLE IF NOT EXISTS mkt_limit_pool_daily (
    date           TEXT NOT NULL,
    code           TEXT NOT NULL,
    kind           TEXT NOT NULL,
    board_count    INTEGER NOT NULL DEFAULT 1,
    first_limit_at TEXT NOT NULL DEFAULT '',
    last_limit_at  TEXT NOT NULL DEFAULT '',
    open_times     INTEGER NOT NULL DEFAULT 0,
    source         TEXT NOT NULL DEFAULT 'derived',
    computed_at    TEXT NOT NULL,
    PRIMARY KEY (date, code, kind)
);

-- ---------- 7. 财务 / 新闻 / 公告（后续阶段写入） ----------
CREATE TABLE IF NOT EXISTS mkt_financial_report (
    code           TEXT NOT NULL,
    report_date    TEXT NOT NULL,
    announce_date  TEXT NOT NULL DEFAULT '',
    report_name    TEXT NOT NULL DEFAULT '',
    eps            REAL NOT NULL DEFAULT 0,
    bps            REAL NOT NULL DEFAULT 0,
    revenue        REAL NOT NULL DEFAULT 0,
    revenue_yoy    REAL NOT NULL DEFAULT 0,
    net_profit     REAL NOT NULL DEFAULT 0,
    net_profit_yoy REAL NOT NULL DEFAULT 0,
    deduct_profit  REAL NOT NULL DEFAULT 0,
    roe            REAL NOT NULL DEFAULT 0,
    gross_margin   REAL NOT NULL DEFAULT 0,
    net_margin     REAL NOT NULL DEFAULT 0,
    debt_ratio     REAL NOT NULL DEFAULT 0,
    total_assets   REAL NOT NULL DEFAULT 0,
    total_equity   REAL NOT NULL DEFAULT 0,
    total_share    REAL NOT NULL DEFAULT 0,
    source         TEXT NOT NULL DEFAULT 'eastmoney-f10',
    fetched_at     TEXT NOT NULL,
    PRIMARY KEY (code, report_date, source)
);

CREATE TABLE IF NOT EXISTS mkt_news_item (
    item_key     TEXT PRIMARY KEY,
    source_id    TEXT NOT NULL,
    source_name  TEXT NOT NULL DEFAULT '',
    url          TEXT NOT NULL DEFAULT '',
    title        TEXT NOT NULL DEFAULT '',
    summary      TEXT NOT NULL DEFAULT '',
    body         TEXT NOT NULL DEFAULT '',
    published_at TEXT NOT NULL DEFAULT '',
    fetched_at   TEXT NOT NULL,
    stocks_json  TEXT NOT NULL DEFAULT '[]',
    tags_json    TEXT NOT NULL DEFAULT '[]',
    category     TEXT NOT NULL DEFAULT '',
    raw_json     TEXT NOT NULL DEFAULT '{}',
    archived_via TEXT NOT NULL DEFAULT 'forward'
);
CREATE INDEX IF NOT EXISTS idx_mkt_news_published ON mkt_news_item(published_at);

CREATE TABLE IF NOT EXISTS mkt_announcement (
    ann_id       TEXT PRIMARY KEY,
    code         TEXT NOT NULL DEFAULT '',
    title        TEXT NOT NULL,
    ann_type     TEXT NOT NULL DEFAULT '',
    published_at TEXT NOT NULL,
    url          TEXT NOT NULL DEFAULT '',
    source       TEXT NOT NULL DEFAULT '',
    fetched_at   TEXT NOT NULL,
    raw_json     TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS idx_mkt_ann_code_time ON mkt_announcement(code, published_at);

-- ---------- 8. 分钟 / 竞价 / 盘中聚合（仅前向；P1-02） ----------
CREATE TABLE IF NOT EXISTS mkt_minute_bar (
    code       TEXT NOT NULL,
    trade_date TEXT NOT NULL,
    bar_time   TEXT NOT NULL,
    period_min INTEGER NOT NULL DEFAULT 1,
    open REAL NOT NULL, high REAL NOT NULL, low REAL NOT NULL, close REAL NOT NULL,
    volume     REAL NOT NULL DEFAULT 0,
    amount     REAL NOT NULL DEFAULT 0,
    source     TEXT NOT NULL DEFAULT '',
    fetched_at TEXT NOT NULL,
    PRIMARY KEY (code, trade_date, bar_time, period_min)
);

CREATE TABLE IF NOT EXISTS mkt_auction_snapshot (
    date         TEXT NOT NULL,
    code         TEXT NOT NULL,
    ts           TEXT NOT NULL,
    phase        TEXT NOT NULL DEFAULT '',
    price        REAL NOT NULL DEFAULT 0,
    matched_vol  REAL NOT NULL DEFAULT 0,
    matched_amt  REAL NOT NULL DEFAULT 0,
    source       TEXT NOT NULL DEFAULT '',
    fetched_at   TEXT NOT NULL,
    PRIMARY KEY (date, code, ts)
);

CREATE TABLE IF NOT EXISTS mkt_intraday_aggregate (
    date          TEXT NOT NULL,
    ts            TEXT NOT NULL,
    session       TEXT NOT NULL DEFAULT '',
    universe      INTEGER NOT NULL DEFAULT 0,
    up            INTEGER NOT NULL DEFAULT 0,
    down          INTEGER NOT NULL DEFAULT 0,
    flat          INTEGER NOT NULL DEFAULT 0,
    limit_up      INTEGER NOT NULL DEFAULT 0,
    limit_down    INTEGER NOT NULL DEFAULT 0,
    broken        INTEGER NOT NULL DEFAULT 0,
    amount        REAL NOT NULL DEFAULT 0,
    median_pct    REAL NOT NULL DEFAULT 0,
    source        TEXT NOT NULL DEFAULT '',
    captured_at   TEXT NOT NULL,
    PRIMARY KEY (date, ts)
);

-- ---------- 9. 研究视图 ----------
CREATE VIEW IF NOT EXISTS v_mkt_daily_bar_qfq AS
SELECT b.code, b.date,
       b.open * b.adj_factor / a.anchor AS open,
       b.high * b.adj_factor / a.anchor AS high,
       b.low  * b.adj_factor / a.anchor AS low,
       b.close * b.adj_factor / a.anchor AS close,
       b.volume, b.amount, b.turnover, b.pct_chg,
       b.source, b.fetched_at, a.as_of
FROM mkt_daily_bar b
JOIN (SELECT code, date AS as_of, adj_factor AS anchor,
             ROW_NUMBER() OVER (PARTITION BY code ORDER BY date DESC) AS rn
      FROM mkt_daily_bar) a ON a.code = b.code AND a.rn = 1;

CREATE VIEW IF NOT EXISTS v_research_daily AS
SELECT b.code, b.date, b.open, b.high, b.low, b.close, b.pre_close,
       b.volume, b.amount, b.turnover, b.pct_chg,
       b.adj_factor, s.status, s.is_st, s.is_suspended, s.no_limit,
       s.limit_pct, s.limit_up_price, s.limit_down_price,
       b.source, b.fetched_at
FROM mkt_daily_bar b
LEFT JOIN mkt_security_status s ON s.code = b.code AND s.date = b.date
WHERE b.is_final = 1;
