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
	"aiguling/pkg/f10"
	"aiguling/pkg/gateway"
	"aiguling/pkg/llm"
	"aiguling/pkg/loop"
	"aiguling/pkg/marketboard"
	"aiguling/pkg/model"
	"aiguling/pkg/news"
	"aiguling/pkg/notify"
	"aiguling/pkg/order"
	"aiguling/pkg/proof"
	"aiguling/pkg/risk"
	"aiguling/pkg/sector"
	"aiguling/pkg/shadow"
	"aiguling/pkg/store"
	"aiguling/pkg/verify"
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

const (
	appVersion            = "7.34.7"
	newUserInitialCapital = 100000
)

type syncGate struct {
	mu      sync.Mutex
	running bool
}

type newsCache struct {
	mu         sync.Mutex
	at         time.Time
	feed       news.Feed
	refreshing bool
	done       chan struct{}
}

type app struct {
	mu           *sync.Mutex // 每请求：authGuard 未替换前为全局锁；登录后指向该用户独立锁
	cfgMu        *sync.RWMutex
	cfgSaveMu    *sync.Mutex // 串行化 config.json 读改写
	metaMu       *sync.Mutex // lastAuto/lastPreopen/lastAdvice 等全局元数据
	adminMu      *sync.Mutex // 管理员变更操作串行化（最后管理员保护）
	settleMu     *sync.Mutex // 排行榜结算串行化
	syncState    *syncGate   // 行情同步 single-flight（跨请求共享）
	healthMu     *sync.Mutex // 来源探活串行化，避免自动/手动检查重叠
	newsCache    *newsCache  // 新闻聚合缓存（跨请求共享，避免每请求复制失效）
	newsBuilder  *news.Service
	userLocks    *sync.Map
	mgr          *engine.Manager
	db           *store.DB
	cfg          *config.Config
	tokens       *auth.TokenManager
	adminTokens  *auth.TokenManager
	adminLogin   *adminLoginLimiter
	adminIPLogin *adminLoginLimiter
	login        *adminLoginLimiter
	startedAt    time.Time
	dbPath       string
	arena        *arena.Engine
	lastAuto     map[int64]time.Time // 每用户上次自动执行时间
	fastExit     map[int64]bool      // 每用户快速退出任务占位，避免重叠
	lastPreopen  map[int64]time.Time // 每用户上次盘前分析时间
	autopilot    *autopilot.Controller
	adviceSvc    *advice.Service
	lastAdvice   map[int64]time.Time // 每用户上次建议生成时间
	adviceBusy   map[int64]bool      // 每用户建议生成任务占位，避免重叠
	market       *marketboard.Service
	elig         *eligibility.Service
	orders       *order.Service
	shadow       *shadow.Service
	proof        *proof.Service
	oppCache     *opportunityCache
	f10          *f10.Client
	f10Mu        *sync.Map
	tushare      *verify.Client
	sampler      *quoteSampler
	riskUnit     *riskUnitCache
	scopeCache   *sync.Map
	deep         *deepScanStore
	ops          *opsControl

	// 以下为「每请求」视图，由 authGuard 按当前登录用户填充
	uid      int64
	username string
	l        *loop.Loop
	store    store.Store
	acct     *model.Account
	cache    *gateway.Gateway
	quotesFn func([]string) (map[string]map[string]any, error) // 可选行情提供器；测试注入，nil 时走行情网关
	trades   []model.Trade
	user     *model.User
	scope    *eligibility.Scope
	// adminLevel 每请求：管理端登录后的管理员等级（super/ops/viewer）
	adminLevel string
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
	// 密钥与初始口令统一放 secrets/，data/ 只保留数据库文件。
	store.SetSecretDir("secrets")
	db, err := store.OpenFromConfig(cfg, "data/aiguling.db")
	if err != nil {
		log.Fatalf("数据库存储初始化失败: %v", err)
	}
	defer db.Close()
	// 旧 JSON 数据自动迁移到 SQLite（仅首次）
	store.MigrateJSONToSQLite(db, "data")
	// 历史 AI 失败补写进专用日志表（幂等）
	db.BackfillTraceLogs()
	// 仅补齐空股票名称，不覆盖后台手工维护值
	db.BackfillStockNames(stockNames)

	// 新安装不再使用 admin/admin123：首次启动生成随机管理员密码，
	// 同时落盘到 secrets/INITIAL_ADMIN_PASSWORD.txt（0600），登录后应立即修改。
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
		_ = os.MkdirAll("secrets", 0700)
		_ = os.WriteFile("secrets/INITIAL_ADMIN_PASSWORD.txt", []byte("admin\n"+pass+"\n"), 0600)
		log.Printf("首次启动已生成管理员密码，见 secrets/INITIAL_ADMIN_PASSWORD.txt（登录后请立即修改）")
	}

	// 已有实例若仍使用默认口令，启动时自动轮换并写入 secrets/INITIAL_ADMIN_PASSWORD.txt。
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
				_ = os.MkdirAll("secrets", 0700)
				_ = os.WriteFile("secrets/INITIAL_ADMIN_PASSWORD.txt", []byte("admin\n"+pass+"\n"), 0600)
				log.Printf("检测到默认管理员口令 admin123，已自动轮换；新密码见 secrets/INITIAL_ADMIN_PASSWORD.txt")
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
		secret = loadOrCreateSecret("secrets/token.key")
	}
	tokens := auth.NewTokenManager(secret, cfg.Auth.TokenTTLHours)
	adminTokens := auth.NewTokenManager(secret+"-admin-scope", cfg.Auth.TokenTTLHours)
	// 令牌版本存库：改密/禁用/重置后即使进程重启，旧令牌也不会复活。
	tokens.SetVersionResolver(db.TokenVersion)
	adminTokens.SetVersionResolver(db.TokenVersion)

	a := &app{
		mu: &sync.Mutex{}, cfgMu: &sync.RWMutex{}, cfgSaveMu: &sync.Mutex{},
		metaMu: &sync.Mutex{}, adminMu: &sync.Mutex{}, settleMu: &sync.Mutex{}, syncState: &syncGate{},
		healthMu:    &sync.Mutex{},
		newsCache:   &newsCache{},
		newsBuilder: news.NewBuilder(),
		userLocks:   &sync.Map{},
		mgr:         mgr, db: db, cfg: &cfg, tokens: tokens,
		adminTokens: adminTokens, adminLogin: newAdminLoginLimiter(), adminIPLogin: newAdminLoginIPLimiter(), login: newAdminLoginLimiter(),
		startedAt: time.Now(), dbPath: db.Path(),
		arena: arena.New(db, cache, cfg), lastAuto: map[int64]time.Time{},
		lastPreopen: map[int64]time.Time{}, fastExit: map[int64]bool{},
		autopilot: autopilot.New(db), adviceSvc: advice.New(db),
		lastAdvice: map[int64]time.Time{}, adviceBusy: map[int64]bool{},
		deep:       newDeepScanStore("data/deep_scan.json"),
		market:     marketboard.NewService(db),
		elig:       eligibility.NewService(db),
		oppCache:   newOpportunityCache(),
		f10:        f10.New(),
		f10Mu:      &sync.Map{},
		tushare:    verify.New(os.Getenv("AIGULING_TUSHARE_TOKEN")),
		sampler:    newQuoteSampler(),
		scopeCache: &sync.Map{},
		ops:        newOpsControl(),
	}
	// 恢复持久化的细粒度临时熔断锁（用户/品种/板块）。
	a.ops.ImportLocks(db.AdminSetting("locks"))
	a.orders = order.New(db, cache, cfg.EffectiveGame(), cfg.Execution)
	a.orders.SetAccountProvider(func(uid int64) *model.Account { return mgr.For(uid).Account() })
	a.orders.SetAccountLocker(func(uid int64) *sync.Mutex { return mgr.For(uid).AccountLock() })
	a.orders.SetTradingOpen(a.tradingOpen)
	a.orders.SetFillObserver(a.onOrderWorkerFill)
	a.orders.SetPortfolioLimits(risk.PortfolioLimitsFromConfig(cfg))
	a.orders.SetSectorProvider(sector.Name)
	a.riskUnit = newRiskUnitCache(cache, strategyParamsFor(cfg))
	a.orders.SetStopDistanceProvider(a.riskUnit.Get)
	a.orders.SetHaltProvider(a.ops.HaltReason)
	a.orders.SetBlockProvider(func(uid int64, code, side string) string {
		if u, err := db.GetUserByID(uid); err == nil && u != nil && u.Status == "frozen" {
			return "账号交易已冻结，仅可查看，请联系管理员解冻"
		}
		if msg := a.ops.UserBlockReason(uid); msg != "" {
			return msg
		}
		if side == "buy" {
			if msg := a.ops.SymbolBlockReason(code); msg != "" {
				return msg
			}
			return a.symbolBlockReason(code)
		}
		return ""
	})
	a.orders.SetEquityPeakProvider(func(uid int64) float64 {
		peak, err := db.User(uid).PeakEquity()
		if err != nil {
			peak = 0
		}
		// 账本尚未落库时，以初始资金作为回撤基准。
		if acct := mgr.For(uid).Account(); acct != nil && acct.InitialCapital > peak {
			peak = acct.InitialCapital
		}
		return peak
	})
	// 同一峰值口径下发到每个 AI 决策闸门，保证回撤熔断覆盖 AI 自主模式。
	mgr.SetEquityPeakProvider(func(uid int64) float64 {
		peak, err := db.User(uid).PeakEquity()
		if err != nil {
			peak = 0
		}
		if acct := mgr.For(uid).Account(); acct != nil && acct.InitialCapital > peak {
			peak = acct.InitialCapital
		}
		return peak
	})
	mgr.SetStopDistanceProvider(a.riskUnit.Get)
	mgr.SetHaltProvider(a.ops.HaltReason)
	mgr.SetOrderGateway(a.orders)
	mgr.SetMandateProvider(func(uid int64) *model.Mandate {
		if a.autopilot == nil {
			return nil
		}
		m, err := a.autopilot.Mandate(uid)
		if err != nil {
			return nil
		}
		return m
	})
	a.shadow = shadow.New(db, cfg.EffectiveExecution())
	mgr.SetShadow(a.shadow)
	a.proof = proof.New(db)
	go a.orders.RunWorker(ctx)
	a.market.Start(ctx)
	// 让 AI 决策候选池跟随全市场机会扫描，而不是固定自选池；失败时自动回退核心池。
	mgr.SetUniverseProvider(a.dynamicOpportunityUniverse)
	mgr.SetIndustryProvider(func(code string) string {
		snap := a.market.CachedSnapshot()
		if snap == nil {
			return ""
		}
		if st, ok := snap.ByCode[code]; ok && st != nil {
			return st.Industry
		}
		return ""
	})
	// 稳重模式可选过滤：用全市场快照补充 PE/总市值画像（快照未就绪时只按 ST/板块/波动等规则过滤）。
	mgr.SetRiskInfoProvider(func(code string) model.RiskInfo {
		snap := a.market.CachedSnapshot()
		if snap == nil {
			return model.RiskInfo{}
		}
		st, ok := snap.ByCode[code]
		if !ok || st == nil {
			return model.RiskInfo{}
		}
		return model.RiskInfo{Name: st.Name, PE: st.PE, TotalCap: st.TotalCap, OK: true}
	})
	// 主力资金净占比因子：优先使用分档资金流 MainRatio；兜底字段非零时使用 MainInflowRatio（均为百分比）。
	mgr.SetFlowProvider(func(code string) (float64, bool) {
		snap := a.market.CachedSnapshot()
		if snap == nil {
			return 0, false
		}
		st, ok := snap.ByCode[code]
		if !ok || st == nil {
			return 0, false
		}
		if st.Flow != nil {
			return st.Flow.MainRatio, true
		}
		if st.MainInflowRatio != 0 {
			return st.MainInflowRatio, true
		}
		return 0, false
	})
	// 扩展外部分类因子：中线趋势评分（LongScore）与投机热度（SpeculationScore），均为全市场快照字段（0~100）。
	mgr.SetScoreProvider(func(code string) (float64, float64, bool) {
		snap := a.market.CachedSnapshot()
		if snap == nil {
			return 0, 0, false
		}
		st, ok := snap.ByCode[code]
		if !ok || st == nil {
			return 0, 0, false
		}
		if st.LongScore <= 0 && st.SpeculationScore <= 0 {
			return 0, 0, false
		}
		return st.LongScore, st.SpeculationScore, true
	})
	// 组合风控行业归类：优先行情快照行业，缺失时回退到板块/白名单归类。
	a.orders.SetSectorProvider(func(code string) string {
		if snap := a.market.CachedSnapshot(); snap != nil {
			if st, ok := snap.ByCode[code]; ok && st != nil && st.Industry != "" {
				return st.Industry
			}
		}
		return sector.Name(code)
	})

	// 启动时先同步补跑上一交易日复盘，确保自动循环首轮决策就已带上复盘先导。
	a.dailyReviewTick(ctx)
	// 预加载所有 AI 用户（自主 + 建议），进程启动即按上一份配置恢复运行。
	a.loadAutoLoops()
	// 盘中自动执行调度（多用户，循环内检查各自模式与开关）；首轮立即执行，不等 1 分钟 ticker。
	go a.autoExecuteLoop(ctx)
	go a.autoFastExitLoop(ctx)
	// AI 建议定时生成：建议模式用户进程启动即生成第一轮，之后按 advice.interval_minutes 运行。
	go a.adviceLoop(ctx)
	// 空闲引擎回收：仅回收长时间未被请求/后台任务访问且账户锁空闲的 Loop，
	// 后台调度会按需 mgr.For 重建，避免长期运行累积每个登录用户的内存状态。
	go a.evictIdleLoopsLoop(ctx)
	go a.deepScanLoop(ctx)
	// 决策证据链：启动即补算前向收益，之后每 10 分钟增量评估。
	go a.proofLoop(ctx)
	// 每日 15:05 排行榜结算
	go a.rankSettleLoop(ctx)
	// 每日 15:30 日线/交易日历落库
	go a.dataSyncLoop(ctx)
	// 每日 15:35 收盘复盘（次日开盘前可补跑上一交易日）
	go a.dailyReviewLoop(ctx)
	// 每日 08:15 参数 AI 体检（每日一次，不合适时在授权入口提示）
	go a.paramAILoop(ctx)
	// 盘中每 5 分钟抽样复核行情主链（连续偏差则冷却该源）
	go a.quoteSampleLoop(ctx)
	// 数据来源自动健康检查（默认关闭，管理端开启后按间隔执行）
	go a.sourceHealthLoop(ctx)
	// 资讯聚合后台刷新与来源可靠性巡检（60 秒）
	go a.newsRefreshLoop(ctx)
	// 每日自动备份与保留策略（AIGULING_AUTO_BACKUP=0 可关闭）
	go a.backupLoop(ctx)
	// 运维日志保留策略（登录事件/系统日志/任务/来源事件）
	go a.retentionLoop(ctx)
	// 阈值自动告警巡检（行情源失败/任务失败/备份超期/接口 5xx），新告警自动外呼
	go a.alertWatchLoop(ctx)
	// 启动时立即补一次行情同步，不等待 20 秒。
	go a.startSync()
	// 收盘快照 + 跨源对账：默认随 15:30 定时执行，设置 AIGULING_SNAPSHOT_ON_START=1 可在启动时立即跑一遍
	if os.Getenv("AIGULING_SNAPSHOT_ON_START") == "1" {
		go func() { time.Sleep(90 * time.Second); a.snapshotOnStart() }()
	}
	// 行情抽样自检：AIGULING_QUOTE_SAMPLE_ON_START=1 时启动 30 秒后立刻抽一次（忽略交易时段，仅用于验证）
	if os.Getenv("AIGULING_QUOTE_SAMPLE_ON_START") == "1" {
		go func() {
			time.Sleep(30 * time.Second)
			c, cancel := context.WithTimeout(context.Background(), quoteSampleAttempt)
			defer cancel()
			a.sampleQuotes(c)
		}()
	}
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
	playerMux.HandleFunc("/assets/", a.handlePlayerAsset)
	playerMux.HandleFunc("/", a.handleIndex)
	playerMux.HandleFunc("/api/login", a.handleLogin)
	playerMux.HandleFunc("/api/register", a.handleRegister)
	playerMux.HandleFunc("/api/session", a.handleSession)
	playerMux.HandleFunc("/api/logout", a.handleLogout)
	playerMux.HandleFunc("/api/sources/", a.authGuard(http.HandlerFunc(a.handleUserSources)))
	playerMux.HandleFunc("/api/market/", a.authGuard(http.HandlerFunc(a.handleMarket)))
	playerMux.HandleFunc("/api/ai/opportunities", a.authGuard(http.HandlerFunc(a.handleAIOpportunities)))

	// 玩家 API：保留现有路径，使用玩家令牌。
	for _, p := range []string{
		"/api/home", "/api/data", "/api/preview", "/api/fund", "/api/ledger", "/api/report",
		"/api/trades", "/api/pool", "/api/news", "/api/brief",
		"/api/stats", "/api/withdraw", "/api/flows", "/api/moneyflow", "/api/kline", "/api/indexes",
		"/api/watchlist", "/api/decisions", "/api/pnl", "/api/monthly",
		"/api/behavior", "/api/backtest", "/api/backtest/portfolio", "/api/evolve", "/api/sectors",
		"/api/momentum", "/api/me", "/api/me/llm", "/api/me/llm/select", "/api/me/llm/personal", "/api/me/mode", "/api/me/run-auto",
		"/api/me/mandate", "/api/me/mandate/ai", "/api/me/autopilot", "/api/me/autopilot/runs", "/api/rank",
		"/api/advice", "/api/advice/stats", "/api/trace", "/api/logs", "/api/game",
		"/api/me/tasks",
		"/api/me/eligibility", "/api/me/eligibility/apply", "/api/me/eligibility/quiz",
		"/api/orders", "/api/health/full", "/api/journal", "/api/journal/export", "/api/journal/review",
		"/api/risk/portfolio", "/api/instrument/spec",
		"/api/attribution", "/api/shadow", "/api/strategies", "/api/proof",
		"/api/daily-review",
		"/api/interact", "/api/interact/ask", "/api/interact/forecast",
	} {
		playerMux.HandleFunc(p, a.authGuard(http.HandlerFunc(a.routeAPI(p))))
	}
	playerMux.HandleFunc("/api/news/", a.authGuard(http.HandlerFunc(a.handleNewsExtra)))
	playerMux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[api] 玩家端口未注册接口：%s %s", r.Method, r.URL.Path)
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
	adminMux.HandleFunc("/api/admin/metrics", a.adminAuthGuard(http.HandlerFunc(handleAdminMetrics)))

	// 管理 API：新路径使用管理令牌；保留的少量历史路径（如参数版本接口）同样只接受管理令牌。
	for _, p := range []string{
		"/api/admin/settle", "/api/admin/sync",
		"/api/admin/config", "/api/admin/config/default",
		"/api/admin/notify/test", "/api/admin/notify/history", "/api/admin/backup",
		"/api/admin/backup/download",
		"/api/admin/ops/risk",
		"/api/admin/ops/fault", "/api/admin/ops/circuit",
		"/api/admin/ops/attribution", "/api/admin/ops/shadow",
		"/api/admin/ops/overview", "/api/admin/daily-reviews",
	} {
		adminMux.HandleFunc(p, a.adminAuthGuard(http.HandlerFunc(a.routeAPI(p))))
	}
	adminMux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[api] 管理端口未注册接口：%s %s", r.Method, r.URL.Path)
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
	playerSrv.Handler = withRouteMetrics(withRequestLimit(playerMux, 1<<20))
	adminSrv := newHTTPServer(adminAddr)
	adminSrv.Handler = withRouteMetrics(withRequestLimit(adminMux, 2<<20))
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
		// /api/preview 与 /api/me/run-auto 在请求内同步执行 LLM 复核（预算 240s，
		// 含工具阶段与无工具收口；实测 MiniMax-M4 高推理可达 80–180s）；60s 写超时会让后端已执行但前端收不到响应。
		// 360s 覆盖 LLM 预算 + 行情/落库开销。
		WriteTimeout: 360 * time.Second,
		IdleTimeout:  90 * time.Second,
	}
}

