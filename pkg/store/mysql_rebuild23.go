package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// applyMySQLRebuild23Tables 将 30 表存量库一次性收敛到 23 表紧凑 schema。
// 幂等：旧表存在时按命名空间覆盖重建 events、按主键 upsert 通用状态/行情表，
// 全部复制成功后再删除旧表。
func applyMySQLRebuild23Tables(db *sql.DB) error {
	now := time.Now().Format(time.RFC3339)

	if mysqlTableExists(db, "user_states") {
		if _, err := db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,flag,priority,enabled,data_json,created_at,updated_at)
			SELECT domain,user_id,'1000-01-01',group_key,item_key,0,priority,enabled,data_json,created_at,updated_at FROM user_states
			ON DUPLICATE KEY UPDATE data_json=VALUES(data_json),priority=VALUES(priority),enabled=VALUES(enabled),updated_at=VALUES(updated_at)`); err != nil {
			return fmt.Errorf("copy user_states: %w", err)
		}
	}
	if mysqlTableExists(db, "read_models") {
		if _, err := db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,flag,priority,enabled,data_json,created_at,updated_at)
			SELECT CONCAT('read.',scope),0,IF(date='','1000-01-01',date),ref_key,'',flag,0,1,data_json,created_at,updated_at FROM read_models
			ON DUPLICATE KEY UPDATE flag=VALUES(flag),data_json=VALUES(data_json),updated_at=VALUES(updated_at)`); err != nil {
			return fmt.Errorf("copy read_models: %w", err)
		}
	}
	if mysqlTableExists(db, "daily_reviews") {
		if err := migrateDailyReviewsToAppState(db); err != nil {
			return err
		}
	}
	if mysqlTableExists(db, "llm_budgets") {
		if err := migrateLLMBudgetsToAppState(db); err != nil {
			return err
		}
	}
	if mysqlTableExists(db, "daily_bars") {
		if _, err := db.Exec(`INSERT INTO market_daily(trade_date,code,name,open,high,low,close,prev_close,pct,volume,amount,adj_factor,source,total_cap,float_cap,turnover,pe,industry)
			SELECT b.date,b.code,COALESCE(m.name,''),b.open,b.high,b.low,b.close,b.close,0,b.volume,b.amount,b.adj_factor,COALESCE(b.source,''),0,0,0,0,''
			FROM daily_bars b LEFT JOIN stock_meta m ON m.code=b.code
			ON DUPLICATE KEY UPDATE open=VALUES(open),high=VALUES(high),low=VALUES(low),close=VALUES(close),volume=VALUES(volume),amount=VALUES(amount),adj_factor=VALUES(adj_factor),source=VALUES(source),
			name=IF(VALUES(name)<>'',VALUES(name),market_daily.name)`); err != nil {
			return fmt.Errorf("copy daily_bars: %w", err)
		}
	}
	if mysqlTableExists(db, "market_snapshots") {
		if _, err := db.Exec(`INSERT INTO market_daily(trade_date,code,name,close,prev_close,pct,amount,total_cap,float_cap,turnover,pe,industry)
			SELECT date,code,COALESCE(name,''),close,prev_close,pct,amount,total_cap,float_cap,turnover,pe,COALESCE(industry,'') FROM market_snapshots
			ON DUPLICATE KEY UPDATE name=VALUES(name),close=VALUES(close),prev_close=VALUES(prev_close),pct=VALUES(pct),amount=VALUES(amount),
			total_cap=VALUES(total_cap),float_cap=VALUES(float_cap),turnover=VALUES(turnover),pe=VALUES(pe),industry=VALUES(industry)`); err != nil {
			return fmt.Errorf("copy market_snapshots: %w", err)
		}
	}
	if mysqlTableExists(db, "system_events") {
		if _, err := db.Exec(`DELETE FROM events WHERE namespace='system'`); err != nil {
			return fmt.Errorf("clear events/system: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO events(namespace,kind,category,level,status,user_id,source_id,ref_type,ref_id,dedupe_key,biz_date,title,summary,detail,payload_json,result,created_at,updated_at,approver_name,resolve_note,closed_at)
			SELECT 'system',kind,
				CASE WHEN kind='eligibility' THEN COALESCE(NULLIF(action,''),category) WHEN kind='notify' THEN COALESCE(NULLIF(channel,''),category) ELSE category END,
				COALESCE(level,''),COALESCE(status,''),COALESCE(user_id,0),COALESCE(source,''),COALESCE(ref_type,''),COALESCE(ref_id,0),COALESCE(dedupe_key,''),COALESCE(biz_date,''),COALESCE(title,''),
				CASE WHEN kind='notify' THEN COALESCE(content,'') ELSE COALESCE(message,'') END,
				COALESCE(detail,''),COALESCE(NULLIF(data_json,''),'{}'),COALESCE(result,''),COALESCE(created_at,''),COALESCE(updated_at,''),
				COALESCE(resolved_by,''),COALESCE(resolve_note,''),COALESCE(resolved_at,'')
			FROM system_events`); err != nil {
			return fmt.Errorf("copy system_events: %w", err)
		}
	}
	if mysqlTableExists(db, "admin_ops") {
		if _, err := db.Exec(`DELETE FROM events WHERE namespace='admin'`); err != nil {
			return fmt.Errorf("clear events/admin: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO events(namespace,kind,category,level,status,target_user_id,ref_type,title,summary,detail,reason,endpoint,body_json,payload_json,progress,total,rows_affected,actor_id,actor_name,approver_id,approver_name,result,resolve_note,created_at,updated_at,decided_at,closed_at)
			SELECT 'admin',kind,COALESCE(category,''),COALESCE(level,''),COALESCE(status,''),COALESCE(target_user_id,0),COALESCE(target_ref,''),COALESCE(title,''),
				CASE WHEN kind IN ('admin_job','rank_settle_run','archive_batch') THEN COALESCE(NULLIF(message,''),summary,'') ELSE COALESCE(summary,'') END,
				COALESCE(detail,''),COALESCE(reason,''),COALESCE(endpoint,''),COALESCE(NULLIF(body_json,''),'{}'),COALESCE(NULLIF(data_json,''),'{}'),
				COALESCE(progress,0),COALESCE(total,0),COALESCE(rows_affected,0),COALESCE(requester_id,0),
				COALESCE(NULLIF(requester,''),NULLIF(created_by,''),''),COALESCE(approver_id,0),COALESCE(approver,''),
				COALESCE(result,''),COALESCE(note,''),COALESCE(created_at,''),COALESCE(updated_at,''),COALESCE(decided_at,''),COALESCE(completed_at,'')
			FROM admin_ops`); err != nil {
			return fmt.Errorf("copy admin_ops: %w", err)
		}
	}
	if mysqlTableExists(db, "source_events") {
		if _, err := db.Exec(`DELETE FROM events WHERE namespace='source'`); err != nil {
			return fmt.Errorf("clear events/source: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO events(namespace,kind,source_id,biz_date,dedupe_key,title,category,summary,detail,payload_json,fallback,flag_ok,universe,expected,completeness,status_code,latency_ms,level,created_at,updated_at)
			SELECT 'source',kind,COALESCE(source_id,''),COALESCE(observed_date,''),COALESCE(biz_key,''),COALESCE(snapshot_id,''),
				CASE WHEN kind='market' THEN COALESCE(session,'') ELSE COALESCE(trigger_type,'') END,
				COALESCE(primary_source,''),COALESCE(error,''),COALESCE(NULLIF(data_json,''),'{}'),
				COALESCE(fallback,0),COALESCE(flag_ok,1),COALESCE(universe,0),COALESCE(expected,0),COALESCE(completeness,0),COALESCE(status_code,0),COALESCE(latency_ms,0),
				COALESCE(health,''),COALESCE(NULLIF(observed_at,''),created_at,''),COALESCE(observed_at,created_at,'')
			FROM source_events`); err != nil {
			return fmt.Errorf("copy source_events: %w", err)
		}
	}

	for _, tbl := range []string{"schema_migrations", "user_states", "read_models", "daily_reviews", "llm_budgets", "daily_bars", "market_snapshots", "system_events", "admin_ops", "source_events"} {
		if _, err := db.Exec("DROP TABLE IF EXISTS `" + tbl + "`"); err != nil {
			return fmt.Errorf("drop legacy table %s: %w", tbl, err)
		}
	}
	_, _ = db.Exec(`INSERT INTO meta(`+"`key`"+`,value,updated_at) VALUES('schema_version','37',?) ON DUPLICATE KEY UPDATE value='37',updated_at=VALUES(updated_at)`, now)
	log.Printf("[迁移] 23 表重构完成：app_state/events/market_daily 已合并，旧表已下线")
	return nil
}

func migrateDailyReviewsToAppState(db *sql.DB) error {
	type rowData struct {
		uid                                    int64
		date, ntd, status, summary             string
		trading, decisions, data, logs, assess string
		prior, trigger, generated, created, upd string
	}
	rows, err := db.Query(`SELECT user_id,date,COALESCE(next_trading_date,''),COALESCE(status,''),COALESCE(summary,''),
		COALESCE(trading_json,''),COALESCE(decisions_json,''),COALESCE(data_json,''),COALESCE(logs_json,''),
		COALESCE(assessment_json,''),COALESCE(prior_context,''),COALESCE(` + "`trigger`" + `,''),COALESCE(generated_at,''),
		COALESCE(created_at,''),COALESCE(updated_at,'') FROM daily_reviews`)
	if err != nil {
		return fmt.Errorf("read daily_reviews: %w", err)
	}
	var list []rowData
	for rows.Next() {
		var d rowData
		if err := rows.Scan(&d.uid, &d.date, &d.ntd, &d.status, &d.summary, &d.trading, &d.decisions, &d.data, &d.logs, &d.assess, &d.prior, &d.trigger, &d.generated, &d.created, &d.upd); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan daily_reviews: %w", err)
		}
		list = append(list, d)
	}
	_ = rows.Close()
	for _, d := range list {
		doc := map[string]string{
			"next_trading_date": d.ntd, "status": d.status, "summary": d.summary,
			"trading_json": d.trading, "decisions_json": d.decisions, "data_json": d.data,
			"logs_json": d.logs, "assessment_json": d.assess, "prior_context": d.prior,
			"trigger": d.trigger, "generated_at": d.generated,
		}
		raw, _ := json.Marshal(doc)
		payload := encodeLargeText(string(raw))
		if _, err := db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at)
			VALUES('daily_review',?,?,'','',?,?,?)
			ON DUPLICATE KEY UPDATE data_json=VALUES(data_json),updated_at=VALUES(updated_at)`,
			d.uid, d.date, payload, d.created, d.upd); err != nil {
			return fmt.Errorf("insert daily_review app_state: %w", err)
		}
	}
	return nil
}

func migrateLLMBudgetsToAppState(db *sql.DB) error {
	type rowData struct {
		scope, day, reservations, updated string
		spent                            float64
	}
	rows, err := db.Query(`SELECT scope,day,spent_usd,COALESCE(reservations_json,'[]'),COALESCE(updated_at,'') FROM llm_budgets`)
	if err != nil {
		return fmt.Errorf("read llm_budgets: %w", err)
	}
	var list []rowData
	for rows.Next() {
		var d rowData
		if err := rows.Scan(&d.scope, &d.day, &d.spent, &d.reservations, &d.updated); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan llm_budgets: %w", err)
		}
		list = append(list, d)
	}
	_ = rows.Close()
	for _, d := range list {
		if !json.Valid([]byte(d.reservations)) {
			d.reservations = "[]"
		}
		payload, _ := json.Marshal(map[string]any{
			"spent_usd":    d.spent,
			"reservations": json.RawMessage(d.reservations),
		})
		if _, err := db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at)
			VALUES('llm_budget',0,?,?,'',?,?,?)
			ON DUPLICATE KEY UPDATE data_json=VALUES(data_json),updated_at=VALUES(updated_at)`,
			d.day, d.scope, string(payload), d.updated, d.updated); err != nil {
			return fmt.Errorf("insert llm_budget app_state: %w", err)
		}
	}
	return nil
}
