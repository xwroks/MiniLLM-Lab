package autopilot

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// Controller 负责授权与自动运行状态机。
// 运行锁在进程内，同时 auto_runs.status=running 作为持久化审计线索。
type Controller struct {
	db      *store.DB
	mu      sync.Mutex
	running map[int64]bool
}

// RunLease 一轮自动运行的租约。
type RunLease struct {
	RunID     int64
	UserID    int64
	Trigger   string
	StartedAt time.Time
	// MarketState 本轮决策实际使用的行情状态（legacy 三态 bull/bear/sideways）。
	// 预览完成前未知，调用方在 Preview 返回 state 后写入，FinishRun 会落库到
	// auto_runs.market_state；预览前失败则保持空串。
	MarketState string
	stop        chan struct{}
	once        sync.Once
}

func hostname() string {
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "host"
}

// heartbeat 每 30 秒续期一次；进程退出后租约在 2 分钟内自动回收。
func (c *Controller) heartbeat(runID int64, stop <-chan struct{}) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if err := c.db.TouchAutoRun(runID); err != nil {
				return
			}
		}
	}
}

func New(db *store.DB) *Controller {
	return &Controller{db: db, running: map[int64]bool{}}
}

// Mandate 读取授权；不存在返回 nil。
func (c *Controller) Mandate(uid int64) (*model.Mandate, error) {
	m, err := c.db.LoadMandate(uid)
	if err != nil || m == nil {
		return m, err
	}
	return ApplyRiskMode(m, c.userRiskMode(uid)), nil
}

func (c *Controller) userRiskMode(uid int64) string {
	if u, err := c.db.GetUserByID(uid); err == nil && u != nil {
		return config.NormalizeRiskLevel(u.RiskLevel)
	}
	return config.RiskModeBalanced
}

// Runtime 读取运行状态；不存在返回 disarmed。
func (c *Controller) Runtime(uid int64) (*model.AutoRuntime, error) {
	r, err := c.db.LoadAutoRuntime(uid)
	if err != nil {
		return nil, err
	}
	if r.Status == "" {
		r.Status = "disarmed"
	}
	return r, nil
}

// SaveMandate 保存授权并递增版本；已启用状态下修改授权会自动暂停，要求重新确认。
func (c *Controller) SaveMandate(uid int64, m *model.Mandate) (*model.Mandate, error) {
	if m == nil {
		return nil, fmt.Errorf("授权不能为空")
	}
	m.UserID = uid
	Normalize(m)
	m = ApplyRiskMode(m, c.userRiskMode(uid))
	if err := Validate(m); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	old, _ := c.db.LoadMandate(uid)
	if old != nil {
		m.Version = old.Version + 1
	}
	if m.Version <= 0 {
		m.Version = 1
	}
	m.UpdatedAt = time.Now()
	if err := c.db.SaveMandate(uid, m); err != nil {
		return nil, err
	}
	rt, err := c.Runtime(uid)
	if err == nil && (rt.Status == "armed" || rt.Status == "running") {
		rt.Status = "paused"
		rt.PausedReason = "授权已更新，请重新确认"
		rt.PausedUntil = nil
		rt.UpdatedAt = time.Now()
		_ = c.db.SaveAutoRuntime(uid, rt)
	}
	return m, nil
}

