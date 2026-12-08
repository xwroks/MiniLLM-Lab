package main

import (
	"aiguling/pkg/advice"
	"aiguling/pkg/arena"
	"aiguling/pkg/auth"
	"aiguling/pkg/autopilot"
	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/engine"
	"aiguling/pkg/gateway"
	"aiguling/pkg/loop"
	"aiguling/pkg/marketboard"
	"aiguling/pkg/model"
	"aiguling/pkg/news"
	"aiguling/pkg/notify"
	"aiguling/pkg/store"
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const appVersion = "4.14.0"

type syncGate struct {
	mu      sync.Mutex
	running bool
}

type newsCache struct {
	mu     sync.Mutex
	at     time.Time
	key    string // 请求的偏好来源；不同偏好分开缓存，避免互相顶掉
	source string // 实际命中的来源
	items  []model.NewsItem
}

type app struct {
	mu          *sync.Mutex // 每请求：authGuard 未替换前为全局锁；登录后指向该用户独立锁
	cfgMu       *sync.RWMutex
	cfgSaveMu   *sync.Mutex // 串行化 config.json 读改写
	metaMu      *sync.Mutex // lastAuto/lastPreopen/lastAdvice 等全局元数据
	adminMu     *sync.Mutex // 管理员变更操作串行化（最后管理员保护）
	settleMu    *sync.Mutex // 排行榜结算串行化
	syncState   *syncGate   // 行情同步 single-flight（跨请求共享）
	healthMu    *sync.Mutex // 来源探活串行化，避免自动/手动检查重叠
	newsCache   *newsCache  // 新闻缓存（跨请求共享，避免每请求复制失效）
	userLocks   *sync.Map
	mgr         *engine.Manager
	db          *store.DB
	cfg         *config.Config
	tokens      *auth.TokenManager
	adminTokens *auth.TokenManager
	adminLogin  *adminLoginLimiter
	login       *adminLoginLimiter
	startedAt   time.Time
	dbPath      string
	arena       *arena.Engine
	lastAuto    map[int64]time.Time // 每用户上次自动执行时间
	lastPreopen map[int64]time.Time // 每用户上次盘前分析时间
	autopilot   *autopilot.Controller
	adviceSvc   *advice.Service
	lastAdvice  map[int64]time.Time // 每用户上次建议生成时间
	market      *marketboard.Service
	elig        *eligibility.Service

	// 以下为「每请求」视图，由 authGuard 按当前登录用户填充
	uid      int64
	username string
	l        *loop.Loop
	store    store.Store
	acct     *model.Account
	cache    *gateway.Gateway
	trades   []model.Trade
	user     *model.User
	scope    *eligibility.Scope
}

func main() {
	ctx := context.Background()
	cfg, err := config.Load("config.json")
	if err != nil {
		if os.IsNotExist(err) {
			cfg = config.DefaultConfig()
			if err := config.Save("config.json", cfg); err != nil {
				log.Fatalf("写入默认配置失败: %v", err)
			}
		} else {
			// 配置解析失败时绝不覆盖原文件，避免把管理员口令和 API Key 冲掉。
			log.Fatalf("配置文件解析失败，已拒绝启动以免覆盖原配置: %v", err)
		}
	}
	config.SetGlobal(cfg)

	cache := gateway.New()
	db, err := store.OpenSQLite("data/aiguling.db")
	if err != nil {
		log.Fatalf("SQLite 存储初始化失败: %v", err)
	}
	defer db.Close()
	// 旧 JSON 数据自动迁移到 SQLite（仅首次）
	store.MigrateJSONToSQLite(db, "data")
	// 历史 AI 失败补写进专用日志表（幂等）
	db.BackfillTraceLogs()
	// 仅补齐空股票名称，不覆盖后台手工维护值
	db.BackfillStockNames(stockNames)

	// 新安装不再使用 admin/admin123：首次启动生成随机管理员密码，
	// 同时落盘到 data/INITIAL_ADMIN_PASSWORD.txt（0600），登录后应立即修改。
	if db.CountUsers() == 0 {
		pass := strings.TrimSpace(os.Getenv("AIGULING_ADMIN_PASSWORD"))
		if pass == "" {
			buf := make([]byte, 12)
			if _, err := rand.Read(buf); err == nil {
				pass = hex.EncodeToString(buf)
			}
		}
		if pass == "" {
			log.Fatalf("无法生成初始管理员密码")
		}
		cfg.Auth.Username = "admin"
		cfg.Auth.Password = pass
		cfg.Auth.Accounts = []config.Account{{Username: "admin", Password: pass, Role: "admin", Enabled: true}}
		if err := config.Save("config.json", cfg); err != nil {
			log.Fatalf("保存初始管理员配置失败: %v", err)
		}
		_ = os.MkdirAll("data", 0700)
		_ = os.WriteFile("data/INITIAL_ADMIN_PASSWORD.txt", []byte("admin\n"+pass+"\n"), 0600)
		log.Printf("首次启动已生成管理员密码，见 data/INITIAL_ADMIN_PASSWORD.txt（登录后请立即修改）")
	}

	// 已有实例若仍使用默认口令，启动时自动轮换并写入 data/INITIAL_ADMIN_PASSWORD.txt。
	// 这是从 v4.1.0 默认 admin123 迁移到安全基线的必要动作。
	if db.CountUsers() > 0 {
		u, _ := db.GetUserByUsername(cfg.Auth.Username)
		if u != nil && auth.VerifyPassword("admin123", u.PasswordHash, u.Salt) {
			pass := strings.TrimSpace(os.Getenv("AIGULING_ADMIN_PASSWORD"))
			if pass == "" {
				buf := make([]byte, 12)
				_, _ = rand.Read(buf)
				pass = hex.EncodeToString(buf)
			}
			hash, salt := auth.HashPassword(pass)
			if err := db.UpdateUserPassword(u.ID, hash, salt); err == nil {
				cfg.Auth.Password = pass
				for i := range cfg.Auth.Accounts {
					if strings.EqualFold(cfg.Auth.Accounts[i].Username, u.Username) {
						cfg.Auth.Accounts[i].Password = pass
					}
				}
				_ = config.Save("config.json", cfg)
				_ = os.MkdirAll("data", 0700)
				_ = os.WriteFile("data/INITIAL_ADMIN_PASSWORD.txt", []byte("admin\n"+pass+"\n"), 0600)
				log.Printf("检测到默认管理员口令 admin123，已自动轮换；新密码见 data/INITIAL_ADMIN_PASSWORD.txt")
			}
		}
	}

	mgr := engine.New(cfg, cache, db)
	if err := mgr.EnsureAdmin(cfg.Auth.Username, cfg.Auth.Password); err != nil {
		log.Fatalf("初始化管理员失败: %v", err)
	}
	if err := db.PurgeAdminGameData(); err != nil {
		log.Printf("[隔离] 清理管理员游戏业务数据失败: %v", err)
	}
	// 账号密码以 SQLite 的加盐哈希为准，配置文件不再保留明文口令。
	scrubbed := false
	if cfg.Auth.Password != "" {
		cfg.Auth.Password = ""
		scrubbed = true
	}
	for i := range cfg.Auth.Accounts {
		if cfg.Auth.Accounts[i].Password != "" {
			cfg.Auth.Accounts[i].Password = ""
			scrubbed = true
		}
	}
	if scrubbed {
		_ = config.Save("config.json", cfg)
		config.SetGlobal(cfg)
	}

	secret := os.Getenv("AIGULING_SECRET")
	if secret == "" {
		secret = loadOrCreateSecret("data/token.key")
	}
	tokens := auth.NewTokenManager(secret, cfg.Auth.TokenTTLHours)
	adminTokens := auth.NewTokenManager(secret+"-admin-scope", cfg.Auth.TokenTTLHours)
	// 令牌版本存库：改密/禁用/重置后即使进程重启，旧令牌也不会复活。
	tokens.SetVersionResolver(db.TokenVersion)
	adminTokens.SetVersionResolver(db.TokenVersion)

	a := &app{
		mu: &sync.Mutex{}, cfgMu: &sync.RWMutex{}, cfgSaveMu: &sync.Mutex{},
		metaMu: &sync.Mutex{}, adminMu: &sync.Mutex{}, settleMu: &sync.Mutex{}, syncState: &syncGate{},
		healthMu:  &sync.Mutex{},
		newsCache: &newsCache{},
		userLocks: &sync.Map{},
		mgr:       mgr, db: db, cfg: &cfg, tokens: tokens,
		adminTokens: adminTokens, adminLogin: newAdminLoginLimiter(), login: newAdminLoginLimiter(),
		startedAt: time.Now(), dbPath: "data/aiguling.db",
		arena: arena.New(db, cache, cfg), lastAuto: map[int64]time.Time{},
		lastPreopen: map[int64]time.Time{},
		autopilot:   autopilot.New(db), adviceSvc: advice.New(db),
		lastAdvice: map[int64]time.Time{},
		market:     marketboard.NewService(db),
		elig:       eligibility.NewService(db),
	}
	a.market.Start(ctx)

	// 预加载 AI 自主模式用户，保证无人打开网页时也能持续盘前分析与开盘执行。
	a.loadAutoLoops()
	// 盘中自动执行调度（多用户，循环内检查各自模式与开关）
	go a.autoExecuteLoop(ctx)
	// 每日 15:05 排行榜结算
	go a.rankSettleLoop(ctx)
	// 每日 15:30 日线/交易日历落库
	go a.dataSyncLoop(ctx)
	// 数据来源自动健康检查（默认关闭，管理端开启后按间隔执行）
	go a.sourceHealthLoop(ctx)
	// 启动时后台补一次（不阻塞启动，复用 single-flight 防止与手动/定时同步重叠）
	go func() { time.Sleep(20 * time.Second); a.startSync() }()
	// 每日简报推送
	if cfg.Notify.Enabled && cfg.Notify.Schedule != "" {
		go a.notifyScheduleLoop(ctx)
		log.Printf("每日简报定时推送已启动（每日 %s 触发）", cfg.Notify.Schedule)
	}

	health := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","version":"` + appVersion + `","time":"` + time.Now().Format("2006-01-02 15:04:05") + `"}`))
	}

	// 玩家端口只注册玩家页面、玩家登录和玩家 API；管理端接口不在此暴露。
	playerMux := http.NewServeMux()
	playerMux.HandleFunc("/api/health", health)
	playerMux.HandleFunc("/", a.handleIndex)
	playerMux.HandleFunc("/api/login", a.handleLogin)
	playerMux.HandleFunc("/api/register", a.handleRegister)
	playerMux.HandleFunc("/api/session", a.handleSession)
	playerMux.HandleFunc("/api/logout", a.handleLogout)
	playerMux.HandleFunc("/api/sources/", a.authGuard(http.HandlerFunc(a.handleUserSources)))
	playerMux.HandleFunc("/api/market/", a.authGuard(http.HandlerFunc(a.handleMarket)))

	// 玩家 API：保留现有路径，使用玩家令牌。
	for _, p := range []string{
		"/api/data", "/api/preview", "/api/execute", "/api/fund", "/api/ledger",
		"/api/trade", "/api/trades", "/api/pool", "/api/news", "/api/brief",
		"/api/stats", "/api/withdraw", "/api/flows", "/api/kline", "/api/indexes",
		"/api/watchlist", "/api/orders", "/api/decisions", "/api/pnl", "/api/monthly",
		"/api/behavior", "/api/backtest", "/api/evolve", "/api/sectors",
		"/api/momentum", "/api/me", "/api/me/llm", "/api/me/mode", "/api/me/run-auto",
		"/api/me/mandate", "/api/me/autopilot", "/api/me/autopilot/runs", "/api/rank",
		"/api/advice", "/api/advice/stats", "/api/trace", "/api/logs", "/api/game",
		"/api/trade/preview", "/api/me/tasks",
		"/api/me/eligibility", "/api/me/eligibility/apply", "/api/me/eligibility/quiz",
	} {
		playerMux.HandleFunc(p, a.authGuard(http.HandlerFunc(a.routeAPI(p))))
	}
	playerMux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "接口不存在", "code": 404})
	})

	// 管理端口只注册管理页面、管理登录和管理 API；玩家交易接口不在此暴露。
	adminMux := http.NewServeMux()
	adminMux.HandleFunc("/api/health", health)
	adminMux.HandleFunc("/admin", a.handleAdminIndex)
	adminMux.HandleFunc("/admin/", a.handleAdminIndex)
	adminMux.HandleFunc("/api/admin/login", a.handleAdminLogin)
	adminMux.HandleFunc("/api/admin/session", a.handleAdminSession)
	adminMux.HandleFunc("/api/admin/logout", a.handleAdminLogout)
	adminMux.HandleFunc("/api/admin/v46/", a.adminAuthGuard(http.HandlerFunc(a.handleAdminV46)))
	adminMux.HandleFunc("/api/admin/sources/", a.adminAuthGuard(http.HandlerFunc(a.handleAdminSources)))
	adminMux.HandleFunc("/api/admin/eligibility/", a.adminAuthGuard(http.HandlerFunc(a.handleAdminEligibility)))

	// 管理 API：新路径使用管理令牌；旧路径暂留作兼容，但同样只接受管理令牌。
	for _, p := range []string{
		"/api/admin/users", "/api/admin/settle", "/api/admin/sync", "/api/admin/stats",
		"/api/admin/config", "/api/admin/config/default", "/api/admin/audit",
		"/api/admin/notify/test", "/api/admin/notify/history", "/api/admin/backup",
		"/api/admin/backup/download", "/api/admin/status", "/api/admin/reset",
		"/api/admin/ops/dashboard", "/api/admin/ops/market", "/api/admin/ops/trading",
		"/api/admin/ops/ai", "/api/admin/ops/rankings", "/api/admin/ops/audit",
		"/api/auth/users", "/api/config", "/api/config/default", "/api/audit",
		"/api/notify/test", "/api/notify/history", "/api/backup",
		"/api/backup/download", "/api/status", "/api/reset",
	} {
		adminMux.HandleFunc(p, a.adminAuthGuard(http.HandlerFunc(a.routeAPI(p))))
	}
	adminMux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "接口不存在", "code": 404})
	})

	port := os.Getenv("AIGULING_PORT")
	if port == "" {
		port = "8800"
	}
	adminPort := os.Getenv("AIGULING_ADMIN_PORT")
	if adminPort == "" {
		adminPort = "8900"
	}
	if port == adminPort {
		log.Fatalf("玩家端端口与管理端端口不能相同：%s", port)
	}
	// 默认只监听回环地址；远程部署必须显式设置 AIGULING_BIND，并自行配置 TLS/反代。
	bind := os.Getenv("AIGULING_BIND")
	if bind == "" {
		bind = "127.0.0.1"
	}
	adminBind := os.Getenv("AIGULING_ADMIN_BIND")
	if adminBind == "" {
		adminBind = bind
	}
	certFile, keyFile := os.Getenv("AIGULING_TLS_CERT"), os.Getenv("AIGULING_TLS_KEY")
	scheme := "http"
	if certFile != "" && keyFile != "" {
		scheme = "https"
	} else if bind != "127.0.0.1" && bind != "::1" && bind != "localhost" {
		log.Printf("⚠ 正在非回环地址上以明文 HTTP 监听；远程部署请设置 AIGULING_TLS_CERT/AIGULING_TLS_KEY 或使用 TLS 反向代理")
	}
	playerAddr := net.JoinHostPort(bind, port)
	adminAddr := net.JoinHostPort(adminBind, adminPort)

	// 玩家端口上的 /admin 只做跳转，不渲染管理页面。
	playerMux.HandleFunc("/admin", a.handleAdminRedirect(adminPort))
	playerMux.HandleFunc("/admin/", a.handleAdminRedirect(adminPort))
	// 管理端口根路径跳转到管理登录页。
	adminMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin", http.StatusFound)
	})

	log.Printf("AI股灵 v%s 玩家端 → %s://%s", appVersion, scheme, playerAddr)
	log.Printf("AI股灵 v%s 管理端 → %s://%s/admin", appVersion, scheme, adminAddr)
	log.Printf("资金上限：%.0f元 | 持仓约束：%d-%d只 | 候选池：%d只 | 会员：%d人 | LLM：%v",
		cfg.EffectiveGame().MaxCapital, cfg.EffectiveGame().MinPositions, cfg.EffectiveGame().MaxPositions, len(a.effectivePool()), db.CountMembers(), cfg.LLM.Enabled)
	playerSrv := newHTTPServer(playerAddr)
	playerSrv.Handler = playerMux
	adminSrv := newHTTPServer(adminAddr)
	adminSrv.Handler = adminMux
	errCh := make(chan error, 2)
	go func() { errCh <- a.listenAndServe(playerSrv, certFile, keyFile) }()
	go func() { errCh <- a.listenAndServe(adminSrv, certFile, keyFile) }()
	log.Fatal(<-errCh)
}

func newHTTPServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
}

// handleAdminRedirect 把误访问玩家端口的 /admin 请求引导到管理端独立端口。
func (a *app) handleAdminRedirect(adminPort string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if public := strings.TrimSpace(os.Getenv("AIGULING_ADMIN_PUBLIC_URL")); public != "" {
			http.Redirect(w, r, strings.TrimRight(public, "/")+"/admin", http.StatusFound)
			return
		}
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host == "" {
			host = "127.0.0.1"
		}
		scheme := "http"
		if requestSecure(r) {
			scheme = "https"
		}
		http.Redirect(w, r, scheme+"://"+net.JoinHostPort(host, adminPort)+"/admin", http.StatusFound)
	}
}

func (a *app) listenAndServe(srv *http.Server, certFile, keyFile string) error {
	if certFile != "" && keyFile != "" {
		return srv.ListenAndServeTLS(certFile, keyFile)
	}
	return srv.ListenAndServe()
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	// 浏览器只在 HTTPS 下接受 HSTS；HTTP 明文场景会被忽略，不影响本地调试。
	w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
}

func writeJSON(w http.ResponseWriter, v any) {
	setSecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

// requireAdmin 管理端接口统一守卫：除登录态外必须具有有效的 admin 角色。
func (a *app) requireAdmin(w http.ResponseWriter) bool {
	u, err := a.db.GetUserByID(a.uid)
	if err != nil || u == nil || u.Status != "active" || u.Role != "admin" {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "仅管理员可访问", "code": 403})
		return false
	}
	return true
}

// redactConfig 返回可安全下发的配置视图：密钥类字段只保留是否存在，不回传明文。
func redactConfig(c config.Config) config.Config {
	c = c.Clone()
	if c.LLM.APIKey != "" {
		c.LLM.APIKey = "******"
	}
	if c.WebSearch.APIKey != "" {
		c.WebSearch.APIKey = "******"
	}
	if c.Notify.Email.Password != "" {
		c.Notify.Email.Password = "******"
	}
	for i := range c.Auth.Accounts {
		if c.Auth.Accounts[i].Password != "" {
			c.Auth.Accounts[i].Password = "******"
		}
	}
	return c
}

// mergeConfigSecrets 保留前端未提交的密钥：空值或掩码不覆盖服务端现有值。
func mergeConfigSecrets(old, nc config.Config) config.Config {
	if nc.LLM.APIKey == "" || nc.LLM.APIKey == "******" {
		nc.LLM.APIKey = old.LLM.APIKey
	}
	if nc.WebSearch.APIKey == "" || nc.WebSearch.APIKey == "******" {
		nc.WebSearch.APIKey = old.WebSearch.APIKey
	}
	if nc.Notify.Email.Password == "" || nc.Notify.Email.Password == "******" {
		nc.Notify.Email.Password = old.Notify.Email.Password
	}
	oldPass := map[string]string{}
	for _, a := range old.Auth.Accounts {
		oldPass[a.Username] = a.Password
	}
	if nc.Auth.Password == "" || nc.Auth.Password == "******" {
		nc.Auth.Password = old.Auth.Password
	}
	for i := range nc.Auth.Accounts {
		if nc.Auth.Accounts[i].Password == "" || nc.Auth.Accounts[i].Password == "******" {
			nc.Auth.Accounts[i].Password = oldPass[nc.Auth.Accounts[i].Username]
		}
	}
	return nc
}

func renderPageTemplate(tpl string) string {
	html := strings.ReplaceAll(tpl, "{{VERSION}}", appVersion)
	html = strings.ReplaceAll(html, "{{UIKIT_CSS}}", uiKitCSS)
	html = strings.ReplaceAll(html, "{{UIKIT_JS}}", uiKitJS)
	html = strings.ReplaceAll(html, "{{MARKET_CSS}}", marketCSS)
	html = strings.ReplaceAll(html, "{{MARKET_HTML}}", marketHTML)
	html = strings.ReplaceAll(html, "{{MARKET_JS}}", marketJS)
	return html
}

func (a *app) handleIndex(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w)
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(renderPageTemplate(pageHTML)))
}

// loadAutoLoops 启动时预加载所有 AI 自主用户。
// RunningLoops 只包含已加载的引擎，若不预热，无人访问网页时自动循环看不到任何用户。
func (a *app) loadAutoLoops() {
	for _, u := range a.db.ListMembers() {
		if u.Status != "active" || u.Role == "admin" {
			continue
		}
		if a.db.LoadUserLLM(u.ID).Mode == "auto" {
			a.mgr.For(u.ID)
			// 服务重启后默认暂停，避免无感恢复自动交易。
			if rt, err := a.autopilot.Recover(u.ID); err == nil && rt.Status == "paused" {
				log.Printf("[autopilot] 用户%d 重启后状态=%s（%s），等待人工恢复", u.ID, rt.Status, rt.PausedReason)
			}
		}
	}
}

// handleLogin 会员登录（数据库账号）
func (a *app) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	key := loginKey(req.Username)
	if locked, wait := a.login.check(key); locked {
		seconds := int(wait.Seconds())
		if seconds < 1 {
			seconds = 1
		}
		a.db.LogLoginEvent(0, req.Username, false, clientIP(r), r.UserAgent(), "登录限流")
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": fmt.Sprintf("登录失败次数过多，请 %.0f 分钟后再试", wait.Minutes()), "code": 429, "retry_after": seconds})
		return
	}
	u, err := a.db.GetUserByUsername(req.Username)
	if err != nil || u == nil || !auth.VerifyPassword(req.Password, u.PasswordHash, u.Salt) {
		a.login.fail(key)
		uid := int64(0)
		if u != nil {
			uid = u.ID
		}
		a.db.LogLoginEvent(uid, req.Username, false, clientIP(r), r.UserAgent(), "账号或密码错误")
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, map[string]any{"error": "账号或密码错误"})
		return
	}
	a.login.reset(key)
	if u.Status != "active" {
		a.db.LogLoginEvent(u.ID, u.Username, false, clientIP(r), r.UserAgent(), "账号已禁用")
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "账号已被禁用"})
		return
	}
	if u.Role == "admin" {
		a.db.LogLoginEvent(u.ID, u.Username, false, clientIP(r), r.UserAgent(), "管理员误入玩家端")
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "管理员请从管理端登录", "code": 403})
		return
	}
	a.db.TouchLogin(u.ID)
	a.db.LogLoginEvent(u.ID, u.Username, true, clientIP(r), r.UserAgent(), "玩家端登录成功")
	token := a.tokens.Issue(u.ID)
	setAuthCookie(w, r, playerCookie, token, a.config().Auth.TokenTTLHours)
	_ = a.db.User(u.ID).AppendAudit(&model.AuditLog{User: u.Username, Action: "login", Detail: "登录成功", CreatedAt: time.Now()})
	writeJSON(w, map[string]any{
		"ok": true, "username": u.Username, "nickname": u.Nickname,
		"role": u.Role, "avatar": u.Avatar, "user_id": u.ID,
		"ttl_hours": a.config().Auth.TokenTTLHours, "version": appVersion,
	})
}