// withRequestLimit 为所有 API/页面请求设置统一请求体上限，避免无界 JSON 解析占用内存。
func withRequestLimit(next http.Handler, maxBytes int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		}
		next.ServeHTTP(w, r)
	})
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
	for i := range c.LLM.Models {
		if c.LLM.Models[i].APIKey != "" {
			c.LLM.Models[i].APIKey = "******"
		}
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
	oldModelKeys := map[string]string{}
	for _, m := range old.LLM.Models {
		if m.APIKey != "" {
			oldModelKeys[m.ID] = m.APIKey
		}
	}
	if nc.LLM.APIKey == "" || nc.LLM.APIKey == "******" {
		nc.LLM.APIKey = old.LLM.APIKey
		if nc.LLM.APIKey == "" {
			// 旧单模型回滚：当前版本可能已把旧 Key 迁移到 legacy 模型条目。
			nc.LLM.APIKey = oldModelKeys[config.LegacyPlatformModelID]
		}
	}
	for i := range nc.LLM.Models {
		if nc.LLM.Models[i].APIKey == "" || nc.LLM.Models[i].APIKey == "******" {
			if k := oldModelKeys[nc.LLM.Models[i].ID]; k != "" {
				nc.LLM.Models[i].APIKey = k
			} else if nc.LLM.Models[i].ID == config.LegacyPlatformModelID && old.LLM.APIKey != "" {
				// 旧版单模型首次迁移为模型目录时，按 legacy 条目回填已保存的 Key。
				nc.LLM.Models[i].APIKey = old.LLM.APIKey
			}
		}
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

func llmReasoningJS() string {
	b, _ := json.Marshal(llm.ReasoningProfiles())
	profiles := strings.ReplaceAll(string(b), "</", "<\\/")
	return `var LLM_REASONING_PROFILES = ` + profiles + `;
function llmReasoningSpecFor(provider, model){
  var m = String(model == null ? '' : model).trim().toLowerCase();
  var list = (typeof LLM_REASONING_PROFILES !== 'undefined' && Array.isArray(LLM_REASONING_PROFILES)) ? LLM_REASONING_PROFILES : [];
  if(m){
    for(var i=0;i<list.length;i++){
      var p = list[i] || {};
      var all = Array.isArray(p.match_all) ? p.match_all : [];
      var any = Array.isArray(p.match_any) ? p.match_any : [];
      var ex = Array.isArray(p.exclude_any) ? p.exclude_any : [];
      var ok = true, k = 0, t = '';
      for(k=0;k<all.length;k++){ t=String(all[k]).toLowerCase(); if(m.indexOf(t)<0){ok=false;break;} }
      if(!ok) continue;
      if(any.length){
        ok=false;
        for(k=0;k<any.length;k++){ t=String(any[k]).toLowerCase(); if(m.indexOf(t)>=0){ok=true;break;} }
        if(!ok) continue;
      }
      for(k=0;k<ex.length;k++){ t=String(ex[k]).toLowerCase(); if(m.indexOf(t)>=0){ok=false;break;} }
      if(!ok) continue;
      return p;
    }
  }
  return {key:'unsupported',label:'未识别模型',param:'',default:'',options:[],hint:'未识别到该模型支持推理强度参数，调用时保持不传，由大模型默认执行。'};
}
function llmReasoningEsc(s){
  return String(s == null ? '' : s).replace(/[&<>"']/g, function(c){
    return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];
  });
}
function llmReasoningOptionLabel(spec, opt){
  var label = String((opt && opt.label) || (opt && opt.value) || '');
  var val = String((opt && opt.value) || '');
  if((opt && opt.recommended) || (spec && String(spec.default || '') === val && val !== '')) label += ' · 默认推荐';
  return label;
}
function llmReasoningSelectOptionsHTML(provider, model, selected){
  var spec = llmReasoningSpecFor(provider, model);
  var opts = Array.isArray(spec.options) ? spec.options : [];
  if(!opts.length) return '<option value="">默认（该模型不启用推理强度参数）</option>';
  var want = String(selected == null ? '' : selected), has = false, i = 0;
  for(i=0;i<opts.length;i++){ if(String(opts[i].value) === want){ has = true; break; } }
  if(!has) want = String(spec.default || opts[0].value || '');
  var html = '';
  for(i=0;i<opts.length;i++){
    var o = opts[i] || {}, val = String(o.value || '');
    html += '<option value="' + llmReasoningEsc(val) + '"' + (val === want ? ' selected' : '') + '>' + llmReasoningEsc(llmReasoningOptionLabel(spec, o)) + '</option>';
  }
  return html;
}
function llmReasoningRenderSelect(sel, provider, model, selected, hintEl){
  if(!sel) return;
  var spec = llmReasoningSpecFor(provider, model);
  var opts = Array.isArray(spec.options) ? spec.options : [];
  sel.innerHTML = '';
  if(!opts.length){
    var empty = document.createElement('option');
    empty.value = ''; empty.textContent = '默认（该模型不启用推理强度参数）';
    sel.appendChild(empty); sel.value = ''; sel.disabled = true;
    if(hintEl) hintEl.textContent = String(spec.hint || '');
    return;
  }
  var want = String(selected == null ? '' : selected), has = false, i = 0;
  for(i=0;i<opts.length;i++){ if(String(opts[i].value) === want){ has = true; break; } }
  if(!has) want = String(spec.default || opts[0].value || '');
  for(i=0;i<opts.length;i++){
    var o = opts[i] || {}, opt = document.createElement('option');
    opt.value = String(o.value || ''); opt.textContent = llmReasoningOptionLabel(spec, o);
    sel.appendChild(opt);
  }
  sel.disabled = false;
  sel.value = want;
  if(hintEl) hintEl.textContent = String(spec.hint || '');
}`
}

func renderPageTemplate(tpl string) string {
	html := strings.ReplaceAll(tpl, "{{VERSION}}", appVersion)
	html = strings.ReplaceAll(html, "{{UIKIT_CSS}}", uiKitCSS+pageLoaderCSS)
	html = strings.ReplaceAll(html, "{{UIKIT_JS}}", strings.ReplaceAll(uiKitJS, "{{LLM_REASONING_JS}}", llmReasoningJS()))
	html = strings.ReplaceAll(html, "{{PAGELOADER_JS}}", pageLoaderJS)
	html = strings.ReplaceAll(html, "{{MARKET_CSS}}", marketCSS)
	html = strings.ReplaceAll(html, "{{MARKET_HTML}}", marketHTML)
	html = strings.ReplaceAll(html, "{{MARKET_JS}}", marketJS)
	return html
}

func (a *app) handleIndex(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w)
	// 页面仍使用内联 onclick 等事件处理器与内联 style 属性，目前无法安全移除
	// unsafe-inline；外部化脚本/样式后补齐 object-src/base-uri/form-action 收敛面。
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	bundle := playerPageCache.get(pageHTML)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", bundle.ETag)
	w.Header().Set("Vary", "Accept-Encoding")
	if etagMatches(r.Header.Get("If-None-Match"), bundle.ETag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := bundle.HTML
	if acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		body = bundle.Gzip
	}
	_, _ = w.Write(body)
}

// loadAutoLoops 启动时预加载所有 AI 用户（自主 + 建议）。
// 进程启动即恢复上一份配置，不等待人工打开页面或手动恢复。
func (a *app) loadAutoLoops() {
	for _, u := range a.db.ListMembers() {
		if u.Status != "active" || u.Role == "admin" {
			continue
		}
		mode := a.db.LoadUserLLM(u.ID).Mode
		if mode == "" {
			mode = "advise"
		}
		if mode != "auto" && mode != "advise" {
			continue
		}
		a.mgr.For(u.ID)
		if mode == "auto" {
			if rt, err := a.autopilot.Recover(u.ID); err == nil {
				log.Printf("[autopilot] 用户%d 启动恢复 status=%s next_run=%v", u.ID, rt.Status, rt.NextRunAt)
			} else {
				log.Printf("[autopilot] 用户%d 启动恢复失败: %v", u.ID, err)
			}
		}
	}
}

// evictIdleLoopsLoop 定期回收空闲用户引擎。TTL 高于手动 Preview 的 HTTP 超时（4 分钟），
// 且底层 EvictIdle 会跳过账户锁被占用或后台任务 Pin 住的 Loop。
func (a *app) evictIdleLoopsLoop(ctx context.Context) {
	const (
		idleTTL      = 30 * time.Minute
		evictPeriod  = 5 * time.Minute
		startupDelay = 2 * time.Minute
	)
	timer := time.NewTimer(startupDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}
	ticker := time.NewTicker(evictPeriod)
	defer ticker.Stop()
	for {
		if evicted := a.mgr.EvictIdle(idleTTL); len(evicted) > 0 {
			log.Printf("[engine] 回收空闲引擎 %d 个: %v", len(evicted), evicted)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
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
	if u.Status != "active" && u.Status != "frozen" {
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
		"role": u.Role, "avatar": u.Avatar, "user_id": u.ID, "frozen": u.Status == "frozen",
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
	if err != nil || u == nil || (u.Status != "active" && u.Status != "frozen") || u.Role == "admin" {
		writeJSON(w, map[string]any{"ok": true, "logged_in": false, "version": appVersion})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "logged_in": true, "username": u.Username, "nickname": u.Nickname, "version": appVersion, "frozen": u.Status == "frozen"})
}

// handleRegister 注册新玩家：创建身份并强制发放 10 万初始资金。
func (a *app) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	// 注册是未认证入口：按来源 IP 限制尝试次数，防止批量注册与用户名探测。
	if ok, wait := allowRegisterAttempt(r); !ok {
		mins := int(wait.Minutes()) + 1
		if mins < 1 {
			mins = 1
		}
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": fmt.Sprintf("注册请求过于频繁，请约 %d 分钟后重试", mins), "code": 429})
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
	u, err := a.db.CreateMemberWithInitialCapital(username, hash, salt, nick, "a1", newUserInitialCapital)
	if err != nil {
		writeJSON(w, map[string]any{"error": "创建账号失败: " + err.Error()})
		return
	}
	// 初始资金已随账号创建写入；后续可在「设置 → 资金管理」自行追加。
	ul := a.db.LoadUserLLM(u.ID)
	ul.Mode = "advise"
	_ = a.db.SaveUserLLM(ul)

	token := a.tokens.Issue(u.ID)
	setAuthCookie(w, r, playerCookie, token, a.config().Auth.TokenTTLHours)
	writeJSON(w, map[string]any{
		"ok": true, "user_id": u.ID, "nickname": nick, "role": "member",
		"initial_capital": newUserInitialCapital, "version": appVersion,
	})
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
	allowed := false
	if ok && uid > 0 {
		if u, err := a.db.GetUserByID(uid); err == nil && u != nil && u.Role == "admin" && u.Status == "active" {
			allowed = true
			writeJSON(w, map[string]any{"authenticated": true, "version": appVersion, "username": u.Username, "nickname": u.Nickname, "admin_level": a.db.AdminLevel(uid), "twofa_enabled": a.db.AdminTwoFAEnabled(uid)})
		}
	}
	if !allowed {
		writeJSON(w, map[string]any{"authenticated": false, "version": appVersion})
	}
}

func (a *app) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !adminMutationOriginAllowed(r) {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "跨站管理请求被拒绝", "code": "cross_site_rejected"})
		return
	}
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
	body, gz, etag := cachedAdminPage()
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", etag)
	w.Header().Set("Vary", "Accept-Encoding")
	if inm := r.Header.Get("If-None-Match"); inm != "" && strings.Contains(inm, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(gz)
		return
	}
	_, _ = w.Write(body)
}

