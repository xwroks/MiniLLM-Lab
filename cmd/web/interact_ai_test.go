package main

import (
	"strings"
	"testing"

	"aiguling/pkg/interactai"
)

func TestInteractAIHybridUI(t *testing.T) {
	for _, want := range []string{
		`id="ixForecastAI"`,
		`/api/interact/forecast`,
		`history:history`,
		`var seq = ++IX.forecastSeq;`,
		`if(seq !== IX.forecastSeq) return;`,
		`AI 情景解读`,
		`概率与关键价位由量化引擎计算，AI 仅补充情景、触发条件与风险，不改写基础数值。`,
		`量化五因子：均线结构 / RSI / 主力资金 / 行情状态 / 波动率`,
		`多轮上下文最多 12 条消息`,
		`.ix-ai-sc{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("交互页 AI 混合架构缺少：%q", want)
		}
	}
	for _, forbidden := range []string{
		`均线结构 / RSI / 主力资金 / 行情状态 四因子加权`,
		`回答保留最近 12 轮`,
	} {
		if strings.Contains(pageHTML, forbidden) {
			t.Errorf("交互页仍保留旧文案：%q", forbidden)
		}
	}
}

func TestForecastAITextRejectsNewProbability(t *testing.T) {
	base := &interactai.ForecastAI{Summary: "震荡偏多，关注量能变化", Agreement: "agree"}
	if forecastAITextHasProbClaim(base) {
		t.Fatal("正常情景文本不应判定为改写概率")
	}
	bad := &interactai.ForecastAI{Summary: "上涨概率约 70%，建议加仓", Agreement: "agree"}
	if !forecastAITextHasProbClaim(bad) {
		t.Fatal("包含新概率数字的文本必须被拒绝")
	}
	bad2 := &interactai.ForecastAI{Summary: "总结", Agreement: "diverge", Risks: []string{"方向概率提升到 65"}}
	if !forecastAITextHasProbClaim(bad2) {
		t.Fatal("风险段中的新概率数字必须被拒绝")
	}
}
