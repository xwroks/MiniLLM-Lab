package marketboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestStockFromMap(t *testing.T) {
	item := map[string]any{
		"f2": 37.24, "f3": 20.01, "f4": 6.21, "f5": 102321, "f6": 346665910.0,
		"f7": 21.24, "f8": 12.07, "f9": 238.44, "f10": 2.04, "f12": "688071",
		"f13": 1, "f14": "华依科技", "f15": 37.24, "f16": 30.65, "f17": 31.4,
		"f18": 31.03, "f20": 3157569322.0, "f21": 3157569322.0, "f22": 0.0,
		"f23": 3.09, "f24": 10.97, "f25": 12.27, "f26": 20210729,
		"f62": 49226175.0, "f100": "专用设备", "f103": "机器人概念,人形机器人",
		"f184": 14.2,
	}
	st := stockFromMap(item, time.Now())
	if st.Code != "sh688071" || st.Board != "科创板" || st.LimitPct != 20 {
		t.Fatalf("stock=%+v", st)
	}
	if !st.LimitUp || st.RiskScore == 0 || len(st.RiskTags) == 0 {
		t.Fatalf("limit/score=%+v", st)
	}
	if len(st.Concepts) != 2 || st.HeatScore != 0 {
		t.Fatalf("concepts/heat=%+v", st)
	}
}

func TestDecodeDiffArrayAndMap(t *testing.T) {
	arr := json.RawMessage(`[{"f12":"600036"},{"f12":"000001"}]`)
	rows, err := decodeDiff(arr)
	if err != nil || len(rows) != 2 {
		t.Fatalf("array rows=%d err=%v", len(rows), err)
	}
	obj := json.RawMessage(`{"1":{"f12":"000001"},"0":{"f12":"600036"}}`)
	rows, err = decodeDiff(obj)
	if err != nil || len(rows) != 2 || textValue(rows[0]["f12"]) != "600036" {
		t.Fatalf("map rows=%+v err=%v", rows, err)
	}
}

func TestClientListAgainstStub(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/qt/clist/get" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"total":5935,"diff":[{"f2":10.5,"f3":2.1,"f5":100,"f6":1230000,"f12":"600036","f13":1,"f14":"招商银行","f15":10.6,"f16":10.2,"f18":10.3,"f100":"银行","f103":"大金融"}]}}`))
	}))
	defer srv.Close()
	c := NewClientWithBase(srv.URL)
	page, err := c.List(context.Background(), universeFS, "f3", 1, 1, 100)
	if err != nil || page.Total != 5935 || len(page.Rows) != 1 {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	if page.Rows[0].Code != "sh600036" || page.Rows[0].Industry != "银行" {
		t.Fatalf("row=%+v", page.Rows[0])
	}
}

func TestAggregateSectorsAverage(t *testing.T) {
	rows := []Stock{
		{Code: "sh600036", Name: "招商银行", Industry: "银行", Pct: 1, Amount: 10, Price: 10},
		{Code: "sh601318", Name: "中国平安", Industry: "银行", Pct: -1, Amount: 20, Price: 10},
	}
	out := aggregateSectors(rows, "industry")
	if len(out) != 1 || out[0].Count != 2 || out[0].Pct != 0 {
		t.Fatalf("out=%+v", out)
	}
	if out[0].Up != 1 || out[0].Down != 1 || out[0].Leader != "招商银行" {
		t.Fatalf("out=%+v", out)
	}
}

func TestLiveEastmoney(t *testing.T) {
	if os.Getenv("AIGULING_LIVE_TEST") != "1" {
		t.Skip("set AIGULING_LIVE_TEST=1 to run live network test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	c := NewClient()
	page, err := c.List(ctx, universeFS, "f3", 1, 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total < 5000 || len(page.Rows) == 0 {
		t.Fatalf("total=%d rows=%d", page.Total, len(page.Rows))
	}
	idxs, err := c.Indexes(ctx)
	if err != nil || len(idxs) != 6 {
		t.Fatalf("indexes=%d err=%v", len(idxs), err)
	}
	secs, err := c.Sectors(ctx, "industry")
	if err != nil || len(secs) == 0 {
		t.Fatalf("sectors=%d err=%v", len(secs), err)
	}
	t.Logf("source=%s first=%s %.2f%%", c.SourceName(), page.Rows[0].Name, page.Rows[0].Pct)
}

func TestLiveSnapshot(t *testing.T) {
	if os.Getenv("AIGULING_LIVE_TEST") != "1" {
		t.Skip("set AIGULING_LIVE_TEST=1 to run live network test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	svc := NewServiceWithSource(nil, NewClient())
	snap, err := svc.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Universe < 5000 || len(snap.ByCode) == 0 {
		t.Fatalf("universe=%d byCode=%d", snap.Universe, len(snap.ByCode))
	}
	t.Logf("source=%s universe=%d up=%d down=%d amount=%.0f", snap.Source, snap.Universe, snap.Breadth.Up, snap.Breadth.Down, snap.Liquidity.Amount)
}
