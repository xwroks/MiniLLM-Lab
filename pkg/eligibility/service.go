package eligibility

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// Service 是资格内核：策略读取、资格解析、自动评估、授予/撤销与审计。
type Service struct {
	db *store.DB

	mu     sync.RWMutex
	policy Policy

	// entCache 缓存各用户的资格基础结果（板块集合、ST 权限、来源、到期时间），
	// 持仓相关的仅可卖出限制仍在每次 Resolve 时基于内存账户即时计算。
	// 资格授予/撤销、策略更新与到期都会失效或刷新该缓存。
	entCache sync.Map
}

const entitlementCacheTTL = 30 * time.Second

type cachedEntitlementBase struct {
	boards     map[Board]bool
	allowST    bool
	sources    []string
	validUntil time.Time
}

func NewService(db *store.DB) *Service {
	s := &Service{db: db}
	s.ReloadPolicy()
	return s
}

// ReloadPolicy 从 meta 重新读取策略；坏配置回退默认策略并保留错误日志语义。
func (s *Service) ReloadPolicy() Policy {
	raw := s.db.RawEligibilityPolicy()
	p, err := DecodePolicy(raw)
	if err != nil {
		p = DefaultPolicy()
	}
	s.mu.Lock()
	s.policy = p
	s.mu.Unlock()
	s.invalidateAllEntitlements()
	return p
}

// Policy 返回当前策略副本。
func (s *Service) Policy() Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.policy
}

// SetPolicy 保存并应用新策略。
func (s *Service) SetPolicy(p Policy, operator, reason string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	p = p.Normalize()
	if err := s.db.SaveEligibilityPolicy(EncodePolicy(p)); err != nil {
		return err
	}
	old := s.Policy()
	s.mu.Lock()
	s.policy = p
	s.mu.Unlock()
	s.invalidateAllEntitlements()
	_ = s.db.AppendEligibilityEvent(model.EligibilityEvent{
		UserID: 0, Capability: string(CapAll), Action: "policy_update",
		BeforeStatus: old.Version, AfterStatus: p.Version, Reason: reason, Operator: operator,
		SnapshotJSON: EncodePolicy(p), CreatedAt: time.Now().Format(time.RFC3339),
	})
	return nil
}

// invalidateEntitlements 清除单用户资格缓存；授予、撤销或申请通过后调用。
func (s *Service) invalidateEntitlements(uid int64) {
	if uid > 0 {
		s.entCache.Delete(uid)
	}
}

// InvalidateUser 供上层在用户注销、重置等生命周期事件中清理资格缓存。
func (s *Service) InvalidateUser(uid int64) {
	s.invalidateEntitlements(uid)
}

// invalidateAllEntitlements 清除全部资格缓存；策略切换或重新加载时调用。
func (s *Service) invalidateAllEntitlements() {
	s.entCache.Range(func(key, _ any) bool {
		s.entCache.Delete(key)
		return true
	})
}

