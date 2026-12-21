package store

import (
	"database/sql"
	"fmt"
	"strings"
)

type mysqlCompactColumn struct {
	Table      string
	Column     string
	Definition string
}

// 32 表紧凑 schema 相比旧 77 表库，在重叠表上新增的列。
// OpenMySQL 在创建依赖这些列的索引前先幂等补齐，避免旧库启动时索引 DDL 报未知列。
var mysqlCompactOverlapColumns = []mysqlCompactColumn{
	{"meta", "updated_at", "updated_at VARCHAR(32) NOT NULL DEFAULT ''"},
	{"admin_2fa", "recovery_codes_json", "recovery_codes_json MEDIUMTEXT NOT NULL DEFAULT ('[]')"},
	{"ledger", "prev_equity", "prev_equity DOUBLE NOT NULL DEFAULT 0"},
	{"ledger", "net_flow", "net_flow DOUBLE NOT NULL DEFAULT 0"},
	{"ledger", "day_return", "day_return DOUBLE NOT NULL DEFAULT 0"},
	{"ledger", "rank_day_pnl", "rank_day_pnl DOUBLE NOT NULL DEFAULT 0"},
	{"ledger", "trades_count", "trades_count BIGINT NOT NULL DEFAULT 0"},
	{"ledger", "rank", "`rank` BIGINT NOT NULL DEFAULT 0"},
	{"ledger", "abnormal", "abnormal BIGINT NOT NULL DEFAULT 0"},
	{"users", "totp_secret", "totp_secret VARCHAR(191) NOT NULL DEFAULT ''"},
	{"users", "totp_enabled", "totp_enabled BIGINT NOT NULL DEFAULT 0"},
	{"users", "totp_updated_at", "totp_updated_at VARCHAR(32) NOT NULL DEFAULT ''"},
	{"users", "totp_recovery_codes_json", "totp_recovery_codes_json MEDIUMTEXT NOT NULL DEFAULT ('[]')"},
	{"auto_runs", "record_kind", "record_kind VARCHAR(191) NOT NULL DEFAULT 'run'"},
	{"auto_runs", "plan_date", "plan_date VARCHAR(10) NOT NULL DEFAULT ''"},
	{"auto_runs", "plan_summary", "plan_summary VARCHAR(191) NOT NULL DEFAULT ''"},
	{"auto_runs", "plan_decisions_json", "plan_decisions_json MEDIUMTEXT NOT NULL DEFAULT ('[]')"},
	{"auto_runs", "plan_executed", "plan_executed BIGINT NOT NULL DEFAULT 0"},
	{"auto_runs", "plan_created_at", "plan_created_at VARCHAR(32) NOT NULL DEFAULT ''"},
	{"auto_runs", "created_at", "created_at VARCHAR(32) NOT NULL DEFAULT ''"},
	{"cash_ledger", "reason", "reason VARCHAR(512) NOT NULL DEFAULT ''"},
	{"corporate_actions", "applied_users_json", "applied_users_json MEDIUMTEXT NOT NULL DEFAULT ('[]')"},
	{"orders", "queue", "queue VARCHAR(191) NOT NULL DEFAULT ''"},
	{"orders", "filled_at", "filled_at VARCHAR(32) NOT NULL DEFAULT ''"},
	{"shadow_portfolios", "positions_json", "positions_json MEDIUMTEXT NOT NULL DEFAULT ('[]')"},
	{"stock_meta", "f10_json", "f10_json MEDIUMTEXT NOT NULL DEFAULT ('{}')"},
	{"trades", "quote_json", "quote_json MEDIUMTEXT NOT NULL DEFAULT ('')"},
	{"trades", "journal_json", "journal_json MEDIUMTEXT NOT NULL DEFAULT ('{}')"},
	{"user_llm", "models_json", "models_json MEDIUMTEXT NOT NULL DEFAULT ('[]')"},
	{"users", "xp", "xp BIGINT NOT NULL DEFAULT 0"},
	{"users", "tier", "tier VARCHAR(64) NOT NULL DEFAULT 'bronze'"},
	{"users", "admin_level", "admin_level VARCHAR(191) NOT NULL DEFAULT ''"},
	{"users", "admin_role_updated_at", "admin_role_updated_at VARCHAR(32) NOT NULL DEFAULT ''"},
	{"users", "admin_role_updated_by", "admin_role_updated_by VARCHAR(64) NOT NULL DEFAULT ''"},
}

func ensureMySQLCompactColumns(db *sql.DB) error {
	existing := map[string]map[string]bool{}
	rows, err := db.Query(`SELECT table_name,column_name FROM information_schema.columns WHERE table_schema=DATABASE()`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var t, c string
		if err := rows.Scan(&t, &c); err != nil {
			_ = rows.Close()
			return err
		}
		tl := strings.ToLower(t)
		if existing[tl] == nil {
			existing[tl] = map[string]bool{}
		}
		existing[tl][strings.ToLower(c)] = true
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	byTable := map[string][]string{}
	order := []string{}
	for _, col := range mysqlCompactOverlapColumns {
		tl := strings.ToLower(col.Table)
		if existing[tl] == nil {
			continue // 表不存在时由建表语句负责完整列定义
		}
		if existing[tl][strings.ToLower(col.Column)] {
			continue
		}
		if _, ok := byTable[tl]; !ok {
			order = append(order, tl)
		}
		byTable[tl] = append(byTable[tl], "ADD COLUMN "+col.Definition)
	}
	for _, table := range order {
		stmt := "ALTER TABLE " + table + " " + strings.Join(byTable[table], ", ")
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("alter %s add compact columns: %w", table, err)
		}
	}
	return nil
}

