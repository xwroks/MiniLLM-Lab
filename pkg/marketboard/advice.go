package marketboard

import (
	"fmt"
	"math"
	"strings"
)

// Advice 是基于当前快照、分档资金流与四类规则评分生成的研究结论。
// 它只用于游戏内研究，不构成投资建议。
type Advice struct {
	Level      string   `json:"level"` // blocked / avoid / watch / cautious / positive / strong
	Label      string   `json:"label"` // 回避 / 观望 / 谨慎关注 / 可关注 / 重点关注 / 仅研究
	Tone       string   `json:"tone"`  // danger / warn / neutral / good
	Headline   string   `json:"headline"`
	Summary    string   `json:"summary"`
	Reasons    []string `json:"reasons"`
	Action     string   `json:"action"`
	Disclaimer string   `json:"disclaimer"`
}

const adviceDisclaimer = "基于当前行情快照、分档资金流与规则评分生成，仅供研究参考，不构成投资建议。"

// BuildAdvice 汇总个股行情、资金、估值、风险标签与规则评分，给出明确的操作倾向。
func BuildAdvice(detail StockDetail) *Advice {
	s := detail.Stock
	if s.Code == "" {
		return nil
	}
	if s.IsHalt || s.Price <= 0 {
		return &Advice{
			Level: "blocked", Label: "不可交易", Tone: "warn",
			Headline:   "停牌或无有效报价，暂不能参与",
			Summary:    "当前没有可成交价格，技术指标与分档资金流的参考意义有限。",
			Reasons:    []string{"停牌或无有效报价", "无法形成正常成交与资金流"},
			Action:     "复牌并出现有效报价后再重新评估，当前仅观察。",
			Disclaimer: adviceDisclaimer,
		}
	}
	mainRatio, hasFlow := effectiveMainRatio(detail)
	rating := adviceRating(detail, mainRatio)
	level, label, tone, headline, summary, action := adviceLevel(rating, s)
	reasons := adviceReasons(detail, mainRatio, hasFlow)
	advice := &Advice{
		Level: level, Label: label, Tone: tone,
		Headline: headline, Summary: summary, Reasons: reasons, Action: action,
		Disclaimer: adviceDisclaimer,
	}
	if !detail.Tradeable {
		advice.Summary += " 当前账户无该板块交易资格，以下结论仅可作研究参考。"
		advice.Action = "当前仅可查看（无交易资格）；" + advice.Action
	}
	return advice
}

// effectiveMainRatio 优先采用补抓后的分档资金流，其次使用快照自带的主力净占比。
func effectiveMainRatio(detail StockDetail) (float64, bool) {
	if detail.Flow != nil && (detail.Flow.Amount > 0 || detail.Flow.MainRatio != 0) {
		return detail.Flow.MainRatio, true
	}
	if detail.Stock.MainInflowRatio != 0 {
		return detail.Stock.MainInflowRatio, true
	}
	return 0, false
}

func adviceRating(detail StockDetail, mainRatio float64) float64 {
	s := detail.Stock
	rating := 50.0
	rating += (s.ConfidenceScore - 50) * 0.35
	rating += (s.LongScore - 50) * 0.35
	rating += (50 - s.RiskScore) * 0.30
	rating += math.Max(-10, math.Min(10, mainRatio)) * 0.8
	switch {
	case s.PE <= 0:
		rating -= 8
	case s.PE > 300:
		rating -= 10
	case s.PE > 150:
		rating -= 7
	case s.PE <= 30:
		rating += 5
	}
	if s.Pct <= -7 || s.LimitDown {
		rating -= 6
	}
	if s.Pct60 >= 80 {
		rating -= 5
	}
	if s.Turnover >= 20 {
		rating -= 4
	}
	if s.SpeculationScore >= 70 && s.LongScore < 45 {
		rating -= 4
	}
	if n := len(s.RiskTags); n > 0 {
		rating -= math.Min(8, float64(n)*2)
	}
	if s.Amount > 0 && s.Amount < 3e7 {
		rating -= 4
	}
	if s.IsST {
		rating -= 20
	}
	return rating
}

