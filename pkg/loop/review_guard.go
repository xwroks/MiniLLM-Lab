package loop

import (
	"fmt"
	"log"
	"math"
	"sort"
	"strings"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

// P0-05：LLM 复核输出一致性护栏。
//
// 背景：2026-12-16 09:47 现场 ai_traces.id=375 中，sz000858（五粮液）的复核输出为
// `action=sell, confidence=0.0, thesis="不列入本轮决策：草案“持有”……暂不提前退出"`，
// portfolio_note 也称 decisions 仅含新泉股份提前退出；但 mergeStrategyReview 只按
// action 叠加，系统仍整仓卖出（decision_logs.id=536 executed=1、trades.id=42）。
// 本文件提供纯函数校验，由 mergeStrategyReview 调用：
//   - sell：拒绝低/零置信度、文字明确“不退出/维持持有”的自相矛盾决定；
//   - buy：文字明确“不建议买入/否决/回避”等与批准矛盾时转为 hold（否决该笔买入）；
//   - hold：文字明确“建议卖出/应退出/清仓”时保持 hold 否决买入、不擅自新增卖出，仅记录日志。
// 硬止损等策略卖单、LLM 不得新增草案外买入、LLM 只能退出已持仓且未被策略卖出的代码等
// 既有语义保持不变（见 mergeStrategyReview）。

// minLLMSellConfidence 是 LLM 复核“提前退出（sell）”决定的最低置信度。
//
// 阈值依据（只读分析现场快照 reports/rule_evaluation/db_snapshot/aiguling_snapshot.db，
// 脚本 reports/sprint0/llm/analyze_confidence.py，结果 reports/sprint0/llm/confidence_stats.txt）：
//   - ai_traces.raw_json 可还原 31 条 action=sell 复核决定；除事故样本 sz000858
//     （confidence=0.0，thesis 却写“暂不提前退出”）外，30 条正常提前退出全部落在
//     [0.56, 0.78]，中位数 0.68；同批 buy 58 条最低 0.45、hold 31 条最低 0.35。
//   - 取 0.5：低于正常 sell 样本下界 0.56（留 0.06 余量，不误杀任何现场正常样本），
//     可拦住 0 置信度与 0.1 级低置信度卖出；confidence<=0 另行明确拒绝。
//   - 阈值暂不配置化（config 不在 P0-05 写入范围），后续可上提为 LLM 配置项。
const minLLMSellConfidence = 0.5

// maxLLMExtraExitsPerRound 是单轮 LLM 复核最多额外整仓卖出的持仓数（P0-04b-B6，用户已确认默认）。
//
// 背景：2026-12-16 09:32 单轮 LLM 复核实际执行 3 只提前退出（decision_logs.id=532-534），
// 09:47 再执行 2 只（id=535-536，其中 sz000858 为 P0-05 拦截的矛盾样本）；两轮叠加使用户
// 持仓从 7 只降至 2 只，跌破 min_positions=5 软目标。用户确认默认：允许 LLM 提前退出，但
// 单轮最多降 2 只；5 只为软目标、需在理由中披露；策略自身卖单/硬止损不受此上限限制且不计入。
// 上限只统计“已持仓且未被策略卖出”的有效额外退出；未持仓/策略已卖/重复代码不占额度。
const maxLLMExtraExitsPerRound = 2

// LLM 复核主动加仓/减仓护栏：只在已持仓且草案未给出买卖时生效，置信度不足或文字矛盾直接拒绝。
const (
	minLLMAddConfidence    = 0.65
	minLLMReduceConfidence = 0.50
	maxLLMAddsPerRound     = 1
	maxLLMReducesPerRound  = 2
)

var addContradictionPhrases = []string{
	"不建议加仓", "不加仓", "暂不加仓", "不建议增持", "不增持", "不加码", "不追加",
	"不宜加仓", "不应加仓", "不加仓买入", "暂不增仓", "不增仓",
}

var reduceContradictionPhrases = []string{
	"不建议减仓", "不减仓", "暂不减仓", "不建议减持", "不减持", "暂不减持",
	"无需减仓", "无需减持", "不降低仓位", "不降仓",
}

func containsAnyPhrase(text string, phrases []string) string {
	for _, p := range phrases {
		if p != "" && strings.Contains(text, p) {
			return p
		}
	}
	return ""
}

// roundDownLot 按 100 股整手向下取整；不足 100 返回 0。
func roundDownLot(sh int) int {
	if sh < 100 {
		return 0
	}
	return (sh / 100) * 100
}

// reviewThesisText 返回决策的 thesis 文字：Reason（=thesis）与 LLMReason 的 thesis 段。
// decisionsFromJSON 把 LLMReason 拼成 "thesis | 风险:... | 失效:..."；buy/hold 判定只取
// thesis 部分（风险/失效里常见“卖出将放弃潜在题材弹性”“若…则…”等条件句，不参与判定）。
// Reason 为空时退回完整 LLMReason，兼容只填 LLMReason 的调用方/测试。
func reviewThesisText(d model.Decision) string {
	parts := make([]string, 0, 2)
	if s := strings.TrimSpace(d.Reason); s != "" {
		parts = append(parts, s)
	}
	llm := strings.TrimSpace(d.LLMReason)
	if llm != "" {
		if len(parts) > 0 {
			if i := strings.Index(llm, " | 风险:"); i >= 0 {
				llm = strings.TrimSpace(llm[:i])
			}
		}
		if llm != "" && (len(parts) == 0 || parts[0] != llm) {
			parts = append(parts, llm)
		}
	}
	return strings.Join(parts, "\n")
}

// reviewSellText 返回 sell 判定使用的完整文字：Reason + 完整 LLMReason（含风险/失效）。
// 现场 30 条正常 sell 的完整文本均未命中拒绝规则（见 confidence_stats.txt）。
func reviewSellText(d model.Decision) string {
	reason := strings.TrimSpace(d.Reason)
	llm := strings.TrimSpace(d.LLMReason)
	switch {
	case llm == "":
		return reason
	case reason == "":
		return llm
	case strings.HasPrefix(llm, reason):
		// 生产路径 LLMReason 以 thesis（即 Reason）开头，直接使用完整 LLMReason。
		return llm
	default:
		return reason + "\n" + llm
	}
}

// sellNoExitPhrases：sell 决定中一旦出现即与“卖出”直接矛盾的明确“不退出/不卖出”短语。
// 这些短语在现场 30 条正常 sell 的 thesis 中均未出现；不包含裸“持有”“退出”等
// 正常 sell 也会使用的词（如“草案列为持有，但提前退出”“建议提前退出”）。
var sellNoExitPhrases = []string{
	"不列入本轮决策", "不列入决策", "不列入本次决策", "不纳入本轮决策", "不纳入决策",
	"暂不提前退出", "不提前退出", "暂不退出", "暂不离场", "不提前离场",
	"不建议退出", "不建议卖出", "不建议减仓", "不建议减持",
	"不建议清仓", "不清仓", "暂不清仓",
	"不卖出", "暂不卖出", "不提前卖出", "不应卖出", "不宜卖出", "不要卖出", "不能卖出", "不可卖出",
	"不打算卖出", "不准备卖出", "不考虑卖出", "不会卖出",
	"不打算退出", "不准备退出", "不考虑退出", "不会退出", "不计划退出", "无退出计划", "没有退出计划",
	"无需退出", "无需卖出", "无须退出", "无须卖出",
	"不减持", "不减仓", "暂不操作",
}

// sellHoldIntentPhrases：表示“继续持有/维持持有”的语义。单独出现与 action=sell 矛盾，
// 但正常 sell 文本也会写“不宜继续持有”“兑现胜率高于继续持有”“草案维持持有，但建议
// 提前退出”等，因此只有当文本不含任何退出意图（sellExitIntentPhrases）时才拒绝。
var sellHoldIntentPhrases = []string{
	"维持持有", "维持现有持仓", "维持现有仓位", "维持仓位", "保持持有", "保持仓位",
	"保持现有持仓", "保持现有仓位", "维持当前仓位", "保持当前仓位", "保持持仓",
	"继续持有", "继续持仓", "继续持有为主", "继续持有观望", "继续持有观察",
	"继续持有等待", "持有为主", "持有不动", "持有等待", "不退出",
}

// sellExitIntentPhrases：正常提前退出/看空表述，用来避免误杀含“继续持有”的正常 sell。
var sellExitIntentPhrases = []string{
	"提前退出", "建议退出", "应退出", "决定退出", "确认退出", "继续退出", "退出计划", "执行退出", "退出纪律",
	"清仓", "卖出", "减持", "减仓", "离场", "回笼现金", "兑现", "落袋", "降低仓位", "降仓", "平仓", "先离场",
	// 否定“继续持有”的表述本身支持退出。
	"不宜继续持有", "不宜持有", "不建议继续持有", "不应继续持有", "不再继续持有", "不继续持有",
	"放弃继续持有", "避免继续持有", "不宜维持持有", "不建议维持持有", "不宜继续持仓",
	// 比较/条件句：说明继续持有并非被推荐。
	"高于继续持有", "优于继续持有", "低于继续持有", "性价比低于", "风险大于继续持有",
	"继续持有风险", "继续持有则", "继续持有将", "继续持有会", "继续持有面临", "继续持有或",
	"不退出将", "不退出则", "不退出或", "不退出面临", "不退出可能", "不退出会",
}

// buyDirectContradictionPhrases：action=buy 时与“批准买入”直接矛盾的文字。
var buyDirectContradictionPhrases = []string{
	"不建议买入", "不建议买", "不建议介入", "不建议参与",
	"不应买入", "不应买", "不宜买入", "不宜买", "不买入", "暂不买入", "不买", "暂不买",
	"不要买", "不能买", "不可买",
	"不批准", "不予批准", "未批准", "不同意买入", "不通过", "未通过", "驳回",
}

// buyContextContradictionTokens：否决/回避/放弃及其搭配统一走上下文判定，需排除
// “不因涨幅否决”“未否决该买入”“不放弃买入机会”“回避追高”等正常买入理由。
var buyContextContradictionTokens = []string{"否决", "回避", "放弃"}

// buyContextExemptFollowing：裸词后紧跟这些词时表示“不追高”，与批准买入不矛盾。
var buyContextExemptFollowing = []string{"追高", "追涨", "追买"}

// holdExitPhrases：action=hold 时文字却明确建议卖出/退出的短语（仅记录日志，不新增卖出）。
var holdExitPhrases = []string{
	"建议卖出", "应卖出", "应当卖出", "立即卖出", "尽快卖出", "全部卖出", "全仓卖出",
	"清仓卖出", "清仓离场", "清仓处理", "清仓了结",
	"建议清仓", "应清仓", "应当清仓",
	"建议退出", "应退出", "应当退出", "立即退出", "尽快退出", "决定退出", "确认退出",
	"建议减持", "应减持", "应当减持", "建议减仓", "应减仓", "应当减仓",
}

// 否定语境标记：用于区分“不因涨幅否决”“未否决”“暂不清仓”等否定用法。
var negationMarkers = []string{
	"不因", "不应当因", "不应因", "不能因", "不可因", "不因此", "不以",
	"不得因", "不得仅因", "不能仅因", "不可仅因", "不应仅因", "不要因", "不要仅因",
	"不予", "未予", "没有", "并非", "不是", "不构成", "不算",
	"无需", "无须", "不必", "不考虑", "未提出", "未作出", "不作",
	"不建议",
}

const clausePunct = "，。；,;！!？?、\n"

// negatedBefore 判断 text[byteIdx:] 处的词是否处于同一分句内的否定语境。
func negatedBefore(text string, byteIdx int) bool {
	if byteIdx <= 0 || byteIdx > len(text) {
		return false
	}
	prefix := []rune(text[:byteIdx])
	// 取同一分句内、至多 14 个 rune 的窗口。
	start := len(prefix) - 14
	if start < 0 {
		start = 0
	}
	for i := len(prefix) - 1; i >= start; i-- {
		if strings.ContainsRune(clausePunct, prefix[i]) {
			start = i + 1
			break
		}
	}
	window := string(prefix[start:])
	if window == "" {
		return false
	}
	// 紧邻否定字（如“不否决”“未否决”“暂不清仓”）。
	if strings.ContainsRune("不未无别勿免非", []rune(window)[len([]rune(window))-1]) {
		return true
	}
	for _, m := range negationMarkers {
		if strings.Contains(window, m) {
			return true
		}
	}
	return false
}

// contextualContradiction 查找裸词 token 的非否定、非豁免出现。
func contextualContradiction(text, token string, exemptFollowing []string) bool {
	for off := 0; off <= len(text); {
		i := strings.Index(text[off:], token)
		if i < 0 {
			return false
		}
		pos := off + i
		if !negatedBefore(text, pos) {
			after := text[pos+len(token):]
			exempt := false
			for _, f := range exemptFollowing {
				if strings.HasPrefix(after, f) {
					exempt = true
					break
				}
			}
			if !exempt {
				return true
			}
		}
		off = pos + len(token)
	}
	return false
}

func firstHit(text string, phrases []string) string {
	for _, p := range phrases {
		if strings.Contains(text, p) {
			return p
		}
	}
	return ""
}

func hasAny(text string, phrases []string) bool {
	return firstHit(text, phrases) != ""
}

// firstAffirmativeHit 与 firstHit 类似，但跳过处于否定语境中的命中
// （如 hold 文本“不建议卖出”不应被“建议卖出”误判为自相矛盾）。
func firstAffirmativeHit(text string, phrases []string) string {
	for _, p := range phrases {
		for off := 0; off <= len(text); {
			i := strings.Index(text[off:], p)
			if i < 0 {
				break
			}
			pos := off + i
			if !negatedBefore(text, pos) {
				return p
			}
			off = pos + len(p)
		}
	}
	return ""
}

// aiExitEvidenceTokens 是 P1 收紧后 AI 提前退出必须命中的可追溯重大负面证据或明确技术破位词。
// 仅凭“bear/熊市/量比低/缩量/过热/RSI高/涨幅大”等泛化理由不再是有效提前退出依据。
var aiExitEvidenceTokens = []string{
	"公告披露", "公告显示", "发布公告", "利空公告", "重大公告",
	"业绩预告", "业绩快报", "业绩预亏", "业绩预减", "业绩下调", "业绩暴雷", "暴雷", "预亏", "预减", "由盈转亏",
	"亏损扩大", "亏损加剧", "业绩亏损", "业绩变脸", "大幅下滑", "不及预期", "低于预期", "现金流恶化", "商誉减值",
	"立案调查", "立案", "监管处罚", "监管立案", "监管问询", "问询函", "警示函", "处罚决定", "行政处罚",
	"诉讼", "仲裁", "违约", "退市风险", "退市", "风险警示", "*ST", "ST风险", "停牌", "财务造假", "造假",
	"重大减持", "股东减持", "减持计划", "减持公告", "质押", "冻结", "解禁",
	"重大合同终止", "项目终止", "评级下调", "下调评级", "目标价下调",
	"行业政策", "政策转向", "重大利空", "净流出", "资金流出",
	"破位", "跌破", "下破", "失守", "低于MA5", "低于MA10", "低于MA20", "技术破位", "放量下跌", "跌停",
	"可追溯证据", "可追溯数据", "证据支持",
}

// sellRejectReason 校验一条 LLM sell 复核决定；返回空串表示放行，否则返回拒绝原因。
// 检查顺序：置信度（<=0 / < minLLMSellConfidence / 非法值）、文字矛盾（明确不退出或
// 维持持有且无退出意图）与可追溯证据（必须命中重大负面证据或明确破位，拒绝泛化理由）。
func sellRejectReason(d model.Decision) string {
	return sellRejectReasonAt(d, minLLMSellConfidence)
}

// sellRejectReasonAt 与 sellRejectReason 相同，但允许配置化的最低置信度阈值。
func sellRejectReasonAt(d model.Decision, minConf float64) string {
	if minConf <= 0 || minConf > 1 {
		minConf = minLLMSellConfidence
	}
	reasons := make([]string, 0, 3)
	switch {
	case math.IsNaN(d.Confidence) || math.IsInf(d.Confidence, 0):
		reasons = append(reasons, "confidence_invalid")
	case d.Confidence <= 0:
		reasons = append(reasons, "confidence<=0")
	case d.Confidence < minConf:
		reasons = append(reasons, fmt.Sprintf("confidence<%.2f", minConf))
	}
	text := reviewSellText(d)
	if hit := firstHit(text, sellNoExitPhrases); hit != "" {
		reasons = append(reasons, "thesis_no_exit="+hit)
	} else if hit := firstHit(text, sellHoldIntentPhrases); hit != "" && !hasAny(text, sellExitIntentPhrases) {
		reasons = append(reasons, "thesis_hold_intent="+hit)
	}
	if !hasAny(reviewThesisText(d), aiExitEvidenceTokens) {
		reasons = append(reasons, "no_traceable_exit_evidence")
	}
	return strings.Join(reasons, ";")
}

// buyVetoReason 校验一条 action=buy 的复核决定；返回非空表示文字与“批准买入”矛盾，
// 应转为 hold 否决该笔买入。裸词“否决/回避/放弃”排除否定语境与“追高”类豁免。
func buyVetoReason(d model.Decision) string {
	text := reviewThesisText(d)
	if hit := firstHit(text, buyDirectContradictionPhrases); hit != "" {
		return "thesis_contradiction=" + hit
	}
	for _, tok := range buyContextContradictionTokens {
		if contextualContradiction(text, tok, buyContextExemptFollowing) {
			return "thesis_contradiction=" + tok
		}
	}
	return ""
}

// holdContradictionReason 校验一条 action=hold 的复核决定；返回非空表示文字明确
// 建议卖出/退出/清仓，与 hold 自相矛盾。仅用于日志告警，不改变 hold 否决买入的语义，
// 也不从文字推断新增卖出。
func holdContradictionReason(d model.Decision) string {
	text := reviewThesisText(d)
	// 文字明确“不卖出/暂不退出/不建议清仓”等与 hold 一致，直接放行。
	if firstHit(text, sellNoExitPhrases) != "" {
		return ""
	}
	if hit := firstAffirmativeHit(text, holdExitPhrases); hit != "" {
		return "thesis_says_exit=" + hit
	}
	if contextualContradiction(text, "清仓", nil) {
		return "thesis_says_exit=清仓"
	}
	return ""
}

// reviewExcerpt 截断日志中的理由文本，避免把整段长 thesis 打进日志。
func reviewExcerpt(s string, maxRunes int) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	rs := []rune(s)
	if len(rs) <= maxRunes {
		return s
	}
	return string(rs[:maxRunes]) + "…"
}

