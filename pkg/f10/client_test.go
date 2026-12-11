package f10

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T) (*Client, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/data/v1/get", func(w http.ResponseWriter, r *http.Request) {
		report := r.URL.Query().Get("reportName")
		switch report {
		case "RPT_F10_FINANCE_MAINFINADATA":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"REPORT_DATE":"2026-09-30 00:00:00","REPORT_DATE_NAME":"2026三季报","EPSJB":51.53,"BPS":216.95,
				 "TOTALOPERATEREVE":133283652508.95,"TOTALOPERATEREVETZ":1.82,"PARENTNETPROFIT":64467425981.95,
				 "PARENTNETPROFITTZ":-0.25,"KCFJCXSYJLR":64324824599.18,"ROEJQ":24.47,"XSMLL":89.58,"XSJLL":50.94,
				 "ZCFZL":11.90,"MGJYXJJE":67.24,"TOTAL_ASSETS_PK":318304891882.72,"TOTAL_EQUITY_PK":280421617022.85,
				 "TOTAL_SHARE":1250081601}]}}`))
		case "RPT_F10_EH_HOLDERS", "RPT_F10_EH_FREEHOLDERS":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"END_DATE":"2026-09-30 00:00:00","HOLDER_RANK":1,"HOLDER_NAME":"中国贵州茅台酒厂(集团)有限责任公司",
				 "HOLD_NUM":681282935,"HOLD_NUM_RATIO":54.5,"FREE_HOLDNUM_RATIO":54.4991,"HOLD_NUM_CHANGE":"不变",
				 "HOLDER_TYPE":"其它","HOLDER_MARKET_CAP":857476327649.7},
				{"END_DATE":"2026-06-30 00:00:00","HOLDER_RANK":1,"HOLDER_NAME":"中国贵州茅台酒厂(集团)有限责任公司",
				 "HOLD_NUM":681282935,"HOLD_NUM_RATIO":54.5,"FREE_HOLDNUM_RATIO":54.4991,"HOLD_NUM_CHANGE":"不变",
				 "HOLDER_TYPE":"其它","HOLDER_MARKET_CAP":800000000000}]}}`))
		case "RPT_HOLDERNUMLATEST":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"END_DATE":"2026-09-30 00:00:00","HOLDER_NUM":278364,"PRE_HOLDER_NUM":296404,"HOLDER_NUM_CHANGE":-18040,
				 "HOLDER_NUM_RATIO":-6.086,"AVG_MARKET_CAP":5652231.27,"AVG_HOLD_NUM":4490.82,"CLOSE_PRICE":1258.62}]}}`))
		case "RPT_F10_BASIC_ORGINFO":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"ORG_NAME":"贵州茅台酒股份有限公司","ORG_NAME_EN":"Kweichow Moutai Co.,Ltd.","FORMERNAME":"贵州茅台→G茅台",
				 "EM2016":"食品饮料-饮料-白酒","INDUSTRYCSRC1":"制造业-酒、饮料和精制茶制造业","CHAIRMAN":"陈华",
				 "LEGAL_PERSON":"陈华","SECRETARY":"余思明","ORG_TEL":"0851-22386002","ORG_EMAIL":"mtdm@moutaichina.com",
				 "ORG_WEB":"www.moutaichina.com","ADDRESS":"贵州省仁怀市茅台镇","REG_ADDRESS":"贵州省仁怀市茅台镇"}]}}`))
		case "RPT_F10_FN_MAINOP":
			_, _ = w.Write([]byte(`{"code":0,"success":true,"result":{"data":[
				{"REPORT_DATE":"2026-09-30 00:00:00","MAINOP_TYPE":"3","ITEM_NAME":"国内",
				 "MAIN_BUSINESS_INCOME":129252586100,"MBI_RATIO":0.9869,"GROSS_RPOFIT_RATIO":null},
				{"REPORT_DATE":"2026-06-30 00:00:00","MAINOP_TYPE":"3","ITEM_NAME":"国内",
				 "MAIN_BUSINESS_INCOME":90000000000,"MBI_RATIO":0.98,"GROSS_RPOFIT_RATIO":null}]}}`))
		default:
			_, _ = w.Write([]byte(`{"code":0,"success":false,"message":"unknown report"}`))
		}
	})
	mux.HandleFunc("/api/qt/clist/get", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fs") != "b:BK0475" {
			_, _ = w.Write([]byte(`{"data":null}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"total":30,"diff":[
			{"f12":"600519","f14":"贵州茅台","f2":"1258.62","f3":"1.40","f20":"1573377704650","f9":"22.1","f23":"5.8"},
			{"f12":"000858","f14":"五粮液","f2":"-","f3":null,"f20":"0","f9":0,"f23":0}]}}`))
	})
	mux.HandleFunc("/api/qt/stock/kline/get", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"klines":["2026-11-02,3638.03","2026-11-03,3608.10","2026-11-04,3686.17"]}}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c := New(
		WithDatacenterBase(srv.URL),
		WithPush2Base(srv.URL),
		WithPush2HistBase(srv.URL),
		WithHTTPClient(srv.Client()),
	)
	return c, srv
}