func mysqlTableExists(db *sql.DB, table string) bool {
	var n int
	if err := db.QueryRow(`SELECT COUNT(1) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?`, table).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

// applyMySQLCompact32Migration 将旧 77 表关系库数据搬迁到 32 表紧凑 schema。
// 幂等：新读模型表整表重建（旧表在末尾才删除），重叠表只补充派生列；重复执行不会重复累加。
func applyMySQLCompact32Migration(db *sql.DB) error {
	legacyMarkers := []string{"ai_traces", "decision_records", "fund_flows", "user_llm_models"}
	hasLegacy := false
	for _, t := range legacyMarkers {
		if mysqlTableExists(db, t) {
			hasLegacy = true
			break
		}
	}
	if !hasLegacy {
		return nil
	}

	if err := ensureMySQLCompactColumns(db); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 仅重建“新读模型/事件/索引表”，重叠表原数据保持不动。
	if _, err := tx.Exec(`DELETE FROM decisions`); err != nil {
		return fmt.Errorf("clear decisions: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM ai_runs`); err != nil {
		return fmt.Errorf("clear ai_runs: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM llm_budgets`); err != nil {
		return fmt.Errorf("clear llm_budgets: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM auto_state`); err != nil {
		return fmt.Errorf("clear auto_state: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM shadow_days`); err != nil {
		return fmt.Errorf("clear shadow_days: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM source_events`); err != nil {
		return fmt.Errorf("clear source_events: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM read_models`); err != nil {
		return fmt.Errorf("clear read_models: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM user_states`); err != nil {
		return fmt.Errorf("clear user_states: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM system_events`); err != nil {
		return fmt.Errorf("clear system_events: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM admin_ops`); err != nil {
		return fmt.Errorf("clear admin_ops: %w", err)
	}

	signalsExpr := func(col string) string {
		return "CASE WHEN TRIM(COALESCE(" + col + ",''))='' THEN '[]' WHEN LEFT(TRIM(" + col + "),1)='[' THEN " + col +
			" WHEN LEFT(TRIM(" + col + "),1)='\"' THEN CONCAT('['," + col + ",']') ELSE CONCAT('[\"',REPLACE(TRIM(" + col + "),',','\",\"'),'\"]') END"
	}

	steps := []struct {
		name string
		sql  string
	}{
		// ---------- users / admin_2fa / 用户个人模型 / F10 ----------
		{"users_progress", `UPDATE users u JOIN user_progress p ON p.user_id=u.id SET u.xp=COALESCE(p.xp,0),u.tier=COALESCE(NULLIF(p.tier,''),'bronze')`},
		{"users_admin_role", `UPDATE users u JOIN admin_roles r ON r.user_id=u.id SET u.admin_level=COALESCE(r.level,''),u.admin_role_updated_at=COALESCE(r.updated_at,''),u.admin_role_updated_by=COALESCE(r.updated_by,'')`},
		{"admin_2fa_recovery", `UPDATE admin_2fa a SET recovery_codes_json=COALESCE((SELECT JSON_ARRAYAGG(JSON_OBJECT('hash',r.code_hash,'used_at',COALESCE(r.used_at,''))) FROM admin_2fa_recovery r WHERE r.user_id=a.user_id),'[]')`},
		{"user_llm_models", `UPDATE user_llm u SET models_json=COALESCE((SELECT JSON_ARRAYAGG(JSON_OBJECT(
			'id',m.id,'user_id',m.user_id,'name',m.name,'provider',m.provider,'base_url',m.base_url,
			'api_key_enc',m.api_key_enc,'model_deep',m.model_deep,'daily_budget',m.daily_budget,
			'web_search',IF(m.web_search<>0,TRUE,FALSE),'enabled',IF(m.enabled<>0,TRUE,FALSE),
			'reasoning_effort',m.reasoning_effort,'max_tokens',m.max_tokens,'temperature',m.temperature,'top_p',m.top_p,
			'created_at',m.created_at,'updated_at',m.updated_at)) FROM user_llm_models m WHERE m.user_id=u.user_id),'[]')`},
		{"f10_stock_meta_insert", `INSERT IGNORE INTO stock_meta(code,f10_json) SELECT code,JSON_OBJECTAGG(kind,JSON_OBJECT('payload',payload,'fetched_at',fetched_at)) FROM f10_cache GROUP BY code`},
		{"f10_stock_meta_update", `UPDATE stock_meta s JOIN (SELECT code,JSON_OBJECTAGG(kind,JSON_OBJECT('payload',payload,'fetched_at',fetched_at)) f10 FROM f10_cache GROUP BY code) x ON x.code=s.code SET s.f10_json=x.f10`},
		{"corporate_applied", `UPDATE corporate_actions ca JOIN (SELECT code,ex_date,JSON_ARRAYAGG(user_id) users FROM (SELECT DISTINCT code,ex_date,user_id FROM corporate_applied) z GROUP BY code,ex_date) y ON y.code=ca.code AND y.ex_date=ca.ex_date SET ca.applied_users_json=y.users`},

		// ---------- 资金流水 ----------
		{"fund_flows", `INSERT INTO cash_ledger(user_id,type,amount,balance_after,ref_type,ref_id,reason,created_at)
			SELECT f.user_id,f.type,f.amount,f.balance,'fund',0,COALESCE(f.reason,''),COALESCE(f.created_at,'')
			FROM fund_flows f WHERE NOT EXISTS (
				SELECT 1 FROM cash_ledger c WHERE c.user_id=f.user_id AND c.ref_type='fund' AND c.type=f.type
				AND c.amount=f.amount AND c.balance_after=f.balance AND COALESCE(c.created_at,'')=COALESCE(f.created_at,'')
				AND COALESCE(c.reason,'')=COALESCE(f.reason,''))`},

		// ---------- 决策 / 建议 / 日志 / 结果 ----------
		{"decisions_advice", `INSERT INTO decisions(id,kind,legacy_id,user_id,date,ts,code,name,action,shares,price,confidence,thesis,risks,invalidation,
			status,batch_id,source,priority,expires_at,evidence_json,impact_json,decided_at,executed_at,reject_reason,outcome_pct,outcome_status,created_at)
			SELECT id,'advice',id,user_id,COALESCE(date,''),COALESCE(created_at,''),COALESCE(code,''),COALESCE(name,''),COALESCE(action,''),shares,price,confidence,
			COALESCE(thesis,''),COALESCE(risks,''),COALESCE(invalidation,''),COALESCE(status,''),COALESCE(batch_id,''),COALESCE(source,''),priority,
			COALESCE(expires_at,''),COALESCE(evidence_json,'[]'),COALESCE(impact_json,'{}'),COALESCE(decided_at,''),COALESCE(executed_at,''),
			COALESCE(reject_reason,''),outcome_pct,COALESCE(outcome_status,''),COALESCE(created_at,'')
			FROM ai_advice`},
		{"decisions_records", `INSERT INTO decisions(id,kind,legacy_id,dedupe_key,user_id,run_id,trace_id,mode,source,strategy,regime,date,ts,code,name,action,shares,price,score,
			signals_json,reason,gate_status,gate_reason,outcomes_json,created_at)
			SELECT r.id+1000000,'record',r.id,COALESCE(r.dedupe_key,''),r.user_id,r.run_id,COALESCE(r.trace_id,''),COALESCE(r.mode,'auto'),COALESCE(r.source,''),
			COALESCE(r.strategy,''),COALESCE(r.regime,''),COALESCE(r.trade_date,''),COALESCE(r.ts,''),COALESCE(r.code,''),COALESCE(r.name,''),COALESCE(r.action,''),
			r.shares,r.price,r.score,` + signalsExpr("r.signals") + `,COALESCE(r.reason,''),COALESCE(r.gate_status,'recorded'),COALESCE(r.gate_reason,''),
			COALESCE((SELECT JSON_ARRAYAGG(JSON_OBJECT('record_id',o.record_id+1000000,'horizon',o.horizon,'base_date',o.base_date,'eval_date',o.eval_date,
				'base_price',o.base_price,'eval_price',o.eval_price,'ret_pct',o.ret_pct,'bench_pct',o.bench_ret_pct,'alpha_pct',o.alpha_pct,'hit',o.hit))
				FROM decision_outcomes o WHERE o.record_id=r.id),'[]'),COALESCE(r.created_at,'')
			FROM decision_records r`},
		{"decisions_logs", `INSERT INTO decisions(id,kind,legacy_id,user_id,run_id,trace_id,mode,date,ts,code,name,action,shares,price,score,signals_json,
			reason,llm_comment,player_override,executed,advice_id,status,risk_json,created_at)
			SELECT l.id+2000000,'log',l.id,l.user_id,l.run_id,COALESCE(l.trace_id,''),COALESCE(l.mode,'auto'),COALESCE(l.date,''),COALESCE(l.created_at,''),
			COALESCE(l.code,''),COALESCE(l.name,''),COALESCE(l.action,''),l.shares,l.price,l.score,` + signalsExpr("l.signals_json") + `,
			COALESCE(l.reason,''),COALESCE(l.llm_comment,''),l.player_override,l.executed,l.advice_id,COALESCE(l.status,''),COALESCE(l.risk_json,''),COALESCE(l.created_at,'')
			FROM decision_logs l`},
		{"trades_decision_remap", `UPDATE trades t JOIN decisions d ON d.kind='log' AND d.legacy_id=t.decision_id
			SET t.decision_id=d.id WHERE t.decision_id>0 AND t.decision_id<2000000`},

		// ---------- AI 运行轨迹 ----------
		{"ai_runs_trace", `INSERT INTO ai_runs(record_type,user_id,date,model,mode,rounds,tool_calls_json,prompt_chars,out_tokens,cost_usd,latency_ms,
			fallback,summary,raw_json,prompt_version,prompt_hash,review_rejects_json,created_at)
			SELECT 'trace',t.user_id,COALESCE(t.date,''),COALESCE(t.model,''),COALESCE(t.mode,''),t.rounds,COALESCE(t.tool_calls_json,'[]'),t.prompt_chars,t.out_tokens,
			t.cost_usd,t.latency_ms,COALESCE(t.fallback,''),COALESCE(t.summary,''),COALESCE(t.raw_json,''),COALESCE(t.prompt_version,''),COALESCE(t.prompt_hash,''),
			COALESCE(t.review_rejects_json,''),COALESCE(t.created_at,'') FROM ai_traces t`},
		{"ai_runs_interact", `INSERT INTO ai_runs(record_type,user_id,date,code,kind,model,provider,prompt_version,input_hash,source,latency_ms,
			prompt_tokens,completion_tokens,validation_state,error,result_json,created_at)
			SELECT 'interact',i.user_id,LEFT(COALESCE(i.created_at,''),10),COALESCE(i.code,''),COALESCE(i.kind,''),COALESCE(i.model,''),COALESCE(i.provider,''),
			COALESCE(i.prompt_version,''),COALESCE(i.input_hash,''),COALESCE(i.source,''),i.latency_ms,i.prompt_tokens,i.completion_tokens,
			COALESCE(i.validation_state,''),COALESCE(i.error,''),COALESCE(i.result_json,''),COALESCE(i.created_at,'') FROM interact_ai_runs i`},

		// ---------- LLM 预算 ----------
		{"llm_budgets", `INSERT INTO llm_budgets(scope,day,spent_usd,reservations_json,updated_at)
			SELECT k.scope,k.day,COALESCE(s.spent_usd,0),
			COALESCE((SELECT JSON_ARRAYAGG(JSON_OBJECT('id',r.id,'amount_usd',r.amount_usd,'created_at',r.created_at,'expires_at',r.expires_at))
				FROM llm_budget_reservations r WHERE r.scope=k.scope AND r.day=k.day),'[]'),COALESCE(s.updated_at,'')
			FROM (SELECT scope,day FROM llm_daily_spend UNION SELECT scope,day FROM llm_budget_reservations) k
			LEFT JOIN llm_daily_spend s ON s.scope=k.scope AND s.day=k.day`},

		// ---------- 用户状态 ----------
		{"states_watchlist", `INSERT INTO user_states(user_id,domain,group_key,item_key,data_json,created_at,updated_at)
			SELECT user_id,'watchlist','',code,'{}',COALESCE(created_at,''),COALESCE(created_at,'') FROM user_watchlist`},
		{"states_news_read", `INSERT INTO user_states(user_id,domain,group_key,item_key,data_json,created_at,updated_at)
			SELECT user_id,'news_read','',item_key,JSON_OBJECT('read_at',COALESCE(read_at,'')),COALESCE(read_at,''),COALESCE(read_at,'') FROM news_reads`},
		{"states_task_daily", `INSERT INTO user_states(user_id,domain,group_key,item_key,data_json,created_at,updated_at)
			SELECT user_id,'task_daily',day,task_key,JSON_OBJECT('day',day,'task_key',task_key,'xp',xp,'done_at',COALESCE(done_at,'')),COALESCE(done_at,''),COALESCE(done_at,'') FROM user_task_daily`},
		{"states_source_pref", `INSERT INTO user_states(user_id,domain,group_key,item_key,data_json,priority,enabled,created_at,updated_at)
			SELECT user_id,'source_pref',category,source_id,'{}',priority,enabled,COALESCE(updated_at,''),COALESCE(updated_at,'') FROM user_source_prefs`},
		{"states_entitlement", `INSERT INTO user_states(user_id,domain,group_key,item_key,data_json,created_at,updated_at)
			SELECT user_id,'entitlement',capability,'',JSON_OBJECT('status',COALESCE(status,''),'source',COALESCE(source,''),'valid_from',COALESCE(valid_from,''),
				'valid_until',COALESCE(valid_until,''),'reason',COALESCE(reason,''),'evidence',COALESCE(evidence,''),'granted_by',granted_by),
				COALESCE(created_at,''),COALESCE(updated_at,'') FROM user_entitlements`},

		// ---------- 读模型 ----------
		{"read_market_daily", `INSERT INTO read_models(scope,date,ref_key,flag,data_json,created_at,updated_at)
			SELECT 'market_daily',date,'',0,JSON_OBJECT('date',date,'up',up,'down',down,'flat',flat,'limit_up',limit_up,'limit_down',limit_down,
				'broken',broken,'amount',amount,'temperature',temperature),COALESCE(created_at,''),COALESCE(created_at,'') FROM market_daily_stats`},
		{"read_sector", `INSERT INTO read_models(scope,date,ref_key,flag,data_json,created_at,updated_at)
			SELECT 'sector',date,CONCAT(kind,'|',name),0,JSON_OBJECT('date',date,'kind',kind,'name',name,'pct',pct,'amount',amount,'main_inflow',main_inflow,
				'up',up,'down',down,'count',count,'leader',COALESCE(leader,''),'leader_code',COALESCE(leader_code,''),'leader_pct',leader_pct,
				'second_leader',COALESCE(second_leader,''),'second_code',COALESCE(second_code,'')),COALESCE(updated_at,''),COALESCE(updated_at,'') FROM market_sector_daily`},
		{"read_source_usage", `INSERT INTO read_models(scope,date,ref_key,flag,data_json,created_at,updated_at)
			SELECT 'source_usage',date,CONCAT(user_id,'|',source_id),0,JSON_OBJECT('source_id',source_id,'calls',calls,'failures',failures,'cost',cost,'latency_ms',latency_ms),
				COALESCE(updated_at,''),COALESCE(updated_at,'') FROM source_usage_daily`},
		{"read_news", `INSERT INTO read_models(scope,date,ref_key,flag,data_json,created_at,updated_at)
			SELECT 'news','',item_key,0,JSON_OBJECT('key',item_key,'url',COALESCE(url,''),'title',COALESCE(title,''),'body',COALESCE(body,''),
				'summary',COALESCE(summary,''),'lang',COALESCE(lang,''),'source',COALESCE(source,''),'fetched_at',COALESCE(fetched_at,'')),
				COALESCE(fetched_at,''),COALESCE(fetched_at,'') FROM news_articles`},
		{"read_calendar", `INSERT INTO read_models(scope,date,ref_key,flag,data_json,created_at,updated_at)
			SELECT 'calendar',date,'',is_open,JSON_OBJECT('note',COALESCE(note,'')),'','' FROM trading_calendar`},
		{"read_trade_journal", `INSERT INTO read_models(scope,date,ref_key,flag,data_json,created_at,updated_at)
			SELECT 'trade_journal',date,CONCAT(user_id,'|',id),0,JSON_OBJECT('id',id,'user_id',user_id,'trace_id',COALESCE(trace_id,''),'date',date,
				'code',COALESCE(code,''),'name',COALESCE(name,''),'side',COALESCE(side,''),'strategy_id',COALESCE(strategy_id,''),'thesis',COALESCE(thesis,''),
				'shares',shares,'entry_price',entry_price,'exit_price',exit_price,'mfe',mfe,'mae',mae,'pnl',pnl,'hold_days',hold_days,
				'exit_reason',COALESCE(exit_reason,''),'outcome',COALESCE(outcome,''),'created_at',COALESCE(created_at,'')),
				COALESCE(created_at,''),COALESCE(created_at,'') FROM trade_journal`},

		// ---------- 来源事件 ----------
		{"source_events_market", `INSERT INTO source_events(kind,source_id,observed_at,observed_date,biz_key,snapshot_id,session,primary_source,fallback,
			flag_ok,universe,expected,completeness,status_code,trigger_type,health,latency_ms,error,data_json,created_at)
			SELECT 'market',source,observed_at,observed_date,CONCAT(observed_at,'|',COALESCE(source,'')),COALESCE(snapshot_id,''),COALESCE(session,''),
			COALESCE(primary_source,''),fallback,ok,universe,expected,completeness,0,'',COALESCE(health,''),latency_ms,COALESCE(error,''),'{}',observed_at
			FROM market_source_events`},
		{"source_events_health", `INSERT INTO source_events(kind,source_id,observed_at,observed_date,biz_key,trigger_type,health,status_code,latency_ms,error,data_json,created_at)
			SELECT 'health',source_id,checked_at,LEFT(checked_at,10),CONCAT(source_id,'|',checked_at),trigger_type,health,status_code,latency_ms,COALESCE(error,''),'{}',checked_at
			FROM source_health_checks`},
		{"source_events_audit", `INSERT INTO source_events(kind,source_id,observed_at,observed_date,biz_key,data_json,created_at)
			SELECT 'audit','',COALESCE(created_at,''),date,CONCAT(code,'|',field),JSON_OBJECT('code',code,'field',field,'ours',ours,'theirs',theirs,'diff',diff),COALESCE(created_at,'')
			FROM source_audit`},

		// ---------- 自驱状态 / 运行 / 盘前计划 ----------
		{"auto_runs_mark_run", `UPDATE auto_runs SET record_kind='run',created_at=COALESCE(NULLIF(created_at,''),started_at,'') WHERE record_kind='' OR record_kind='run'`},
		{"auto_runs_preopen", `INSERT IGNORE INTO auto_runs(id,record_kind,user_id,plan_id,trigger,status,market_state,plan_date,plan_summary,plan_decisions_json,
			plan_executed,plan_created_at,created_at)
			SELECT id+1000000,'preopen',user_id,0,'','planned',COALESCE(market_state,''),date,COALESCE(summary,''),COALESCE(decisions_json,'[]'),
			executed,COALESCE(created_at,''),COALESCE(created_at,'') FROM preopen_plans`},
		{"auto_runs_plan_remap", `UPDATE auto_runs SET plan_id=plan_id+1000000 WHERE record_kind='run' AND plan_id>0 AND plan_id<1000000`},
		{"auto_state_mandates", `INSERT INTO auto_state(user_id,max_total_weight,max_single_weight,max_positions,max_order_amount,max_daily_amount,max_daily_trades,
			min_cash,daily_loss_limit_pct,stop_loss_pct,take_profit_pct,cooldown_minutes,interval_minutes,universe_json,exclude_st,llm_fallback,
			resume_on_restart,version,updated_at)
			SELECT user_id,max_total_weight,max_single_weight,max_positions,max_order_amount,max_daily_amount,max_daily_trades,min_cash,daily_loss_limit_pct,
			stop_loss_pct,take_profit_pct,cooldown_minutes,interval_minutes,COALESCE(universe_json,'[]'),exclude_st,COALESCE(llm_fallback,'rules'),
			resume_on_restart,version,COALESCE(updated_at,'') FROM auto_mandates
			ON DUPLICATE KEY UPDATE max_total_weight=VALUES(max_total_weight),max_single_weight=VALUES(max_single_weight),max_positions=VALUES(max_positions),
			max_order_amount=VALUES(max_order_amount),max_daily_amount=VALUES(max_daily_amount),max_daily_trades=VALUES(max_daily_trades),min_cash=VALUES(min_cash),
			daily_loss_limit_pct=VALUES(daily_loss_limit_pct),stop_loss_pct=VALUES(stop_loss_pct),take_profit_pct=VALUES(take_profit_pct),
			cooldown_minutes=VALUES(cooldown_minutes),interval_minutes=VALUES(interval_minutes),universe_json=VALUES(universe_json),exclude_st=VALUES(exclude_st),
			llm_fallback=VALUES(llm_fallback),resume_on_restart=VALUES(resume_on_restart),version=VALUES(version),updated_at=VALUES(updated_at)`},
		{"auto_state_runtime", `INSERT INTO auto_state(user_id,status,paused_reason,paused_until,last_run_at,next_run_at,day,day_start_equity,day_trades,
			day_amount,day_pnl,consecutive_losses,updated_at)
			SELECT user_id,COALESCE(status,'disarmed'),COALESCE(paused_reason,''),paused_until,last_run_at,next_run_at,COALESCE(day,''),day_start_equity,
			day_trades,day_amount,day_pnl,consecutive_losses,COALESCE(updated_at,'') FROM auto_runtime
			ON DUPLICATE KEY UPDATE status=VALUES(status),paused_reason=VALUES(paused_reason),paused_until=VALUES(paused_until),last_run_at=VALUES(last_run_at),
			next_run_at=VALUES(next_run_at),day=VALUES(day),day_start_equity=VALUES(day_start_equity),day_trades=VALUES(day_trades),day_amount=VALUES(day_amount),
			day_pnl=VALUES(day_pnl),consecutive_losses=VALUES(consecutive_losses),updated_at=VALUES(updated_at)`},
		{"auto_state_param_ai", `INSERT INTO auto_state(user_id,param_ai_json,updated_at)
			SELECT user_id,JSON_OBJECT('user_id',user_id,'enabled',IF(enabled<>0,TRUE,FALSE),'last_analyzed_day',COALESCE(last_analyzed_day,''),
				'last_analyzed_at',COALESCE(last_analyzed_at,''),'status',COALESCE(status,''),'source',COALESCE(source,''),'model',COALESCE(model,''),
				'summary',COALESCE(summary,''),'reasons',COALESCE(reasons_json,'[]'),'changes',COALESCE(changes_json,'[]'),'suggested',COALESCE(suggested_json,'{}'),
				'metrics',COALESCE(metrics_json,'{}'),'current_version',current_version,'applied_version',applied_version,'applied_at',COALESCE(applied_at,''),
				'updated_at',COALESCE(updated_at,'')),COALESCE(updated_at,'') FROM auto_param_ai
			ON DUPLICATE KEY UPDATE param_ai_json=VALUES(param_ai_json),updated_at=VALUES(updated_at)`},

		// ---------- 影子盘 ----------
		{"shadow_positions_json", `UPDATE shadow_portfolios p JOIN (SELECT portfolio_id,JSON_ARRAYAGG(JSON_OBJECT('code',code,'name',COALESCE(name,''),
			'shares',shares,'today_buy_shares',today_buy_shares,'today_buy_date',COALESCE(today_buy_date,''),'buy_date',COALESCE(buy_date,''),
			'avg_cost',avg_cost,'current_price',current_price,'updated_at',COALESCE(updated_at,''))) pos FROM shadow_positions GROUP BY portfolio_id) x
			ON x.portfolio_id=p.id SET p.positions_json=pos`},
		{"shadow_days", `INSERT INTO shadow_days(portfolio_id,date,cash,market_value,total_assets,return_pct,strategy_id,plan_hash,trades_json,created_at,updated_at)
			SELECT d.portfolio_id,d.date,COALESCE(e.cash,0),COALESCE(e.market_value,0),COALESCE(e.total_assets,0),COALESCE(e.return_pct,0),
			COALESCE(r.strategy_id,p.strategy_id),COALESCE(r.plan_hash,''),
			COALESCE((SELECT JSON_ARRAYAGG(JSON_OBJECT('id',t.id,'code',t.code,'name',COALESCE(t.name,''),'side',t.side,'shares',t.shares,'price',t.price,
				'amount',t.amount,'commission',t.commission,'stamp_tax',t.stamp_tax,'transfer_fee',t.transfer_fee,'realized_pnl',t.realized_pnl,
				'reason',COALESCE(t.reason,''),'created_at',t.created_at)) FROM shadow_trades t WHERE t.portfolio_id=d.portfolio_id AND LEFT(t.created_at,10)=d.date),'[]'),
			COALESCE(r.created_at,e.created_at,''),COALESCE(e.created_at,r.created_at,'')
			FROM (SELECT portfolio_id,date FROM shadow_runs UNION SELECT portfolio_id,date FROM shadow_equity UNION SELECT portfolio_id,LEFT(created_at,10) AS date FROM shadow_trades) d
			JOIN shadow_portfolios p ON p.id=d.portfolio_id
			LEFT JOIN shadow_equity e ON e.portfolio_id=d.portfolio_id AND e.date=d.date
			LEFT JOIN shadow_runs r ON r.portfolio_id=d.portfolio_id AND r.date=d.date`},

		// ---------- 系统事件 ----------
		{"sys_system_logs", `INSERT INTO system_events(kind,user_id,category,level,source,message,detail,dedupe_key,created_at,updated_at,resolved_at,resolved_by,resolve_note)
			SELECT 'system',user_id,COALESCE(category,''),COALESCE(level,''),COALESCE(source,''),COALESCE(message,''),COALESCE(detail,''),COALESCE(dedupe_key,''),
			COALESCE(created_at,''),COALESCE(created_at,''),COALESCE(resolved_at,''),COALESCE(resolved_by,''),COALESCE(resolve_note,'') FROM system_logs`},
		{"sys_notify_logs", `INSERT INTO system_events(kind,user_id,channel,title,content,status,detail,created_at,updated_at)
			SELECT 'notify',user_id,COALESCE(channel,''),COALESCE(title,''),COALESCE(content,''),COALESCE(status,''),COALESCE(detail,''),COALESCE(created_at,''),COALESCE(created_at,'')
			FROM notify_logs`},
		{"sys_evolve_logs", `INSERT INTO system_events(kind,user_id,biz_date,message,data_json,created_at,updated_at)
			SELECT 'evolve',user_id,COALESCE(date,''),COALESCE(summary,''),JSON_OBJECT('accepted',accepted,'applied',applied),COALESCE(created_at,''),COALESCE(created_at,'')
			FROM evolve_logs`},
		{"sys_order_events", `INSERT INTO system_events(kind,ref_type,ref_id,status,title,message,detail,data_json,created_at,updated_at)
			SELECT 'order_event','order',order_id,to_status,to_status,COALESCE(detail,''),COALESCE(detail,''),
			JSON_OBJECT('from',from_status,'to',to_status,'detail',COALESCE(detail,'')),COALESCE(created_at,''),COALESCE(created_at,'') FROM order_events`},
		{"sys_eligibility_events", `INSERT INTO system_events(kind,user_id,category,action,status,detail,data_json,created_at,updated_at)
			SELECT 'eligibility',user_id,COALESCE(capability,''),COALESCE(action,''),COALESCE(after_status,''),COALESCE(reason,''),
			JSON_OBJECT('capability',COALESCE(capability,''),'before_status',COALESCE(before_status,''),'after_status',COALESCE(after_status,''),
				'reason',COALESCE(reason,''),'operator',COALESCE(operator,''),'snapshot_json',COALESCE(snapshot_json,'')),COALESCE(created_at,''),COALESCE(created_at,'')
			FROM eligibility_events`},
		{"sys_mode_events", `INSERT INTO system_events(kind,user_id,source,status,message,data_json,created_at,updated_at)
			SELECT 'mode',user_id,COALESCE(from_mode,''),COALESCE(to_mode,''),COALESCE(reason,''),
			JSON_OBJECT('from_mode',COALESCE(from_mode,''),'to_mode',COALESCE(to_mode,''),'reason',COALESCE(reason,'')),COALESCE(created_at,''),COALESCE(created_at,'')
			FROM mode_events`},
		{"sys_login_events", `INSERT INTO system_events(kind,user_id,title,status,source,detail,message,created_at,updated_at)
			SELECT 'login',user_id,COALESCE(username,''),IF(success<>0,'success','failed'),COALESCE(ip,''),COALESCE(user_agent,''),COALESCE(reason,''),
			COALESCE(created_at,''),COALESCE(created_at,'') FROM user_login_events`},
		{"sys_user_deletions", `INSERT INTO system_events(kind,user_id,title,status,message,detail,data_json,created_at,updated_at)
			SELECT 'user_deletion',user_id,COALESCE(username,''),CASE WHEN COALESCE(purged_at,'')<>'' THEN 'purged' WHEN COALESCE(restored_at,'')<>'' THEN 'restored' ELSE COALESCE(mode,'soft') END,
			COALESCE(reason,''),COALESCE(counts_json,''),
			JSON_OBJECT('previous_status',COALESCE(previous_status,''),'mode',COALESCE(mode,''),'reason',COALESCE(reason,''),'deleted_by',deleted_by,
				'deleted_by_name',COALESCE(deleted_by_name,''),'deleted_at',COALESCE(deleted_at,''),'restored_at',COALESCE(restored_at,''),'purged_at',COALESCE(purged_at,''),
				'counts_json',COALESCE(counts_json,'')),COALESCE(deleted_at,''),COALESCE(NULLIF(purged_at,''),NULLIF(restored_at,''),deleted_at,'')
			FROM user_deletions`},
		{"sys_config_versions", `INSERT INTO system_events(kind,ref_id,title,message,data_json,created_at,updated_at)
			SELECT 'config_version',version,CONCAT('配置版本 v',version),COALESCE(note,''),
			JSON_OBJECT('version',version,'config_json',COALESCE(config_json,'{}'),'changed_by',COALESCE(changed_by,''),'note',COALESCE(note,'')),
			COALESCE(created_at,''),COALESCE(created_at,'') FROM admin_config_versions`},

		// ---------- 管理操作 ----------
		{"ops_alert", `INSERT INTO admin_ops(kind,status,level,category,title,detail,note,approver,created_at,updated_at,decided_at)
			SELECT 'admin_alert',COALESCE(status,'open'),COALESCE(level,''),COALESCE(category,''),COALESCE(title,''),COALESCE(detail,''),
			COALESCE(resolve_note,''),COALESCE(resolved_by,''),COALESCE(created_at,''),COALESCE(created_at,''),COALESCE(resolved_at,'') FROM admin_alerts`},
		{"ops_approval", `INSERT INTO admin_ops(kind,status,endpoint,body_json,summary,reason,requester_id,requester,approver_id,approver,result,note,created_at,updated_at,decided_at)
			SELECT 'admin_approval',COALESCE(status,''),COALESCE(endpoint,''),COALESCE(body_json,'{}'),COALESCE(summary,''),COALESCE(reason,''),requester_id,
			COALESCE(requester,''),approver_id,COALESCE(approver,''),COALESCE(result,''),COALESCE(note,''),COALESCE(created_at,''),COALESCE(created_at,''),COALESCE(decided_at,'')
			FROM admin_approvals`},
		{"ops_job", `INSERT INTO admin_ops(kind,status,category,progress,total,message,created_by,data_json,created_at,updated_at,completed_at)
			SELECT 'admin_job',COALESCE(status,''),COALESCE(type,''),progress,total,COALESCE(message,''),COALESCE(created_by,''),COALESCE(result_json,'{}'),
			COALESCE(created_at,started_at,''),COALESCE(created_at,started_at,''),finished_at FROM admin_jobs`},
		{"ops_note", `INSERT INTO admin_ops(kind,status,target_user_id,category,detail,created_by,created_at,updated_at)
			SELECT 'admin_user_note','active',user_id,COALESCE(kind,''),COALESCE(content,''),COALESCE(created_by,''),COALESCE(created_at,''),COALESCE(updated_at,created_at,'')
			FROM admin_user_notes`},
		{"ops_archive", `INSERT INTO admin_ops(kind,status,title,target_ref,detail,rows_affected,data_json,created_at,updated_at,completed_at)
			SELECT 'archive_batch',COALESCE(status,''),COALESCE(table_name,''),COALESCE(cutoff,''),COALESCE(file_path,''),rows,
			JSON_OBJECT('id',id,'table_name',COALESCE(table_name,''),'cutoff',COALESCE(cutoff,''),'file_path',COALESCE(file_path,''),'rows',rows,'bytes',bytes,
				'sha256',COALESCE(sha256,''),'status',COALESCE(status,''),'created_at',COALESCE(created_at,''),'completed_at',COALESCE(completed_at,'')),
			COALESCE(created_at,''),COALESCE(NULLIF(completed_at,''),created_at,''),completed_at FROM archive_batches`},
		{"ops_rank_review", `INSERT INTO admin_ops(kind,status,category,target_user_id,target_ref,note,approver,created_at,updated_at,decided_at)
			SELECT 'rank_anomaly_review',COALESCE(status,'pending'),COALESCE(date,''),user_id,COALESCE(code,''),COALESCE(note,''),COALESCE(reviewed_by,''),
			COALESCE(created_at,''),COALESCE(updated_at,created_at,''),COALESCE(updated_at,created_at,'') FROM rank_anomaly_reviews`},
		{"ops_rank_settle", `INSERT INTO admin_ops(kind,status,category,rows_affected,message,created_by,created_at,updated_at)
			SELECT 'rank_settle_run',COALESCE(status,''),COALESCE(date,''),rows,COALESCE(message,''),COALESCE(created_by,''),COALESCE(created_at,''),COALESCE(created_at,'')
			FROM rank_settle_runs`},

		// ---------- 成交回报合并 ----------
		{"orders_filled_at", `UPDATE orders o SET o.filled_at=COALESCE((SELECT MIN(f.created_at) FROM fills f WHERE f.order_id=o.id),COALESCE(o.updated_at,''))
			WHERE COALESCE(o.filled_at,'')='' AND o.status='filled'`},
		{"fills_quote", `UPDATE trades t JOIN fills f ON f.trade_id=t.id SET t.quote_json=f.quote_json
			WHERE COALESCE(f.quote_json,'')<>'' AND COALESCE(t.quote_json,'')=''`},
	}

	for _, st := range steps {
		if _, err := tx.Exec(st.sql); err != nil {
			return fmt.Errorf("compact migration %s: %w", st.name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	dropTables := []string{
		"admin_2fa_recovery", "admin_alerts", "admin_approvals", "admin_config_versions", "admin_jobs", "admin_roles",
		"admin_user_notes", "ai_advice", "ai_traces", "archive_batches", "auto_mandates", "auto_param_ai", "auto_runtime",
		"corporate_applied", "decision_logs", "decision_outcomes", "decision_records", "eligibility_events", "evolve_logs",
		"f10_cache", "fills", "fund_flows", "interact_ai_runs", "llm_budget_reservations", "llm_daily_spend",
		"market_daily_stats", "market_sector_daily", "market_source_events", "mode_events", "news_articles", "news_reads",
		"notify_logs", "order_events", "pending_orders", "preopen_plans", "rank_anomaly_reviews", "rank_settle_runs",
		"shadow_equity", "shadow_positions", "shadow_runs", "shadow_trades", "source_audit", "source_health_checks",
		"source_usage_daily", "system_logs", "trade_journal", "trading_calendar", "user_deletions", "user_entitlements",
		"user_llm_models", "user_login_events", "user_progress", "user_source_prefs", "user_task_daily", "user_watchlist",
	}
	for _, t := range dropTables {
		if !mysqlTableExists(db, t) {
			continue
		}
		if _, err := db.Exec("DROP TABLE IF EXISTS " + t); err != nil {
			return fmt.Errorf("drop legacy table %s: %w", t, err)
		}
	}
	return nil
}
