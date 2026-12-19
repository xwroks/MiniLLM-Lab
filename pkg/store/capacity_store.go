package store

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// TableStorage 单表存储占用。
type TableStorage struct {
	Table      string `json:"table"`
	Rows       int64  `json:"rows"`
	DataBytes  int64  `json:"data_bytes"`
	IndexBytes int64  `json:"index_bytes"`
	FreeBytes  int64  `json:"free_bytes"`
	TotalBytes int64  `json:"total_bytes"`
}

// DBCapacity 是数据库容量快照（MySQL/SQLite 通用）。
type DBCapacity struct {
	Driver         string         `json:"driver"`
	Database       string         `json:"database"`
	TotalBytes     int64          `json:"total_bytes"`
	DataBytes      int64          `json:"data_bytes"`
	IndexBytes     int64          `json:"index_bytes"`
	FreeBytes      int64          `json:"free_bytes"`
	FreePct        float64        `json:"free_pct"`
	TableCount     int            `json:"table_count"`
	TopTables      []TableStorage `json:"top_tables"`
	PoolOpen       int            `json:"pool_open"`
	PoolInUse      int            `json:"pool_in_use"`
	PoolIdle       int            `json:"pool_idle"`
	PoolWaitCount  int64          `json:"pool_wait_count"`
	PoolWaitMillis int64          `json:"pool_wait_millis"`
	CheckedAt      string         `json:"checked_at"`
}

// DBCapacitySnapshot 采集当前数据库容量、Top 大表与连接池指标。
func (d *DB) DBCapacitySnapshot() DBCapacity {
	cap := DBCapacity{CheckedAt: time.Now().Format(time.RFC3339), TopTables: []TableStorage{}}
	if d == nil || d.db == nil {
		return cap
	}
	if d.IsMySQL() {
		cap.Driver = "mysql"
		var dbName string
		_ = d.db.QueryRow(`SELECT COALESCE(DATABASE(),'')`).Scan(&dbName)
		cap.Database = dbName
		var data, index, free float64
		var tableCount int
		if err := d.db.QueryRow(`SELECT COALESCE(SUM(data_length),0), COALESCE(SUM(index_length),0),
			COALESCE(SUM(data_free),0), COUNT(1) FROM information_schema.tables
			WHERE table_schema=DATABASE() AND table_type='BASE TABLE'`).Scan(&data, &index, &free, &tableCount); err == nil {
			cap.DataBytes, cap.IndexBytes, cap.FreeBytes, cap.TableCount = int64(data), int64(index), int64(free), tableCount
		}
		cap.TotalBytes = cap.DataBytes + cap.IndexBytes
		if rows, err := d.db.Query(`SELECT table_name, COALESCE(table_rows,0), COALESCE(data_length,0),
			COALESCE(index_length,0), COALESCE(data_free,0) FROM information_schema.tables
			WHERE table_schema=DATABASE() AND table_type='BASE TABLE'
			ORDER BY data_length+index_length DESC LIMIT 8`); err == nil {
			for rows.Next() {
				var t TableStorage
				if rows.Scan(&t.Table, &t.Rows, &t.DataBytes, &t.IndexBytes, &t.FreeBytes) == nil {
					t.TotalBytes = t.DataBytes + t.IndexBytes
					cap.TopTables = append(cap.TopTables, t)
				}
			}
			_ = rows.Close()
		}
	} else {
		cap.Driver = "sqlite"
		cap.Database = "sqlite"
		pageCount, pageSize, freelist := d.adminCount(`PRAGMA page_count`), d.adminCount(`PRAGMA page_size`), d.adminCount(`PRAGMA freelist_count`)
		cap.TotalBytes = int64(pageCount-freelist) * int64(pageSize)
		cap.FreeBytes = int64(freelist) * int64(pageSize)
		cap.DataBytes = cap.TotalBytes
		names := make([]string, 0, 64)
		if rows, err := d.db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`); err == nil {
			for rows.Next() {
				var n string
				if rows.Scan(&n) == nil && n != "" {
					names = append(names, n)
				}
			}
			_ = rows.Close()
		}
		cap.TableCount = len(names)
		tops := make([]TableStorage, 0, len(names))
		for _, n := range names {
			safe := strings.ReplaceAll(n, `"`, `""`)
			tops = append(tops, TableStorage{Table: n, Rows: int64(d.adminCount(`SELECT COUNT(1) FROM "` + safe + `"`))})
		}
		sort.Slice(tops, func(i, j int) bool { return tops[i].Rows > tops[j].Rows })
		if len(tops) > 8 {
			tops = tops[:8]
		}
		cap.TopTables = tops
	}
	if cap.TotalBytes+cap.FreeBytes > 0 {
		cap.FreePct = float64(cap.FreeBytes) / float64(cap.TotalBytes+cap.FreeBytes) * 100
	}
	st := d.db.Stats()
	cap.PoolOpen, cap.PoolInUse, cap.PoolIdle = st.OpenConnections, st.InUse, st.Idle
	cap.PoolWaitCount = st.WaitCount
	cap.PoolWaitMillis = st.WaitDuration.Milliseconds()
	return cap
}