func adviceLevel(rating float64, s Stock) (level, label, tone, headline, summary, action string) {
	switch {
	case s.IsST || s.RiskScore >= 75 || rating < 28:
		return "avoid", "回避", "danger",
			"建议回避：风险与资金信号偏空",
			"综合风险、资金、估值与评分，当前下行或风险信号占优，暂不具备参与价值。",
			"暂不买入；已有持仓优先控制回撤，反弹无量时考虑减仓。"
	case rating < 44:
		return "watch", "观望", "warn",
			"建议观望：方向未明，暂不追入",
			"多空信号相互抵消，尚未形成明确方向，贸然参与容易被动。",
			"暂不追高；等待主力资金转正、价格站稳后再判断。"
	case rating < 58:
		return "cautious", "谨慎关注", "neutral",
			"谨慎关注：有局部亮点，但风险未完全解除",
			"存在结构性亮点，但资金与风险条件未完全配合，只适合跟踪观察。",
			"仅适合小仓位跟踪；跌破近期低点或资金转为净流出时退出。"
	case rating < 72:
		return "positive", "可关注", "good",
			"可以关注：资金与评分出现配合",
			"资金、趋势与长期评分出现同向改善，可纳入关注池等待买点。",
			"分批观察；回踩支撑且资金维持净流入时再考虑参与。"
	default:
		return "strong", "重点关注", "good",
			"重点关注：多项指标形成共振",
			"多项指标同向共振，具备较高跟踪价值，但仍需等待合适买点并控制仓位。",
			"可列入优先跟踪；等待明确买点，单笔风险不超过既定上限。"
	}
}

func adviceReasons(detail StockDetail, mainRatio float64, hasFlow bool) []string {
	s := detail.Stock
	out := make([]string, 0, 6)
	if !hasFlow {
		out = append(out, "分档资金流暂不可用，资金面按快照口径判断")
	} else if mainRatio >= 3 {
		out = append(out, fmt.Sprintf("主力资金净流入 %.2f%%，资金面偏强", mainRatio))
	} else if mainRatio > 0 {
		out = append(out, fmt.Sprintf("主力资金小幅净流入 %.2f%%", mainRatio))
	} else if mainRatio <= -5 {
		out = append(out, fmt.Sprintf("主力资金净流出 %.2f%%，资金面偏弱", -mainRatio))
	} else if mainRatio < 0 {
		out = append(out, fmt.Sprintf("主力资金小幅净流出 %.2f%%", -mainRatio))
	} else {
		out = append(out, "主力资金净额接近平衡")
	}
	switch {
	case s.PE <= 0:
		out = append(out, "市盈率为负，当前盈利质量或估值口径需谨慎")
	case s.PE > 300:
		out = append(out, fmt.Sprintf("市盈率 %.0f 倍，估值处于极端高位", s.PE))
	case s.PE > 150:
		out = append(out, fmt.Sprintf("市盈率 %.0f 倍，估值显著偏高", s.PE))
	case s.PE <= 30:
		out = append(out, fmt.Sprintf("市盈率 %.1f 倍，估值相对不高", s.PE))
	}
	switch {
	case s.LimitDown:
		out = append(out, "当前触及跌停，短线承接明显不足")
	case s.LimitUp:
		out = append(out, "当前涨停，追高需防次日分化")
	case s.Pct <= -5:
		out = append(out, fmt.Sprintf("今日下跌 %.2f%%，短线走势偏弱", s.Pct))
	case s.Pct >= 5:
		out = append(out, fmt.Sprintf("今日上涨 %.2f%%，短线偏强", s.Pct))
	}
	if s.Pct60 >= 80 {
		out = append(out, fmt.Sprintf("60日累计上涨 %.1f%%，存在获利回吐压力", s.Pct60))
	} else if s.Pct60 <= -30 {
		out = append(out, fmt.Sprintf("60日累计下跌 %.1f%%，趋势尚未修复", -s.Pct60))
	} else if s.Pct60 != 0 {
		out = append(out, fmt.Sprintf("60日 %+.1f%%，年初至今 %+.1f%%", s.Pct60, s.YTD))
	}
	if s.Turnover >= 20 {
		out = append(out, fmt.Sprintf("换手率 %.1f%%，交易过热、波动风险高", s.Turnover))
	} else if s.Turnover > 0 {
		out = append(out, fmt.Sprintf("换手率 %.1f%%，振幅 %.1f%%", s.Turnover, s.Amplitude))
	}
	if s.SpeculationScore >= 60 {
		out = append(out, fmt.Sprintf("短线投机评分 %d，波动与追高风险偏高", int(s.SpeculationScore)))
	}
	if len(s.RiskTags) > 0 {
		out = append(out, "风险标签："+strings.Join(s.RiskTags, "、"))
	}
	if len(out) < 5 {
		out = append(out, fmt.Sprintf("规则评分：危险度 %d / 资金信心 %d / 长期持有 %d", int(s.RiskScore), int(s.ConfidenceScore), int(s.LongScore)))
	}
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}