// handleAdminLogin 管理端登录：只接受 admin 角色，并签发独立 scope 的令牌。
func (a *app) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !adminMutationOriginAllowed(r) {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "跨站管理请求被拒绝", "code": "cross_site_rejected"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Totp     string `json:"totp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误", "code": 400})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	key := loginKey(req.Username)
	if a.adminLogin == nil {
		a.adminLogin = newAdminLoginLimiter()
	}
	if a.adminIPLogin == nil {
		a.adminIPLogin = newAdminLoginIPLimiter()
	}
	ipKey := "ip:" + clientIP(r)
	u, lookupErr := a.db.GetUserByUsername(req.Username)
	credOK := lookupErr == nil && u != nil && u.Role == "admin" && u.Status == "active" &&
		auth.VerifyPassword(req.Password, u.PasswordHash, u.Salt)
	locked, retry := a.adminLogin.check(key)
	ipLocked, ipRetry := a.adminIPLogin.check(ipKey)
	if ipLocked && ipRetry > retry {
		retry = ipRetry
	}
	if (locked || ipLocked) && !credOK {
		seconds := int(retry.Seconds())
		if seconds < 1 {
			seconds = 1
		}
		var uid int64
		if u != nil {
			uid = u.ID
		}
		a.db.LogLoginEvent(uid, req.Username, false, clientIP(r), r.UserAgent(), "管理端登录限流")
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "登录失败次数过多，请稍后再试", "code": 429, "retry_after": seconds})
		return
	}
	// 限流期间允许持有正确凭据的管理员通过，避免攻击者靠失败次数把唯一管理员锁死。
	if !credOK {
		a.adminLogin.fail(key)
		a.adminIPLogin.fail(ipKey)
		uid := int64(0)
		if u != nil {
			uid = u.ID
		}
		a.db.LogLoginEvent(uid, req.Username, false, clientIP(r), r.UserAgent(), "管理端账号或密码错误")
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, map[string]any{"error": "管理员账号或密码错误", "code": 401})
		return
	}
	// 管理员已启用 TOTP 两步验证：支持 6 位动态码或一次性恢复码。
	if a.db.AdminTwoFAEnabled(u.ID) && !a.db.VerifyAdminTOTP(u.ID, req.Totp) && !a.db.ConsumeAdminRecoveryCode(u.ID, req.Totp) {
		a.db.LogLoginEvent(u.ID, req.Username, false, clientIP(r), r.UserAgent(), "管理端缺少或错误的TOTP动态码")
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, map[string]any{"error": "请输入正确的 6 位动态验证码（或一次性恢复码）", "code": "totp_required", "totp_required": true})
		return
	}
	a.adminLogin.reset(key)
	a.adminIPLogin.reset(ipKey)
	a.db.TouchLogin(u.ID)
	a.db.LogLoginEvent(u.ID, u.Username, true, clientIP(r), r.UserAgent(), "管理端登录成功")
	token := a.adminTokens.Issue(u.ID)
	setAuthCookie(w, r, adminCookie, token, a.config().Auth.TokenTTLHours)
	_ = a.db.User(u.ID).AppendAudit(&model.AuditLog{User: u.Username, Action: "admin_login", Detail: "管理端登录", CreatedAt: time.Now()})
	writeJSON(w, map[string]any{
		"ok": true, "username": u.Username, "nickname": u.Nickname,
		"role": "admin", "user_id": u.ID, "version": appVersion, "admin_level": a.db.AdminLevel(u.ID),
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
		if adminOnly {
			if !isSafeHTTPMethod(r.Method) && !adminMutationOriginAllowed(r) {
				w.WriteHeader(http.StatusForbidden)
				writeJSON(w, map[string]any{"error": "跨站管理请求被拒绝", "code": "cross_site_rejected"})
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, adminRequestMaxBytes)
		}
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
		if err != nil || u == nil {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"error": "账号不可用", "code": 401})
			return
		}
		if adminOnly {
			if u.Status != "active" {
				w.WriteHeader(http.StatusUnauthorized)
				writeJSON(w, map[string]any{"error": "账号不可用", "code": 401})
				return
			}
		} else if u.Status != "active" && u.Status != "frozen" {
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
		if adminOnly {
			c.adminLevel = a.db.AdminLevel(uid)
			if msg := adminPermissionDenied(c.adminLevel, r); msg != "" {
				w.WriteHeader(http.StatusForbidden)
				writeJSON(w, map[string]any{"error": msg, "code": 403, "admin_level": c.adminLevel})
				return
			}
			// 强制 2FA 策略：管理员未绑定 TOTP 时禁止一切写操作（允许只读浏览与绑定 2FA 本身）。
			if !isSafeHTTPMethod(r.Method) && r.URL.Path != "/api/admin/v46/twofa" {
				if gs := a.governanceSettings(); gs.Require2FA && !a.db.AdminTwoFAEnabled(uid) {
					w.WriteHeader(http.StatusForbidden)
					writeJSON(w, map[string]any{"error": "系统已开启强制两步验证（2FA），请先在 审计与安全 → 安全与会话 绑定验证器后再执行操作", "code": "2fa_required"})
					return
				}
			}
		}
		if !adminOnly && u.Status == "frozen" && playerFrozenBlocked(r) {
			w.WriteHeader(http.StatusForbidden)
			writeJSON(w, map[string]any{"error": "账号交易已冻结，仅可查看，请联系管理员解冻", "code": "account_frozen"})
			return
		}
		c.mu = a.userLock(uid)
		// 行情网关是全局共享对象，管理端状态页也要用；但管理端不创建游戏引擎/账户。
		c.cache = a.mgr.Gateway()
		if !adminOnly {
			c.l = a.mgr.For(uid)
			c.store = a.db.User(uid)
			c.acct = c.l.Account()
			// 成交记录只用于资格中心的当前状态视图，不参与 Resolve；
			// 资格中心处理器按需加载，避免每个轮询请求都读取全部成交。
			c.scope = a.resolveScopeWithRetry(uid, u, c.acct, nil)
			if c.scope == nil {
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

// resolveScopeWithRetry 解析交易资格：SQLITE_BUSY 等瞬时错误退避重试，
// 仍失败时回落到最近一次成功快照（10 分钟内），避免全站 503。
func (a *app) resolveScopeWithRetry(uid int64, u *model.User, acct *model.Account, trades []model.Trade) *eligibility.Scope {
	delays := []time.Duration{0, 60 * time.Millisecond, 150 * time.Millisecond}
	var lastErr error
	for _, d := range delays {
		if d > 0 {
			time.Sleep(d)
		}
		scope, err := a.elig.Resolve(uid, u, acct, trades)
		if err == nil && scope != nil {
			a.scopeCache.Store(uid, scopeSnapshot{scope: scope, at: time.Now()})
			return scope
		}
		lastErr = err
	}
	if v, ok := a.scopeCache.Load(uid); ok {
		if snap, ok := v.(scopeSnapshot); ok && time.Since(snap.at) < 10*time.Minute {
			log.Printf("[资格] 用户%d 解析失败(%v)，回落到 %.0fs 前的快照", uid, lastErr, time.Since(snap.at).Seconds())
			return snap.scope
		}
	}
	log.Printf("[资格] 用户%d 解析失败: %v", uid, lastErr)
	return nil
}

type scopeSnapshot struct {
	scope *eligibility.Scope
	at    time.Time
}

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
	if a.maybeInject(w, p) {
		return
	}
	h := a.handlerFor(p)
	if h == nil {
		http.NotFound(w, r)
		return
	}
	h(w, r)
}

func (a *app) handlerFor(p string) http.HandlerFunc {
	switch p {
	case "/api/home":
		return a.handleHomeBundle
	case "/api/data":
		return a.handleData
	case "/api/moneyflow":
		return a.handleMoneyFlow
	case "/api/preview":
		return a.handlePreview
	case "/api/fund":
		return a.handleFund
	case "/api/withdraw":
		return a.handleWithdraw
	case "/api/flows":
		return a.handleFlows
	case "/api/ledger":
		return a.handleLedger
	case "/api/report":
		return a.handleReport
	case "/api/daily-review":
		return a.handleDailyReview
	case "/api/trades":
		return a.handleTrades
	case "/api/attribution":
		return a.handleAttribution
	case "/api/shadow":
		return a.handleShadow
	case "/api/proof":
		return a.handleProof
	case "/api/interact":
		return a.handleInteract
	case "/api/interact/ask":
		return a.handleInteractAsk
	case "/api/interact/forecast":
		return a.handleInteractForecastAI
	case "/api/strategies":
		return a.handleStrategies
	case "/api/orders":
		return a.handleOrders
	case "/api/health/full":
		return a.handleHealthFull
	case "/api/journal":
		return a.handleJournal
	case "/api/journal/export":
		return a.handleJournalExport
	case "/api/journal/review":
		return a.handleJournalReview
	case "/api/risk/portfolio":
		return a.handlePortfolioRisk
	case "/api/instrument/spec":
		return a.handleInstrumentSpec
	case "/api/pool":
		return a.handlePool
	case "/api/news":
		return a.handleNews
	case "/api/brief":
		return a.handleBrief
	case "/api/stats":
		return a.handleStats
	case "/api/kline":
		return a.handleKline
	case "/api/indexes":
		return a.handleIndexes
	case "/api/watchlist":
		return a.handleWatchlist
	case "/api/decisions":
		return a.handleDecisions
	case "/api/pnl":
		return a.handlePnl
	case "/api/monthly":
		return a.handleMonthly
	case "/api/behavior":
		return a.handleBehavior
	case "/api/backtest":
		return a.handleBacktest
	case "/api/backtest/portfolio":
		return a.handleStrategyBacktest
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
	case "/api/me/llm/select":
		return a.handleMeLLMSelect
	case "/api/me/llm/personal":
		return a.handleMeLLMPersonal
	case "/api/me/mode":
		return a.handleMeMode
	case "/api/me/run-auto":
		return a.handleRunAuto
	case "/api/me/mandate":
		return a.handleMandate
	case "/api/me/mandate/ai":
		return a.handleMandateAI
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
	case "/api/trace":
		return a.handleTrace
	case "/api/logs":
		return a.handleLogs
	case "/api/admin/settle":
		return a.handleAdminSettle
	case "/api/admin/sync":
		return a.handleAdminSync
	case "/api/admin/config":
		return a.handleConfig
	case "/api/admin/config/default":
		return a.handleConfigDefault
	case "/api/admin/notify/test":
		return a.handleNotifyTest
	case "/api/admin/notify/history":
		return a.handleNotifyHistory
	case "/api/admin/backup":
		return a.handleBackup
	case "/api/admin/backup/download":
		return a.handleBackupDownload
	case "/api/admin/ops/overview":
		return a.handleAdminOpsOverview
	case "/api/admin/daily-reviews":
		return a.handleAdminDailyReviews
	case "/api/admin/ops/risk":
		return a.handleAdminOpsRisk
	case "/api/admin/ops/fault":
		return a.handleAdminOpsFault
	case "/api/admin/ops/circuit":
		return a.handleAdminOpsCircuit
	case "/api/admin/ops/attribution":
		return a.handleAdminAttribution
	case "/api/admin/ops/shadow":
		return a.handleAdminShadow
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
	// 先刷新行情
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
	today := time.Now().In(chinaTZ).Format("2006-01-02")
	prevEquity := 0.0
	for _, d := range a.store.RecentDays(2) {
		if d.Date < today {
			prevEquity = d.TotalAssets
		}
	}
	netFlow := 0.0
	if us, ok := a.store.(interface{ NetFlowOn(string) float64 }); ok {
		netFlow = us.NetFlowOn(today)
	}
	todayPnl, todayPnlPct, baseEquity := calcTodayPnl(a.acct.TotalAssets(), prevEquity, a.acct.InvestedCapital, netFlow)
	writeJSON(w, map[string]any{
		"account":        a.withPositionBuyTimes(a.uid, a.acct),
		"total_assets":   a.acct.TotalAssets(),
		"today_pnl":      todayPnl,
		"today_pnl_pct":  todayPnlPct,
		"today_base":     baseEquity,
		"today_net_flow": round2(netFlow),
		"market_state":   a.l.MarketState(),
		"trading_open":   a.tradingOpen(),
		"llm_enabled":    a.l.LLMEnabled(),
		"auto_execute":   a.config().AutoExecute,
		"preopen":        a.preopenStatus(a.uid),
		"fund_flow":      a.cachedMarketFlow(),
		"config": map[string]any{
			"max_capital":   a.config().MaxCapital,
			"min_positions": a.config().MinPositions,
			"max_positions": a.config().MaxPositions,
		},
		"quotes": quotes,
	})
}

// calcTodayPnl 计算今日盈亏：有上一交易日结算快照时按“当日权益 - 昨日结算 - 当日净入金”；
// 没有昨日快照（首个交易日）时以累计投入为基准，且不再重复扣除当日入金。
func calcTodayPnl(equity, prevEquity, invested, netFlow float64) (pnl, pct, base float64) {
	base, flowAdjust := prevEquity, netFlow
	if base <= 0 {
		base = invested
		if base <= 0 {
			base = netFlow
		}
		flowAdjust = 0
	}
	if base > 0 {
		pnl = equity - base - flowAdjust
		pct = pnl / base * 100
	}
	return round2(pnl), round2(pct), round2(base)
}

// cachedMarketFlow 返回缓存快照里的全市场分档资金流；不触发网络请求。
func (a *app) cachedMarketFlow() any {
	if a.market == nil {
		return nil
	}
	snap := a.market.CachedSnapshot()
	if snap == nil || snap.FlowCoverage <= 0 {
		return nil
	}
	f := snap.Flow
	f.Coverage = snap.FlowCoverage
	f.Scope = ""
	return f
}

func (a *app) handlePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !previewLimiter.allow(a.uid, 15*time.Second) {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "AI 分析请求过于频繁，请稍后再试", "code": 429})
		return
	}
	slotCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	select {
	case manualPlanSlots <- struct{}{}:
		defer func() { <-manualPlanSlots }()
	case <-slotCtx.Done():
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]any{"error": "系统正在执行其他重型分析，请稍后再试", "code": "busy"})
		return
	}
	// 不再持有全局 a.mu；Loop.Preview 内部按用户加锁，LLM 调用不会阻塞其他用户。
	mode := a.l.Mode()
	// 非交易时段：建议与自主模式都走盘前计划生成，建议来源标记 preopen。
	planMode := !a.tradingOpen()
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
	if trace == nil {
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

func (a *app) handleFund(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Amount float64 `json:"amount"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	// 累计注资上限（用累计投入本金判断，不受浮动盈亏影响）
	g := a.config().EffectiveGame()
	acct, err := a.l.Deposit(req.Amount, g.MinDeposit, g.MaxCapital)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.store.AppendFlow("deposit", req.Amount, acct.Cash, "虚拟注资")
	a.recordAudit(currentUser(r), "注资", fmt.Sprintf("注资 %.2f 元，累计 %0.f 元", req.Amount, acct.InvestedCapital))
	writeJSON(w, map[string]any{"ok": true, "account": acct})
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
	acct, err := a.l.Withdraw(req.Amount)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.store.AppendFlow("withdraw", req.Amount, acct.Cash, "虚拟提现")
	a.recordAudit(currentUser(r), "提现", fmt.Sprintf("提现 %.2f 元，余额 %.2f 元", req.Amount, acct.Cash))
	writeJSON(w, map[string]any{"ok": true, "account": acct})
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
	tradeDate := ""
	if period == "minute" {
		for _, b := range bars {
			if b.TradeDate != "" {
				tradeDate = b.TradeDate
				break
			}
		}
	}
	writeJSON(w, map[string]any{
		"code": code, "name": name, "period": period, "bars": bars, "trades": trades,
		"trade_date": tradeDate,
		"source":     src, "latency_ms": float64(latency.Microseconds()) / 1000,
		"updated_at": time.Now().Format(time.RFC3339),
	})
}

