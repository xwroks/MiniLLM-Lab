package main

import (
	"strings"
	"testing"
)

// AI 页卡片头部操作统一用按钮组件（.btn.mini），不再使用纯文本 .more 伪按钮。
func TestAIPageActionsUseButtons(t *testing.T) {
	for _, want := range []string{
		`<button class="btn btn-primary mini" type="button" id="autoRunLink" onclick="runAuto()" title="立即执行一轮 AI 自主决策">立即执行</button>`,
		`<button class="btn btn-ghost mini" type="button" onclick="askAI()" title="重新生成 AI 分析">重新生成</button>`,
		`<button class="btn btn-ghost mini" type="button" onclick="askAI()" title="生成 AI 参考建议">生成参考建议</button>`,
		`<button class="btn btn-ghost mini" type="button" onclick="loadTraces()" title="刷新决策流水">刷新</button>`,
		`<span class="badge b-mute">' + (S.advices||[]).length + ' 条待处理</span>`,
		`autoRun.disabled = !open; autoRun.textContent = open ? '立即执行' : '非交易时段';`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("AI 页操作按钮缺少：%q", want)
		}
	}
	for _, forbidden := range []string{
		`<span class="more" id="autoRunLink"`,
		`<span class="more" onclick="askAI()">`,
		`<span class="more" onclick="loadTraces()">`,
		`立即执行 →`,
		`重新生成 →`,
		`刷新 →</span>`,
		`生成参考建议 →`,
	} {
		if strings.Contains(pageHTML, forbidden) {
			t.Errorf("AI 页仍存在纯文本伪按钮：%q", forbidden)
		}
	}
}