// dedupeReviewSells 对已通过一致性校验的 LLM sell 按代码去重（代码小写去空格）：
// 同一代码多次出现时保留 confidence 最高者，confidence 相同保留先出现者；
// 返回顺序按各代码首次出现顺序，保证后续稳定排序“同分保持 review 原顺序”。
func dedupeReviewSells(sells []model.Decision) []model.Decision {
	if len(sells) < 2 {
		return sells
	}
	out := make([]model.Decision, 0, len(sells))
	idx := make(map[string]int, len(sells))
	for _, d := range sells {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		if i, ok := idx[code]; ok {
			if d.Confidence > out[i].Confidence {
				out[i] = d
			}
			continue
		}
		idx[code] = len(out)
		out = append(out, d)
	}
	return out
}

// selectLLMExits 将有效 LLM 提前退出按 confidence 降序稳定排序（同分保持入参顺序），
// 保留前 maxLLMExtraExitsPerRound 只；返回（保留, 超出上限被拒）。
// 入参应是已过滤“已持仓且未被策略卖出”的候选，因此策略卖单/硬止损不占额度。
func selectLLMExits(sells []model.Decision) (kept, rejected []model.Decision) {
	return selectLLMExitsN(sells, maxLLMExtraExitsPerRound)
}

// selectLLMExitsN 与 selectLLMExits 相同，但允许配置化的单轮上限。
func selectLLMExitsN(sells []model.Decision, max int) (kept, rejected []model.Decision) {
	if len(sells) == 0 {
		return nil, nil
	}
	if max <= 0 {
		max = maxLLMExtraExitsPerRound
	}
	ordered := append([]model.Decision(nil), sells...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Confidence > ordered[j].Confidence
	})
	if len(ordered) <= max {
		return ordered, nil
	}
	return ordered[:max], ordered[max:]
}

