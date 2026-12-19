package store

import (
	"aiguling/pkg/model"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// DB 全局数据库（多租户）。
// 账户、持仓、交易、流水等业务表均以 user_id 隔离；
// User(uid) 返回绑定该用户的 Store，供上层 Loop/服务使用。
type DB struct {
	mu           sync.Mutex
	db           *sql.DB
	secret       []byte
	secretLegacy []byte // v4.1.0 旧密钥，仅用于解密历史 API Key
	auditMu      sync.Mutex
}

// schemaVersion 当前结构版本
const schemaVersion = "32"

// schema 建表语句（v3 多租户）
const schema = `
CREATE TABLE IF NOT EXISTS meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	salt TEXT NOT NULL,
	nickname TEXT NOT NULL DEFAULT '',
	avatar TEXT NOT NULL DEFAULT 'a1',
	role TEXT NOT NULL DEFAULT 'member',
	status TEXT NOT NULL DEFAULT 'active',
	risk_level TEXT NOT NULL DEFAULT 'balanced',
	token_version INTEGER NOT NULL DEFAULT 0,
	watchlist_initialized INTEGER NOT NULL DEFAULT 0,
	trade_started_at TEXT NOT NULL DEFAULT '',
	risk_quiz_version TEXT NOT NULL DEFAULT '',
	risk_quiz_at TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	last_login_at TEXT,
	deleted_at TEXT NOT NULL DEFAULT '',
	deleted_by INTEGER NOT NULL DEFAULT 0,
	delete_reason TEXT NOT NULL DEFAULT '',
	delete_mode TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS user_deletions (
	user_id INTEGER PRIMARY KEY,
	username TEXT NOT NULL DEFAULT '',
	mode TEXT NOT NULL DEFAULT 'soft',
	previous_status TEXT NOT NULL DEFAULT 'active',
	reason TEXT NOT NULL DEFAULT '',
	deleted_by INTEGER NOT NULL DEFAULT 0,
	deleted_by_name TEXT NOT NULL DEFAULT '',
	deleted_at TEXT NOT NULL,
	restored_at TEXT,
	purged_at TEXT,
	counts_json TEXT NOT NULL DEFAULT '{}'
);
CREATE TABLE IF NOT EXISTS user_llm (
	user_id INTEGER PRIMARY KEY,
	enabled INTEGER NOT NULL DEFAULT 0,
	provider TEXT NOT NULL DEFAULT '',
	base_url TEXT NOT NULL DEFAULT '',
	api_key_enc TEXT NOT NULL DEFAULT '',
	model_deep TEXT NOT NULL DEFAULT '',
	daily_budget REAL NOT NULL DEFAULT 0,
	mode TEXT NOT NULL DEFAULT 'advise',
	web_search INTEGER NOT NULL DEFAULT 0,
	selected_model_id TEXT NOT NULL DEFAULT '',
	reasoning_effort TEXT NOT NULL DEFAULT '',
	max_tokens INTEGER NOT NULL DEFAULT 0,
	temperature REAL,
	top_p REAL,
	updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS user_llm_models (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	provider TEXT NOT NULL DEFAULT '',
	base_url TEXT NOT NULL DEFAULT '',
	api_key_enc TEXT NOT NULL DEFAULT '',
	model_deep TEXT NOT NULL DEFAULT '',
	daily_budget REAL NOT NULL DEFAULT 0,
	web_search INTEGER NOT NULL DEFAULT 0,
	enabled INTEGER NOT NULL DEFAULT 0,
	reasoning_effort TEXT NOT NULL DEFAULT '',
	max_tokens INTEGER NOT NULL DEFAULT 0,
	temperature REAL,
	top_p REAL,
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_user_llm_models_user ON user_llm_models(user_id);
CREATE TABLE IF NOT EXISTS llm_daily_spend (
	scope TEXT NOT NULL,
	day TEXT NOT NULL,
	spent_usd REAL NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (scope, day)
);
CREATE TABLE IF NOT EXISTS accounts (
	user_id INTEGER PRIMARY KEY,
	cash REAL NOT NULL DEFAULT 0,
	total_cost REAL NOT NULL DEFAULT 0,
	invested_capital REAL NOT NULL DEFAULT 0,
	initial_capital REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS positions (
	user_id INTEGER NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL,
	shares INTEGER NOT NULL,
	avg_cost REAL NOT NULL,
	current_price REAL NOT NULL DEFAULT 0,
	market_value REAL NOT NULL DEFAULT 0,
	profit REAL NOT NULL DEFAULT 0,
	profit_pct REAL NOT NULL DEFAULT 0,
	buy_date TEXT NOT NULL,
	today_buy_shares INTEGER NOT NULL DEFAULT 0,
	today_buy_date TEXT NOT NULL DEFAULT '',
	high_since_buy REAL NOT NULL DEFAULT 0,
	stop_loss_triggered INTEGER NOT NULL DEFAULT 0,
	take_stage INTEGER NOT NULL DEFAULT 0,
	add_count INTEGER NOT NULL DEFAULT 0,
	reduce_count INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (user_id, code)
);
CREATE TABLE IF NOT EXISTS trades (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL,
	side TEXT NOT NULL,
	shares INTEGER NOT NULL,
	price REAL NOT NULL,
	amount REAL NOT NULL,
	commission REAL NOT NULL,
	stamp_tax REAL NOT NULL,
	transfer_fee REAL NOT NULL DEFAULT 0,
	cost_basis REAL NOT NULL DEFAULT 0,
	realized_pnl REAL NOT NULL DEFAULT 0,
	reason TEXT NOT NULL,
	actor TEXT NOT NULL DEFAULT '',
	strategy_id TEXT NOT NULL DEFAULT '',
	fees_json TEXT NOT NULL DEFAULT '',
	slippage REAL NOT NULL DEFAULT 0,
	time TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_trades_user ON trades(user_id, id DESC);
CREATE TABLE IF NOT EXISTS ledger (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	total_assets REAL NOT NULL,
	cash REAL NOT NULL,
	positions INTEGER NOT NULL,
	day_profit REAL NOT NULL,
	day_profit_pct REAL NOT NULL,
	trades_json TEXT NOT NULL DEFAULT '[]',
	UNIQUE(user_id, date)
);
CREATE TABLE IF NOT EXISTS fund_flows (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	type TEXT NOT NULL,
	amount REAL NOT NULL,
	balance REAL NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_flows_user ON fund_flows(user_id, id DESC);
CREATE TABLE IF NOT EXISTS pending_orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL,
	side TEXT NOT NULL,
	shares INTEGER NOT NULL,
	limit_price REAL NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'pending',
	created_at TEXT NOT NULL,
	filled_at TEXT
);
CREATE TABLE IF NOT EXISTS decision_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL,
	action TEXT NOT NULL,
	shares INTEGER NOT NULL DEFAULT 0,
	price REAL NOT NULL DEFAULT 0,
	score REAL NOT NULL DEFAULT 0,
	signals_json TEXT NOT NULL DEFAULT '[]',
	reason TEXT NOT NULL DEFAULT '',
	llm_comment TEXT NOT NULL DEFAULT '',
	player_override INTEGER NOT NULL DEFAULT 0,
	executed INTEGER NOT NULL DEFAULT 0,
	mode TEXT NOT NULL DEFAULT '',
	advice_id INTEGER NOT NULL DEFAULT 0,
	run_id INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT '',
	risk_json TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_decisions_user ON decision_logs(user_id, id DESC);
CREATE TABLE IF NOT EXISTS preopen_plans (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	market_state TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	decisions_json TEXT NOT NULL DEFAULT '[]',
	executed INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_preopen_user ON preopen_plans(user_id, id DESC);
CREATE TABLE IF NOT EXISTS notify_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL DEFAULT 0,
	channel TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT '',
	detail TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS audit_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL DEFAULT 0,
	user TEXT NOT NULL DEFAULT '',
	action TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS admin_roles (
	user_id INTEGER PRIMARY KEY,
	level TEXT NOT NULL DEFAULT 'super',
	updated_at TEXT NOT NULL DEFAULT '',
	updated_by TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS admin_2fa (
	user_id INTEGER PRIMARY KEY,
	secret TEXT NOT NULL DEFAULT '',
	enabled INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS admin_2fa_recovery (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	code_hash TEXT NOT NULL,
	used_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_admin_2fa_recovery_user ON admin_2fa_recovery(user_id);
CREATE TABLE IF NOT EXISTS admin_approvals (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	endpoint TEXT NOT NULL,
	body_json TEXT NOT NULL DEFAULT '{}',
	summary TEXT NOT NULL DEFAULT '',
	reason TEXT NOT NULL DEFAULT '',
	requester_id INTEGER NOT NULL DEFAULT 0,
	requester TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'pending',
	approver_id INTEGER NOT NULL DEFAULT 0,
	approver TEXT NOT NULL DEFAULT '',
	result TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	decided_at TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS evolve_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL DEFAULT 1,
	date TEXT NOT NULL,
	summary TEXT NOT NULL DEFAULT '',
	accepted INTEGER NOT NULL DEFAULT 0,
	applied INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS daily_rankings (
	date TEXT NOT NULL,
	user_id INTEGER NOT NULL,
	equity REAL NOT NULL,
	prev_equity REAL NOT NULL,
	net_flow REAL NOT NULL DEFAULT 0,
	day_pnl REAL NOT NULL,
	day_return REAL NOT NULL,
	trades_count INTEGER NOT NULL DEFAULT 0,
	rank INTEGER NOT NULL,
	abnormal INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (date, user_id)
);
CREATE INDEX IF NOT EXISTS idx_rank_date ON daily_rankings(date, rank);
CREATE TABLE IF NOT EXISTS ai_advice (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	action TEXT NOT NULL,
	shares INTEGER NOT NULL DEFAULT 0,
	price REAL NOT NULL DEFAULT 0,
	confidence REAL NOT NULL DEFAULT 0,
	thesis TEXT NOT NULL DEFAULT '',
	risks TEXT NOT NULL DEFAULT '',
	invalidation TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'pending',
	batch_id TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT 'intraday',
	priority INTEGER NOT NULL DEFAULT 0,
	expires_at TEXT,
	evidence_json TEXT NOT NULL DEFAULT '[]',
	impact_json TEXT NOT NULL DEFAULT '{}',
	decided_at TEXT,
	executed_at TEXT,
	reject_reason TEXT NOT NULL DEFAULT '',
	outcome_pct REAL NOT NULL DEFAULT 0,
	outcome_status TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_advice_user ON ai_advice(user_id, status, id DESC);
CREATE TABLE IF NOT EXISTS auto_mandates (
	user_id INTEGER PRIMARY KEY,
	max_total_weight REAL NOT NULL DEFAULT 0.8,
	max_single_weight REAL NOT NULL DEFAULT 0.2,
	max_positions INTEGER NOT NULL DEFAULT 8,
	max_order_amount REAL NOT NULL DEFAULT 0,
	max_daily_amount REAL NOT NULL DEFAULT 0,
	max_daily_trades INTEGER NOT NULL DEFAULT 6,
	min_cash REAL NOT NULL DEFAULT 0,
	daily_loss_limit_pct REAL NOT NULL DEFAULT 0.03,
	stop_loss_pct REAL NOT NULL DEFAULT 0.08,
	take_profit_pct REAL NOT NULL DEFAULT 0.15,
	cooldown_minutes INTEGER NOT NULL DEFAULT 60,
	interval_minutes INTEGER NOT NULL DEFAULT 30,
	universe_json TEXT NOT NULL DEFAULT '[]',
	exclude_st INTEGER NOT NULL DEFAULT 1,
	llm_fallback TEXT NOT NULL DEFAULT 'rules',
	resume_on_restart INTEGER NOT NULL DEFAULT 0,
	version INTEGER NOT NULL DEFAULT 1,
	updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS auto_runtime (
	user_id INTEGER PRIMARY KEY,
	status TEXT NOT NULL DEFAULT 'disarmed',
	paused_reason TEXT NOT NULL DEFAULT '',
	paused_until TEXT,
	last_run_at TEXT,
	next_run_at TEXT,
	day TEXT NOT NULL DEFAULT '',
	day_start_equity REAL NOT NULL DEFAULT 0,
	day_trades INTEGER NOT NULL DEFAULT 0,
	day_amount REAL NOT NULL DEFAULT 0,
	day_pnl REAL NOT NULL DEFAULT 0,
	consecutive_losses INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS auto_runs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	plan_id INTEGER NOT NULL DEFAULT 0,
	trigger TEXT NOT NULL,
	status TEXT NOT NULL,
	market_state TEXT NOT NULL DEFAULT '',
	decisions_json TEXT NOT NULL DEFAULT '[]',
	trades_json TEXT NOT NULL DEFAULT '[]',
	rejects_json TEXT NOT NULL DEFAULT '[]',
	error TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	started_at TEXT NOT NULL,
	finished_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_auto_runs_user ON auto_runs(user_id, id DESC);
CREATE TABLE IF NOT EXISTS mode_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	from_mode TEXT NOT NULL,
	to_mode TEXT NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_mode_events_user ON mode_events(user_id, id DESC);

CREATE TABLE IF NOT EXISTS ai_traces (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	model TEXT NOT NULL DEFAULT '',
	mode TEXT NOT NULL DEFAULT '',
	rounds INTEGER NOT NULL DEFAULT 0,
	tool_calls_json TEXT NOT NULL DEFAULT '[]',
	prompt_chars INTEGER NOT NULL DEFAULT 0,
	out_tokens INTEGER NOT NULL DEFAULT 0,
	cost_usd REAL NOT NULL DEFAULT 0,
	latency_ms INTEGER NOT NULL DEFAULT 0,
	fallback TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	raw_json TEXT NOT NULL DEFAULT '',
	prompt_version TEXT NOT NULL DEFAULT '',
	prompt_hash TEXT NOT NULL DEFAULT '',
	review_rejects_json TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_traces_user ON ai_traces(user_id, id DESC);
CREATE TABLE IF NOT EXISTS data_sources (
	id TEXT PRIMARY KEY,
	category TEXT NOT NULL,
	name TEXT NOT NULL,
	provider TEXT NOT NULL DEFAULT '',
	endpoint TEXT NOT NULL DEFAULT '',
	probe_path TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'active',
	health TEXT NOT NULL DEFAULT 'unknown',
	published INTEGER NOT NULL DEFAULT 1,
	user_selectable INTEGER NOT NULL DEFAULT 0,
	priority INTEGER NOT NULL DEFAULT 100,
	config_json TEXT NOT NULL DEFAULT '{}',
	latency_ms INTEGER NOT NULL DEFAULT 0,
	last_ok_at TEXT,
	last_error TEXT NOT NULL DEFAULT '',
	last_checked_at TEXT,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_data_sources_category ON data_sources(category, priority);
CREATE TABLE IF NOT EXISTS user_source_prefs (
	user_id INTEGER NOT NULL,
	category TEXT NOT NULL,
	source_id TEXT NOT NULL,
	priority INTEGER NOT NULL DEFAULT 0,
	enabled INTEGER NOT NULL DEFAULT 1,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (user_id, category, source_id)
);
CREATE INDEX IF NOT EXISTS idx_user_source_prefs ON user_source_prefs(user_id, category);
CREATE TABLE IF NOT EXISTS source_usage_daily (
	date TEXT NOT NULL,
	user_id INTEGER NOT NULL DEFAULT 0,
	source_id TEXT NOT NULL,
	calls INTEGER NOT NULL DEFAULT 0,
	failures INTEGER NOT NULL DEFAULT 0,
	cost REAL NOT NULL DEFAULT 0,
	latency_ms INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (date, user_id, source_id)
);
CREATE INDEX IF NOT EXISTS idx_source_usage_date ON source_usage_daily(date, source_id);
CREATE TABLE IF NOT EXISTS source_health_checks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	source_id TEXT NOT NULL,
	trigger_type TEXT NOT NULL DEFAULT 'manual',
	health TEXT NOT NULL DEFAULT 'unknown',
	status_code INTEGER NOT NULL DEFAULT 0,
	latency_ms INTEGER NOT NULL DEFAULT 0,
	error TEXT NOT NULL DEFAULT '',
	checked_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_source_health_source ON source_health_checks(source_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_source_health_time ON source_health_checks(checked_at);
CREATE TABLE IF NOT EXISTS news_reads (
	user_id INTEGER NOT NULL,
	item_key TEXT NOT NULL,
	read_at TEXT NOT NULL,
	PRIMARY KEY (user_id, item_key)
);
CREATE INDEX IF NOT EXISTS idx_news_reads_user ON news_reads(user_id, read_at DESC);
CREATE TABLE IF NOT EXISTS news_articles (
	item_key TEXT PRIMARY KEY,
	url TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL DEFAULT '',
	body TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	lang TEXT NOT NULL DEFAULT 'zh',
	source TEXT NOT NULL DEFAULT '',
	fetched_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS market_source_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	observed_at TEXT NOT NULL,
	observed_date TEXT NOT NULL,
	snapshot_id TEXT NOT NULL DEFAULT '',
	session TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT '',
	primary_source TEXT NOT NULL DEFAULT '',
	fallback INTEGER NOT NULL DEFAULT 0,
	ok INTEGER NOT NULL DEFAULT 1,
	universe INTEGER NOT NULL DEFAULT 0,
	expected INTEGER NOT NULL DEFAULT 0,
	completeness REAL NOT NULL DEFAULT 0,
	latency_ms INTEGER NOT NULL DEFAULT 0,
	error TEXT NOT NULL DEFAULT '',
	health TEXT NOT NULL DEFAULT 'ok'
);
CREATE INDEX IF NOT EXISTS idx_market_source_events_date ON market_source_events(observed_date, id DESC);
CREATE INDEX IF NOT EXISTS idx_market_source_events_source ON market_source_events(source, id DESC);
CREATE TABLE IF NOT EXISTS daily_bars (
	code TEXT NOT NULL,
	date TEXT NOT NULL,
	open REAL NOT NULL DEFAULT 0,
	high REAL NOT NULL DEFAULT 0,
	low REAL NOT NULL DEFAULT 0,
	close REAL NOT NULL DEFAULT 0,
	volume REAL NOT NULL DEFAULT 0,
	amount REAL NOT NULL DEFAULT 0,
	adj_factor REAL NOT NULL DEFAULT 1,
	source TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (code, date)
);
CREATE TABLE IF NOT EXISTS trading_calendar (
	date TEXT PRIMARY KEY,
	is_open INTEGER NOT NULL,
	note TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS stock_meta (
	code TEXT PRIMARY KEY,
	name TEXT NOT NULL DEFAULT '',
	board TEXT NOT NULL DEFAULT 'main',
	limit_pct REAL NOT NULL DEFAULT 0.10,
	is_st INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'normal'
);
CREATE TABLE IF NOT EXISTS user_entitlements (
	user_id INTEGER NOT NULL,
	capability TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	source TEXT NOT NULL DEFAULT 'auto',
	valid_from TEXT NOT NULL DEFAULT '',
	valid_until TEXT NOT NULL DEFAULT '',
	reason TEXT NOT NULL DEFAULT '',
	evidence TEXT NOT NULL DEFAULT '',
	granted_by INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (user_id, capability)
);
CREATE TABLE IF NOT EXISTS eligibility_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	capability TEXT NOT NULL,
	action TEXT NOT NULL,
	before_status TEXT NOT NULL DEFAULT '',
	after_status TEXT NOT NULL DEFAULT '',
	reason TEXT NOT NULL DEFAULT '',
	operator TEXT NOT NULL DEFAULT '',
	snapshot_json TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_eligibility_events_user ON eligibility_events(user_id, id DESC);
CREATE TABLE IF NOT EXISTS corporate_actions (
	code TEXT NOT NULL,
	ex_date TEXT NOT NULL,
	type TEXT NOT NULL,
	cash_per_share REAL NOT NULL DEFAULT 0,
	share_ratio REAL NOT NULL DEFAULT 0,
	PRIMARY KEY (code, ex_date, type)
);
CREATE TABLE IF NOT EXISTS corporate_applied (
	user_id INTEGER NOT NULL,
	code TEXT NOT NULL,
	ex_date TEXT NOT NULL,
	PRIMARY KEY (user_id, code, ex_date)
);
CREATE TABLE IF NOT EXISTS system_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL DEFAULT 0,
	category TEXT NOT NULL,
	level TEXT NOT NULL DEFAULT 'error',
	source TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT '',
	dedupe_key TEXT UNIQUE,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_logs_user ON system_logs(user_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_logs_cat ON system_logs(category, id DESC);
CREATE TABLE IF NOT EXISTS user_progress(
	user_id INTEGER PRIMARY KEY,
	xp INTEGER NOT NULL DEFAULT 0,
	tier TEXT NOT NULL DEFAULT 'bronze',
	updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS user_task_daily(
	user_id INTEGER NOT NULL,
	day TEXT NOT NULL,
	task_key TEXT NOT NULL,
	xp INTEGER NOT NULL DEFAULT 0,
	done_at TEXT NOT NULL,
	PRIMARY KEY(user_id, day, task_key)
);
CREATE INDEX IF NOT EXISTS idx_task_daily_user ON user_task_daily(user_id, day);
CREATE TABLE IF NOT EXISTS market_daily_stats(
	date TEXT PRIMARY KEY,
	up INTEGER NOT NULL DEFAULT 0,
	down INTEGER NOT NULL DEFAULT 0,
	flat INTEGER NOT NULL DEFAULT 0,
	limit_up INTEGER NOT NULL DEFAULT 0,
	limit_down INTEGER NOT NULL DEFAULT 0,
	broken INTEGER NOT NULL DEFAULT 0,
	amount REAL NOT NULL DEFAULT 0,
	temperature INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS f10_cache(
	code TEXT NOT NULL,
	kind TEXT NOT NULL,
	payload TEXT NOT NULL,
	fetched_at TEXT NOT NULL,
	PRIMARY KEY(code, kind)
);
CREATE INDEX IF NOT EXISTS idx_f10_fetched ON f10_cache(fetched_at);
CREATE TABLE IF NOT EXISTS market_snapshots(
	date TEXT NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	close REAL NOT NULL DEFAULT 0,
	prev_close REAL NOT NULL DEFAULT 0,
	pct REAL NOT NULL DEFAULT 0,
	amount REAL NOT NULL DEFAULT 0,
	total_cap REAL NOT NULL DEFAULT 0,
	float_cap REAL NOT NULL DEFAULT 0,
	turnover REAL NOT NULL DEFAULT 0,
	pe REAL NOT NULL DEFAULT 0,
	industry TEXT NOT NULL DEFAULT '',
	PRIMARY KEY(date, code)
);
CREATE INDEX IF NOT EXISTS idx_snapshot_code ON market_snapshots(code, date);
CREATE TABLE IF NOT EXISTS source_audit(
	date TEXT NOT NULL,
	code TEXT NOT NULL,
	field TEXT NOT NULL,
	ours REAL NOT NULL DEFAULT 0,
	theirs REAL NOT NULL DEFAULT 0,
	diff REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	PRIMARY KEY(date, code, field)
);
CREATE TABLE IF NOT EXISTS orders(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	actor TEXT NOT NULL DEFAULT 'human',
	strategy_id TEXT NOT NULL DEFAULT '',
	code TEXT NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	side TEXT NOT NULL,
	action TEXT NOT NULL DEFAULT 'open',
	order_type TEXT NOT NULL DEFAULT 'market',
	trigger_type TEXT NOT NULL DEFAULT '',
	trigger_price REAL NOT NULL DEFAULT 0,
	parent_order_id INTEGER NOT NULL DEFAULT 0,
	shares INTEGER NOT NULL,
	limit_price REAL NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'new',
	filled_shares INTEGER NOT NULL DEFAULT 0,
	avg_fill_price REAL NOT NULL DEFAULT 0,
	frozen_cash REAL NOT NULL DEFAULT 0,
	frozen_shares INTEGER NOT NULL DEFAULT 0,
	idempotency_key TEXT NOT NULL DEFAULT '',
	reason TEXT NOT NULL DEFAULT '',
	risk_json TEXT NOT NULL DEFAULT '',
	time_in_force TEXT NOT NULL DEFAULT 'day',
	expire_date TEXT NOT NULL DEFAULT '',
	oco_group TEXT NOT NULL DEFAULT '',
	trail_pct REAL NOT NULL DEFAULT 0,
	extreme_price REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status, id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_idem ON orders(user_id, idempotency_key) WHERE idempotency_key <> '';
CREATE TABLE IF NOT EXISTS order_events(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL,
	from_status TEXT NOT NULL DEFAULT '',
	to_status TEXT NOT NULL DEFAULT '',
	detail TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_order_events_order ON order_events(order_id, id);
CREATE TABLE IF NOT EXISTS fills(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL,
	trade_id INTEGER NOT NULL DEFAULT 0,
	shares INTEGER NOT NULL,
	price REAL NOT NULL,
	commission REAL NOT NULL DEFAULT 0,
	stamp_tax REAL NOT NULL DEFAULT 0,
	transfer_fee REAL NOT NULL DEFAULT 0,
	slippage REAL NOT NULL DEFAULT 0,
	quote_json TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_fills_order ON fills(order_id, id);
CREATE TABLE IF NOT EXISTS position_lots(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	code TEXT NOT NULL,
	buy_date TEXT NOT NULL,
	available_date TEXT NOT NULL,
	shares INTEGER NOT NULL,
	remaining INTEGER NOT NULL,
	cost_price REAL NOT NULL,
	fees REAL NOT NULL DEFAULT 0,
	actor TEXT NOT NULL DEFAULT '',
	strategy_id TEXT NOT NULL DEFAULT '',
	order_id INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_lots_user_code ON position_lots(user_id, code, id);
CREATE TABLE IF NOT EXISTS cash_ledger(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	type TEXT NOT NULL,
	amount REAL NOT NULL,
	balance_after REAL NOT NULL,
	ref_type TEXT NOT NULL DEFAULT '',
	ref_id INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cash_ledger_user ON cash_ledger(user_id, id DESC);
CREATE TABLE IF NOT EXISTS shadow_portfolios(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	strategy_id TEXT NOT NULL DEFAULT 'trend_v1',
	benchmark_code TEXT NOT NULL DEFAULT 'sh000300',
	initial_cash REAL NOT NULL,
	cash REAL NOT NULL,
	real_equity_start REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_shadow_portfolios_user ON shadow_portfolios(user_id, id DESC);
CREATE TABLE IF NOT EXISTS shadow_positions(
	portfolio_id INTEGER NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	shares INTEGER NOT NULL DEFAULT 0,
	today_buy_shares INTEGER NOT NULL DEFAULT 0,
	today_buy_date TEXT NOT NULL DEFAULT '',
	buy_date TEXT NOT NULL DEFAULT '',
	avg_cost REAL NOT NULL DEFAULT 0,
	current_price REAL NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL,
	PRIMARY KEY(portfolio_id, code)
);
CREATE TABLE IF NOT EXISTS shadow_trades(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	portfolio_id INTEGER NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	side TEXT NOT NULL,
	shares INTEGER NOT NULL,
	price REAL NOT NULL,
	amount REAL NOT NULL,
	commission REAL NOT NULL DEFAULT 0,
	stamp_tax REAL NOT NULL DEFAULT 0,
	transfer_fee REAL NOT NULL DEFAULT 0,
	realized_pnl REAL NOT NULL DEFAULT 0,
	reason TEXT NOT NULL DEFAULT '',
	strategy_id TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_shadow_trades_portfolio ON shadow_trades(portfolio_id, id DESC);
CREATE TABLE IF NOT EXISTS shadow_equity(
	portfolio_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	cash REAL NOT NULL,
	market_value REAL NOT NULL,
	total_assets REAL NOT NULL,
	return_pct REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	PRIMARY KEY(portfolio_id, date)
);
CREATE TABLE IF NOT EXISTS shadow_runs(
	portfolio_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	strategy_id TEXT NOT NULL DEFAULT '',
	plan_hash TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	PRIMARY KEY(portfolio_id, date, strategy_id)
);
CREATE TABLE IF NOT EXISTS decision_records(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	dedupe_key TEXT NOT NULL DEFAULT '',
	user_id INTEGER NOT NULL,
	run_id INTEGER NOT NULL DEFAULT 0,
	trace_id TEXT NOT NULL DEFAULT '',
	mode TEXT NOT NULL DEFAULT 'auto',
	source TEXT NOT NULL DEFAULT '',
	strategy TEXT NOT NULL DEFAULT '',
	regime TEXT NOT NULL DEFAULT '',
	trade_date TEXT NOT NULL,
	ts TEXT NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	action TEXT NOT NULL,
	shares INTEGER NOT NULL DEFAULT 0,
	price REAL NOT NULL DEFAULT 0,
	score REAL NOT NULL DEFAULT 0,
	signals TEXT NOT NULL DEFAULT '',
	reason TEXT NOT NULL DEFAULT '',
	gate_status TEXT NOT NULL DEFAULT 'recorded',
	gate_reason TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_decision_records_key ON decision_records(dedupe_key);
CREATE INDEX IF NOT EXISTS idx_decision_records_user ON decision_records(user_id, trade_date DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_decision_records_pending ON decision_records(trade_date, id);
CREATE TABLE IF NOT EXISTS decision_outcomes(
	record_id INTEGER NOT NULL,
	horizon INTEGER NOT NULL,
	base_date TEXT NOT NULL DEFAULT '',
	eval_date TEXT NOT NULL DEFAULT '',
	base_price REAL NOT NULL DEFAULT 0,
	eval_price REAL NOT NULL DEFAULT 0,
	ret_pct REAL NOT NULL DEFAULT 0,
	bench_ret_pct REAL NOT NULL DEFAULT 0,
	alpha_pct REAL NOT NULL DEFAULT 0,
	hit INTEGER NOT NULL DEFAULT 0,
	evaluated_at TEXT NOT NULL,
	PRIMARY KEY(record_id, horizon)
);
CREATE INDEX IF NOT EXISTS idx_decision_outcomes_eval ON decision_outcomes(eval_date);
CREATE TABLE IF NOT EXISTS daily_reviews (
	user_id INTEGER NOT NULL,
	date TEXT NOT NULL,
	next_trading_date TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'complete',
	summary TEXT NOT NULL DEFAULT '',
	trading_json TEXT NOT NULL DEFAULT '{}',
	decisions_json TEXT NOT NULL DEFAULT '{}',
	data_json TEXT NOT NULL DEFAULT '{}',
	logs_json TEXT NOT NULL DEFAULT '{}',
	assessment_json TEXT NOT NULL DEFAULT '{}',
	prior_context TEXT NOT NULL DEFAULT '',
	trigger TEXT NOT NULL DEFAULT '',
	generated_at TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	PRIMARY KEY(user_id, date)
);
CREATE INDEX IF NOT EXISTS idx_daily_reviews_user ON daily_reviews(user_id, date DESC);
CREATE INDEX IF NOT EXISTS idx_daily_reviews_date ON daily_reviews(date DESC);
CREATE TABLE IF NOT EXISTS auto_param_ai (
	user_id INTEGER PRIMARY KEY,
	enabled INTEGER NOT NULL DEFAULT 1,
	last_analyzed_day TEXT NOT NULL DEFAULT '',
	last_analyzed_at TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'never',
	source TEXT NOT NULL DEFAULT '',
	model TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	reasons_json TEXT NOT NULL DEFAULT '[]',
	changes_json TEXT NOT NULL DEFAULT '[]',
	suggested_json TEXT NOT NULL DEFAULT '{}',
	metrics_json TEXT NOT NULL DEFAULT '{}',
	current_version INTEGER NOT NULL DEFAULT 0,
	applied_version INTEGER NOT NULL DEFAULT 0,
	applied_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);
`

// v2 表名（迁移用）
var v2Tables = []string{
	"accounts", "positions", "trades", "ledger", "fund_flows",
	"pending_orders", "decision_logs", "notify_logs", "audit_logs", "evolve_logs",
}

const (
	// SQLite 单进程连接池：WAL 模式下允许多个读连接与一个写连接并发；
	// 限定连接数，避免默认无上限的连接池在并发请求下堆积大量文件句柄。
	sqlitePoolMaxOpenConns    = 8
	sqlitePoolMaxIdleConns    = 8
	sqlitePoolConnMaxIdleTime = 5 * time.Minute
	// busy_timeout / foreign_keys / synchronous 是连接级 PRAGMA，
	// 必须通过每个连接都会执行的 DSN 参数设置，不能只在启动时 db.Exec 一次。
	sqliteConnPragmas = "_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
)

// sqliteDSN 在原始路径或已有 DSN 上追加每条连接都需要执行的 PRAGMA 参数。
// 普通路径（包括 Windows 盘符路径、含空格或中文的路径）以及 :memory: 均由
// modernc.org/sqlite 驱动在打开连接时解析并执行这些参数；路径本身保持不变。
func sqliteDSN(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + sqliteConnPragmas
}

// sqliteIsMemory 判断是否为进程内内存库。普通 :memory: 的每个连接都会得到
// 独立数据库，因此必须限制为单连接，否则连接池中的新连接看不到已建表和写入。
func sqliteIsMemory(path string) bool {
	p := strings.TrimSpace(path)
	if p == ":memory:" {
		return true
	}
	if !strings.HasPrefix(p, "file:") {
		return false
	}
	if strings.HasPrefix(p, "file::memory:") {
		return true
	}
	if i := strings.IndexByte(p, '?'); i >= 0 {
		return strings.Contains(p[i+1:], "mode=memory")
	}
	return false
}

// configureSQLitePool 显式配置连接池；内存库固定单连接以保持状态唯一。
func configureSQLitePool(db *sql.DB, path string) {
	if sqliteIsMemory(path) {
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		db.SetConnMaxLifetime(0)
		db.SetConnMaxIdleTime(0)
		return
	}
	db.SetMaxOpenConns(sqlitePoolMaxOpenConns)
	db.SetMaxIdleConns(sqlitePoolMaxIdleConns)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(sqlitePoolConnMaxIdleTime)
}

// sqliteSecretKey 为文件库加载（或生成）同目录 secret.key；内存库生命周期
// 随连接结束，使用进程内临时密钥且不落盘，避免在调用方工作目录产生密钥文件。
func sqliteSecretKey(path string) ([]byte, []byte) {
	if !sqliteIsMemory(path) {
		return loadSecretKey(filepath.Dir(path))
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err == nil {
		return key, nil
	}
	sum := sha256.Sum256([]byte("aiguling-memory-fallback"))
	return sum[:], nil
}

// OpenSQLite 打开（不存在则创建）SQLite 数据库并完成 v2→v3 迁移
func OpenSQLite(path string) (*DB, error) {
	db, err := openSlowSQLiteDB(sqliteDSN(path))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	configureSQLitePool(db, path)
	// WAL 是数据库文件级持久模式，首次连接设置后，池中新连接自动继承；
	// 连接级 PRAGMA 已由 sqliteDSN 在每条连接打开时应用。内存库不支持 WAL。
	if !sqliteIsMemory(path) {
		if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
			log.Printf("sqlite pragma journal_mode: %v", err)
		}
	}
	key, legacy := sqliteSecretKey(path)
	d := &DB{db: db, secret: key, secretLegacy: legacy}
	if err := d.migrateV2(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v2: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	if err := d.migrateV4(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v4: %w", err)
	}
	if err := d.migrateV5(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v5: %w", err)
	}
	if err := d.migrateV77Positions(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.7 positions: %w", err)
	}
	if err := d.migrateV724PositionCounts(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.24 position counts: %w", err)
	}
	if err := d.migrateV6(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v6: %w", err)
	}
	if err := d.migrateV46(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v4.6: %w", err)
	}
	if err := d.migrateV48(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v4.8: %w", err)
	}
	if err := d.migrateV48SearchGate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v4.8 search gate: %w", err)
	}
	if err := d.migrateV49(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v4.9: %w", err)
	}
	if err := d.migrateV412(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v4.12 eligibility: %w", err)
	}
	if err := d.migrateV419(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v4.19 user deletion: %w", err)
	}
	if err := d.migrateV53Orders(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v5.3 orders: %w", err)
	}
	if err := d.migrateV60Conditional(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v6.0 conditional orders: %w", err)
	}
	if err := d.migrateV62Attribution(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v6.2 attribution: %w", err)
	}
	if err := d.migrateV64Shadow(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v6.4 shadow: %w", err)
	}
	if err := d.migrateV65OrderEnhance(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v6.5 order enhance: %w", err)
	}
	if err := d.migrateV70Trace(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.0 trace: %w", err)
	}
	if err := d.migrateV714Cleanup(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.14 cleanup: %w", err)
	}
	if err := d.migrateV714NoLLMDefaults(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.14 LLM defaults: %w", err)
	}
	if err := d.migrateV715UserModelSelection(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.15 user model selection: %w", err)
	}
	if err := d.migrateV716UserPersonalModels(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.16 user personal models: %w", err)
	}
	if err := d.migrateV717AITraceMeta(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.17 ai_traces meta: %w", err)
	}
	if err := d.migrateV718Governance(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.18 governance: %w", err)
	}
	if err := d.migrateV720ModelParams(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.20 model params: %w", err)
	}
	if n, err := d.RebuildAuditChainIfNeeded(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate v7.19 audit chain backfill: %w", err)
	} else if n > 0 {
		log.Printf("[迁移] 审计哈希链历史回填完成，共重算 %d 条", n)
	}
	_, _ = db.Exec(`INSERT INTO meta(key,value) VALUES('schema_version',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, schemaVersion)
	return d, nil
}

// migrateV720ModelParams 给 user_llm 与 user_llm_models 增加可选推理参数列。
func (d *DB) migrateV720ModelParams() error {
	cols := []struct{ name, ddl string }{
		{"reasoning_effort", "TEXT NOT NULL DEFAULT ''"},
		{"max_tokens", "INTEGER NOT NULL DEFAULT 0"},
		{"temperature", "REAL"},
		{"top_p", "REAL"},
	}
	for _, table := range []string{"user_llm", "user_llm_models"} {
		for _, c := range cols {
			ok, err := d.hasColumn(table, c.name)
			if err != nil {
				return err
			}
			if ok {
				continue
			}
			if _, err := d.db.Exec("ALTER TABLE " + table + " ADD COLUMN " + c.name + " " + c.ddl); err != nil {
				return fmt.Errorf("add %s.%s: %w", table, c.name, err)
			}
		}
	}
	return nil
}

// migrateV717AITraceMeta 给 ai_traces 补提示词版本/哈希与复核拒绝明细列（W1-07）。
func (d *DB) migrateV717AITraceMeta() error {
	cols := []struct{ name, ddl string }{
		{"prompt_version", "ALTER TABLE ai_traces ADD COLUMN prompt_version TEXT NOT NULL DEFAULT ''"},
		{"prompt_hash", "ALTER TABLE ai_traces ADD COLUMN prompt_hash TEXT NOT NULL DEFAULT ''"},
		{"review_rejects_json", "ALTER TABLE ai_traces ADD COLUMN review_rejects_json TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("ai_traces", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add ai_traces.%s: %w", c.name, err)
		}
	}
	return nil
}

// migrateV718Governance 管理治理：审计日志哈希链列（prev_hash/row_hash）。
// admin_roles 表由 schema 的 CREATE TABLE IF NOT EXISTS 同步创建。
func (d *DB) migrateV718Governance() error {
	cols := []struct{ name, ddl string }{
		{"prev_hash", "ALTER TABLE audit_logs ADD COLUMN prev_hash TEXT NOT NULL DEFAULT ''"},
		{"row_hash", "ALTER TABLE audit_logs ADD COLUMN row_hash TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("audit_logs", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add audit_logs.%s: %w", c.name, err)
		}
	}
	return nil
}

// migrateV412 补齐用户交易资格字段；资格表由 schema 的 CREATE TABLE IF NOT EXISTS 同步创建。
func (d *DB) migrateV412() error {
	cols := []struct{ name, ddl string }{
		{"trade_started_at", "ALTER TABLE users ADD COLUMN trade_started_at TEXT NOT NULL DEFAULT ''"},
		{"risk_quiz_version", "ALTER TABLE users ADD COLUMN risk_quiz_version TEXT NOT NULL DEFAULT ''"},
		{"risk_quiz_at", "ALTER TABLE users ADD COLUMN risk_quiz_at TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("users", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add users.%s: %w", c.name, err)
		}
	}
	// 已有成交用户补交易起始时间，避免经验门槛从升级当天重新计算。
	_, _ = d.db.Exec(`UPDATE users SET trade_started_at = COALESCE((
		SELECT MIN(t.time) FROM trades t WHERE t.user_id = users.id
	), '') WHERE trade_started_at = ''`)
	return nil
}

// migrateV49 给已有来源表补充探活路径列；健康检查流水表由 schema 的
// CREATE TABLE IF NOT EXISTS 同步创建，无需单独建表。
func (d *DB) migrateV49() error {
	ok, err := d.hasColumn("data_sources", "probe_path")
	if err != nil {
		return err
	}
	if !ok {
		if _, err := d.db.Exec(`ALTER TABLE data_sources ADD COLUMN probe_path TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("add data_sources.probe_path: %w", err)
		}
	}
	return nil
}

