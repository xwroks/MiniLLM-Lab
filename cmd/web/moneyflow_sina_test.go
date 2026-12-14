package main

import (
	"testing"
)

func TestParseSinaFlowMapsFourTiers(t *testing.T) {
	raw := []byte(`{"r0_in":"1067768435.2100","r0_out":"948156492.2100","r0":"2060317363.4200",` +
		`"r1_in":"501907521.8600","r1_out":"540745031.4800","r1":"1064202009.3400",` +
		`"r2_in":"79677834.8800","r2_out":"77608908.0000","r2":"161307435.8800",` +
		`"r3_in":"4870661.0000","r3_out":"4831806.6000","r3":"9873317.6000",` +
		`"name":"招商银行","trade":"42.8100"}`)
	f := parseSinaFlow(raw)
	if f == nil {
		t.Fatal("有效载荷被判定为无数据")
	}
	near := func(got, want float64, field string) {
		d := got - want
		if d < 0 {
			d = -d
		}
		if d > 0.01 {
			t.Fatalf("%s 期望 %.2f，实际 %.2f", field, want, got)
		}
	}
	near(f.Super, 119611943.00, "super")
	near(f.Big, -38837509.62, "big")
	near(f.Mid, 2068926.88, "mid")
	near(f.Small, 38854.40, "small")
	near(f.Main, 80774433.38, "main")
	near(f.Amount, 3295700126.24, "amount")
	f.SetRatios()
	if f.MainRatio <= 0 || f.MainRatio > 100 {
		t.Fatalf("主力占比异常：%.4f", f.MainRatio)
	}
}

func TestParseSinaFlowRejectsEmpty(t *testing.T) {
	if f := parseSinaFlow([]byte(`null`)); f != nil {
		t.Fatalf("null 应判为无数据，实际 %+v", f)
	}
	if f := parseSinaFlow([]byte(`{"r0_in":"","r0_out":""}`)); f != nil {
		t.Fatalf("字段缺失应判为无数据，实际 %+v", f)
	}
	if f := parseSinaFlow([]byte(`not json`)); f != nil {
		t.Fatalf("非 JSON 应判为无数据，实际 %+v", f)
	}
	if f := parseSinaFlow([]byte(`{"r0_in":"0","r0_out":"0","r0":"0","r1_in":"0","r1_out":"0","r1":"0",` +
		`"r2_in":"0","r2_out":"0","r2":"0","r3_in":"0","r3_out":"0","r3":"0"}`)); f != nil {
		t.Fatalf("全零应判为无数据（不得伪造 0），实际 %+v", f)
	}
}