func cloneBoards(src map[Board]bool) map[Board]bool {
	dst := make(map[Board]bool, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// baseEntitlements 返回与持仓无关的资格基础结果，并缓存到最早到期时间/默认 TTL。
func (s *Service) baseEntitlements(uid int64) (map[Board]bool, bool, []string, error) {
	now := time.Now()
	if v, ok := s.entCache.Load(uid); ok {
		if c, ok := v.(cachedEntitlementBase); ok && now.Before(c.validUntil) {
			return cloneBoards(c.boards), c.allowST, append([]string(nil), c.sources...), nil
		}
	}
	boards := map[Board]bool{BoardMain: true, BoardETF: true} // 主板与 ETF/LOF 默认开通
	allowST := false
	var sources []string
	validUntil := now.Add(entitlementCacheTTL)
	for _, cap := range []Capability{CapGEM, CapSTAR, CapBSE, CapCB, CapST} {
		e, err := s.db.Entitlement(uid, string(cap))
		if err != nil {
			return nil, false, nil, err
		}
		status := ""
		if e != nil {
			status = strings.ToLower(strings.TrimSpace(e.Status))
		}
		if status == "granted" && entitlementValid(e, now) {
			if cap == CapST {
				allowST = true
			} else {
				boards[CapabilityBoard(cap)] = true
			}
			sources = append(sources, string(cap))
			if e != nil && strings.TrimSpace(e.ValidUntil) != "" {
				if t, err := time.ParseInLocation(time.RFC3339, e.ValidUntil, time.Local); err == nil && t.Before(validUntil) {
					validUntil = t
				}
			}
		}
	}
	s.entCache.Store(uid, cachedEntitlementBase{
		boards:     cloneBoards(boards),
		allowST:    allowST,
		sources:    append([]string(nil), sources...),
		validUntil: validUntil,
	})
	return boards, allowST, sources, nil
}

type CurrentStatus struct {
	ExperienceDays int     `json:"experience_days"`
	Assets20d      float64 `json:"assets_20d"`
	Equity         float64 `json:"equity"`
	TradeStartedAt string  `json:"trade_started_at,omitempty"`
	QuizVersion    string  `json:"risk_quiz_version,omitempty"`
	QuizAt         string  `json:"risk_quiz_at,omitempty"`
	Provisional    bool    `json:"assets_provisional"`
}

type CapabilityView struct {
	Key         Capability    `json:"key"`
	Label       string        `json:"label"`
	Status      string        `json:"status"`
	Allowed     bool          `json:"allowed"`
	Source      string        `json:"source,omitempty"`
	ValidUntil  string        `json:"valid_until,omitempty"`
	Reason      string        `json:"reason,omitempty"`
	Requirement Requirement   `json:"requirement"`
	Current     CurrentStatus `json:"current"`
	Shortfalls  []string      `json:"shortfalls,omitempty"`
}

// Resolve 生成当前请求的资格快照。已持仓但资格失效的标的同时写入 SellOnly。
func (s *Service) Resolve(uid int64, user *model.User, acct *model.Account, trades []model.Trade) (*Scope, error) {
	p := s.Policy()
	boards, allowST, sources, err := s.baseEntitlements(uid)
	if err != nil {
		return nil, err
	}

	sellOnly := map[string]bool{}
	if acct != nil {
		for _, pos := range acct.Positions {
			code := normalizeCode(pos.Code)
			name := pos.Name
			board := BoardOfCode(code)
			isST := IsSTName(name)
			if !boards[board] || (isST && !allowST) {
				sellOnly[code] = true
			}
		}
	}
	_ = trades // 保留参数以便后续按成交历史做动态规则
	parts := []string{p.Version, fmt.Sprintf("gem=%v", boards[BoardGEM]), fmt.Sprintf("star=%v", boards[BoardSTAR]),
		fmt.Sprintf("bse=%v", boards[BoardBSE]), fmt.Sprintf("etf=%v", boards[BoardETF]),
		fmt.Sprintf("cb=%v", boards[BoardCB]), fmt.Sprintf("st=%v", allowST)}
	for code := range sellOnly {
		parts = append(parts, "sellonly:"+code)
	}
	sort.Strings(parts)
	return &Scope{
		UserID: uid, Boards: boards, AllowST: allowST, SellOnly: sellOnly,
		Version: p.Version + ":" + store.EligibilityFingerprint(uid, parts...),
		Source:  strings.Join(sources, ","), PolicyPreset: p.Preset,
	}, nil
}

// Capabilities 返回用户端资格中心所需的完整视图。
func (s *Service) Capabilities(uid int64, user *model.User, acct *model.Account, trades []model.Trade) ([]CapabilityView, CurrentStatus, error) {
	p := s.Policy()
	now := time.Now()
	meta, err := s.current(uid, user, acct, trades, now)
	if err != nil {
		return nil, meta, err
	}
	out := make([]CapabilityView, 0, 7)
	for _, cap := range []Capability{CapMain, CapGEM, CapSTAR, CapBSE, CapETF, CapCB, CapST} {
		req := p.Requirement(cap)
		view := CapabilityView{Key: cap, Label: CapabilityLabel(cap), Requirement: req, Current: meta}
		e, err := s.db.Entitlement(uid, string(cap))
		if err != nil {
			return nil, meta, err
		}
		if cap == CapMain {
			view.Status, view.Allowed, view.Source, view.Reason = "granted", true, "default", "主板默认开通"
			out = append(out, view)
			continue
		}
		if cap == CapETF {
			view.Status, view.Allowed, view.Source, view.Reason = "granted", true, "default", "ETF / LOF 场内基金默认开通"
			out = append(out, view)
			continue
		}
		if e != nil {
			view.Source = e.Source
			view.ValidUntil = e.ValidUntil
			view.Reason = e.Reason
			switch strings.ToLower(e.Status) {
			case "granted":
				if entitlementValid(e, now) {
					view.Status, view.Allowed = "granted", true
					out = append(out, view)
					continue
				}
				view.Status = "expired"
				view.Reason = "资格已过期，请重新申请"
			case "pending":
				view.Status = "pending"
				out = append(out, view)
				continue
			case "revoked":
				view.Status = "revoked"
				view.Reason = firstNonEmpty(e.Reason, "资格已被管理员撤销")
				out = append(out, view)
				continue
			case "denied":
				view.Status = "denied"
				view.Reason = firstNonEmpty(e.Reason, "未满足授予条件")
				out = append(out, view)
				continue
			}
		}
		view.Status, view.Shortfalls = evaluate(req, meta, cap)
		out = append(out, view)
	}
	return out, meta, nil
}

func (s *Service) current(uid int64, user *model.User, acct *model.Account, trades []model.Trade, now time.Time) (CurrentStatus, error) {
	started, quizVersion, quizAt, err := s.db.UserEligibilityMeta(uid)
	if err != nil {
		return CurrentStatus{}, err
	}
	if started == "" {
		if t, e := s.db.EarliestTradeTime(uid); e == nil && !t.IsZero() {
			started = t.Format(time.RFC3339)
		} else if user != nil && !user.CreatedAt.IsZero() {
			started = user.CreatedAt.Format(time.RFC3339)
		}
	}
	expDays := 0
	if started != "" {
		if t, e := time.ParseInLocation(time.RFC3339, started, time.Local); e == nil {
			if now.After(t) {
				expDays = int(now.Sub(t).Hours() / 24)
			}
		}
	}
	avg, cnt := s.db.AvgEquityDays(uid, 20)
	equity := 0.0
	if acct != nil {
		equity = acct.TotalAssets()
	}
	provisional := false
	if avg <= 0 {
		avg = equity
		provisional = true
	}
	return CurrentStatus{
		ExperienceDays: expDays, Assets20d: avg, Equity: equity,
		TradeStartedAt: started, QuizVersion: quizVersion, QuizAt: quizAt,
		Provisional: provisional || cnt < 20,
	}, nil
}

func evaluate(req Requirement, cur CurrentStatus, cap Capability) (string, []string) {
	var short []string
	if req.ExperienceDays > 0 && cur.ExperienceDays < req.ExperienceDays {
		short = append(short, fmt.Sprintf("交易经验还差 %d 天（当前 %d 天）", req.ExperienceDays-cur.ExperienceDays, cur.ExperienceDays))
	}
	if req.MinAssets20d > 0 && cur.Assets20d < req.MinAssets20d {
		short = append(short, fmt.Sprintf("20 日日均资产还差 ¥%.0f（当前 ¥%.0f）", req.MinAssets20d-cur.Assets20d, cur.Assets20d))
	}
	if len(short) > 0 {
		return "denied", short
	}
	if req.RequireQuiz && strings.TrimSpace(cur.QuizVersion) == "" {
		return "quiz_required", append(short, "需完成风险揭示确认")
	}
	return "eligible", short
}

// Apply 用户申请单项资格；条件满足且完成风险确认后立即授予。
func (s *Service) Apply(uid int64, capability string, confirmRisk bool, reason string, user *model.User, acct *model.Account, trades []model.Trade) (*CapabilityView, error) {
	capKey := NormalizeCapability(capability)
	if capKey == CapMain {
		return nil, fmt.Errorf("主板默认开通，无需申请")
	}
	if capKey == CapETF {
		return nil, fmt.Errorf("ETF / LOF 默认开通，无需申请")
	}
	if capKey != CapGEM && capKey != CapSTAR && capKey != CapBSE && capKey != CapCB && capKey != CapST {
		return nil, fmt.Errorf("不支持的资格类型: %s", capability)
	}
	p := s.Policy()
	caps, meta, err := s.Capabilities(uid, user, acct, trades)
	if err != nil {
		return nil, err
	}
	var target CapabilityView
	for _, c := range caps {
		if c.Key == capKey {
			target = c
			break
		}
	}
	if target.Requirement.RequireQuiz && !confirmRisk {
		return &target, fmt.Errorf("请先完成并确认风险揭示")
	}
	if target.Status == "granted" {
		return &target, nil
	}
	evalStatus, shortfalls := evaluate(target.Requirement, meta, capKey)
	if evalStatus == "denied" {
		target.Shortfalls = shortfalls
		return &target, fmt.Errorf("暂未满足开通条件：%s", strings.Join(shortfalls, "；"))
	}
	if target.Status == "pending" {
		target.Status = "pending"
		return &target, fmt.Errorf("申请正在审核中，请等待管理员处理")
	}
	now := time.Now()
	if strings.TrimSpace(meta.TradeStartedAt) == "" {
		start := now
		if user != nil && !user.CreatedAt.IsZero() {
			start = user.CreatedAt
		}
		if t, e := s.db.EarliestTradeTime(uid); e == nil && !t.IsZero() {
			start = t
		}
		_ = s.db.EnsureTradeStarted(uid, start)
	}
	if target.Requirement.RequireQuiz {
		_ = s.db.SetRiskQuiz(uid, p.Version)
	}
	validUntil := now.AddDate(0, 0, p.DefaultValidDays).Format(time.RFC3339)
	before, err := s.db.UpsertEntitlement(model.Entitlement{
		UserID: uid, Capability: string(capKey), Status: "granted", Source: "apply",
		ValidFrom: now.Format(time.RFC3339), ValidUntil: validUntil, Reason: reason,
		Evidence:  fmt.Sprintf("policy=%s quiz=%t exp=%d assets20=%.0f", p.Version, confirmRisk, meta.ExperienceDays, meta.Assets20d),
		GrantedBy: uid, CreatedAt: now.Format(time.RFC3339),
	})
	if err != nil {
		return nil, err
	}
	s.invalidateEntitlements(uid)
	_ = s.db.AppendEligibilityEvent(model.EligibilityEvent{
		UserID: uid, Capability: string(capKey), Action: "apply", BeforeStatus: before, AfterStatus: "granted",
		Reason: reason, Operator: firstNonEmpty(userUsername(user), "self"), SnapshotJSON: EncodePolicy(p),
		CreatedAt: now.Format(time.RFC3339),
	})
	return s.viewFor(uid, user, acct, trades, capKey)
}

// Grant 管理端授予（override），不校验资产/经验，但记录原因、有效期与依据。
func (s *Service) Grant(uid int64, capability, reason, operator string, validDays int, evidence string) (*CapabilityView, error) {
	capKey := NormalizeCapability(capability)
	if capKey == CapAll {
		return nil, fmt.Errorf("请选择具体板块授予")
	}
	if capKey != CapGEM && capKey != CapSTAR && capKey != CapBSE && capKey != CapETF && capKey != CapCB && capKey != CapST && capKey != CapMain {
		return nil, fmt.Errorf("不支持的资格类型: %s", capability)
	}
	if strings.TrimSpace(reason) == "" {
		return nil, fmt.Errorf("授予原因必填")
	}
	if validDays <= 0 {
		validDays = s.Policy().DefaultValidDays
	}
	now := time.Now()
	before, err := s.db.UpsertEntitlement(model.Entitlement{
		UserID: uid, Capability: string(capKey), Status: "granted", Source: "admin",
		ValidFrom: now.Format(time.RFC3339), ValidUntil: now.AddDate(0, 0, validDays).Format(time.RFC3339),
		Reason: reason, Evidence: evidence, GrantedBy: 0, CreatedAt: now.Format(time.RFC3339),
	})
	if err != nil {
		return nil, err
	}
	s.invalidateEntitlements(uid)
	_ = s.db.AppendEligibilityEvent(model.EligibilityEvent{
		UserID: uid, Capability: string(capKey), Action: "grant", BeforeStatus: before, AfterStatus: "granted",
		Reason: reason, Operator: operator, CreatedAt: now.Format(time.RFC3339),
	})
	u, _ := s.db.GetUserByID(uid)
	acct, trades := s.userSnapshot(uid)
	return s.viewFor(uid, u, acct, trades, capKey)
}

// Revoke 管理端撤销资格；已持仓标的在 Resolve 中自动变为仅可卖出。
func (s *Service) Revoke(uid int64, capability, reason, operator string) (*CapabilityView, error) {
	capKey := NormalizeCapability(capability)
	if capKey == CapMain {
		return nil, fmt.Errorf("主板默认开通，不能撤销")
	}
	if strings.TrimSpace(reason) == "" {
		return nil, fmt.Errorf("撤销原因必填")
	}
	now := time.Now()
	before, err := s.db.UpsertEntitlement(model.Entitlement{
		UserID: uid, Capability: string(capKey), Status: "revoked", Source: "admin",
		Reason: reason, GrantedBy: 0, CreatedAt: now.Format(time.RFC3339),
	})
	if err != nil {
		return nil, err
	}
	s.invalidateEntitlements(uid)
	_ = s.db.AppendEligibilityEvent(model.EligibilityEvent{
		UserID: uid, Capability: string(capKey), Action: "revoke", BeforeStatus: before, AfterStatus: "revoked",
		Reason: reason, Operator: operator, CreatedAt: now.Format(time.RFC3339),
	})
	u, _ := s.db.GetUserByID(uid)
	acct, trades := s.userSnapshot(uid)
	return s.viewFor(uid, u, acct, trades, capKey)
}

func (s *Service) viewFor(uid int64, user *model.User, acct *model.Account, trades []model.Trade, cap Capability) (*CapabilityView, error) {
	caps, _, err := s.Capabilities(uid, user, acct, trades)
	if err != nil {
		return nil, err
	}
	for i := range caps {
		if caps[i].Key == cap {
			return &caps[i], nil
		}
	}
	return nil, nil
}

func (s *Service) userSnapshot(uid int64) (*model.Account, []model.Trade) {
	us := s.db.User(uid)
	trades, _ := us.LoadTrades()
	acct, _ := us.LoadAccount()
	return acct, trades
}

func entitlementValid(e *model.Entitlement, now time.Time) bool {
	if e == nil {
		return false
	}
	if strings.TrimSpace(e.ValidUntil) == "" {
		return true
	}
	t, err := time.ParseInLocation(time.RFC3339, e.ValidUntil, time.Local)
	if err != nil {
		return true
	}
	return !now.After(t)
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func userUsername(u *model.User) string {
	if u == nil {
		return ""
	}
	return u.Username
}
