package proof

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func testProof(t *testing.T) (*Service, int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "proof.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return New(db), 7
}

// seed 造 5 个交易日与两只股票的价格，用于验证前向收益与基准计算。
func seed(t *testing.T, s *Service) {
	t.Helper()
	db := s.db.DB()
	dates := []string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-08"}
	for _, d := range dates {
		if _, err := db.Exec(`INSERT OR REPLACE INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,flag,data_json,created_at,updated_at) VALUES('read.calendar',0,?,'','',1,'{\"note\":\"test\"}','','')`, d); err != nil {
			t.Fatal(err)
		}
	}
	// 决策标的每日 1% 上涨；市场整体 0%（pct=0）。
	prices := map[string]float64{
		"2026-12-01": 10, "2026-12-02": 10.5, "2026-12-03": 11, "2026-12-04": 11.5, "2026-12-05": 12, "2026-12-08": 12.5,
	}
	for _, d := range dates {
		if _, err := db.Exec(`INSERT OR REPLACE INTO market_daily(trade_date,code,name,close,prev_close,pct) VALUES(?,?,?,?,?,?)`,
			d, "sh600000", "浦发银行", prices[d], prices[d], 0.0); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRecordEvaluateAndSummary(t *testing.T) {
	s, uid := testProof(t)
	seed(t, s)
	decisions := []model.Decision{
		{Code: "sh600000", Name: "浦发银行", Action: "buy", Shares: 1000, Price: 10, Score: 62, Reason: "测试"},
		{Code: "sh600000", Name: "浦发银行", Action: "sell", Shares: 1000, Price: 10, Score: 40, Reason: "测试卖出"},
	}
	status := map[string][2]string{
		"sh600000|buy":  {"passed", ""},
		"sh600000|sell": {"rejected", "评分不足"},
	}
	// 决策落在 2026-12-01，需把记录日期固定为当天。
	n, err := s.Record([]Record{{
		UserID: uid, Mode: "auto", Source: "schedule", TradeDate: "2026-12-01",
		Code: "sh600000", Name: "浦发银行", Action: "buy", Shares: 1000, Price: 10, Score: 62,
		GateStatus: status["sh600000|buy"][0],
	}})
	if err != nil || n != 1 {
		t.Fatalf("record n=%d err=%v", n, err)
	}
	// 重复写入必须被去重键拦住。
	if n, err := s.Record([]Record{{
		UserID: uid, Mode: "auto", Source: "schedule", TradeDate: "2026-12-01",
		Code: "sh600000", Action: "buy", Price: 10,
	}}); err != nil || n != 0 {
		t.Fatalf("dedupe failed n=%d err=%v", n, err)
	}
	if _, err := s.Evaluate(10); err != nil {
		t.Fatal(err)
	}
	sum, err := s.Summary(uid, 90)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Records != 1 {
		t.Fatalf("records=%d", sum.Records)
	}
	if len(sum.ByHorizon) != 3 {
		t.Fatalf("horizons=%d", len(sum.ByHorizon))
	}
	// T+1：10 → 10.5，收益 5%，基准 0%，超额 5%，买入方向命中。
	h1 := sum.ByHorizon[0]
	if h1.Samples != 1 || h1.Hits != 1 || h1.AvgAlpha < 4.9 || h1.AvgAlpha > 5.1 {
		t.Fatalf("h1=%+v", h1)
	}
	if sum.Verdict != "样本不足" {
		t.Fatalf("verdict=%s", sum.Verdict)
	}
	_ = decisions
}

func TestSellHitWhenUnderperforms(t *testing.T) {
	s, uid := testProof(t)
	seed(t, s)
	if _, err := s.Record([]Record{{
		UserID: uid, Mode: "auto", Source: "schedule", TradeDate: "2026-12-01",
		Code: "sh600000", Action: "sell", Shares: 1000, Price: 10, GateStatus: "passed",
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Evaluate(10); err != nil {
		t.Fatal(err)
	}
	sum, err := s.Summary(uid, 90)
	if err != nil {
		t.Fatal(err)
	}
	// 卖出后标的继续上涨 = 卖错了，方向不得命中。
	if sum.Main.Hits != 0 {
		t.Fatalf("sell hit should be 0: %+v", sum.Main)
	}
}