// reviewLimits 是 LLM 复核护栏的可配置阈值。
type reviewLimits struct {
	MinSellConfidence float64
	MaxExtraExits     int
}

// reviewLimitsFromConfig 读取配置的 LLM 护栏阈值；缺省/越界回退代码默认（0.5 / 2）。
func reviewLimitsFromConfig(l config.LLMConfig) reviewLimits {
	lim := reviewLimits{MinSellConfidence: minLLMSellConfidence, MaxExtraExits: maxLLMExtraExitsPerRound}
	if l.MinSellConfidence > 0 && l.MinSellConfidence <= 1 {
		lim.MinSellConfidence = l.MinSellConfidence
	}
	if l.MaxExtraExits > 0 && l.MaxExtraExits <= 5 {
		lim.MaxExtraExits = l.MaxExtraExits
	}
	return lim
}

// noteNoExitPhrases：portfolio_note 明确表示组合层面无卖出/无退出的短语。
// 若 note 含此类表述而复核输出仍含 sell，则视为组合说明与决策矛盾，全部 sell 拒绝。
var noteNoExitPhrases = []string{
	"无卖出", "不卖出", "暂不卖出", "没有卖出", "无提前退出", "不提前退出", "暂不提前退出",
	"无退出计划", "不退出", "无操作", "仅持有", "全部持有", "不减持", "不减仓", "不清仓",
}

