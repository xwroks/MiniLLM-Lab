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
	ID           int64
	UserID       int64
	User         string
	ActorID      int64
	TargetUserID int64
	Action       string
	Resource     string
	Severity     string
	Result       string
	Detail       string
	BeforeJSON   string
	AfterJSON    string
	RequestID    string
	IP           string
	UserAgent    string
	CreatedAt    string
	PrevHash     string
	RowHash      string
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