// migrateV416News 给已有来源表补充访问层级与计费字段；已读与正文缓存表由 schema 创建。
// migrateV714Cleanup 移除已下线的来源配额/成本/权重列与参数版本表。
// 对应页面与接口已在 v7.13.0 收敛，旧库在此完成一次性结构清理；新库不会创建这些列。
func (d *DB) migrateV714Cleanup() error {
	for _, col := range []string{"weight", "quota_daily", "quota_note", "access_tier", "unit_cost", "billing_note"} {
		ok, err := d.hasColumn("data_sources", col)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if _, err := d.db.Exec(`ALTER TABLE data_sources DROP COLUMN ` + col); err != nil {
			return fmt.Errorf("drop data_sources.%s: %w", col, err)
		}
	}
	if _, err := d.db.Exec(`DROP TABLE IF EXISTS risk_profiles`); err != nil {
		return fmt.Errorf("drop risk_profiles: %w", err)
	}
	return nil
}

// migrateV714NoLLMDefaults 清理历史版本写入 user_llm 的内置默认模型配置。
// 旧版本在注册时自动写入 provider='openai-compat'、web_search=1，并在页面上给出默认预算；
// 这些不是用户输入的配置。仅当账号从未保存过任何模型信息时清空，已配置用户保持不变。
func (d *DB) migrateV714NoLLMDefaults() error {
	cond := `enabled=0 AND base_url='' AND api_key_enc='' AND model_deep=''`
	if ok, err := d.hasColumn("user_llm", "model_light"); err == nil && ok {
		cond += ` AND model_light=''`
	}
	if _, err := d.db.Exec(`UPDATE user_llm SET provider='', daily_budget=0, web_search=0 WHERE ` + cond); err != nil {
		return err
	}
	return nil
}