func TestSecucode(t *testing.T) {
	cases := map[string]string{
		"600519":    "600519.SH",
		"sh600519":  "600519.SH",
		"600519.SH": "600519.SH",
		"000001":    "000001.SZ",
		"sz000001":  "000001.SZ",
		"300750":    "300750.SZ",
		"830799":    "830799.BJ",
		"bj830799":  "830799.BJ",
	}
	for in, want := range cases {
		got, err := secucode(in)
		if err != nil {
			t.Fatalf("secucode(%q) error: %v", in, err)
		}
		if got != want {
			t.Fatalf("secucode(%q)=%q, want %q", in, got, want)
		}
	}
	if _, err := secucode("12"); err == nil {
		t.Fatal("short code should fail")
	}
}

func TestFinancial(t *testing.T) {
	c, _ := newTestClient(t)
	reports, err := c.Financial(context.Background(), "sh600519", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 1 {
		t.Fatalf("expected 1 report, got %d", len(reports))
	}
	r := reports[0]
	if r.ReportDate != "2026-09-30" || r.ReportName != "2026三季报" {
		t.Fatalf("bad report meta: %+v", r)
	}
	if r.EPS != 51.53 || r.ROE != 24.47 || r.GrossMargin != 89.58 {
		t.Fatalf("bad core metrics: %+v", r)
	}
	if r.Revenue != 133283652508.95 || r.TotalShare != 1250081601 {
		t.Fatalf("bad scale metrics: %+v", r)
	}
}

func TestHolders(t *testing.T) {
	c, _ := newTestClient(t)
	top, err := c.TopHolders(context.Background(), "600519")
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 1 || top[0].Rank != 1 || top[0].HoldRatio != 54.5 {
		t.Fatalf("bad top holders: %+v", top)
	}
	free, err := c.FreeHolders(context.Background(), "600519")
	if err != nil {
		t.Fatal(err)
	}
	if len(free) != 1 || free[0].HoldRatio != 54.4991 {
		t.Fatalf("free holders should use FREE_HOLDNUM_RATIO: %+v", free)
	}
}

func TestHolderCountAndOrgInfo(t *testing.T) {
	c, _ := newTestClient(t)
	hc, err := c.HolderCount(context.Background(), "600519")
	if err != nil {
		t.Fatal(err)
	}
	if hc.HolderNum != 278364 || hc.Change != -18040 || hc.EndDate != "2026-09-30" {
		t.Fatalf("bad holder count: %+v", hc)
	}

	org, err := c.OrgInfo(context.Background(), "600519")
	if err != nil {
		t.Fatal(err)
	}
	if org.Name == "" || org.Industry != "食品饮料-饮料-白酒" || org.Chairman != "陈华" {
		t.Fatalf("bad org info: %+v", org)
	}
}

func TestMainOp(t *testing.T) {
	c, _ := newTestClient(t)
	ops, err := c.MainOp(context.Background(), "600519")
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 1 || ops[0].ItemName != "国内" || ops[0].Income != 129252586100 {
		t.Fatalf("bad main op: %+v", ops)
	}
}

func TestBoardMembers(t *testing.T) {
	c, _ := newTestClient(t)
	page, err := c.BoardMembers(context.Background(), "bk0475", 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 30 || len(page.Members) != 2 {
		t.Fatalf("bad board page: %+v", page)
	}
	if page.Members[0].Code != "sh600519" || page.Members[0].Price != 1258.62 {
		t.Fatalf("bad member mapping: %+v", page.Members[0])
	}
	if page.Members[1].Price != 0 {
		t.Fatalf("dash placeholder should decode as 0, got %v", page.Members[1].Price)
	}
	if _, err := c.BoardMembers(context.Background(), "600519", 1, 10); err == nil {
		t.Fatal("invalid board code should fail fast")
	}
}

func TestTradeDates(t *testing.T) {
	c, _ := newTestClient(t)
	dates, err := c.TradeDates(context.Background(), "2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 3 || dates[0] != "2026-11-02" || dates[2] != "2026-11-04" {
		t.Fatalf("bad trade dates: %+v", dates)
	}
	if _, err := c.TradeDates(context.Background(), "2026/11/01", "2026-11-30"); err == nil {
		t.Fatal("invalid date format should fail")
	}
}