// handleIndexes 大盘指数实时行情
func (a *app) handleIndexes(w http.ResponseWriter, r *http.Request) {
	payload, err := a.indexesPayload()
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, payload)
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
	payload, _ := a.watchlistPayload()
	writeJSON(w, payload)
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
	if a.quotesFn != nil {
		return a.quotesFn(codes)
	}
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
	if err := validateLLMConfig(c.LLM); err != nil {
		return err
	}
	return nil
}

func (a *app) handleConfig(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	if r.Method == "GET" {
		payload := struct {
			config.Config
			Satellite satelliteParamView `json:"satellite"`
		}{Config: redactConfig(config.NormalizeLLMForAdmin(a.config())), Satellite: buildSatelliteParamView(a.config())}
		writeJSON(w, payload)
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
		// 密钥留空/掩码先合并旧值，再按“启用或允许会员自接”校验完整配置。
		nc = mergeConfigSecrets(old, nc)
		if err := validateConfig(nc); err != nil {
			writeJSON(w, map[string]any{"error": "配置校验失败：" + err.Error()})
			return
		}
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
		a.applyRuntimeConfig(nc)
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
	a.applyRuntimeConfig(def)
	a.recordAudit(currentUser(r), "修改配置", "恢复默认配置（保留管理员凭据）")
	writeJSON(w, map[string]any{"ok": true, "msg": "已恢复默认配置（管理员凭据保持不变）"})
}

func (a *app) handleLedger(w http.ResponseWriter, r *http.Request) {
	payload, _ := a.ledgerPayload()
	writeJSON(w, payload)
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
			// 根 app 没有绑定用户，a.l 永远为 nil；按活跃会员按需取 Loop 逐个推送，
			// 避免依赖常驻 RunningLoops（空闲 Loop 可能已被回收）。
			for _, target := range a.activeScheduleTargets("") {
				a.notifyBriefFor(target.UID)
			}
		}
	}
}

