package llm

import (
	"fmt"
	"log"
	"math"
	"sync"
	"time"
)

// BudgetStore 持久化按天 LLM 消费；存储层实现该接口后，重启或重建客户端不会清空当日消费。
type BudgetStore interface {
	LLMSpend(scope, day string) (float64, error)
	SaveLLMSpend(scope, day string, spent float64) error
}

// ReservationStore 是 BudgetStore 的可选扩展：支持跨 Budget 实例/跨进程的共享预留账本。
// ReserveLLM/BudgetState 的 now 与 expiresAt 由调用方传入，便于跨天和过期语义测试。
type ReservationStore interface {
	// ReserveLLM 原子检查 spent + reserved + amount <= limit 并登记预留；
	// 额度不足时返回空 id 与 nil error（spent/reserved 为观测值），存储失败返回 error。
	ReserveLLM(scope, day string, limitUSD, amountUSD float64, now, expiresAt time.Time) (id string, spentUSD, reservedUSD float64, err error)
	// SettleLLM 按真实 usage 原子结算并删除预留；不存在时幂等 no-op。
	SettleLLM(scope, day, id string, actualUSD float64, now time.Time) error
	// ReleaseLLM 幂等释放预留。
	ReleaseLLM(scope, id string) error
	// BudgetState 返回指定 day 的已结算消费与全部未过期预留。
	BudgetState(scope, day string, now time.Time) (spentUSD, reservedUSD float64, err error)
	// AddLLMSpend 原子累加直接消费（Spend 路径）。
	AddLLMSpend(scope, day string, usd float64, now time.Time) error
}

// reservationTTL 是共享账本中预留的默认存活时间；远超一次模型调用的超时上限。
// 过期预留不再占用容量，但仍保留短暂窗口供网络失败/慢请求回写结算。
var reservationTTL = 15 * time.Minute

var (
	budgetStoreMu sync.RWMutex
	budgetStore   BudgetStore
)

// SetBudgetStore 注入日预算持久化实现；nil 表示仅内存统计（用于单测/离线 CLI）。
func SetBudgetStore(s BudgetStore) {
	budgetStoreMu.Lock()
	budgetStore = s
	budgetStoreMu.Unlock()
}

func currentBudgetStore() BudgetStore {
	budgetStoreMu.RLock()
	defer budgetStoreMu.RUnlock()
	return budgetStore
}

// budgetNow 是日预算的时钟入口，单测可替换它以验证跨天语义。
var budgetNow = time.Now

func budgetDay() string { return budgetNow().Format("2006-01-02") }

const usdPerThousandTokens = 0.001

// tokenCostUSD 沿用既有简化费率：$0.001 / 1K tokens。
func tokenCostUSD(tokens int) float64 {
	if tokens <= 0 {
		return 0
	}
	return float64(tokens) / 1000 * usdPerThousandTokens
}

func usageCostUSD(u Usage) float64 {
	return tokenCostUSD(u.PromptTokens + u.CompletionTokens)
}

func estimatedReserveUSD(promptTokens, maxOutputTokens int) float64 {
	if promptTokens < 0 {
		promptTokens = 0
	}
	if maxOutputTokens < 0 {
		maxOutputTokens = 0
	}
	return tokenCostUSD(promptTokens + maxOutputTokens)
}

// Budget 日预算控制。带 scope 的预算按天持久化消费，重启/重建客户端不丢。
// 并发调用使用预留-结算模型：发起请求前先预留本次最大可能费用，
// 成功后按实际 usage 结算，失败/取消/panic 时释放预留。
type Budget struct {
	mu            sync.Mutex
	DailyLimitUSD float64
	SpentToday    float64
	Day           string

	scope string
	store BudgetStore

	// reserved 是当前所有未完成调用的预留总额；跨天时保留未完成预留，
	// 避免旧请求尚未结算时新一天预算被重复占用。实际结算时按当前 Day 记账。
	reserved float64
}