// handleSession 仅探测登录态，未登录也返回 200，避免前端启动时出现无意义的 401。
func (a *app) handleSession(w http.ResponseWriter, r *http.Request) {
	token := authTokenFromRequest(r, playerCookie)
	uid, ok := a.tokens.Parse(token)
	if !ok {
		writeJSON(w, map[string]any{"ok": true, "logged_in": false, "version": appVersion})
		return
	}
	u, err := a.db.GetUserByID(uid)
	if err != nil || u == nil || u.Status != "active" || u.Role == "admin" {
		writeJSON(w, map[string]any{"ok": true, "logged_in": false, "version": appVersion})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "logged_in": true, "username": u.Username, "nickname": u.Nickname, "version": appVersion})
}

// handleRegister 注册新玩家（只创建身份；头像、资金、决策模式登录后设置）
func (a *app) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	username, err := validateUsername(req.Username)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if err := validatePassword(req.Password); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if mu := a.config().EffectiveGame().MaxUsers; mu > 0 && a.db.CountMembers() >= mu {
		writeJSON(w, map[string]any{"error": "注册人数已达上限"})
		return
	}
	if _, err := a.db.GetUserByUsername(username); err == nil {
		writeJSON(w, map[string]any{"error": "用户名已存在"})
		return
	}
	nick, err := normalizeNickname(req.Nickname, username)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	hash, salt := auth.HashPassword(req.Password)
	u, err := a.db.CreateUser(username, hash, salt, nick, "a1", "member")
	if err != nil {
		writeJSON(w, map[string]any{"error": "创建账号失败: " + err.Error()})
		return
	}
	// 注册不注资；初始资金登录后在「设置 → 资金管理」设置。
	ul := a.db.LoadUserLLM(u.ID)
	ul.Mode = "advise"
	_ = a.db.SaveUserLLM(ul)

	token := a.tokens.Issue(u.ID)
	setAuthCookie(w, r, playerCookie, token, a.config().Auth.TokenTTLHours)
	writeJSON(w, map[string]any{"ok": true, "user_id": u.ID, "nickname": nick, "role": "member", "version": appVersion})
}

// handleLogout 退出登录：吊销当前令牌并清除 HttpOnly Cookie。
func (a *app) handleLogout(w http.ResponseWriter, r *http.Request) {
	token := authTokenFromRequest(r, playerCookie)
	a.tokens.Revoke(token)
	clearAuthCookie(w, r, playerCookie)
	writeJSON(w, map[string]any{"ok": true})
}

// handleAdminSession 探测管理端登录态：未登录返回 200 false，避免前端加载时产生 401 噪声。
func (a *app) handleAdminSession(w http.ResponseWriter, r *http.Request) {
	token := authTokenFromRequest(r, adminCookie)
	uid, ok := a.adminTokens.Parse(token)
	authenticated := false
	if ok && uid > 0 {
		if u, err := a.db.GetUserByID(uid); err == nil && u != nil && u.Role == "admin" && u.Status == "active" {
			authenticated = true
		}
	}
	writeJSON(w, map[string]any{"authenticated": authenticated, "version": appVersion})
}

func (a *app) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	token := authTokenFromRequest(r, adminCookie)
	a.adminTokens.Revoke(token)
	clearAuthCookie(w, r, adminCookie)
	writeJSON(w, map[string]any{"ok": true})
}

// handleAdminIndex 管理端入口：与玩家端使用完全不同的前端壳。
func (a *app) handleAdminIndex(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w)
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(renderPageTemplate(adminPageHTML)))
}

// handleAdminLogin 管理端登录：只接受 admin 角色，并签发独立 scope 的令牌。
func (a *app) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	req.Username = strings.TrimSpace(req.Username)
	key := loginKey(req.Username)
	if locked, retry := a.adminLogin.check(key); locked {
		seconds := int(retry.Seconds())
		if seconds < 1 {
			seconds = 1
		}
		a.db.LogLoginEvent(0, req.Username, false, clientIP(r), r.UserAgent(), "管理端登录限流")
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "登录失败次数过多，请稍后再试", "code": 429, "retry_after": seconds})
		return
	}
	u, err := a.db.GetUserByUsername(req.Username)
	if err != nil || u == nil || !auth.VerifyPassword(req.Password, u.PasswordHash, u.Salt) || u.Status != "active" || u.Role != "admin" {
		a.adminLogin.fail(key)
		uid := int64(0)
		if u != nil {
			uid = u.ID
		}
		a.db.LogLoginEvent(uid, req.Username, false, clientIP(r), r.UserAgent(), "管理端账号或密码错误")
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, map[string]any{"error": "管理员账号或密码错误", "code": 401})
		return
	}
	a.adminLogin.reset(key)
	a.db.TouchLogin(u.ID)
	a.db.LogLoginEvent(u.ID, u.Username, true, clientIP(r), r.UserAgent(), "管理端登录成功")
	token := a.adminTokens.Issue(u.ID)
	setAuthCookie(w, r, adminCookie, token, a.config().Auth.TokenTTLHours)
	_ = a.db.User(u.ID).AppendAudit(&model.AuditLog{User: u.Username, Action: "admin_login", Detail: "管理端登录", CreatedAt: time.Now()})
	writeJSON(w, map[string]any{
		"ok": true, "username": u.Username, "nickname": u.Nickname,
		"role": "admin", "user_id": u.ID, "version": appVersion,
	})
}

// cookie 名称：玩家与管理端分离，均 HttpOnly，JS 不可读取。
const (
	playerCookie = "agl_token"
	adminCookie  = "agl_admin_token"
)

func requestSecure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func setAuthCookie(w http.ResponseWriter, r *http.Request, name, token string, ttlHours int) {
	if ttlHours <= 0 {
		ttlHours = 8
	}
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: token, Path: "/", MaxAge: ttlHours * 3600,
		HttpOnly: true, Secure: requestSecure(r), SameSite: http.SameSiteStrictMode,
	})
}

func clearAuthCookie(w http.ResponseWriter, r *http.Request, name string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: requestSecure(r), SameSite: http.SameSiteStrictMode,
	})
}

func authTokenFromRequest(r *http.Request, cookieName string) string {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		return c.Value
	}
	return r.Header.Get("X-Auth-Token")
}

func (a *app) userLock(uid int64) *sync.Mutex {
	v, _ := a.userLocks.LoadOrStore(uid, &sync.Mutex{})
	return v.(*sync.Mutex)
}

// authGuard 玩家端认证守卫。
func (a *app) authGuard(next http.Handler) http.HandlerFunc {
	return a.authGuardWith(a.tokens, false, next)
}

// adminAuthGuard 管理端认证守卫：令牌必须由管理端签发，且用户必须仍为 admin。
func (a *app) adminAuthGuard(next http.Handler) http.HandlerFunc {
	return a.authGuardWith(a.adminTokens, true, next)
}

func (a *app) authGuardWith(tm *auth.TokenManager, adminOnly bool, next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookieName := playerCookie
		if adminOnly {
			cookieName = adminCookie
		}
		token := authTokenFromRequest(r, cookieName)
		uid, ok := tm.Parse(token)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"error": "未登录或登录已过期", "code": 401})
			return
		}
		u, err := a.db.GetUserByID(uid)
		if err != nil || u == nil || u.Status != "active" {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"error": "账号不可用", "code": 401})
			return
		}
		if adminOnly && u.Role != "admin" {
			w.WriteHeader(http.StatusForbidden)
			writeJSON(w, map[string]any{"error": "仅管理员可访问", "code": 403})
			return
		}
		if !adminOnly && u.Role == "admin" {
			w.WriteHeader(http.StatusForbidden)
			writeJSON(w, map[string]any{"error": "管理员请从管理端登录", "code": 403})
			return
		}
		c := *a
		c.uid = uid
		c.username = u.Username
		c.user = u
		c.mu = a.userLock(uid)
		// 行情网关是全局共享对象，管理端状态页也要用；但管理端不创建游戏引擎/账户。
		c.cache = a.mgr.Gateway()
		if !adminOnly {
			c.l = a.mgr.For(uid)
			c.store = a.db.User(uid)
			c.acct = c.l.Account()
			c.trades, _ = c.store.LoadTrades()
			c.scope, err = a.elig.Resolve(uid, u, c.acct, c.trades)
			if err != nil {
				log.Printf("[资格] 用户%d 解析失败: %v", uid, err)
				w.WriteHeader(http.StatusServiceUnavailable)
				writeJSON(w, map[string]any{"error": "交易资格服务暂不可用，请稍后重试", "code": "eligibility_unavailable"})
				return
			}
			c.l.SetEligibilityScope(c.scope)
		}
		ctx := context.WithValue(r.Context(), ctxKeyApp{}, &c)
		if !adminOnly && c.scope != nil {
			ctx = eligibility.WithScope(ctx, c.scope)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// ctxKeyUser context 键（存当前登录用户名）
type ctxKeyUser struct{}

// routeAPI 分派到各处理器
// ctxKeyApp context 键（存当前请求的用户视图）
type ctxKeyApp struct{}

// routeAPI 返回按「当前用户视图」分派的处理器
func (a *app) routeAPI(p string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := a
		if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
			c = v
		}
		c.dispatch(p, w, r)
	}
}

func (a *app) dispatch(p string, w http.ResponseWriter, r *http.Request) {
	h := a.handlerFor(p)
	if h == nil {
		http.NotFound(w, r)
		return
	}
	h(w, r)
}

