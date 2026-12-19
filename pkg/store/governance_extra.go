package store

import (
	"crypto/rand"
	"encoding/json"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

// ---- 双人复核审批 ----

// AdminApproval 敏感操作审批单。
type AdminApproval struct {
	ID          int64  `json:"id"`
	Endpoint    string `json:"endpoint"`
	BodyJSON    string `json:"body_json"`
	Summary     string `json:"summary"`
	Reason      string `json:"reason"`
	RequesterID int64  `json:"requester_id"`
	Requester   string `json:"requester"`
	Status      string `json:"status"`
	ApproverID  int64  `json:"approver_id"`
	Approver    string `json:"approver"`
	Result      string `json:"result"`
	Note        string `json:"note"`
	CreatedAt   string `json:"created_at"`
	DecidedAt   string `json:"decided_at"`
}

// CreateAdminApproval 新建待审批单。
func (d *DB) CreateAdminApproval(a *AdminApproval) (int64, error) {
	now := time.Now().Format(time.RFC3339)
	res, err := d.db.Exec(`INSERT INTO admin_ops(kind,endpoint,body_json,summary,reason,requester_id,requester,status,created_at,updated_at)
		VALUES('admin_approval',?,?,?,?,?,?,'pending',?,?)`, a.Endpoint, a.BodyJSON, a.Summary, a.Reason, a.RequesterID, a.Requester, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

const approvalSelect = `SELECT id,COALESCE(endpoint,''),COALESCE(body_json,'{}'),COALESCE(summary,''),COALESCE(reason,''),
	COALESCE(requester_id,0),COALESCE(requester,''),COALESCE(status,''),COALESCE(approver_id,0),COALESCE(approver,''),
	COALESCE(result,''),COALESCE(note,''),COALESCE(created_at,''),COALESCE(decided_at,'') FROM admin_ops WHERE kind='admin_approval'`

func scanApproval(sc interface{ Scan(...any) error }) (AdminApproval, error) {
	var a AdminApproval
	err := sc.Scan(&a.ID, &a.Endpoint, &a.BodyJSON, &a.Summary, &a.Reason, &a.RequesterID, &a.Requester, &a.Status,
		&a.ApproverID, &a.Approver, &a.Result, &a.Note, &a.CreatedAt, &a.DecidedAt)
	return a, err
}

// ListAdminApprovals 列出审批单（最新在前，最多 200 条）。
func (d *DB) ListAdminApprovals() []AdminApproval {
	rows, err := d.db.Query(approvalSelect + ` ORDER BY id DESC LIMIT 200`)
	if err != nil {
		return []AdminApproval{}
	}
	defer rows.Close()
	out := []AdminApproval{}
	for rows.Next() {
		if a, err := scanApproval(rows); err == nil {
			out = append(out, a)
		}
	}
	return out
}

// GetAdminApproval 读取单条审批单。
func (d *DB) GetAdminApproval(id int64) *AdminApproval {
	a, err := scanApproval(d.db.QueryRow(approvalSelect+` WHERE id=?`, id))
	if err != nil {
		return nil
	}
	return &a
}

// DecideAdminApproval 仅允许将 pending 单据更新为终态，返回是否成功抢占。
func (d *DB) DecideAdminApproval(id int64, status string, approverID int64, approver, result, note string) bool {
	res, err := d.db.Exec(`UPDATE admin_ops SET status=?, approver_id=?, approver=?, result=?, note=?, decided_at=?, updated_at=?
		WHERE id=? AND kind='admin_approval' AND status='pending'`, status, approverID, approver, result, note, time.Now().Format(time.RFC3339), time.Now().Format(time.RFC3339), id)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// ---- 批量治理辅助 ----

// PendingAllOrderIDs 返回全部未成交订单（买卖双向）的 (用户, 订单) 列表。
func (d *DB) PendingAllOrderIDs() [][2]int64 {
	rows, err := d.db.Query(`SELECT user_id,id FROM orders WHERE status IN ('submitted','partial','trigger_wait') ORDER BY user_id,id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out [][2]int64
	for rows.Next() {
		var uid, oid int64
		if err := rows.Scan(&uid, &oid); err == nil {
			out = append(out, [2]int64{uid, oid})
		}
	}
	return out
}

// PositionHolding 持仓持有人行（批量强平用）。
type PositionHolding struct {
	UserID int64
	Code   string
	Shares int
}

// AllPositionHoldings 返回所有会员持仓大于 0 的记录。
func (d *DB) AllPositionHoldings() []PositionHolding {
	rows, err := d.db.Query(`SELECT p.user_id,p.code,p.shares FROM positions p JOIN users u ON u.id=p.user_id
		WHERE p.shares>0 AND u.role='member' AND u.status<>'deleted' ORDER BY p.user_id,p.code`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PositionHolding
	for rows.Next() {
		var h PositionHolding
		if err := rows.Scan(&h.UserID, &h.Code, &h.Shares); err == nil {
			out = append(out, h)
		}
	}
	return out
}

// UnfreezeAllMembers 解除全部冻结交易会员，返回解除数量。
func (d *DB) UnfreezeAllMembers() (int, error) {
	res, err := d.db.Exec(`UPDATE users SET status='active' WHERE role='member' AND status='frozen'`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// ---- 2FA 恢复码与重置 ----

func hashRecoveryCode(code string) string {
	norm := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte("agl-2fa-recovery:" + norm))
	return hex.EncodeToString(sum[:])
}

// GenerateRecoveryCodes 生成 n 个一次性恢复码（XXXX-XXXX 十六进制）。
func GenerateRecoveryCodes(n int) []string {
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		buf := make([]byte, 4)
		if _, err := rand.Read(buf); err != nil {
			buf = []byte{byte(time.Now().UnixNano()), byte(time.Now().UnixNano() >> 8), 0x5a, 0xa5}
		}
		h := strings.ToUpper(hex.EncodeToString(buf))
		out = append(out, h[:4]+"-"+h[4:])
	}
	return out
}

type storedRecoveryCode struct {
	Hash  string `json:"hash"`
	UsedAt string `json:"used_at"`
}

func (d *DB) loadRecoveryCodes(uid int64) []storedRecoveryCode {
	var raw string
	if err := d.db.QueryRow(`SELECT COALESCE(recovery_codes_json,'[]') FROM admin_2fa WHERE user_id=?`, uid).Scan(&raw); err != nil {
		return []storedRecoveryCode{}
	}
	list := []storedRecoveryCode{}
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &list)
	}
	if list == nil {
		list = []storedRecoveryCode{}
	}
	return list
}

func (d *DB) saveRecoveryCodes(uid int64, list []storedRecoveryCode) error {
	if list == nil {
		list = []storedRecoveryCode{}
	}
	b, _ := json.Marshal(list)
	_, err := d.db.Exec(`INSERT INTO admin_2fa(user_id,recovery_codes_json,updated_at) VALUES(?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET recovery_codes_json=excluded.recovery_codes_json,updated_at=excluded.updated_at`,
		uid, string(b), time.Now().Format(time.RFC3339))
	return err
}

// SaveAdminRecoveryCodes 保存恢复码哈希（覆盖旧码）。
func (d *DB) SaveAdminRecoveryCodes(uid int64, codes []string) error {
	list := make([]storedRecoveryCode, 0, len(codes))
	for _, c := range codes {
		list = append(list, storedRecoveryCode{Hash: hashRecoveryCode(c)})
	}
	return d.saveRecoveryCodes(uid, list)
}

// ConsumeAdminRecoveryCode 校验并消费一次性恢复码。
func (d *DB) ConsumeAdminRecoveryCode(uid int64, code string) bool {
	if strings.TrimSpace(code) == "" {
		return false
	}
	want := hashRecoveryCode(code)
	list := d.loadRecoveryCodes(uid)
	matched := false
	for i := range list {
		if list[i].UsedAt == "" && list[i].Hash == want {
			list[i].UsedAt = time.Now().Format(time.RFC3339)
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	return d.saveRecoveryCodes(uid, list) == nil
}

// AdminRecoveryRemaining 剩余可用恢复码数量。
func (d *DB) AdminRecoveryRemaining(uid int64) int {
	n := 0
	for _, c := range d.loadRecoveryCodes(uid) {
		if c.UsedAt == "" {
			n++
		}
	}
	return n
}

// ResetAdmin2FA 重置/关闭指定管理员的 2FA（清空密钥、恢复码）。
func (d *DB) ResetAdmin2FA(uid int64) error {
	_, err := d.db.Exec(`UPDATE admin_2fa SET enabled=0, secret='', recovery_codes_json='[]', updated_at=? WHERE user_id=?`, time.Now().Format(time.RFC3339), uid)
	return err
}

// EnableAdmin2FAWithRecovery 校验动态码后启用 2FA，并重置恢复码。
func (d *DB) EnableAdmin2FAWithRecovery(uid int64, secret, code string) ([]string, bool) {
	if !VerifyTOTP(secret, code, time.Now()) {
		return nil, false
	}
	_, err := d.db.Exec(`INSERT INTO admin_2fa(user_id,secret,enabled,updated_at) VALUES(?,?,1,?)
		ON CONFLICT(user_id) DO UPDATE SET secret=excluded.secret, enabled=1, updated_at=excluded.updated_at`,
		uid, secret, time.Now().Format(time.RFC3339))
	if err != nil {
		return nil, false
	}
	codes := GenerateRecoveryCodes(8)
	if err := d.SaveAdminRecoveryCodes(uid, codes); err != nil {
		return nil, false
	}
	return codes, true
}
