package loop

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/shadow"
	"aiguling/pkg/store"
)

// 非交易时段 PreviewPlan 只生成下一交易日参考，不得提前写入当日 shadow_days；
// 交易时段 Preview 才写入影子组合。
func TestPreviewPlanDoesNotWriteShadow(t *testing.T) {
	cfg := config.DefaultConfig()
	corePool := append([]string(nil), cfg.Pool...)
	candidates := make([]string, 0, 60)
	for i := 0; i < 60; i++ {
		candidates = append(candidates, fmt.Sprintf("sz002%03d", i))
	}
	allCodes := append(append([]string(nil), corePool...), candidates...)
	quotes := make(map[string]model.Stock, len(allCodes))
	bars := make(map[string][]model.Bar, len(allCodes)+1)
	for _, code := range corePool {
		b := stateTestDowntrendBars(120, 20, 0.05)
		bars[code] = b
		quotes[code] = stateTestQuote(code, "核心"+code, b[len(b)-1].Close, false, 1e7)
	}
	for _, code := range candidates {
		b := stateTestUptrendBars(120, 10, 0.03)
		bars[code] = b
		quotes[code] = stateTestQuote(code, "候选"+code, b[len(b)-1].Close, true, 2e9)
	}
	bars[cfg.Market.IndexCode] = stateTestIndexBars("mild_down")

	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "shadow_preview.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc := shadow.New(db, cfg.EffectiveExecution())
	if _, err := svc.Create(9, "测试影子", "swing_v1", "sh000300", 1000000); err != nil {
		t.Fatal(err)
	}

	gw := &fakeMarketGateway{quotes: quotes, bars: bars}
	l := newStateTestLoop(t, cfg, &model.Account{Cash: 1_000_000}, gw)
	l.prov.SetUniverseProvider(func() []string { return append([]string(nil), allCodes...) })
	l.SetShadow(svc)

	if _, _, err := l.PreviewPlan(context.Background()); err != nil {
		t.Fatalf("PreviewPlan: %v", err)
	}
	var n int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM shadow_days`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("PreviewPlan 不应写入影子组合，实际 %d 行", n)
	}

	if _, _, err := l.Preview(context.Background()); err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM shadow_days`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("交易时段 Preview 应写入影子组合")
	}
}