func (a *app) handlerFor(p string) http.HandlerFunc {
	switch p {
	case "/api/data":
		return a.handleData
	case "/api/preview":
		return a.handlePreview
	case "/api/execute":
		return a.handleExecute
	case "/api/fund":
		return a.handleFund
	case "/api/withdraw":
		return a.handleWithdraw
	case "/api/flows":
		return a.handleFlows
	case "/api/config":
		return a.handleConfig
	case "/api/config/default":
		return a.handleConfigDefault
	case "/api/ledger":
		return a.handleLedger
	case "/api/trade":
		return a.handleTrade
	case "/api/trades":
		return a.handleTrades
	case "/api/pool":
		return a.handlePool
	case "/api/news":
		return a.handleNews
	case "/api/brief":
		return a.handleBrief
	case "/api/reset":
		return a.handleReset
	case "/api/stats":
		return a.handleStats
	case "/api/auth/users":
		return a.handleAuthUsers
	case "/api/kline":
		return a.handleKline
	case "/api/indexes":
		return a.handleIndexes
	case "/api/watchlist":
		return a.handleWatchlist
	case "/api/orders":
		return a.handleOrders
	case "/api/decisions":
		return a.handleDecisions
	case "/api/notify/test":
		return a.handleNotifyTest
	case "/api/notify/history":
		return a.handleNotifyHistory
	case "/api/audit":
		return a.handleAudit
	case "/api/backup":
		return a.handleBackup
	case "/api/backup/download":
		return a.handleBackupDownload
	case "/api/status":
		return a.handleStatus
	case "/api/pnl":
		return a.handlePnl
	case "/api/monthly":
		return a.handleMonthly
	case "/api/behavior":
		return a.handleBehavior
	case "/api/backtest":
		return a.handleBacktest
	case "/api/evolve":
		return a.handleEvolve
	case "/api/sectors":
		return a.handleSectors
	case "/api/momentum":
		return a.handleMomentum
	case "/api/me":
		return a.handleMe
	case "/api/me/tasks":
		return a.handleMeTasks
	case "/api/me/eligibility":
		return a.handleMeEligibility
	case "/api/me/eligibility/apply":
		return a.handleMeEligibilityApply
	case "/api/me/eligibility/quiz":
		return a.handleMeEligibilityQuiz
	case "/api/me/llm":
		return a.handleMeLLM
	case "/api/me/mode":
		return a.handleMeMode
	case "/api/me/run-auto":
		return a.handleRunAuto
	case "/api/me/mandate":
		return a.handleMandate
	case "/api/me/autopilot":
		return a.handleAutopilot
	case "/api/me/autopilot/runs":
		return a.handleAutopilotRuns
	case "/api/rank":
		return a.handleRank
	case "/api/advice":
		return a.handleAdvice
	case "/api/advice/stats":
		return a.handleAdviceStats
	case "/api/trade/preview":
		return a.handleTradePreview
	case "/api/trace":
		return a.handleTrace
	case "/api/logs":
		return a.handleLogs
	case "/api/admin/users":
		return a.handleAdminUsers
	case "/api/admin/settle":
		return a.handleAdminSettle
	case "/api/admin/sync":
		return a.handleAdminSync
	case "/api/admin/stats":
		return a.handleAdminStats
	case "/api/admin/config":
		return a.handleConfig
	case "/api/admin/config/default":
		return a.handleConfigDefault
	case "/api/admin/audit":
		return a.handleAudit
	case "/api/admin/notify/test":
		return a.handleNotifyTest
	case "/api/admin/notify/history":
		return a.handleNotifyHistory
	case "/api/admin/backup":
		return a.handleBackup
	case "/api/admin/backup/download":
		return a.handleBackupDownload
	case "/api/admin/status":
		return a.handleStatus
	case "/api/admin/reset":
		return a.handleReset
	case "/api/admin/ops/dashboard":
		return a.handleAdminOpsDashboard
	case "/api/admin/ops/market":
		return a.handleAdminOpsMarket
	case "/api/admin/ops/trading":
		return a.handleAdminOpsTrading
	case "/api/admin/ops/ai":
		return a.handleAdminOpsAI
	case "/api/admin/ops/rankings":
		return a.handleAdminOpsRankings
	case "/api/admin/ops/audit":
		return a.handleAdminOpsAudit
	case "/api/game":
		return a.handleGameInfo
	}
	return nil
}

// handleDecisions AI 决策记录（依据快照/置信度/分歧）
func (a *app) handleDecisions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.store.LoadDecisions(100))
}

func (a *app) handleData(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// 先撮合挂单（行情触发限价单）
	filled, _ := a.checkPendingOrders()
	quotes, _ := a.cache.GetQuotes(a.effectivePool())
	posQuotes := []string{}
	for _, p := range a.acct.Positions {
		posQuotes = append(posQuotes, p.Code)
	}
	if len(posQuotes) > 0 {
		qs, _ := a.cache.GetQuotes(posQuotes)
		// 用最新行情刷新持仓现价/市值/盈亏；由 Loop 加锁并返回快照，避免与自动成交并发读写。
		a.acct = a.l.RefreshPrices(qs)
	}
	writeJSON(w, map[string]any{
		"account":       a.acct,
		"total_assets":  a.acct.TotalAssets(),
		"filled_orders": filled,
		"market_state":  a.l.MarketState(),
		"trading_open":  a.tradingOpen(),
		"llm_enabled":   a.l.LLMEnabled(),
		"auto_execute":  a.config().AutoExecute,
		"preopen":       a.preopenStatus(a.uid),
		"config": map[string]any{
			"max_capital":   a.config().MaxCapital,
			"min_positions": a.config().MinPositions,
			"max_positions": a.config().MaxPositions,
		},
		"quotes": quotes,
	})
}

func (a *app) handlePreview(w http.ResponseWriter, r *http.Request) {
	// 不再持有全局 a.mu；Loop.Preview 内部按用户加锁，LLM 调用不会阻塞其他用户。
	mode := a.l.Mode()
	// 非交易时段：建议与自主模式都走盘前计划生成，建议来源标记 preopen；手动模式只做只读分析。
	planMode := mode != "manual" && !a.tradingOpen()
	var decisions []model.Decision
	var state string
	var err error
	if planMode {
		decisions, state, err = a.l.PreviewPlan(r.Context(), a.priorPlan(a.uid))
	} else {
		decisions, state, err = a.l.Preview(r.Context(), a.priorPlan(a.uid))
	}
	if err != nil {
		a.logFailure(a.uid, "AI决策", err.Error())
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if mode == "advise" {
		src := "intraday"
		if planMode {
			src = "preopen"
		}
		a.saveAdvice(decisions, src)
	}
	// auto 模式在非交易时段手动生成时，同样作为盘前计划落库。
	preopenSaved := mode == "auto" && !a.tradingOpen()
	var planID int64
	var planAt string
	if preopenSaved {
		id, at := a.savePreopenPlan(a.uid, decisions, state, a.l.LastSummary())
		planID = id
		if !at.IsZero() {
			planAt = at.Format(time.RFC3339)
		}
	}
	trace := a.l.LastTrace()
	if trace == nil && mode != "manual" {
		// 未配置/未启用大模型时走规则引擎，同样留一条审计流水，避免“有建议无记录”。
		label := "规则引擎"
		if !a.l.LLMEnabled() {
			label = "规则引擎（未配置大模型）"
		}
		trace = &model.AITrace{
			UserID: a.uid, Date: time.Now().In(chinaTZ).Format("2006-01-02"), Model: "rules",
			Mode: mode, Summary: fmt.Sprintf("%s：生成 %d 条决策", label, len(decisions)),
			CreatedAt: time.Now(),
		}
	}
	if trace != nil {
		trace.UserID = a.uid
		a.db.AppendAITrace(trace)
	}
	if fb := a.l.LastFallback(); fb != "" {
		a.logFailure(a.uid, "AI决策·"+store.ModeLabel(mode), fb)
	}
	writeJSON(w, map[string]any{
		"decisions": decisions, "market_state": state, "mode": mode,
		"fallback": a.l.LastFallback(), "rejects": a.l.LastRejects(),
		"summary": a.l.LastSummary(), "llm_enabled": a.l.LLMEnabled(),
		"trading_open": a.tradingOpen(), "preopen_saved": preopenSaved,
		"plan_id": planID, "plan_at": planAt,
	})
}

func (a *app) handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !a.ensureTradingOpen(w) {
		return
	}
	var req struct {
		Decisions []model.Decision `json:"decisions"`
		Override  map[string]bool  `json:"override"` // code -> 是否玩家干预（分歧）
	}
	json.NewDecoder(r.Body).Decode(&req)
	trades, err := a.l.Execute(r.Context(), req.Decisions)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.appendTrades(trades)
	// 写 AI 决策日志（依据快照/置信度/分歧）
	logs := make([]model.DecisionLog, 0, len(req.Decisions))
	for _, d := range req.Decisions {
		logs = append(logs, model.DecisionLog{
			Date: time.Now().Format("2006-01-02"), Code: d.Code, Name: d.Name,
			Action: d.Action, Shares: d.Shares, Price: d.Price, Score: d.Score,
			Signals: d.Signals, Reason: d.Reason, LLMComment: d.LLMReason,
			PlayerOverride: req.Override[d.Code], Executed: len(trades) > 0,
			Mode: "manual", Status: "submitted", CreatedAt: time.Now(),
		})
	}
	if len(logs) > 0 {
		a.store.AppendDecisions(logs)
	}
	brief := a.l.GenerateBrief()
	a.l.NotifyBrief(brief)
	a.recordAudit(currentUser(r), "AI执行", fmt.Sprintf("执行 %d 条决策，成交 %d 笔", len(req.Decisions), len(trades)))
	writeJSON(w, map[string]any{"trades": trades, "brief": brief, "account": a.acct})
}

func (a *app) handleFund(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Amount float64 `json:"amount"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	a.mu.Lock()
	defer a.mu.Unlock()
	if req.Amount <= 0 {
		writeJSON(w, map[string]any{"error": "金额必须大于0"})
		return
	}
	// 累计注资上限（用累计投入本金判断，不受浮动盈亏影响）
	g := a.config().EffectiveGame()
	if req.Amount < g.MinDeposit {
		writeJSON(w, map[string]any{"error": fmt.Sprintf("单次注资不得低于%.0f元", g.MinDeposit)})
		return
	}
	if a.acct.InvestedCapital+req.Amount > g.MaxCapital {
		writeJSON(w, map[string]any{"error": fmt.Sprintf("累计注资超过上限%.0f元（已注资%.0f元）", g.MaxCapital, a.acct.InvestedCapital)})
		return
	}
	a.acct.Cash += req.Amount
	a.acct.InvestedCapital += req.Amount
	a.acct.InitialCapital += req.Amount
	a.acct.UpdatedAt = time.Now()
	if err := a.store.SaveAccount(a.acct); err != nil {
		writeJSON(w, map[string]any{"error": "保存账户失败: " + err.Error()})
		return
	}
	a.store.AppendFlow("deposit", req.Amount, a.acct.Cash, "虚拟注资")
	a.recordAudit(currentUser(r), "注资", fmt.Sprintf("注资 %.2f 元，累计 %0.f 元", req.Amount, a.acct.InvestedCapital))
	writeJSON(w, map[string]any{"ok": true, "account": a.acct})
}

// handleWithdraw 提现（冲减现金与累计投入）
func (a *app) handleWithdraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Amount float64 `json:"amount"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	a.mu.Lock()
	defer a.mu.Unlock()
	if req.Amount <= 0 {
		writeJSON(w, map[string]any{"error": "金额必须大于0"})
		return
	}
	frozenCash, _ := a.frozenOrderTotals()
	if req.Amount > a.acct.Cash-frozenCash {
		writeJSON(w, map[string]any{"error": fmt.Sprintf("现金不足（含挂单冻结 %.2f 元），可提现 %.2f 元", frozenCash, a.acct.Cash-frozenCash)})
		return
	}
	a.acct.Cash -= req.Amount
	if a.acct.InvestedCapital >= req.Amount {
		a.acct.InvestedCapital -= req.Amount
	} else {
		a.acct.InvestedCapital = 0
	}
	a.acct.UpdatedAt = time.Now()
	if err := a.store.SaveAccount(a.acct); err != nil {
		writeJSON(w, map[string]any{"error": "保存账户失败: " + err.Error()})
		return
	}
	a.store.AppendFlow("withdraw", req.Amount, a.acct.Cash, "虚拟提现")
	a.recordAudit(currentUser(r), "提现", fmt.Sprintf("提现 %.2f 元，余额 %.2f 元", req.Amount, a.acct.Cash))
	writeJSON(w, map[string]any{"ok": true, "account": a.acct})
}

// handleFlows 资金流水
func (a *app) handleFlows(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.store.LoadFlows(50))
}

