package research

import (
	"math"
	"sort"
)

const EulerGamma = 0.5772156649015329

func meanStd(v []float64) (float64, float64) {
	if len(v) == 0 {
		return 0, 0
	}
	m := 0.0
	for _, x := range v {
		m += x
	}
	m /= float64(len(v))
	if len(v) < 2 {
		return m, 0
	}
	ss := 0.0
	for _, x := range v {
		ss += (x - m) * (x - m)
	}
	return m, math.Sqrt(ss / float64(len(v)-1))
}

func normalCDF(x float64) float64 { return 0.5 * math.Erfc(-x/math.Sqrt2) }
func normalInv(p float64) float64 {
	if p <= 0 {
		return math.Inf(-1)
	}
	if p >= 1 {
		return math.Inf(1)
	}
	return math.Sqrt2 * math.Erfinv(2*p-1)
}

// QuadraticSum 返回 []float64 的平方和。
func sumSq(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x * x
	}
	return s
}

// NeweyWestT 对序列做单样本单侧 HAC t 检验（H0: mean<=0，H1: mean>0）。
// lag 为 Newey-West 截断滞后（预注册 lag=5），权重 Bartlett (1-j/(lag+1))。
func NeweyWestT(x []float64, lag int) (mean, t, pOneSide, se float64) {
	n := len(x)
	if n < 2 {
		return 0, 0, 1, 0
	}
	if lag < 0 {
		lag = 0
	}
	if lag > n-1 {
		lag = n - 1
	}
	mean, _ = meanStd(x)
	dev := make([]float64, n)
	for i, v := range x {
		dev[i] = v - mean
	}
	gamma0 := sumSq(dev) / float64(n)
	varLRV := gamma0
	for j := 1; j <= lag; j++ {
		g := 0.0
		for i := j; i < n; i++ {
			g += dev[i] * dev[i-j]
		}
		g /= float64(n)
		w := 1 - float64(j)/float64(lag+1)
		varLRV += 2 * w * g
	}
	if varLRV <= 0 {
		return mean, 0, 1, 0
	}
	se = math.Sqrt(varLRV / float64(n))
	t = mean / se
	pOneSide = 1 - normalCDF(t)
	return mean, t, pOneSide, se
}

// BlockBootstrapCI 对序列做循环块自助（circular block bootstrap），返回统计量点估计与
// 双侧 (1-alpha) 置信区间。stat 默认可用 MeanStat / CompoundAnnualizedStat。
func BlockBootstrapCI(x []float64, block, reps int, seed int64, alpha float64, stat func([]float64) float64) (point, lo, hi float64) {
	n := len(x)
	if n == 0 {
		return 0, 0, 0
	}
	if block < 1 {
		block = 1
	}
	if block > n {
		block = n
	}
	if reps <= 0 {
		reps = 2000
	}
	if alpha <= 0 || alpha >= 1 {
		alpha = 0.10
	}
	point = stat(x)
	rng := newLCG(seed)
	samples := make([]float64, 0, reps)
	buf := make([]float64, n)
	for r := 0; r < reps; r++ {
		pos := 0
		for pos < n {
			start := int(rng.next() % int64(n))
			for k := 0; k < block && pos < n; k++ {
				buf[pos] = x[(start+k)%n]
				pos++
			}
		}
		samples = append(samples, stat(buf))
	}
	sort.Float64s(samples)
	loIdx := int(math.Floor(float64(reps)*alpha/2 + 0.5))
	hiIdx := int(math.Ceil(float64(reps)*(1-alpha/2) - 0.5))
	if loIdx < 0 {
		loIdx = 0
	}
	if hiIdx >= reps {
		hiIdx = reps - 1
	}
	return point, samples[loIdx], samples[hiIdx]
}

// MeanStat 返回样本均值（用于日超额序列；×252 即年化算术超额）。
func MeanStat(x []float64) float64 {
	if len(x) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range x {
		s += v
	}
	return s / float64(len(x))
}

// CompoundStat 返回区间累计收益。
func CompoundStat(x []float64) float64 {
	eq := 1.0
	for _, v := range x {
		eq *= 1 + v
	}
	return eq - 1
}

// LCG 为可复现的伪随机数（避免依赖全局 rand 状态）。
type lcg struct{ state uint64 }

func newLCG(seed int64) *lcg {
	s := uint64(seed)
	if s == 0 {
		s = 0x9E3779B97F4A7C15
	}
	return &lcg{state: s}
}

func (l *lcg) next() int64 {
	l.state = l.state*6364136223846793005 + 1442695040888963407
	return int64(l.state >> 33)
}

