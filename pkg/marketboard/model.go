// Package marketboard 提供 A 股全市场行情快照、榜单、板块与规则评分。
// 数据只用于游戏内研究，不构成投资建议。
package marketboard

import (
	"time"

	"aiguling/pkg/eligibility"
)

const (
	SourceID   = "eastmoney-market"
	SourceName = "东方财富全市场"
)

// FundFlow 是东方财富口径的分档资金净流向。
// 金额单位为元；*Ratio 为对应档位净额占成交额的百分比；主力 = 超大单 + 大单，散户通常看小单。
type FundFlow struct {
	Main       float64 `json:"main"`
	Super      float64 `json:"super"`
	Big        float64 `json:"big"`
	Mid        float64 `json:"mid"`
	Small      float64 `json:"small"`
	MainRatio  float64 `json:"main_ratio"`
	SuperRatio float64 `json:"super_ratio"`
	BigRatio   float64 `json:"big_ratio"`
	MidRatio   float64 `json:"mid_ratio"`
	SmallRatio float64 `json:"small_ratio"`
	// Amount 是全市场口径的成交额参考基数，个股为空。
	Amount float64 `json:"amount,omitempty"`
	// Coverage 是参与汇总的个股数量，个股为空。
	Coverage int `json:"coverage,omitempty"`
	// Scope 标注口径：空为个股/全市场逐票汇总，非空表示降级口径（如沪深大盘指数）。
	Scope string `json:"scope,omitempty"`
}

// SetRatios 按成交额重算各档占比，成交额缺失时保留零值。
func (f *FundFlow) SetRatios() {
	if f == nil || f.Amount <= 0 {
		return
	}
	unit := f.Amount / 100
	f.MainRatio = f.Main / unit
	f.SuperRatio = f.Super / unit
	f.BigRatio = f.Big / unit
	f.MidRatio = f.Mid / unit
	f.SmallRatio = f.Small / unit
}

// Add 累加另一只个股的资金流，用于全市场汇总。
func (f *FundFlow) Add(o *FundFlow) {
	if f == nil || o == nil {
		return
	}
	f.Main += o.Main
	f.Super += o.Super
	f.Big += o.Big
	f.Mid += o.Mid
	f.Small += o.Small
	f.Coverage++
}

// Stock 是全市场一只股票的标准化快照。
type Stock struct {
	Code   string `json:"code"`
	Code6  string `json:"code6"`
	Name   string `json:"name"`
	Market string `json:"market"`
	Board  string `json:"board"`

	Price       float64 `json:"price"`
	Pct         float64 `json:"pct"`
	Change      float64 `json:"change"`
	Volume      int64   `json:"volume"`
	Amount      float64 `json:"amount"`
	Amplitude   float64 `json:"amplitude"`
	Turnover    float64 `json:"turnover"`
	PE          float64 `json:"pe"`
	PB          float64 `json:"pb"`
	VolumeRatio float64 `json:"volume_ratio"`
	Speed       float64 `json:"speed"`

	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Open      float64 `json:"open"`
	PrevClose float64 `json:"prev_close"`

	TotalCap float64 `json:"total_cap"`
	FloatCap float64 `json:"float_cap"`
	Pct60    float64 `json:"pct60"`
	YTD      float64 `json:"ytd"`
	ListDate int     `json:"list_date"`

	MainInflow      float64 `json:"main_inflow"`
	MainInflowRatio float64 `json:"main_inflow_ratio"`

	// Flow 是分档资金流向；数据源不提供（如新浪兜底、北交所缺失）时为 nil，前端应显示 -- 而不是 0。
	Flow *FundFlow `json:"fund_flow,omitempty"`

	Industry string   `json:"industry"`
	Region   string   `json:"region"`
	Concepts []string `json:"concepts"`

	IsST   bool `json:"is_st"`
	IsNew  bool `json:"is_new"`
	IsHalt bool `json:"is_halt"`

	LimitPct  float64 `json:"limit_pct"`
	LimitUp   bool    `json:"limit_up"`
	LimitDown bool    `json:"limit_down"`
	Broken    bool    `json:"broken"`

	HeatScore        float64 `json:"heat_score"`
	RiskScore        float64 `json:"risk_score"`
	ConfidenceScore  float64 `json:"confidence_score"`
	SpeculationScore float64 `json:"speculation_score"`
	LongScore        float64 `json:"long_score"`

	// RiskTags 用于榜单和检查器展示，不参与排序。
	RiskTags []string `json:"risk_tags,omitempty"`
}

// Sector 是行业或概念板块快照。
type Sector struct {
	Kind       string  `json:"kind"`
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Pct        float64 `json:"pct"`
	Amount     float64 `json:"amount"`
	MainInflow float64 `json:"main_inflow"`
	Count      int     `json:"count"`
	Up         int     `json:"up"`
	Down       int     `json:"down"`

	Leader       string  `json:"leader"`
	LeaderCode   string  `json:"leader_code"`
	LeaderPct    float64 `json:"leader_pct"`
	SecondLeader string  `json:"second_leader,omitempty"`
	SecondCode   string  `json:"second_code,omitempty"`
}

// Breadth 是涨跌家数、涨跌停与炸板统计。
type Breadth struct {
	Up        int     `json:"up"`
	Down      int     `json:"down"`
	Flat      int     `json:"flat"`
	LimitUp   int     `json:"limit_up"`
	LimitDown int     `json:"limit_down"`
	Broken    int     `json:"broken"`
	Ratio     float64 `json:"ratio"`
	SealRate  float64 `json:"seal_rate"`
	MedianPct float64 `json:"median_pct"`
}