// migrateV419 增加会员注销字段和删除墓碑表。
// 软删除保留历史账本、榜单与审计；彻底清除时再按 user_id 逐表清理。
func (d *DB) migrateV419() error {
	cols := []struct{ name, ddl string }{
		{"deleted_at", "ALTER TABLE users ADD COLUMN deleted_at TEXT NOT NULL DEFAULT ''"},
		{"deleted_by", "ALTER TABLE users ADD COLUMN deleted_by INTEGER NOT NULL DEFAULT 0"},
		{"delete_reason", "ALTER TABLE users ADD COLUMN delete_reason TEXT NOT NULL DEFAULT ''"},
		{"delete_mode", "ALTER TABLE users ADD COLUMN delete_mode TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("users", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add users.%s: %w", c.name, err)
		}
	}
	_, err := d.db.Exec(`CREATE TABLE IF NOT EXISTS user_deletions (
		user_id INTEGER PRIMARY KEY,
		username TEXT NOT NULL DEFAULT '',
		mode TEXT NOT NULL DEFAULT 'soft',
		previous_status TEXT NOT NULL DEFAULT 'active',
		reason TEXT NOT NULL DEFAULT '',
		deleted_by INTEGER NOT NULL DEFAULT 0,
		deleted_by_name TEXT NOT NULL DEFAULT '',
		deleted_at TEXT NOT NULL,
		restored_at TEXT,
		purged_at TEXT,
		counts_json TEXT NOT NULL DEFAULT '{}'
	)`)
	if err != nil {
		return fmt.Errorf("create user_deletions: %w", err)
	}
	return nil
}

