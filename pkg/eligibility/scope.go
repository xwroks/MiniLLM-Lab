package eligibility

import (
	"context"
	"encoding/json"
	"fmt"
)

// CurrentUserKey 是 context 中资格 Scope 的键。
type currentUserKey struct{}

// WithScope 把资格 Scope 注入请求上下文。
func WithScope(ctx context.Context, s *Scope) context.Context {
	return context.WithValue(ctx, currentUserKey{}, s)
}

// ScopeFromContext 读取资格 Scope；不存在返回 nil，调用方必须按 fail-closed 处理。
func ScopeFromContext(ctx context.Context) *Scope {
	if v, ok := ctx.Value(currentUserKey{}).(*Scope); ok {
		return v
	}
	return nil
}

// Scope 是一次请求内的资格快照。交易侧由 Gate 强制校验，展示侧由 Handler 过滤。
type Scope struct {
	UserID       int64          `json:"user_id"`
	Boards       map[Board]bool `json:"boards"`
	AllowST      bool           `json:"allow_st"`
	SellOnly     map[string]bool `json:"sell_only"`
	Version      string         `json:"version"`
	Source       string         `json:"source"`
	PolicyPreset string         `json:"policy_preset"`
}

// Reason 是资格拒绝原因，既用于 API 错误，也用于前端提示。
type Reason struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Capability string `json:"capability,omitempty"`
	Board      string `json:"board,omitempty"`
	Stock      string `json:"stock,omitempty"`
}

func (r *Reason) Error() string {
	if r == nil {
		return ""
	}
	return r.Message
}

// DenyAll 返回全拒绝 Scope；用于资格解析失败时的 fail-closed 兜底。
func DenyAll(uid int64, version string) *Scope {
	return &Scope{UserID: uid, Boards: map[Board]bool{}, SellOnly: map[string]bool{}, Version: version, Source: "deny_all"}
}

// AllowsBoard 判断板块是否可见/可交易。
func (s *Scope) AllowsBoard(b Board) bool {
	if s == nil {
		return true
	}
	return s.Boards[b]
}

// AllowsStock 判断股票是否允许出现在行情、榜单、搜索（不含已持仓例外）。
func (s *Scope) AllowsStock(code, name string) bool {
	if s == nil {
		return true
	}
	b := BoardOfCode(code)
	if !s.Boards[b] {
		return false
	}
	if IsSTName(name) && !s.AllowST {
		return false
	}
	return true
}

// Check 是交易前的最终资格校验。已持仓但资格失效的标的仅允许卖出。
func (s *Scope) Check(code, name, side string, held bool) *Reason {
	if s == nil {
		return nil
	}
	code = normalizeScopeCode(code)
	b := BoardOfCode(code)
	isST := IsSTName(name)
	if side == "buy" && s.SellOnly[code] {
		return &Reason{Code: "eligibility_denied", Message: fmt.Sprintf("%s 当前资格已失效，仅可卖出，不能买入", code), Capability: "sell_only", Board: string(b), Stock: code}
	}
	if !s.Boards[b] {
		if side == "sell" && held && s.SellOnly[code] {
			return nil
		}
		return &Reason{
			Code: "eligibility_denied", Message: fmt.Sprintf("%s 属于%s，当前账号未开通该板块交易资格", code, BoardLabel(b)),
			Capability: string(BoardCapability(b)), Board: string(b), Stock: code,
		}
	}
	if isST && !s.AllowST {
		if side == "sell" && held && s.SellOnly[code] {
			return nil
		}
		return &Reason{
			Code: "eligibility_denied", Message: fmt.Sprintf("%s 为风险警示股，当前账号未签署风险确认", code),
			Capability: string(CapST), Board: string(b), Stock: code,
		}
	}
	return nil
}

// NormalizeForJSON 保证 nil map 不会输出成 null。
func (s *Scope) NormalizeForJSON() *Scope {
	if s == nil {
		return nil
	}
	if s.Boards == nil {
		s.Boards = map[Board]bool{}
	}
	if s.SellOnly == nil {
		s.SellOnly = map[string]bool{}
	}
	return s
}

func (s *Scope) JSON() string {
	if s == nil {
		return "{}"
	}
	b, _ := json.Marshal(s.NormalizeForJSON())
	return string(b)
}

// BoardVisibility 输出前端使用的板块可见性。
type BoardVisibility struct {
	Board   Board  `json:"board"`
	Label   string `json:"label"`
	Allowed bool   `json:"allowed"`
}

func (s *Scope) Visibility() []BoardVisibility {
	out := []BoardVisibility{}
	for _, b := range []Board{BoardMain, BoardGEM, BoardSTAR, BoardBSE} {
		allowed := false
		if s != nil {
			allowed = s.Boards[b]
		}
		out = append(out, BoardVisibility{Board: b, Label: BoardLabel(b), Allowed: allowed})
	}
	return out
}

func normalizeScopeCode(code string) string {
	return normalizeCode(code)
}

// normalizeCode 沿用系统行情代码格式 sh/sz/bj + 6 位。
func normalizeCode(code string) string {
	c := code
	if len(c) == 8 && (c[:2] == "sh" || c[:2] == "sz" || c[:2] == "bj") {
		return c
	}
	if len(c) == 6 {
		switch {
		case c[0] == '6':
			return "sh" + c
		case c[0] == '0' || c[0] == '3':
			return "sz" + c
		case c[0] == '4' || c[0] == '8' || c[0] == '9':
			return "bj" + c
		}
	}
	return c
}
