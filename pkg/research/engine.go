package research

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/strategy"
)

// ExpID 为预注册实验编号。
const ExpID = "E2-2026-001"

// Variant 定义一个预注册变体（V0–V5）。
type Variant struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Experiment  strategy.ExperimentConfig `json:"experiment"`
}

// Variants 为预注册锁定的变体集合（顺序即报告顺序）。
var Variants = []Variant{
	{ID: "V0", Name: "当前规则基线", Description: "swing_v1 默认参数；实验开关全关（默认行为）", Experiment: strategy.ExperimentConfig{}},
	{ID: "V1", Name: "移除动能衰竭整仓退出", Description: "Experiment.DisableKineticExit=true；其余同 V0（主假设）", Experiment: strategy.ExperimentConfig{DisableKineticExit: true}},
	{ID: "V2", Name: "动能衰竭仅持有≥3日且浮亏<-1R", Description: "Experiment.KineticRequireLossR=1.0；保留 days>=3、MA10/MA5 条件", Experiment: strategy.ExperimentConfig{KineticRequireLossR: 1.0}},
	{ID: "V3", Name: "时间止损自然日→交易日", Description: "Experiment.TimeStopTradingDays=true；按 sh000300 交易日历计 10 个交易日", Experiment: strategy.ExperimentConfig{TimeStopTradingDays: true}},
	{ID: "V4", Name: "R 冻结（入场 R）", Description: "Experiment.FreezeEntryR=true；profitR 分母冻结为入场日 max(1.6×ATR14, 收盘×1.5%)", Experiment: strategy.ExperimentConfig{FreezeEntryR: true}},
	{ID: "V5", Name: "<200 股规则开关", Description: "Experiment.DisableSub200PartialRule=true；解除 partialShares <200 股早退（预期无影响）", Experiment: strategy.ExperimentConfig{DisableSub200PartialRule: true}},
}

// DiffStat：日收益差（或日超额）序列的 NW t 检验与循环块自助 90% CI（年化均值）。
type DiffStat struct {
	MeanDaily   float64 `json:"mean_daily"`
	AnnMean     float64 `json:"annualized_mean"`
	NWT         float64 `json:"newey_west_t"`
	NWPOneSide  float64 `json:"newey_west_p_one_sided"`
	CI90LowAnn  float64 `json:"bootstrap_ci90_low_ann"`
	CI90HighAnn float64 `json:"bootstrap_ci90_high_ann"`
	BlockDays   int     `json:"block_days"`
	BootstrapN  int     `json:"bootstrap_reps"`
}

// VariantEval 汇总一个变体的 dev/OOS 指标与相对 V0 / 基准的统计检验。
type VariantEval struct {
	ID                string                    `json:"id"`
	Name              string                    `json:"name"`
	Experiment        strategy.ExperimentConfig `json:"experiment"`
	Dev               WindowMetrics             `json:"dev"`
	OOS               WindowMetrics             `json:"oos"`
	DiffVsV0OOS       DiffStat                  `json:"diff_vs_v0_oos"`
	DiffVsV0Dev       DiffStat                  `json:"diff_vs_v0_dev"`
	ExcessHS300OOS    DiffStat                  `json:"excess_hs300_oos"`
	ExcessPoolOOS     DiffStat                  `json:"excess_pool_oos"`
	DeflatedSharpeOOS DSRReport                 `json:"deflated_sharpe_oos"`
}

// FamilyReport 为多重检验族汇总。
type FamilyReport struct {
	Name            string             `json:"name"`
	Members         []string           `json:"members"`
	Test            string             `json:"test"`
	PValues         map[string]float64 `json:"p_values_raw"`
	QValuesBH       map[string]float64 `json:"q_values_bh"`
	BonferroniAlpha float64            `json:"bonferroni_alpha"`
	PassUnadjusted  map[string]bool    `json:"pass_unadjusted_p05"`
	PassBH          map[string]bool    `json:"pass_bh_q10"`
	PassBonferroni  map[string]bool    `json:"pass_bonferroni"`
	Note            string             `json:"note"`
}

// NeighborhoodRow 为单参数 ±20% 邻域稳健性结果（V0 vs V1，OOS）。
type NeighborhoodRow struct {
	Param               string  `json:"param"`
	BaseValue           float64 `json:"base_value"`
	Factor              float64 `json:"factor"`
	Value               float64 `json:"value"`
	V0OOSReturn         float64 `json:"v0_oos_return"`
	V1OOSReturn         float64 `json:"v1_oos_return"`
	V0OOSExcessHS300Ann float64 `json:"v0_oos_excess_hs300_ann"`
	V1OOSExcessHS300Ann float64 `json:"v1_oos_excess_hs300_ann"`
	DeltaExcessHS300Ann float64 `json:"delta_excess_hs300_ann"`
	DeltaExcessPoolAnn  float64 `json:"delta_excess_pool_ann"`
	DeltaReturn         float64 `json:"delta_return"`
	V1BeatsV0           bool    `json:"v1_beats_v0"`
}

// CostRow 为成本敏感性（滑点 10/20bp）结果（OOS）。
type CostRow struct {
	VariantID         string  `json:"variant_id"`
	SlippageBps       float64 `json:"slippage_bps"`
	OOSReturn         float64 `json:"oos_return"`
	OOSAnn            float64 `json:"oos_annualized"`
	OOSExcessHS300Ann float64 `json:"oos_excess_hs300_ann"`
	OOSExcessPoolAnn  float64 `json:"oos_excess_pool_ann"`
	OOSMaxDD          float64 `json:"oos_max_drawdown"`
	OOSSharpe         float64 `json:"oos_sharpe"`
	OOSTurnoverAnn    float64 `json:"oos_turnover_annualized"`
	DeltaVsV0ExcessHS float64 `json:"delta_vs_v0_excess_hs300_ann"`
	DeltaVsV0Return   float64 `json:"delta_vs_v0_return"`
}

// DecompRun 为归因分解中的一次运行摘要。
type DecompRun struct {
	Label             string  `json:"label"`
	Dataset           string  `json:"dataset"`
	DataStart         string  `json:"data_start"`
	DataEnd           string  `json:"data_end"`
	EffectiveStart    string  `json:"effective_start"`
	EffectiveEnd      string  `json:"effective_end"`
	Warmup            int     `json:"warmup"`
	TotalReturn       float64 `json:"total_return"`
	Annualized        float64 `json:"annualized"`
	MaxDD             float64 `json:"max_drawdown"`
	Sharpe            float64 `json:"sharpe"`
	Turnover          float64 `json:"turnover"`
	BenchmarkPool     float64 `json:"benchmark_pool_return"`
	BenchmarkHS300    float64 `json:"benchmark_hs300_return"`
	Trades            int     `json:"trades"`
	ClosedTrades      int     `json:"closed_trades"`
	Rejects           int     `json:"rejects"`
	RoundTripsSHA256  string  `json:"round_trips_sha256"`
	EquityCurveSHA256 string  `json:"equity_curve_sha256"`
}

