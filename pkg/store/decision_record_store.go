package store

import (
	"encoding/json"
	"fmt"
	"time"

	"aiguling/pkg/model"
)

// DecisionRecord 是 decisions(kind='record') 的留痕记录。
// 这些记录同时被日复盘、执行质量和管理端统计引用，因此保留最小写入能力。
type DecisionRecord struct {
	UserID     int64
	RunID      int64
	TraceID    string
	Mode       string
	Source     string
	Strategy   string
	Regime     string
	TradeDate  string
	Code       string
	Name       string
	Action     string
	Shares     int
	Price      float64
	Score      float64
	Signals    []string
	Reason     string
	GateStatus string
	GateReason string
}

// RecordDecisions 把一轮决策与闸门结果一起写入留痕表。
func (d *DB) RecordDecisions(uid, runID int64, traceID, mode, source, strategy, regime string,
	decisions []model.Decision, status map[string][2]string) (int, error) {
	now := time.Now()
	recs := make([]DecisionRecord, 0, len(decisions))
	for _, dec := range decisions {
		gs, gr := "recorded", ""
		if v, ok := status[dec.Code+"|"+dec.Action]; ok {
			gs, gr = v[0], v[1]
		}
		recs = append(recs, DecisionRecord{
			UserID: uid, RunID: runID, TraceID: traceID, Mode: mode, Source: source,
			Strategy: strategy, Regime: regime, TradeDate: now.Format("2006-01-02"),
			Code: dec.Code, Name: dec.Name, Action: dec.Action, Shares: dec.Shares,
			Price: dec.Price, Score: dec.Score, Signals: dec.Signals, Reason: dec.Reason,
			GateStatus: gs, GateReason: gr,
		})
	}
	return d.RecordDecisionRecords(recs)
}

// RecordDecisionRecords 批量写入决策留痕，按 用户|交易日|来源|标的|动作 去重。
// SQLite 多用户并发写入会争锁，遇到 busy 时退避重试（写入幂等，重试安全）。
func (d *DB) RecordDecisionRecords(recs []DecisionRecord) (int, error) {
	if len(recs) == 0 {
		return 0, nil
	}
	var n int
	var err error
	for attempt := 0; attempt < 8; attempt++ {
		n, err = d.recordDecisionRecordsOnce(recs)
		if err == nil || !llmBudgetBusyErr(err) {
			return n, err
		}
		jitter := time.Duration(time.Now().UnixNano()%60) * time.Millisecond
		time.Sleep(time.Duration(120*(attempt+1))*time.Millisecond + jitter)
	}
	return n, err
}

func (d *DB) recordDecisionRecordsOnce(recs []DecisionRecord) (int, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO decisions
		(kind,dedupe_key,user_id,run_id,trace_id,mode,source,strategy,regime,date,ts,code,name,action,shares,price,score,signals_json,reason,gate_status,gate_reason,created_at)
		VALUES('record',?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	now := time.Now().Format(time.RFC3339)
	today := time.Now().Format("2006-01-02")
	n := 0
	for _, r := range recs {
		if r.Code == "" || r.Action == "" {
			continue
		}
		if r.TradeDate == "" {
			r.TradeDate = today
		}
		if r.Mode == "" {
			r.Mode = "auto"
		}
		if r.Source == "" {
			r.Source = "schedule"
		}
		key := fmt.Sprintf("%d|%s|%s|%s|%s", r.UserID, r.TradeDate, r.Source, r.Code, r.Action)
		ts := r.TradeDate
		if r.TradeDate == today {
			ts = time.Now().Format("2006-01-02 15:04:05")
		}
		var dup int
		if err := tx.QueryRow(`SELECT COUNT(1) FROM decisions WHERE kind='record' AND dedupe_key=?`, key).Scan(&dup); err == nil && dup > 0 {
			continue
		}
		sigJSON, _ := json.Marshal(r.Signals)
		res, err := stmt.Exec(key, r.UserID, r.RunID, r.TraceID, r.Mode, r.Source, r.Strategy, r.Regime,
			r.TradeDate, ts, r.Code, r.Name, r.Action, r.Shares, r.Price, r.Score,
			string(sigJSON), truncateRunes(r.Reason, 500), r.GateStatus, truncateRunes(r.GateReason, 300), now)
		if err != nil {
			return n, err
		}
		if id, _ := res.RowsAffected(); id > 0 {
			n++
		}
	}
	return n, tx.Commit()
}