// handleKline 多周期行情（分时/日K/周K/月K），由行情网关按实测延迟动态选源。
func (a *app) handleKline(w http.ResponseWriter, r *http.Request) {
	code := strings.ToLower(r.URL.Query().Get("code"))
	if code == "" {
		writeJSON(w, map[string]any{"error": "缺少 code 参数"})
		return
	}
	period := gateway.NormalizePeriod(r.URL.Query().Get("period"))
	count := gateway.DefaultChartCount(period)
	if raw := r.URL.Query().Get("count"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 1000 {
			count = n
		}
	}
	bars, src, latency, err := a.cache.GetChart(code, period, count)
	if err != nil {
		writeJSON(w, map[string]any{"error": "行情获取失败: " + err.Error()})
		return
	}
	// 该股历史成交（AI买卖点标注）
	trades := make([]model.Trade, 0)
	ts, _ := a.store.LoadTrades()
	for _, t := range ts {
		if strings.EqualFold(t.Code, code) {
			trades = append(trades, t)
		}
	}
	name := config.DefaultNames[code]
	writeJSON(w, map[string]any{
		"code": code, "name": name, "period": period, "bars": bars, "trades": trades,
		"source": src, "latency_ms": float64(latency.Microseconds()) / 1000,
		"updated_at": time.Now().Format(time.RFC3339),
	})
}

// handleIndexes 大盘指数实时行情
func (a *app) handleIndexes(w http.ResponseWriter, r *http.Request) {
	quotes, err := a.fetchQuotes([]string{"sh000001", "sz399001", "sz399006"})
	if err != nil {
		writeJSON(w, map[string]any{"error": "指数获取失败: " + err.Error()})
		return
	}
	if a.scope != nil {
		for code, q := range quotes {
			name, _ := q["name"].(string)
			if board := eligibility.IndexBoard(name, code); board != eligibility.BoardUnknown && !a.scope.AllowsBoard(board) {
				delete(quotes, code)
			}
		}
	}
	writeJSON(w, quotes)
}