// noteExclusivePhrases：portfolio_note 声称“决策仅含某几只”的排他表述。
var noteExclusivePhrases = []string{"仅含", "仅包含", "仅包括", "只有", "仅有", "仅限", "仅一只", "仅1只"}

// portfolioNoteRejectReason 校验 portfolio_note 与一条 sell 复核决定的一致性：
//   - note 声称“无卖出/不退出/仅持有”却出现 sell → 拒绝；
//   - note 以“仅含/只有/仅限”等排他措辞列举本轮决策对象（且语境为决策/卖出/退出/操作），
//     而该 sell 的代码与名称都未在 note 中出现 → 拒绝（现场事故：note 称 decisions 仅含
//     新泉股份提前退出，却输出了五粮液 sell）。
func portfolioNoteRejectReason(note string, d model.Decision) string {
	note = strings.TrimSpace(note)
	if note == "" {
		return ""
	}
	if hit := firstHit(note, noteNoExitPhrases); hit != "" {
		return "portfolio_note_no_exit=" + hit
	}
	if firstHit(note, noteExclusivePhrases) != "" &&
		hasAny(note, []string{"decisions", "decision", "决策", "卖出", "退出", "操作"}) {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		name := strings.TrimSpace(d.Name)
		mentioned := strings.Contains(strings.ToLower(note), code) || (name != "" && strings.Contains(note, name))
		if !mentioned {
			return "portfolio_note_exclusive_mismatch"
		}
	}
	return ""
}

