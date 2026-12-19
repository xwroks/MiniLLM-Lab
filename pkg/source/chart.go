package source

import (
	"aiguling/pkg/model"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// K 线周期。minute 为当日分时，day/week/month 为前复权 K 线。
const (
	PeriodMinute = "minute"
	PeriodDay    = "day"
	PeriodWeek   = "week"
	PeriodMonth  = "month"
)

// ChartSource 是可选的行情图表能力。行情源可以只实现实时报价（Source），
// 也可以额外实现本接口，供网关按实测延迟动态选择。
type ChartSource interface {
	FetchChart(code, period string, count int) ([]model.Bar, error)
}

// ChartPriority 用于区分复权口径质量：0 为前复权主源，数值越大越靠后。
// 主源之间按实测延迟动态竞争；主源全部失败后才使用低优先级备源。
type ChartPriority interface {
	ChartPriority() int
}

func NormalizePeriod(period string) string {
	switch strings.ToLower(strings.TrimSpace(period)) {
	case "", "min", "minute", "intraday", "分时":
		return PeriodMinute
	case "day", "d", "daily", "日k", "日K":
		return PeriodDay
	case "week", "w", "weekly", "周k", "周K":
		return PeriodWeek
	case "month", "m", "monthly", "月k", "月K":
		return PeriodMonth
	default:
		return PeriodMinute
	}
}

func DefaultCount(period string) int {
	switch NormalizePeriod(period) {
	case PeriodDay:
		return 160
	case PeriodWeek:
		return 120
	case PeriodMonth:
		return 60
	default:
		return 0 // 分时返回当日全部点
	}
}

func aggregateBars(bars []model.Bar, period string, count int) ([]model.Bar, error) {
	period = NormalizePeriod(period)
	if period == PeriodDay || period == PeriodMinute {
		return tailBars(bars, count), nil
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("empty bars")
	}

	type group struct {
		key string
		bar model.Bar
	}
	groups := make([]group, 0, len(bars)/5)
	index := map[string]int{}
	for _, b := range bars {
		t, err := parseBarTime(b.Date)
		if err != nil {
			continue
		}
		key := ""
		if period == PeriodWeek {
			y, w := t.ISOWeek()
			key = fmt.Sprintf("%04d-W%02d", y, w)
		} else {
			key = t.Format("2006-01")
		}
		if i, ok := index[key]; ok {
			g := &groups[i]
			if b.High > g.bar.High {
				g.bar.High = b.High
			}
			if b.Low > 0 && (g.bar.Low == 0 || b.Low < g.bar.Low) {
				g.bar.Low = b.Low
			}
			g.bar.Close = b.Close
			g.bar.Volume += b.Volume
			g.bar.Date = b.Date
			continue
		}
		index[key] = len(groups)
		groups = append(groups, group{key: key, bar: b})
	}
	out := make([]model.Bar, 0, len(groups))
	for _, g := range groups {
		if g.bar.Close > 0 {
			out = append(out, g.bar)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty %s bars", period)
	}
	return tailBars(out, count), nil
}

// minuteTradeDate 把行情源返回的各种日期写法统一为 YYYY-MM-DD。
func minuteTradeDate(raw string) string {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "/", "-"))
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		return s[:10]
	}
	if len(s) == 8 {
		return s[:4] + "-" + s[4:6] + "-" + s[6:8]
	}
	return ""
}

func tailBars(bars []model.Bar, count int) []model.Bar {
	if count > 0 && len(bars) > count {
		return bars[len(bars)-count:]
	}
	return bars
}

func parseBarTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"20060102",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("bad date %q", s)
}

func roundTo(v float64, digits int) float64 {
	if digits < 0 {
		return v
	}
	p := 1.0
	for i := 0; i < digits; i++ {
		p *= 10
	}
	return float64(int64(v*p+0.5)) / p
}

func atof(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(strings.Trim(s, `"`)), 64)
	return v
}

func atoi64(s string) int64 {
	v, _ := strconv.ParseInt(strings.TrimSpace(strings.Trim(s, `"`)), 10, 64)
	return v
}

// normalizeBars 保证时间升序，并去掉无效收盘价。
func normalizeBars(bars []model.Bar) []model.Bar {
	out := bars[:0]
	for _, b := range bars {
		if b.Close > 0 && strings.TrimSpace(b.Date) != "" {
			out = append(out, b)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ti, ei := parseBarTime(out[i].Date)
		tj, ej := parseBarTime(out[j].Date)
		if ei == nil && ej == nil {
			return ti.Before(tj)
		}
		return out[i].Date < out[j].Date
	})
	return out
}
