package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"aiguling/pkg/f10"
	"aiguling/pkg/store"
)

func newF10Fixture(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/data/v1/get", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		switch r.URL.Query().Get("reportName") {
		case "RPT_F10_FINANCE_MAINFINADATA":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"REPORT_DATE":"2026-09-30 00:00:00","REPORT_DATE_NAME":"2026三季报","EPSJB":51.53,
				 "TOTALOPERATEREVE":133283652508.95,"TOTALOPERATEREVETZ":1.82,"PARENTNETPROFIT":64467425981.95,
				 "PARENTNETPROFITTZ":-0.25,"ROEJQ":24.47,"XSMLL":89.58,"XSJLL":50.94,"ZCFZL":11.90}]}}`))
		case "RPT_F10_EH_HOLDERS":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"END_DATE":"2026-09-30 00:00:00","HOLDER_RANK":1,"HOLDER_NAME":"中国贵州茅台酒厂(集团)有限责任公司",
				 "HOLD_NUM":681282935,"HOLD_NUM_RATIO":54.5,"HOLD_NUM_CHANGE":"不变","HOLDER_TYPE":"其它",
				 "HOLDER_MARKET_CAP":857476327649.7}]}}`))
		case "RPT_HOLDERNUMLATEST":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"END_DATE":"2026-09-30 00:00:00","HOLDER_NUM":278364,"PRE_HOLDER_NUM":296404,
				 "HOLDER_NUM_CHANGE":-18040,"HOLDER_NUM_RATIO":-6.086,"AVG_MARKET_CAP":5652231.27,
				 "AVG_HOLD_NUM":4490.82,"CLOSE_PRICE":1258.62}]}}`))
		case "RPT_F10_BASIC_ORGINFO":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"ORG_NAME":"贵州茅台酒股份有限公司","EM2016":"食品饮料-饮料-白酒","CHAIRMAN":"陈华"}]}}`))
		case "RPT_F10_FN_MAINOP":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"REPORT_DATE":"2026-09-30 00:00:00","MAINOP_TYPE":"3","ITEM_NAME":"国内",
				 "MAIN_BUSINESS_INCOME":129252586100,"MBI_RATIO":0.9869}]}}`))
		default:
			_, _ = w.Write([]byte(`{"code":0,"success":false,"message":"unknown report"}`))
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &hits
}

func newF10TestApp(t *testing.T, srv *httptest.Server) *app {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "f10.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &app{
		db:    db,
		f10:   f10.New(f10.WithDatacenterBase(srv.URL), f10.WithHTTPClient(srv.Client())),
		f10Mu: &sync.Map{},
	}
}

func TestHandleMarketF10AggregatesAndCaches(t *testing.T) {
	srv, hits := newF10Fixture(t)
	a := newF10TestApp(t, srv)

	rec := httptest.NewRecorder()
	a.handleMarketF10(rec, httptest.NewRequest(http.MethodGet, "/api/market/f10?code=600519", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["code"] != "sh600519" {
		t.Fatalf("code should be normalized, got %v", got["code"])
	}
	if fin, ok := got["financial"].([]any); !ok || len(fin) != 1 {
		t.Fatalf("financial missing: %v", got["financial"])
	}
	if holders, ok := got["holders"].([]any); !ok || len(holders) != 1 {
		t.Fatalf("holders missing: %v", got["holders"])
	}
	if _, ok := got["holder_count"].(map[string]any); !ok {
		t.Fatalf("holder_count missing: %v", got["holder_count"])
	}
	if _, ok := got["org"].(map[string]any); !ok {
		t.Fatalf("org missing: %v", got["org"])
	}
	if _, ok := got["main_op"].([]any); !ok {
		t.Fatalf("main_op missing: %v", got["main_op"])
	}
	if _, ok := got["partial"]; ok {
		t.Fatalf("fresh fetch should not be partial: %v", got["errors"])
	}

	first := atomic.LoadInt32(hits)
	if first != int32(len(f10TTL)) {
		t.Fatalf("expected %d upstream calls, got %d", len(f10TTL), first)
	}

	rec2 := httptest.NewRecorder()
	a.handleMarketF10(rec2, httptest.NewRequest(http.MethodGet, "/api/market/f10?code=600519", nil))
	if atomic.LoadInt32(hits) != first {
		t.Fatalf("second call should hit cache, upstream calls %d -> %d", first, atomic.LoadInt32(hits))
	}
}

func TestHandleMarketF10DegradesWhenUpstreamDown(t *testing.T) {
	srv, _ := newF10Fixture(t)
	a := newF10TestApp(t, srv)
	srv.Close()

	rec := httptest.NewRecorder()
	a.handleMarketF10(rec, httptest.NewRequest(http.MethodGet, "/api/market/f10?code=000001", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("degraded response should stay 200, got %d", rec.Code)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["partial"] != true {
		t.Fatalf("expected partial=true, got %v", got)
	}
	errs, ok := got["errors"].(map[string]any)
	if !ok || len(errs) != len(f10TTL) {
		t.Fatalf("expected every sector to report an error, got %v", got["errors"])
	}
}

func TestHandleMarketF10RejectsEmptyCode(t *testing.T) {
	srv, _ := newF10Fixture(t)
	a := newF10TestApp(t, srv)
	rec := httptest.NewRecorder()
	a.handleMarketF10(rec, httptest.NewRequest(http.MethodGet, "/api/market/f10", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