// CapacityThresholds 容量告警阈值。
type CapacityThresholds struct {
	WarnBytes      int64
	CritBytes      int64
	TableWarnBytes int64
	FreeRatioWarn  float64
	FreeMinBytes   int64
}

// DefaultCapacityThresholds 返回默认阈值（2GB 警告 / 8GB 严重 / 单表 512MB / 空闲页 40% 且超过 64MB）。
func DefaultCapacityThresholds() CapacityThresholds {
	return CapacityThresholds{
		WarnBytes:      2 << 30,
		CritBytes:      8 << 30,
		TableWarnBytes: 512 << 20,
		FreeRatioWarn:  0.4,
		FreeMinBytes:   64 << 20,
	}
}

// CapacityFinding 是一条容量评估结论。
type CapacityFinding struct {
	Level  string `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// EvaluateCapacity 根据阈值评估容量是否触发告警。
func EvaluateCapacity(cap DBCapacity, th CapacityThresholds) []CapacityFinding {
	out := make([]CapacityFinding, 0, 4)
	if th.WarnBytes <= 0 {
		th = DefaultCapacityThresholds()
	}
	if cap.TotalBytes >= th.CritBytes {
		out = append(out, CapacityFinding{Level: "critical", Title: "数据库容量严重预警",
			Detail: fmt.Sprintf("数据库总占用 %.1f MB，已达到严重阈值 %.0f MB，请立即安排归档/扩容", float64(cap.TotalBytes)/(1<<20), float64(th.CritBytes)/(1<<20))})
	} else if cap.TotalBytes >= th.WarnBytes {
		out = append(out, CapacityFinding{Level: "warn", Title: "数据库容量预警",
			Detail: fmt.Sprintf("数据库总占用 %.1f MB，超过预警阈值 %.0f MB，请关注增长并评估冷归档", float64(cap.TotalBytes)/(1<<20), float64(th.WarnBytes)/(1<<20))})
	}
	for _, t := range cap.TopTables {
		if t.TotalBytes >= th.TableWarnBytes {
			out = append(out, CapacityFinding{Level: "warn", Title: "单表容量预警",
				Detail: fmt.Sprintf("表 %s 占用 %.1f MB（行数约 %d），超过单表阈值 %.0f MB", t.Table, float64(t.TotalBytes)/(1<<20), t.Rows, float64(th.TableWarnBytes)/(1<<20))})
		}
	}
	if th.FreeMinBytes > 0 && cap.FreeBytes >= th.FreeMinBytes && cap.TotalBytes+cap.FreeBytes > 0 {
		ratio := float64(cap.FreeBytes) / float64(cap.TotalBytes+cap.FreeBytes)
		if ratio >= th.FreeRatioWarn {
			out = append(out, CapacityFinding{Level: "warn", Title: "数据库空闲页偏高",
				Detail: fmt.Sprintf("空闲页 %.1f MB（占比 %.1f%%），建议在低峰期执行表重建/OPTIMIZE 回收空间", float64(cap.FreeBytes)/(1<<20), ratio*100)})
		}
	}
	return out
}
