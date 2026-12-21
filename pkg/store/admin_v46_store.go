package store

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// 股票池数量口径：目标 15 只，低于 10 只触发补池，超过 18 只提示精简，20 只为硬上限。
const (
	MarketPoolTarget  = 15
	MarketPoolMin     = 10
	MarketPoolMax     = 20
	MarketPoolSoftMax = 18
)

// ---- v4.6 管理端只读查询 ----

func normPage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	return page, size
}

func likeArg(q string) string { return "%" + strings.TrimSpace(q) + "%" }

// numFloat 兼容 SQLite 驱动可能返回的 int64/float64/字符串数值。
func numFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case []byte:
		var f float64
		if _, err := fmt.Sscan(string(n), &f); err == nil {
			return f, true
		}
	case string:
		var f float64
		if _, err := fmt.Sscan(n, &f); err == nil {
			return f, true
		}
	}
	return 0, false
}

// BackfillStockNames 仅补齐空名称，不覆盖管理员手工维护的名称。
func (d *DB) BackfillStockNames(names map[string]string) {
	if len(names) == 0 {
		return
	}
	for code, name := range names {
		code = strings.ToLower(strings.TrimSpace(code))
		name = strings.TrimSpace(name)
		if code == "" || name == "" {
			continue
		}
		if !strings.HasPrefix(code, "sh") && !strings.HasPrefix(code, "sz") && !strings.HasPrefix(code, "bj") {
			if strings.HasPrefix(code, "6") || strings.HasPrefix(code, "9") {
				code = "sh" + code
			} else {
				code = "sz" + code
			}
		}
		_, _ = d.db.Exec(`UPDATE stock_meta SET name=? WHERE code=? AND COALESCE(name,'')=''`, name, code)
	}
}

// AdminUserListV46 服务端分页的用户列表，替代前端全量加载。
func (d *DB) AdminUserListV46(q, status, mode, risk, sortBy, order string, page, size int) map[string]any {
	page, size = normPage(page, size)
	today := time.Now().Format("2006-01-02")
	todayEnd := nextDayKey(today)
	where := []string{"u.role='member'"}
	args := []any{}
	if status == "deleted" {
		where = append(where, "u.status='deleted'")
	} else {
		where = append(where, "u.status<>'deleted'")
		if status != "" && status != "all" {
			where = append(where, "u.status=?")
			args = append(args, status)
		}
	}
	if q = strings.TrimSpace(q); q != "" {
		where = append(where, "(u.username LIKE ? OR u.nickname LIKE ? OR CAST(u.id AS TEXT)=?)")
		args = append(args, likeArg(q), likeArg(q), q)
	}
	if mode != "" && mode != "all" {
		where = append(where, "COALESCE(l.mode,'advise')=?")
		args = append(args, mode)
	}
	if risk != "" && risk != "all" {
		where = append(where, "u.risk_level=?")
		args = append(args, risk)
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	orderSQL := "u.id"
	switch sortBy {
	case "username":
		orderSQL = "u.username"
	case "created_at":
		orderSQL = "u.created_at"
	case "last_login_at":
		orderSQL = "COALESCE(u.last_login_at,'')"
	case "cash":
		orderSQL = "COALESCE(a.cash,0)"
	case "equity":
		orderSQL = "COALESCE(a.cash,0)+COALESCE((SELECT SUM(p.market_value) FROM positions p WHERE p.user_id=u.id),0)"
	}
	if strings.EqualFold(order, "asc") {
		orderSQL += " ASC"
	} else {
		orderSQL += " DESC"
	}
	weekStart := time.Now().AddDate(0, 0, -6).Format("2006-01-02")
	base := ` FROM users u
		LEFT JOIN accounts a ON a.user_id=u.id
		LEFT JOIN user_llm l ON l.user_id=u.id
		LEFT JOIN (SELECT user_id,SUM(day_profit) AS week_profit FROM ledger
			WHERE date>=? GROUP BY user_id) lp ON lp.user_id=u.id` + whereSQL
	total := d.adminCount(`SELECT COUNT(1)`+base, append([]any{weekStart}, args...)...)
	query := `SELECT u.id,u.username,u.nickname,u.avatar,u.status,u.risk_level,u.created_at,u.last_login_at,
		COALESCE(a.cash,0) AS cash,
		COALESCE(a.cash,0)+COALESCE((SELECT SUM(p.market_value) FROM positions p WHERE p.user_id=u.id),0) AS equity,
		(SELECT COUNT(1) FROM positions p WHERE p.user_id=u.id) AS positions,
		COALESCE(l.mode,'advise') AS mode, COALESCE(l.enabled,0) AS llm_enabled,
		(SELECT COUNT(1) FROM orders o WHERE o.user_id=u.id AND o.status IN ('trigger_wait','submitted','partial')) AS pending_orders,
		(SELECT COUNT(1) FROM decisions x WHERE x.kind='log' AND x.user_id=u.id AND x.date=?) AS today_decisions,
		(SELECT COUNT(1) FROM trades t WHERE t.user_id=u.id AND t.time>=? AND t.time<?) AS today_trades,
		lp.week_profit
		` + base + ` ORDER BY ` + orderSQL + ` LIMIT ? OFFSET ?`
	queryArgs := append([]any{today, today, todayEnd, weekStart}, args...)
	rows := d.adminRows(query, append(queryArgs, size, (page-1)*size)...)
	summary := map[string]any{
		"members":  d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status<>'deleted'`),
		"active":   d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status='active'`),
		"disabled": d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status='disabled'`),
		"frozen":   d.adminCount(`SELECT COUNT(1) FROM users WHERE role='member' AND status='frozen'`),
		"deleted":  d.CountDeletedMembers(),
		"equity": d.adminFloat(`SELECT COALESCE(SUM(a.cash),0) FROM accounts a JOIN users u ON u.id=a.user_id WHERE u.role='member' AND u.status<>'deleted'`) +
			d.adminFloat(`SELECT COALESCE(SUM(p.market_value),0) FROM positions p JOIN users u ON u.id=p.user_id WHERE u.role='member' AND u.status<>'deleted'`),
	}
	return map[string]any{"items": rows, "total": total, "page": page, "size": size, "summary": summary}
}

// AdminUser360 单用户全量视图：资料、资产、持仓、挂单、流水、账本、交易、决策、轨迹、任务、审计。
func (d *DB) AdminUser360(uid int64) map[string]any {
	user := firstMap(d.adminRows(`SELECT u.id,u.username,u.nickname,u.avatar,u.role,u.status,u.risk_level,
		u.created_at,u.last_login_at,COALESCE(l.mode,'advise') AS mode,COALESCE(l.enabled,0) AS llm_enabled,
		COALESCE(l.provider,'') AS provider,COALESCE(l.model_deep,'') AS model_deep,
		COALESCE(l.daily_budget,0) AS daily_budget
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id WHERE u.id=?`, uid))
	weekStart := time.Now().AddDate(0, 0, -6).Format("2006-01-02")
	account := firstMap(d.adminRows(`SELECT a.user_id,a.cash,a.total_cost,a.invested_capital,a.initial_capital,
		COALESCE(a.cash,0)+COALESCE((SELECT SUM(p.market_value) FROM positions p WHERE p.user_id=a.user_id),0) AS total_assets,
		(SELECT COUNT(1) FROM positions p WHERE p.user_id=a.user_id) AS position_count,
		(SELECT SUM(l.day_profit) FROM ledger l WHERE l.user_id=a.user_id AND l.date>=?) AS week_profit
		FROM accounts a WHERE a.user_id=?`, weekStart, uid))
	return map[string]any{
		"user": user, "account": account,
		"positions": d.adminRows(`SELECT code,name,shares,avg_cost,current_price,market_value,profit,profit_pct,buy_date,stop_loss_triggered
			FROM positions WHERE user_id=? ORDER BY market_value DESC`, uid),
		"orders": d.adminRows(`SELECT id,code,name,side,order_type,shares,filled_shares,avg_fill_price,limit_price,trigger_price,status,frozen_cash,frozen_shares,actor AS source,created_at FROM orders WHERE user_id=? ORDER BY id DESC LIMIT 100`, uid),
		"flows":  d.adminRows(`SELECT id,type,amount,balance_after AS balance,reason,created_at FROM cash_ledger WHERE user_id=? AND ref_type='fund' ORDER BY id DESC LIMIT 80`, uid),
		"ledger": d.adminRows(`SELECT date,total_assets,cash,positions,day_profit,day_profit_pct FROM ledger WHERE user_id=? ORDER BY date DESC LIMIT 90`, uid),
		"trades": d.adminRows(`SELECT id,code,name,side,shares,price,amount,commission,stamp_tax,reason,COALESCE(decision_id,0) AS decision_id,
			COALESCE(order_id,0) AS order_id,COALESCE(source,'') AS source,time FROM trades WHERE user_id=? ORDER BY id DESC LIMIT 120`, uid),
		"decisions": d.adminRows(`SELECT id,date,code,name,action,shares,price,score,executed,mode,advice_id,run_id,status,created_at
			FROM decisions WHERE kind='log' AND user_id=? ORDER BY id DESC LIMIT 80`, uid),
		"traces": d.adminRows(`SELECT id,model,mode,rounds,fallback,summary,created_at FROM ai_runs WHERE record_type='trace' AND user_id=? ORDER BY id DESC LIMIT 40`, uid),
		"runs":   d.adminRows(`SELECT id,status,trigger,started_at,finished_at,COALESCE(summary,'') AS message FROM auto_runs WHERE record_kind='run' AND user_id=? ORDER BY id DESC LIMIT 30`, uid),
		"notes":  d.adminRows(`SELECT id,category AS kind,detail AS content,actor_name AS created_by,created_at FROM events WHERE namespace='admin' AND kind='admin_user_note' AND target_user_id=? ORDER BY id DESC LIMIT 30`, uid),
		"logins": d.adminRows(`SELECT id,CASE WHEN status='success' THEN 1 ELSE 0 END AS success,source_id AS ip,detail AS user_agent,summary AS reason,created_at FROM events WHERE namespace='system' AND kind='login' AND user_id=? ORDER BY id DESC LIMIT 40`, uid),
		"notify": d.adminRows(`SELECT id,category AS channel,title,status,detail,created_at FROM events WHERE namespace='system' AND kind='notify' AND user_id=? ORDER BY id DESC LIMIT 30`, uid),
		"audit": d.adminRows(`SELECT id,user,action,resource,severity,result,target_user_id,detail,created_at FROM audit_logs
			WHERE user_id=? OR target_user_id=? ORDER BY id DESC LIMIT 60`, uid, uid),
		"watchlist": d.adminRows(`SELECT item_key AS code,created_at FROM app_state WHERE namespace='watchlist' AND owner_id=? AND bucket_date='1000-01-01' ORDER BY item_key`, uid),
		"deletion":  d.UserDeletionInfo(uid),
	}
}

func firstMap(rows []map[string]any) map[string]any {
	if len(rows) == 0 {
		return map[string]any{}
	}
	return rows[0]
}

// AdminUser360Compact 是概览抽屉使用的轻量单用户视图：只返回账户摘要、
// 最近持仓/成交/决策/登录/备注，不加载完整流水与轨迹，完整明细仍走 AdminUser360。
func (d *DB) AdminUser360Compact(uid int64) map[string]any {
	user := firstMap(d.adminRows(`SELECT u.id,u.username,u.nickname,u.avatar,u.role,u.status,u.risk_level,
		u.created_at,u.last_login_at,COALESCE(l.mode,'advise') AS mode,COALESCE(l.enabled,0) AS llm_enabled,
		COALESCE(r.status,'disarmed') AS auto_status,COALESCE(r.paused_reason,'') AS paused_reason,
		COALESCE(r.last_run_at,'') AS last_run_at
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id
		LEFT JOIN auto_state r ON r.user_id=u.id WHERE u.id=?`, uid))
	weekStart := time.Now().AddDate(0, 0, -6).Format("2006-01-02")
	account := firstMap(d.adminRows(`SELECT a.user_id,a.cash,a.total_cost,a.invested_capital,a.initial_capital,
		COALESCE(a.cash,0)+COALESCE((SELECT SUM(p.market_value) FROM positions p WHERE p.user_id=a.user_id),0) AS total_assets,
		(SELECT COUNT(1) FROM positions p WHERE p.user_id=a.user_id) AS position_count,
		(SELECT SUM(l.day_profit) FROM ledger l WHERE l.user_id=a.user_id AND l.date>=?) AS week_profit
		FROM accounts a WHERE a.user_id=?`, weekStart, uid))
	return map[string]any{
		"user": user, "account": account,
		"positions": d.adminRows(`SELECT code,name,shares,avg_cost,current_price,market_value,profit,profit_pct,stop_loss_triggered
			FROM positions WHERE user_id=? ORDER BY market_value DESC LIMIT 8`, uid),
		"equity_series": d.adminRows(`SELECT date,total_assets FROM ledger WHERE user_id=?
			AND date>=? ORDER BY date`, uid, weekStart),
		"trades": d.adminRows(`SELECT id,code,name,side,shares,price,amount,source,time
			FROM trades WHERE user_id=? ORDER BY id DESC LIMIT 6`, uid),
		"decisions": d.adminRows(`SELECT id,date,code,name,action,shares,price,mode,status,executed,created_at
			FROM decisions WHERE kind='log' AND user_id=? ORDER BY id DESC LIMIT 6`, uid),
		"logins": d.adminRows(`SELECT CASE WHEN status='success' THEN 1 ELSE 0 END AS success,source_id AS ip,summary AS reason,created_at FROM events WHERE namespace='system' AND kind='login' AND user_id=? ORDER BY id DESC LIMIT 5`, uid),
		"notes":  d.adminRows(`SELECT id,category AS kind,detail AS content,actor_name AS created_by,created_at FROM events WHERE namespace='admin' AND kind='admin_user_note' AND target_user_id=? ORDER BY id DESC LIMIT 5`, uid),
	}
}

// AdminMarketQuality 市场数据质量：核心池覆盖率、最新交易日缺失、异常与公司行为。
func (d *DB) AdminMarketQuality() map[string]any {
	total := d.adminCount(`SELECT COUNT(1) FROM stock_meta`)
	withBars := d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE EXISTS(SELECT 1 FROM market_daily b WHERE b.code=m.code)`)
	latest := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`)
	expectedDay := d.latestCompletedTradeDay(latest)
	stale := 0
	if expectedDay != "" {
		stale = d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE EXISTS(SELECT 1 FROM market_daily b WHERE b.code=m.code)
			AND NOT EXISTS(SELECT 1 FROM market_daily b WHERE b.code=m.code AND b.trade_date>=?)`, expectedDay)
	}
	missing := d.adminCount(`SELECT COUNT(1) FROM stock_meta m WHERE NOT EXISTS(SELECT 1 FROM market_daily b WHERE b.code=m.code)`)
	badOHLC := d.adminCount(`SELECT COUNT(1) FROM market_daily WHERE high>0 AND low>0 AND (high<low OR close>high OR close<low OR open>high OR open<low)`)
	zeroVol := d.adminCount(`SELECT COUNT(1) FROM market_daily WHERE volume<=0`)
	return map[string]any{
		"scope": "核心股票池", "total": total, "with_bars": withBars, "missing": missing, "stale": stale,
		"latest_trade_day": expectedDay,
		"coverage_pct": func() float64 {
			if total == 0 {
				return 0
			}
			return float64(withBars) / float64(total) * 100
		}(),
		"latest_bar": latest, "bad_ohlc": badOHLC, "zero_volume": zeroVol,
		"calendar_days":     d.adminCount(`SELECT COUNT(1) FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND flag=1`),
		"corporate_actions": d.adminCount(`SELECT COUNT(1) FROM corporate_actions`),
		"actions_list":      d.adminRows(`SELECT code,ex_date,type,cash_per_share,share_ratio FROM corporate_actions ORDER BY ex_date DESC LIMIT 120`),
		"calendar_list":     d.adminRows(`SELECT bucket_date AS date,flag AS is_open,COALESCE(data_json,'{}') AS note FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND bucket_date<=? ORDER BY bucket_date DESC LIMIT 120`, time.Now().Format("2006-01-02")),
		"stocks": d.adminRows(`SELECT m.code,COALESCE(NULLIF(m.name,''),(SELECT p.name FROM positions p WHERE p.code=m.code AND p.name<>'' LIMIT 1),'') AS name,m.board,m.limit_pct,m.is_st,m.status,
			(SELECT MAX(trade_date) FROM market_daily b WHERE b.code=m.code) AS latest_bar,
			(SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code) AS bar_count
			FROM stock_meta m ORDER BY m.code LIMIT 300`),
	}
}