// handleWatchlist 用户级自选股管理（写入 user_watchlist，不再改全局配置）。
func (a *app) handleWatchlist(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var req struct {
			Code   string `json:"code"`
			Action string `json:"action"` // add | remove
		}
		json.NewDecoder(r.Body).Decode(&req)
		code := normalizeCode(strings.ToLower(req.Code))
		if code == "" {
			writeJSON(w, map[string]any{"error": "缺少 code"})
			return
		}
		if !validStockCode(code) {
			writeJSON(w, map[string]any{"error": "股票代码格式应为 sh/sz/bj + 6 位数字"})
			return
		}
		if req.Action != "add" && req.Action != "remove" {
			writeJSON(w, map[string]any{"error": "action 必须为 add 或 remove"})
			return
		}
		if req.Action == "add" && a.scope != nil {
			name := config.DefaultNames[code]
			if qs, err := a.cache.GetQuotes([]string{code}); err == nil {
				if q, ok := qs[code]; ok && q.Name != "" {
					name = q.Name
				}
			}
			if !a.scope.AllowsStock(code, name) {
				w.WriteHeader(http.StatusForbidden)
				writeJSON(w, map[string]any{"error": "该标的当前不可见：未开通对应板块资格", "code": "eligibility_denied"})
				return
			}
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		list := a.effectiveWatchlist(a.uid)
		if req.Action == "add" {
			for _, c := range list {
				if c == code {
					writeJSON(w, map[string]any{"error": code + " 已在自选股中"})
					return
				}
			}
			list = append(list, code)
		} else {
			out := list[:0]
			for _, c := range list {
				if c != code {
					out = append(out, c)
				}
			}
			list = out
		}
		if err := a.db.ReplaceWatchlist(a.uid, list); err != nil {
			writeJSON(w, map[string]any{"error": "保存自选股失败: " + err.Error()})
			return
		}
		if err := a.db.MarkWatchlistInitialized(a.uid); err != nil {
			writeJSON(w, map[string]any{"error": "保存自选股状态失败: " + err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "watchlist": a.watchlistDetail(a.uid)})
		return
	}
	writeJSON(w, a.watchlistDetail(a.uid))
}

func validStockCode(code string) bool {
	if len(code) != 8 {
		return false
	}
	switch code[:2] {
	case "sh", "sz", "bj":
	default:
		return false
	}
	for _, r := range code[2:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// watchlistDefaults 首次访问的默认自选：优先 config.watchlist；为空时取候选池前 8 只。
func (a *app) watchlistDefaults() []string {
	c := a.config()
	list := c.Watchlist
	if len(list) == 0 {
		list = c.Pool
	}
	if len(list) > 8 {
		list = list[:8]
	}
	return append([]string(nil), list...)
}

func (a *app) effectiveWatchlist(uid int64) []string {
	list := a.db.LoadWatchlist(uid)
	if !a.db.WatchlistInitialized(uid) {
		list = a.watchlistDefaults()
	}
	return list
}

func (a *app) watchlistDetail(uid int64) []map[string]any {
	list := a.effectiveWatchlist(uid)
	if len(list) == 0 {
		return []map[string]any{}
	}
	quotes, err := a.fetchQuotes(list)
	if err != nil {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, len(list))
	for _, c := range list {
		q, ok := quotes[c]
		if !ok {
			q = map[string]any{"name": config.DefaultNames[c], "code": c}
		}
		if a.scope != nil {
			name, _ := q["name"].(string)
			if !a.scope.AllowsStock(c, name) {
				continue
			}
		}
		out = append(out, q)
	}
	return out
}

func (a *app) fetchQuotes(codes []string) (map[string]map[string]any, error) {
	stocks, err := a.cache.GetQuotes(codes)
	if err != nil {
		return nil, err
	}
	// 以请求 code 为 key（源可能返回无前缀或不同格式）
	byReq := map[string]model.Stock{}
	for _, c := range codes {
		trim := strings.TrimPrefix(strings.TrimPrefix(c, "sh"), "sz")
		for _, s := range stocks {
			if s.Code == c || strings.TrimPrefix(strings.TrimPrefix(s.Code, "sh"), "sz") == trim {
				byReq[c] = s
				break
			}
		}
	}
	out := map[string]map[string]any{}
	for _, c := range codes {
		s, ok := byReq[c]
		if !ok {
			out[c] = map[string]any{"code": c, "name": config.DefaultNames[c]}
			continue
		}
		change := 0.0
		if s.PrevClose > 0 {
			change = s.Price - s.PrevClose
		}
		out[c] = map[string]any{
			"code":       c,
			"name":       s.Name,
			"price":      s.Price,
			"change":     change,
			"change_pct": s.ChangePct,
			"open":       s.Open,
			"high":       s.High,
			"low":        s.Low,
			"volume":     s.Volume,
			"amount":     s.Amount,
			"time":       time.Now().Format("15:04:05"),
		}
	}
	return out, nil
}

func validateConfig(c config.Config) error {
	if c.AutoExecute.IntervalMinutes != 0 && (c.AutoExecute.IntervalMinutes < 5 || c.AutoExecute.IntervalMinutes > 240) {
		return fmt.Errorf("自动执行间隔必须在 5–240 分钟")
	}
	if c.Rank.TopN != 0 && (c.Rank.TopN < 1 || c.Rank.TopN > 1000) {
		return fmt.Errorf("榜单展示条数必须在 1–1000")
	}
	if c.Rank.MarkAbnormalPct <= 0 || c.Rank.MarkAbnormalPct > 1 {
		return fmt.Errorf("异常收益阈值必须在 (0,1] 之间")
	}
	if c.Game.MaxSingleWeight <= 0 || c.Game.MaxSingleWeight > 1 {
		return fmt.Errorf("单票最大权重必须在 (0,1] 之间")
	}
	if c.Game.MaxPositions != 0 && c.Game.MaxPositions < c.Game.MinPositions {
		return fmt.Errorf("最大持仓数不能小于最小持仓数")
	}
	if c.LLM.TimeoutSec != 0 && (c.LLM.TimeoutSec < 5 || c.LLM.TimeoutSec > 600) {
		return fmt.Errorf("LLM 超时必须在 5–600 秒")
	}
	return nil
}

func (a *app) handleConfig(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	if r.Method == "GET" {
		writeJSON(w, redactConfig(a.config()))
		return
	}
	if r.Method == "POST" {
		var nc config.Config
		if err := json.NewDecoder(r.Body).Decode(&nc); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.cfgSaveMu.Lock()
		defer a.cfgSaveMu.Unlock()
		old := a.config()
		if err := validateConfig(nc); err != nil {
			writeJSON(w, map[string]any{"error": "配置校验失败：" + err.Error()})
			return
		}
		nc = mergeConfigSecrets(old, nc)
		// 账号与口令只走数据库（加盐哈希）和会员管理接口，配置页不得改写登录凭据。
		nc.Auth = old.Auth
		if b, err := json.Marshal(redactConfig(old)); err == nil {
			a.db.AddConfigVersion(string(b), a.username, "保存配置前快照")
		}
		// 配置必须在全进程生效，不能只更新当前管理员的请求副本。
		if err := config.Save("config.json", nc); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.setConfig(nc)
		config.SetGlobal(nc)
		a.mgr.SetConfig(nc)
		a.recordAudit(currentUser(r), "修改配置", "保存并热更新系统配置（全用户）")
		writeJSON(w, map[string]any{"ok": true, "msg": "配置已保存并对全部用户热更新"})
		return
	}
	http.Error(w, "method not allowed", 405)
}

func (a *app) handleConfigDefault(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	def := config.DefaultConfig()
	a.cfgSaveMu.Lock()
	defer a.cfgSaveMu.Unlock()
	// 恢复默认不得覆盖管理员账号密码，否则会把线上管理员重置为默认口令。
	def.Auth = a.config().Auth
	if b, err := json.Marshal(redactConfig(a.config())); err == nil {
		a.db.AddConfigVersion(string(b), a.username, "恢复默认配置前快照")
	}
	if err := config.Save("config.json", def); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.setConfig(def)
	config.SetGlobal(def)
	a.mgr.SetConfig(def)
	a.recordAudit(currentUser(r), "修改配置", "恢复默认配置（保留管理员凭据）")
	writeJSON(w, map[string]any{"ok": true, "msg": "已恢复默认配置（管理员凭据保持不变）"})
}

func (a *app) handleLedger(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.store.RecentDays(30))
}

// notifyScheduleLoop 每日定时推送简报
func (a *app) notifyScheduleLoop(ctx context.Context) {
	for {
		now := time.Now()
		sched := a.config().Notify.Schedule
		if sched == "" {
			sched = "15:05"
		}
		parts := strings.Split(sched, ":")
		if len(parts) != 2 {
			parts = []string{"15", "05"}
		}
		hour, _ := strconv.Atoi(parts[0])
		min, _ := strconv.Atoi(parts[1])
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, min, 0, 0, now.Location())
		if next.Before(now) {
			next = next.Add(24 * time.Hour)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(next.Sub(now)):
			// 根 app 没有绑定用户，a.l 永远为 nil；必须遍历各用户 Loop 逐个推送。
			for _, l := range a.mgr.RunningLoops() {
				if !a.userActive(l.UID()) {
					continue
				}
				brief := l.GenerateBrief()
				results := l.NotifySend("AI股灵每日简报", briefText(brief))
				us := a.db.User(l.UID())
				if len(results) == 0 {
					_ = us.AppendNotifyLog(&model.NotifyLog{Channel: "none", Title: "AI股灵每日简报(定时)", Status: "skipped", Detail: "未配置推送渠道或推送未启用", CreatedAt: time.Now()})
				}
				for _, res := range results {
					status, detail := "ok", ""
					if res.Err != nil {
						status, detail = "fail", res.Err.Error()
					}
					_ = us.AppendNotifyLog(&model.NotifyLog{Channel: res.Channel, Title: "AI股灵每日简报(定时)", Content: briefText(brief), Status: status, Detail: detail, CreatedAt: time.Now()})
				}
				log.Printf("[定时简报] 用户%d 已推送 %d 个渠道", l.UID(), len(results))
			}
		}
	}
}

// 交易历史持久化（SQLite）
func (a *app) loadTrades() {
	a.trades, _ = a.store.LoadTrades()
}
func (a *app) appendTrades(trades []model.Trade) {
	// 成交持久化由 loop.Loop.CommitTrade 一次性完成；这里只维护请求视图内存缓存，
	// 否则会与 Loop 内部写入叠加，造成同一笔成交重复入库。
	a.trades = append(a.trades, trades...)
	if len(a.trades) > 500 {
		a.trades = a.trades[len(a.trades)-500:]
	}
}

// frozenOrderTotals 返回当前用户挂单已冻结的现金与按代码汇总的股份。
func (a *app) frozenOrderTotals() (float64, map[string]int) {
	cash := 0.0
	shares := map[string]int{}
	for _, o := range a.store.LoadOrders() {
		if o.Status != "pending" {
			continue
		}
		cash += o.FrozenCash
		if o.Side == "sell" {
			shares[o.Code] += o.FrozenShares
		}
	}
	return cash, shares
}

func estimateBuyFrozen(price float64, shares int) float64 {
	amount := price * float64(shares)
	return amount + math.Max(5, amount*0.00025) + amount*0.00001
}

// reserveOrder 校验可用现金/可卖股份，并写入冻结字段；调用方必须持有 a.mu。
func (a *app) reserveOrder(o *model.PendingOrder) error {
	// 挂单是交易入口：下单前必须通过资格闸门，不能等成交时才校验。
	if a.scope != nil {
		name := ""
		held := false
		for _, p := range a.acct.Positions {
			if p.Code == o.Code {
				name, held = p.Name, true
				break
			}
		}
		if name == "" {
			if qs, err := a.cache.GetQuotes([]string{o.Code}); err == nil {
				if q, ok := qs[o.Code]; ok {
					name = q.Name
				}
			}
		}
		if r := a.scope.Check(o.Code, name, o.Side, held); r != nil {
			return fmt.Errorf("%s", r.Message)
		}
	}
	frozenCash, frozenShares := a.frozenOrderTotals()
	if o.Side == "buy" {
		need := estimateBuyFrozen(o.LimitPrice, o.Shares)
		if a.acct.Cash-frozenCash < need {
			return fmt.Errorf("可用资金不足：需冻结 %.2f，当前可用 %.2f", need, a.acct.Cash-frozenCash)
		}
		o.FrozenCash = need
		return nil
	}
	available := 0
	for _, p := range a.acct.Positions {
		if p.Code == o.Code {
			available = p.Shares
			break
		}
	}
	available -= frozenShares[o.Code]
	if available < o.Shares {
		return fmt.Errorf("可卖股份不足：需冻结 %d 股，当前可用 %d 股", o.Shares, available)
	}
	o.FrozenShares = o.Shares
	return nil
}

// checkFrozenAvailability 在立即成交前扣除挂单冻结，避免同一笔现金/股份被重复使用。
// 调用方必须持有 a.mu。
func (a *app) checkFrozenAvailability(code, side string, shares int, price float64) error {
	frozenCash, frozenShares := a.frozenOrderTotals()
	if side == "buy" {
		if price <= 0 {
			return nil
		}
		need := estimateBuyFrozen(price, shares)
		if a.acct.Cash-frozenCash < need {
			return fmt.Errorf("可用资金不足（含挂单冻结 %.2f 元）：需 %.2f 元", frozenCash, need)
		}
		return nil
	}
	held := 0
	for _, p := range a.acct.Positions {
		if p.Code == code {
			held = p.Shares
			break
		}
	}
	available := held - frozenShares[code]
	if available < shares {
		return fmt.Errorf("可用股份不足（含挂单冻结 %d 股）：需 %d 股，可用 %d 股", frozenShares[code], shares, available)
	}
	return nil
}

// 手动买卖（支持限价：满足条件立即按限价成交，否则挂单）
func (a *app) handleTrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !a.ensureTradingOpen(w) {
		return
	}
	var req struct {
		Code   string  `json:"code"`
		Side   string  `json:"side"`
		Shares int     `json:"shares"`
		Price  float64 `json:"price"` // >0 表示限价
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.Code == "" || (req.Side != "buy" && req.Side != "sell") || req.Shares <= 0 {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	req.Code = normalizeCode(req.Code)
	if req.Price <= 0 {
		a.mu.Lock()
		quotes, _ := a.cache.GetQuotes([]string{req.Code})
		px := 0.0
		if q, ok := quotes[req.Code]; ok {
			px = q.Price
		}
		if err := a.checkFrozenAvailability(req.Code, req.Side, req.Shares, px); err != nil {
			a.mu.Unlock()
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		trade, err := a.l.ManualTrade(r.Context(), req.Code, req.Side, req.Shares)
		a.mu.Unlock()
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.appendTrades([]model.Trade{*trade})
		a.recordAudit(currentUser(r), "手动交易", fmt.Sprintf("%s %s %d股 @%.2f", req.Side, req.Code, req.Shares, trade.Price))
		writeJSON(w, map[string]any{"ok": true, "trade": trade})
		return
	}
	// 限价单：行情满足则立即按限价成交
	a.mu.Lock()
	defer a.mu.Unlock()
	quotes, _ := a.cache.GetQuotes([]string{req.Code})
	q, ok := quotes[req.Code]
	trigger := ok && ((req.Side == "buy" && q.Price <= req.Price) || (req.Side == "sell" && q.Price >= req.Price))
	if trigger {
		if err := a.checkFrozenAvailability(req.Code, req.Side, req.Shares, req.Price); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		trade, err := a.l.TradeAtMeta(r.Context(), req.Code, req.Side, req.Shares, req.Price, "限价单成交", 0, 0, "manual_limit")
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.appendTrades([]model.Trade{*trade})
		a.recordAudit(currentUser(r), "手动交易", fmt.Sprintf("%s %s %d股 @%.2f", req.Side, req.Code, req.Shares, trade.Price))
		writeJSON(w, map[string]any{"ok": true, "trade": trade})
		return
	}
	// 未触发 → 挂单
	o := model.PendingOrder{
		Code: req.Code, Name: stockNames[strings.TrimPrefix(strings.TrimPrefix(req.Code, "sh"), "sz")],
		Side: req.Side, Shares: req.Shares, LimitPrice: req.Price,
		Reason: "玩家限价单", Status: "pending", Source: "manual_limit", CreatedAt: time.Now(),
	}
	if o.Name == "" {
		o.Name = q.Name
	}
	if err := a.reserveOrder(&o); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if err := a.store.SaveOrder(&o); err != nil {
		writeJSON(w, map[string]any{"error": "挂单失败: " + err.Error()})
		return
	}
	a.recordAudit(currentUser(r), "挂单", fmt.Sprintf("%s %s %d股 限价%.2f", req.Side, req.Code, req.Shares, req.Price))
	writeJSON(w, map[string]any{"ok": true, "order": o, "msg": "未触发，已挂单等待成交"})
}

// 挂单管理 GET 列表 / POST place|cancel
func (a *app) handleOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, a.store.LoadOrders())
		return
	}
	if r.Method == "POST" {
		var req struct {
			Action string  `json:"action"` // place / cancel
			Code   string  `json:"code"`
			Side   string  `json:"side"`
			Shares int     `json:"shares"`
			Price  float64 `json:"price"`
			ID     int64   `json:"id"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Action == "place" && !a.ensureTradingOpen(w) {
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if req.Action == "cancel" {
			orders := a.store.LoadOrders()
			for i := range orders {
				if orders[i].ID == req.ID && orders[i].Status == "pending" {
					orders[i].Status = "cancelled"
					orders[i].FrozenCash = 0
					orders[i].FrozenShares = 0
					a.store.UpdateOrder(&orders[i])
					a.recordAudit(currentUser(r), "撤单", fmt.Sprintf("撤销挂单 #%d %s %s", orders[i].ID, orders[i].Side, orders[i].Code))
					writeJSON(w, map[string]any{"ok": true, "msg": "已撤单，冻结资金/股份已释放"})
					return
				}
			}
			writeJSON(w, map[string]any{"error": "未找到可撤的挂单"})
			return
		}
		// place 显式挂单
		if req.Code == "" || (req.Side != "buy" && req.Side != "sell") || req.Shares <= 0 || req.Price <= 0 {
			writeJSON(w, map[string]any{"error": "参数错误"})
			return
		}
		req.Code = normalizeCode(req.Code)
		o := model.PendingOrder{
			Code: req.Code,
			Name: stockNames[strings.TrimPrefix(strings.TrimPrefix(req.Code, "sh"), "sz")],
			Side: req.Side, Shares: req.Shares, LimitPrice: req.Price,
			Reason: "手动挂单", Status: "pending", Source: "manual_limit", CreatedAt: time.Now(),
		}
		if err := a.reserveOrder(&o); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if err := a.store.SaveOrder(&o); err != nil {
			writeJSON(w, map[string]any{"error": "挂单失败: " + err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "order": o})
		return
	}
	http.Error(w, "method not allowed", 405)
}

// checkPendingOrders 行情触发挂单撮合（buy: 现价≤限价 / sell: 现价≥限价，按限价成交）
func (a *app) checkPendingOrders() (int, []model.Trade) {
	if !a.tradingOpen() {
		return 0, nil
	}
	orders := a.store.LoadOrders()
	var codes []string
	for _, o := range orders {
		if o.Status == "pending" {
			codes = append(codes, o.Code)
		}
	}
	if len(codes) == 0 {
		return 0, nil
	}
	quotes, err := a.cache.GetQuotes(codes)
	if err != nil {
		return 0, nil
	}
	filled := 0
	var trades []model.Trade
	for i := range orders {
		o := &orders[i]
		if o.Status != "pending" {
			continue
		}
		q, ok := quotes[o.Code]
		if !ok {
			continue
		}
		hit := (o.Side == "buy" && q.Price <= o.LimitPrice) || (o.Side == "sell" && q.Price >= o.LimitPrice)
		if !hit {
			continue
		}
		trade, err := a.l.TradeAtMeta(context.Background(), o.Code, o.Side, o.Shares, o.LimitPrice, "挂单成交（"+o.Reason+"）", o.DecisionID, o.ID, "pending_order")
		if err != nil {
			o.Status = "failed"
			o.FrozenCash = 0
			o.FrozenShares = 0
			o.Reason = o.Reason + "；成交失败：" + err.Error()
			a.store.UpdateOrder(o)
			continue
		}
		o.Status = "filled"
		o.FrozenCash = 0
		o.FrozenShares = 0
		t := time.Now()
		o.FilledAt = &t
		a.store.UpdateOrder(o)
		trades = append(trades, *trade)
		filled++
	}
	if filled > 0 {
		a.appendTrades(trades)
	}
	return filled, trades
}

// 全部交易历史
func (a *app) handleTrades(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := a.trades
	if len(result) > 100 {
		result = result[len(result)-100:]
	}
	reversed := make([]model.Trade, len(result))
	for i := range result {
		reversed[i] = result[len(result)-1-i]
	}
	writeJSON(w, reversed)
}

// 候选池管理
// 内置股票名称兜底映射（行情获取失败时使用）
// sectorNames 候选池行业映射（板块速览用）
var sectorNames = map[string]string{
	"sh600519": "白酒", "sh601318": "保险", "sh600036": "银行", "sh601398": "银行", "sh600276": "医药",
	"sz000858": "白酒", "sz000333": "家电", "sz002594": "汽车", "sz300750": "新能源", "sz000001": "银行",
	"sh600900": "电力", "sh601899": "有色", "sz002415": "通信", "sh600887": "食品", "sz000651": "家电",
}

func sectorOf(code string) string {
	if v, ok := sectorNames[code]; ok {
		return v
	}
	return "其他"
}

var stockNames = map[string]string{
	"600036": "招商银行", "601398": "工商银行", "600900": "长江电力",
	"600887": "伊利股份", "600519": "贵州茅台", "600030": "中信证券",
	"601318": "中国平安", "600276": "恒瑞医药", "000858": "五粮液",
	"000333": "美的集团", "300750": "宁德时代", "002594": "比亚迪",
	"600809": "山西汾酒", "000001": "平安银行", "601166": "兴业银行",
	"601888": "中国中免", "600690": "海尔智家", "000651": "格力电器",
	"601012": "隆基绿能", "002415": "海康威视", "601899": "紫金矿业",
}

// normalizeCode 纯代码自动补全交易所前缀
func normalizeCode(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	if strings.HasPrefix(code, "sh") || strings.HasPrefix(code, "sz") || strings.HasPrefix(code, "bj") {
		return code
	}
	if strings.HasPrefix(code, "6") {
		return "sh" + code
	}
	if strings.HasPrefix(code, "9") {
		return "bj" + code
	}
	return "sz" + code
}

// poolWithNames 候选池代码转带名称列表
func (a *app) poolWithNames() []map[string]string {
	pool := a.effectivePool()
	quotes, _ := a.cache.GetQuotes(pool)
	list := make([]map[string]string, 0, len(pool))
	for _, code := range pool {
		// 显示时剥离交易所前缀
		display := code
		if len(code) > 2 {
			p := code[:2]
			if p == "sh" || p == "sz" || p == "bj" {
				display = code[2:]
			}
		}
		// 优先内置名称映射（格式美观），其次行情源
		name := ""
		if n, ok := stockNames[display]; ok {
			name = n
		} else if q, ok := quotes[code]; ok && q.Name != "" {
			name = q.Name
		}
		list = append(list, map[string]string{"code": display, "name": name})
	}
	return list
}

func (a *app) handlePool(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, map[string]any{"pool": a.poolWithNames(), "exclude": a.config().Exclude})
		return
	}
	// 候选池属于全局交易范围，只允许管理端修改；玩家端仅可读。
	if !a.requireAdmin(w) {
		return
	}
	var req struct {
		Code   string `json:"code"`
		Action string `json:"action"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	req.Code = normalizeCode(req.Code)
	if req.Code == "" {
		writeJSON(w, map[string]any{"error": "缺少 code"})
		return
	}
	a.cfgSaveMu.Lock()
	pool := a.effectivePool()
	if req.Action == "add" {
		for _, c := range pool {
			if c == req.Code {
				a.cfgSaveMu.Unlock()
				writeJSON(w, map[string]any{"error": "已在候选池"})
				return
			}
		}
		pool = append(pool, req.Code)
	} else if req.Action == "remove" {
		newPool := []string{}
		for _, c := range pool {
			if c != req.Code {
				newPool = append(newPool, c)
			}
		}
		pool = newPool
	} else {
		a.cfgSaveMu.Unlock()
		writeJSON(w, map[string]any{"error": "未知操作"})
		return
	}
	c := a.config()
	c.Pool = pool
	if err := config.Save("config.json", c); err != nil {
		a.cfgSaveMu.Unlock()
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.setConfig(c)
	config.SetGlobal(c)
	a.mgr.SetConfig(c)
	a.cfgSaveMu.Unlock()
	writeJSON(w, map[string]any{"ok": true, "pool": a.poolWithNames()})
}

// 新闻舆情（60 秒进程内缓存，避免每个会员请求都打外部接口）
func (a *app) handleNews(w http.ResponseWriter, r *http.Request) {
	// 用户可在「数据与来源」选择资讯优先来源；未选择时按平台默认顺序。
	pref := ""
	for _, p := range a.db.ListUserSourcePrefs(a.uid, "news") {
		if p.Enabled == 1 {
			pref = p.SourceID
			break
		}
	}
	a.newsCache.mu.Lock()
	defer a.newsCache.mu.Unlock()
	if len(a.newsCache.items) > 0 && a.newsCache.key == pref && time.Since(a.newsCache.at) < time.Minute {
		if a.newsCache.source != "" && a.uid > 0 {
			_ = a.db.AddSourceUsage(a.uid, a.newsCache.source, 1, 0, 0, 0)
		}
		writeJSON(w, map[string]any{"items": a.newsCache.items, "cached": true, "source": a.newsCache.source, "preferred": pref})
		return
	}
	start := time.Now()
	items, source := news.New().FetchPreferred(pref)
	latency := int(time.Since(start).Milliseconds())
	if len(items) > 0 {
		a.newsCache.items = items
		a.newsCache.at = time.Now()
		a.newsCache.source = source
		a.newsCache.key = pref
	}
	if source != "" && a.uid > 0 {
		failures := 0
		if len(items) == 0 {
			failures = 1
		}
		_ = a.db.AddSourceUsage(a.uid, source, 1, failures, 0, latency)
	}
	writeJSON(w, map[string]any{"items": items, "source": source, "preferred": pref})
}

// 简报
func (a *app) handleBrief(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		brief := a.l.GenerateBrief()
		results := a.l.NotifySend("AI股灵每日简报", briefText(brief))
		// 记录推送日志
		if len(results) == 0 {
			a.store.AppendNotifyLog(&model.NotifyLog{Channel: "none", Title: "AI股灵每日简报", Status: "skipped", Detail: "未配置推送渠道或推送未启用", CreatedAt: time.Now()})
		}
		for _, res := range results {
			status, detail := "ok", ""
			if res.Err != nil {
				status, detail = "fail", res.Err.Error()
			}
			a.store.AppendNotifyLog(&model.NotifyLog{Channel: res.Channel, Title: "AI股灵每日简报", Content: briefText(brief), Status: status, Detail: detail, CreatedAt: time.Now()})
		}
		writeJSON(w, map[string]any{"ok": true, "brief": brief, "notify": results})
		return
	}
	brief := a.l.GetLastBrief()
	writeJSON(w, brief)
}

func briefText(b model.DaySummary) string {
	s := fmt.Sprintf("总资产: %.2f\n现金: %.2f\n持仓: %d只\n日盈亏: %.2f (%.2f%%)\n成交: %d笔",
		b.TotalAssets, b.Cash, b.Positions, b.DayProfit, b.DayProfitPct, len(b.Trades))
	if b.LLMComment != "" {
		s += "\nAI分析: " + b.LLMComment
	}
	return s
}

// handleNotifyTest 推送渠道测试
func (a *app) handleNotifyTest(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	results := []notify.ChannelResult{}
	if a.l != nil {
		results = a.l.NotifySend("AI股灵测试消息", "这是一条渠道连通性测试消息。如果收到说明推送配置正常。")
	} else {
		results = notify.New(a.config().Notify).SendWithDetail("AI股灵测试消息", "这是一条渠道连通性测试消息。如果收到说明推送配置正常。")
	}
	for _, res := range results {
		status, detail := "ok", ""
		if res.Err != nil {
			status, detail = "fail", res.Err.Error()
		}
		_ = a.db.User(0).AppendNotifyLog(&model.NotifyLog{Channel: res.Channel, Title: "渠道测试", Content: "测试消息", Status: status, Detail: detail, CreatedAt: time.Now()})
	}
	writeJSON(w, map[string]any{"ok": true, "results": results})
}

// handleNotifyHistory 推送历史
func (a *app) handleNotifyHistory(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.AdminNotifyLogs(100))
}

// recordAudit 记录审计日志（不阻塞业务）。
// 玩家请求写入自己的账本；管理端请求没有用户业务引擎，写入全局审计（user_id=0）。
func (a *app) recordAudit(user, action, detail string) {
	l := &model.AuditLog{User: user, Action: action, Detail: detail, CreatedAt: time.Now()}
	if a.store != nil {
		_ = a.store.AppendAudit(l)
		return
	}
	_ = a.db.User(0).AppendAudit(l)
}

// handleAudit 管理端全站审计日志（最近 200 条）。
func (a *app) handleAudit(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.LoadAllAudit(200))
}

