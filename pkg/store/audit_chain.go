package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// AuditRowHash 计算单条审计日志的哈希（与写入时字段顺序保持一致）。
func AuditRowHash(prev, user string, actorID, targetID int64, action, resource, severity, result, detail, before, after, requestID, ip, ua, created string) string {
	parts := []string{prev, user, strconv.FormatInt(actorID, 10), strconv.FormatInt(targetID, 10), action,
		resource, severity, result, detail, before, after, requestID, ip, ua, created}
	h := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
	return hex.EncodeToString(h[:])
}

// AuditExportRow 审计导出/校验使用的扁平行。
type AuditExportRow struct {
	ID           int64  `json:"id"`
	UserID       int64  `json:"user_id"`
	User         string `json:"user"`
	ActorID      int64  `json:"actor_id"`
	TargetUserID int64  `json:"target_user_id"`
	Action       string `json:"action"`
	Resource     string `json:"resource"`
	Severity     string `json:"severity"`
	Result       string `json:"result"`
	Detail       string `json:"detail"`
	BeforeJSON   string `json:"before_json"`
	AfterJSON    string `json:"after_json"`
	RequestID    string `json:"request_id"`
	IP           string `json:"ip"`
	UserAgent    string `json:"user_agent"`
	CreatedAt    string `json:"created_at"`
	PrevHash     string `json:"prev_hash"`
	RowHash      string `json:"row_hash"`
}

// ListAuditExport 按 id 升序列出审计日志（最多 limit 条；action 非空时按动作模糊过滤）。
func (d *DB) ListAuditExport(limit int, action string) []AuditExportRow {
	if limit <= 0 || limit > 50000 {
		limit = 5000
	}
	q := `SELECT id,COALESCE(user_id,0),COALESCE(user,''),COALESCE(actor_id,0),COALESCE(target_user_id,0),COALESCE(action,''),
		COALESCE(resource,''),COALESCE(severity,''),COALESCE(result,''),COALESCE(detail,''),COALESCE(before_json,''),
		COALESCE(after_json,''),COALESCE(request_id,''),COALESCE(ip,''),COALESCE(user_agent,''),COALESCE(created_at,''),
		COALESCE(prev_hash,''),COALESCE(row_hash,'') FROM audit_logs`
	args := []any{}
	if action != "" {
		q += ` WHERE action LIKE ?`
		args = append(args, "%"+action+"%")
	}
	q += ` ORDER BY id ASC LIMIT ?`
	args = append(args, limit)
	rows, err := d.db.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []AuditExportRow
	for rows.Next() {
		var r AuditExportRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.User, &r.ActorID, &r.TargetUserID, &r.Action, &r.Resource, &r.Severity,
			&r.Result, &r.Detail, &r.BeforeJSON, &r.AfterJSON, &r.RequestID, &r.IP, &r.UserAgent, &r.CreatedAt,
			&r.PrevHash, &r.RowHash); err == nil {
			out = append(out, r)
		}
	}
	return out
}

// RebuildAuditChainIfNeeded 审计哈希链历史回填：若存在未哈希的历史记录（row_hash 为空），
// 则按 id 升序从头重建整条 SHA-256 哈希链（内容不变，仅重算 prev_hash/row_hash）。
func (d *DB) RebuildAuditChainIfNeeded() (int, error) {
	d.auditMu.Lock()
	defer d.auditMu.Unlock()
	var legacy int
	if err := d.db.QueryRow(`SELECT COUNT(1) FROM audit_logs WHERE COALESCE(row_hash,'')=''`).Scan(&legacy); err != nil {
		return 0, err
	}
	if legacy == 0 {
		return 0, nil
	}
	rows, err := d.db.Query(`SELECT id,COALESCE(user,''),COALESCE(actor_id,0),COALESCE(target_user_id,0),COALESCE(action,''),
		COALESCE(resource,''),COALESCE(severity,''),COALESCE(result,''),COALESCE(detail,''),COALESCE(before_json,''),
		COALESCE(after_json,''),COALESCE(request_id,''),COALESCE(ip,''),COALESCE(user_agent,''),COALESCE(created_at,'')
		FROM audit_logs ORDER BY id ASC`)
	if err != nil {
		return 0, err
	}
	type row struct {
		id                    int64
		user                  string
		actorID, targetID     int64
		action, resource, sev string
		result, detail        string
		before, after, reqID  string
		ip, ua, created       string
	}
	var list []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.user, &r.actorID, &r.targetID, &r.action, &r.resource, &r.sev, &r.result,
			&r.detail, &r.before, &r.after, &r.reqID, &r.ip, &r.ua, &r.created); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	tx, err := d.db.Begin()
	if err != nil {
		return 0, err
	}
	prev := ""
	for _, r := range list {
		h := AuditRowHash(prev, r.user, r.actorID, r.targetID, r.action, r.resource, r.sev, r.result, r.detail,
			r.before, r.after, r.reqID, r.ip, r.ua, r.created)
		if _, err := tx.Exec(`UPDATE audit_logs SET prev_hash=?, row_hash=? WHERE id=?`, prev, h, r.id); err != nil {
			_ = tx.Rollback()
			return 0, err
		}
		prev = h
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(list), nil
}

// AuditChainReport 审计哈希链校验结果。
type AuditChainReport struct {
	OK         bool   `json:"ok"`
	CheckedAt  string `json:"checked_at"`
	TotalRows  int    `json:"total_rows"`
	HashedRows int    `json:"hashed_rows"`
	LegacyRows int    `json:"legacy_rows"`
	HeadHash   string `json:"head_hash"`
	BrokenID   int64  `json:"broken_id,omitempty"`
	BrokenMsg  string `json:"broken_msg,omitempty"`
}

// VerifyAuditChain 逐条重算哈希链，发现篡改/断链即返回定位。
func (d *DB) VerifyAuditChain() AuditChainReport {
	rep := AuditChainReport{OK: true, CheckedAt: time.Now().Format(time.RFC3339)}
	rows := d.ListAuditExport(50000, "")
	rep.TotalRows = len(rows)
	expectedPrev := ""
	legacySeen := false
	hashedSeen := false
	for _, r := range rows {
		if r.RowHash == "" {
			rep.LegacyRows++
			if hashedSeen {
				// 老格式空哈希出现在新链之后，视为断链。
				rep.OK = false
				rep.BrokenID = r.ID
				rep.BrokenMsg = "哈希链中出现未哈希记录"
				break
			}
			legacySeen = true
			continue
		}
		if !hashedSeen && legacySeen {
			// 兼容历史遗留：首次进入哈希链时 prev 允许为空。
			expectedPrev = ""
		}
		hashedSeen = true
		rep.HashedRows++
		if r.PrevHash != expectedPrev {
			rep.OK = false
			rep.BrokenID = r.ID
			rep.BrokenMsg = fmt.Sprintf("prev_hash 不匹配：期望 %s 实际 %s", shortHash(expectedPrev), shortHash(r.PrevHash))
			break
		}
		calc := AuditRowHash(r.PrevHash, r.User, r.ActorID, r.TargetUserID, r.Action, r.Resource, r.Severity, r.Result,
			r.Detail, r.BeforeJSON, r.AfterJSON, r.RequestID, r.IP, r.UserAgent, r.CreatedAt)
		if calc != r.RowHash {
			rep.OK = false
			rep.BrokenID = r.ID
			rep.BrokenMsg = "row_hash 重算不一致（记录可能被篡改）"
			break
		}
		expectedPrev = r.RowHash
		rep.HeadHash = r.RowHash
	}
	return rep
}

func shortHash(h string) string {
	if h == "" {
		return "(空)"
	}
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
