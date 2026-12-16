package instrument

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestIsSTName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"ST康美", true},
		{"*ST海航", true},
		{"SST华塑", true},
		{"S*ST前锋", true},
		{"XD*ST示例", true},
		{"＊ST海航", true}, // 全角星号兼容
		{"ST", false},
		{"*ST", false},
		{"贵州茅台", false},
		{"XD贵州茅台", false},
		{"测试ST股份", false}, // 仅按前缀判断，名称中间含 ST 不算
		{"N某某", false},
		{"C某某", false},
		{"退市某某", false},
		{"", false},
	}
	for _, c := range cases {
		if got := IsSTName(c.name); got != c.want {
			t.Errorf("IsSTName(%q)=%v want %v", c.name, got, c.want)
		}
	}
}

func TestLimitPctForBoardAndST(t *testing.T) {
	cases := []struct {
		name     string
		code     string
		stock    string
		wantUp   float64
		wantDown float64
	}{
		{"主板", "sh600000", "浦发银行", 0.10, 0.10},
		{"创业板", "sz300750", "宁德时代", 0.20, 0.20},
		{"科创板", "sh688981", "中芯国际", 0.20, 0.20},
		{"北交所", "bj430047", "诺思兰德", 0.30, 0.30},
		{"沪市可转债", "sh110043", "某某转债", 0.20, 0.20},
		{"深市可转债", "sz123456", "某某转债", 0.20, 0.20},
		{"可转债首日", "sh113050", "N某某转", 0.573, 0.433},
		{"主板ST", "sh600000", "ST示例", 0.10, 0.10},
		{"主板*ST", "sh600000", "*ST示例", 0.10, 0.10},
		{"创业板ST仍20%", "sz300750", "ST宁德", 0.20, 0.20},
		{"科创板ST仍20%", "sh688981", "*ST中芯", 0.20, 0.20},
		{"北交所ST仍30%", "bj430047", "ST诺思", 0.30, 0.30},
		{"ETF", "sh510300", "沪深300ETF", 0.10, 0.10},
		{"LOF", "sh501018", "南方原油LOF", 0.10, 0.10},
	}
	for _, c := range cases {
		if got := LimitPctFor(c.code, c.stock); !almostEqual(got, c.wantUp) {
			t.Errorf("%s LimitPctFor(%s,%q)=%v want %v", c.name, c.code, c.stock, got, c.wantUp)
		}
		if got := LimitPctDownFor(c.code, c.stock); !almostEqual(got, c.wantDown) {
			t.Errorf("%s LimitPctDownFor(%s,%q)=%v want %v", c.name, c.code, c.stock, got, c.wantDown)
		}
	}
}

func TestLimitPricesByBoardAndST(t *testing.T) {
	cases := []struct {
		name     string
		code     string
		stock    string
		prev     float64
		wantUp   float64
		wantDown float64
	}{
		{"主板10%", "sh600000", "浦发银行", 10.00, 11.00, 9.00},
		{"创业板20%", "sz300750", "宁德时代", 100.00, 120.00, 80.00},
		{"科创板20%", "sh688981", "中芯国际", 50.00, 60.00, 40.00},
		{"北交所30%", "bj430047", "诺思兰德", 10.00, 13.00, 7.00},
		{"沪市可转债20%", "sh110043", "某某转债", 100.00, 120.00, 80.00},
		{"深市可转债20%", "sz123456", "某某转债", 110.00, 132.00, 88.00},
		{"可转债首日57.3/43.3", "sh113050", "N某某转", 100.00, 157.30, 56.70},
		{"深市可转债首日", "sz127000", "N深转债", 100.00, 157.30, 56.70},
		{"主板ST10%", "sh600000", "ST示例", 10.00, 11.00, 9.00},
		{"主板*ST10%半分位进位", "sh600000", "*ST示例", 10.30, 11.33, 9.27},
		{"除息前缀ST仍10%", "sh600000", "XD*ST示例", 10.30, 11.33, 9.27},
		{"创业板ST仍20%", "sz300750", "ST宁德", 100.00, 120.00, 80.00},
		{"科创板ST仍20%", "sh688981", "*ST中芯", 50.00, 60.00, 40.00},
		{"北交所ST仍30%", "bj430047", "ST诺思", 10.00, 13.00, 7.00},
		{"ETF10%", "sh510300", "沪深300ETF", 4.00, 4.40, 3.60},
		{"LOF10%", "sh501018", "南方原油LOF", 1.00, 1.10, 0.90},
		{"名称中间ST不误判", "sh600000", "测试ST股份", 10.00, 11.00, 9.00},
		{"除息前缀非ST", "sh600000", "XD贵州茅台", 100.00, 110.00, 90.00},
		{"新股ETF不套可转债首日", "sh510300", "N某某ETF", 4.00, 4.40, 3.60},
		{"主板10.30半分位", "sh600000", "正常股", 10.30, 11.33, 9.27},
		{"ST半分位10.10", "sh600000", "ST示例", 10.10, 11.11, 9.09},
	}
	for _, c := range cases {
		up, down := LimitPrices(c.code, c.stock, c.prev)
		if !almostEqual(up, c.wantUp) || !almostEqual(down, c.wantDown) {
			t.Errorf("%s LimitPrices(%s,%q,%v)=(%v,%v) want (%v,%v)",
				c.name, c.code, c.stock, c.prev, up, down, c.wantUp, c.wantDown)
		}
	}
}

func TestLimitPricesInvalidPrevClose(t *testing.T) {
	if up, down := LimitPrices("sh600000", "浦发银行", 0); up != 0 || down != 0 {
		t.Fatalf("prevClose=0 应返回 0,0，实际 (%v,%v)", up, down)
	}
	if up, down := LimitPrices("sh600000", "浦发银行", -1); up != 0 || down != 0 {
		t.Fatalf("prevClose<0 应返回 0,0，实际 (%v,%v)", up, down)
	}
}
