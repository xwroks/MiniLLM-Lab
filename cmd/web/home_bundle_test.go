package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"aiguling/pkg/advice"
	"aiguling/pkg/arena"
	"aiguling/pkg/auth"
	"aiguling/pkg/autopilot"
	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/engine"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// homeTestSections 是 /api/home 约定的九个业务段。
var homeTestSections = []string{
	"ledger", "watchlist", "indexes", "rank", "tasks", "advice", "autopilot", "trace", "trades",
}

type homeTestEnv struct {
	app    *app
	db     *store.DB
	tokens *auth.TokenManager
	u1     int64
	u2     int64
}

func newHomeTestEnv(t *testing.T) *homeTestEnv {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "home_bundle.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	u1, err := db.CreateUser("home_bundle_u1", "h", "s", "首页用户一", "a0", "member")
	if err != nil {
		t.Fatalf("CreateUser u1: %v", err)
	}
	u2, err := db.CreateUser("home_bundle_u2", "h", "s", "首页用户二", "a0", "member")
	if err != nil {
		t.Fatalf("CreateUser u2: %v", err)
	}
	seedHomeTestUser(t, db, u1.ID, "sh600036", "home-u1-secret-trace")
	seedHomeTestUser(t, db, u2.ID, "sz000001", "home-u2-secret-trace")

	cfg := config.DefaultConfig()
	gw := gateway.New()
	mgr := engine.New(cfg, gw, db)
	tm := auth.NewTokenManager("home-bundle-test", 8)
	tm.SetVersionResolver(db.TokenVersion)
	a := &app{
		mu: &sync.Mutex{}, cfgMu: &sync.RWMutex{}, cfg: &cfg,
		metaMu: &sync.Mutex{}, userLocks: &sync.Map{},
		mgr: mgr, db: db, tokens: tm,
		elig: eligibility.NewService(db), scopeCache: &sync.Map{},
		arena: arena.New(db, gw, cfg), autopilot: autopilot.New(db), adviceSvc: advice.New(db),
		quotesFn: func(codes []string) (map[string]map[string]any, error) {
			out := make(map[string]map[string]any, len(codes))
			for _, c := range codes {
				out[c] = map[string]any{
					"code": c, "name": homeTestQuoteName(c), "price": 12.5,
					"change": 0.1, "change_pct": 0.81, "open": 12.3, "high": 12.6,
					"low": 12.1, "volume": 1000.0, "amount": 1250000.0, "time": "15:00:00",
				}
			}
			return out, nil
		},
	}
	return &homeTestEnv{app: a, db: db, tokens: tm, u1: u1.ID, u2: u2.ID}
}

func homeTestQuoteName(code string) string {
	switch code {
	case "sh000001":
		return "上证指数"
	case "sz399001":
		return "深证成指"
	case "sz399006":
		return "创业板指"
	case "sh600036":
		return "招商银行"
	case "sz000001":
		return "平安银行"
	default:
		return "测试股" + code
	}
}

