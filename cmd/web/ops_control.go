package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// opsControl 是服务内运维开关：故障注入 + 人工熔断锁。
// 故障注入只作用于 API 请求，默认关闭，带 TTL 自动失效，避免运维忘记关。
type opsControl struct {
	mu           sync.Mutex
	faultUntil   time.Time
	faultRate    int           // 0-100
	faultDelay   time.Duration // 每请求附加延迟
	circuitUntil time.Time
	circuitBy    string
	ackAt        time.Time
	ackBy        string
	ackCount     int
	locks        map[string]opsLockEntry
}

func newOpsControl() *opsControl { return &opsControl{} }

// HaltReason 供风控闸门查询：返回非空即禁止新开仓。
func (o *opsControl) HaltReason() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if time.Now().Before(o.circuitUntil) {
		return "管理员手工锁定至 " + o.circuitUntil.Format("15:04") + "（" + o.circuitBy + "）"
	}
	return ""
}

// Fault 返回当前故障注入参数（是否启用/概率/延迟）。
func (o *opsControl) Fault() (bool, int, time.Duration) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return time.Now().Before(o.faultUntil), o.faultRate, o.faultDelay
}

// maybeInject 在请求进入业务前按概率注入 503 或延迟。
func (a *app) maybeInject(w http.ResponseWriter, p string) bool {
	if a.ops == nil {
		return false
	}
	switch p {
	case "/api/health", "/api/login", "/api/logout", "/api/admin/login", "/api/admin/ops/fault":
		return false
	}
	on, rate, delay := a.ops.Fault()
	if !on {
		return false
	}
	if delay > 0 {
		time.Sleep(delay)
	}
	if rate > 0 && rand.Intn(100) < rate {
		writeJSON(w, map[string]any{"error": "服务暂时不可用（故障注入演练）", "code": "fault_injected", "injected": true})
		return true
	}
	return false
}

// handleAdminOpsFault 读写故障注入开关。
// POST {"rate":30,"seconds":60,"delay_ms":200}；rate=0 或 seconds=0 表示关闭。
func (a *app) handleAdminOpsFault(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		on, rate, delay := a.ops.Fault()
		writeJSON(w, map[string]any{"ok": true, "active": on, "rate": rate, "delay_ms": delay.Milliseconds(), "state": a.ops.State()})
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		Rate    int `json:"rate"`
		Seconds int `json:"seconds"`
		DelayMS int `json:"delay_ms"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if req.Rate < 0 || req.Rate > 100 || req.Seconds < 0 || req.Seconds > 3600 || req.DelayMS < 0 || req.DelayMS > 5000 {
		writeJSON(w, map[string]any{"error": "rate 0-100、seconds 0-3600、delay_ms 0-5000"})
		return
	}
	before := toJSON(a.ops.State())
	a.ops.SetFault(req.Rate, req.Seconds, time.Duration(req.DelayMS)*time.Millisecond)
	on, rate, delay := a.ops.Fault()
	a.auditV46(r, 0, "故障注入", "ops_control", "danger", "ok", before, toJSON(a.ops.State()),
		fmt.Sprintf("rate=%d seconds=%d delay_ms=%d active=%v", req.Rate, req.Seconds, req.DelayMS, on))
	writeJSON(w, map[string]any{"ok": true, "active": on, "rate": rate, "delay_ms": delay.Milliseconds()})
}

// handleAdminOpsCircuit 人工熔断锁：lock / unlock / ack。
func (a *app) handleAdminOpsCircuit(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, map[string]any{"ok": true, "state": a.ops.State()})
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		Action        string `json:"action"`
		Minutes       int    `json:"minutes"`
		Confirm       string `json:"confirm"`
		AdminPassword string `json:"admin_password"`
		Soft          bool   `json:"soft"` // true=仅拦截新买单，不撤单/不停自动交易
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	who := a.username
	before := toJSON(a.ops.State())
	canceled, paused := 0, 0
	switch req.Action {
	case "lock":
		if req.Minutes <= 0 || req.Minutes > 240 {
			req.Minutes = 30
		}
		a.ops.Lock(req.Minutes, who)
		// 全局全停（默认）：撤全部未成交买单 + 暂停全部自动交易。
		if !req.Soft {
			for _, pair := range a.db.PendingBuyOrderIDs() {
				if err := a.orders.Cancel(pair[0], pair[1], "管理员全局熔断，撤销未成交买单"); err == nil {
					canceled++
				}
			}
			for _, id := range a.db.AutoActiveUserIDs() {
				a.stopUserAutomation(id, "管理员全局熔断全停")
				paused++
			}
		}
	case "unlock":
		if req.Confirm != "解除熔断" {
			writeJSON(w, map[string]any{"error": "解除人工熔断需 confirm=解除熔断", "code": "confirm_required"})
			return
		}
		if !a.verifyAdminPassword(req.AdminPassword) {
			a.rejectNeedAdminPassword(w, "解除熔断需要输入当前管理员密码确认")
			return
		}
		a.ops.Unlock(who)
	case "ack":
		a.ops.Ack(who)
	default:
		writeJSON(w, map[string]any{"error": "action 需为 lock/unlock/ack"})
		return
	}
	a.db.AddAlert("warn", "ops", "人工熔断操作", req.Action+" by "+who)
	a.auditV46(r, 0, "人工熔断操作", "ops_control", "warn", "ok", before, toJSON(a.ops.State()),
		fmt.Sprintf("action=%s minutes=%d soft=%v canceled_buy=%d paused_ai=%d", req.Action, req.Minutes, req.Soft, canceled, paused))
	resp := map[string]any{"ok": true, "halt": a.ops.HaltReason(), "state": a.ops.State(), "canceled_buy": canceled, "paused_ai": paused}
	writeJSON(w, resp)
}

func (o *opsControl) SetFault(rate, seconds int, delay time.Duration) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if rate <= 0 || seconds <= 0 {
		o.faultUntil = time.Time{}
		o.faultRate, o.faultDelay = 0, 0
		return
	}
	o.faultRate, o.faultDelay = rate, delay
	o.faultUntil = time.Now().Add(time.Duration(seconds) * time.Second)
}

func (o *opsControl) Lock(minutes int, who string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.circuitUntil = time.Now().Add(time.Duration(minutes) * time.Minute)
	o.circuitBy = who
}

func (o *opsControl) Unlock(who string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.circuitUntil = time.Time{}
	o.circuitBy = ""
	o.ackAt = time.Now()
	o.ackBy = who
	o.ackCount++
}

func (o *opsControl) Ack(who string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ackAt = time.Now()
	o.ackBy = who
	o.ackCount++
}

func (o *opsControl) State() map[string]any {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := map[string]any{
		"locked":     time.Now().Before(o.circuitUntil),
		"ack_by":     o.ackBy,
		"ack_count":  o.ackCount,
		"fault_rate": o.faultRate,
	}
	if !o.circuitUntil.IsZero() {
		out["until"] = o.circuitUntil.Format(time.RFC3339)
		out["by"] = o.circuitBy
	}
	if !o.ackAt.IsZero() {
		out["ack_at"] = o.ackAt.Format(time.RFC3339)
	}
	if !o.faultUntil.IsZero() {
		out["fault_until"] = o.faultUntil.Format(time.RFC3339)
	}
	return out
}
