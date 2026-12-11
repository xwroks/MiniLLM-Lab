package instrument

import "testing"

func TestKindOf(t *testing.T) {
	cases := []struct {
		code string
		want Kind
	}{
		{"sh510300", KindETF},
		{"510300", KindETF},
		{"sh588000", KindETF},
		{"sz159915", KindETF},
		{"sh501018", KindLOF},
		{"sz161725", KindLOF},
		{"sh110059", KindCB},
		{"sh111000", KindCB},
		{"sh113050", KindCB},
		{"sz123456", KindCB},
		{"sz128000", KindCB},
		{"sh600519", KindStock},
		{"sz000001", KindStock},
		{"sz300750", KindStock},
		{"sh688981", KindStock},
		{"600519.SH", KindStock},
		{"", KindOther},
	}
	for _, c := range cases {
		if got := KindOf(c.code); got != c.want {
			t.Errorf("KindOf(%q)=%s want %s", c.code, got, c.want)
		}
	}
}

func TestSpecRules(t *testing.T) {
	cb := Of("sh113050")
	if cb.Lot != CBLot || cb.Tick != 0.001 || !cb.T0 || cb.StampTax || cb.TransferFee {
		t.Fatalf("可转债规则错误: %+v", cb)
	}
	etf := Of("sh510300")
	if etf.Lot != StockLot || etf.Tick != 0.001 || etf.T0 || etf.StampTax || etf.TransferFee {
		t.Fatalf("ETF 规则错误: %+v", etf)
	}
	stk := Of("sh600519")
	if stk.Lot != StockLot || stk.Tick != 0.01 || !stk.StampTax || !stk.TransferFee || stk.LimitPct != 0.10 {
		t.Fatalf("主板股票规则错误: %+v", stk)
	}
	if g := Of("sz300750"); g.LimitPct != 0.20 {
		t.Fatalf("创业板涨跌幅应为 20%%, got %v", g.LimitPct)
	}
}

func TestRoundPrice(t *testing.T) {
	if v := RoundPrice("sh600519", 1688.126); v != 1688.13 {
		t.Fatalf("股票价格取整错误: %v", v)
	}
	if v := RoundPrice("sh113050", 123.4567); v != 123.457 {
		t.Fatalf("可转债价格取整错误: %v", v)
	}
}
