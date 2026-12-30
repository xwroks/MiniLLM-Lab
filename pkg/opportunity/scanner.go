// Package opportunity 把全市场行情快照压缩成「可研究、可交易」的 AI 机会池。
// 扫描只做量化初筛，不写死任何股票池；LLM 深析在 API 层叠加。
package opportunity

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/marketboard"
)

const (
	CategoryCore   = "core"
	CategoryGrowth = "growth"
	CategoryWatch  = "watch"

	DefaultCandidates = 200
	DefaultPicks      = 50
)

// Item 是单只机会股。score 为最终排序分，quant_score 保留量化原始分。
type Item struct {
	Code   string `json:"code"`
	Code6  string `json:"code6"`
	Name   string `json:"name"`
	Board  string `json:"board"`
	Market string `json:"market"`

	Industry        string  `json:"industry"`
	Price           float64 `json:"price"`
	Pct             float64 `json:"pct"`
	Change          float64 `json:"change"`
	Amount          float64 `json:"amount"`
	Turnover        float64 `json:"turnover"`
	PE              float64 `json:"pe"`
	PB              float64 `json:"pb"`
	VolumeRatio     float64 `json:"volume_ratio"`
	Pct60           float64 `json:"pct60"`
	MainInflowRatio float64 `json:"main_inflow_ratio"`
	// Flow 是分档资金流，数据源不支持时为 nil。
	Flow *marketboard.FundFlow `json:"fund_flow,omitempty"`

	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	PrevClose float64 `json:"prev_close"`

	Score      float64 `json:"score"`
	QuantScore float64 `json:"quant_score"`
	DeepScore  float64 `json:"deep_score,omitempty"`
	DeepSetup  string  `json:"deep_setup,omitempty"`
	AIScore    float64 `json:"ai_score,omitempty"`
	Confidence float64 `json:"confidence"`
	Risk       float64 `json:"risk"`

	ExpectedLow  float64  `json:"expected_low"`
	ExpectedHigh float64  `json:"expected_high"`
	Horizon      string   `json:"horizon"`
	Category     string   `json:"category"`
	Action       string   `json:"action"`
	Thesis       string   `json:"thesis"`
	Risks        string   `json:"risks"`
	Tags         []string `json:"tags,omitempty"`
	Source       string   `json:"source"` // quant / llm

	// 内部排序分：核心/成长/观察三个池各自排名，不参与 JSON 输出。
	growthScore float64
	watchScore  float64
}

// Result 是一次机会扫描结果。Candidates 是量化候选，Picks 是交易页展示的优选。
type Result struct {
	AsOf        string `json:"as_of"`
	GeneratedAt string `json:"generated_at"`
	Source      string `json:"source"`
	Universe    int    `json:"universe"`
	Eligible    int    `json:"eligible"`
	Analysis    string `json:"analysis"` // quant / llm
	LLMError    string `json:"llm_error,omitempty"`
	Candidates  []Item `json:"candidates"`
	Picks       []Item `json:"picks"`
}

