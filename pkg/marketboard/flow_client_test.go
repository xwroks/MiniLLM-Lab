package marketboard

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func flowTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/qt/stock/fflow/kline/get" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Query().Get("secid") {
		case "1.600000":
			fmt.Fprint(w, `{"data":{"klines":["2026-12-10 15:00,27135541.0,1617460.0,-28752999.0,17613220.0,9522321.0"]}}`)
		case "1.000001":
			fmt.Fprint(w, `{"data":{"klines":["2026-12-10 15:00,11679066341.0,-2022879765.0,-9656186695.0,5430396688.0,6248669653.0"]}}`)
		case "0.399001":
			fmt.Fprint(w, `{"data":{"klines":["2026-12-10 15:00,11364032819.0,-2106651822.0,-9257381703.0,-151432665.0,11515465484.0"]}}`)
		default:
			fmt.Fprint(w, `{"data":{"klines":[]}}`)
		}
	}))
}

func TestStockFlowParsesKline(t *testing.T) {
	srv := flowTestServer(t)
	defer srv.Close()
	c := NewClientWithBase(srv.URL)
	f, err := c.StockFlow(context.Background(), "sh600000")
	if err != nil {
		t.Fatalf("StockFlow 失败：%v", err)
	}
	if f.Main != 27135541 || f.Small != 1617460 || f.Mid != -28752999 || f.Big != 17613220 || f.Super != 9522321 {
		t.Fatalf("分档解析错误：%+v", f)
	}
	if f.Big+f.Super != f.Main {
		t.Fatalf("主力应等于大单+超大单：%v vs %v", f.Main, f.Big+f.Super)
	}
}

func TestStockFlowRejectsUnsupportedCode(t *testing.T) {
	c := NewClientWithBase("http://127.0.0.1:1")
	if _, err := c.StockFlow(context.Background(), "bj920000"); err == nil {
		t.Fatal("北交所代码应返回不支持，而不是发请求")
	}
}

func TestMarketFlowSumsBothMarkets(t *testing.T) {
	srv := flowTestServer(t)
	defer srv.Close()
	c := NewClientWithBase(srv.URL)
	f, err := c.MarketFlow(context.Background())
	if err != nil {
		t.Fatalf("MarketFlow 失败：%v", err)
	}
	want := 11679066341.0 + 11364032819.0
	if f.Main != want {
		t.Fatalf("沪深主力应相加：%v，实际 %v", want, f.Main)
	}
	if f.Scope == "" {
		t.Fatal("大盘口径必须带 scope 标注")
	}
}

// TestServiceStockFlowFallsBack 单票资金流只缓存一份，且换手额会重算占比。
func TestServiceStockFlowFallsBack(t *testing.T) {
	srv := flowTestServer(t)
	defer srv.Close()
	c := NewClientWithBase(srv.URL)
	svc := NewServiceWithSource(nil, c)
	f := svc.StockFlow(context.Background(), "sh600000", 1e9, nil)
	if f == nil || f.Main != 27135541 {
		t.Fatalf("应拿到单票资金流，实际 %+v", f)
	}
	if f.MainRatio < 2.71 || f.MainRatio > 2.72 {
		t.Fatalf("占比应按成交额重算约 2.71%%，实际 %v", f.MainRatio)
	}
	if f.Scope != "" {
		t.Fatalf("个股口径不应带 scope，实际 %q", f.Scope)
	}
	// 缓存命中：换一个成交额重算，不应再发请求。
	f2 := svc.StockFlow(context.Background(), "sh600000", 5e8, nil)
	if f2 == nil || f2.MainRatio < 5.42 || f2.MainRatio > 5.43 {
		t.Fatalf("缓存命中后应按新成交额重算，实际 %+v", f2)
	}
}