// Reservation 表示一次已通过预算检查的额度预留。
// 预留只能被结算或释放一次；重复调用会被忽略，方法并发安全。
type Reservation struct {
	budget *Budget
	amount float64
	done   bool

	// 共享账本模式：由存储层持有预留行，预算实例不重复计数。
	shared bool
	store  ReservationStore
	scope  string
	id     string
}

// NewBudget 创建不带持久化的预算（离线 CLI、测试或显式传入的临时预算）。
func NewBudget(limit float64) *Budget {
	return newBudget("", limit, nil)
}

// NewScopedBudget 创建按 scope 持久化的预算；scope 例如 platform、user:12。
func NewScopedBudget(scope string, limit float64) *Budget {
	return newBudget(scope, limit, currentBudgetStore())
}

func newBudget(scope string, limit float64, store BudgetStore) *Budget {
	b := &Budget{DailyLimitUSD: limit, Day: budgetDay(), scope: scope, store: store}
	b.SpentToday = b.loadLocked()
	return b
}

func (b *Budget) loadLocked() float64 {
	if b.store == nil || b.scope == "" {
		return 0
	}
	spent, err := b.store.LLMSpend(b.scope, b.Day)
	if err != nil {
		log.Printf("[llm] 读取日预算失败(scope=%s day=%s): %v", b.scope, b.Day, err)
		return 0
	}
	return spent
}

func (b *Budget) persistLocked() {
	if b.store == nil || b.scope == "" {
		return
	}
	if err := b.store.SaveLLMSpend(b.scope, b.Day, b.SpentToday); err != nil {
		log.Printf("[llm] 保存日预算失败(scope=%s day=%s): %v", b.scope, b.Day, err)
	}
}

func (b *Budget) resetDayLocked() {
	today := budgetDay()
	if b.Day == today {
		return
	}
	b.Day = today
	b.SpentToday = b.loadLocked()
}

func (b *Budget) releaseReservedLocked(amount float64) {
	if amount <= 0 {
		return
	}
	b.reserved -= amount
	if b.reserved < 0 || math.Abs(b.reserved) < 1e-12 {
		b.reserved = 0
	}
}

func exhaustedBudgetError(spent, limit float64) error {
	return fmt.Errorf("LLM 日预算已用尽（已用 $%.4f / 上限 $%.2f），请明日再试或调整预算", spent, limit)
}

func (b *Budget) reservedInsufficientErrorLocked(usd float64) error {
	return insufficientBudgetError(b.SpentToday, b.DailyLimitUSD, b.reserved, usd)
}

func insufficientBudgetError(spent, limit, reserved, usd float64) error {
	return fmt.Errorf("LLM 日预算不足（已用 $%.4f / 上限 $%.2f，进行中预留 $%.4f，本次预估 $%.4f），请稍后再试或调整预算",
		spent, limit, reserved, usd)
}

func (b *Budget) sharedReservationStore() (ReservationStore, bool) {
	if b == nil || b.store == nil || b.scope == "" {
		return nil, false
	}
	rs, ok := b.store.(ReservationStore)
	return rs, ok
}

// sharedStateLocked 读取共享账本状态并在成功时刷新本地已消费快照；失败时回退本地字段。
func (b *Budget) sharedStateLocked() (ReservationStore, float64, float64, bool) {
	rs, ok := b.sharedReservationStore()
	if !ok {
		return nil, 0, 0, false
	}
	spent, reserved, err := rs.BudgetState(b.scope, b.Day, budgetNow())
	if err != nil {
		log.Printf("[llm] 读取共享预算状态失败(scope=%s day=%s): %v", b.scope, b.Day, err)
		return nil, 0, 0, false
	}
	b.SpentToday = spent
	return rs, spent, reserved, true
}

// ResetDay 跨天后清空/载入当日消费；未完成的预留继续保留，避免跨天重复占用。
func (b *Budget) ResetDay() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetDayLocked()
}

