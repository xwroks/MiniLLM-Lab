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

// RankRow 在 Stock 上增加当前榜单排名。
type RankRow struct {
	Rank int `json:"rank"`
	Stock
}

// RankResult 是榜单接口响应。
type RankResult struct {
	Tab    string    `json:"tab"`
	AsOf   string    `json:"as_of"`
	Source string    `json:"source"`
	Total  int       `json:"total"`
	Page   int       `json:"page"`
	Size   int       `json:"size"`
	Cached bool      `json:"cached"`
	Stale  bool      `json:"stale"`
	Rows   []RankRow `json:"rows"`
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
	Stale     bool
	Error     string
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