// Arm 启用自动交易，必须显式 confirm。
func (c *Controller) Arm(uid int64, confirm bool) error {
	if !confirm {
		return fmt.Errorf("启用 AI 自主必须二次确认")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	m, err := c.Mandate(uid)
	if err != nil {
		return err
	}
	if err := Validate(m); err != nil {
		return err
	}
	rt, err := c.Runtime(uid)
	if err != nil {
		return err
	}
	rt.Status = "armed"
	rt.PausedReason = ""
	rt.PausedUntil = nil
	rt.UpdatedAt = time.Now()
	return c.db.SaveAutoRuntime(uid, rt)
}

// Pause 暂停自动交易；只停止新单，不清仓。
func (c *Controller) Pause(uid int64, reason string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	rt, err := c.Runtime(uid)
	if err != nil {
		return err
	}
	if rt.Status == "stopped" || rt.Status == "disarmed" {
		return fmt.Errorf("自动交易尚未启用")
	}
	rt.Status = "paused"
	rt.PausedReason = reason
	rt.UpdatedAt = time.Now()
	return c.db.SaveAutoRuntime(uid, rt)
}

// Resume 恢复自动交易。
func (c *Controller) Resume(uid int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, err := c.Mandate(uid)
	if err != nil {
		return err
	}
	if err := Validate(m); err != nil {
		return err
	}
	rt, err := c.Runtime(uid)
	if err != nil {
		return err
	}
	if rt.Status != "paused" {
		return fmt.Errorf("只有暂停状态可以恢复")
	}
	rt.Status = "armed"
	rt.PausedReason = ""
	rt.PausedUntil = nil
	rt.UpdatedAt = time.Now()
	return c.db.SaveAutoRuntime(uid, rt)
}

// Stop 停止自动交易并清除启用状态。
func (c *Controller) Stop(uid int64, reason string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	rt, err := c.Runtime(uid)
	if err != nil {
		return err
	}
	rt.Status = "stopped"
	rt.PausedReason = reason
	rt.PausedUntil = nil
	rt.UpdatedAt = time.Now()
	return c.db.SaveAutoRuntime(uid, rt)
}

// Takeover 人工接管：停止自动交易。
func (c *Controller) Takeover(uid int64) error {
	return c.Stop(uid, "用户人工接管")
}

// Recover 服务启动时恢复状态：默认暂停，仅在授权明确允许重启恢复时保持 armed。
// stopped（用户停止）与 paused（用户暂停/风控暂停/冷却）不会被重启改写。
// running 属于旧版本遗留状态，保守回退为 paused，等待人工确认后恢复。
func (c *Controller) Recover(uid int64) (*model.AutoRuntime, error) {
	m, err := c.Mandate(uid)
	if err != nil {
		return nil, err
	}
	rt, err := c.Runtime(uid)
	if err != nil {
		return nil, err
	}

	pause := func(reason string) (*model.AutoRuntime, error) {
		rt.Status = "paused"
		rt.PausedReason = reason
		rt.UpdatedAt = time.Now()
		if err := c.db.SaveAutoRuntime(uid, rt); err != nil {
			return nil, err
		}
		return rt, nil
	}

	switch rt.Status {
	case "armed", "running":
		if m == nil {
			return pause("尚未设置 AI 自主授权")
		}
		if rt.Status == "running" || !m.ResumeOnRestart {
			return pause("服务重启后需人工恢复")
		}
		return rt, nil
	default:
		// stopped / paused / disarmed：保留用户选择与暂停原因，不擅自恢复。
		return rt, nil
	}
}

// UpdateRuntime 原子更新运行状态。
func (c *Controller) UpdateRuntime(uid int64, fn func(*model.AutoRuntime)) (*model.AutoRuntime, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rt, err := c.Runtime(uid)
	if err != nil {
		return nil, err
	}
	fn(rt)
	rt.UpdatedAt = time.Now()
	if err := c.db.SaveAutoRuntime(uid, rt); err != nil {
		return nil, err
	}
	return rt, nil
}

// BeginRun 获取一轮运行租约，防止定时器与手动触发并发。
func (c *Controller) BeginRun(uid int64, trigger string, planID int64, tradingOpen bool) (*RunLease, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running[uid] {
		return nil, fmt.Errorf("AI 自动任务正在运行，请稍后再试")
	}
	m, err := c.Mandate(uid)
	if err != nil {
		return nil, err
	}
	rt, err := c.Runtime(uid)
	if err != nil {
		return nil, err
	}
	if err := CheckRuntime(m, rt, time.Now(), tradingOpen); err != nil {
		return nil, err
	}
	r := &model.AutoRun{
		UserID: uid, PlanID: planID, Trigger: trigger, Status: "running",
		StartedAt: time.Now(), DecisionsJSON: "[]", TradesJSON: "[]", RejectsJSON: "[]",
	}
	owner := fmt.Sprintf("%s:%d", hostname(), os.Getpid())
	id, err := c.db.AcquireAutoRunLease(r, owner, 2*time.Minute)
	if err != nil {
		return nil, err
	}
	c.running[uid] = true
	lease := &RunLease{RunID: id, UserID: uid, Trigger: trigger, StartedAt: r.StartedAt, stop: make(chan struct{})}
	go c.heartbeat(id, lease.stop)
	return lease, nil
}

// FinishRun 结算一轮运行并释放锁。
func (c *Controller) FinishRun(lease *RunLease, status, summary, errMsg string, decisions, trades, rejects any) error {
	if lease == nil {
		return nil
	}
	c.mu.Lock()
	delete(c.running, lease.UserID)
	c.mu.Unlock()
	lease.once.Do(func() { close(lease.stop) })
	d, _ := json.Marshal(decisions)
	t, _ := json.Marshal(trades)
	rj, _ := json.Marshal(rejects)
	if len(d) == 0 {
		d = []byte("[]")
	}
	if len(t) == 0 {
		t = []byte("[]")
	}
	if len(rj) == 0 {
		rj = []byte("[]")
	}
	if err := c.db.FinishAutoRun(lease.UserID, lease.RunID, status, summary, string(d), string(t), string(rj), errMsg, lease.MarketState); err != nil {
		return err
	}
	now := time.Now()
	_, _ = c.UpdateRuntime(lease.UserID, func(rt *model.AutoRuntime) {
		rt.LastRunAt = &now
		m, _ := c.Mandate(lease.UserID)
		next := now.Add(30 * time.Minute)
		if m != nil && m.IntervalMinutes >= 5 {
			next = now.Add(time.Duration(m.IntervalMinutes) * time.Minute)
		}
		rt.NextRunAt = &next
	})
	return nil
}

// Running 返回指定用户是否有自动任务在运行。
func (c *Controller) Running(uid int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running[uid]
}