// migrateV53Orders 建立 v6 订单内核的附加列与初始持仓批次。
// 只做增量迁移：旧库可直接升级，旧代码可忽略新表/新列。
func (d *DB) migrateV53Orders() error {
	cols := []struct{ name, ddl string }{
		{"actor", "ALTER TABLE trades ADD COLUMN actor TEXT NOT NULL DEFAULT ''"},
		{"strategy_id", "ALTER TABLE trades ADD COLUMN strategy_id TEXT NOT NULL DEFAULT ''"},
		{"fees_json", "ALTER TABLE trades ADD COLUMN fees_json TEXT NOT NULL DEFAULT ''"},
		{"slippage", "ALTER TABLE trades ADD COLUMN slippage REAL NOT NULL DEFAULT 0"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("trades", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add trades.%s: %w", c.name, err)
		}
	}

	// 已有持仓回填为单个批次：历史买入日缺失时按今天处理，避免一升级就被 T+1 锁死。
	now := time.Now()
	today := now.Format("2006-01-02")
	_, err := d.db.Exec(`
		INSERT INTO position_lots
			(user_id, code, buy_date, available_date, shares, remaining, cost_price, fees, actor, strategy_id, order_id, created_at)
		SELECT p.user_id, p.code,
		       CASE WHEN p.buy_date <> '' THEN p.buy_date ELSE ? END,
		       ?, p.shares, p.shares, p.avg_cost, 0, 'legacy', '', 0, ?
		FROM positions p
		WHERE p.shares > 0
		  AND NOT EXISTS (SELECT 1 FROM position_lots l WHERE l.user_id=p.user_id AND l.code=p.code)
	`, today, today, now.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("backfill position_lots: %w", err)
	}

	// v5 及更早版本的挂单没有冻结与撮合 Worker，不能直接当成活动委托；
	// 迁移为 expired 历史记录，保留审计线索，避免升级后凭空增加可成交卖单/买单。
	_, err = d.db.Exec(`
		INSERT INTO orders
			(user_id, actor, code, name, side, action, order_type, shares, limit_price, status,
			 frozen_cash, frozen_shares, idempotency_key, reason, created_at, updated_at)
		SELECT o.user_id, 'legacy', o.code, o.name, o.side,
		       CASE WHEN o.side='sell' THEN 'reduce' ELSE 'open' END, 'limit', o.shares, o.limit_price,
		       'expired', 0, 0, 'legacy-pending-'||o.id,
		       COALESCE(o.reason,'')||'（v5 遗留挂单，升级后不激活）', o.created_at, ?
		FROM pending_orders o
		WHERE o.status='pending'
		  AND NOT EXISTS (SELECT 1 FROM orders x WHERE x.idempotency_key='legacy-pending-'||o.id)
	`, now.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("migrate legacy pending_orders: %w", err)
	}
	return nil
}

// migrateV60Conditional 给订单表补条件单触发字段。
func (d *DB) migrateV60Conditional() error {
	cols := []struct{ name, ddl string }{
		{"trigger_type", "ALTER TABLE orders ADD COLUMN trigger_type TEXT NOT NULL DEFAULT ''"},
		{"trigger_price", "ALTER TABLE orders ADD COLUMN trigger_price REAL NOT NULL DEFAULT 0"},
		{"parent_order_id", "ALTER TABLE orders ADD COLUMN parent_order_id INTEGER NOT NULL DEFAULT 0"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("orders", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add orders.%s: %w", c.name, err)
		}
	}
	return nil
}

// migrateV62Attribution 给成交流水补成本、过户费与已实现盈亏字段。
func (d *DB) migrateV62Attribution() error {
	cols := []struct{ name, ddl string }{
		{"transfer_fee", "ALTER TABLE trades ADD COLUMN transfer_fee REAL NOT NULL DEFAULT 0"},
		{"cost_basis", "ALTER TABLE trades ADD COLUMN cost_basis REAL NOT NULL DEFAULT 0"},
		{"realized_pnl", "ALTER TABLE trades ADD COLUMN realized_pnl REAL NOT NULL DEFAULT 0"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("trades", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add trades.%s: %w", c.name, err)
		}
	}
	return nil
}

// migrateV64Shadow 给影子组合补真实账户起始权益，用于同口径偏差对比。
func (d *DB) migrateV64Shadow() error {
	cols := []struct{ name, ddl string }{
		{"real_equity_start", "ALTER TABLE shadow_portfolios ADD COLUMN real_equity_start REAL NOT NULL DEFAULT 0"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("shadow_portfolios", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add shadow_portfolios.%s: %w", c.name, err)
		}
	}
	return nil
}

// migrateV65OrderEnhance 给订单表补 L1 条件单增强字段：有效期、OCO 组、移动止损。
func (d *DB) migrateV65OrderEnhance() error {
	cols := []struct{ name, ddl string }{
		{"time_in_force", "ALTER TABLE orders ADD COLUMN time_in_force TEXT NOT NULL DEFAULT 'day'"},
		{"expire_date", "ALTER TABLE orders ADD COLUMN expire_date TEXT NOT NULL DEFAULT ''"},
		{"oco_group", "ALTER TABLE orders ADD COLUMN oco_group TEXT NOT NULL DEFAULT ''"},
		{"trail_pct", "ALTER TABLE orders ADD COLUMN trail_pct REAL NOT NULL DEFAULT 0"},
		{"extreme_price", "ALTER TABLE orders ADD COLUMN extreme_price REAL NOT NULL DEFAULT 0"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("orders", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add orders.%s: %w", c.name, err)
		}
	}
	_, _ = d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_orders_oco ON orders(user_id, oco_group) WHERE oco_group <> ''`)
	return nil
}

// migrateV70Trace 建立 v7.0 的执行证据链与治理表：
// trace_id 贯穿决策/订单/成交；trade_journal 固化交易逻辑；risk_profiles 支持参数版本化。
func (d *DB) migrateV70Trace() error {
	cols := []struct{ table, name, ddl string }{
		{"orders", "trace_id", "ALTER TABLE orders ADD COLUMN trace_id TEXT NOT NULL DEFAULT ''"},
		{"trades", "trace_id", "ALTER TABLE trades ADD COLUMN trace_id TEXT NOT NULL DEFAULT ''"},
		{"decision_logs", "trace_id", "ALTER TABLE decision_logs ADD COLUMN trace_id TEXT NOT NULL DEFAULT ''"},
		{"auto_runs", "heartbeat_at", "ALTER TABLE auto_runs ADD COLUMN heartbeat_at TEXT NOT NULL DEFAULT ''"},
		{"auto_runs", "lease_owner", "ALTER TABLE auto_runs ADD COLUMN lease_owner TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn(c.table, c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(c.ddl); err != nil {
			return fmt.Errorf("add %s.%s: %w", c.table, c.name, err)
		}
	}
	if _, err := d.db.Exec(`CREATE TABLE IF NOT EXISTS trade_journal (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		trace_id TEXT NOT NULL DEFAULT '',
		date TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL DEFAULT '',
		side TEXT NOT NULL DEFAULT '',
		strategy_id TEXT NOT NULL DEFAULT '',
		thesis TEXT NOT NULL DEFAULT '',
		shares INTEGER NOT NULL DEFAULT 0,
		entry_price REAL NOT NULL DEFAULT 0,
		exit_price REAL NOT NULL DEFAULT 0,
		mfe REAL NOT NULL DEFAULT 0,
		mae REAL NOT NULL DEFAULT 0,
		pnl REAL NOT NULL DEFAULT 0,
		hold_days INTEGER NOT NULL DEFAULT 0,
		exit_reason TEXT NOT NULL DEFAULT '',
		outcome TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("create trade_journal: %w", err)
	}
	if _, err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_journal_user ON trade_journal(user_id, id DESC)`); err != nil {
		return err
	}
	if _, err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_journal_trace ON trade_journal(trace_id)`); err != nil {
		return err
	}
	// 同一用户同一时刻只允许一条 running 记录：把进程内锁升级为数据库级唯一约束。
	if _, err := d.db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_auto_runs_active ON auto_runs(user_id) WHERE status='running'`); err != nil {
		return fmt.Errorf("create auto_runs active index: %w", err)
	}
	return nil
}

// 所有加列操作幂等，重复启动不会报错。
func (d *DB) migrateV4() error {
	cols := []struct {
		table string
		name  string
		def   string
	}{
		{"ai_advice", "batch_id", "TEXT NOT NULL DEFAULT ''"},
		{"ai_advice", "source", "TEXT NOT NULL DEFAULT 'intraday'"},
		{"ai_advice", "priority", "INTEGER NOT NULL DEFAULT 0"},
		{"ai_advice", "expires_at", "TEXT"},
		{"ai_advice", "evidence_json", "TEXT NOT NULL DEFAULT '[]'"},
		{"ai_advice", "impact_json", "TEXT NOT NULL DEFAULT '{}'"},
		{"ai_advice", "decided_at", "TEXT"},
		{"ai_advice", "executed_at", "TEXT"},
		{"ai_advice", "reject_reason", "TEXT NOT NULL DEFAULT ''"},
		{"ai_advice", "outcome_pct", "REAL NOT NULL DEFAULT 0"},
		{"ai_advice", "outcome_status", "TEXT NOT NULL DEFAULT ''"},
		{"decision_logs", "mode", "TEXT NOT NULL DEFAULT ''"},
		{"decision_logs", "advice_id", "INTEGER NOT NULL DEFAULT 0"},
		{"decision_logs", "run_id", "INTEGER NOT NULL DEFAULT 0"},
		{"decision_logs", "status", "TEXT NOT NULL DEFAULT ''"},
		{"decision_logs", "risk_json", "TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn(c.table, c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(`ALTER TABLE ` + c.table + ` ADD COLUMN ` + c.name + ` ` + c.def); err != nil {
			return fmt.Errorf("add %s.%s: %w", c.table, c.name, err)
		}
	}
	// 旧建议补默认有效期：创建时间 + 30 分钟，统一为 RFC3339，避免与字符串比较时被误判过期。
	_, _ = d.db.Exec(`UPDATE ai_advice SET expires_at=strftime('%Y-%m-%dT%H:%M:%S+08:00', created_at, '+30 minutes')
		WHERE status='pending' AND (expires_at IS NULL OR expires_at='')`)
	_, _ = d.db.Exec(`UPDATE ai_advice SET expires_at=strftime('%Y-%m-%dT%H:%M:%S+08:00', expires_at)
		WHERE status='pending' AND expires_at IS NOT NULL AND expires_at<>'' AND instr(expires_at,'T')=0`)
	// 新列补完后再建索引，避免 v3 旧表在 schema 阶段因缺列失败。
	if _, err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_advice_expire ON ai_advice(user_id, status, expires_at)`); err != nil {
		return fmt.Errorf("create idx_advice_expire: %w", err)
	}
	// 升级后旧自动用户先暂停，必须重新确认授权，避免重启后无感自动交易。
	_, _ = d.db.Exec(`INSERT INTO auto_runtime(user_id,status,paused_reason,day,updated_at)
		SELECT u.id,'paused','版本升级后需重新确认授权','',datetime('now')
		FROM user_llm u WHERE u.mode='auto'
		AND NOT EXISTS(SELECT 1 FROM auto_runtime r WHERE r.user_id=u.id)`)
	return nil
}

// migrateV5 持久化持仓行情字段，修复重启后市值/MarketValue 归零。
func (d *DB) migrateV5() error {
	cols := []struct {
		name string
		def  string
	}{
		{"current_price", "REAL NOT NULL DEFAULT 0"},
		{"market_value", "REAL NOT NULL DEFAULT 0"},
		{"profit", "REAL NOT NULL DEFAULT 0"},
		{"profit_pct", "REAL NOT NULL DEFAULT 0"},
		{"today_buy_shares", "INTEGER NOT NULL DEFAULT 0"},
		{"today_buy_date", "TEXT NOT NULL DEFAULT ''"},
		{"stop_loss_triggered", "INTEGER NOT NULL DEFAULT 0"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn("positions", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(`ALTER TABLE positions ADD COLUMN ` + c.name + ` ` + c.def); err != nil {
			return fmt.Errorf("add positions.%s: %w", c.name, err)
		}
	}
	// 旧数据没有现价时先用成本价兜底，下一次行情刷新会覆盖。
	_, _ = d.db.Exec(`UPDATE positions SET current_price=avg_cost WHERE current_price<=0 AND avg_cost>0`)
	_, _ = d.db.Exec(`UPDATE positions SET market_value=shares*current_price WHERE market_value<=0 AND current_price>0`)
	return nil
}

// migrateV77Positions 持久化分批止盈阶段，避免重启后重复卖出同一段仓位。
func (d *DB) migrateV77Positions() error {
	ok, err := d.hasColumn("positions", "take_stage")
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	if _, err := d.db.Exec(`ALTER TABLE positions ADD COLUMN take_stage INTEGER NOT NULL DEFAULT 0`); err != nil {
		return fmt.Errorf("add positions.take_stage: %w", err)
	}
	return nil
}

// migrateV724PositionCounts 持久化策略加仓/趋势减仓次数，避免重启或轮询重复触发。
func (d *DB) migrateV724PositionCounts() error {
	for _, c := range []struct{ name, def string }{
		{"add_count", "INTEGER NOT NULL DEFAULT 0"},
		{"reduce_count", "INTEGER NOT NULL DEFAULT 0"},
	} {
		ok, err := d.hasColumn("positions", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(`ALTER TABLE positions ADD COLUMN ` + c.name + ` ` + c.def); err != nil {
			return fmt.Errorf("add positions.%s: %w", c.name, err)
		}
	}
	return nil
}

// migrateV6 用户级自选股，替代全局 config.Watchlist，避免会员互相覆盖。
func (d *DB) migrateV6() error {
	_, err := d.db.Exec(`CREATE TABLE IF NOT EXISTS user_watchlist (
		user_id INTEGER NOT NULL,
		code TEXT NOT NULL,
		created_at TEXT NOT NULL,
		PRIMARY KEY(user_id, code)
	)`)
	if err != nil {
		return fmt.Errorf("create user_watchlist: %w", err)
	}
	_, err = d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_user_watchlist_user ON user_watchlist(user_id)`)
	if err != nil {
		return err
	}
	for _, col := range []struct {
		name string
		sql  string
	}{
		{"token_version", `ALTER TABLE users ADD COLUMN token_version INTEGER NOT NULL DEFAULT 0`},
		{"watchlist_initialized", `ALTER TABLE users ADD COLUMN watchlist_initialized INTEGER NOT NULL DEFAULT 0`},
	} {
		ok, err := d.hasColumn("users", col.name)
		if err != nil {
			return err
		}
		if !ok {
			if _, err := d.db.Exec(col.sql); err != nil {
				return fmt.Errorf("add users.%s: %w", col.name, err)
			}
		}
	}
	return nil
}

// migrateV46 管理端观测、审计与受控运营所需的结构。
// 所有操作幂等；已有库只补列/建表，不重建业务表。
func (d *DB) migrateV46() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS admin_user_notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			kind TEXT NOT NULL DEFAULT 'note',
			content TEXT NOT NULL,
			created_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_admin_notes_user ON admin_user_notes(user_id, id DESC)`,
		`CREATE TABLE IF NOT EXISTS user_login_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL DEFAULT 0,
			username TEXT NOT NULL DEFAULT '',
			success INTEGER NOT NULL DEFAULT 0,
			ip TEXT NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			reason TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_login_events_user ON user_login_events(user_id, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_login_events_time ON user_login_events(created_at)`,
		`CREATE TABLE IF NOT EXISTS admin_alerts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			level TEXT NOT NULL DEFAULT 'warn',
			category TEXT NOT NULL DEFAULT 'system',
			title TEXT NOT NULL,
			detail TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'open',
			created_at TEXT NOT NULL,
			resolved_at TEXT,
			resolved_by TEXT NOT NULL DEFAULT '',
			resolve_note TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_admin_alerts_status ON admin_alerts(status, id DESC)`,
		`CREATE TABLE IF NOT EXISTS admin_jobs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'queued',
			progress INTEGER NOT NULL DEFAULT 0,
			total INTEGER NOT NULL DEFAULT 0,
			message TEXT NOT NULL DEFAULT '',
			result_json TEXT NOT NULL DEFAULT '{}',
			created_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			started_at TEXT,
			finished_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_admin_jobs_time ON admin_jobs(id DESC)`,
		`CREATE TABLE IF NOT EXISTS rank_anomaly_reviews (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date TEXT NOT NULL,
			user_id INTEGER NOT NULL,
			code TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			note TEXT NOT NULL DEFAULT '',
			reviewed_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE(date, user_id, code)
		)`,
		`CREATE TABLE IF NOT EXISTS rank_settle_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'success',
			rows INTEGER NOT NULL DEFAULT 0,
			message TEXT NOT NULL DEFAULT '',
			created_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS admin_config_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			version INTEGER NOT NULL,
			config_json TEXT NOT NULL,
			changed_by TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_config_versions ON admin_config_versions(id DESC)`,
	}
	for _, q := range stmts {
		if _, err := d.db.Exec(q); err != nil {
			return fmt.Errorf("v4.6 schema: %w", err)
		}
	}
	cols := []struct {
		table string
		name  string
		def   string
	}{
		{"audit_logs", "actor_id", "INTEGER NOT NULL DEFAULT 0"},
		{"audit_logs", "target_user_id", "INTEGER NOT NULL DEFAULT 0"},
		{"audit_logs", "resource", "TEXT NOT NULL DEFAULT ''"},
		{"audit_logs", "severity", "TEXT NOT NULL DEFAULT 'info'"},
		{"audit_logs", "result", "TEXT NOT NULL DEFAULT 'ok'"},
		{"audit_logs", "before_json", "TEXT NOT NULL DEFAULT ''"},
		{"audit_logs", "after_json", "TEXT NOT NULL DEFAULT ''"},
		{"audit_logs", "request_id", "TEXT NOT NULL DEFAULT ''"},
		{"audit_logs", "ip", "TEXT NOT NULL DEFAULT ''"},
		{"audit_logs", "user_agent", "TEXT NOT NULL DEFAULT ''"},
		{"system_logs", "resolved_at", "TEXT"},
		{"system_logs", "resolved_by", "TEXT NOT NULL DEFAULT ''"},
		{"system_logs", "resolve_note", "TEXT NOT NULL DEFAULT ''"},
		{"pending_orders", "frozen_cash", "REAL NOT NULL DEFAULT 0"},
		{"pending_orders", "frozen_shares", "INTEGER NOT NULL DEFAULT 0"},
		{"pending_orders", "decision_id", "INTEGER NOT NULL DEFAULT 0"},
		{"pending_orders", "source", "TEXT NOT NULL DEFAULT ''"},
		{"trades", "decision_id", "INTEGER NOT NULL DEFAULT 0"},
		{"trades", "order_id", "INTEGER NOT NULL DEFAULT 0"},
		{"trades", "source", "TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range cols {
		ok, err := d.hasColumn(c.table, c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := d.db.Exec(`ALTER TABLE ` + c.table + ` ADD COLUMN ` + c.name + ` ` + c.def); err != nil {
			return fmt.Errorf("add %s.%s: %w", c.table, c.name, err)
		}
	}
	_, _ = d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_audit_target ON audit_logs(target_user_id, id DESC)`)
	_, _ = d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_trades_order ON trades(order_id)`)
	// v4.6 之前的历史成交没有来源字段，统一标记 legacy，避免被误判为“无链路成交”。
	_, _ = d.db.Exec(`UPDATE trades SET source='legacy' WHERE COALESCE(source,'')='' AND substr(time,1,10)<'2026-12-07'`)
	_, _ = d.db.Exec(`UPDATE pending_orders SET source='legacy' WHERE COALESCE(source,'')='' AND substr(created_at,1,10)<'2026-12-07'`)
	// 手动交易已下线：终止遗留未成交挂单（保留历史行做审计），并把历史 manual 模式迁移为 advise。
	_, _ = d.db.Exec(`UPDATE pending_orders SET status='cancelled', frozen_cash=0, frozen_shares=0,
		reason=COALESCE(reason,'')||'；手动交易下线自动撤销' WHERE status='pending'`)
	_, _ = d.db.Exec(`UPDATE user_llm SET mode='advise' WHERE mode='manual'`)
	// 旧版异常标记按“百分数点”直接与 0.20 比较，导致 0.42% 被误判为异常。
	// 迁移只清理历史误标，不再每次启动重算全部榜单，避免覆盖按当前配置生成的新结果。
	_, _ = d.db.Exec(`UPDATE daily_rankings SET abnormal=0 WHERE abnormal=1 AND abs(COALESCE(day_return,0))<=20`)
	return nil
}

func (d *DB) hasColumn(table, col string) (bool, error) {
	rows, err := d.db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == col {
			return true, nil
		}
	}
	return false, rows.Err()
}

// migrateV2 检测旧单账户结构并迁移为多租户结构
func (d *DB) migrateV2() error {
	exists, hasUserCol, err := d.tableState("accounts")
	if err != nil {
		return err
	}
	if !exists || hasUserCol {
		return nil // 新库或已是 v3
	}
	log.Printf("[迁移] 检测到 v2 单账户结构，开始迁移到 v3 多租户…")
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range v2Tables {
		ok, _, err := d.tableState(t)
		if err != nil {
			return err
		}
		if ok {
			if _, err := tx.Exec(`ALTER TABLE ` + t + ` RENAME TO ` + t + `_v2`); err != nil {
				return fmt.Errorf("rename %s: %w", t, err)
			}
		}
	}
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	// 账户
	if exists, _, _ := d.tableStateTx(tx, "accounts_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO accounts(user_id,cash,total_cost,invested_capital,initial_capital,created_at,updated_at)
			SELECT 1,cash,total_cost,invested_capital,invested_capital,created_at,updated_at FROM accounts_v2 WHERE id=1`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "positions_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO positions(user_id,code,name,shares,avg_cost,buy_date,high_since_buy)
			SELECT 1,code,name,shares,avg_cost,buy_date,0 FROM positions_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "trades_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO trades(user_id,code,name,side,shares,price,amount,commission,stamp_tax,reason,time)
			SELECT 1,code,name,side,shares,price,amount,commission,stamp_tax,reason,time FROM trades_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "ledger_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json)
			SELECT 1,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json FROM ledger_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "fund_flows_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO fund_flows(user_id,type,amount,balance,reason,created_at)
			SELECT 1,type,amount,balance,reason,created_at FROM fund_flows_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "pending_orders_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO pending_orders(user_id,code,name,side,shares,limit_price,reason,status,created_at,filled_at)
			SELECT 1,code,name,side,shares,limit_price,reason,status,created_at,filled_at FROM pending_orders_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "decision_logs_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO decision_logs(user_id,date,code,name,action,shares,price,score,signals_json,reason,llm_comment,player_override,executed,created_at)
			SELECT 1,date,code,name,action,shares,price,score,signals_json,reason,llm_comment,player_override,executed,created_at FROM decision_logs_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "notify_logs_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO notify_logs(user_id,channel,title,content,status,detail,created_at)
			SELECT 1,channel,title,content,status,detail,created_at FROM notify_logs_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "audit_logs_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO audit_logs(user_id,user,action,detail,created_at)
			SELECT 1,user,action,detail,created_at FROM audit_logs_v2`); err != nil {
			return err
		}
	}
	if exists, _, _ := d.tableStateTx(tx, "evolve_logs_v2"); exists {
		if _, err := tx.Exec(`INSERT INTO evolve_logs(user_id,date,summary,accepted,applied,created_at)
			SELECT 1,date,summary,accepted,applied,created_at FROM evolve_logs_v2`); err != nil {
			return err
		}
	}
	for _, t := range v2Tables {
		ok, _, _ := d.tableStateTx(tx, t+"_v2")
		if ok {
			if _, err := tx.Exec(`DROP TABLE ` + t + `_v2`); err != nil {
				return err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("[迁移] v2 → v3 完成，历史数据归属 admin(user_id=1)")
	return nil
}

func (d *DB) tableState(name string) (exists bool, hasUserCol bool, err error) {
	rows, err := d.db.Query(`PRAGMA table_info(` + name + `)`)
	if err != nil {
		return false, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var cname, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &cname, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, false, err
		}
		exists = true
		if cname == "user_id" {
			hasUserCol = true
		}
	}
	return exists, hasUserCol, rows.Err()
}

func (d *DB) tableStateTx(tx *sql.Tx, name string) (exists bool, hasUserCol bool, err error) {
	rows, err := tx.Query(`PRAGMA table_info(` + name + `)`)
	if err != nil {
		return false, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var cname, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &cname, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, false, err
		}
		exists = true
		if cname == "user_id" {
			hasUserCol = true
		}
	}
	return exists, hasUserCol, rows.Err()
}

// Close 关闭数据库
func (d *DB) Close() error { return d.db.Close() }

// Path 返回数据库文件路径（备份用）
func (d *DB) Path() string {
	var seq int
	var name, file string
	_ = d.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &file)
	return file
}

// Checkpoint 将 WAL 合并回主库，供备份/停机使用。
func (d *DB) Checkpoint() error {
	_, err := d.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}

// User 返回绑定用户的数据访问对象
// DB 暴露底层 *sql.DB（测试与运维脚本使用）
func (d *DB) DB() *sql.DB { return d.db }

// User 返回绑定用户的数据访问
func (d *DB) User(uid int64) *UserStore { return &UserStore{db: d, uid: uid} }

// User 返回绑定用户的数据访问

// ---- 用户 ----

// CreateUser 创建会员
func (d *DB) CreateUser(username, passwordHash, salt, nickname, avatar, role string) (*model.User, error) {
	return d.createUser(username, passwordHash, salt, nickname, avatar, role, 0)
}

// CreateMemberWithInitialCapital 在一个事务内创建会员并发放初始资金。
// 初始资金同时计入现金、累计投入与初始本金，并记录一条初始注资流水。
func (d *DB) CreateMemberWithInitialCapital(username, passwordHash, salt, nickname, avatar string, initialCapital float64) (*model.User, error) {
	if initialCapital < 0 {
		initialCapital = 0
	}
	return d.createUser(username, passwordHash, salt, nickname, avatar, "member", initialCapital)
}

func (d *DB) createUser(username, passwordHash, salt, nickname, avatar, role string, initialCapital float64) (*model.User, error) {
	now := time.Now()
	tx, err := d.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO users(username,password_hash,salt,nickname,avatar,role,status,risk_level,created_at)
		VALUES(?,?,?,?,?,?,'active','balanced',?)`,
		strings.ToLower(strings.TrimSpace(username)), passwordHash, salt, nickname, avatar, role, now.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	if role != "member" {
		initialCapital = 0
	}
	stamp := now.Format(time.RFC3339)
	if _, err := tx.Exec(`INSERT INTO accounts(user_id,cash,total_cost,invested_capital,initial_capital,created_at,updated_at)
		VALUES(?,?,0,?,?,?,?) ON CONFLICT(user_id) DO NOTHING`,
		id, initialCapital, initialCapital, initialCapital, stamp, stamp); err != nil {
		return nil, err
	}
	if initialCapital > 0 {
		if _, err := tx.Exec(`INSERT INTO fund_flows(user_id,type,amount,balance,reason,created_at) VALUES(?,?,?,?,?,?)`,
			id, "deposit", initialCapital, initialCapital, "新用户初始资金", stamp); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(`INSERT INTO user_llm(user_id,provider,web_search,updated_at) VALUES(?,'',0,?) ON CONFLICT(user_id) DO NOTHING`, id, stamp); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return d.GetUserByID(id)
}

// GetUserByUsername 按用户名查询
func (d *DB) GetUserByUsername(username string) (*model.User, error) {
	return d.scanUser(d.db.QueryRow(`SELECT id,username,password_hash,salt,nickname,avatar,role,status,risk_level,created_at,last_login_at
		FROM users WHERE username=?`, strings.ToLower(strings.TrimSpace(username))))
}

// GetUserByID 按 ID 查询
func (d *DB) GetUserByID(id int64) (*model.User, error) {
	return d.scanUser(d.db.QueryRow(`SELECT id,username,password_hash,salt,nickname,avatar,role,status,risk_level,created_at,last_login_at
		FROM users WHERE id=?`, id))
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (d *DB) scanUser(row rowScanner) (*model.User, error) {
	u := &model.User{}
	var created string
	var last sql.NullString
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Salt, &u.Nickname, &u.Avatar,
		&u.Role, &u.Status, &u.RiskLevel, &created, &last); err != nil {
		return nil, err
	}
	u.CreatedAt = mustParseTime(created)
	if last.Valid {
		t := mustParseTime(last.String)
		u.LastLoginAt = &t
	}
	return u, nil
}

// ListUsers 全部账号（含管理员），仅用于登录、管理员保护和初始化。
func (d *DB) ListUsers() []model.User {
	return d.listUsers(`SELECT id,username,password_hash,salt,nickname,avatar,role,status,risk_level,created_at,last_login_at
		FROM users ORDER BY id`)
}

// ListMembers 游戏会员（不含管理员和已注销账号），用于玩家可见数据与游戏调度。
func (d *DB) ListMembers() []model.User {
	return d.listUsers(`SELECT id,username,password_hash,salt,nickname,avatar,role,status,risk_level,created_at,last_login_at
		FROM users WHERE COALESCE(role,'') <> 'admin' AND status<>'deleted' ORDER BY id`)
}

func (d *DB) listUsers(query string) []model.User {
	rows, err := d.db.Query(query)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.User
	for rows.Next() {
		u := model.User{}
		var created string
		var last sql.NullString
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Salt, &u.Nickname, &u.Avatar,
			&u.Role, &u.Status, &u.RiskLevel, &created, &last); err != nil {
			continue
		}
		u.CreatedAt = mustParseTime(created)
		if last.Valid {
			t := mustParseTime(last.String)
			u.LastLoginAt = &t
		}
		out = append(out, u)
	}
	return out
}

// LoadAllAudit 返回全站最近 n 条审计日志，仅用于管理端。
func (d *DB) LoadAllAudit(n int) []model.AuditLog {
	if n <= 0 || n > 500 {
		n = 100
	}
	rows, err := d.db.Query(`SELECT id,user,action,detail,created_at FROM audit_logs ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		log.Printf("all audit query: %v", err)
		return []model.AuditLog{}
	}
	defer rows.Close()
	list := []model.AuditLog{}
	for rows.Next() {
		var l model.AuditLog
		var ts string
		if err := rows.Scan(&l.ID, &l.User, &l.Action, &l.Detail, &ts); err != nil {
			continue
		}
		l.CreatedAt = mustParseTime(ts)
		list = append(list, l)
	}
	return list
}

// CountUsers 全部账号数（含管理员），用于初始化和最后管理员保护。
func (d *DB) CountUsers() int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM users`).Scan(&n)
	return n
}

// CountMembers 游戏会员数（不含管理员和已注销账号），用于注册上限和玩家可见统计。
func (d *DB) CountMembers() int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM users WHERE COALESCE(role,'') <> 'admin' AND status<>'deleted'`).Scan(&n)
	return n
}

// UpdateUserProfile 更新昵称/头像/风险偏好
func (d *DB) UpdateUserProfile(uid int64, nickname, avatar, risk string) error {
	_, err := d.db.Exec(`UPDATE users SET nickname=?,avatar=?,risk_level=? WHERE id=?`, nickname, avatar, risk, uid)
	return err
}

// UpdateUserAccount 管理端更新账号资料（用户名/昵称/头像/风险偏好）。
// 用户名冲突时返回可直接展示给管理员的错误。
func (d *DB) UpdateUserAccount(uid int64, username, nickname, avatar, risk string) error {
	res, err := d.db.Exec(`UPDATE users SET username=?,nickname=?,avatar=?,risk_level=? WHERE id=?`,
		username, nickname, avatar, risk, uid)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return fmt.Errorf("用户名已存在")
		}
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("用户不存在")
	}
	return nil
}