// Scan 从全市场快照中扫描机会。scope 为 nil 时视为全市场（管理员/研究视角）。
// 候选只包含当前账号有资格交易的板块与股票，且排除 ST、新股、停牌、涨跌停。
func Scan(snap *marketboard.Snapshot, scope *eligibility.Scope, candidateLimit int) Result {
	if candidateLimit <= 0 || candidateLimit > 300 {
		candidateLimit = DefaultCandidates
	}
	res := Result{
		Source:     "market",
		Analysis:   "quant",
		Candidates: []Item{},
		Picks:      []Item{},
	}
	if snap == nil {
		return res
	}
	res.AsOf = snap.AsOf.Format(time.RFC3339)
	res.Source = snap.Source
	res.Universe = len(snap.Stocks)
	res.GeneratedAt = time.Now().Format(time.RFC3339)

	scored := make([]Item, 0, len(snap.Stocks))
	for i := range snap.Stocks {
		s := &snap.Stocks[i]
		if !candidate(s, scope) {
			continue
		}
		res.Eligible++
		item := buildItem(s)
		scored = append(scored, item)
	}
	if len(scored) == 0 {
		return res
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if math.Abs(scored[i].Score-scored[j].Score) > 0.0001 {
			return scored[i].Score > scored[j].Score
		}
		return scored[i].Amount > scored[j].Amount
	})

	// 三个池按各自因子排序，避免「全市场扫描」退化成一张银行/低估值榜：
	// 核心池看质量与低风险，成长池看动量与弹性，观察池看高风险/高投机。
	corePool := make([]Item, 0, 64)
	growthPool := make([]Item, 0, 128)
	watchPool := make([]Item, 0, 128)
	for _, it := range scored {
		switch {
		case coreCondition(it):
			it.Category = CategoryCore
			applyCategory(&it)
			corePool = append(corePool, it)
		case growthCondition(it):
			it.Category = CategoryGrowth
			applyCategory(&it)
			growthPool = append(growthPool, it)
		default:
			it.Category = CategoryWatch
			applyCategory(&it)
			watchPool = append(watchPool, it)
		}
	}
	sort.SliceStable(corePool, func(i, j int) bool {
		if math.Abs(corePool[i].Score-corePool[j].Score) > 0.0001 {
			return corePool[i].Score > corePool[j].Score
		}
		return corePool[i].Amount > corePool[j].Amount
	})
	sort.SliceStable(growthPool, func(i, j int) bool {
		if math.Abs(growthPool[i].growthScore-growthPool[j].growthScore) > 0.0001 {
			return growthPool[i].growthScore > growthPool[j].growthScore
		}
		return growthPool[i].Score > growthPool[j].Score
	})
	sort.SliceStable(watchPool, func(i, j int) bool {
		if math.Abs(watchPool[i].watchScore-watchPool[j].watchScore) > 0.0001 {
			return watchPool[i].watchScore > watchPool[j].watchScore
		}
		return watchPool[i].Risk > watchPool[j].Risk
	})

	// 候选配额：核心 30%、成长/趋势 50%、观察 20%，给强势趋势股足够曝光。
	wantCore := int(math.Ceil(float64(candidateLimit) * 0.30))
	wantGrowth := int(math.Ceil(float64(candidateLimit) * 0.50))
	wantWatch := candidateLimit - wantCore - wantGrowth
	seen := make(map[string]bool, candidateLimit)
	list := make([]Item, 0, candidateLimit)
	take := func(pool []Item, n int) {
		for i := 0; i < len(pool) && n > 0 && len(list) < candidateLimit; i++ {
			if seen[pool[i].Code] {
				continue
			}
			seen[pool[i].Code] = true
			list = append(list, pool[i])
			n--
		}
	}
	take(corePool, wantCore)
	take(growthPool, wantGrowth)
	take(watchPool, wantWatch)
	if len(list) < candidateLimit {
		take(corePool, candidateLimit)
		take(growthPool, candidateLimit)
		take(watchPool, candidateLimit)
	}
	sort.SliceStable(list, func(i, j int) bool {
		if math.Abs(list[i].Score-list[j].Score) > 0.0001 {
			return list[i].Score > list[j].Score
		}
		return list[i].Amount > list[j].Amount
	})
	res.Candidates = list

	// 今日优选：15 核心 + 25 成长/趋势 + 10 观察，保证风格分散且不漏强势股。
	picks := make([]Item, 0, DefaultPicks)
	pickSeen := make(map[string]bool, DefaultPicks)
	takePick := func(pool []Item, n int) {
		for i := 0; i < len(pool) && n > 0 && len(picks) < DefaultPicks; i++ {
			if pickSeen[pool[i].Code] {
				continue
			}
			pickSeen[pool[i].Code] = true
			picks = append(picks, pool[i])
			n--
		}
	}
	takePick(corePool, 15)
	takePick(growthPool, 25)
	takePick(watchPool, 10)
	if len(picks) < DefaultPicks {
		takePick(corePool, DefaultPicks)
		takePick(growthPool, DefaultPicks)
		takePick(watchPool, DefaultPicks)
	}
	res.Picks = picks
	return res
}

func coreCondition(it Item) bool {
	return it.Risk < 40 && it.Score >= 65 && it.Pct < 6 && it.Pct60 < 55 && it.PE > 0
}

func growthCondition(it Item) bool {
	// 趋势/成长池不再用 PE>0 或 Pct<8 一刀切排除强势股与亏损成长股；
	// 涨跌停等不可交易状态已在 candidate 硬过滤中处理。
	return it.Risk < 85 && it.Score >= 40 && it.Pct > -6 && it.Pct < 9.8
}

// candidate 负责硬过滤：资格、风险、可交易性和最低流动性。
func candidate(s *marketboard.Stock, scope *eligibility.Scope) bool {
	return candidateWithAmountFloor(s, scope, 5e7)
}

// candidateWithAmountFloor 用指定成交额门槛做基础可交易性过滤；成交额门槛 <=0 表示忽略
// 当前累计成交额（盘前/开盘初期快照尚未累计当日成交额时使用）。
func candidateWithAmountFloor(s *marketboard.Stock, scope *eligibility.Scope, minAmount float64) bool {
	if s == nil || s.Code == "" || s.Name == "" || s.Price <= 0 {
		return false
	}
	if s.IsST || s.IsNew || s.IsHalt || s.LimitUp || s.LimitDown {
		return false
	}
	// 极低成交额无法承载正常仓位；极小流通盘更容易被资金操纵。
	if minAmount > 0 && s.Amount < minAmount {
		return false
	}
	if s.FloatCap > 0 && s.FloatCap < 5e8 {
		return false
	}
	if scope != nil && !scope.AllowsStock(s.Code, s.Name) {
		return false
	}
	return true
}