// notifyBriefFor 生成并推送单个用户的每日简报；推送期间 Pin 住其引擎，避免被空闲回收。
func (a *app) notifyBriefFor(uid int64) {
	l := a.mgr.For(uid)
	if l == nil {
		return
	}
	a.mgr.Pin(uid)
	defer a.mgr.Unpin(uid)
	brief := l.GenerateBrief()
	results := l.NotifySend("AI股灵每日简报", briefText(brief))
	us := a.db.User(uid)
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
	log.Printf("[定时简报] 用户%d 已推送 %d 个渠道", uid, len(results))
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

// 全部交易历史
func (a *app) handleTrades(w http.ResponseWriter, r *http.Request) {
	payload, _ := a.tradesPayload()
	writeJSON(w, payload)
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
	a.applyRuntimeConfig(c)
	a.cfgSaveMu.Unlock()
	writeJSON(w, map[string]any{"ok": true, "pool": a.poolWithNames()})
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

// handleBackup 备份数据（打包 data 目录为 zip 并下载）
func (a *app) handleBackup(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	name, err := a.createBackupZip(manualBackupPrefix)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	dest := filepath.Join("backups", name)
	a.recordAudit(currentUser(r), "backup", "生成备份 "+name+"（仅含数据库与配置，不含密钥/口令/日志）")
	backupDB := "aiguling.db"
	if a.db != nil && a.db.IsMySQL() {
		backupDB = "aiguling.sql（MySQL 一致快照）"
	}
	writeJSON(w, map[string]any{"ok": true, "file": name, "path": dest,
		"notice": "备份仅包含 " + backupDB + " 与脱敏 config.json（不含 API Key、口令、密钥、日志）；恢复加密 API Key 需单独保留 secrets/secret.key 与 secrets/token.key"})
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
	f, err := os.Open(full)
	if err != nil {
		http.Error(w, "备份文件不存在", 404)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.Error(w, "备份文件不存在", 404)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename="+name)
	a.recordAudit(currentUser(r), "backup_download", "下载备份 "+name)
	http.ServeContent(w, r, name, info.ModTime(), f)
}

// handleStatus 系统状态（行情源/LLM/DB）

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
	a.loadTrades()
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
	a.loadTrades()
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
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !backtestLimiter.allow(a.uid, 10*time.Second) {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "回测请求过于频繁，请稍后再试", "code": 429})
		return
	}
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
