package marketboard

import (
	"context"
	"testing"
	"time"

	"aiguling/pkg/eligibility"
)

func suggestTestService(stocks []Stock) *Service {
	s := NewServiceWithSource(nil, nil)
	s.snap = &Snapshot{
		Stocks: stocks, AsOf: time.Now(), Source: "test", Universe: len(stocks), Expected: len(stocks),
		ByCode: map[string]*Stock{},
	}
	for i := range stocks {
		s.snap.ByCode[stocks[i].Code] = &stocks[i]
	}
	return s
}

func TestSuggestExactCodeAndName(t *testing.T) {
	s := suggestTestService([]Stock{
		{Code: "sh600519", Code6: "600519", Name: "贵州茅台", Market: "sh", Board: "主板", Price: 1500, Pct: 2, Amount: 100},
		{Code: "sz300750", Code6: "300750", Name: "宁德时代", Market: "sz", Board: "创业板", Price: 200, Pct: -1, Amount: 80},
		{Code: "sh600036", Code6: "600036", Name: "招商银行", Market: "sh", Board: "主板", Price: 40, Pct: 1, Amount: 90},
	})
	for _, q := range []string{"600519", "sh600519", "贵州茅台"} {
		res, err := s.Suggest(context.Background(), q, 5)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Exact || len(res.Items) == 0 || res.Items[0].Code != "sh600519" || res.Items[0].Estimate < 100 {
			t.Fatalf("query %q: %+v", q, res)
		}
	}
}

func TestSuggestApproximateNameAndCode(t *testing.T) {
	s := suggestTestService([]Stock{
		{Code: "sh600519", Code6: "600519", Name: "贵州茅台", Market: "sh", Board: "主板", Price: 1500, Amount: 100},
		{Code: "sz300750", Code6: "300750", Name: "宁德时代", Market: "sz", Board: "创业板", Price: 200, Amount: 80},
	})
	res, err := s.Suggest(context.Background(), "贵州矛台", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) == 0 || res.Items[0].Name != "贵州茅台" || !res.Approx {
		t.Fatalf("near name: %+v", res)
	}
	res, err = s.Suggest(context.Background(), "矛台", 5)
	if err != nil || len(res.Items) == 0 || res.Items[0].Name != "贵州茅台" {
		t.Fatalf("two-rune near name: %+v err=%v", res, err)
	}
	res, err = s.Suggest(context.Background(), "600518", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) == 0 || res.Items[0].Code6 != "600519" {
		t.Fatalf("near code: %+v", res)
	}
}

func TestSuggestPinyinAndScope(t *testing.T) {
	s := suggestTestService([]Stock{
		{Code: "sh600519", Code6: "600519", Name: "贵州茅台", Market: "sh", Board: "主板", Amount: 100},
		{Code: "sz300750", Code6: "300750", Name: "宁德时代", Market: "sz", Board: "创业板", Amount: 80},
		{Code: "sh600001", Code6: "600001", Name: "ST测试", Market: "sh", Board: "主板", Amount: 20},
	})
	sc := &eligibility.Scope{Boards: map[eligibility.Board]bool{eligibility.BoardMain: true}}
	res, err := s.Suggest(context.Background(), "gzmt", 5, sc)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 || res.Items[0].Name != "贵州茅台" || !res.Items[0].Strong || res.Message == "" {
		t.Fatalf("pinyin/scope: %+v", res)
	}
	res, err = s.Suggest(context.Background(), "宁德", 5, sc)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 0 {
		t.Fatalf("scope should hide gem: %+v", res)
	}
}

func TestSuggestEmptyShowsHotAndNoMatchMessage(t *testing.T) {
	s := suggestTestService([]Stock{
		{Code: "sh600519", Code6: "600519", Name: "贵州茅台", Market: "sh", Board: "主板", Amount: 100, HeatScore: 50},
		{Code: "sz300750", Code6: "300750", Name: "宁德时代", Market: "sz", Board: "创业板", Amount: 80, HeatScore: 80},
	})
	res, err := s.Suggest(context.Background(), "", 5)
	if err != nil || len(res.Items) != 2 || res.Items[0].Code != "sh600519" {
		t.Fatalf("hot: %+v err=%v", res, err)
	}
	res, err = s.Suggest(context.Background(), "完全不存在", 5)
	if err != nil || len(res.Items) != 0 || res.Message == "" {
		t.Fatalf("none: %+v err=%v", res, err)
	}
}
