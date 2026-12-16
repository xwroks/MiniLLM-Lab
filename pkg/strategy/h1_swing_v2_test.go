package strategy

import (
	"testing"

	"aiguling/pkg/model"
)

// H1-2026-001：swing_v2 入场形态变体 V0–V4 单测。
func h1BaseMetrics() Metrics {
	return Metrics{
		Bars: 120, Price: 9.9, ATR: 0.3, ATRPct: 0.03,
		MA5: 9.85, MA10: 10.2, MA20: 10.0, MA60: 9.0, Slope20: 0.01,
		Ret5: -0.03, Ret20: 0.10, VolRatio: 0.95, RSI: 55,
		High20: 10.1, Low20: 8.5, VolRank250: 0.5,
	}
}

func h1Cfg(variant int) Config {
	cfg := ResolvePlugin("swing_v1").Apply(DefaultConfig())
	cfg.Experiment.SwingV2Variant = variant
	return cfg
}

func TestH1SwingVariantsTightenBaselineFalsePositives(t *testing.T) {
	q := model.Stock{Code: "sh600000", Name: "测试", Price: 9.9}

	// 仅 rangeOK 通过的弱突破（接近 20 日高点 0.98 + 量比 0.95）：基线通过，V1 拒绝。
	mRange := h1BaseMetrics()
	mRange.RSI = 75
	mRange.Ret5 = -0.06
	if !kindEligible(KindSwing, mRange, q, h1Cfg(0)) {
		t.Fatal("基线：弱突破应通过（现行过松的证据）")
	}
	if kindEligible(KindSwing, mRange, q, h1Cfg(1)) {
		t.Fatal("V1 突破确认应收紧拒绝弱突破")
	}

	// 仅 momentumOK 通过的弱动量（Ret5=-0.03、量比0.95、价>MA20×0.95）：基线通过，V2 拒绝。
	mMom := h1BaseMetrics()
	mMom.High20 = 10.5
	mMom.RSI = 75
	if !kindEligible(KindSwing, mMom, q, h1Cfg(0)) {
		t.Fatal("基线：弱动量应通过")
	}
	if kindEligible(KindSwing, mMom, q, h1Cfg(2)) {
		t.Fatal("V2 动量确认应收紧拒绝弱动量")
	}

	// 仅 pullbackOK 的弱回抽（价 9.9 < MA20=10、RSI 55）：基线通过，V3 拒绝。
	mPull := h1BaseMetrics()
	mPull.High20 = 10.5
	mPull.Ret5 = -0.06
	if !kindEligible(KindSwing, mPull, q, h1Cfg(0)) {
		t.Fatal("基线：弱回踩应通过")
	}
	if kindEligible(KindSwing, mPull, q, h1Cfg(3)) {
		t.Fatal("V3 回踩确认应收紧拒绝弱回踩")
	}

	// V4：pos20=(9.9-8.5)/1.6=0.875, F=0.6*0.875+0.4*0.5=0.725 <0.80 → 拒绝。
	mBase := h1BaseMetrics()
	if !kindEligible(KindSwing, mBase, q, h1Cfg(0)) {
		t.Fatal("基线：弱形态应通过")
	}
	if kindEligible(KindSwing, mBase, q, h1Cfg(4)) {
		t.Fatal("V4 应拒绝 F=0.725<0.80 的弱形态")
	}
}

func TestH1SwingVariantsPassStrongPattern(t *testing.T) {
	q := model.Stock{Code: "sh600000", Name: "测试", Price: 10.05}
	m := h1BaseMetrics()
	m.Price = 10.05
	m.VolRatio = 1.15
	m.Ret5 = 0.01
	m.VolRank250 = 0.6
	for _, v := range []int{0, 1, 2, 3, 4} {
		if !kindEligible(KindSwing, m, q, h1Cfg(v)) {
			t.Fatalf("V%d 应放行强形态（创新高/放量/正动量）", v)
		}
	}
	// V4 边界：F = 0.6*pos20 + 0.4*volRank250；pos20=(10.05-8.5)/1.6=0.96875 → F=0.6*0.96875+0.4*0.6=0.82125 ≥0.80。
	// 若量能分位降到 0.2 → F=0.66125 <0.80 拒绝。
	m.VolRank250 = 0.2
	if kindEligible(KindSwing, m, q, h1Cfg(4)) {
		t.Fatal("V4 应拒绝低量能分位形态 F=0.661")
	}
}

func TestH1SwingV2PluginDefaults(t *testing.T) {
	if !PluginExists("swing_v2") {
		t.Fatal("swing_v2 应注册为内置插件")
	}
	v1 := ResolvePlugin("swing_v1").Apply(DefaultConfig())
	v2 := ResolvePlugin("swing_v2").Apply(DefaultConfig())
	if v2.Experiment.SwingV2Variant != 4 {
		t.Fatalf("swing_v2 默认应启用 V4，got %d", v2.Experiment.SwingV2Variant)
	}
	if v1.Experiment.SwingV2Variant != 0 {
		t.Fatalf("swing_v1 不得启用 H1 变体，got %d", v1.Experiment.SwingV2Variant)
	}
	v2.Experiment = ExperimentConfig{}
	if v1 != v2 {
		t.Fatalf("swing_v2 除 H1 变体开关外参数应与 swing_v1 完全一致:\nv1=%+v\nv2=%+v", v1, v2)
	}
}

func TestVolumeRank250(t *testing.T) {
	mk := func(n int, vol func(i int) int64) []model.Bar {
		bars := make([]model.Bar, n)
		for i := 0; i < n; i++ {
			bars[i] = model.Bar{Close: 10, High: 10.2, Low: 9.8, Volume: vol(i)}
		}
		return bars
	}
	// 末日放量脉冲：最后一日量比最高 → 分位=1。
	spike := mk(120, func(i int) int64 {
		if i == 119 {
			return 5000
		}
		return 1000
	})
	if r := volumeRank250(spike); r < 0.99 {
		t.Fatalf("末日放量脉冲应接近分位 1，got %v", r)
	}
	// 全常量成交量：量比恒为 1 → 分位=1（全 <=），仅需在 [0,1] 合法。
	if r := volumeRank250(mk(120, func(i int) int64 { return 1000 })); r < 0 || r > 1 {
		t.Fatalf("分位越界: %v", r)
	}
	// 样本不足 20 返回 0。
	if r := volumeRank250(mk(10, func(i int) int64 { return 1000 })); r != 0 {
		t.Fatalf("样本不足应返回 0，got %v", r)
	}
}