// mergeStrategyReviewWithLimits 与 mergeStrategyReview 相同，但使用可配置阈值。
func mergeStrategyReviewWithLimits(acct *model.Account, base, review []model.Decision, lim reviewLimits) []model.Decision {
	out, _ := mergeStrategyReviewAudit(acct, base, review, lim, "")
	return out
}

// mergeStrategyReviewAudit 在 WithLimits 基础上增加 portfolio_note 交叉校验（W1-07），
// 并返回被护栏拒绝的复核决定明细（供写入 ai_traces.review_rejects_json 审计）。
func mergeStrategyReviewAudit(acct *model.Account, base, review []model.Decision, lim reviewLimits, portfolioNote string) ([]model.Decision, []model.ReviewRejection) {
	if lim.MinSellConfidence <= 0 || lim.MinSellConfidence > 1 {
		lim.MinSellConfidence = minLLMSellConfidence
	}
	if lim.MaxExtraExits <= 0 || lim.MaxExtraExits > 5 {
		lim.MaxExtraExits = maxLLMExtraExitsPerRound
	}
	rejects := make([]model.ReviewRejection, 0)
	noteReject := func(d model.Decision, reason, text string) {
		rejects = append(rejects, model.ReviewRejection{
			Code:       strings.ToLower(strings.TrimSpace(d.Code)),
			Action:     d.Action,
			Confidence: d.Confidence,
			Reason:     reason,
			Text:       reviewExcerpt(text, 160),
		})
	}
	if len(review) == 0 {
		return base, rejects
	}
	hold := map[string]bool{}
	approvedBuy := map[string]float64{}
	validSells := make([]model.Decision, 0, len(review))
	validAdds := make([]model.Decision, 0, len(review))
	validReduces := make([]model.Decision, 0, len(review))
	baseBuy, baseSell := map[string]bool{}, map[string]bool{}
	for _, d := range base {
		c := strings.ToLower(strings.TrimSpace(d.Code))
		if d.Action == "buy" {
			baseBuy[c] = true
		}
		if d.Action == "sell" {
			baseSell[c] = true
		}
	}
	for _, d := range review {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		switch d.Action {
		case "hold":
			if why := holdContradictionReason(d); why != "" {
				log.Printf("[LLM] hold 复核文字含卖出/退出语义，保守保持否决买入、不新增卖出 code=%s confidence=%.2f reason=%s text=%q",
					code, d.Confidence, why, reviewExcerpt(reviewThesisText(d), 120))
			}
			hold[code] = true
		case "sell":
			if why := sellRejectReasonAt(d, lim.MinSellConfidence); why != "" {
				log.Printf("[LLM] 拒绝矛盾/低置信度复核决定 code=%s action=sell confidence=%.2f reason=%s text=%q",
					code, d.Confidence, why, reviewExcerpt(reviewSellText(d), 160))
				noteReject(d, why, reviewSellText(d))
				continue
			}
			if why := portfolioNoteRejectReason(portfolioNote, d); why != "" {
				log.Printf("[LLM] 拒绝与 portfolio_note 矛盾的复核决定 code=%s action=sell confidence=%.2f reason=%s note=%q text=%q",
					code, d.Confidence, why, reviewExcerpt(portfolioNote, 120), reviewExcerpt(reviewSellText(d), 160))
				noteReject(d, why, reviewSellText(d))
				continue
			}
			validSells = append(validSells, d)
		case "buy":
			if why := buyVetoReason(d); why != "" {
				log.Printf("[LLM] buy 复核文字矛盾，转为 hold 否决买入 code=%s confidence=%.2f reason=%s text=%q",
					code, d.Confidence, why, reviewExcerpt(reviewThesisText(d), 160))
				noteReject(d, why, reviewThesisText(d))
				hold[code] = true
			} else {
				// AI 复核批准买入时保留其信心，供执行策略层计算综合信心 C；同一标的多条取最高。
				if d.Confidence > approvedBuy[code] {
					approvedBuy[code] = d.Confidence
				}
			}
		case "add":
			text := reviewThesisText(d)
			if d.Confidence < minLLMAddConfidence {
				why := fmt.Sprintf("low_add_confidence<%.2f", minLLMAddConfidence)
				noteReject(d, why, text)
				continue
			}
			if hit := containsAnyPhrase(text, addContradictionPhrases); hit != "" {
				noteReject(d, "add_contradiction="+hit, text)
				continue
			}
			if why := portfolioNoteRejectReason(portfolioNote, d); why != "" {
				noteReject(d, why, text)
				continue
			}
			validAdds = append(validAdds, d)
		case "reduce":
			text := reviewSellText(d)
			if d.Confidence < minLLMReduceConfidence {
				why := fmt.Sprintf("low_reduce_confidence<%.2f", minLLMReduceConfidence)
				noteReject(d, why, text)
				continue
			}
			if hit := containsAnyPhrase(text, reduceContradictionPhrases); hit != "" {
				noteReject(d, "reduce_contradiction="+hit, text)
				continue
			}
			if why := sellRejectReasonAt(d, minLLMReduceConfidence); why != "" {
				noteReject(d, why, text)
				continue
			}
			if why := portfolioNoteRejectReason(portfolioNote, d); why != "" {
				noteReject(d, why, text)
				continue
			}
			validReduces = append(validReduces, d)
		}
	}
	held := map[string]bool{}
	for _, p := range acct.Positions {
		held[p.Code] = true
	}
	sold := map[string]bool{}
	out := make([]model.Decision, 0, len(base)+len(validSells))
	for _, d := range base {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		if d.Action == "buy" && hold[code] {
			continue
		}
		if d.Action == "buy" {
			if conf := approvedBuy[code]; conf > d.Confidence {
				d.Confidence = conf
			}
		}
		out = append(out, d)
		if d.Action == "sell" {
			sold[code] = true
		}
	}
	eligible := make([]model.Decision, 0, len(validSells))
	for _, d := range validSells {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		if !held[code] || sold[code] {
			reason := "not_held"
			if sold[code] {
				reason = "already_sold_by_strategy"
			}
			noteReject(d, reason, reviewSellText(d))
			continue
		}
		eligible = append(eligible, d)
	}
	kept, overCap := selectLLMExitsN(dedupeReviewSells(eligible), lim.MaxExtraExits)
	for _, d := range overCap {
		log.Printf("[LLM] 单轮降仓上限 %d 只，拒绝额外复核退出 code=%s confidence=%.2f text=%q",
			lim.MaxExtraExits, strings.ToLower(strings.TrimSpace(d.Code)), d.Confidence, reviewExcerpt(reviewSellText(d), 120))
		noteReject(d, fmt.Sprintf("over_cap=%d", lim.MaxExtraExits), reviewSellText(d))
	}
	for _, d := range kept {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		for _, p := range acct.Positions {
			if p.Code == code {
				d.Action = "sell"
				d.Shares = p.Shares
				d.Price = p.CurrentPrice
				// P0-05c：LLM 提前退出强制市价，忽略模型输出的限价挂单字段。
				d.OrderType = ""
				d.LimitPrice = 0
				if d.Reason == "" {
					d.Reason = "AI复核提前退出"
				} else {
					d.Reason = "AI复核退出：" + d.Reason
				}
				d.Signals = []string{"AI复核", "exit"}
				out = append(out, d)
				break
			}
		}
	}
	// AI 复核主动加仓：仅限已持仓、草案未买入/未卖出、未在 hold 中否决的标的；单轮最多 1 只，
	// 加仓股数不超过原持仓 50% 且按整手取整，实际成交仍经风控闸门与订单服务复核。
	sort.SliceStable(validAdds, func(i, j int) bool { return validAdds[i].Confidence > validAdds[j].Confidence })
	added := 0
	for _, d := range validAdds {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		if added >= maxLLMAddsPerRound {
			noteReject(d, fmt.Sprintf("over_add_cap=%d", maxLLMAddsPerRound), reviewThesisText(d))
			continue
		}
		if hold[code] || baseBuy[code] || baseSell[code] || sold[code] {
			noteReject(d, "add_conflict_base_or_hold", reviewThesisText(d))
			continue
		}
		var pos *model.Position
		for i := range acct.Positions {
			if acct.Positions[i].Code == code {
				pos = &acct.Positions[i]
				break
			}
		}
		if pos == nil || pos.Shares < 200 {
			noteReject(d, "add_not_held_or_too_small", reviewThesisText(d))
			continue
		}
		maxAdd := roundDownLot(pos.Shares / 2)
		if maxAdd < 100 {
			maxAdd = 100
		}
		sh := roundDownLot(d.Shares)
		if sh <= 0 || sh > maxAdd {
			sh = maxAdd
		}
		nd := d
		nd.Name = pos.Name
		nd.Action = "buy"
		nd.Shares = sh
		nd.Price = pos.CurrentPrice
		nd.OrderType = ""
		nd.LimitPrice = 0
		if nd.Reason == "" {
			nd.Reason = "AI复核加仓"
		} else {
			nd.Reason = "AI复核加仓：" + nd.Reason
		}
		nd.Signals = []string{"AI复核", "add"}
		out = append(out, nd)
		added++
	}
	// AI 复核主动减仓：仅限已持仓且策略未卖出/未在 hold 中否决；单轮最多 2 只，至少保留 100 股。
	sort.SliceStable(validReduces, func(i, j int) bool { return validReduces[i].Confidence > validReduces[j].Confidence })
	reduced := 0
	for _, d := range validReduces {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		if reduced >= maxLLMReducesPerRound {
			noteReject(d, fmt.Sprintf("over_reduce_cap=%d", maxLLMReducesPerRound), reviewSellText(d))
			continue
		}
		if hold[code] || baseBuy[code] || baseSell[code] || sold[code] {
			noteReject(d, "reduce_conflict_base_or_hold", reviewSellText(d))
			continue
		}
		var pos *model.Position
		for i := range acct.Positions {
			if acct.Positions[i].Code == code {
				pos = &acct.Positions[i]
				break
			}
		}
		if pos == nil || pos.Shares < 200 {
			noteReject(d, "reduce_not_held_or_too_small", reviewSellText(d))
			continue
		}
		maxCut := roundDownLot(pos.Shares - 100)
		if maxCut < 100 {
			noteReject(d, "reduce_no_lot_room", reviewSellText(d))
			continue
		}
		cut := roundDownLot(d.Shares)
		if cut <= 0 {
			cut = maxCut / 2
		}
		if cut > maxCut {
			cut = maxCut
		}
		if cut < 100 {
			cut = 100
		}
		nd := d
		nd.Name = pos.Name
		nd.Action = "sell"
		nd.Shares = cut
		nd.Price = pos.CurrentPrice
		nd.OrderType = ""
		nd.LimitPrice = 0
		if nd.Reason == "" {
			nd.Reason = "AI复核减仓"
		} else {
			nd.Reason = "AI复核减仓：" + nd.Reason
		}
		nd.Signals = []string{"AI复核", "reduce"}
		out = append(out, nd)
		reduced++
	}
	return out, rejects
}