// handleBackup 备份数据（打包 data 目录为 zip 并下载）
func (a *app) handleBackup(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	// WAL checkpoint 保证备份内数据库是一致的单文件快照。
	if err := a.db.Checkpoint(); err != nil {
		log.Printf("[backup] wal checkpoint 失败: %v", err)
	}
	src := "data"
	name := fmt.Sprintf("aiguling-backup-%s.zip", time.Now().Format("20060102-150405"))
	dest := filepath.Join("backups", name)
	if err := os.MkdirAll("backups", 0700); err != nil {
		writeJSON(w, map[string]any{"error": "创建备份目录失败: " + err.Error()})
		return
	}
	zf, err := os.Create(dest)
	if err != nil {
		writeJSON(w, map[string]any{"error": "创建备份文件失败: " + err.Error()})
		return
	}
	defer zf.Close()
	zw := zip.NewWriter(zf)
	// 仅备份恢复所需的最小集合：SQLite 主库 + 脱敏配置。
	// data 目录中的 secret.key/token.key、管理员初始密码、日志、临时文件一律不得进入可下载备份。
	dbData, readErr := os.ReadFile(filepath.Join(src, "aiguling.db"))
	if readErr != nil {
		zw.Close()
		writeJSON(w, map[string]any{"error": "读取数据库失败: " + readErr.Error()})
		return
	}
	bc := a.config()
	bc.LLM.APIKey = ""
	bc.WebSearch.APIKey = ""
	bc.Notify.Email.Password = ""
	bc.Auth.Password = ""
	for i := range bc.Auth.Accounts {
		bc.Auth.Accounts[i].Password = ""
	}
	cfgData, _ := json.MarshalIndent(bc, "", "  ")
	for _, e := range []struct {
		name string
		data []byte
	}{
		{"aiguling.db", dbData},
		{"config.json", cfgData},
	} {
		fw, createErr := zw.Create(e.name)
		if createErr != nil {
			zw.Close()
			writeJSON(w, map[string]any{"error": "备份打包失败: " + createErr.Error()})
			return
		}
		if _, writeErr := fw.Write(e.data); writeErr != nil {
			zw.Close()
			writeJSON(w, map[string]any{"error": "备份写入失败: " + writeErr.Error()})
			return
		}
	}
	if err := zw.Close(); err != nil {
		writeJSON(w, map[string]any{"error": "备份写入失败: " + err.Error()})
		return
	}
	a.recordAudit(currentUser(r), "backup", "生成备份 "+name+"（仅含数据库与配置，不含密钥/口令/日志）")
	writeJSON(w, map[string]any{"ok": true, "file": name, "path": dest,
		"notice": "备份仅包含 aiguling.db 与脱敏 config.json（不含 API Key、口令、密钥、日志）；恢复加密 API Key 需单独保留 data/secret.key 与 data/token.key"})
}