// Reserve 原子预留一次调用的预估最大费用，成功返回可结算/释放的 Reservation。
// 预算不足时返回与原有预算耗尽风格一致的错误；DailyLimitUSD<=0 表示不限额。
func (b *Budget) Reserve(usd float64) (*Reservation, error) {
	if b == nil {
		return &Reservation{}, nil
	}
	if math.IsInf(usd, 0) {
		return nil, fmt.Errorf("LLM 日预算预留金额无效")
	}
	if usd < 0 || math.IsNaN(usd) {
		usd = 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetDayLocked()
	if rs, ok := b.sharedReservationStore(); ok {
		now := budgetNow()
		ttl := reservationTTL
		if ttl <= 0 {
			ttl = 15 * time.Minute
		}
		id, spent, reserved, err := rs.ReserveLLM(b.scope, b.Day, b.DailyLimitUSD, usd, now, now.Add(ttl))
		if err != nil {
			return nil, fmt.Errorf("LLM 日预算预留失败: %w", err)
		}
		b.SpentToday = spent
		if id == "" {
			if b.DailyLimitUSD > 0 && spent >= b.DailyLimitUSD {
				return nil, exhaustedBudgetError(spent, b.DailyLimitUSD)
			}
			return nil, insufficientBudgetError(spent, b.DailyLimitUSD, reserved, usd)
		}
		return &Reservation{budget: b, amount: usd, shared: true, store: rs, scope: b.scope, id: id}, nil
	}
	if b.DailyLimitUSD > 0 {
		if b.SpentToday >= b.DailyLimitUSD {
			return nil, exhaustedBudgetError(b.SpentToday, b.DailyLimitUSD)
		}
		if b.SpentToday+b.reserved+usd > b.DailyLimitUSD+1e-9 {
			return nil, b.reservedInsufficientErrorLocked(usd)
		}
	}
	b.reserved += usd
	return &Reservation{budget: b, amount: usd}, nil
}

// Settle 按实际费用原子结算并释放预留；重复调用忽略。
func (r *Reservation) Settle(actualUSD float64) {
	if r == nil || r.budget == nil {
		return
	}
	if actualUSD <= 0 || math.IsNaN(actualUSD) || math.IsInf(actualUSD, 0) {
		actualUSD = 0
	}
	b := r.budget
	b.mu.Lock()
	defer b.mu.Unlock()
	if r.done {
		return
	}
	r.done = true
	if r.shared && r.store != nil {
		b.resetDayLocked()
		if err := r.store.SettleLLM(r.scope, b.Day, r.id, actualUSD, budgetNow()); err != nil {
			log.Printf("[llm] 结算共享预算预留失败(scope=%s id=%s): %v", r.scope, r.id, err)
			return
		}
		if rs, ok := b.sharedReservationStore(); ok {
			if spent, _, err := rs.BudgetState(r.scope, b.Day, budgetNow()); err == nil {
				b.SpentToday = spent
			}
		}
		return
	}
	b.releaseReservedLocked(r.amount)
	b.resetDayLocked()
	if actualUSD <= 0 {
		return
	}
	b.SpentToday += actualUSD
	b.persistLocked()
}

// Release 释放预留（失败、取消或 panic 时调用）；重复调用忽略。
func (r *Reservation) Release() {
	if r == nil || r.budget == nil {
		return
	}
	b := r.budget
	b.mu.Lock()
	defer b.mu.Unlock()
	if r.done {
		return
	}
	r.done = true
	if r.shared && r.store != nil {
		if err := r.store.ReleaseLLM(r.scope, r.id); err != nil {
			log.Printf("[llm] 释放共享预算预留失败(scope=%s id=%s): %v", r.scope, r.id, err)
		}
		return
	}
	b.releaseReservedLocked(r.amount)
}

// CanSpend 判断新增 usd 后是否仍不超过日预算（同时计入进行中的预留）；DailyLimitUSD<=0 表示不限额。
func (b *Budget) CanSpend(usd float64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetDayLocked()
	if b.DailyLimitUSD <= 0 {
		return true
	}
	if usd < 0 || math.IsNaN(usd) {
		usd = 0
	}
	if _, spent, reserved, ok := b.sharedStateLocked(); ok {
		return spent+reserved+usd <= b.DailyLimitUSD+1e-9
	}
	return b.SpentToday+b.reserved+usd <= b.DailyLimitUSD+1e-9
}

// Exhausted 返回日预算是否已无可用额度（已消费与进行中预留合计达到/超过上限）。
func (b *Budget) Exhausted() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetDayLocked()
	if _, spent, reserved, ok := b.sharedStateLocked(); ok {
		return b.DailyLimitUSD > 0 && spent+reserved >= b.DailyLimitUSD
	}
	return b.DailyLimitUSD > 0 && b.SpentToday+b.reserved >= b.DailyLimitUSD
}

