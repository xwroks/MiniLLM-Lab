package main

import (
	"strings"
	"testing"
)

// 资金管理：初始资金单独展示；追加注资输入框不得预填 10000，避免被误认为默认资金只有 1 万。
func TestFundPanelShowsInitialCapitalAndNoPrefilledDeposit(t *testing.T) {
	for _, want := range []string{
		`初始资金 <b id="stInitial">--</b>`,
		`id="fundAmt" type="number" min="10000" step="10000" placeholder="请输入追加金额（最低 10,000 元）"`,
		`$('stInitial').innerText = '¥' + fmt(S.me.account.initial_capital`,
		`if(!amt){ toast('请输入追加注资金额', true); return; }`,
		`if(!amt){ toast('请输入提现金额', true); return; }`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("资金管理界面缺少：%q", want)
		}
	}
	for _, bad := range []string{
		`id="fundAmt" value="10000"`,
	} {
		if strings.Contains(pageHTML, bad) {
			t.Errorf("资金管理界面不应再预填 10000：%q", bad)
		}
	}
}