// RecentTrades 返回指定用户最近 n 条交易（倒序，管理端详情用）。
func (d *DB) RecentTrades(uid int64, limit int) []model.Trade {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := d.db.Query(`SELECT code,name,side,shares,price,amount,commission,stamp_tax,COALESCE(transfer_fee,0),
		COALESCE(cost_basis,0),COALESCE(realized_pnl,0),COALESCE(trace_id,''),reason,time
		FROM trades WHERE user_id=? ORDER BY id DESC LIMIT ?`, uid, limit)
	if err != nil {
		return []model.Trade{}
	}
	defer rows.Close()
	out := make([]model.Trade, 0, limit)
	for rows.Next() {
		var t model.Trade
		var ts string
		if err := rows.Scan(&t.Code, &t.Name, &t.Side, &t.Shares, &t.Price, &t.Amount,
			&t.Commission, &t.StampTax, &t.TransferFee, &t.CostBasis, &t.RealizedPnL, &t.TraceID, &t.Reason, &ts); err != nil {
			continue
		}
		t.Time = mustParseTime(ts)
		out = append(out, t)
	}
	return out
}

// UpdateUserPassword 重置密码
func (d *DB) UpdateUserPassword(uid int64, hash, salt string) error {
	_, err := d.db.Exec(`UPDATE users SET password_hash=?,salt=? WHERE id=?`, hash, salt, uid)
	return err
}