// Decomposition 解释 V0（P1-01b 复权数据）与 G0 基线（旧缓存）的差异来源。
type Decomposition struct {
	G0Cache           DecompRun `json:"g0_cache_v0"`
	G0DocExpected     float64   `json:"g0_doc_expected_total_return"`
	G0DocMatch        bool      `json:"g0_cache_reproduces_doc_baseline"`
	AdjG0Window       DecompRun `json:"adj_qfq_g0_window_v0"`
	RawG0Window       DecompRun `json:"raw_unadjusted_g0_window_v0"`
	AdjFull           DecompRun `json:"adj_qfq_full_v0"`
	RawFull           DecompRun `json:"raw_unadjusted_full_v0"`
	AdjustmentEffect  float64   `json:"adjustment_effect_adj_vs_g0cache_same_window"`
	WindowEffect      float64   `json:"window_effect_adj_full_vs_adj_g0window"`
	RawVsAdjG0        float64   `json:"raw_vs_adj_g0_window"`
	G0VsRawDiffDays   int       `json:"g0_cache_vs_raw_daily_return_diff_days"`
	G0VsRawDiffMaxPct float64   `json:"g0_cache_vs_raw_max_daily_diff_pct"`
	G0VsRawNote       string    `json:"g0_cache_vs_raw_note"`
}

// LockboxResult 为 lockbox 非盲确认结果（仅打开一次）。
type LockboxResult struct {
	OpenedAt       string                   `json:"opened_at"`
	NonBlind       bool                     `json:"non_blind"`
	Contaminated   bool                     `json:"contaminated"`
	Disclosure     string                   `json:"disclosure"`
	V0             WindowMetrics            `json:"v0"`
	V1             WindowMetrics            `json:"v1"`
	AllVariants    map[string]WindowMetrics `json:"all_variants"`
	Full           map[string]WindowMetrics `json:"full_window_all_variants"`
	V1VsV0Return   float64                  `json:"v1_vs_v0_return"`
	V1VsV0Excess   float64                  `json:"v1_vs_v0_excess_hs300_ann"`
	V1ImprovesBoth bool                     `json:"v1_improves_both_return_and_excess"`
}

// E2Bundle 为实验完整结果（写入 JSON 与用于渲染报告）。
type E2Bundle struct {
	ExpID              string              `json:"exp_id"`
	Stage              string              `json:"stage"`
	GeneratedAt        string              `json:"generated_at"`
	Head               string              `json:"git_head"`
	WorktreeDiffSHA    string              `json:"worktree_snapshot_diff_sha256"`
	CodeNote           string              `json:"code_note"`
	SnapshotID         string              `json:"snapshot_id"`
	ManifestSHA256     string              `json:"manifest_sha256"`
	SnapshotDir        string              `json:"snapshot_dir"`
	DataStart          string              `json:"data_start"`
	DataEnd            string              `json:"data_end"`
	TradingDays        int                 `json:"trading_days"`
	Adjustment         string              `json:"adjustment"`
	AdjMethod          string              `json:"adj_method"`
	DataQuality        QualityReport       `json:"data_quality"`
	ConfigPath         string              `json:"config_path"`
	ConfigSHA256       string              `json:"config_sha256"`
	Variants           []VariantEval       `json:"variants"`
	Family             FamilyReport        `json:"multiple_testing_family"`
	PBOOOS             PBOReport           `json:"pbo_oos"`
	PBODEVE            PBOReport           `json:"pbo_dev"`
	CostSensitivity    []CostRow           `json:"cost_sensitivity"`
	Neighborhood       []NeighborhoodRow   `json:"neighborhood_oos"`
	NeighborhoodNote   string              `json:"neighborhood_note"`
	Decomposition      Decomposition       `json:"v0_decomposition_vs_g0"`
	OOSRoundTrips      map[string]string   `json:"oos_round_trips_sha256"`
	DataOrigin         string              `json:"data_origin"`
	FallbackDisclosure string              `json:"fallback_timing_disclosure"`
	CrossCheck         *SnapshotCrossCheck `json:"official_snapshot_crosscheck,omitempty"`
	Lockbox            *LockboxResult      `json:"lockbox,omitempty"`
	Verdict            Verdict             `json:"verdict"`
	Warnings           []string            `json:"warnings"`
	ReproduceCommands  []string            `json:"reproduce_commands"`
}

// Verdict 为依据预注册规则得出的判定。
type Verdict struct {
	H1Supported        bool     `json:"h1_supported"`
	H1Reasons          []string `json:"h1_reasons"`
	G2GateMet          bool     `json:"g2_gate_met"`
	G2GateReasons      []string `json:"g2_gate_reasons"`
	PromoteToShadow    bool     `json:"promote_to_shadow_candidate"`
	Recommendation     string   `json:"recommendation"`
	BestVariant        string   `json:"best_variant"`
	SecondarySummaries []string `json:"secondary_summaries"`
}

// RunOptions 控制 E2 执行（分阶段：prelockbox 冻结 OOS → lockbox 打开一次）。
type RunOptions struct {
	ConfigPath          string
	SnapshotDir         string
	BaseDir             string // reports/research/E2-2026-001（派生缓存/冻结/OOS 产物）
	OutDir              string // reports/p2（最终报告/JSON）
	RunsDir             string // 运行产物目录
	Stage               string // prelockbox | lockbox
	Force               bool
	OfficialSnapshotDir string // g1-data 正式快照目录；空则自动探测 data/snapshots
}