func seedHomeTestUser(t *testing.T, db *store.DB, uid int64, code, traceSummary string) {
	t.Helper()
	if err := db.ReplaceWatchlist(uid, []string{code}); err != nil {
		t.Fatalf("ReplaceWatchlist: %v", err)
	}
	if err := db.MarkWatchlistInitialized(uid); err != nil {
		t.Fatalf("MarkWatchlistInitialized: %v", err)
	}
	us := db.User(uid)
	acct, err := us.LoadAccount()
	if err != nil {
		t.Fatalf("LoadAccount: %v", err)
	}
	if acct == nil {
		acct = &model.Account{Positions: []model.Position{}}
	}
	tr := model.Trade{Code: code, Name: homeTestQuoteName(code), Side: "buy", Shares: 100, Price: 10, Amount: 1000, Time: time.Now()}
	if err := us.CommitTrade(acct, []model.Trade{tr}); err != nil {
		t.Fatalf("CommitTrade: %v", err)
	}
	if err := db.AppendAITrace(&model.AITrace{
		UserID: uid, Date: time.Now().Format("2006-01-02"), Model: "home-test", Mode: "advise",
		Summary: traceSummary, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("AppendAITrace: %v", err)
	}
}

func (e *homeTestEnv) do(t *testing.T, uid int64, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	h := e.app.authGuard(http.HandlerFunc(e.app.routeAPI(path)))
	req := httptest.NewRequest(method, "http://example.test"+path, nil)
	if uid > 0 {
		req.AddCookie(&http.Cookie{Name: playerCookie, Value: e.tokens.Issue(uid)})
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

func decodeHomeJSON(t *testing.T, raw []byte) map[string]json.RawMessage {
	t.Helper()
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode JSON: %v (%s)", err, raw)
	}
	return out
}

func canonicalJSON(t *testing.T, raw []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("canonical JSON: %v (%s)", err, raw)
	}
	return v
}

// TestHomeBundleShapeMatchesIndependentEndpoints 验证九个段与独立接口 JSON 形状一致，且 tasks 的 GET 奖励逻辑保持。
func TestHomeBundleShapeMatchesIndependentEndpoints(t *testing.T) {
	env := newHomeTestEnv(t)
	rec := env.do(t, env.u1, http.MethodGet, "/api/home")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/home status=%d body=%s", rec.Code, rec.Body.String())
	}
	home := decodeHomeJSON(t, rec.Body.Bytes())
	var ok bool
	if err := json.Unmarshal(home["ok"], &ok); err != nil || !ok {
		t.Fatalf("home ok=%v err=%v", ok, err)
	}
	var errs map[string]string
	if err := json.Unmarshal(home["errors"], &errs); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("正常路径不应有 errors: %v", errs)
	}
	for _, key := range homeTestSections {
		raw, exists := home[key]
		if !exists || string(raw) == "null" {
			t.Fatalf("home.%s 缺失或为 null: %s", key, raw)
		}
	}

	endpoints := map[string]string{
		"ledger":    "/api/ledger",
		"watchlist": "/api/watchlist",
		"indexes":   "/api/indexes",
		"rank":      "/api/rank",
		"tasks":     "/api/me/tasks",
		"advice":    "/api/advice",
		"autopilot": "/api/me/autopilot",
		"trace":     "/api/trace",
		"trades":    "/api/trades",
	}
	for key, path := range endpoints {
		ind := env.do(t, env.u1, http.MethodGet, path)
		if ind.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d body=%s", path, ind.Code, ind.Body.String())
		}
		got := canonicalJSON(t, home[key])
		want := canonicalJSON(t, ind.Body.Bytes())
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("home.%s 与 %s 形状/内容不一致\nhome=%s\nsolo=%s", key, path, home[key], ind.Body.String())
		}
	}

	// tasks GET 的奖励副作用沿用原逻辑：当日已成交时 trade 任务应完成并产生 daily_xp。
	var tasks struct {
		Tasks []struct {
			Key  string `json:"key"`
			Done bool   `json:"done"`
		} `json:"tasks"`
		DailyXP int `json:"daily_xp"`
	}
	if err := json.Unmarshal(home["tasks"], &tasks); err != nil {
		t.Fatalf("decode tasks: %v", err)
	}
	foundTrade := false
	for _, tk := range tasks.Tasks {
		if tk.Key == "trade" {
			foundTrade = tk.Done
		}
	}
	if !foundTrade || tasks.DailyXP <= 0 {
		t.Fatalf("tasks GET 奖励副作用丢失：trade_done=%v daily_xp=%d payload=%s", foundTrade, tasks.DailyXP, home["tasks"])
	}
}