// latestCompletedTradeDay 返回最近一个应已完成日线同步的交易日：
// 交易日 15:30 前仍以上一交易日为基准，避免盘中把正常数据判成陈旧。
func (d *DB) latestCompletedTradeDay(latestBar string) string {
	now := time.Now()
	today := now.Format("2006-01-02")
	latest := d.adminString(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND flag=1 AND bucket_date<=?`, today)
	if latest == "" {
		return latestBar
	}
	if latest == today && (now.Hour() < 15 || (now.Hour() == 15 && now.Minute() < 30)) {
		prev := d.adminString(`SELECT COALESCE(MAX(bucket_date),'') FROM app_state WHERE namespace='read.calendar' AND owner_id=0 AND flag=1 AND bucket_date<?`, latest)
		if prev != "" {
			return prev
		}
	}
	return latest
}

// AdminStockDetail 个股 360：元数据、K 线、公司行为、持仓与挂单关联。
func (d *DB) AdminStockDetail(code string) map[string]any {
	return map[string]any{
		"meta":    firstMap(d.adminRows(`SELECT code,COALESCE(NULLIF(name,''),(SELECT p.name FROM positions p WHERE p.code=stock_meta.code AND p.name<>'' LIMIT 1),'') AS name,board,limit_pct,is_st,status FROM stock_meta WHERE code=?`, code)),
		"bars":    d.adminRows(`SELECT trade_date AS date,open,high,low,close,volume,amount,source FROM market_daily WHERE code=? ORDER BY trade_date DESC LIMIT 120`, code),
		"actions": d.adminRows(`SELECT ex_date,type,cash_per_share,share_ratio FROM corporate_actions WHERE code=? ORDER BY ex_date DESC LIMIT 40`, code),
		"positions": d.adminRows(`SELECT u.username,p.shares,p.avg_cost,p.current_price,p.market_value,p.profit_pct
			FROM positions p JOIN users u ON u.id=p.user_id WHERE p.code=? AND u.role='member' ORDER BY p.market_value DESC`, code),
		"orders": d.adminRows(`SELECT o.id,u.username,o.side,o.shares,o.limit_price,o.status,o.created_at
			FROM orders o JOIN users u ON u.id=o.user_id WHERE o.code=? AND o.status IN ('trigger_wait','submitted','partial') AND u.role='member' ORDER BY o.id DESC LIMIT 40`, code),
		"health": d.AdminStockHealth(code),
	}
}

// AdminStockImpact 元数据变更前影响面。
func (d *DB) AdminStockImpact(code string) map[string]any {
	return map[string]any{
		"exists":     d.adminCount(`SELECT COUNT(1) FROM stock_meta WHERE code=?`, code),
		"positions":  d.adminCount(`SELECT COUNT(1) FROM positions WHERE code=? AND shares>0`, code),
		"orders":     d.adminCount(`SELECT COUNT(1) FROM orders WHERE code=? AND status IN ('trigger_wait','submitted','partial')`, code),
		"watchlist":  d.adminCount(`SELECT COUNT(1) FROM app_state WHERE namespace='watchlist' AND bucket_date='1000-01-01' AND item_key=?`, code),
		"bar_count":  d.adminCount(`SELECT COUNT(1) FROM market_daily WHERE code=?`, code),
		"latest_bar": d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily WHERE code=?`, code),
	}
}