// UpdateUserPasswordAndBumpTokenVersion 在同一事务内更新密码并递增令牌版本，
// 避免出现“密码已改但旧令牌仍有效”的中间状态。
func (d *DB) UpdateUserPasswordAndBumpTokenVersion(uid int64, hash, salt string) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE users SET password_hash=?,salt=?,token_version=token_version+1 WHERE id=?`, hash, salt, uid)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("用户不存在")
	}
	return tx.Commit()
}

// SetUserStatus 启用/禁用
func (d *DB) SetUserStatus(uid int64, status string) error {
	_, err := d.db.Exec(`UPDATE users SET status=? WHERE id=?`, status, uid)
	return err
}

// SetUserRole 设置角色
func (d *DB) SetUserRole(uid int64, role string) error {
	_, err := d.db.Exec(`UPDATE users SET role=? WHERE id=?`, role, uid)
	return err
}

// TouchLogin 记录登录时间
func (d *DB) TouchLogin(uid int64) {
	_, _ = d.db.Exec(`UPDATE users SET last_login_at=? WHERE id=?`, time.Now().Format(time.RFC3339), uid)
}

// ---- 用户级 LLM ----

// LoadUserLLM 读取用户模型配置（API Key 已解密）
func (d *DB) LoadUserLLM(uid int64) model.UserLLM {
	u := model.UserLLM{UserID: uid, Mode: "advise"}
	var enabled, ws int
	var enc, updated string
	var temp, topP sql.NullFloat64
	err := d.db.QueryRow(`SELECT enabled,provider,base_url,api_key_enc,model_deep,daily_budget,mode,web_search,selected_model_id,
		COALESCE(reasoning_effort,''),COALESCE(max_tokens,0),temperature,top_p,updated_at
		FROM user_llm WHERE user_id=?`, uid).
		Scan(&enabled, &u.Provider, &u.BaseURL, &enc, &u.ModelDeep, &u.DailyBudget, &u.Mode, &ws, &u.SelectedModelID,
			&u.ReasoningEffort, &u.MaxTokens, &temp, &topP, &updated)
	if err != nil {
		return u
	}
	u.Enabled = enabled == 1
	u.WebSearch = ws == 1
	u.APIKey = d.DecryptSecret(enc)
	u.HasKey = u.APIKey != ""
	u.Temperature = nullFloatPtr(temp)
	u.TopP = nullFloatPtr(topP)
	u.UpdatedAt = mustParseTime(updated)
	if u.Mode == "" {
		u.Mode = "advise"
	}
	return u
}

func nullFloatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

func floatPtrArg(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

// SaveUserLLM 保存用户模型配置
func (d *DB) SaveUserLLM(u model.UserLLM) error {
	enc := d.EncryptSecret(u.APIKey)
	b := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	_, err := d.db.Exec(`INSERT INTO user_llm(user_id,enabled,provider,base_url,api_key_enc,model_deep,daily_budget,mode,web_search,selected_model_id,
		reasoning_effort,max_tokens,temperature,top_p,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET enabled=excluded.enabled,provider=excluded.provider,base_url=excluded.base_url,
		api_key_enc=excluded.api_key_enc,
		model_deep=excluded.model_deep,daily_budget=excluded.daily_budget,
		mode=excluded.mode,web_search=excluded.web_search,selected_model_id=excluded.selected_model_id,
		reasoning_effort=excluded.reasoning_effort,max_tokens=excluded.max_tokens,
		temperature=excluded.temperature,top_p=excluded.top_p,updated_at=excluded.updated_at`,
		u.UserID, b(u.Enabled), u.Provider, u.BaseURL, enc, u.ModelDeep, u.DailyBudget, u.Mode, b(u.WebSearch), u.SelectedModelID,
		u.ReasoningEffort, u.MaxTokens, floatPtrArg(u.Temperature), floatPtrArg(u.TopP), time.Now().Format(time.RFC3339))
	return err
}

// SetUserLLMSelection 仅更新玩家的模型选择偏好，不触碰模型配置/凭据。
func (d *DB) SetUserLLMSelection(uid int64, selected string) error {
	_, err := d.db.Exec(`INSERT INTO user_llm(user_id,selected_model_id,updated_at) VALUES(?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET selected_model_id=excluded.selected_model_id,updated_at=excluded.updated_at`,
		uid, selected, time.Now().Format(time.RFC3339))
	if err != nil {
		return err
	}
	if id, ok := model.UserPersonalLLMID(selected); ok {
		if m, found := d.GetUserPersonalLLM(uid, id); found {
			_ = d.syncLegacyPersonal(uid, m)
		}
	}
	return nil
}

// ---- 会员多模型（自建模型目录） ----

// ListUserPersonalLLMs 列出会员保存的全部自建模型（API Key 已解密）。
func (d *DB) ListUserPersonalLLMs(uid int64) []model.UserPersonalLLM {
	rows, err := d.db.Query(`SELECT id,user_id,name,provider,base_url,api_key_enc,model_deep,daily_budget,web_search,enabled,
		COALESCE(reasoning_effort,''),COALESCE(max_tokens,0),temperature,top_p,updated_at
		FROM user_llm_models WHERE user_id=? ORDER BY id ASC`, uid)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]model.UserPersonalLLM, 0)
	for rows.Next() {
		var m model.UserPersonalLLM
		var enc, updated string
		var ws, enabled int
		var temp, topP sql.NullFloat64
		if err := rows.Scan(&m.ID, &m.UserID, &m.Name, &m.Provider, &m.BaseURL, &enc, &m.ModelDeep, &m.DailyBudget, &ws, &enabled,
			&m.ReasoningEffort, &m.MaxTokens, &temp, &topP, &updated); err != nil {
			continue
		}
		m.Temperature = nullFloatPtr(temp)
		m.TopP = nullFloatPtr(topP)
		m.APIKey = d.DecryptSecret(enc)
		m.HasKey = m.APIKey != ""
		m.WebSearch = ws == 1
		m.Enabled = enabled == 1
		m.UpdatedAt = mustParseTime(updated)
		out = append(out, m)
	}
	return out
}

// GetUserPersonalLLM 按 id 读取会员自建模型；必须属于该会员。
func (d *DB) GetUserPersonalLLM(uid, id int64) (model.UserPersonalLLM, bool) {
	if id <= 0 {
		return model.UserPersonalLLM{}, false
	}
	for _, m := range d.ListUserPersonalLLMs(uid) {
		if m.ID == id {
			return m, true
		}
	}
	return model.UserPersonalLLM{}, false
}

// SaveUserPersonalLLM 新增/更新会员自建模型；更新时空 Key 或掩码保留原 Key。
func (d *DB) SaveUserPersonalLLM(uid int64, m model.UserPersonalLLM) (int64, error) {
	m.UserID = uid
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		m.Name = strings.TrimSpace(m.ModelDeep)
	}
	if m.Name == "" {
		m.Name = "我的模型"
	}
	if m.ID > 0 {
		old, ok := d.GetUserPersonalLLM(uid, m.ID)
		if !ok {
			return 0, fmt.Errorf("模型不存在或无权操作")
		}
		if strings.TrimSpace(m.APIKey) == "" || strings.TrimSpace(m.APIKey) == "******" {
			m.APIKey = old.APIKey
		}
		m.HasKey = strings.TrimSpace(m.APIKey) != ""
		_, err := d.db.Exec(`UPDATE user_llm_models SET name=?,provider=?,base_url=?,api_key_enc=?,model_deep=?,
			daily_budget=?,web_search=?,enabled=?,reasoning_effort=?,max_tokens=?,temperature=?,top_p=?,updated_at=? WHERE id=? AND user_id=?`,
			m.Name, m.Provider, m.BaseURL, d.EncryptSecret(m.APIKey), m.ModelDeep,
			m.DailyBudget, boolInt(m.WebSearch), boolInt(m.Enabled),
			m.ReasoningEffort, m.MaxTokens, floatPtrArg(m.Temperature), floatPtrArg(m.TopP),
			time.Now().Format(time.RFC3339), m.ID, uid)
		if err != nil {
			return 0, err
		}
		var selected string
		_ = d.db.QueryRow(`SELECT COALESCE(selected_model_id,'') FROM user_llm WHERE user_id=?`, uid).Scan(&selected)
		if selected == model.UserPersonalLLMSelection(m.ID) || (selected == "self" && m.Enabled) {
			_ = d.syncLegacyPersonal(uid, m)
		}
		return m.ID, nil
	}
	res, err := d.db.Exec(`INSERT INTO user_llm_models(user_id,name,provider,base_url,api_key_enc,model_deep,
		daily_budget,web_search,enabled,reasoning_effort,max_tokens,temperature,top_p,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		uid, m.Name, m.Provider, m.BaseURL, d.EncryptSecret(m.APIKey), m.ModelDeep,
		m.DailyBudget, boolInt(m.WebSearch), boolInt(m.Enabled),
		m.ReasoningEffort, m.MaxTokens, floatPtrArg(m.Temperature), floatPtrArg(m.TopP),
		time.Now().Format(time.RFC3339), time.Now().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

// DeleteUserPersonalLLM 删除会员自建模型；若它是当前选择，重置为平台默认。
func (d *DB) DeleteUserPersonalLLM(uid, id int64) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var selected string
	_ = tx.QueryRow(`SELECT COALESCE(selected_model_id,'') FROM user_llm WHERE user_id=?`, uid).Scan(&selected)
	if _, err := tx.Exec(`DELETE FROM user_llm_models WHERE id=? AND user_id=?`, id, uid); err != nil {
		return err
	}
	if selected == model.UserPersonalLLMSelection(id) || selected == "self" {
		if _, err := tx.Exec(`UPDATE user_llm SET selected_model_id='', enabled=0, provider='', base_url='', api_key_enc='',
			model_deep='', daily_budget=0, web_search=0, updated_at=? WHERE user_id=?`,
			time.Now().Format(time.RFC3339), uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// syncLegacyPersonal 把当前选中的自建模型镜像到旧 user_llm 列，兼容管理端统计与旧接口展示；
// 模型目录本身仍以 user_llm_models 为准。
func (d *DB) syncLegacyPersonal(uid int64, m model.UserPersonalLLM) error {
	_, err := d.db.Exec(`UPDATE user_llm SET enabled=?,provider=?,base_url=?,api_key_enc=?,model_deep=?,
		daily_budget=?,web_search=?,reasoning_effort=?,max_tokens=?,temperature=?,top_p=?,updated_at=? WHERE user_id=?`,
		boolInt(m.Enabled), m.Provider, m.BaseURL, d.EncryptSecret(m.APIKey), m.ModelDeep, m.DailyBudget,
		boolInt(m.WebSearch), m.ReasoningEffort, m.MaxTokens, floatPtrArg(m.Temperature), floatPtrArg(m.TopP),
		time.Now().Format(time.RFC3339), uid)
	return err
}

// LoadUserLLMForSelection 读取用户模型选择并解析当前可用的自建模型快照。
// 选择为 self:<id> 时取对应启用模型；self 兼容旧版取第一个启用模型；平台/默认选择时
// 也保留第一个启用自建模型作为平台不可用时的回退。配置全部来自用户已保存的数据，不注入默认值。
func (d *DB) LoadUserLLMForSelection(uid int64) model.UserLLM {
	u := d.LoadUserLLM(uid)
	models := d.ListUserPersonalLLMs(uid)
	var fallback *model.UserPersonalLLM
	var selected *model.UserPersonalLLM
	selectedID, hasSelectedID := model.UserPersonalLLMID(u.SelectedModelID)
	for i := range models {
		m := &models[i]
		if !m.Enabled || strings.TrimSpace(m.Provider) == "" || strings.TrimSpace(m.BaseURL) == "" ||
			strings.TrimSpace(m.ModelDeep) == "" || strings.TrimSpace(m.APIKey) == "" {
			continue
		}
		if fallback == nil {
			fallback = m
		}
		if hasSelectedID && m.ID == selectedID {
			selected = m
		}
		if !hasSelectedID && strings.TrimSpace(u.SelectedModelID) == "self" && selected == nil {
			selected = m
		}
	}
	chosen := selected
	if chosen == nil {
		chosen = fallback
	}
	if chosen != nil {
		u.Enabled = true
		u.Provider = chosen.Provider
		u.BaseURL = chosen.BaseURL
		u.APIKey = chosen.APIKey
		u.HasKey = chosen.APIKey != ""
		u.ModelDeep = chosen.ModelDeep
		u.DailyBudget = chosen.DailyBudget
		u.WebSearch = chosen.WebSearch
		u.ReasoningEffort = chosen.ReasoningEffort
		u.MaxTokens = chosen.MaxTokens
		u.Temperature = chosen.Temperature
		u.TopP = chosen.TopP
		u.PersonalModelID = model.UserPersonalLLMSelection(chosen.ID)
		u.PersonalModelName = chosen.Name
	}
	return u
}

// migrateV716UserPersonalModels 把旧版单模型配置迁移为会员多模型目录的首条记录。
// 只在用户尚无个人模型行时执行，并保持已保存的模型/凭据，不写入任何默认模型。
func (d *DB) migrateV716UserPersonalModels() error {
	rows, err := d.db.Query(`SELECT user_id,provider,base_url,api_key_enc,model_deep,daily_budget,web_search,enabled,selected_model_id,updated_at
		FROM user_llm WHERE provider<>'' OR base_url<>'' OR api_key_enc<>'' OR model_deep<>''`)
	if err != nil {
		return err
	}
	type legacyRow struct {
		uid                               int64
		provider, baseURL, enc, modelDeep string
		budget                            float64
		webSearch, enabled                int
		selected, updated                 string
	}
	var list []legacyRow
	for rows.Next() {
		var r legacyRow
		if err := rows.Scan(&r.uid, &r.provider, &r.baseURL, &r.enc, &r.modelDeep, &r.budget, &r.webSearch, &r.enabled, &r.selected, &r.updated); err != nil {
			continue
		}
		list = append(list, r)
	}
	_ = rows.Close()
	for _, r := range list {
		var count int
		if err := d.db.QueryRow(`SELECT COUNT(1) FROM user_llm_models WHERE user_id=?`, r.uid).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		name := strings.TrimSpace(r.modelDeep)
		if name == "" {
			name = "我的模型"
		}
		res, err := d.db.Exec(`INSERT INTO user_llm_models(user_id,name,provider,base_url,api_key_enc,model_deep,
			daily_budget,web_search,enabled,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			r.uid, name, r.provider, r.baseURL, r.enc, r.modelDeep, r.budget, r.webSearch, r.enabled, r.updated, r.updated)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		if id > 0 && strings.TrimSpace(r.selected) == "self" {
			if _, err := d.db.Exec(`UPDATE user_llm SET selected_model_id=? WHERE user_id=?`, model.UserPersonalLLMSelection(id), r.uid); err != nil {
				return err
			}
		}
	}
	return nil
}

// migrateV715UserModelSelection 增加用户模型选择列；仅在首次加列时把既有已配置自接模型的用户
// 标记为 selected_model_id='self'，保持升级前“个人模型覆盖平台模型”的实际行为，不覆盖之后显式保存的选择。
func (d *DB) migrateV715UserModelSelection() error {
	ok, err := d.hasColumn("user_llm", "selected_model_id")
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	if _, err := d.db.Exec(`ALTER TABLE user_llm ADD COLUMN selected_model_id TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	_, err = d.db.Exec(`UPDATE user_llm SET selected_model_id='self'
		WHERE enabled=1 AND provider<>'' AND base_url<>'' AND api_key_enc<>'' AND model_deep<>''`)
	return err
}

// SetUserMode 仅切换决策模式
func (d *DB) SetUserMode(uid int64, mode string) error {
	_, err := d.db.Exec(`UPDATE user_llm SET mode=?,updated_at=? WHERE user_id=?`, mode, time.Now().Format(time.RFC3339), uid)
	return err
}

// ---- 账户（全局视图，管理端使用） ----

// AccountSnapshot 读取某用户资产快照（用于排行榜）
func (d *DB) AccountSnapshot(uid int64) (cash float64, equity float64, positions int) {
	_ = d.db.QueryRow(`SELECT cash FROM accounts WHERE user_id=?`, uid).Scan(&cash)
	var mv float64
	_ = d.db.QueryRow(`SELECT COALESCE(SUM(CASE WHEN market_value>0 THEN market_value ELSE shares*avg_cost END),0) FROM positions WHERE user_id=?`, uid).Scan(&mv)
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM positions WHERE user_id=?`, uid).Scan(&positions)
	return cash, cash + mv, positions
}

// ---- 排行榜 ----

// ReplaceRankings 覆盖某日榜单
func (d *DB) ReplaceRankings(date string, rows []model.RankRow) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM daily_rankings WHERE date=?`, date); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := tx.Exec(`INSERT INTO daily_rankings(date,user_id,equity,prev_equity,net_flow,day_pnl,day_return,trades_count,rank,abnormal)
			VALUES(?,?,?,?,?,?,?,?,?,?)`, date, r.UserID, r.Equity, r.PrevEquity, r.NetFlow, r.DayPnL, r.DayReturn, r.Trades, r.Rank, boolInt(r.Abnormal)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LoadRankings 读取某日榜单
func (d *DB) LoadRankings(date string, limit int) []model.RankRow {
	if limit <= 0 {
		limit = 100
	}
	rows, err := d.db.Query(`SELECT r.date,r.user_id,COALESCE(u.nickname,u.username),COALESCE(u.avatar,''),r.equity,r.prev_equity,r.net_flow,r.day_pnl,r.day_return,r.trades_count,r.rank,r.abnormal
		FROM daily_rankings r LEFT JOIN users u ON u.id=r.user_id
		WHERE r.date=? AND COALESCE(u.role,'') <> 'admin' ORDER BY r.rank LIMIT ?`, date, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.RankRow
	for rows.Next() {
		var r model.RankRow
		var ab int
		if err := rows.Scan(&r.Date, &r.UserID, &r.Nickname, &r.Avatar, &r.Equity, &r.PrevEquity, &r.NetFlow, &r.DayPnL, &r.DayReturn, &r.Trades, &r.Rank, &ab); err != nil {
			continue
		}
		r.Abnormal = ab == 1
		out = append(out, r)
	}
	return out
}

// LoadUserRank 读取某用户某日排名
func (d *DB) LoadUserRank(date string, uid int64) *model.RankRow {
	rows := d.LoadRankings(date, 10000)
	for _, r := range rows {
		if r.UserID == uid {
			rr := r
			return &rr
		}
	}
	return nil
}

// LatestRankDate 最近有榜单的日期
func (d *DB) LatestRankDate() string {
	var date string
	_ = d.db.QueryRow(`SELECT r.date FROM daily_rankings r LEFT JOIN users u ON u.id=r.user_id WHERE COALESCE(u.role,'') <> 'admin' ORDER BY r.date DESC LIMIT 1`).Scan(&date)
	return date
}

// UserRankHistory 用户历史名次
func (d *DB) UserRankHistory(uid int64, days int) []model.RankRow {
	if days <= 0 {
		days = 30
	}
	rows, err := d.db.Query(`SELECT date,user_id,'','',equity,prev_equity,net_flow,day_pnl,day_return,trades_count,rank,abnormal
		FROM daily_rankings WHERE user_id=? ORDER BY date DESC LIMIT ?`, uid, days)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.RankRow
	for rows.Next() {
		var r model.RankRow
		var ab int
		if err := rows.Scan(&r.Date, &r.UserID, &r.Nickname, &r.Avatar, &r.Equity, &r.PrevEquity, &r.NetFlow, &r.DayPnL, &r.DayReturn, &r.Trades, &r.Rank, &ab); err != nil {
			continue
		}
		r.Abnormal = ab == 1
		out = append(out, r)
	}
	return out
}

// ---- AI 建议（实现见 advice_store.go） ----

// ---- AI 决策流水 ----

// AppendAITrace 记录一次 LLM 决策
func (d *DB) AppendAITrace(t *model.AITrace) error {
	tools := "[]"
	if len(t.ToolCalls) > 0 {
		tools = mustJSON(t.ToolCalls)
	}
	rejects := ""
	if len(t.ReviewRejects) > 0 {
		rejects = mustJSON(t.ReviewRejects)
	}
	_, err := d.db.Exec(`INSERT INTO ai_traces(user_id,date,model,mode,rounds,tool_calls_json,prompt_chars,out_tokens,cost_usd,latency_ms,fallback,summary,raw_json,prompt_version,prompt_hash,review_rejects_json,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.UserID, t.Date, t.Model, t.Mode, t.Rounds, tools, t.PromptChars, t.OutTokens, t.CostUSD, t.LatencyMS, t.Fallback, t.Summary, t.RawJSON, t.PromptVersion, t.PromptHash, rejects, time.Now().Format(time.RFC3339))
	return err
}

// LoadAITraces 读取决策流水
func (d *DB) LoadAITraces(uid int64, limit int) []model.AITrace {
	if limit <= 0 {
		limit = 50
	}
	rows, err := d.db.Query(`SELECT id,user_id,date,model,mode,rounds,tool_calls_json,prompt_chars,out_tokens,cost_usd,latency_ms,fallback,summary,raw_json,COALESCE(prompt_version,''),COALESCE(prompt_hash,''),COALESCE(review_rejects_json,''),created_at
		FROM ai_traces WHERE user_id=? ORDER BY id DESC LIMIT ?`, uid, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.AITrace
	for rows.Next() {
		var t model.AITrace
		var tools, created, rejects string
		if err := rows.Scan(&t.ID, &t.UserID, &t.Date, &t.Model, &t.Mode, &t.Rounds, &tools, &t.PromptChars,
			&t.OutTokens, &t.CostUSD, &t.LatencyMS, &t.Fallback, &t.Summary, &t.RawJSON, &t.PromptVersion, &t.PromptHash, &rejects, &created); err != nil {
			continue
		}
		_ = jsonUnmarshal(tools, &t.ToolCalls)
		if rejects != "" {
			_ = jsonUnmarshal(rejects, &t.ReviewRejects)
		}
		t.CreatedAt = mustParseTime(created)
		out = append(out, t)
	}
	return out
}

// ---- 市场数据 ----

// UpsertDailyBars 批量写入日线
func (d *DB) UpsertDailyBars(bars []model.DailyBar) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, b := range bars {
		if b.AdjFactor <= 0 {
			b.AdjFactor = 1
		}
		if _, err := tx.Exec(`INSERT INTO daily_bars(code,date,open,high,low,close,volume,amount,adj_factor,source)
			VALUES(?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(code,date) DO UPDATE SET open=excluded.open,high=excluded.high,low=excluded.low,
			close=excluded.close,volume=excluded.volume,amount=excluded.amount,adj_factor=excluded.adj_factor,source=excluded.source`,
			b.Code, b.Date, b.Open, b.High, b.Low, b.Close, b.Volume, b.Amount, b.AdjFactor, b.Source); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LoadDailyBars 读取日线（升序）
func (d *DB) LoadDailyBars(code string, limit int) []model.DailyBar {
	if limit <= 0 {
		limit = 250
	}
	rows, err := d.db.Query(`SELECT code,date,open,high,low,close,volume,amount,adj_factor,source FROM (
		SELECT code,date,open,high,low,close,volume,amount,adj_factor,source FROM daily_bars WHERE code=? ORDER BY date DESC LIMIT ?
	) ORDER BY date ASC`, code, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.DailyBar
	for rows.Next() {
		var b model.DailyBar
		if err := rows.Scan(&b.Code, &b.Date, &b.Open, &b.High, &b.Low, &b.Close, &b.Volume, &b.Amount, &b.AdjFactor, &b.Source); err != nil {
			continue
		}
		out = append(out, b)
	}
	return out
}

// CountDailyBars 统计覆盖
func (d *DB) CountDailyBars() (codes int, bars int) {
	_ = d.db.QueryRow(`SELECT COUNT(DISTINCT code), COUNT(1) FROM daily_bars`).Scan(&codes, &bars)
	return
}

// CountCorporateActions 公司行为总条数
func (d *DB) CountCorporateActions() (n int) {
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM corporate_actions`).Scan(&n)
	return
}

// CountCalendar 交易日历天数
func (d *DB) CountCalendar() (n int) {
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM trading_calendar WHERE is_open=1`).Scan(&n)
	return
}

// SetCalendar 写入交易日历
func (d *DB) SetCalendar(date string, open bool, note string) error {
	_, err := d.db.Exec(`INSERT INTO trading_calendar(date,is_open,note) VALUES(?,?,?)
		ON CONFLICT(date) DO UPDATE SET is_open=excluded.is_open,note=excluded.note`, date, boolInt(open), note)
	return err
}

// IsTradingDay 查询交易日（无记录时按周一~周五）
func (d *DB) IsTradingDay(date string) bool {
	var open int
	err := d.db.QueryRow(`SELECT is_open FROM trading_calendar WHERE date=?`, date).Scan(&open)
	if err == nil {
		return open == 1
	}
	t, e := time.Parse("2006-01-02", date)
	if e != nil {
		return false
	}
	return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday
}

// UpsertStockMeta 写入主数据
func (d *DB) UpsertStockMeta(m model.StockMeta) error {
	_, err := d.db.Exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES(?,?,?,?,?,?)
		ON CONFLICT(code) DO UPDATE SET name=CASE WHEN excluded.name<>'' THEN excluded.name ELSE stock_meta.name END,
		board=excluded.board,limit_pct=excluded.limit_pct,
		is_st=CASE WHEN excluded.name<>'' THEN excluded.is_st ELSE stock_meta.is_st END,
		status=CASE WHEN excluded.name<>'' THEN excluded.status ELSE stock_meta.status END`,
		m.Code, m.Name, m.Board, m.LimitPct, boolInt(m.IsST), m.Status)
	return err
}

// GetStockMeta 读取主数据
func (d *DB) GetStockMeta(code string) (model.StockMeta, bool) {
	var m model.StockMeta
	var st int
	err := d.db.QueryRow(`SELECT code,name,board,limit_pct,is_st,status FROM stock_meta WHERE code=?`, code).
		Scan(&m.Code, &m.Name, &m.Board, &m.LimitPct, &st, &m.Status)
	if err != nil {
		return m, false
	}
	m.IsST = st == 1
	return m, true
}

// ListStockMeta 全部主数据
func (d *DB) ListStockMeta() []model.StockMeta {
	rows, err := d.db.Query(`SELECT code,name,board,limit_pct,is_st,status FROM stock_meta ORDER BY code`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.StockMeta
	for rows.Next() {
		var m model.StockMeta
		var st int
		if err := rows.Scan(&m.Code, &m.Name, &m.Board, &m.LimitPct, &st, &m.Status); err != nil {
			continue
		}
		m.IsST = st == 1
		out = append(out, m)
	}
	return out
}

// AddCorporateAction 写入公司行为
func (d *DB) AddCorporateAction(a model.CorporateAction) error {
	_, err := d.db.Exec(`INSERT INTO corporate_actions(code,ex_date,type,cash_per_share,share_ratio) VALUES(?,?,?,?,?)
		ON CONFLICT(code,ex_date,type) DO UPDATE SET cash_per_share=excluded.cash_per_share,share_ratio=excluded.share_ratio`,
		a.Code, a.ExDate, a.Type, a.CashPerShare, a.ShareRatio)
	return err
}

// MarkCorporateApplied 标记某用户某日公司行为已应用；返回 true 表示首次（应执行）
func (d *DB) MarkCorporateApplied(uid int64, code, date string) bool {
	res, err := d.db.Exec(`INSERT OR IGNORE INTO corporate_applied(user_id,code,ex_date) VALUES(?,?,?)`, uid, code, date)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// DueCorporateActions 某日生效的公司行为
func (d *DB) DueCorporateActions(date string) []model.CorporateAction {
	rows, err := d.db.Query(`SELECT code,ex_date,type,cash_per_share,share_ratio FROM corporate_actions WHERE ex_date=?`, date)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.CorporateAction
	for rows.Next() {
		var a model.CorporateAction
		if err := rows.Scan(&a.Code, &a.ExDate, &a.Type, &a.CashPerShare, &a.ShareRatio); err != nil {
			continue
		}
		out = append(out, a)
	}
	return out
}

// ---- 工具 ----

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func mustParseTime(s string) time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func mustJSON(v any) string {
	b, err := jsonMarshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}