// TestHomeBundleUserIsolationAuthAndConcurrency 验证鉴权、用户隔离、并发请求下的数据隔离与 POST 方法拒绝。
func TestHomeBundleUserIsolationAuthAndConcurrency(t *testing.T) {
	env := newHomeTestEnv(t)

	unauth := env.do(t, 0, http.MethodGet, "/api/home")
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("未登录 /api/home status=%d, want 401", unauth.Code)
	}

	rec1 := env.do(t, env.u1, http.MethodGet, "/api/home")
	rec2 := env.do(t, env.u2, http.MethodGet, "/api/home")
	if rec1.Code != http.StatusOK || rec2.Code != http.StatusOK {
		t.Fatalf("home status u1=%d u2=%d", rec1.Code, rec2.Code)
	}
	body1, body2 := rec1.Body.String(), rec2.Body.String()
	for _, want := range []string{"sh600036", "home-u1-secret-trace"} {
		if !strings.Contains(body1, want) {
			t.Fatalf("用户一首页缺少自己的数据 %q", want)
		}
	}
	for _, want := range []string{"sz000001", "home-u2-secret-trace"} {
		if !strings.Contains(body2, want) {
			t.Fatalf("用户二首页缺少自己的数据 %q", want)
		}
	}
	for _, leak := range []string{"sz000001", "home-u2-secret-trace"} {
		if strings.Contains(body1, leak) {
			t.Fatalf("用户一首页泄漏用户二数据 %q", leak)
		}
	}
	for _, leak := range []string{"sh600036", "home-u1-secret-trace"} {
		if strings.Contains(body2, leak) {
			t.Fatalf("用户二首页泄漏用户一数据 %q", leak)
		}
	}

	// POST 不允许聚合，避免误当写接口。
	post := env.do(t, env.u1, http.MethodPost, "/api/home")
	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/home status=%d, want 405", post.Code)
	}

	// 并发请求：两个用户各自独立鉴权，不应串数据。
	type outcome struct {
		uid  int64
		body string
		code int
		err  error
	}
	results := make(chan outcome, 12)
	var wg sync.WaitGroup
	for _, uid := range []int64{env.u1, env.u2} {
		for i := 0; i < 4; i++ {
			uid := uid
			wg.Add(1)
			go func() {
				defer wg.Done()
				h := env.app.authGuard(http.HandlerFunc(env.app.routeAPI("/api/home")))
				req := httptest.NewRequest(http.MethodGet, "http://example.test/api/home", nil)
				req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(uid)})
				rec := httptest.NewRecorder()
				h(rec, req)
				results <- outcome{uid: uid, body: rec.Body.String(), code: rec.Code}
			}()
		}
	}
	wg.Wait()
	close(results)
	for res := range results {
		if res.code != http.StatusOK {
			t.Fatalf("并发 /api/home uid=%d status=%d body=%s", res.uid, res.code, res.body)
		}
		own, other := "sh600036", "sz000001"
		if res.uid == env.u2 {
			own, other = other, own
		}
		if !strings.Contains(res.body, own) || strings.Contains(res.body, other) {
			t.Fatalf("并发隔离失败 uid=%d own=%s body=%s", res.uid, own, res.body)
		}
	}
}

// TestHomeBundlePartialFailureKeepsOtherSections 验证单段失败时输出 null + errors，其余段仍成功。
func TestHomeBundlePartialFailureKeepsOtherSections(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.quotesFn = func([]string) (map[string]map[string]any, error) {
		return nil, fmt.Errorf("行情源不可用")
	}
	rec := env.do(t, env.u1, http.MethodGet, "/api/home")
	if rec.Code != http.StatusOK {
		t.Fatalf("partial failure /api/home status=%d body=%s", rec.Code, rec.Body.String())
	}
	home := decodeHomeJSON(t, rec.Body.Bytes())
	if string(home["indexes"]) != "null" {
		t.Fatalf("indexes 失败时应为 null，实际 %s", home["indexes"])
	}
	var errs map[string]string
	if err := json.Unmarshal(home["errors"], &errs); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	if msg := errs["indexes"]; !strings.Contains(msg, "指数获取失败: 行情源不可用") {
		t.Fatalf("errors.indexes=%q", msg)
	}
	for _, key := range []string{"ledger", "watchlist", "rank", "tasks", "advice", "autopilot", "trace", "trades"} {
		if _, bad := errs[key]; bad {
			t.Fatalf("单段失败不应污染 %s：%v", key, errs)
		}
		if raw := home[key]; len(raw) == 0 || string(raw) == "null" {
			t.Fatalf("单段失败不应影响 %s：%s", key, raw)
		}
	}

	// 独立接口保持原有错误形状。
	ind := env.do(t, env.u1, http.MethodGet, "/api/indexes")
	var errPayload map[string]any
	if err := json.Unmarshal(ind.Body.Bytes(), &errPayload); err != nil {
		t.Fatalf("decode /api/indexes error: %v", err)
	}
	if msg, _ := errPayload["error"].(string); !strings.Contains(msg, "指数获取失败: 行情源不可用") {
		t.Fatalf("/api/indexes 错误形状变化：%s", ind.Body.String())
	}
}