// AdminMarketPool 核心股票池：健康分、入选评分、角色分层、结构画像与数量口径。
func (d *DB) AdminMarketPool(q, health string) map[string]any {
	rows := d.adminRows(`SELECT m.code,
		COALESCE(NULLIF(m.name,''),(SELECT p.name FROM positions p WHERE p.code=m.code AND p.name<>'' LIMIT 1),'') AS name,
		m.board,m.limit_pct,m.is_st,m.status,
		(SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code) AS bar_count,
		(SELECT MAX(b.trade_date) FROM market_daily b WHERE b.code=m.code) AS latest_bar,
		(SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code AND b.high>0 AND b.low>0
			AND (b.high<b.low OR b.close>b.high OR b.close<b.low OR b.open>b.high OR b.open<b.low)) AS bad_ohlc,
		(SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code AND b.volume<=0) AS zero_volume,
		(SELECT AVG(CASE WHEN bb.amount>0 THEN bb.amount ELSE bb.volume*bb.close*100 END)
			FROM (SELECT amount,volume,close FROM market_daily b2 WHERE b2.code=m.code ORDER BY b2.trade_date DESC LIMIT 20) bb) AS avg_amount_20,
		(SELECT close FROM market_daily b WHERE b.code=m.code ORDER BY b.trade_date DESC LIMIT 1) AS last_close,
		(SELECT close FROM market_daily b WHERE b.code=m.code ORDER BY b.trade_date DESC LIMIT 1 OFFSET 19) AS close_20,
		(SELECT COUNT(1) FROM positions p WHERE p.code=m.code AND p.shares>0) AS positions,
		(SELECT COUNT(1) FROM orders o WHERE o.code=m.code AND o.status IN ('trigger_wait','submitted','partial')) AS orders,
		(SELECT COUNT(1) FROM app_state w WHERE w.namespace='watchlist' AND w.bucket_date='1000-01-01' AND w.item_key=m.code) AS watchlist
		FROM stock_meta m ORDER BY m.code`)
	latest := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`)
	expected := d.latestCompletedTradeDay(latest)

	all := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		hs, hg, issues := d.adminStockHealth(row, expected)
		missing := fmt.Sprint(row["bar_count"]) == "0" || row["bar_count"] == nil
		stale := expected != "" && fmt.Sprint(row["latest_bar"]) != "" && fmt.Sprint(row["latest_bar"]) < expected
		row["health_score"] = hs
		row["health_grade"] = hg
		row["health_issues"] = strings.Join(issues, "；")
		row["stale"] = stale
		row["missing"] = missing
		ss, sg, role, reasons := d.adminPoolSelection(row, expected)
		row["selection_score"] = ss
		row["selection_grade"] = sg
		row["role"] = role
		row["selection_reason"] = strings.Join(reasons, " · ")
		if last, _ := numFloat(row["last_close"]); last > 0 {
			if base, _ := numFloat(row["close_20"]); base > 0 {
				row["ret20"] = math.Round((last/base-1)*1000) / 10
			}
		}
		all = append(all, row)
	}

	// 排名按入选评分，仅用于池内横向比较；不改变 AI 可交易范围。
	ranked := make([]map[string]any, len(all))
	copy(ranked, all)
	sort.SliceStable(ranked, func(i, j int) bool {
		si, _ := numFloat(ranked[i]["selection_score"])
		sj, _ := numFloat(ranked[j]["selection_score"])
		if si != sj {
			return si > sj
		}
		hi, _ := numFloat(ranked[i]["health_score"])
		hj, _ := numFloat(ranked[j]["health_score"])
		if hi != hj {
			return hi > hj
		}
		return fmt.Sprint(ranked[i]["code"]) < fmt.Sprint(ranked[j]["code"])
	})
	for i, row := range ranked {
		row["pool_rank"] = i + 1
		// 角色按池内相对分层：前 1/3 核心、中 1/3 观察、后 1/3 候补；风险优先覆盖。
		coreCut := int(math.Ceil(float64(len(ranked)) / 3))
		watchCut := int(math.Ceil(float64(len(ranked)) * 2 / 3))
		if row["missing"].(bool) {
			row["role"] = "risk"
			continue
		}
		score, _ := numFloat(row["selection_score"])
		switch {
		case i < coreCut && score >= 80:
			row["role"] = "core"
		case i < watchCut && score >= 65:
			row["role"] = "watch"
		default:
			row["role"] = "reserve"
		}
	}

	q = strings.ToLower(strings.TrimSpace(q))
	items := make([]map[string]any, 0, len(all))
	for _, row := range ranked {
		if q != "" && !strings.Contains(strings.ToLower(fmt.Sprint(row["code"])+" "+fmt.Sprint(row["name"])), q) {
			continue
		}
		score, _ := numFloat(row["health_score"])
		switch strings.ToLower(strings.TrimSpace(health)) {
		case "ok", "excellent":
			if score < 90 {
				continue
			}
		case "warn":
			if score < 60 || score >= 90 {
				continue
			}
		case "risk":
			if score >= 60 {
				continue
			}
		case "missing":
			if !row["missing"].(bool) {
				continue
			}
		}
		items = append(items, row)
	}
	// 列表默认按管理优先级：缺失/低健康分在前，便于先处理风险；pool_rank 仍保留评分序。
	sort.SliceStable(items, func(i, j int) bool {
		hi, _ := numFloat(items[i]["health_score"])
		hj, _ := numFloat(items[j]["health_score"])
		if hi != hj {
			return hi < hj
		}
		si, _ := numFloat(items[i]["selection_score"])
		sj, _ := numFloat(items[j]["selection_score"])
		if si != sj {
			return si > sj
		}
		return fmt.Sprint(items[i]["code"]) < fmt.Sprint(items[j]["code"])
	})

	summary := map[string]any{"total": len(all), "visible": len(items), "ok": 0, "warn": 0, "risk": 0, "missing": 0}
	boardCounts := map[string]int{"main": 0, "gem": 0, "star": 0, "bse": 0, "other": 0}
	roleCounts := map[string]int{"core": 0, "watch": 0, "reserve": 0, "risk": 0}
	scoreSum := 0.0
	for _, row := range all {
		score, _ := numFloat(row["health_score"])
		switch {
		case row["missing"].(bool):
			summary["missing"] = summary["missing"].(int) + 1
		case score >= 90:
			summary["ok"] = summary["ok"].(int) + 1
		case score >= 60:
			summary["warn"] = summary["warn"].(int) + 1
		default:
			summary["risk"] = summary["risk"].(int) + 1
		}
		board := fmt.Sprint(row["board"])
		if _, ok := boardCounts[board]; ok {
			boardCounts[board]++
		} else {
			boardCounts["other"]++
		}
		role := fmt.Sprint(row["role"])
		if _, ok := roleCounts[role]; ok {
			roleCounts[role]++
		}
		ss, _ := numFloat(row["selection_score"])
		scoreSum += ss
	}
	if len(all) > 0 {
		summary["avg_selection"] = math.Round(scoreSum/float64(len(all))*10) / 10
	} else {
		summary["avg_selection"] = 0
	}
	summary["board_counts"] = boardCounts
	summary["role_counts"] = roleCounts

	total := len(all)
	state := "target"
	if total < MarketPoolMin {
		state = "under_min"
	} else if total < MarketPoolTarget {
		state = "under"
	} else if total > MarketPoolSoftMax {
		state = "over_soft"
	}
	if total > MarketPoolMax {
		state = "over_max"
	}

	rules := map[string]any{
		"version": "pool-rules-2026.12",
		"target":  MarketPoolTarget, "min": MarketPoolMin, "max": MarketPoolMax, "soft_max": MarketPoolSoftMax,
		"admission": []map[string]any{
			{"key": "snapshot", "label": "当前全市场快照真实存在", "hard": true},
			{"key": "tradeable", "label": "非 ST、非停牌、价格 > 0", "hard": true},
			{"key": "bars", "label": "日线 ≥ 60 根，最新日线与最近交易日一致", "hard": false},
			{"key": "liquidity", "label": "20 日日均成交额 ≥ 5000 万元", "hard": false},
			{"key": "quality", "label": "无 OHLC 非法、无零成交量", "hard": false},
			{"key": "trend", "label": "20 日涨幅在 -15% ~ +30% 之间", "hard": false},
		},
		"quantity_note": "目标 15 只；低于 10 只必须补池，超过 18 只提示精简，20 只拒绝新增。",
		"display_note":  "入页即加载；日线健康按最近交易日判定，行情价按快照缓存，不自动轮询；20 日均额在日线 amount 缺失时按成交量×收盘价×100 估算。",
	}

	return map[string]any{
		"items": items, "summary": summary, "expected_day": expected, "latest_bar": latest,
		"scope": "核心股票池", "rules": rules,
		"quantity": map[string]any{
			"state": state, "total": total, "gap": MarketPoolTarget - total,
			"target": MarketPoolTarget, "min": MarketPoolMin, "max": MarketPoolMax, "soft_max": MarketPoolSoftMax,
		},
	}
}

// adminPoolSelection 计算池内入选评分/等级/运营角色；角色仅用于优先级，不改变 AI 可交易范围。
func (d *DB) adminPoolSelection(row map[string]any, expected string) (int, string, string, []string) {
	health, _ := numFloat(row["health_score"])
	if row["missing"].(bool) {
		return 0, "D", "risk", []string{"无日线，无法评估"}
	}
	liq := 0
	avgAmount, _ := numFloat(row["avg_amount_20"])
	switch {
	case avgAmount >= 1e9:
		liq = 25
	case avgAmount >= 5e8:
		liq = 22
	case avgAmount >= 2e8:
		liq = 18
	case avgAmount >= 1e8:
		liq = 14
	case avgAmount >= 5e7:
		liq = 9
	case avgAmount > 0:
		liq = 4
	}
	ret20 := 0.0
	lastClose, _ := numFloat(row["last_close"])
	close20, _ := numFloat(row["close_20"])
	if close20 > 0 && lastClose > 0 {
		ret20 = (lastClose/close20 - 1) * 100
	}
	trend := 0
	switch {
	case ret20 >= 30:
		trend = 6
	case ret20 >= 10:
		trend = 15
	case ret20 >= 0:
		trend = 12
	case ret20 >= -8:
		trend = 8
	case ret20 >= -15:
		trend = 4
	}
	fresh := 10
	if row["stale"].(bool) {
		fresh = 0
	}
	stability := 5
	bad, _ := numFloat(row["bad_ohlc"])
	zero, _ := numFloat(row["zero_volume"])
	if bad > 0 || zero > 0 {
		stability = 0
	}
	score := int(math.Round(health*0.45)) + liq + trend + fresh + stability
	if score > 100 {
		score = 100
	}
	grade := "D"
	switch {
	case score >= 85:
		grade = "A"
	case score >= 70:
		grade = "B"
	case score >= 55:
		grade = "C"
	}
	role := "reserve"
	if score >= 80 && health >= 90 {
		role = "core"
	} else if score >= 65 {
		role = "watch"
	}
	reasons := []string{}
	if liq >= 18 {
		reasons = append(reasons, "流动性充足")
	} else if liq >= 9 {
		reasons = append(reasons, "流动性一般")
	} else {
		reasons = append(reasons, "流动性不足")
	}
	if close20 > 0 {
		reasons = append(reasons, fmt.Sprintf("20日 %+.1f%%", ret20))
	} else {
		reasons = append(reasons, "20日样本不足")
	}
	if row["stale"].(bool) {
		reasons = append(reasons, "日线滞后")
	} else {
		reasons = append(reasons, "日线及时")
	}
	if bad > 0 || zero > 0 {
		reasons = append(reasons, "存在异常成交")
	}
	return score, grade, role, reasons
}

func (d *DB) adminStockHealth(row map[string]any, expected string) (int, string, []string) {
	bars, _ := numFloat(row["bar_count"])
	bad, _ := numFloat(row["bad_ohlc"])
	zero, _ := numFloat(row["zero_volume"])
	latest := fmt.Sprint(row["latest_bar"])
	if latest == "<nil>" {
		latest = ""
	}
	if bars == 0 {
		return 0, "缺失", []string{"无日线数据"}
	}
	score := 100
	issues := []string{}
	if expected != "" && (latest == "" || latest < expected) {
		score -= 35
		issues = append(issues, "日线未到最新交易日")
	}
	if bars < 60 {
		score -= 15
		issues = append(issues, "日线不足 60 根")
	}
	if bad > 0 {
		score -= 10
		issues = append(issues, fmt.Sprintf("OHLC 异常 %d 条", int(bad)))
	}
	if zero > 0 {
		score -= 5
		issues = append(issues, fmt.Sprintf("零成交量 %d 条", int(zero)))
	}
	if score < 0 {
		score = 0
	}
	grade := "差"
	switch {
	case score >= 90:
		grade = "优"
	case score >= 75:
		grade = "良"
	case score >= 60:
		grade = "中"
	}
	if len(issues) == 0 {
		issues = append(issues, "覆盖、时效与量价正常")
	}
	return score, grade, issues
}

// AdminStockHealth 单只标的健康分，个股 360 复用。
func (d *DB) AdminStockHealth(code string) map[string]any {
	rows := d.adminRows(`SELECT m.code,m.name,
		(SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code) AS bar_count,
		(SELECT MAX(b.trade_date) FROM market_daily b WHERE b.code=m.code) AS latest_bar,
		(SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code AND b.high>0 AND b.low>0
			AND (b.high<b.low OR b.close>b.high OR b.close<b.low OR b.open>b.high OR b.open<b.low)) AS bad_ohlc,
		(SELECT COUNT(1) FROM market_daily b WHERE b.code=m.code AND b.volume<=0) AS zero_volume
		FROM stock_meta m WHERE m.code=?`, code)
	if len(rows) == 0 {
		return map[string]any{"health_score": 0, "health_grade": "缺失", "health_issues": "不在股票池"}
	}
	latest := d.adminString(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`)
	expected := d.latestCompletedTradeDay(latest)
	score, grade, issues := d.adminStockHealth(rows[0], expected)
	return map[string]any{"health_score": score, "health_grade": grade, "health_issues": strings.Join(issues, "；")}
}

