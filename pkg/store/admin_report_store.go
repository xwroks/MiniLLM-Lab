package store

import (
	"strconv"
	"strings"
)

// admin_report_store.go 管理端「报表中心」只读查询：
// 全站会员列表、全用户成交检索与汇总。只读，不跨权限写入。

// AdminReportMembers 返回全部未注销会员（不含管理员），按 ID 升序。
func (d *DB) AdminReportMembers() []map[string]any {
	return d.adminRows(`SELECT id, username, COALESCE(nickname,'') AS nickname, status
		FROM users WHERE role='member' AND status<>'deleted' ORDER BY id ASC`)
}

// AdminReportUserBrief 返回单个会员的基础信息；不存在或非会员返回空 map。
func (d *DB) AdminReportUserBrief(uid int64) map[string]any {
	return firstMap(d.adminRows(`SELECT id, username, COALESCE(nickname,'') AS nickname, status
		FROM users WHERE id=? AND role='member' AND status<>'deleted'`, uid))
}

// AdminReportTrades 全用户成交记录检索：支持按用户、方向、关键字与日期区间筛选，
// 返回分页明细与筛选范围内的汇总（笔数、买卖额、费用、已实现盈亏）。
// size 上限放宽到 20000，供管理端导出当前筛选结果；普通分页建议 <= 100。
func (d *DB) AdminReportTrades(filters map[string]string, page, size int) map[string]any {
	if size < 1 {
		size = 50
	}
	if size > 20000 {
		size = 20000
	}
	if page < 1 {
		page = 1
	}
	where := []string{"u.role='member'", "u.status<>'deleted'"}
	args := []any{}
	if v := strings.TrimSpace(filters["uid"]); v != "" && v != "all" && v != "0" {
		if uid, err := strconv.ParseInt(v, 10, 64); err == nil && uid > 0 {
			where = append(where, "t.user_id=?")
			args = append(args, uid)
		}
	}
	switch strings.ToLower(strings.TrimSpace(filters["side"])) {
	case "buy", "sell":
		where = append(where, "t.side=?")
		args = append(args, strings.ToLower(strings.TrimSpace(filters["side"])))
	}
	if q := strings.TrimSpace(filters["q"]); q != "" {
		where = append(where, "(t.code LIKE ? OR t.name LIKE ? OR u.username LIKE ? OR u.nickname LIKE ? OR t.strategy_id LIKE ? OR t.reason LIKE ?)")
		args = append(args, likeArg(q), likeArg(q), likeArg(q), likeArg(q), likeArg(q), likeArg(q))
	}
	if v := strings.TrimSpace(filters["from"]); v != "" {
		where = append(where, "substr(t.time,1,10)>=?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(filters["to"]); v != "" {
		where = append(where, "substr(t.time,1,10)<=?")
		args = append(args, v)
	}
	base := ` FROM trades t JOIN users u ON u.id=t.user_id WHERE ` + strings.Join(where, " AND ")
	total := d.adminCount(`SELECT COUNT(1)`+base, args...)
	items := d.adminRows(`SELECT t.id, t.user_id, COALESCE(u.username,'') AS username, COALESCE(u.nickname,'') AS nickname,
		t.code, COALESCE(t.name,'') AS name, t.side, t.shares, t.price, t.amount,
		COALESCE(t.commission,0) AS commission, COALESCE(t.stamp_tax,0) AS stamp_tax, COALESCE(t.transfer_fee,0) AS transfer_fee,
		COALESCE(t.cost_basis,0) AS cost_basis, COALESCE(t.realized_pnl,0) AS realized_pnl,
		COALESCE(t.strategy_id,'') AS strategy_id, COALESCE(t.actor,'') AS actor, COALESCE(t.source,'') AS source,
		COALESCE(t.reason,'') AS reason, COALESCE(t.order_id,0) AS order_id, COALESCE(t.decision_id,0) AS decision_id,
		t.time`+base+` ORDER BY t.time DESC, t.id DESC LIMIT ? OFFSET ?`,
		append(args, size, (page-1)*size)...)
	summary := firstMap(d.adminRows(`SELECT COUNT(1) AS trade_count,
		COALESCE(SUM(CASE WHEN t.side='buy' THEN 1 ELSE 0 END),0) AS buy_count,
		COALESCE(SUM(CASE WHEN t.side='sell' THEN 1 ELSE 0 END),0) AS sell_count,
		COALESCE(SUM(CASE WHEN t.side='buy' THEN t.amount ELSE 0 END),0) AS buy_amount,
		COALESCE(SUM(CASE WHEN t.side='sell' THEN t.amount ELSE 0 END),0) AS sell_amount,
		COALESCE(SUM(COALESCE(t.commission,0)+COALESCE(t.stamp_tax,0)+COALESCE(t.transfer_fee,0)),0) AS fees_total,
		COALESCE(SUM(CASE WHEN t.side='sell' THEN COALESCE(t.realized_pnl,0) ELSE 0 END),0) AS realized_pnl`+base, args...))
	return map[string]any{
		"items": items, "total": total, "page": page, "size": size, "summary": summary,
	}
}