func sha256JSON(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// RunVariantOutput 为单次回测的运行结果与窗口指标。
type RunVariantOutput struct {
	VariantID   string
	SlippageBps float64
	Experiment  strategy.ExperimentConfig
	Result      *backtest.PortfolioResult
	Windows     map[string]WindowMetrics
	Daily       map[string][]float64 // window → daily strategy returns
	ExcessHS300 map[string][]float64
	ExcessPool  map[string][]float64
	RTOOSHash   string
	RTFullHash  string
}

// RunVariant 用给定变体/滑点/覆盖跑一次组合回测，并计算 windows 指标与日序列。
func RunVariant(ds backtest.Dataset, cfg config.Config, v Variant, slippageBps float64, ov strategy.Config, windows []Window) (*RunVariantOutput, error) {
	if ov.Experiment == (strategy.ExperimentConfig{}) {
		ov.Experiment = v.Experiment
	}
	pcfg := PortfolioConfigForOverride(cfg, slippageBps, ov)
	res, err := backtest.RunPortfolio(ds, pcfg)
	if err != nil {
		return nil, err
	}
	out := &RunVariantOutput{
		VariantID: v.ID, SlippageBps: slippageBps, Experiment: v.Experiment, Result: res,
		Windows: map[string]WindowMetrics{}, Daily: map[string][]float64{},
		ExcessHS300: map[string][]float64{}, ExcessPool: map[string][]float64{},
	}
	for _, w := range windows {
		m := ComputeWindowMetrics(res, ds, w)
		out.Windows[w.Name] = m
		out.Daily[w.Name] = WindowDailyReturns(res, ds, w)
		out.ExcessHS300[w.Name] = WindowDailyExcess(res, ds, w, "hs300")
		out.ExcessPool[w.Name] = WindowDailyExcess(res, ds, w, "pool")
	}
	var oosRT, fullRT []backtest.RoundTrip
	for _, rt := range res.RoundTrips {
		fullRT = append(fullRT, rt)
		if rt.ExitDate <= "2026-06-30" {
			oosRT = append(oosRT, rt)
		}
	}
	out.RTOOSHash = sha256JSON(oosRT)
	out.RTFullHash = sha256JSON(fullRT)
	return out, nil
}

func windowsForStage(stage string) []Window {
	if stage == "lockbox" {
		return E2Windows // dev, oos, lockbox, full
	}
	return []Window{E2Windows[0], E2Windows[1]} // dev, oos only（lockbox 不评估）
}

func computeDiffStat(a, b []float64) DiffStat {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	d := make([]float64, n)
	for i := 0; i < n; i++ {
		d[i] = a[i] - b[i]
	}
	mean, t, p, _ := NeweyWestT(d, 5)
	_, lo, hi := BlockBootstrapCI(d, 10, 5000, 20261216, 0.10, MeanStat)
	return DiffStat{MeanDaily: mean, AnnMean: mean * 252, NWT: t, NWPOneSide: p, CI90LowAnn: lo * 252, CI90HighAnn: hi * 252, BlockDays: 10, BootstrapN: 5000}
}

// NeweyWestStat 仅返回 NW 检验（供测试与单序列使用）。
func NeweyWestStat(x []float64, lag int) (mean, t, p float64) {
	m, tt, pp, _ := NeweyWestT(x, lag)
	return m, tt, pp
}

func dailySR(daily []float64) float64 {
	m, sd := meanStd(daily)
	if sd <= 0 {
		return 0
	}
	return m / sd
}

// RunE2 执行预注册 E2 实验：prelockbox 跑 dev/OOS 并冻结；lockbox 阶段校验冻结后打开一次。
func RunE2(opts RunOptions, logf func(string, ...any)) (*E2Bundle, error) {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	if opts.ConfigPath == "" {
		opts.ConfigPath = "config.json"
	}
	if opts.SnapshotDir == "" {
		opts.SnapshotDir = "reports/research/E2-2026-001/dataset"
	}
	if opts.BaseDir == "" {
		opts.BaseDir = "reports/research/E2-2026-001"
	}
	if opts.OutDir == "" {
		opts.OutDir = "reports/p2"
	}
	if opts.RunsDir == "" {
		opts.RunsDir = filepath.Join(opts.BaseDir, "runs")
	}
	if opts.Stage == "" {
		opts.Stage = "prelockbox"
	}
	if opts.Stage != "prelockbox" && opts.Stage != "lockbox" {
		return nil, fmt.Errorf("未知 stage：%s（prelockbox|lockbox）", opts.Stage)
	}
	if err := os.MkdirAll(opts.BaseDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(opts.RunsDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return nil, err
	}
	frozenPath := filepath.Join(opts.BaseDir, "oos_frozen.json")
	openMarker := filepath.Join(opts.BaseDir, "lockbox_opened.json")
	if opts.Stage == "lockbox" {
		if _, err := os.Stat(frozenPath); err != nil {
			return nil, fmt.Errorf("lockbox 阶段要求先完成 prelockbox 并冻结 OOS（缺 %s）", frozenPath)
		}
		if _, err := os.Stat(openMarker); err == nil && !opts.Force {
			return nil, fmt.Errorf("lockbox 已打开过（%s 存在）：按预注册只允许打开一次；拒绝重复评估", openMarker)
		}
	}

	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("加载配置: %w", err)
	}
	cfgRaw, _ := os.ReadFile(opts.ConfigPath)
	ds, mf, err := LoadSnapshotDataset(opts.SnapshotDir)
	if err != nil {
		return nil, fmt.Errorf("加载/校验数据快照: %w", err)
	}
	_, qreport, err := ValidateSnapshot(opts.SnapshotDir)
	if err != nil {
		return nil, fmt.Errorf("校验数据快照: %w", err)
	}
	dq := mf.Quality
	if qreport != nil {
		dq.RowsChecked = qreport.RowsChecked
		dq.OHLCInvalid = qreport.OHLCInvalid
		dq.NonPositive = qreport.NonPositive
		dq.MissingDates = qreport.MissingDates
		dq.DuplicateKeys = qreport.DuplicateKeys
		dq.TradingDays = mf.TradingDays
		dq.CodeCount = len(mf.Codes)
		dq.TotalRows = mf.TotalRows
		dq.ExRightCount = len(mf.ExRights)
	}
	// 数据来源、fallback 时序偏离披露、g1-data 正式快照交叉核对
	offDir := opts.OfficialSnapshotDir
	if offDir == "" {
		offDir = DetectOfficialSnapshot()
	}
	var cross *SnapshotCrossCheck
	if offDir != "" {
		if cc, cerr := CrossCheckSnapshots(opts.SnapshotDir, offDir); cerr == nil {
			cross = cc
			if cb, jerr := json.MarshalIndent(cc, "", " "); jerr == nil {
				_ = os.WriteFile(filepath.Join(opts.BaseDir, "g1_crosscheck.json"), append(cb, '\n'), 0o644)
			}
			logf("g1 正式快照交叉核对：%s", cc.Summary())
		} else {
			logf("g1 正式快照交叉核对未完成：%v", cerr)
		}
	} else {
		logf("g1 正式快照尚未出现：跳过交叉核对（交付后可重跑 lockbox 或回填）")
	}
	isFallback := strings.Contains(mf.Source, "self-built")
	dataOrigin := fmt.Sprintf("%s（source: %s）", mf.SnapshotID, mf.Source)
	fallback := ""
	if isFallback {
		fallback = "本实验数据快照为 fallback 自建（只读 `data/research.db` raw + 原始 `pre_close` 派生复权，前复权乘法总收益口径），独立于 data-spec/g1-data 正式快照。预注册写定“2026-12-16 16:45 仍无快照才 fallback 自建”；实际因原 data-spec 探针后异常退出（未写代码），本快照于 2026-12-16 16:28 提前构建（早于 16:45 阈值，时序偏离如实披露），未继续空等。该提前 fallback 不改变预注册假设、变体、指标、检验族或判定规则。"
		if cross != nil {
			fallback += fmt.Sprintf(" g1-data 正式快照已交付并完成交叉核对：官方 `%s`（manifest `%s`） vs 本快照；核对 %d 只 × %d 日共 %d 根 bar；%s", cross.OfficialSnapshotID, cross.OfficialManifestSHA256, cross.Codes, cross.Days, cross.BarsCompared, cross.Summary())
		} else {
			fallback += " 截至本报告生成时，g1-data 正式快照尚未交付/未完成交叉核对；待交付后回填 frozen_data 并核对。"
		}
	} else {
		fallback = "本实验数据快照来自正式交付：" + dataOrigin + "。"
		if cross != nil {
			fallback += " " + cross.Summary()
		}
	}
	logf("快照 %s manifest=%s 区间 %s..%s 交易日=%d 质量门: rows=%d ohlc_invalid=%d", mf.SnapshotID, mf.ManifestSHA256[:16], mf.StartDate, mf.EndDate, mf.TradingDays, qreport.RowsChecked, qreport.OHLCInvalid)

	head := ""
	if out, err := exec.Command("git", "rev-parse", "HEAD").Output(); err == nil {
		head = strings.TrimSpace(string(out))
	}
	diffSHA := ""
	if b, err := os.ReadFile("reports/sprint0/backtest/code_snapshot.json"); err == nil {
		var cs struct {
			DiffSHA string `json:"diff_sha256"`
			Head    string `json:"git_head"`
		}
		if json.Unmarshal(b, &cs) == nil {
			diffSHA = cs.DiffSHA
		}
	}
	codeNote := "预注册时 Wave2 快照 HEAD 837afee + diff c2a061c4…；本次实现新增 pkg/research/**、cmd/research/**、pkg/strategy 实验开关（Experiment 零值默认不变）与 pkg/backtest applyStrategyOverrides 复制 Experiment；HEAD/工作区以本字段与报告附录为准。"
	if head == "837afee90c3d71da412449544c9cb719dc333b0f" {
		codeNote = "HEAD 837afee（与预注册一致）；实现新增 pkg/research/**、cmd/research/**、pkg/strategy/experiment_test.go、pkg/strategy ExperimentConfig（零值默认不变）、pkg/backtest applyStrategyOverrides 复制 Experiment。"
	}

	windows := windowsForStage(opts.Stage)
	runSet := map[string]*RunVariantOutput{}
	logf("== 主成本（滑点 5bp）运行 V0–V5 ==")
	for _, v := range Variants {
		out, err := RunVariant(ds, cfg, v, 5, strategy.Config{}, windows)
		if err != nil {
			return nil, fmt.Errorf("%s @5bp: %w", v.ID, err)
		}
		runSet[v.ID] = out
		logf("%s %-24s dev=%+.2f%% oos=%+.2f%% (年化 %+.2f%%, 超额HS300 %+.2fpp, MDD %.2f%%, Sharpe %.2f, 换手年化 %.1fx, 平仓 %d, 动能衰竭 %d)",
			v.ID, v.Name, out.Windows["dev"].TotalReturn*100, out.Windows["oos"].TotalReturn*100,
			out.Windows["oos"].Annualized*100, out.Windows["oos"].ExcessHS300Ann*100,
			out.Windows["oos"].MaxDrawdown*100, out.Windows["oos"].Sharpe,
			out.Windows["oos"].TurnoverAnnualized, out.Windows["oos"].ClosedTrades,
			exitCount(out.Windows["oos"].ExitAttribution, "动能衰竭"))
	}
	logf("== 成本敏感性：滑点 10/20bp 运行 V0–V5 ==")
	costRuns := map[string]*RunVariantOutput{}
	costRuns["5"] = nil // 占位：5bp 已在 runSet
	for _, bps := range []float64{10, 20} {
		for _, v := range Variants {
			out, err := RunVariant(ds, cfg, v, bps, strategy.Config{}, windows)
			if err != nil {
				return nil, fmt.Errorf("%s @%.0fbp: %w", v.ID, bps, err)
			}
			costRuns[fmt.Sprintf("%s@%.0f", v.ID, bps)] = out
			logf("%s @%.0fbp oos=%+.2f%% 年化=%+.2f%% 超额HS300=%+.2fpp MDD=%.2f%% Sharpe=%.2f 换手年化=%.1fx",
				v.ID, bps, out.Windows["oos"].TotalReturn*100, out.Windows["oos"].Annualized*100,
				out.Windows["oos"].ExcessHS300Ann*100, out.Windows["oos"].MaxDrawdown*100, out.Windows["oos"].Sharpe, out.Windows["oos"].TurnoverAnnualized)
		}
	}
	// 邻域（OOS，单参数 ±20%）
	neigh := runNeighborhood(ds, cfg, windows)
	logf("== 参数邻域 ±20%%（V0 vs V1，OOS）：%d/10 保持 V1 优于 V0 ==", countNeighBeats(neigh))
	for _, n := range neigh {
		logf("  %-20s %.2f→%.3f Δ超额HS300=%+.2fpp V1beats=%v", n.Param, n.BaseValue, n.Value, n.DeltaExcessHS300Ann*100, n.V1BeatsV0)
	}

	// 统计/检验族
	evals := make([]VariantEval, 0, len(Variants))
	pvals := map[string]float64{}
	for _, v := range Variants {
		o := runSet[v.ID]
		ev := VariantEval{ID: v.ID, Name: v.Name, Experiment: v.Experiment, Dev: o.Windows["dev"], OOS: o.Windows["oos"]}
		ev.DiffVsV0OOS = computeDiffStat(o.Daily["oos"], runSet["V0"].Daily["oos"])
		ev.DiffVsV0Dev = computeDiffStat(o.Daily["dev"], runSet["V0"].Daily["dev"])
		ev.ExcessHS300OOS = computeDiffStat(o.ExcessHS300["oos"], make([]float64, len(o.ExcessHS300["oos"])))
		ev.ExcessPoolOOS = computeDiffStat(o.ExcessPool["oos"], make([]float64, len(o.ExcessPool["oos"])))
		evals = append(evals, ev)
		if v.ID != "V0" {
			pvals[v.ID] = ev.DiffVsV0OOS.NWPOneSide
		}
	}
	qvals := BHFDR(pvals)
	fam := FamilyReport{
		Name: "exit-rules-2026Q4", Test: "OOS 日收益差（变体−V0）单侧 Newey-West t（lag=5）",
		PValues: pvals, QValuesBH: qvals, BonferroniAlpha: 0.05 / 5.0,
		PassUnadjusted: map[string]bool{}, PassBH: map[string]bool{}, PassBonferroni: map[string]bool{},
		Note: "族内 5 个检验（V1–V5）；BH-FDR q<0.10 或 Bonferroni α=0.05/5=0.01；V0 不参与检验",
	}
	for _, v := range Variants[1:] {
		fam.Members = append(fam.Members, v.ID)
		fam.PassUnadjusted[v.ID] = pvals[v.ID] < 0.05
		fam.PassBH[v.ID] = qvals[v.ID] < 0.10
		fam.PassBonferroni[v.ID] = pvals[v.ID] < fam.BonferroniAlpha
	}
	// 过拟合诊断：PBO（OOS 与 dev）+ deflated Sharpe（N=5：V1–V5）
	oosMatrix := map[string][]float64{}
	devMatrix := map[string][]float64{}
	for _, v := range Variants {
		oosMatrix[v.ID] = runSet[v.ID].Daily["oos"]
		devMatrix[v.ID] = runSet[v.ID].Daily["dev"]
	}
	pboOOS := ComputePBO(oosMatrix, 12)
	pboDev := ComputePBO(devMatrix, 12)
	trialSRs := make([]float64, 0, 5)
	for _, v := range Variants[1:] {
		trialSRs = append(trialSRs, dailySR(runSet[v.ID].Daily["oos"]))
	}
	for i := range evals {
		evals[i].DeflatedSharpeOOS = DeflatedSharpe(runSet[evals[i].ID].Daily["oos"], trialSRs)
	}
	logf("族检验：p=%v q=%v；PBO(OOS)=%.3f；DSR: %s", pvals, qvals, pboOOS.PBO, dsrSummary(evals))

	// 成本敏感性表
	var costRows []CostRow
	addCost := func(vID string, bps float64, o *RunVariantOutput) {
		row := CostRow{VariantID: vID, SlippageBps: bps, OOSReturn: o.Windows["oos"].TotalReturn, OOSAnn: o.Windows["oos"].Annualized,
			OOSExcessHS300Ann: o.Windows["oos"].ExcessHS300Ann, OOSExcessPoolAnn: o.Windows["oos"].ExcessPoolAnn,
			OOSMaxDD: o.Windows["oos"].MaxDrawdown, OOSSharpe: o.Windows["oos"].Sharpe, OOSTurnoverAnn: o.Windows["oos"].TurnoverAnnualized}
		row.DeltaVsV0ExcessHS = row.OOSExcessHS300Ann - baseCostExcess(vID, bps, runSet, costRuns)
		row.DeltaVsV0Return = row.OOSReturn - baseCostReturn(bps, runSet, costRuns)
		costRows = append(costRows, row)
	}
	for _, v := range Variants {
		addCost(v.ID, 5, runSet[v.ID])
	}
	for _, bps := range []float64{10, 20} {
		for _, v := range Variants {
			addCost(v.ID, bps, costRuns[fmt.Sprintf("%s@%.0f", v.ID, bps)])
		}
	}

	// 归因分解
	decomp, err := runDecomposition(cfg, opts.SnapshotDir, opts.BaseDir)
	if err != nil {
		return nil, fmt.Errorf("V0 归因分解: %w", err)
	}
	logf("归因：G0缓存复现=%+.2f%%（文档 +10.30%%，match=%v）；同窗复权=%+.2f%%；同窗未复权=%+.2f%%；全区间复权=%+.2f%%",
		decomp.G0Cache.TotalReturn*100, decomp.G0DocMatch, decomp.AdjG0Window.TotalReturn*100, decomp.RawG0Window.TotalReturn*100, decomp.AdjFull.TotalReturn*100)

	// 保存 5bp 运行产物（prelockbox 阶段裁剪掉 lockbox 区间，避免提前暴露）
	for _, v := range Variants {
		if err := saveRunArtifact(opts.RunsDir, runSet[v.ID], opts.Stage); err != nil {
			return nil, err
		}
	}

	bundle := &E2Bundle{
		ExpID: ExpID, Stage: opts.Stage, GeneratedAt: nowCST(), Head: head, WorktreeDiffSHA: diffSHA, CodeNote: codeNote,
		SnapshotID: mf.SnapshotID, ManifestSHA256: mf.ManifestSHA256, SnapshotDir: opts.SnapshotDir,
		DataStart: mf.StartDate, DataEnd: mf.EndDate, TradingDays: mf.TradingDays, Adjustment: mf.Adjustment, AdjMethod: mf.AdjMethod,
		DataQuality: dq, DataOrigin: dataOrigin, FallbackDisclosure: fallback, CrossCheck: cross,
		ConfigPath: opts.ConfigPath, ConfigSHA256: sha256Hex(cfgRaw),
		Variants: evals, Family: fam, PBOOOS: pboOOS, PBODEVE: pboDev, CostSensitivity: costRows,
		Neighborhood: neigh, NeighborhoodNote: "单参数 ±20% 一次性扰动（其余为默认）；V0 与 V1 同参数对照；Δ= V1−V0（OOS 年化超额 vs sh000300）；≥7/10 保持 V1 优于 V0 视为邻域稳健",
		Decomposition: decomp,
		OOSRoundTrips: func() map[string]string {
			m := map[string]string{}
			for _, v := range Variants {
				m[v.ID] = runSet[v.ID].RTOOSHash
			}
			return m
		}(),
	}
	if opts.Stage == "lockbox" {
		// 与冻结 OOS 对比，确保 OOS 未被重算/篡改
		var frozen E2Bundle
		if b, err := os.ReadFile(frozenPath); err == nil {
			_ = json.Unmarshal(b, &frozen)
			if err := verifyFrozenOOS(&frozen, bundle, runSet); err != nil {
				return nil, err
			}
			bundle.Warnings = append(bundle.Warnings, "lockbox 为非盲确认（G0 已公开 2026 年度/归因）；OOS 为主判定。")
		}
		lb := &LockboxResult{
			OpenedAt: nowCST(), NonBlind: true, Contaminated: true,
			Disclosure:  "G0 基线报告已公开展示全区间/2025/2026 年度收益与退出归因，2026-07..2026-12 已在预注册前暴露；本 lockbox 仅作一次非盲确认，不用于选择变体或调参。",
			AllVariants: map[string]WindowMetrics{}, Full: map[string]WindowMetrics{},
		}
		for _, v := range Variants {
			lb.AllVariants[v.ID] = runSet[v.ID].Windows["lockbox"]
			lb.Full[v.ID] = runSet[v.ID].Windows["full"]
		}
		lb.V0 = lb.AllVariants["V0"]
		lb.V1 = lb.AllVariants["V1"]
		lb.V1VsV0Return = lb.V1.TotalReturn - lb.V0.TotalReturn
		lb.V1VsV0Excess = lb.V1.ExcessHS300Ann - lb.V0.ExcessHS300Ann
		lb.V1ImprovesBoth = lb.V1VsV0Return >= 0 && lb.V1VsV0Excess >= 0
		bundle.Lockbox = lb
		// 写 lockbox 一次打开标记
		marker := map[string]any{"exp_id": ExpID, "opened_at": lb.OpenedAt, "non_blind": true, "snapshot_id": mf.SnapshotID}
		mb, _ := json.MarshalIndent(marker, "", " ")
		if err := os.WriteFile(openMarker, mb, 0o644); err != nil {
			return nil, err
		}
		// 保存完整产物（含 lockbox）覆盖裁剪版
		for _, v := range Variants {
			if err := saveRunArtifact(opts.RunsDir, runSet[v.ID], "lockbox"); err != nil {
				return nil, err
			}
		}
	} else {
		// 冻结 OOS（含 dev/OOS 指标、统计、成本、邻域；无 lockbox）
		saveBundle := *bundle
		saveBundle.Verdict = evaluateVerdict(&saveBundle)
		fb, _ := json.MarshalIndent(saveBundle, "", " ")
		if err := os.WriteFile(frozenPath, fb, 0o644); err != nil {
			return nil, err
		}
		logf("OOS 已冻结：%s（%s）", frozenPath, saveBundle.GeneratedAt)
	}
	bundle.Verdict = evaluateVerdict(bundle)
	bundle.ReproduceCommands = []string{
		"go run ./cmd/research -stage prelockbox -config config.json -snapshot " + opts.SnapshotDir + " -out-dir " + opts.OutDir,
		"go run ./cmd/research -stage lockbox -config config.json -snapshot " + opts.SnapshotDir + " -out-dir " + opts.OutDir,
		"go run ./cmd/research -stage render -base-dir " + opts.BaseDir + " -out-dir " + opts.OutDir + "  # 仅重渲染/补充交叉核对，不重开 lockbox",
	}
	if opts.Stage == "lockbox" {
		// 保存最终 bundle，便于在不重开 lockbox 的前提下补充交叉核对/重渲染报告。
		if fb, jerr := json.MarshalIndent(bundle, "", " "); jerr == nil {
			_ = os.WriteFile(filepath.Join(opts.BaseDir, "final_bundle.json"), append(fb, '\n'), 0o644)
		}
	}
	logf("判定：H1=%v；G2=%v；建议=%s", bundle.Verdict.H1Supported, bundle.Verdict.G2GateMet, bundle.Verdict.Recommendation)
	return bundle, nil
}

func baseCostExcess(vID string, bps float64, runSet map[string]*RunVariantOutput, costRuns map[string]*RunVariantOutput) float64 {
	if vID == "V0" {
		if bps == 5 {
			return runSet["V0"].Windows["oos"].ExcessHS300Ann
		}
		return costRuns[fmt.Sprintf("V0@%.0f", bps)].Windows["oos"].ExcessHS300Ann
	}
	if bps == 5 {
		return runSet["V0"].Windows["oos"].ExcessHS300Ann
	}
	return costRuns[fmt.Sprintf("V0@%.0f", bps)].Windows["oos"].ExcessHS300Ann
}

func baseCostReturn(bps float64, runSet map[string]*RunVariantOutput, costRuns map[string]*RunVariantOutput) float64 {
	if bps == 5 {
		return runSet["V0"].Windows["oos"].TotalReturn
	}
	return costRuns[fmt.Sprintf("V0@%.0f", bps)].Windows["oos"].TotalReturn
}

// runNeighborhood 对 V0/V1 做单参数 ±20% 邻域（OOS；覆盖在插件 Apply 之后生效）。
func runNeighborhood(ds backtest.Dataset, cfg config.Config, windows []Window) []NeighborhoodRow {
	type spec struct {
		param  string
		base   float64
		factor float64
		value  float64
	}
	specs := []spec{
		{"risk_per_trade_pct", 0.012, 0.8, 0.0096}, {"risk_per_trade_pct", 0.012, 1.2, 0.0144},
		{"atr_stop_mult", 1.6, 0.8, 1.28}, {"atr_stop_mult", 1.6, 1.2, 1.92},
		{"atr_trail_mult", 1.8, 0.8, 1.44}, {"atr_trail_mult", 1.8, 1.2, 2.16},
		{"time_stop_days", 10, 0.8, 8}, {"time_stop_days", 10, 1.2, 12},
		{"min_score", 54, 0.8, 43.2}, {"min_score", 54, 1.2, 64.8},
	}
	mkV0 := func(s spec) strategy.Config {
		ov := strategy.Config{}
		switch s.param {
		case "risk_per_trade_pct":
			ov.RiskPerTradePct = s.value
		case "atr_stop_mult":
			ov.ATRStopMult = s.value
		case "atr_trail_mult":
			ov.ATRTrailMult = s.value
		case "time_stop_days":
			ov.TimeStopDays = int(s.value + 0.5)
		case "min_score":
			ov.MinScore = s.value
		}
		return ov
	}
	v0 := Variants[0]
	v1 := Variants[1]
	rows := make([]NeighborhoodRow, 0, len(specs))
	for _, s := range specs {
		ov0 := mkV0(s)
		o0, err := RunVariant(ds, cfg, v0, 5, ov0, windows)
		if err != nil {
			continue
		}
		ov1 := mkV0(s)
		ov1.Experiment = v1.Experiment
		o1, err := RunVariant(ds, cfg, v1, 5, ov1, windows)
		if err != nil {
			continue
		}
		row := NeighborhoodRow{
			Param: s.param, BaseValue: s.base, Factor: s.factor, Value: s.value,
			V0OOSReturn: o0.Windows["oos"].TotalReturn, V1OOSReturn: o1.Windows["oos"].TotalReturn,
			V0OOSExcessHS300Ann: o0.Windows["oos"].ExcessHS300Ann, V1OOSExcessHS300Ann: o1.Windows["oos"].ExcessHS300Ann,
			DeltaExcessHS300Ann: o1.Windows["oos"].ExcessHS300Ann - o0.Windows["oos"].ExcessHS300Ann,
			DeltaExcessPoolAnn:  o1.Windows["oos"].ExcessPoolAnn - o0.Windows["oos"].ExcessPoolAnn,
			DeltaReturn:         o1.Windows["oos"].TotalReturn - o0.Windows["oos"].TotalReturn,
		}
		row.V1BeatsV0 = row.DeltaExcessHS300Ann > 0
		rows = append(rows, row)
	}
	return rows
}

func countNeighBeats(rows []NeighborhoodRow) int {
	n := 0
	for _, r := range rows {
		if r.V1BeatsV0 {
			n++
		}
	}
	return n
}

func exitCount(exits []ExitAgg, prefix string) int {
	for _, e := range exits {
		if e.Reason == prefix {
			return e.Count
		}
	}
	return 0
}

func dsrSummary(evals []VariantEval) string {
	var b strings.Builder
	for _, e := range evals {
		fmt.Fprintf(&b, "%s=%.3f ", e.ID, e.DeflatedSharpeOOS.DSR)
	}
	return b.String()
}

// saveRunArtifact 保存单次运行摘要与（锁箱阶段后）完整结果；prelockbox 阶段裁剪 lockbox 日期。
func saveRunArtifact(dir string, o *RunVariantOutput, stage string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	res := o.Result
	if stage != "lockbox" {
		trim := *res
		trim.EquityCurve = nil
		for _, p := range res.EquityCurve {
			if p.Date <= "2026-06-30" {
				trim.EquityCurve = append(trim.EquityCurve, p)
			}
		}
		trim.RoundTrips = nil
		for _, rt := range res.RoundTrips {
			if rt.ExitDate <= "2026-06-30" {
				trim.RoundTrips = append(trim.RoundTrips, rt)
			}
		}
		trim.TradingDays = len(trim.EquityCurve)
		if len(trim.EquityCurve) > 0 {
			trim.StartDate = trim.EquityCurve[0].Date
			trim.EndDate = trim.EquityCurve[len(trim.EquityCurve)-1].Date
		}
		res = &trim
	}
	art := struct {
		VariantID    string                    `json:"variant_id"`
		SlippageBps  float64                   `json:"slippage_bps"`
		Experiment   strategy.ExperimentConfig `json:"experiment"`
		Windows      map[string]WindowMetrics  `json:"windows"`
		RoundTripOOS string                    `json:"round_trips_oos_sha256"`
		RoundTripAll string                    `json:"round_trips_full_sha256"`
		Stage        string                    `json:"stage"`
		Result       *backtest.PortfolioResult `json:"result"`
	}{o.VariantID, o.SlippageBps, o.Experiment, o.Windows, o.RTOOSHash, o.RTFullHash, stage, res}
	b, err := json.MarshalIndent(art, "", " ")
	if err != nil {
		return err
	}
	name := fmt.Sprintf("%s_%.0fbp.json", o.VariantID, o.SlippageBps)
	return os.WriteFile(filepath.Join(dir, name), append(b, '\n'), 0o644)
}

// verifyFrozenOOS 校验重新计算的 dev/OOS 指标与冻结值逐项一致。
func verifyFrozenOOS(frozen, cur *E2Bundle, runSet map[string]*RunVariantOutput) error {
	if frozen.SnapshotID != cur.SnapshotID || frozen.ManifestSHA256 != cur.ManifestSHA256 {
		return fmt.Errorf("数据快照与冻结时不一致：%s/%s vs %s/%s", cur.SnapshotID, cur.ManifestSHA256[:12], frozen.SnapshotID, frozen.ManifestSHA256[:12])
	}
	fm := map[string]VariantEval{}
	for _, v := range frozen.Variants {
		fm[v.ID] = v
	}
	for _, v := range cur.Variants {
		f, ok := fm[v.ID]
		if !ok {
			return fmt.Errorf("冻结 OOS 缺少变体 %s", v.ID)
		}
		if !sameWindows(f.Dev, v.Dev) || !sameWindows(f.OOS, v.OOS) {
			return fmt.Errorf("变体 %s 的 dev/OOS 指标与冻结值不一致，拒绝打开 lockbox", v.ID)
		}
		if hash, ok := frozen.OOSRoundTrips[v.ID]; ok && hash != runSet[v.ID].RTOOSHash {
			return fmt.Errorf("变体 %s 的 OOS RoundTrips 哈希与冻结值不一致", v.ID)
		}
	}
	return nil
}

func sameWindows(a, b WindowMetrics) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func nowCST() string {
	return time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05 -0700")
}

// runDecomposition 解释 V0（新复权快照）与 G0（旧缓存）的差异。
func runDecomposition(cfg config.Config, snapshotDir, baseDir string) (Decomposition, error) {
	d := Decomposition{G0DocExpected: 0.1030} // docs/backtests/2026-12-16_swing_v1_baseline.json total_return=+10.30%
	runOne := func(label, dataset string, ds backtest.Dataset, dataStart, dataEnd string) (DecompRun, error) {
		v0 := Variants[0]
		out, err := RunVariant(ds, cfg, v0, 5, strategy.Config{}, []Window{{Name: "full", Start: "1900-01-01", End: "2100-01-01"}})
		if err != nil {
			return DecompRun{}, err
		}
		m := out.Windows["full"]
		return DecompRun{
			Label: label, Dataset: dataset, DataStart: dataStart, DataEnd: dataEnd,
			EffectiveStart: m.EffectiveStart, EffectiveEnd: m.EffectiveEnd, Warmup: 120,
			TotalReturn: m.TotalReturn, Annualized: m.Annualized, MaxDD: m.MaxDrawdown, Sharpe: m.Sharpe, Turnover: m.TurnoverPeriod,
			BenchmarkPool: m.BenchmarkPoolReturn, BenchmarkHS300: m.BenchmarkHS300Return,
			Trades: out.Result.TradeCount, ClosedTrades: m.ClosedTrades, Rejects: out.Result.RejectCount,
			RoundTripsSHA256: out.RTFullHash, EquityCurveSHA256: sha256JSON(out.Result.EquityCurve),
		}, nil
	}
	g0, err := LoadCacheDataset(G0CachePath)
	if err != nil {
		return d, fmt.Errorf("加载 G0 缓存: %w", err)
	}
	g0Start, g0End := "2024-06-24", "2026-12-10"
	d.G0Cache, err = runOne("G0 缓存（旧源前复权，基准 2026-12-10）", G0CachePath, g0, g0Start, g0End)
	if err != nil {
		return d, err
	}
	d.G0DocMatch = absf(d.G0Cache.TotalReturn-d.G0DocExpected) <= 0.0005
	// 归因窗口：adj full 与 raw full 均在 G0 数据窗口 2024-06-24..2026-12-10 切片上重跑
	dsAdj, _, err := LoadSnapshotDataset(snapshotDir)
	if err != nil {
		return d, fmt.Errorf("加载复权快照: %w", err)
	}
	dsAdjG0 := SliceDataset(dsAdj, "2024-06-24", "2026-12-10")
	d.AdjG0Window, err = runOne("复权快照（乘法总收益复权）截取 G0 窗口", "bars_qfq.json@2024-06-24..2026-12-10", dsAdjG0, "2024-06-24", "2026-12-10")
	if err != nil {
		return d, err
	}
	dsRaw, err := LoadCacheDataset(filepath.Join(snapshotDir, "bars_raw.json"))
	if err != nil {
		return d, fmt.Errorf("加载未复权缓存: %w", err)
	}
	dsRawG0 := SliceDataset(dsRaw, "2024-06-24", "2026-12-10")
	d.RawG0Window, err = runOne("未复权原始价截取 G0 窗口（仅示意，含除权跳空）", "bars_raw.json@2024-06-24..2026-12-10", dsRawG0, "2024-06-24", "2026-12-10")
	if err != nil {
		return d, err
	}
	d.AdjFull, err = runOne("复权快照全区间", "bars_qfq.json@2024-01-02..2026-12-15", dsAdj, "2024-01-02", "2026-12-15")
	if err != nil {
		return d, err
	}
	d.RawFull, err = runOne("未复权原始价全区间（仅示意，含除权跳空）", "bars_raw.json@2024-01-02..2026-12-15", dsRaw, "2024-01-02", "2026-12-15")
	if err != nil {
		return d, err
	}
	d.AdjustmentEffect = d.AdjG0Window.TotalReturn - d.G0Cache.TotalReturn
	d.WindowEffect = d.AdjFull.TotalReturn - d.AdjG0Window.TotalReturn
	d.RawVsAdjG0 = d.RawG0Window.TotalReturn - d.AdjG0Window.TotalReturn
	// 诊断：G0 缓存 vs 原始价日收益差（说明旧缓存并非简单总收益复权）
	diffDays := 0
	maxDiff := 0.0
	for _, code := range CorePool {
		g0b := g0.Bars[code]
		rawb := dsRaw.Bars[code]
		rawByDate := map[string]float64{}
		for _, b := range rawb {
			rawByDate[b.Date] = b.Close
		}
		prevG, prevR := 0.0, 0.0
		for _, b := range g0b {
			r := rawByDate[b.Date]
			if prevG > 0 && prevR > 0 && r > 0 {
				dr := math.Abs((b.Close/prevG - 1) - (r/prevR - 1))
				if dr > 0.0005 {
					diffDays++
				}
				if dr > maxDiff {
					maxDiff = dr
				}
			}
			prevG, prevR = b.Close, r
		}
	}
	d.G0VsRawDiffDays = diffDays
	d.G0VsRawDiffMaxPct = maxDiff * 100
	d.G0VsRawNote = "G0 缓存为旧数据源前复权（现金分红按减法扣减、送转按比例），其日收益与原始价日收益在大量交易日不一致（例如 sh600036 在 2024-06-24 cache=28.08/raw=34.07 且 2024-06-24..07-10 差值恒为 5.99≈未来现金分红之和 5.98；sz002594 2024-06-24 cache=80.60≈raw 249.94/3.04）；乘法总收益复权（本快照）才是可比口径。"
	return d, nil
}

func absf(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// evaluateVerdict 严格按预注册 falsification / decision_rule 判定（不做事后放宽）。
func evaluateVerdict(b *E2Bundle) Verdict {
	v := Verdict{}
	vm := map[string]VariantEval{}
	for _, e := range b.Variants {
		vm[e.ID] = e
	}
	v0, v1, ok0, ok1 := vm["V0"], vm["V1"], false, false
	_, ok0 = vm["V0"]
	v1, ok1 = vm["V1"]
	_ = v0
	_ = ok0
	if !ok1 {
		v.Recommendation = "数据不足，无法判定"
		return v
	}
	// G2 最低线（V1 OOS）
	var g2 []string
	g2Pass := true
	check := func(cond bool, msg string) {
		if !cond {
			g2Pass = false
			g2 = append(g2, msg)
		}
	}
	check(v1.OOS.ExcessHS300Ann >= 0.03, fmt.Sprintf("OOS 年化超额 vs sh000300 = %+.2fpp < +3.0pp", v1.OOS.ExcessHS300Ann*100))
	check(v1.OOS.MaxDrawdown <= 0.15, fmt.Sprintf("OOS MDD = %.2f%% > 15%%", v1.OOS.MaxDrawdown*100))
	check(v1.OOS.Sharpe >= 0.8, fmt.Sprintf("OOS Sharpe = %.2f < 0.8", v1.OOS.Sharpe))
	check(v1.OOS.TurnoverAnnualized <= 30, fmt.Sprintf("OOS 年化换手 = %.1fx > 30x", v1.OOS.TurnoverAnnualized))
	v.G2GateMet = g2Pass
	v.G2GateReasons = g2

	// H1 条件
	var h1 []string
	h1Pass := true
	hcheck := func(cond bool, msg string) {
		if !cond {
			h1Pass = false
			h1 = append(h1, msg)
		}
	}
	deltaExHS := v1.OOS.ExcessHS300Ann - vm["V0"].OOS.ExcessHS300Ann
	deltaExPool := v1.OOS.ExcessPoolAnn - vm["V0"].OOS.ExcessPoolAnn
	deltaRet := v1.OOS.TotalReturn - vm["V0"].OOS.TotalReturn
	hcheck(deltaExHS >= 0.02 && (deltaRet >= 0.02 || deltaExPool >= 0.02), fmt.Sprintf("相对 V0 改善不足：Δ年化超额HS300=%+.2fpp、Δ收益=%+.2fpp、Δ超额池=%+.2fpp（要求 HS300 超额增量≥+2pp，且收益或池超额至少一项≥+2pp）", deltaExHS*100, deltaRet*100, deltaExPool*100))
	hcheck(v1.OOS.MaxDrawdown-vm["V0"].OOS.MaxDrawdown <= 0.03, fmt.Sprintf("MDD 相对 V0 恶化 %.2fpp > 3.0pp", (v1.OOS.MaxDrawdown-vm["V0"].OOS.MaxDrawdown)*100))
	hcheck(v1.OOS.TurnoverAnnualized <= vm["V0"].OOS.TurnoverAnnualized*1.20, fmt.Sprintf("年化换手相对 V0 上升 %.1f%% > 20%%", (v1.OOS.TurnoverAnnualized/math.Max(vm["V0"].OOS.TurnoverAnnualized, 1e-9)-1)*100))
	hcheck(v1.DiffVsV0OOS.NWPOneSide < 0.05, fmt.Sprintf("族内 NW 单侧 p=%.3f >= 0.05", v1.DiffVsV0OOS.NWPOneSide))
	hcheck(b.Family.PassBH["V1"], fmt.Sprintf("BH-FDR q=%.3f >= 0.10", b.Family.QValuesBH["V1"]))
	hcheck(b.PBOOOS.PBO < 0.5, fmt.Sprintf("PBO=%.3f >= 0.5", b.PBOOOS.PBO))
	hcheck(v1.DeflatedSharpeOOS.DSR > 0.8, fmt.Sprintf("deflated Sharpe=%.3f <= 0.8", v1.DeflatedSharpeOOS.DSR))
	// 成本 10/20bp 下仍优于 V0
	costOK := true
	for _, c := range b.CostSensitivity {
		if c.VariantID == "V1" && c.SlippageBps > 5 && (c.DeltaVsV0ExcessHS <= 0 || c.DeltaVsV0Return <= 0) {
			costOK = false
		}
	}
	hcheck(costOK, "滑点 10/20bp 下 V1 相对 V0 年化超额增量 ≤0")
	nb := countNeighBeats(b.Neighborhood)
	hcheck(nb >= 7, fmt.Sprintf("参数邻域仅 %d/10 保持 V1 优于 V0（要求 ≥7/10）", nb))
	v.H1Supported = h1Pass
	v.H1Reasons = h1
	v.BestVariant = "V1"
	// 次要变体摘要
	for _, id := range []string{"V2", "V3", "V4", "V5"} {
		e, ok := vm[id]
		if !ok {
			continue
		}
		dEx := e.OOS.ExcessHS300Ann - vm["V0"].OOS.ExcessHS300Ann
		v.SecondarySummaries = append(v.SecondarySummaries, fmt.Sprintf("%s: OOS收益 %+.2f%%（V0 %+.2f%%），Δ年化超额HS300=%+.2fpp，NW p=%.3f，q=%.3f，PBO=%.3f，DSR=%.3f",
			id, e.OOS.TotalReturn*100, vm["V0"].OOS.TotalReturn*100, dEx*100, e.DiffVsV0OOS.NWPOneSide, b.Family.QValuesBH[id], b.PBOOOS.PBO, e.DeflatedSharpeOOS.DSR))
	}
	// 决定
	if v.H1Supported && v.G2GateMet {
		if b.Lockbox != nil && !b.Lockbox.V1ImprovesBoth {
			v.PromoteToShadow = false
			v.Recommendation = "OOS 通过但 lockbox 非盲确认中 V1 未优于 V0（方向不支持）→ 不进入影子/G3，归档并另立新预注册"
		} else {
			v.PromoteToShadow = true
			v.Recommendation = "V1 满足预注册全部条件（含 G2 最低线）→ 仅建议进入 G3 影子/纸面候选；不修改线上、不部署，需 Lead/评审批准"
		}
	} else if v.H1Supported && !v.G2GateMet {
		v.Recommendation = "H1 相对 V0 改善但未达 G2 最低线 → 归档/不晋级（不进入影子）"
	} else {
		v.Recommendation = "H1 未通过预注册证伪条件 → 如实归档，不改线上、不晋级"
	}
	if b.Lockbox == nil {
		v.Recommendation += "（lockbox 尚未打开，最终结论待非盲确认）"
	}
	return v
}

// EvaluateVerdict 导出给 CLI 重渲染使用（不改变判定规则）。
func EvaluateVerdict(b *E2Bundle) Verdict { return evaluateVerdict(b) }