// BHFDR 返回 Benjamini-Hochberg FDR 校正后的 q 值（按输入 key 返回）。
func BHFDR(p map[string]float64) map[string]float64 {
	type kv struct {
		k string
		p float64
	}
	items := make([]kv, 0, len(p))
	for k, v := range p {
		items = append(items, kv{k, v})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].p != items[j].p {
			return items[i].p < items[j].p
		}
		return items[i].k < items[j].k
	})
	m := len(items)
	q := make(map[string]float64, m)
	minQ := 1.0
	for i := m - 1; i >= 0; i-- {
		val := items[i].p * float64(m) / float64(i+1)
		if val < minQ {
			minQ = val
		}
		if minQ > 1 {
			minQ = 1
		}
		q[items[i].k] = minQ
	}
	return q
}

// PBOReport 为 CSCV 过拟合概率诊断。
type PBOReport struct {
	Method          string             `json:"method"`
	S               int                `json:"s_blocks"`
	Combinations    int                `json:"combinations"`
	Strategies      []string           `json:"strategies"`
	PBO             float64            `json:"pbo"`
	ISBestCounts    map[string]int     `json:"is_best_counts"`
	MedianOOSRankIS map[string]float64 `json:"median_oos_rank_of_oos_best"` // 诊断：各策略作为 IS 最优时的 OOS 中位排名
	Note            string             `json:"note"`
}

// ComputePBO 实现 CSCV（Bailey et al. 2017）：把 T 天收益切成 S 个连续块，枚举 S/2 块作 IS、
// 其余作 OOS；每次取 IS Sharpe 最高策略，看其 OOS 排名（1=最好）。PBO = OOS 排名位于
// 中位数以下（相对排名 < 0.5）的比例。策略数 N<2 或 S 过小返回 PBO=1 并注明。
func ComputePBO(rets map[string][]float64, S int) PBOReport {
	names := make([]string, 0, len(rets))
	for k := range rets {
		names = append(names, k)
	}
	sort.Strings(names)
	rep := PBOReport{Method: "CSCV (combinatorial symmetric cross-validation)", S: S, Strategies: names, ISBestCounts: map[string]int{}, MedianOOSRankIS: map[string]float64{}}
	nStrat := len(names)
	if nStrat < 2 {
		rep.PBO = 1
		rep.Note = "策略数 <2，无法计算 CSCV"
		return rep
	}
	T := len(rets[names[0]])
	for _, nm := range names {
		if len(rets[nm]) != T {
			rep.PBO = 1
			rep.Note = "策略收益序列长度不一致，无法计算 CSCV"
			return rep
		}
	}
	if S < 4 || S%2 != 0 {
		S = 12
	}
	if T < S {
		rep.PBO = 1
		rep.Note = "T < S，无法计算 CSCV"
		return rep
	}
	rep.S = S
	blockLen := T / S
	// 组合枚举：从 S 块中选 S/2 块作为 IS。
	half := S / 2
	var combos [][]int
	var gen func(start int, cur []int)
	gen = func(start int, cur []int) {
		if len(cur) == half {
			c := append([]int(nil), cur...)
			combos = append(combos, c)
			return
		}
		for i := start; i <= S-(half-len(cur)); i++ {
			gen(i+1, append(cur, i))
		}
	}
	gen(0, nil)

	sharpe := func(x []float64) float64 {
		m, sd := meanStd(x)
		if sd <= 0 {
			return 0
		}
		return m / sd
	}
	ranksByStrat := make(map[string][]float64, nStrat)
	below := 0
	for _, isBlocks := range combos {
		inIS := make([]bool, S)
		for _, b := range isBlocks {
			inIS[b] = true
		}
		isRets := make(map[string][]float64, nStrat)
		oosRets := make(map[string][]float64, nStrat)
		for _, nm := range names {
			var a, b []float64
			for blk := 0; blk < S; blk++ {
				seg := rets[nm][blk*blockLen : (blk+1)*blockLen]
				if inIS[blk] {
					a = append(a, seg...)
				} else {
					b = append(b, seg...)
				}
			}
			isRets[nm] = a
			oosRets[nm] = b
		}
		isBest := names[0]
		bestSR := math.Inf(-1)
		for _, nm := range names {
			if sr := sharpe(isRets[nm]); sr > bestSR {
				bestSR = sr
				isBest = nm
			}
		}
		// OOS 排名（1=最高 Sharpe）。
		type srPair struct {
			nm string
			sr float64
		}
		pairs := make([]srPair, 0, nStrat)
		for _, nm := range names {
			pairs = append(pairs, srPair{nm, sharpe(oosRets[nm])})
		}
		sort.Slice(pairs, func(i, j int) bool {
			if pairs[i].sr != pairs[j].sr {
				return pairs[i].sr > pairs[j].sr
			}
			return pairs[i].nm < pairs[j].nm
		})
		rank := 0
		for i, p := range pairs {
			if p.nm == isBest {
				rank = i + 1
				break
			}
		}
		// OOS 排名 1=最好；相对排名 >0.5 表示落在中位数以下（差于一半策略）。
		rel := float64(rank) / float64(nStrat+1)
		ranksByStrat[isBest] = append(ranksByStrat[isBest], rel)
		rep.ISBestCounts[isBest]++
		if rel > 0.5 {
			below++
		}
	}
	rep.Combinations = len(combos)
	rep.PBO = float64(below) / float64(len(combos))
	for _, nm := range names {
		if rs := ranksByStrat[nm]; len(rs) > 0 {
			sort.Float64s(rs)
			rep.MedianOOSRankIS[nm] = rs[len(rs)/2] * float64(nStrat+1)
		}
	}
	rep.Note = "IS=选出 S/2 块，OOS=其余 S/2 块；OOS 排名 1=最好，相对排名 >0.5（差于中位数）记为过拟合计数；PBO 越低越好，≥0.5 视为过拟合风险高"
	return rep
}

