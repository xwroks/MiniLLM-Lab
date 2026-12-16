package store

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func autoRunRowState(t *testing.T, db *DB, id int64) (status, marketState, summary, errMsg string) {
	t.Helper()
	if err := db.DB().QueryRow(`SELECT status,market_state,summary,error FROM auto_runs WHERE id=?`, id).
		Scan(&status, &marketState, &summary, &errMsg); err != nil {
		t.Fatalf("查询 auto_runs#%d: %v", id, err)
	}
	return status, marketState, summary, errMsg
}

// TestAutoRunLeaseAndFinishPersistMarketState 验证 auto_runs.market_state（现有列、无 schema 迁移）：
//   - 租约创建（BeginRun）时市场状态尚未判定，为空；心跳续期不写/不清该列；
//   - FinishAutoRun 在成功/跳过/失败路径把调用方传入的 legacy state 落库；
//   - 预览前失败传空串时保持原值（不伪造状态、不清空已有值）。
func TestAutoRunLeaseAndFinishPersistMarketState(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "auto_run_state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("auto_run_state_u", "h", "s", "运行状态用户", "a0", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	// 1) 租约创建：market_state 为空；心跳只刷新 heartbeat_at。
	id, err := db.AcquireAutoRunLease(&model.AutoRun{
		UserID: u.ID, Trigger: "schedule", Status: "running",
	}, "test:1", 2*time.Minute)
	if err != nil {
		t.Fatalf("AcquireAutoRunLease: %v", err)
	}
	if _, state, _, _ := autoRunRowState(t, db, id); state != "" {
		t.Fatalf("BeginRun 阶段 market_state=%q, want 空", state)
	}
	if err := db.TouchAutoRun(id); err != nil {
		t.Fatalf("TouchAutoRun: %v", err)
	}
	if _, state, _, _ := autoRunRowState(t, db, id); state != "" {
		t.Fatalf("心跳不应改写 market_state: %q", state)
	}

	// 2) 成功路径：FinishAutoRun 写入本轮策略实际使用的 legacy state。
	if err := db.FinishAutoRun(u.ID, id, "success", "市场=sideways 决策=1 成交=1",
		`[{"code":"sz002000","action":"buy"}]`, `[{"code":"sz002000","side":"buy"}]`, `[]`, "", "sideways"); err != nil {
		t.Fatalf("FinishAutoRun success: %v", err)
	}
	status, state, summary, _ := autoRunRowState(t, db, id)
	if status != "success" || state != "sideways" || summary != "市场=sideways 决策=1 成交=1" {
		t.Fatalf("成功轮落库错误: status=%q market_state=%q summary=%q", status, state, summary)
	}

	// 3) 跳过路径：bear 无通过授权决策时仍落库 market_state。
	id2, err := db.AcquireAutoRunLease(&model.AutoRun{
		UserID: u.ID, Trigger: "schedule", Status: "running",
	}, "test:1", 2*time.Minute)
	if err != nil {
		t.Fatalf("AcquireAutoRunLease#2: %v", err)
	}
	if err := db.FinishAutoRun(u.ID, id2, "skipped", "无通过授权的决策", `[]`, `[]`, `[]`, "", "bear"); err != nil {
		t.Fatalf("FinishAutoRun skipped: %v", err)
	}
	status, state, summary, _ = autoRunRowState(t, db, id2)
	if status != "skipped" || state != "bear" || summary != "无通过授权的决策" {
		t.Fatalf("跳过轮落库错误: status=%q market_state=%q summary=%q", status, state, summary)
	}

	// 4) 预览前失败：state 未知传空串，保留 BeginRun 原值（空），不伪造状态。
	id3, err := db.AcquireAutoRunLease(&model.AutoRun{
		UserID: u.ID, Trigger: "schedule", Status: "running",
	}, "test:1", 2*time.Minute)
	if err != nil {
		t.Fatalf("AcquireAutoRunLease#3: %v", err)
	}
	if err := db.FinishAutoRun(u.ID, id3, "failed", "预览失败", `[]`, `[]`, `[]`, "行情源不可用", ""); err != nil {
		t.Fatalf("FinishAutoRun failed: %v", err)
	}
	status, state, summary, errMsg := autoRunRowState(t, db, id3)
	if status != "failed" || state != "" || summary != "预览失败" || errMsg != "行情源不可用" {
		t.Fatalf("预览前失败落库错误: status=%q market_state=%q summary=%q err=%q", status, state, summary, errMsg)
	}

	// 5) 空 state 不覆盖已有 market_state（例如未来在 BeginRun 预写或重复结算）。
	id4, err := db.AcquireAutoRunLease(&model.AutoRun{
		UserID: u.ID, Trigger: "schedule", Status: "running", MarketState: "bull",
	}, "test:1", 2*time.Minute)
	if err != nil {
		t.Fatalf("AcquireAutoRunLease#4: %v", err)
	}
	if err := db.FinishAutoRun(u.ID, id4, "failed", "执行失败", `[]`, `[]`, `[]`, "订单网关错误", ""); err != nil {
		t.Fatalf("FinishAutoRun failed#4: %v", err)
	}
	if _, state, _, _ := autoRunRowState(t, db, id4); state != "bull" {
		t.Fatalf("FinishAutoRun 空 state 不应清空已有 market_state: got %q, want bull", state)
	}

	// 6) LoadAutoRuns（/api/me/autopilot runs 的读取路径）能读回 market_state。
	runs := db.LoadAutoRuns(u.ID, 10)
	if len(runs) != 4 {
		t.Fatalf("LoadAutoRuns=%d, want 4", len(runs))
	}
	if runs[0].ID != id4 || runs[0].MarketState != "bull" {
		t.Fatalf("最新运行记录读回错误: %+v", runs[0])
	}
	if runs[3].ID != id || runs[3].MarketState != "sideways" || runs[3].Status != "success" {
		t.Fatalf("首轮运行记录读回错误: %+v", runs[3])
	}
}