// AdminAddStockMeta 只新增，不覆盖已存在标的，避免管理端误改主数据。
func (d *DB) AdminAddStockMeta(code, name, board, status string, limitPct float64, isST bool) error {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" {
		return fmt.Errorf("代码不能为空")
	}
	if d.adminCount(`SELECT COUNT(1) FROM stock_meta WHERE code=?`, code) > 0 {
		return fmt.Errorf("已在股票池")
	}
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("股票名称不能为空")
	}
	return d.AdminUpdateStockMeta(code, name, board, status, limitPct, isST)
}

// AdminDeleteStockMeta 移出核心池；有持仓或待成交挂单时拒绝，避免交易链路断档。
// 自选股关联会随池移除，日线历史保留用于审计与回溯。
func (d *DB) AdminDeleteStockMeta(code string) (int, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	var exists int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM stock_meta WHERE code=?`, code).Scan(&exists)
	if exists == 0 {
		return 0, fmt.Errorf("标的不在股票池")
	}
	impact := d.AdminStockImpact(code)
	positions, _ := numFloat(impact["positions"])
	orders, _ := numFloat(impact["orders"])
	if positions > 0 || orders > 0 {
		return 0, fmt.Errorf("存在持仓 %d 个、待成交挂单 %d 个，禁止移出股票池", int(positions), int(orders))
	}
	tx, err := d.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`DELETE FROM app_state WHERE namespace='watchlist' AND bucket_date='1000-01-01' AND item_key=?`, code)
	if err != nil {
		return 0, err
	}
	watch, _ := res.RowsAffected()
	if _, err := tx.Exec(`DELETE FROM stock_meta WHERE code=?`, code); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(watch), nil
}

// MarketSourceEvent 是全市场快照每次抓取的健康事件，用于 7 日命中率与告警复盘。
type MarketSourceEvent struct {
	ObservedAt    string
	SnapshotID    string
	Session       string
	Source        string
	PrimarySource string
	Fallback      bool
	OK            bool
	Universe      int
	Expected      int
	Completeness  float64
	LatencyMS     int
	Error         string
	Health        string
}

// RecordMarketSourceEvent 落一条快照抓取事件；写入失败不阻断行情主链路。
func (d *DB) RecordMarketSourceEvent(e MarketSourceEvent) {
	observed := strings.TrimSpace(e.ObservedAt)
	if observed == "" {
		observed = time.Now().Format("2006-01-02 15:04:05")
	}
	day := observed
	if len(day) >= 10 {
		day = day[:10]
	}
	source := strings.TrimSpace(e.Source)
	if source == "" {
		source = "unknown"
	}
	_, _ = d.db.Exec(`INSERT INTO events
		(namespace,kind,source_id,biz_date,title,category,summary,fallback,flag_ok,universe,expected,completeness,latency_ms,detail,level,created_at,updated_at)
		VALUES ('source','market',?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		source, day, e.SnapshotID, e.Session, e.PrimarySource, boolInt(e.Fallback), boolInt(e.OK),
		e.Universe, e.Expected, e.Completeness, e.LatencyMS, e.Error, e.Health, observed, observed)
}

// AdminMarketSourceHits 返回近 N 日全市场快照抓取趋势、来源拆分与最近事件。
func (d *DB) AdminMarketSourceHits(days int) map[string]any {
	if days < 1 {
		days = 7
	}
	if days > 30 {
		days = 30
	}
	now := time.Now()
	start := now.AddDate(0, 0, -(days - 1))
	startDay := start.Format("2006-01-02")
	rows := d.adminRows(`SELECT biz_date AS observed_date,COUNT(1) AS total,
		SUM(CASE WHEN flag_ok=1 THEN 1 ELSE 0 END) AS success,
		SUM(CASE WHEN flag_ok=1 AND fallback=0 THEN 1 ELSE 0 END) AS primary_hits,
		SUM(CASE WHEN fallback=1 THEN 1 ELSE 0 END) AS fallback,
		SUM(CASE WHEN flag_ok=0 THEN 1 ELSE 0 END) AS failed,
		AVG(latency_ms) AS avg_latency, MAX(latency_ms) AS max_latency
		FROM events WHERE namespace='source' AND kind='market' AND biz_date>=? GROUP BY biz_date`, startDay)
	type agg struct{ total, success, primary, fallback, failed, avg, max float64 }
	byDay := map[string]*agg{}
	for _, row := range rows {
		a := &agg{}
		a.total, _ = numFloat(row["total"])
		a.success, _ = numFloat(row["success"])
		a.primary, _ = numFloat(row["primary_hits"])
		a.fallback, _ = numFloat(row["fallback"])
		a.failed, _ = numFloat(row["failed"])
		a.avg, _ = numFloat(row["avg_latency"])
		a.max, _ = numFloat(row["max_latency"])
		byDay[fmt.Sprint(row["observed_date"])] = a
	}
	var total, success, primary, fallback, failed, latencySum, latencyN float64
	trend := make([]map[string]any, 0, days)
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		a := byDay[day]
		item := map[string]any{"date": day, "total": 0, "success": 0, "primary_hits": 0, "fallback": 0, "failed": 0,
			"primary_hit_rate": 0.0, "success_rate": 0.0, "fallback_rate": 0.0, "avg_latency": 0.0, "max_latency": 0.0}
		if a != nil {
			item["total"] = int(a.total)
			item["success"] = int(a.success)
			item["primary_hits"] = int(a.primary)
			item["fallback"] = int(a.fallback)
			item["failed"] = int(a.failed)
			item["avg_latency"] = a.avg
			item["max_latency"] = a.max
			if a.total > 0 {
				item["primary_hit_rate"] = a.primary / a.total * 100
				item["success_rate"] = a.success / a.total * 100
				item["fallback_rate"] = a.fallback / a.total * 100
			}
			total += a.total
			success += a.success
			primary += a.primary
			fallback += a.fallback
			failed += a.failed
			latencySum += a.avg * a.total
			latencyN += a.total
		}
		trend = append(trend, item)
	}
	avgLatency := 0.0
	if latencyN > 0 {
		avgLatency = latencySum / latencyN
	}
	summary := map[string]any{"attempts": int(total), "success": int(success), "primary_hits": int(primary),
		"fallback": int(fallback), "failed": int(failed), "avg_latency": avgLatency}
	if total > 0 {
		summary["primary_hit_rate"] = primary / total * 100
		summary["success_rate"] = success / total * 100
		summary["fallback_rate"] = fallback / total * 100
	} else {
		summary["primary_hit_rate"] = 0.0
		summary["success_rate"] = 0.0
		summary["fallback_rate"] = 0.0
	}
	sourceRows := d.adminRows(`SELECT source_id AS source,COUNT(1) AS attempts,
		SUM(CASE WHEN flag_ok=1 THEN 1 ELSE 0 END) AS success,
		SUM(CASE WHEN fallback=1 THEN 1 ELSE 0 END) AS fallback,
		SUM(CASE WHEN flag_ok=0 THEN 1 ELSE 0 END) AS failed,
		AVG(latency_ms) AS avg_latency
		FROM events WHERE namespace='source' AND kind='market' AND biz_date>=? GROUP BY source_id ORDER BY attempts DESC`, startDay)
	for _, r := range sourceRows {
		attempts, _ := numFloat(r["attempts"])
		ok, _ := numFloat(r["success"])
		if attempts > 0 {
			r["success_rate"] = ok / attempts * 100
		} else {
			r["success_rate"] = 0.0
		}
	}
	recent := d.adminRows(`SELECT id,created_at AS observed_at,title AS snapshot_id,category AS session,source_id AS source,summary AS primary_source,fallback,flag_ok AS ok,universe,expected,
		completeness,latency_ms,detail AS error,level AS health FROM events WHERE namespace='source' AND kind='market' ORDER BY id DESC LIMIT 30`)
	return map[string]any{"days": days, "generated_at": now.Format("2006-01-02 15:04:05"),
		"start_date": startDay, "summary": summary, "trend": trend, "sources": sourceRows, "recent": recent}
}