// DSRReport 为 deflated Sharpe（Bailey & López de Prado）结果。
type DSRReport struct {
	Trials           int     `json:"trials"`
	Observations     int     `json:"observations"`
	SharpeDaily      float64 `json:"sharpe_daily"`
	SharpeAnnualized float64 `json:"sharpe_annualized"`
	ExpectedMaxSR    float64 `json:"expected_max_sr_daily"` // SR0
	DSR              float64 `json:"dsr"`
	Skewness         float64 `json:"skewness"`
	Kurtosis         float64 `json:"kurtosis"`
	Note             string  `json:"note"`
}

// DeflatedSharpe 计算单个策略在 N 次试验下的 deflated Sharpe。
// trialSRs 为同族各策略 OOS 日 Sharpe（用于估计跨试验 SR 方差）；N=len(trialSRs)（若 <2 则 SR0=0）。
func DeflatedSharpe(daily []float64, trialSRs []float64) DSRReport {
	rep := DSRReport{Observations: len(daily)}
	n := len(daily)
	if n < 3 {
		rep.Note = "样本不足"
		rep.DSR = 0
		return rep
	}
	m, sd := meanStd(daily)
	if sd <= 0 {
		rep.Note = "收益无波动"
		return rep
	}
	sr := m / sd
	// 偏度/峰度（总体矩）
	skew, kurt := 0.0, 0.0
	for _, x := range daily {
		z := (x - m) / sd
		skew += z * z * z
		kurt += z * z * z * z
	}
	skew /= float64(n)
	kurt /= float64(n)
	trials := len(trialSRs)
	if trials < 1 {
		trials = 1
	}
	// 跨试验日 SR 方差（样本方差）
	varSR := 0.0
	if trials > 1 {
		tm, _ := meanStd(trialSRs)
		ss := 0.0
		for _, s := range trialSRs {
			ss += (s - tm) * (s - tm)
		}
		varSR = ss / float64(trials-1)
	}
	// SR0 = sqrt(varSR) * ((1-γ)Φ^-1(1-1/N) + γ Φ^-1(1-1/(N e)))
	sr0 := 0.0
	if trials > 1 && math.Sqrt(varSR) != 0 {
		fn := float64(trials)
		term := (1-EulerGamma)*normalInv(1-1/fn) + EulerGamma*normalInv(1-1/(fn*math.E))
		sr0 = math.Sqrt(varSR) * term
	}
	denom := 1 - skew*sr + (kurt-1)/4*sr*sr
	z := 0.0
	if denom > 1e-12 {
		z = (sr - sr0) * math.Sqrt(float64(n-1)) / math.Sqrt(denom)
	}
	rep.Trials = trials
	rep.SharpeDaily = sr
	rep.SharpeAnnualized = sr * math.Sqrt(252)
	rep.ExpectedMaxSR = sr0
	rep.DSR = normalCDF(z)
	rep.Skewness = skew
	rep.Kurtosis = kurt
	rep.Note = "SR0 由同族策略日 Sharpe 方差与 N=试验数估计；DSR>0.8 视为通过（预注册阈值）"
	return rep
}
