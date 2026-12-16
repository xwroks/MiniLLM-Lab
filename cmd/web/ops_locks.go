package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/sector"
)

// 细粒度临时熔断：按用户 / 品种 / 板块定时锁定（到点自动失效，可持久化到 meta）。

type opsLockEntry struct {
	Kind   string    `json:"kind"`   // user / symbol / sector
	Target string    `json:"target"` // 用户ID / 证券代码 / 板块名称
	Until  time.Time `json:"until"`
	By     string    `json:"by"`
	Reason string    `json:"reason"`
}

func opsLockKey(kind, target string) string { return kind + ":" + target }

func (o *opsControl) ensureLocksLocked() {
	if o.locks == nil {
		o.locks = map[string]opsLockEntry{}
	}
}

// AddLock 写入/续期一条临时锁定。
func (o *opsControl) AddLock(kind, target string, minutes int, by, reason string) {
	if minutes <= 0 {
		minutes = 30
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ensureLocksLocked()
	o.locks[opsLockKey(kind, target)] = opsLockEntry{Kind: kind, Target: target, Until: time.Now().Add(time.Duration(minutes) * time.Minute), By: by, Reason: reason}
}

// RemoveLock 解除一条临时锁定。
func (o *opsControl) RemoveLock(kind, target string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ensureLocksLocked()
	key := opsLockKey(kind, target)
	if _, ok := o.locks[key]; !ok {
		return false
	}
	delete(o.locks, key)
	return true
}

// ActiveLocks 返回未过期的锁定列表（并顺带清理过期项）。
func (o *opsControl) ActiveLocks() []opsLockEntry {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ensureLocksLocked()
	now := time.Now()
	out := make([]opsLockEntry, 0, len(o.locks))
	for k, e := range o.locks {
		if now.After(e.Until) {
			delete(o.locks, k)
			continue
		}
		out = append(out, e)
	}
	return out
}

func (o *opsControl) lockReasonLocked(kind, target string) string {
	o.ensureLocksLocked()
	key := opsLockKey(kind, target)
	e, ok := o.locks[key]
	if !ok {
		return ""
	}
	if time.Now().After(e.Until) {
		delete(o.locks, key)
		return ""
	}
	reason := e.Reason
	if reason == "" {
		reason = "管理员临时熔断"
	}
	return reason + "（" + strings.TrimSpace(e.By) + "，至 " + e.Until.Format("01-02 15:04") + "）"
}

// UserBlockReason 该用户是否处于临时锁定中（拦截其全部下单）。
func (o *opsControl) UserBlockReason(uid int64) string {
	if o == nil {
		return ""
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if r := o.lockReasonLocked("user", strconv.FormatInt(uid, 10)); r != "" {
		return "该用户已被管理员临时锁定交易：" + r
	}
	return ""
}

// SymbolBlockReason 品种/板块临时禁买检查。
func (o *opsControl) SymbolBlockReason(code string) string {
	if o == nil {
		return ""
	}
	norm := normalizeBanCode(code)
	o.mu.Lock()
	defer o.mu.Unlock()
	if r := o.lockReasonLocked("symbol", norm); r != "" {
		return "该品种已被管理员临时禁买：" + norm + " · " + r
	}
	if sec := strings.TrimSpace(sector.Name(norm)); sec != "" {
		if r := o.lockReasonLocked("sector", sec); r != "" {
			return "该板块已被管理员临时禁买：" + sec + " · " + r
		}
	}
	return ""
}

// ExportLocks 导出当前有效锁定（用于持久化）。
func (o *opsControl) ExportLocks() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ensureLocksLocked()
	now := time.Now()
	list := make([]opsLockEntry, 0, len(o.locks))
	for k, e := range o.locks {
		if now.After(e.Until) {
			delete(o.locks, k)
			continue
		}
		list = append(list, e)
	}
	b, _ := json.Marshal(list)
	return string(b)
}

// ImportLocks 启动时恢复持久化锁定。
func (o *opsControl) ImportLocks(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	var list []opsLockEntry
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ensureLocksLocked()
	now := time.Now()
	for _, e := range list {
		if e.Kind == "" || e.Target == "" || now.After(e.Until) {
			continue
		}
		o.locks[opsLockKey(e.Kind, e.Target)] = e
	}
}