// AdminUpdateStockMeta 编辑股票主数据；调用方负责影响确认与审计。
func (d *DB) AdminUpdateStockMeta(code, name, board, status string, limitPct float64, isST bool) error {
	code = strings.ToLower(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	board = strings.ToLower(strings.TrimSpace(board))
	status = strings.ToLower(strings.TrimSpace(status))
	if code == "" {
		return fmt.Errorf("代码不能为空")
	}
	if len([]rune(name)) > 40 {
		return fmt.Errorf("股票名称不能超过 40 字")
	}
	switch board {
	case "main", "gem", "star", "bse":
	default:
		return fmt.Errorf("板块必须是 main/gem/star/bse")
	}
	switch status {
	case "normal", "suspended", "delisted":
	default:
		return fmt.Errorf("状态必须是 normal/suspended/delisted")
	}
	if limitPct <= 0 || limitPct > 1 {
		return fmt.Errorf("涨跌停比例必须在 (0,1] 之间")
	}
	_, err := d.db.Exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES(?,?,?,?,?,?)
		ON CONFLICT(code) DO UPDATE SET name=excluded.name,board=excluded.board,limit_pct=excluded.limit_pct,
		is_st=excluded.is_st,status=excluded.status`,
		code, name, board, limitPct, boolInt(isST), status)
	return err
}

// AdminDecisionEffect 决策后 1/3/5 个交易日的价格效果（按决策方向计算）。
func (d *DB) AdminDecisionEffect(limit int) []map[string]any {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows := d.adminRows(`SELECT d.id,d.date,d.code,d.action,d.price,d.status,d.executed,u.username,
		(SELECT close FROM market_daily b WHERE b.code=d.code AND b.trade_date>d.trade_date ORDER BY b.trade_date LIMIT 1 OFFSET 0) AS c1,
		(SELECT close FROM market_daily b WHERE b.code=d.code AND b.trade_date>d.trade_date ORDER BY b.trade_date LIMIT 1 OFFSET 2) AS c3,
		(SELECT close FROM market_daily b WHERE b.code=d.code AND b.trade_date>d.trade_date ORDER BY b.trade_date LIMIT 1 OFFSET 4) AS c5
		FROM decisions d LEFT JOIN users u ON u.id=d.user_id
		WHERE d.kind='log' AND d.price>0 ORDER BY d.id DESC LIMIT ?`, limit)
	for _, r := range rows {
		price, _ := numFloat(r["price"])
		sign := 1.0
		if strings.EqualFold(fmt.Sprint(r["action"]), "sell") {
			sign = -1
		}
		for _, k := range []string{"c1", "c3", "c5"} {
			if v, ok := numFloat(r[k]); ok && price > 0 {
				r[k+"_ret"] = sign * (v/price - 1) * 100
			}
		}
	}
	return rows
}

// AdminTradeDetail 成交详情：订单与决策链路。
func (d *DB) AdminTradeDetail(id int64) map[string]any {
	return map[string]any{
		"trade": firstMap(d.adminRows(`SELECT t.id,t.user_id,u.username,t.code,t.name,t.side,t.shares,t.price,t.amount,
			t.commission,t.stamp_tax,t.reason,COALESCE(t.decision_id,0) AS decision_id,COALESCE(t.order_id,0) AS order_id,
			COALESCE(t.source,'') AS source,t.time FROM trades t LEFT JOIN users u ON u.id=t.user_id WHERE t.id=?`, id)),
		"order": firstMap(d.adminRows(`SELECT o.id,o.status,o.limit_price,o.shares,o.frozen_cash,o.frozen_shares,o.created_at,o.filled_at
			FROM orders o JOIN trades t ON t.order_id=o.id WHERE t.id=? ORDER BY t.id DESC LIMIT 1`, id)),
		"decision": firstMap(d.adminRows(`SELECT d.id,d.date,d.code,d.action,d.shares,d.price,d.score,d.reason,d.status,d.executed,d.created_at
			FROM decisions d JOIN trades t ON t.decision_id=d.id WHERE d.kind='log' AND t.id=? ORDER BY t.id DESC LIMIT 1`, id)),
	}
}

// AdminTradeCenter 交易中心：成交、挂单、流水、异常对账。
func (d *DB) AdminTradeCenter(filters map[string]string, page, size int) map[string]any {
	page, size = normPage(page, size)
	today := time.Now().Format("2006-01-02")
	todayEnd := nextDayKey(today)
	q := strings.TrimSpace(filters["q"])
	where := []string{"u.status<>'deleted'"}
	args := []any{}
	if q != "" {
		where = append(where, "(t.code LIKE ? OR t.name LIKE ? OR u.username LIKE ? OR t.reason LIKE ?)")
		args = append(args, likeArg(q), likeArg(q), likeArg(q), likeArg(q))
	}
	if v := filters["source"]; v != "" && v != "all" {
		where = append(where, "COALESCE(t.source,'')=?")
		args = append(args, v)
	}
	if v := filters["from"]; v != "" {
		where = append(where, "t.time>=?")
		args = append(args, v)
	}
	if v := filters["to"]; v != "" {
		where = append(where, "t.time<?")
		args = append(args, nextDayKey(v))
	}
	base := ` FROM trades t LEFT JOIN users u ON u.id=t.user_id WHERE ` + strings.Join(where, " AND ")
	total := d.adminCount(`SELECT COUNT(1)`+base, args...)
	trades := d.adminRows(`SELECT t.id,t.user_id,u.username,t.code,t.name,t.side,t.shares,t.price,t.amount,
		t.commission,t.stamp_tax,t.reason,COALESCE(t.decision_id,0) AS decision_id,COALESCE(t.order_id,0) AS order_id,
		COALESCE(t.source,'') AS source,t.time`+base+` ORDER BY t.id DESC LIMIT ? OFFSET ?`,
		append(args, size, (page-1)*size)...)
	orders := d.adminRows(`SELECT o.id,o.user_id,u.username,o.code,o.name,o.side,o.order_type,o.trigger_type,o.trigger_price,o.action,o.shares,o.limit_price,o.status,
		COALESCE(o.filled_shares,0) AS filled_shares,COALESCE(o.avg_fill_price,0) AS avg_fill_price,
		COALESCE(o.frozen_cash,0) AS frozen_cash,COALESCE(o.frozen_shares,0) AS frozen_shares,
		COALESCE(o.actor,'') AS source,o.created_at,CASE WHEN COALESCE(o.filled_at,'')<>'' THEN o.filled_at ELSE o.updated_at END AS filled_at
		FROM orders o LEFT JOIN users u ON u.id=o.user_id
		WHERE u.status<>'deleted' ORDER BY o.id DESC LIMIT 120`)
	flows := d.adminRows(`SELECT f.id,f.user_id,u.username,f.type,f.amount,f.balance_after AS balance,f.reason,f.created_at
		FROM cash_ledger f LEFT JOIN users u ON u.id=f.user_id
		WHERE f.ref_type='fund' AND u.status<>'deleted' ORDER BY f.id DESC LIMIT 120`)
	issues := map[string]any{
		"negative_cash":   d.adminCount(`SELECT COUNT(1) FROM accounts a JOIN users u ON u.id=a.user_id WHERE a.cash<0 AND u.status<>'deleted'`),
		"unlinked_trades": d.adminCount(`SELECT COUNT(1) FROM trades t JOIN users u ON u.id=t.user_id WHERE COALESCE(t.order_id,0)=0 AND COALESCE(t.decision_id,0)=0 AND COALESCE(t.source,'')='' AND u.status<>'deleted'`),
		"amount_mismatch": d.adminCount(`SELECT COUNT(1) FROM trades t JOIN users u ON u.id=t.user_id WHERE abs(t.amount-t.shares*t.price)>0.05 AND u.status<>'deleted'`),
	}
	maxWeight := d.adminFloat(`SELECT COALESCE(MAX(p.market_value/NULLIF(COALESCE(a.cash,0)+
		(SELECT COALESCE(SUM(p2.market_value),0) FROM positions p2 WHERE p2.user_id=p.user_id),0)),0)
		FROM positions p JOIN accounts a ON a.user_id=p.user_id JOIN users u ON u.id=p.user_id
		WHERE u.role='member' AND u.status<>'deleted'`)
	todayTrades := d.adminCount(`SELECT COUNT(1) FROM trades t JOIN users u ON u.id=t.user_id WHERE t.time>=? AND t.time<? AND u.status<>'deleted'`, today, todayEnd)
	cash := d.adminFloat(`SELECT COALESCE(SUM(a.cash),0) FROM accounts a JOIN users u ON u.id=a.user_id
		WHERE u.role='member' AND u.status<>'deleted'`)
	posValue := d.adminFloat(`SELECT COALESCE(SUM(p.market_value),0) FROM positions p JOIN users u ON u.id=p.user_id
		WHERE u.role='member' AND u.status<>'deleted'`)
	positions := d.adminRows(`SELECT p.user_id,COALESCE(u.username,'') AS username,p.code,p.name,p.shares,p.avg_cost,
		p.current_price,p.market_value,p.profit,p.profit_pct
		FROM positions p JOIN users u ON u.id=p.user_id WHERE u.role='member' AND u.status<>'deleted'
		ORDER BY p.market_value DESC LIMIT 40`)
	alerts := make([]map[string]any, 0, 4)
	if issues["negative_cash"].(int) > 0 {
		alerts = append(alerts, adminAlert("danger", "负现金账户", fmt.Sprintf("%d 个账户需要核对", issues["negative_cash"])))
	}
	if issues["amount_mismatch"].(int) > 0 {
		alerts = append(alerts, adminAlert("danger", "成交金额不符", fmt.Sprintf("%d 笔成交金额与股数×价格不一致", issues["amount_mismatch"])))
	}
	if issues["unlinked_trades"].(int) > 0 {
		alerts = append(alerts, adminAlert("warn", "无链路成交", fmt.Sprintf("%d 笔成交缺少订单/决策/来源", issues["unlinked_trades"])))
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "交易资金无明显异常", "现金、成交金额与链路未发现硬性异常"))
	}
	return map[string]any{
		"summary": map[string]any{
			"today_trades":            todayTrades,
			"today_turnover":          d.adminFloat(`SELECT COALESCE(SUM(t.amount),0) FROM trades t JOIN users u ON u.id=t.user_id WHERE t.time>=? AND t.time<? AND u.status<>'deleted'`, today, todayEnd),
			"max_position_weight_pct": maxWeight * 100,
			"issues":                  issues,
		},
		"items": trades, "total": total, "page": page, "size": size,
		"orders": orders, "flows": flows,
		"cash": cash, "positions_value": posValue, "positions": positions, "alerts": alerts,
		"today_trades": todayTrades,
		"concentration": d.adminRows(`SELECT u.username,p.code,p.name,p.market_value,
			ROUND(p.market_value/NULLIF(COALESCE(a.cash,0)+
			(SELECT COALESCE(SUM(p2.market_value),0) FROM positions p2 WHERE p2.user_id=p.user_id),0)*100,2) AS weight_pct
			FROM positions p JOIN users u ON u.id=p.user_id JOIN accounts a ON a.user_id=p.user_id
			WHERE u.role='member' AND u.status<>'deleted'
			ORDER BY weight_pct DESC LIMIT 30`),
		"issues": d.adminRows(`SELECT 'negative_cash' AS type, u.username AS subject, printf('%.2f',a.cash) AS detail
			FROM accounts a JOIN users u ON u.id=a.user_id WHERE a.cash<0 AND u.status<>'deleted'
			UNION ALL SELECT 'amount_mismatch', u.username, t.code||' #'||t.id FROM trades t JOIN users u ON u.id=t.user_id WHERE abs(t.amount-t.shares*t.price)>0.05 AND u.status<>'deleted'
			UNION ALL SELECT 'unlinked_trades', u.username, t.code||' #'||t.id
				FROM trades t JOIN users u ON u.id=t.user_id
				WHERE COALESCE(t.order_id,0)=0 AND COALESCE(t.decision_id,0)=0 AND COALESCE(t.source,'')='' AND u.status<>'deleted' LIMIT 50`),
	}
}

// AdminAIQuality AI 中心：模式、运行、决策、轨迹、失败与成本。
func (d *DB) AdminAIQuality() map[string]any {
	today := time.Now().Format("2006-01-02")
	todayEnd := nextDayKey(today)
	modeRows := d.adminRows(`SELECT COALESCE(l.mode,'advise') AS mode, COUNT(1) AS n
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' GROUP BY COALESCE(l.mode,'advise') ORDER BY n DESC`)
	runtime := d.adminRows(`SELECT u.id,u.username,u.nickname,COALESCE(l.mode,'advise') AS mode,
		COALESCE(l.enabled,0) AS enabled,CASE WHEN COALESCE(l.api_key_enc,'')<>'' THEN 1 ELSE 0 END AS has_key,
		COALESCE(l.provider,'') AS provider,COALESCE(l.model_deep,'') AS model_deep,
		COALESCE(r.status,'disarmed') AS status,COALESCE(r.paused_reason,'') AS paused_reason,
		r.last_run_at,r.next_run_at
		FROM users u LEFT JOIN user_llm l ON l.user_id=u.id LEFT JOIN auto_state r ON r.user_id=u.id
		WHERE u.role='member' AND u.status<>'deleted' ORDER BY u.id`)
	aiEnabled := d.adminCount(`SELECT COUNT(1) FROM user_llm l JOIN users u ON u.id=l.user_id WHERE u.role='member' AND u.status<>'deleted' AND l.enabled=1 AND l.api_key_enc<>''`)
	autoRunning := d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id WHERE u.role='member' AND u.status<>'deleted' AND r.status IN ('armed','running')`)
	autoPaused := d.adminCount(`SELECT COUNT(1) FROM auto_state r JOIN users u ON u.id=r.user_id WHERE u.role='member' AND u.status<>'deleted' AND r.status='paused'`)
	todayDecisions := d.adminCount(`SELECT COUNT(1) FROM decisions x JOIN users u ON u.id=x.user_id WHERE x.kind='log' AND u.role='member' AND u.status<>'deleted' AND x.date=?`, today)
	todayFallbacks := d.adminCount(`SELECT COUNT(1) FROM ai_runs t JOIN users u ON u.id=t.user_id WHERE t.record_type='trace' AND u.role='member' AND u.status<>'deleted' AND t.date=? AND t.fallback<>''`, today)
	alerts := make([]map[string]any, 0, 4)
	if autoPaused > 0 {
		alerts = append(alerts, adminAlert("warn", "AI 自主任务暂停", fmt.Sprintf("%d 个账户处于 paused", autoPaused)))
	}
	if todayFallbacks > 0 {
		alerts = append(alerts, adminAlert("warn", "LLM 降级", fmt.Sprintf("今日 %d 次调用发生降级", todayFallbacks)))
	}
	if len(alerts) == 0 {
		alerts = append(alerts, adminAlert("ok", "AI 运行平稳", "未发现暂停或降级异常"))
	}
	return map[string]any{
		"date": today, "ai_enabled": aiEnabled, "auto_running": autoRunning, "auto_paused": autoPaused,
		"today_decisions": todayDecisions, "today_fallbacks": todayFallbacks,
		"mode_distribution": modeRows, "runtime": runtime, "alerts": alerts,
		"summary": map[string]any{
			"auto_users":      d.adminCount(`SELECT COUNT(1) FROM user_llm WHERE mode='auto'`),
			"total_decisions": d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log'`),
			"executed":        d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log' AND executed=1`),
			"blocked":         d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log' AND status='blocked'`),
			"failed_traces":   d.adminCount(`SELECT COUNT(1) FROM ai_runs WHERE record_type='trace' AND (fallback<>'' OR summary LIKE '%失败%' OR summary LIKE '%error%')`),
			"today_cost":      d.adminFloat(`SELECT COALESCE(SUM(cost_usd),0) FROM ai_runs WHERE record_type='trace' AND created_at>=? AND created_at<?`, today, todayEnd),
			"today_decisions": d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log' AND date=?`, today),
			"today_executed":  d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log' AND date=? AND executed=1`, today),
			"success_rate": func() float64 {
				total := d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log' AND (executed=1 OR status='blocked')`)
				if total == 0 {
					return 0
				}
				return float64(d.adminCount(`SELECT COUNT(1) FROM decisions WHERE kind='log' AND executed=1`)) / float64(total) * 100
			}(),
		},
		"modes": modeRows,
		"runs": d.adminRows(`SELECT r.id,r.user_id,COALESCE(u.username,'') AS username,r.trigger,r.status,r.market_state,r.summary,r.error,r.started_at,r.finished_at
			FROM auto_runs r LEFT JOIN users u ON u.id=r.user_id WHERE r.record_kind='run' AND u.role='member' AND u.status<>'deleted' ORDER BY r.id DESC LIMIT 60`),
		"decisions": d.adminRows(`SELECT d.id,d.user_id,COALESCE(u.username,'') AS username,d.date,d.code,d.name,d.action,d.shares,d.price,d.score,
			d.mode,d.status,d.executed,d.reason,d.advice_id,d.run_id,d.created_at
			FROM decisions d LEFT JOIN users u ON u.id=d.user_id WHERE d.kind='log' AND u.role='member' AND u.status<>'deleted' ORDER BY d.id DESC LIMIT 80`),
		"traces": d.adminRows(`SELECT t.id,t.user_id,COALESCE(u.username,'') AS username,t.date,t.model,t.mode,t.rounds,t.prompt_chars,t.out_tokens,t.cost_usd,t.latency_ms,t.fallback,t.summary,t.created_at
			FROM ai_runs t LEFT JOIN users u ON u.id=t.user_id WHERE t.record_type='trace' AND u.role='member' AND u.status<>'deleted' ORDER BY t.id DESC LIMIT 40`),
	}
}