// handleBackupDownload 下载备份文件
func (a *app) handleBackupDownload(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	name := filepath.Base(r.URL.Query().Get("file"))
	if name == "" || name == "." || name == ".." {
		http.Error(w, "bad file", 400)
		return
	}
	full := filepath.Join("backups", name)
	data, err := os.ReadFile(full)
	if err != nil {
		http.Error(w, "备份文件不存在", 404)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename="+name)
	a.recordAudit(currentUser(r), "backup_download", "下载备份 "+name)
	w.Write(data)
}

// handleStatus 系统状态（行情源/LLM/DB）
func (a *app) handleStatus(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	// 行情源连通性
	tencentOK, sinaOK := false, false
	if qs, err := a.cache.GetQuotes([]string{"sh600036"}); err == nil && len(qs) > 0 {
		tencentOK = true
	}
	info := map[string]any{
		"server":               "running",
		"uptime":               time.Since(a.startedAt).Round(time.Second).String(),
		"db":                   "sqlite:" + a.dbPath,
		"llm":                  a.config().LLM.Enabled,
		"llm_priority":         a.config().LLM.Priority,
		"auto_execute":         a.config().AutoExecute.Enabled,
		"notify":               a.config().Notify.Enabled,
		"quote_source_tencent": tencentOK,
		"quote_source_sina":    sinaOK,
		"version":              appVersion,
	}
	writeJSON(w, info)
}

// handleMomentum 候选池动量排行（近5/20日涨幅，真实K线）
func (a *app) handleMomentum(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	codes := a.effectivePool()
	a.mu.Unlock()
	type row struct {
		Code  string  `json:"code"`
		Name  string  `json:"name"`
		Price float64 `json:"price"`
		Pct5  float64 `json:"pct5"`
		Pct20 float64 `json:"pct20"`
	}
	var list []row
	for _, c := range codes {
		bars, err := a.cache.GetBars(c, 25)
		if err != nil || len(bars) < 2 {
			continue
		}
		last := bars[len(bars)-1].Close
		pct := func(offset int) float64 {
			i := len(bars) - 1 - offset
			if i < 0 || bars[i].Close <= 0 {
				return 0
			}
			return (last/bars[i].Close - 1) * 100
		}
		name := config.DefaultNames[c]
		if name == "" {
			name = sectorNames[c]
		}
		list = append(list, row{Code: c, Name: name, Price: last, Pct5: pct(5), Pct20: pct(20)})
	}
	// 按 20 日动量降序
	sort.Slice(list, func(i, j int) bool { return list[i].Pct20 > list[j].Pct20 })
	writeJSON(w, list)
}

// handleSectors 板块速览（候选池行情按行业聚合）
func (a *app) handleSectors(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	codes := a.effectivePool()
	a.mu.Unlock()
	quotes, _ := a.cache.GetQuotes(codes)
	agg := map[string]struct {
		sumPct         float64
		count          int
		up, down, flat int
		names          []string
	}{}
	for _, c := range codes {
		q, ok := quotes[c]
		if !ok {
			continue
		}
		if a.scope != nil && !a.scope.AllowsStock(c, q.Name) {
			continue
		}
		sec := sectorOf(c)
		g := agg[sec]
		g.sumPct += q.ChangePct
		g.count++
		g.names = append(g.names, q.Name)
		if q.ChangePct > 0 {
			g.up++
		} else if q.ChangePct < 0 {
			g.down++
		} else {
			g.flat++
		}
		agg[sec] = g
	}
	var list []map[string]any
	for sec, g := range agg {
		avg := 0.0
		if g.count > 0 {
			avg = g.sumPct / float64(g.count)
		}
		list = append(list, map[string]any{"sector": sec, "avg_pct": avg, "count": g.count, "up": g.up, "down": g.down, "stocks": g.names})
	}
	writeJSON(w, list)
}

// handleDividend 模拟分红派息（对持仓按每股分红发放现金）
func (a *app) handleDividend(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Code     string  `json:"code"`
		PerShare float64 `json:"per_share"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	req.Code = normalizeCode(req.Code)
	if req.PerShare <= 0 {
		writeJSON(w, map[string]any{"error": "每股分红必须大于0"})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	idx := -1
	for i := range a.acct.Positions {
		if a.acct.Positions[i].Code == req.Code {
			idx = i
			break
		}
	}
	if idx < 0 {
		writeJSON(w, map[string]any{"error": "未持有该股票，无法派息"})
		return
	}
	p := &a.acct.Positions[idx]
	amount := float64(p.Shares) * req.PerShare
	a.acct.Cash += amount
	a.acct.UpdatedAt = time.Now()
	if err := a.store.SaveAccount(a.acct); err != nil {
		writeJSON(w, map[string]any{"error": "保存账户失败: " + err.Error()})
		return
	}
	a.store.AppendFlow("dividend", amount, a.acct.Cash, fmt.Sprintf("分红派息 %s 每股%.2f", p.Name, req.PerShare))
	a.recordAudit(currentUser(r), "分红派息", fmt.Sprintf("%s %d股 × %.2f = %.2f 元", p.Name, p.Shares, req.PerShare, amount))
	writeJSON(w, map[string]any{"ok": true, "name": p.Name, "shares": p.Shares, "per_share": req.PerShare, "amount": amount})
}

// handlePnl 个股盈亏（持仓实时 + 已实现盈亏汇总）
func (a *app) handlePnl(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// 已实现盈亏：卖出金额 - 平均成本（简化按卖出笔汇总）
	realized := 0.0
	trades := a.trades
	posMap := map[string]int{}
	for i := range a.acct.Positions {
		posMap[a.acct.Positions[i].Code] = i
	}
	for _, t := range trades {
		if t.Side != "sell" {
			continue
		}
		realized += (t.Price - 0) * float64(t.Shares) // 卖出收入计入现金，此处仅统计卖出金额
	}
	// 持仓盈亏明细
	var list []map[string]any
	for _, p := range a.acct.Positions {
		list = append(list, map[string]any{
			"code": p.Code, "name": p.Name, "shares": p.Shares,
			"avg_cost": p.AvgCost, "current_price": p.CurrentPrice,
			"market_value": p.MarketValue, "profit": p.Profit,
			"profit_pct": p.ProfitPct,
		})
	}
	writeJSON(w, map[string]any{"positions": list, "realized_sell_amount": realized})
}

func currentUser(r *http.Request) string {
	if r == nil {
		return ""
	}
	if c, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && c != nil {
		return c.username
	}
	return ""
}

// 重置账户
func (a *app) handleReset(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	uid := a.uid
	a.stopUserAutomation(uid, "reset")
	st := a.db.User(uid)
	if err := st.Reset(); err != nil {
		writeJSON(w, map[string]any{"error": "重置失败: " + err.Error()})
		return
	}
	a.mgr.Drop(uid)
	l := a.mgr.For(uid)
	l.SetMode("manual")
	a.l = l
	a.store = st
	a.acct = l.Account()
	a.trades = []model.Trade{}
	a.recordAudit(currentUser(r), "重置账户", "清空用户业务数据并停止自动交易")
	writeJSON(w, map[string]any{"ok": true, "msg": "账户已重置"})
}

// 统计指标
func (a *app) handleStats(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	stats := a.l.GetStats()
	a.mu.Unlock()
	writeJSON(w, stats)
}

// handleMonthly 月度对账（按日记账聚合为月报）
func (a *app) handleMonthly(w http.ResponseWriter, r *http.Request) {
	days := a.store.RecentDays(400)
	months := map[string]map[string]any{}
	var order []string
	for _, d := range days {
		ym := d.Date[:7]
		if _, ok := months[ym]; !ok {
			months[ym] = map[string]any{"month": ym, "start_assets": d.TotalAssets, "end_assets": d.TotalAssets, "profit": 0.0, "profit_pct": 0.0, "days": 0, "win_days": 0}
			order = append(order, ym)
		}
		m := months[ym]
		m["end_assets"] = d.TotalAssets
		m["profit"] = m["profit"].(float64) + d.DayProfit
		m["days"] = m["days"].(int) + 1
		if d.DayProfit > 0 {
			m["win_days"] = m["win_days"].(int) + 1
		}
	}
	list := make([]map[string]any, 0, len(order))
	for _, ym := range order {
		m := months[ym]
		if start, ok := m["start_assets"].(float64); ok && start > 0 {
			m["profit_pct"] = m["profit"].(float64) / start * 100
		}
		list = append(list, m)
	}
	writeJSON(w, list)
}

// handleBehavior 交易行为分析（从交易历史统计）
func (a *app) handleBehavior(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	trades := a.trades
	buyCnt, sellCnt := 0, 0
	// 已平仓盈亏：同股票买入均价 vs 卖出均价
	closed := map[string]struct {
		buyAmt      float64
		buyQty      int
		sellAmt     float64
		sellQty     int
		buys, sells int
	}{}
	// 追涨杀跌：买入当天涨幅>3%（情绪化）
	chaseBuy, panicSell := 0, 0
	openPos := map[string]bool{}
	for _, p := range a.acct.Positions {
		openPos[p.Code] = true
	}
	for _, t := range trades {
		if t.Side == "buy" {
			buyCnt++
			c := closed[t.Code]
			c.buyAmt += t.Price * float64(t.Shares)
			c.buyQty += t.Shares
			c.buys++
			closed[t.Code] = c
		} else {
			sellCnt++
			c := closed[t.Code]
			c.sellAmt += t.Price * float64(t.Shares)
			c.sellQty += t.Shares
			c.sells++
			closed[t.Code] = c
		}
	}
	var wins, losses []float64
	for _, c := range closed {
		if c.buyQty == 0 || c.sellQty == 0 {
			continue
		}
		avgBuy := c.buyAmt / float64(c.buyQty)
		avgSell := c.sellAmt / float64(c.sellQty)
		pnl := (avgSell - avgBuy) * float64(c.sellQty)
		if pnl >= 0 {
			wins = append(wins, pnl)
		} else {
			losses = append(losses, pnl)
		}
	}
	winRate := 0.0
	if len(wins)+len(losses) > 0 {
		winRate = float64(len(wins)) / float64(len(wins)+len(losses)) * 100
	}
	winSum, lossSum := 0.0, 0.0
	for _, w := range wins {
		winSum += w
	}
	for _, l := range losses {
		lossSum += l
	}
	profitRatio := 0.0
	if lossSum != 0 {
		profitRatio = winSum / -lossSum
	}
	// 持仓集中度：最大单票市值占比
	totalMV := 0.0
	maxMV := 0.0
	var maxName string
	for _, p := range a.acct.Positions {
		totalMV += p.MarketValue
		if p.MarketValue > maxMV {
			maxMV = p.MarketValue
			maxName = p.Name
		}
	}
	concentration := 0.0
	if totalMV > 0 {
		concentration = maxMV / totalMV * 100
	}
	writeJSON(w, map[string]any{
		"total_trades": len(trades), "buy_count": buyCnt, "sell_count": sellCnt,
		"closed_pairs":      len(wins) + len(losses),
		"win_rate":          round2(winRate),
		"profit_ratio":      round2(profitRatio),
		"net_closed_profit": round2(winSum + lossSum),
		"max_position":      maxName, "concentration": round2(concentration),
		"chase_buy": chaseBuy, "panic_sell": panicSell,
		"open_positions": len(openPos),
	})
}

// handleEvolve 进化记录
func (a *app) handleEvolve(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.store.LoadEvolveLogs(50))
}

// handleBacktest 历史K线策略回测
func (a *app) handleBacktest(w http.ResponseWriter, r *http.Request) {
	code := strings.ToLower(r.URL.Query().Get("code"))
	if code == "" {
		code = "sh600036"
	}
	code = normalizeCode(code)
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 {
		days = 120
	}
	strategy := r.URL.Query().Get("strategy")
	if strategy == "" {
		strategy = "balanced"
	}
	initial, _ := strconv.ParseFloat(r.URL.Query().Get("cash"), 64)
	if initial <= 0 {
		initial = 1000000
	}
	bars, err := a.cache.GetBars(code, 300)
	if err != nil || len(bars) == 0 {
		writeJSON(w, map[string]any{"error": "获取K线失败: " + errText(err)})
		return
	}
	res := backtest.Run(code, bars, days, strategy, initial)
	writeJSON(w, res)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// decodeJSON 解析请求体
func decodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// loadOrCreateSecret 读取或生成持久化令牌密钥（重启后登录态不失效）
func loadOrCreateSecret(path string) string {
	if b, err := os.ReadFile(path); err == nil && len(b) >= 16 {
		_ = os.Chmod(path, 0600)
		return string(b)
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("aiguling-%d", time.Now().UnixNano())
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	_ = os.WriteFile(path, []byte(hex.EncodeToString(b)), 0600)
	return hex.EncodeToString(b)
}