func buildItem(s *marketboard.Stock) Item {
	score := compositeScore(s)
	low, high := expectedRange(score, s.RiskScore)
	mom := momentumScore(s)
	liq := liquidityScore(s.Amount)
	// 成长池以趋势动量为主，估值只保留小权重，避免强势股因 PE/60 日涨幅被压低。
	growth := mom*0.55 + score*0.15 + liq*0.10 + clamp(100-s.RiskScore, 0, 100)*0.10 + clamp(s.Turnover*4, 0, 100)*0.10
	watch := clamp(s.RiskScore, 0, 100)*0.50 + clamp(s.SpeculationScore, 0, 100)*0.30 + clamp(100-score, 0, 100)*0.20
	it := Item{
		Code: s.Code, Code6: s.Code6, Name: s.Name, Board: s.Board, Market: s.Market,
		Industry: s.Industry, Price: s.Price, Pct: s.Pct, Change: s.Change,
		Amount: s.Amount, Turnover: s.Turnover, PE: s.PE, PB: s.PB,
		VolumeRatio: s.VolumeRatio, Pct60: s.Pct60, MainInflowRatio: s.MainInflowRatio,
		Flow: s.Flow,
		Open: s.Open, High: s.High, Low: s.Low, PrevClose: s.PrevClose,
		Score: round1(score), QuantScore: round1(score), AIScore: 0,
		Confidence: round1(s.ConfidenceScore), Risk: round1(s.RiskScore),
		ExpectedLow: low, ExpectedHigh: high,
		Horizon: "1–2 个交易日",
		Source:  "quant",
		Thesis:  thesis(s),
		Risks:   risks(s),
		Tags:    tags(s),
	}
	it.growthScore = round1(growth)
	it.watchScore = round1(watch)
	return it
}

func compositeScore(s *marketboard.Stock) float64 {
	conf := clamp(s.ConfidenceScore, 0, 100)
	long := clamp(s.LongScore, 0, 100)
	liq := liquidityScore(s.Amount)
	val := valuationScore(s.PE, s.PB)
	mom := momentumScore(s)
	risk := clamp(s.RiskScore, 0, 100)

	// 多因子加权：提高趋势动量与资金的权重，降低估值与大盘股偏好；
	// 这样 60 日强势、放量、资金流入的股票能获得更高质量评分。
	score := conf*0.18 + long*0.12 + liq*0.12 + val*0.08 + mom*0.38 + (100-risk)*0.12
	// 高投机分不直接加分，避免排行榜被短线情绪绑架。
	if s.SpeculationScore >= 80 {
		score -= 3
	}
	return clamp(score, 0, 100)
}

func liquidityScore(amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	// 5000 万成交额约 40 分，10 亿约 86 分，百亿封顶。
	return clamp(40+20*math.Log10(amount/5e7), 0, 100)
}

func valuationScore(pe, pb float64) float64 {
	peScore := 15.0
	switch {
	case pe > 0 && pe <= 20:
		peScore = 95
	case pe > 20 && pe <= 35:
		peScore = 82
	case pe > 35 && pe <= 55:
		peScore = 62
	case pe > 55 && pe <= 90:
		peScore = 38
	case pe > 90 && pe <= 150:
		peScore = 20
	case pe > 150:
		peScore = 8
	}
	pbScore := 40.0
	switch {
	case pb > 0 && pb <= 2:
		pbScore = 95
	case pb > 2 && pb <= 3.5:
		pbScore = 82
	case pb > 3.5 && pb <= 6:
		pbScore = 60
	case pb > 6 && pb <= 10:
		pbScore = 35
	case pb > 10:
		pbScore = 15
	}
	return clamp((peScore+pbScore)/2, 0, 100)
}

