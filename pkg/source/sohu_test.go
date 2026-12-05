package source

import "testing"

const sohuQuoteSample = `fortune_hq({'price_A1':['cn_600036','招商银行','42.05','+0.06','0.14%','-1','','--'],'price_A2':['41.90','41.99','--','41.91','0.57','42.09','0.30%','41.65','616415','46.19','6.94','37.79','258302','42.05','1.05%','0','1.06万亿','0.00%'],'time':['2026','12','03','15','00','55']});`

func TestSohuCodeParts(t *testing.T) {
	cases := []struct {
		code string
		kind string
		num  string
	}{
		{"sh600036", "cn", "600036"},
		{"sz000001", "cn", "000001"},
		{"sh000001", "zs", "000001"},
		{"sz399001", "zs", "399001"},
	}
	for _, c := range cases {
		kind, num, err := sohuCodeParts(c.code)
		if err != nil {
			t.Fatalf("%s: %v", c.code, err)
		}
		if kind != c.kind || num != c.num {
			t.Fatalf("%s: got %s/%s want %s/%s", c.code, kind, num, c.kind, c.num)
		}
	}
	if _, _, err := sohuCodeParts("bad"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseSohuQuote(t *testing.T) {
	q, err := parseSohuQuote([]byte(sohuQuoteSample), "sh600036")
	if err != nil {
		t.Fatal(err)
	}
	if q.Name != "招商银行" || q.Price != 42.05 || q.PrevClose != 41.99 {
		t.Fatalf("unexpected quote: %+v", q)
	}
	if q.Volume != 61641500 || q.Amount != 2583020000 {
		t.Fatalf("unexpected volume/amount: %+v", q)
	}
	if q.ChangePct != 0.14 || q.Open != 41.91 || q.High != 42.09 || q.Low != 41.65 {
		t.Fatalf("unexpected fields: %+v", q)
	}
	if q.Time.Year() != 2026 || q.Time.Hour() != 15 {
		t.Fatalf("unexpected time: %s", q.Time)
	}
}

func TestParseSohuBars(t *testing.T) {
	body := `[{"status":0,"hq":[["2026-12-03","41.91","42.05","0.06","0.14%","41.65","42.09","616415","258302.27","0.30%","148.00"],["2026-12-02","42.21","41.99","-0.35","-0.83%","41.90","42.26","725832","305190.81","0.35%","258.00"]]}]`
	bars, err := parseSohuBars([]byte(body), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 2 || bars[0].Date != "2026-12-02" || bars[1].Date != "2026-12-03" {
		t.Fatalf("unexpected bars: %+v", bars)
	}
	if bars[1].Close != 42.05 || bars[1].High != 42.09 || bars[1].Low != 41.65 || bars[1].Volume != 616415 {
		t.Fatalf("unexpected bar fields: %+v", bars[1])
	}
}