// AdminRankCenter 榜单与公平：榜单、异常、复核、结算记录。
func (d *DB) AdminRankCenter(dates ...string) map[string]any {
	date := ""
	if len(dates) > 0 {
		date = strings.TrimSpace(dates[0])
	}
	if date == "" {
		date = d.adminString(`SELECT COALESCE(MAX(date),'') FROM ledger WHERE rank>0`)
	} else if _, err := time.Parse("2006-01-02", date); err != nil {
		date = d.adminString(`SELECT COALESCE(MAX(date),'') FROM ledger WHERE rank>0`)
	}
	return map[string]any{
		"summary": map[string]any{
			"latest_date":     d.adminString(`SELECT COALESCE(MAX(date),'') FROM ledger WHERE rank>0`),
			"selected_date":   date,
			"rows":            d.adminCount(`SELECT COUNT(1) FROM ledger WHERE date=? AND rank>0`, date),
			"anomalies":       d.adminCount(`SELECT COUNT(1) FROM ledger WHERE abnormal=1 AND rank>0 AND date=?`, date),
			"pending_reviews": d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='admin' AND kind='rank_anomaly_review' AND status='pending'`),
		},
		"dates": d.adminRows(`SELECT date,COUNT(1) AS participants,SUM(CASE WHEN abnormal=1 THEN 1 ELSE 0 END) AS abnormal
			FROM ledger WHERE rank>0 GROUP BY date ORDER BY date DESC LIMIT 60`),
		"latest": d.adminRows(`SELECT l.date,l.user_id,u.username,l.total_assets AS equity,l.day_return,l.rank,l.abnormal
			FROM ledger l LEFT JOIN users u ON u.id=l.user_id
			WHERE l.date=? AND l.rank>0 ORDER BY l.rank LIMIT 100`, date),
		"anomalies": d.adminRows(`SELECT l.date,l.user_id,u.username,l.total_assets AS equity,l.day_return,l.rank,l.abnormal,
			COALESCE(v.status,'pending') AS review_status,COALESCE(v.resolve_note,'') AS review_note
			FROM ledger l LEFT JOIN users u ON u.id=l.user_id
			LEFT JOIN events v ON v.namespace='admin' AND v.kind='rank_anomaly_review' AND v.category=l.date AND v.target_user_id=l.user_id AND v.ref_type=l.code
			WHERE l.abnormal=1 AND l.date=? AND l.rank>0 ORDER BY l.rank LIMIT 100`, date),
		"reviews": d.adminRows(`SELECT id,category AS date,target_user_id AS user_id,target_ref AS code,status,note,approver AS reviewed_by,created_at,updated_at
			FROM events WHERE namespace='admin' AND kind='rank_anomaly_review' ORDER BY id DESC LIMIT 100`),
		"settles": d.adminRows(`SELECT id,category AS date,status,rows_affected AS rows,summary AS message,actor_name AS created_by,created_at FROM events WHERE namespace='admin' AND kind='rank_settle_run' ORDER BY id DESC LIMIT 50`),
	}
}

// AdminAuditV2 审计检索：动作、严重度、目标用户、时间范围。
func (d *DB) AdminAuditV2(filters map[string]string, page, size int) map[string]any {
	page, size = normPage(page, size)
	where := []string{"1=1"}
	args := []any{}
	if q := strings.TrimSpace(filters["q"]); q != "" {
		where = append(where, "(a.user LIKE ? OR a.detail LIKE ? OR a.action LIKE ? OR a.resource LIKE ? OR u.username LIKE ?)")
		args = append(args, likeArg(q), likeArg(q), likeArg(q), likeArg(q), likeArg(q))
	}
	if v := filters["action"]; v != "" && v != "all" {
		where = append(where, "a.action=?")
		args = append(args, v)
	}
	if v := filters["severity"]; v != "" && v != "all" {
		where = append(where, "COALESCE(a.severity,'info')=?")
		args = append(args, v)
	}
	if v := filters["target_user_id"]; v != "" {
		where = append(where, "a.target_user_id=?")
		args = append(args, v)
	}
	if v := filters["from"]; v != "" {
		where = append(where, "a.created_at>=?")
		args = append(args, v)
	}
	if v := filters["to"]; v != "" {
		where = append(where, "a.created_at<?")
		args = append(args, nextDayKey(v))
	}
	base := ` FROM audit_logs a LEFT JOIN users u ON u.id=a.target_user_id WHERE ` + strings.Join(where, " AND ")
	total := d.adminCount(`SELECT COUNT(1)`+base, args...)
	rows := d.adminRows(`SELECT a.id,a.user,a.actor_id,a.target_user_id,COALESCE(u.username,'') AS target_username,
		a.action,COALESCE(a.resource,'') AS resource,COALESCE(a.severity,'') AS severity,COALESCE(a.result,'') AS result,
		a.detail,COALESCE(a.before_json,'') AS before_json,COALESCE(a.after_json,'') AS after_json,
		COALESCE(a.request_id,'') AS request_id,COALESCE(a.ip,'') AS ip,COALESCE(a.user_agent,'') AS user_agent,a.created_at`+
		base+` ORDER BY a.id DESC LIMIT ? OFFSET ?`, append(args, size, (page-1)*size)...)
	actions := d.adminRows(`SELECT action,COUNT(1) AS n FROM audit_logs GROUP BY action ORDER BY n DESC LIMIT 30`)
	return map[string]any{"items": rows, "total": total, "page": page, "size": size, "actions": actions}
}

// AdminSystemLogsV46 系统日志检索与处置状态。
func (d *DB) AdminSystemLogsV46(filters map[string]string, page, size int) map[string]any {
	page, size = normPage(page, size)
	where := []string{"namespace='system'", "kind='system'"}
	args := []any{}
	if q := strings.TrimSpace(filters["q"]); q != "" {
		where = append(where, "(summary LIKE ? OR detail LIKE ? OR source_id LIKE ?)")
		args = append(args, likeArg(q), likeArg(q), likeArg(q))
	}
	if v := filters["level"]; v != "" && v != "all" {
		where = append(where, "level=?")
		args = append(args, v)
	}
	if v := filters["category"]; v != "" && v != "all" {
		where = append(where, "category=?")
		args = append(args, v)
	}
	if filters["status"] == "open" {
		where = append(where, "(closed_at IS NULL OR closed_at='')")
	} else if filters["status"] == "resolved" {
		where = append(where, "closed_at IS NOT NULL AND closed_at<>''")
	}
	base := ` FROM events WHERE ` + strings.Join(where, " AND ")
	total := d.adminCount(`SELECT COUNT(1)`+base, args...)
	rows := d.adminRows(`SELECT id,user_id,category,level,source_id AS source,summary AS message,detail,COALESCE(closed_at,'') AS resolved_at,
		COALESCE(approver_name,'') AS resolved_by,COALESCE(resolve_note,'') AS resolve_note,created_at`+
		base+` ORDER BY id DESC LIMIT ? OFFSET ?`, append(args, size, (page-1)*size)...)
	return map[string]any{"items": rows, "total": total, "page": page, "size": size}
}

// AdminJobs 最近任务。
func (d *DB) AdminJobs() []map[string]any {
	return d.adminRows(`SELECT id,category AS type,status,progress,total,summary AS message,payload_json AS result_json,actor_name AS created_by,
		created_at,created_at AS started_at,closed_at AS finished_at
		FROM events WHERE namespace='admin' AND kind='admin_job' ORDER BY id DESC LIMIT 100`)
}

// AdminAlerts 告警列表。
func (d *DB) AdminAlerts(includeResolved bool) []map[string]any {
	where := " AND status='open'"
	if includeResolved {
		where = ""
	}
	return d.adminRows(`SELECT id,level,category,title,detail,status,created_at,decided_at AS resolved_at,approver_name AS resolved_by,resolve_note
		FROM events WHERE namespace='admin' AND kind='admin_alert'` + where + ` ORDER BY id DESC LIMIT 200`)
}

// AdminNotifyLogs 全局通知历史。
func (d *DB) AdminNotifyLogs(limit int) []map[string]any {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return d.adminRows(`SELECT n.id,n.user_id,COALESCE(u.username,'') AS username,n.category AS channel,n.title,n.summary AS content,n.status,n.detail,n.created_at
		FROM events n LEFT JOIN users u ON u.id=n.user_id WHERE n.namespace='system' AND n.kind='notify' ORDER BY n.id DESC LIMIT ?`, limit)
}

// AdminLoginEvents 全局登录记录检索。
func (d *DB) AdminLoginEvents(q, status string, page, size int) map[string]any {
	page, size = normPage(page, size)
	where := []string{"e.namespace='system'", "e.kind='login'"}
	args := []any{}
	if q = strings.TrimSpace(q); q != "" {
		where = append(where, "(e.title LIKE ? OR e.source_id LIKE ? OR e.summary LIKE ?)")
		args = append(args, likeArg(q), likeArg(q), likeArg(q))
	}
	if status == "success" {
		where = append(where, "e.status='success'")
	} else if status == "failed" {
		where = append(where, "e.status='failed'")
	}
	base := ` FROM events e LEFT JOIN users u ON u.id=e.user_id WHERE ` + strings.Join(where, " AND ")
	total := d.adminCount(`SELECT COUNT(1)`+base, args...)
	rows := d.adminRows(`SELECT e.id,e.user_id,COALESCE(NULLIF(u.username,''),e.title) AS username,
		CASE WHEN e.status='success' THEN 1 ELSE 0 END AS success,e.source_id AS ip,e.detail AS user_agent,e.summary AS reason,e.created_at`+
		base+` ORDER BY e.id DESC LIMIT ? OFFSET ?`, append(args, size, (page-1)*size)...)
	failed24 := d.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='login' AND status='failed' AND created_at>=?`, time.Now().Add(-24*time.Hour).Format(time.RFC3339))
	return map[string]any{"items": rows, "total": total, "page": page, "size": size, "failed_24h": failed24}
}

// LogLoginEvent 写入登录成功/失败记录。
func (d *DB) LogLoginEvent(uid int64, username string, success bool, ip, ua, reason string) {
	st := "failed"
	if success {
		st = "success"
	}
	now := time.Now().Format(time.RFC3339)
	_, _ = d.db.Exec(`INSERT INTO events (namespace,kind,user_id,title,source_id,detail,summary,status,created_at,updated_at)
		VALUES ('system','login',?,?,?,?,?,?,?,?)`,
		uid, username, ip, ua, reason, st, now, now)
}

// AddUserNote 新增用户备注。
func (d *DB) AddUserNote(uid int64, kind, content, by string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := d.db.Exec(`INSERT INTO events(namespace,kind,target_user_id,category,detail,actor_name,status,created_at,updated_at)
		VALUES ('admin','admin_user_note',?,?,?,?,'active',?,?)`,
		uid, kind, content, by, now, now)
	return err
}

// DeleteUserNote 删除备注，必须同时匹配用户，避免跨用户误删。
func (d *DB) DeleteUserNote(uid, id int64) error {
	res, err := d.db.Exec(`DELETE FROM events WHERE namespace='admin' AND id=? AND kind='admin_user_note' AND target_user_id=?`, id, uid)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("备注不存在或不属于该用户")
	}
	return nil
}

