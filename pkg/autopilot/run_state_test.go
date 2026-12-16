package autopilot

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

type autoRunRow struct {
	Status      string
	MarketState string
	Summary     string
	Error       string
}

func loadAutoRunRow(t *testing.T, db *store.DB, id int64) autoRunRow {
	t.Helper()
	var row autoRunRow
	if err := db.DB().QueryRow(`SELECT status,market_state,summary,error FROM auto_runs WHERE id=?`, id).
		Scan(&row.Status, &row.MarketState, &row.Summary, &row.Error); err != nil {
		t.Fatalf("查询 auto_runs#%d: %v", id, err)
	}
	return row
}

func newRunStateController(t *testing.T) (*Controller, *store.DB, int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "autopilot_run_state.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	u, err := db.CreateUser("autopilot_run_state_u", "h", "s", "自动运行用户", "a0", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if err := db.SaveMandate(u.ID, DefaultMandate(u.ID)); err != nil {
		t.Fatalf("SaveMandate: %v", err)
	}
	now := time.Now()
	rt := &model.AutoRuntime{
		UserID: u.ID, Status: "armed", Day: now.Format("2006-01-02"),
		DayStartEquity: 100000, UpdatedAt: now,
	}
	if err := db.SaveAutoRuntime(u.ID, rt); err != nil {
		t.Fatalf("SaveAutoRuntime: %v", err)
	}
	return New(db), db, u.ID
}

// TestFinishRunPersistsMarketStateAcrossOutcomes 覆盖控制器各结束路径的 auto_runs.market_state：
//   - 成功（含回放 10:44 型：neutral 允许买入 → legacy state=sideways + 2 笔买单）；
//   - 跳过（bear 无通过授权决策，仍记录 bear）；
//   - 预览前失败（state 未知，不伪造、保持空）；
//   - 预览后失败（执行失败，保留已确定的 state）；
//
// 并验证 summary 与 market_state 使用同一 state，且读取 API LoadAutoRuns 可读回。
func TestFinishRunPersistsMarketStateAcrossOutcomes(t *testing.T) {
	c, db, uid := newRunStateController(t)

	// 1) 成功路径：回放 10:44 轮（策略 plan.Regime=neutral → legacy state=sideways，允许买入）。
	lease, err := c.BeginRun(uid, "schedule", 0, true)
	if err != nil {
		t.Fatalf("BeginRun success: %v", err)
	}
	if lease.MarketState != "" {
		t.Fatalf("BeginRun 时 market_state 应为空（预览前未知），实际 %q", lease.MarketState)
	}
	// 调用方在 Preview 返回 state 后写入租约；autoExecuteUserWithSlot 即在此后结束本轮。
	lease.MarketState = "sideways"
	decisions := []model.Decision{
		{Code: "sz002077", Name: "测试买入A", Action: "buy", Shares: 100, Price: 10},
		{Code: "sh603667", Name: "测试买入B", Action: "buy", Shares: 100, Price: 20},
	}
	trades := []model.Trade{
		{Code: "sz002077", Name: "测试买入A", Side: "buy", Shares: 100, Price: 10, Amount: 1000},
	}
	summary := fmt.Sprintf("市场=%s 决策=%d 成交=%d", lease.MarketState, len(decisions), len(trades))
	if err := c.FinishRun(lease, "success", summary, "", decisions, trades, nil); err != nil {
		t.Fatalf("FinishRun success: %v", err)
	}
	row := loadAutoRunRow(t, db, lease.RunID)
	if row.Status != "success" || row.MarketState != "sideways" || row.Summary != "市场=sideways 决策=2 成交=1" {
		t.Fatalf("成功轮落库错误: %+v", row)
	}
	if strings.Contains(row.Summary, "bear") {
		t.Fatalf("neutral 买入轮 summary 不应记为 bear: %q", row.Summary)
	}
	runs := db.LoadAutoRuns(uid, 5)
	if len(runs) != 1 || runs[0].ID != lease.RunID || runs[0].MarketState != "sideways" || runs[0].Status != "success" {
		t.Fatalf("LoadAutoRuns 读回成功轮错误: %+v", runs)
	}

	// 2) 跳过路径：bear 下无通过授权的决策，market_state 仍应落库 bear。
	lease2, err := c.BeginRun(uid, "schedule", 0, true)
	if err != nil {
		t.Fatalf("BeginRun skipped: %v", err)
	}
	lease2.MarketState = "bear"
	if err := c.FinishRun(lease2, "skipped", "无通过授权的决策", "", nil, nil, nil); err != nil {
		t.Fatalf("FinishRun skipped: %v", err)
	}
	row = loadAutoRunRow(t, db, lease2.RunID)
	if row.Status != "skipped" || row.MarketState != "bear" || row.Summary != "无通过授权的决策" {
		t.Fatalf("跳过轮落库错误: %+v", row)
	}

	// 3) 预览前失败：无法判定 state，传空串；不得写入伪造状态，保留 BeginRun 空值。
	lease3, err := c.BeginRun(uid, "schedule", 0, true)
	if err != nil {
		t.Fatalf("BeginRun failed(before preview): %v", err)
	}
	if err := c.FinishRun(lease3, "failed", "预览失败", "行情源不可用", nil, nil, nil); err != nil {
		t.Fatalf("FinishRun failed(before preview): %v", err)
	}
	row = loadAutoRunRow(t, db, lease3.RunID)
	if row.Status != "failed" || row.MarketState != "" || row.Summary != "预览失败" || row.Error != "行情源不可用" {
		t.Fatalf("预览前失败落库错误: %+v", row)
	}

	// 4) 预览后失败（执行失败）：state 已由 Preview 确定，随失败记录一并落库。
	lease4, err := c.BeginRun(uid, "schedule", 0, true)
	if err != nil {
		t.Fatalf("BeginRun failed(after preview): %v", err)
	}
	lease4.MarketState = "bull"
	if err := c.FinishRun(lease4, "failed", "执行失败", "订单网关错误", decisions, nil, nil); err != nil {
		t.Fatalf("FinishRun failed(after preview): %v", err)
	}
	row = loadAutoRunRow(t, db, lease4.RunID)
	if row.Status != "failed" || row.MarketState != "bull" || row.Summary != "执行失败" || row.Error != "订单网关错误" {
		t.Fatalf("预览后失败落库错误: %+v", row)
	}

	// 5) nil 租约保持原有安全语义（不 panic、不写库）。
	if err := c.FinishRun(nil, "failed", "忽略", "", nil, nil, nil); err != nil {
		t.Fatalf("FinishRun(nil) 应返回 nil: %v", err)
	}

	// 6) 读取路径：最新一条为 bull failed；全部 4 条市场状态与结束路径对应。
	runs = db.LoadAutoRuns(uid, 10)
	if len(runs) != 4 {
		t.Fatalf("LoadAutoRuns=%d, want 4", len(runs))
	}
	if runs[0].ID != lease4.RunID || runs[0].MarketState != "bull" {
		t.Fatalf("最新记录读回错误: %+v", runs[0])
	}
	if runs[1].MarketState != "" || runs[2].MarketState != "bear" || runs[3].MarketState != "sideways" {
		t.Fatalf("历史记录 market_state 读回错误: %+v", runs)
	}
}