// Reserved 返回当前进行中的预留金额（仅用于观测与测试）。
func (b *Budget) Reserved() float64 {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetDayLocked()
	if _, _, reserved, ok := b.sharedStateLocked(); ok {
		return reserved
	}
	return b.reserved
}

// Spend 直接记录实际消费并持久化；预算只统计，不在这里回滚或拒绝（预留路径请使用 Reservation）。
func (b *Budget) Spend(usd float64) {
	if usd <= 0 || math.IsNaN(usd) || math.IsInf(usd, 0) {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetDayLocked()
	if rs, ok := b.sharedReservationStore(); ok {
		if err := rs.AddLLMSpend(b.scope, b.Day, usd, budgetNow()); err != nil {
			log.Printf("[llm] 累加共享预算消费失败(scope=%s day=%s): %v", b.scope, b.Day, err)
		}
		b.SpentToday += usd
		return
	}
	b.SpentToday += usd
	b.persistLocked()
}

// SetLimit 热更新预算上限（与当前已消费金额无关）；大幅下调后已有预留仍可正常结算。
func (b *Budget) SetLimit(limit float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if limit < 0 || math.IsNaN(limit) {
		limit = 0
	}
	b.DailyLimitUSD = limit
}

// Usage 返回当前消费与上限的快照。
func (b *Budget) Usage() (spent, limit float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetDayLocked()
	if _, sharedSpent, _, ok := b.sharedStateLocked(); ok {
		return sharedSpent, b.DailyLimitUSD
	}
	return b.SpentToday, b.DailyLimitUSD
}

// reserveBudget 在发起模型请求前按 prompt 与输出上限预留费用；无预算时返回 nil。
func (c *Client) reserveBudget(promptTokens, maxOutputTokens int) (*Reservation, error) {
	if c == nil || c.budget == nil {
		return nil, nil
	}
	return c.budget.Reserve(estimatedReserveUSD(promptTokens, maxOutputTokens))
}

// settleReservation 按真实 usage 结算预留；无预算/无预留时为空操作。
func settleReservation(res *Reservation, usage Usage) {
	if res != nil {
		res.Settle(usageCostUSD(usage))
	}
}

// checkBudget 在发起模型请求前检查日预算；预算用尽后拒绝继续调用。
// 保留兼容旧调用路径，正式聊天路径已改为原子预留。
func (c *Client) checkBudget() error {
	if c == nil || c.budget == nil || !c.budget.Exhausted() {
		return nil
	}
	spent, limit := c.budget.Usage()
	return exhaustedBudgetError(spent, limit)
}

// spendBudget 记录一次模型调用消费，允许客户端没有预算（离线/测试/旧调用路径）。
func (c *Client) spendBudget(usd float64) {
	if c != nil && c.budget != nil {
		c.budget.Spend(usd)
	}
}