func momentumScore(s *marketboard.Stock) float64 {
	trend := 45.0
	switch {
	case s.Pct60 >= -20 && s.Pct60 < 0:
		trend = 45
	case s.Pct60 >= 0 && s.Pct60 <= 20:
		trend = 68
	case s.Pct60 > 20 && s.Pct60 <= 50:
		trend = 86
	case s.Pct60 > 50 && s.Pct60 <= 100:
		trend = 92
	case s.Pct60 > 100:
		trend = 76
	}
	day := 65.0
	switch {
	case s.Pct < -4:
		day = 35
	case s.Pct >= -4 && s.Pct < -1:
		day = 52
	case s.Pct >= -1 && s.Pct <= 4:
		day = 76
	case s.Pct > 4 && s.Pct <= 7:
		day = 84
	case s.Pct > 7:
		day = 76
	}
	volume := 50.0
	switch {
	case s.VolumeRatio >= 1.2 && s.VolumeRatio <= 2.5:
		volume = 82
	case s.VolumeRatio > 2.5 && s.VolumeRatio <= 4:
		volume = 62
	case s.VolumeRatio > 4:
		volume = 40
	case s.VolumeRatio < 0.8:
		volume = 35
	}
	inflow := 45.0
	switch {
	case s.MainInflowRatio >= 5:
		inflow = 92
	case s.MainInflowRatio >= 2:
		inflow = 80
	case s.MainInflowRatio > 0:
		inflow = 68
	case s.MainInflowRatio <= -5:
		inflow = 18
	case s.MainInflowRatio < 0:
		inflow = 38
	}
	return trend*0.45 + day*0.20 + volume*0.15 + inflow*0.20
}

func expectedRange(score, risk float64) (float64, float64) {
	// 短线口径：以未来 1–2 个交易日获利为主的可研究区间。
	edge := clamp((score-55)/45, 0, 1)
	base := 1.0 + edge*4.5
	low := base - risk/32
	high := base + 1.8 + (100-risk)/50
	if low < 0.3 {
		low = 0.3
	}
	if high < low+1 {
		high = low + 1
	}
	return round1(low), round1(high)
}

func thesis(s *marketboard.Stock) string {
	drivers := make([]string, 0, 4)
	if s.MainInflowRatio >= 3 {
		drivers = append(drivers, "主力资金净流入")
	} else if s.MainInflowRatio > 0 {
		drivers = append(drivers, "资金面偏正")
	}
	if s.PE > 0 && s.PE <= 35 {
		drivers = append(drivers, "估值不高")
	}
	if s.PB > 0 && s.PB <= 3 {
		drivers = append(drivers, "市净率低位")
	}
	if s.Pct60 >= 0 && s.Pct60 <= 40 {
		drivers = append(drivers, "中期趋势健康")
	}
	if s.Pct60 > 40 {
		drivers = append(drivers, "强势趋势")
	}
	if s.Pct >= 0 && s.Pct <= 5 {
		drivers = append(drivers, "当日温和走强")
	}
	if s.VolumeRatio >= 1.2 && s.VolumeRatio <= 3 {
		drivers = append(drivers, "量能温和放大")
	}
	if s.FloatCap >= 1e10 {
		drivers = append(drivers, "流动性充足")
	}
	if len(drivers) == 0 {
		return "综合评分靠前，等待明确催化"
	}
	return strings.Join(drivers, "、")
}

func risks(s *marketboard.Stock) string {
	parts := append([]string(nil), s.RiskTags...)
	if s.Pct60 > 50 {
		parts = append(parts, "60日涨幅偏大")
	}
	if s.Turnover > 15 {
		parts = append(parts, "换手偏高")
	}
	if s.PE > 80 {
		parts = append(parts, "估值偏高")
	}
	if len(parts) == 0 {
		return "市场波动风险"
	}
	return strings.Join(parts, "、")
}

func tags(s *marketboard.Stock) []string {
	out := make([]string, 0, 4)
	seen := map[string]bool{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] || len(out) >= 4 {
			return
		}
		seen[v] = true
		out = append(out, v)
	}
	add(s.Board)
	add(s.Industry)
	for _, c := range s.Concepts {
		add(c)
	}
	return out
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// NormalizeCode 把 LLM 返回的 600519 / SH600519 统一成快照代码格式。
func NormalizeCode(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	c = strings.ReplaceAll(c, ".", "")
	if strings.HasPrefix(c, "sh") || strings.HasPrefix(c, "sz") || strings.HasPrefix(c, "bj") {
		return c
	}
	if len(c) != 6 {
		// 允许 sh.600519 之类的写法已在上一步去掉点；其余长度不合法。
		return c
	}
	switch c[0] {
	case '6':
		return "sh" + c
	case '0', '3':
		return "sz" + c
	case '4', '8', '9':
		return "bj" + c
	default:
		return c
	}
}

// FormatItemLine 给 LLM 提示词用的紧凑候选行。
func FormatItemLine(it Item) string {
	return fmt.Sprintf("%s %s｜%s｜价%.2f 涨%.2f%%｜评分%.1f 信心%.1f 风险%.1f｜60日%.1f%%｜PE%.1f PB%.1f｜换手%.1f%% 额%.2f亿｜主力%.1f%%｜%s",
		it.Code, it.Name, it.Board, it.Price, it.Pct, it.Score, it.Confidence, it.Risk,
		it.Pct60, it.PE, it.PB, it.Turnover, it.Amount/1e8, it.MainInflowRatio, it.Industry)
}
