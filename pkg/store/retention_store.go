package store

import "time"

// 运维流水保留周期（天）。核心交易、账本、审计链与复盘数据不做自动删除。
const (
	retentionUserLoginDays   = 180
	retentionSystemLogDays   = 90
	retentionAdminJobDays    = 180
	retentionSourceEventDays = 90
)

// PruneOperationalData 清理超过保留周期的运维日志，返回各表清理行数。
func (d *DB) PruneOperationalData(now time.Time) (map[string]int64, error) {
	type rule struct {
		table  string
		kind   string
		column string
		days   int
	}
	rules := []rule{
		{"system_events", "login", "created_at", retentionUserLoginDays},
		{"system_events", "system", "created_at", retentionSystemLogDays},
		{"admin_ops", "admin_job", "created_at", retentionAdminJobDays},
		{"source_events", "market", "observed_at", retentionSourceEventDays},
	}
	removed := make(map[string]int64, len(rules))
	for _, r := range rules {
		cutoff := now.AddDate(0, 0, -r.days).Format("2006-01-02")
		var res interface{ RowsAffected() (int64, error) }
		var err error
		if r.table == "admin_ops" {
			res, err = d.db.Exec(`DELETE FROM admin_ops WHERE kind=? AND `+r.column+`<?`, r.kind, cutoff)
		} else {
			res, err = d.db.Exec(`DELETE FROM `+r.table+` WHERE kind=? AND `+r.column+`<?`, r.kind, cutoff)
		}
		if err != nil {
			return removed, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			removed[r.table+"/"+r.kind] = n
		}
	}
	return removed, nil
}