// Liquidity 是两市成交额与量能对比。
type Liquidity struct {
	Amount     float64 `json:"amount"`
	PrevAmount float64 `json:"prev_amount"`
	Ratio      float64 `json:"ratio"`
}

// Temperature 是 0–100 的市场情绪温度。
type Temperature struct {
	Score int    `json:"score"`
	Label string `json:"label"`
}

// IndexQuote 是宽基指数快照。
type IndexQuote struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Price  float64 `json:"price"`
	Pct    float64 `json:"pct"`
	Change float64 `json:"change"`
	Amount float64 `json:"amount"`
}

// Overview 是行情驾驶舱总纲。
type Overview struct {
	AsOf         string       `json:"as_of"`
	SnapshotID   string       `json:"snapshot_id"`
	Source       string       `json:"source"`
	SourceHealth string       `json:"source_health"`
	LatencyMS    int          `json:"latency_ms"`
	Session      string       `json:"session"`
	FreshnessSec int          `json:"freshness_sec"`
	RulesVersion string       `json:"rules_version"`
	Universe     int          `json:"universe"`
	Expected     int          `json:"expected_universe"`
	Completeness float64      `json:"completeness"`
	Cached       bool         `json:"cached"`
	Stale        bool         `json:"stale"`
	Indexes      []IndexQuote `json:"indexes"`
	Breadth      Breadth      `json:"breadth"`
	Liquidity    Liquidity    `json:"liquidity"`
	Temperature  Temperature  `json:"temperature"`
	// Flow 是全市场分档资金净流向汇总；数据源不支持时为 nil。
	Flow *FundFlow `json:"fund_flow,omitempty"`
}

// MarketStatus 是管理端使用的全市场快照状态，读取缓存，不触发抓取。
type MarketStatus struct {
	Source       string  `json:"source"`
	SnapshotID   string  `json:"snapshot_id"`
	Universe     int     `json:"universe"`
	Expected     int     `json:"expected_universe"`
	Completeness float64 `json:"completeness"`
	AsOf         string  `json:"as_of"`
	Session      string  `json:"session"`
	FreshnessSec int     `json:"freshness_sec"`
	LatencyMS    int     `json:"latency_ms"`
	RulesVersion string  `json:"rules_version"`
	Stale        bool    `json:"stale"`
	Health       string  `json:"health"`
}

// RankFilter 是榜单/全市场查询条件。
type RankFilter struct {
	Tab        string
	Board      string
	Query      string
	Industry   string
	Concept    string
	SectorCode string
	Codes      []string
	Sort       string
	Order      string
	Page       int
	Size       int
	ExST       bool
	ExNew      bool
	ExHalt     bool
	Scope      *eligibility.Scope
}

// RankRow 在 Stock 上增加当前榜单排名；Eligible 表示当前账号是否具备该标的交易资格。
type RankRow struct {
	Rank     int  `json:"rank"`
	Eligible bool `json:"eligible"`
	Stock
}

// RankResult 是榜单接口响应。
type RankResult struct {
	Tab          string    `json:"tab"`
	AsOf         string    `json:"as_of"`
	Source       string    `json:"source"`
	Total        int       `json:"total"`
	Page         int       `json:"page"`
	Size         int       `json:"size"`
	Cached       bool      `json:"cached"`
	Stale        bool      `json:"stale"`
	Unrestricted bool      `json:"unrestricted,omitempty"`
	Rows         []RankRow `json:"rows"`
}

// ScoreDetail 是单只股票某一类评分的拆解。
type ScoreDetail struct {
	Score   float64  `json:"score"`
	Reasons []string `json:"reasons"`
}

// RadarItem 是策略雷达中的一只股票。
type RadarItem struct {
	Rank    int      `json:"rank"`
	Score   float64  `json:"score"`
	Reasons []string `json:"reasons"`
	Stock
}

// StockDetail 是个股检查器响应。
type StockDetail struct {
	Stock
	ScoreDetails map[string]ScoreDetail `json:"score_details"`
	Tradeable    bool                   `json:"tradeable"`
	Watchlisted  bool                   `json:"watchlisted,omitempty"`
	// Advice 是对当前快照、资金流与评分的综合研判，仅供研究参考。
	Advice *Advice `json:"advice,omitempty"`
}

// ProbeResult 是数据源健康检查结果。
type ProbeResult struct {
	OK         bool   `json:"ok"`
	Health     string `json:"health"`
	StatusCode int    `json:"status_code"`
	LatencyMS  int    `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
	ProbedURL  string `json:"probed_url,omitempty"`
	CheckedAt  string `json:"checked_at"`
}

// Snapshot 是一次全市场抓取后的内存快照。
type Snapshot struct {
	Stocks    []Stock
	ByCode    map[string]*Stock
	AsOf      time.Time
	Source    string
	Universe  int
	Expected  int
	LatencyMS int
	Breadth   Breadth
	Liquidity Liquidity
	Flow      FundFlow
	// FlowCoverage 是有分档资金数据的个股数量；为 0 表示本次快照整体不支持资金流。
	FlowCoverage int
	Stale        bool
	Error        string
}

// MarketDaily 是每天落库的市场统计，用于昨日对比与情绪曲线。
type MarketDaily struct {
	Date        string
	Up          int
	Down        int
	Flat        int
	LimitUp     int
	LimitDown   int
	Broken      int
	Amount      float64
	Temperature int
}