// ResolveAlert 关闭告警，仅允许关闭仍处于打开状态的告警。
func (d *DB) ResolveAlert(id int64, by, note string) error {
	res, err := d.db.Exec(`UPDATE events SET status='resolved',decided_at=?,approver_name=?,closed_at=?,resolve_note=?,updated_at=?
		WHERE namespace='admin' AND id=? AND kind='admin_alert' AND status='open'`, time.Now().Format(time.RFC3339), by, time.Now().Format(time.RFC3339), note, time.Now().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("告警不存在或已关闭")
	}
	return nil
}

// AddAlert 写入告警（按标题+类别去重当天）。
func (d *DB) AddAlert(level, category, title, detail string) {
	_ = d.AddAlertReport(level, category, title, detail)
}

// AddAlertReport 写入告警并返回是否为本次新增（已存在当天未关闭同名告警时返回 false，用于避免重复外呼）。
func (d *DB) AddAlertReport(level, category, title, detail string) bool {
	now := time.Now()
	today := now.Format("2006-01-02")
	var dup int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM events WHERE namespace='admin' AND kind='admin_alert' AND title=? AND status='open' AND created_at>=? AND created_at<?`,
		title, today, nextDayKey(today)).Scan(&dup)
	if dup > 0 {
		return false
	}
	ts := now.Format(time.RFC3339)
	res, err := d.db.Exec(`INSERT INTO events(namespace,kind,level,category,title,detail,status,created_at,updated_at)
		VALUES ('admin','admin_alert',?,?,?,?,?,'open',?,?)`, level, category, title, detail, ts, ts)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// ResolveSystemLog 标记系统日志已处理。
func (d *DB) ResolveSystemLog(id int64, by, note string) error {
	res, err := d.db.Exec(`UPDATE events SET closed_at=?,approver_name=?,resolve_note=?,updated_at=? WHERE namespace='system' AND id=? AND kind='system'`,
		time.Now().Format(time.RFC3339), by, time.Now().Format(time.RFC3339), note, time.Now().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("系统日志不存在")
	}
	return nil
}

// CreateJob 创建管理任务。
func (d *DB) CreateJob(typ, by string, total int) int64 {
	now := time.Now().Format(time.RFC3339)
	res, err := d.db.Exec(`INSERT INTO events (namespace,kind,category,status,progress,total,summary,payload_json,actor_name,created_at,updated_at)
		VALUES ('admin','admin_job',?,'queued',0,?,'','{}',?,?,?)`, typ, total, by, now, now)
	if err != nil {
		return 0
	}
	id, _ := res.LastInsertId()
	return id
}

// UpdateJob 更新任务进度/状态。
func (d *DB) UpdateJob(id int64, status string, progress int, message, resultJSON string) {
	now := time.Now().Format(time.RFC3339)
	started := ""
	if status == "running" {
		started = now
	}
	_ = started
	if status == "success" || status == "failed" {
		_, _ = d.db.Exec(`UPDATE events SET status=?,progress=?,summary=?,payload_json=?,closed_at=?,updated_at=? WHERE namespace='admin' AND id=? AND kind='admin_job'`,
			status, progress, message, resultJSON, now, now, id)
		return
	}
	_, _ = d.db.Exec(`UPDATE events SET status=?,progress=?,summary=?,payload_json=?,updated_at=? WHERE namespace='admin' AND id=? AND kind='admin_job'`,
		status, progress, message, resultJSON, now, id)
}

// SaveRankReview 保存榜单异常复核。
func (d *DB) SaveRankReview(date string, uid int64, code, status, note, by string) error {
	now := time.Now().Format(time.RFC3339)
	res, err := d.db.Exec(`UPDATE events SET status=?,resolve_note=?,approver_name=?,updated_at=?,decided_at=?
		WHERE namespace='admin' AND kind='rank_anomaly_review' AND category=? AND target_user_id=? AND ref_type=?`,
		status, note, by, now, now, date, uid, code)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	_, err = d.db.Exec(`INSERT INTO events(namespace,kind,category,target_user_id,ref_type,status,resolve_note,approver_name,created_at,updated_at,decided_at)
		VALUES ('admin','rank_anomaly_review',?,?,?,?,?,?,?,?,?)`, date, uid, code, status, note, by, now, now, now)
	return err
}

// RecordRankSettle 写入结算记录。
func (d *DB) RecordRankSettle(date, status string, rows int, message, by string) {
	now := time.Now().Format(time.RFC3339)
	_, _ = d.db.Exec(`INSERT INTO events(namespace,kind,category,status,rows_affected,summary,actor_name,created_at,updated_at)
		VALUES ('admin','rank_settle_run',?,?,?,?,?,?,?)`, date, status, rows, message, by, now, now)
}

// AddConfigVersion 配置变更前留档。
func (d *DB) AddConfigVersion(configJSON, by, note string) {
	var version int
	_ = d.db.QueryRow(`SELECT COALESCE(MAX(ref_id),0)+1 FROM events WHERE namespace='system' AND kind='config_version'`).Scan(&version)
	payload, _ := json.Marshal(map[string]any{"version": version, "config_json": configJSON, "changed_by": by, "note": note})
	now := time.Now().Format(time.RFC3339)
	_, _ = d.db.Exec(`INSERT INTO events(namespace,kind,ref_id,title,summary,payload_json,created_at,updated_at)
		VALUES ('system','config_version',?,?,?,?,?,?)`, version, "配置版本 v"+strconv.Itoa(version), note, string(payload), now, now)
}

// AdminConfigVersions 配置版本列表。
func (d *DB) AdminConfigVersions() []map[string]any {
	raw := d.adminRows(`SELECT id,ref_id,payload_json AS data_json,created_at FROM events WHERE namespace='system' AND kind='config_version' ORDER BY id DESC LIMIT 50`)
	out := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		item := map[string]any{"id": r["id"], "created_at": r["created_at"]}
		if s, ok := r["data_json"].(string); ok {
			var v struct {
				Version    int    `json:"version"`
				ConfigJSON string `json:"config_json"`
				ChangedBy  string `json:"changed_by"`
				Note       string `json:"note"`
			}
			if json.Unmarshal([]byte(s), &v) == nil {
				item["version"] = v.Version
				item["changed_by"] = v.ChangedBy
				item["note"] = v.Note
				item["bytes"] = len(v.ConfigJSON)
			}
		}
		if item["version"] == nil {
			item["version"] = r["ref_id"]
		}
		out = append(out, item)
	}
	return out
}

// AdminConfigVersion 单个配置版本（含快照）。
func (d *DB) AdminConfigVersion(id int64) map[string]any {
	row := firstMap(d.adminRows(`SELECT id,payload_json AS data_json,created_at FROM events WHERE namespace='system' AND kind='config_version' AND id=?`, id))
	if len(row) == 0 {
		return row
	}
	if s, ok := row["data_json"].(string); ok {
		var v struct {
			Version    int    `json:"version"`
			ConfigJSON string `json:"config_json"`
			ChangedBy  string `json:"changed_by"`
			Note       string `json:"note"`
		}
		if json.Unmarshal([]byte(s), &v) == nil {
			row["version"] = v.Version
			row["config_json"] = v.ConfigJSON
			row["changed_by"] = v.ChangedBy
			row["note"] = v.Note
		}
	}
	delete(row, "data_json")
	return row
}

// AdminAlert 单条告警。
func (d *DB) AdminAlert(id int64) map[string]any {
	return firstMap(d.adminRows(`SELECT id,level,category,title,detail,status,created_at,decided_at AS resolved_at,approver_name AS resolved_by,resolve_note
		FROM events WHERE namespace='admin' AND kind='admin_alert' AND id=?`, id))
}

// AdminAdjustCash 管理端资金调整：同时写账户与资金流水，事务内完成。
func (d *DB) AdminAdjustCash(uid int64, amount float64, reason, by string) error {
	if amount == 0 {
		return fmt.Errorf("调整金额不能为 0")
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var cash, invested, initial float64
	if err := tx.QueryRow(`SELECT cash,COALESCE(invested_capital,0),COALESCE(initial_capital,0) FROM accounts WHERE user_id=?`, uid).
		Scan(&cash, &invested, &initial); err != nil {
		return fmt.Errorf("账户不存在")
	}
	next := cash + amount
	if next < 0 {
		return fmt.Errorf("调整后现金不能为负")
	}
	// 管理端调账视同注资/提现：同步累计投入本金，避免收益口径被调账污染。
	nextInvested := invested + amount
	if nextInvested < 0 {
		nextInvested = 0
	}
	nextInitial := initial
	if amount > 0 {
		nextInitial += amount
	}
	now := time.Now().Format(time.RFC3339)
	if _, err := tx.Exec(`UPDATE accounts SET cash=?,invested_capital=?,initial_capital=?,updated_at=? WHERE user_id=?`,
		next, nextInvested, nextInitial, now, uid); err != nil {
		return err
	}
	typ := "deposit"
	if amount < 0 {
		typ = "withdraw"
	}
	if _, err := tx.Exec(`INSERT INTO cash_ledger (user_id,type,amount,balance_after,ref_type,reason,created_at) VALUES (?,?,?,?,'fund',?,?)`,
		uid, typ, amount, next, reason+"（"+by+"）", now); err != nil {
		return err
	}
	return tx.Commit()
}
