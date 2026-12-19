package main

import (
	"log"
	"os"
	"strconv"
	"strings"

	"aiguling/pkg/store"
)

func capacityThresholdsFromEnv() store.CapacityThresholds {
	th := store.DefaultCapacityThresholds()
	mb := func(name string, def int64) int64 {
		raw := strings.TrimSpace(os.Getenv(name))
		if raw == "" {
			return def
		}
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			return def
		}
		return v << 20
	}
	th.WarnBytes = mb("AIGULING_DB_WARN_MB", th.WarnBytes>>20)
	th.CritBytes = mb("AIGULING_DB_CRIT_MB", th.CritBytes>>20)
	th.TableWarnBytes = mb("AIGULING_DB_TABLE_WARN_MB", th.TableWarnBytes>>20)
	if raw := strings.TrimSpace(os.Getenv("AIGULING_DB_FREE_PCT")); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && v > 0 && v <= 100 {
			th.FreeRatioWarn = v / 100
		}
	}
	return th
}

// checkCapacityOnce 采集数据库容量并写入告警中心（AddAlertReport 自带同日去重）。
func (a *app) checkCapacityOnce() {
	if a.db == nil {
		return
	}
	cap := a.db.DBCapacitySnapshot()
	findings := store.EvaluateCapacity(cap, capacityThresholdsFromEnv())
	for _, f := range findings {
		if a.db.AddAlertReport(f.Level, "storage", f.Title, f.Detail) {
			log.Printf("[容量监控] %s：%s", f.Title, f.Detail)
		}
	}
}
