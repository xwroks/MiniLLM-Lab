package research

// H1-2026-001（W2）预注册变体与 dev 窗口探索性预演。
// 说明：本文件只做 dev（2024-01-02..2025-06-30）可行性/功效预演，不打开 OOS/lockbox、不做晋级判定；
// 主判定仍按 reports/research/registry/H1-2026-001.md 在全市场 PIT 池上一次性执行。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/strategy"
)

// H1Variants 为 H1-2026-001 预注册变体（顺序即报告顺序）。
var H1Variants = []Variant{
	{ID: "V0", Name: "swing_v1 基线", Description: "swing_v1 默认参数；SwingV2Variant=0（原逻辑）", Experiment: strategy.ExperimentConfig{}},
	{ID: "V1", Name: "突破确认收紧", Description: "仅 rangeOK：Price>=High20*1.00 且 VolRatio>=1.10", Experiment: strategy.ExperimentConfig{SwingV2Variant: 1}},
	{ID: "V2", Name: "动量确认收紧", Description: "仅 momentumOK：VolRatio>=1.10 且 Ret5>0 且 Price>MA20", Experiment: strategy.ExperimentConfig{SwingV2Variant: 2}},
	{ID: "V3", Name: "回踩确认收紧", Description: "仅 pullbackOK：Price>=MA20*1.00 且 <=MA10+1.0*ATR 且 RSI 35–68", Experiment: strategy.ExperimentConfig{SwingV2Variant: 3}},
	{ID: "V4", Name: "连续分位形态门（主假设）", Description: "F=0.6*pos20+0.4*volRank250>=0.80 且 trendOK", Experiment: strategy.ExperimentConfig{SwingV2Variant: 4}},
}

// H1ExploreRow 单个变体 dev 窗口观察结果。
type H1ExploreRow struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Experiment  strategy.ExperimentConfig `json:"experiment"`
	Dev         WindowMetrics             `json:"dev"`
}

// H1ExploreResult 为 dev 探索汇总（非正式判定）。
type H1ExploreResult struct {
	ExpID       string         `json:"exp_id"`
	Stage       string         `json:"stage"`
	Note        string         `json:"note"`
	SnapshotID  string         `json:"snapshot_id"`
	GeneratedAt string         `json:"generated_at"`
	Window      Window         `json:"window"`
	Variants    []H1ExploreRow `json:"variants"`
}

// RunH1DevExplore 在给定快照上只跑 H1 V0–V4 的 dev 窗口（非正式 OOS/lockbox）。
func RunH1DevExplore(snapshotDir, cfgPath, outPath string, logf func(string, ...any)) (*H1ExploreResult, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	ds, mf, err := LoadSnapshotDataset(snapshotDir)
	if err != nil {
		return nil, err
	}
	dev := Window{Name: "dev", Start: "2024-01-02", End: "2025-06-30"}
	res := &H1ExploreResult{
		ExpID: "H1-2026-001", Stage: "dev-explore",
		Note:        "仅 dev（2024-01-02..2025-06-30）探索性预演：未打开 OOS/lockbox，不构成预注册主判定或晋级依据；正式判定须按 registry 在全市场 PIT 池一次性执行。当前快照为 E2/G0 的 15 只核心池对照数据集（非主判定池）。",
		SnapshotID:  mf.SnapshotID,
		GeneratedAt: time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05 -0700"),
		Window:      dev,
	}
	for _, v := range H1Variants {
		out, err := RunVariant(ds, cfg, v, 5, strategy.Config{}, []Window{dev})
		if err != nil {
			return nil, err
		}
		m := out.Windows["dev"]
		res.Variants = append(res.Variants, H1ExploreRow{ID: v.ID, Name: v.Name, Description: v.Description, Experiment: v.Experiment, Dev: m})
		if logf != nil {
			logf("H1 dev %s %s: ret=%.2f%% ann=%.2f%% excessHS300Ann=%.2fpp mdd=%.2f%% sharpe=%.2f turnoverAnn=%.1fx closed=%d",
				v.ID, v.Name, m.TotalReturn*100, m.Annualized*100, m.ExcessHS300Ann*100, m.MaxDrawdown*100, m.Sharpe, m.TurnoverAnnualized, m.ClosedTrades)
		}
	}
	if outPath != "" {
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return nil, err
		}
		b, err := json.MarshalIndent(res, "", " ")
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(outPath, append(b, '\n'), 0o644); err != nil {
			return nil, err
		}
	}
	return res, nil
}
