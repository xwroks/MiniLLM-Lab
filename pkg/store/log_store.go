package store

import (
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/model"
)

// ClassifyLog 将失败信息归类，供日志页分栏展示
func ClassifyLog(msg string) string {
	s := strings.ToLower(msg)
	switch {
	case strings.Contains(s, "missingsessionid") || strings.Contains(s, "x-opencode-session"):
		return "llm_session"
	case strings.Contains(s, "401") || strings.Contains(s, "403") || strings.Contains(s, "invalid api key") ||
		strings.Contains(s, "authentication") || strings.Contains(s, "unauthorized"):
		return "llm_auth"
	case strings.Contains(s, "429") || strings.Contains(s, "rate limit") || strings.Contains(s, "quota") ||
		strings.Contains(s, "insufficient"):
		return "llm_rate"
	case strings.Contains(s, "timeout") || strings.Contains(s, "deadline exceeded") ||
		strings.Contains(s, "connection refused") || strings.Contains(s, "no such host") || strings.Contains(s, "tls"):
		return "llm_network"
	case strings.Contains(s, "json") || strings.Contains(s, "解析") || strings.Contains(s, "不含"):
		return "llm_format"
	case strings.Contains(s, "同步") || strings.Contains(s, "sync"):
		return "data"
	case strings.Contains(s, "交易") || strings.Contains(s, "风控") || strings.Contains(s, "下单"):
		return "trade"
	case strings.Contains(s, "llm") || strings.Contains(s, "anthropic") || strings.Contains(s, "api"):
		return "llm_other"
	default:
		return "system"
	}
}

// ModeLabel 决策模式中文名，用于日志来源
func ModeLabel(mode string) string {
	switch mode {
	case "advise":
		return "AI建议"
	case "auto":
		return "AI自主"
	default:
		return "手动"
	}
}

// LogCategoryLabel 分类中文名
func LogCategoryLabel(cat string) string {
	switch cat {
	case "llm_auth":
		return "模型鉴权"
	case "llm_session":
		return "会话路由"
	case "llm_rate":
		return "限流配额"
	case "llm_network":
		return "网络超时"
	case "llm_format":
		return "输出格式"
	case "llm_other":
		return "模型其他"
	case "data":
		return "数据同步"
	case "trade":
		return "交易执行"
	default:
		return "系统异常"
	}
}

// AddSystemLog 写入一条运行日志；dedupe 非空时按 key 幂等
func (d *DB) AddSystemLog(uid int64, category, level, source, message, detail, dedupe string) error {
	return d.addSystemLogAt(uid, category, level, source, message, detail, dedupe, time.Now().Format("2006-01-02 15:04:05"))
}

func (d *DB) addSystemLogAt(uid int64, category, level, source, message, detail, dedupe, createdAt string) error {
	if strings.TrimSpace(dedupe) != "" {
		var n int
		if err := d.db.QueryRow(`SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='system' AND dedupe_key=?`, dedupe).Scan(&n); err == nil && n > 0 {
			return nil
		}
	}
	_, err := d.db.Exec(`INSERT INTO events(namespace,kind,user_id,category,level,source_id,summary,detail,dedupe_key,created_at,updated_at)
		VALUES('system','system',?,?,?,?,?,?,?,?,?)`,
		uid, category, level, source, truncateRunes(message, 500), truncateRunes(detail, 4000), dedupe, createdAt, createdAt)
	return err
}

// ListSystemLogs 查询日志；all=true 时管理员可看全部
func (d *DB) ListSystemLogs(uid int64, all bool, category string, limit int) []model.SystemLog {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	where := []string{"namespace='system'", "kind='system'"}
	args := []any{}
	if !all {
		where = append(where, "user_id=?")
		args = append(args, uid)
	}
	if category != "" {
		where = append(where, "category=?")
		args = append(args, category)
	}
	args = append(args, limit)
	q := `SELECT id,user_id,category,level,source_id AS source,summary AS message,detail,created_at FROM events WHERE ` +
		strings.Join(where, " AND ") + ` ORDER BY id DESC LIMIT ?`
	rows, err := d.db.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []model.SystemLog{}
	for rows.Next() {
		var x model.SystemLog
		if err := rows.Scan(&x.ID, &x.UserID, &x.Category, &x.Level, &x.Source, &x.Message, &x.Detail, &x.CreatedAt); err != nil {
			continue
		}
		out = append(out, x)
	}
	return out
}

// SystemLogStats 分类计数
func (d *DB) SystemLogStats(uid int64, all bool) map[string]int {
	where := "namespace='system' AND kind='system'"
	args := []any{}
	if !all {
		where = "namespace='system' AND kind='system' AND user_id=?"
		args = append(args, uid)
	}
	rows, err := d.db.Query(`SELECT category,COUNT(1) FROM events WHERE `+where+` GROUP BY category`, args...)
	if err != nil {
		return map[string]int{}
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var c string
		var n int
		if rows.Scan(&c, &n) == nil {
			out[c] = n
		}
	}
	return out
}

// BackfillTraceLogs 把历史 ai_traces 中的失败补写进日志表（幂等）
func (d *DB) BackfillTraceLogs() int {
	rows, err := d.db.Query(`SELECT id,user_id,mode,fallback,created_at FROM ai_runs WHERE record_type='trace' AND fallback<>'' ORDER BY id`)
	if err != nil {
		return 0
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var id, uid int64
		var mode, fallback, createdAt string
		if rows.Scan(&id, &uid, &mode, &fallback, &createdAt) != nil {
			continue
		}
		if fallback == "" {
			continue
		}
		cat := ClassifyLog(fallback)
		if err := d.addSystemLogAt(uid, cat, "error", "AI决策·"+ModeLabel(mode),
			truncateRunes(fallback, 300), fallback, "ai_trace:"+strconv.FormatInt(id, 10), createdAt); err == nil {
			n++
		}
	}
	return n
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
