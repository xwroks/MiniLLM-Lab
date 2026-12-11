package store

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DataSource 是「数据与来源」的统一来源目录。
// 管理端维护发布状态、选择范围、优先级和配额；用户端只读取已发布来源。
type DataSource struct {
	ID             string  `json:"id"`
	Category       string  `json:"category"`
	Name           string  `json:"name"`
	Provider       string  `json:"provider"`
	Endpoint       string  `json:"endpoint"`
	ProbePath      string  `json:"probe_path"`
	Status         string  `json:"status"`
	Health         string  `json:"health"`
	Published      int     `json:"published"`
	UserSelectable int     `json:"user_selectable"`
	Priority       int     `json:"priority"`
	Weight         float64 `json:"weight"`
	QuotaDaily     int     `json:"quota_daily"`
	QuotaNote      string  `json:"quota_note"`
	AccessTier     string  `json:"access_tier"`
	UnitCost       float64 `json:"unit_cost"`
	BillingNote    string  `json:"billing_note"`
	ConfigJSON     string  `json:"-"`
	LatencyMS      int     `json:"latency_ms"`
	LastOKAt       string  `json:"last_ok_at"`
	LastError      string  `json:"last_error"`
	LastCheckedAt  string  `json:"last_checked_at"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// SourceHealthCheck 是一次来源探活的落库记录。
type SourceHealthCheck struct {
	ID          int64  `json:"id"`
	SourceID    string `json:"source_id"`
	TriggerType string `json:"trigger_type"`
	Health      string `json:"health"`
	StatusCode  int    `json:"status_code"`
	LatencyMS   int    `json:"latency_ms"`
	Error       string `json:"error"`
	CheckedAt   string `json:"checked_at"`
}

// BuiltinDataSourceIDs 返回随程序发布的来源 ID，内置来源不可硬删除。
func BuiltinDataSourceIDs() map[string]bool {
	out := map[string]bool{}
	for _, s := range sourceSeeds() {
		out[s.ID] = true
	}
	return out
}

// IsBuiltinDataSource 报告来源是否为内置来源。
func IsBuiltinDataSource(id string) bool {
	return BuiltinDataSourceIDs()[strings.TrimSpace(id)]
}

// UserSourcePref 是用户对某一类来源的个人选择。
type UserSourcePref struct {
	UserID    int64  `json:"user_id"`
	Category  string `json:"category"`
	SourceID  string `json:"source_id"`
	Priority  int    `json:"priority"`
	Enabled   int    `json:"enabled"`
	UpdatedAt string `json:"updated_at"`
}

type sourceSeed struct {
	ID, Category, Name, Provider, Endpoint string
	Priority, Selectable                   int
	QuotaDaily                             int
	QuotaNote                              string
	ProbePath                              string
}

func sourceSeeds() []sourceSeed {
	return []sourceSeed{
		// 行情源：平台统一口径，用户只能查看，不可切换。
		{ID: "tencent-qfq", Category: "market", Name: "腾讯行情", Provider: "tencent", Endpoint: "qt.gtimg.cn", Priority: 10, Selectable: 0, QuotaDaily: 0, QuotaNote: "平台统一行情源，用户不可切换"},
		{ID: "sina-qfq", Category: "market", Name: "新浪行情", Provider: "sina", Endpoint: "hq.sinajs.cn", Priority: 20, Selectable: 0, QuotaDaily: 0, QuotaNote: "备用行情源，平台统一调度"},
		{ID: "sohu-qfq", Category: "market", Name: "搜狐行情", Provider: "sohu", Endpoint: "q.stock.sohu.com", Priority: 30, Selectable: 0, QuotaDaily: 0, QuotaNote: "备用行情源，平台统一调度"},
		{ID: "eastmoney-qfq", Category: "market", Name: "东方财富行情", Provider: "eastmoney", Endpoint: "push2.eastmoney.com", Priority: 40, Selectable: 0, QuotaDaily: 0, QuotaNote: "备用行情源，平台统一调度"},
		{ID: "eastmoney-market", Category: "market", Name: "东方财富全市场", Provider: "eastmoney-market",
			Endpoint: "push2.eastmoney.com", ProbePath: "/api/qt/clist/get?pn=1&pz=1&po=1&np=1&fltt=2&invt=2&fid=f3&fs=m:0+t:6,m:0+t:80,m:1+t:2,m:1+t:23,m:0+t:81+s:2048&fields=f12",
			Priority: 5, Selectable: 0, QuotaDaily: 0, QuotaNote: "全市场快照与榜单主源，用户不可切换"},

		// 资讯源：用户可在已发布范围内选择优先顺序。
		{ID: "eastmoney-news", Category: "news", Name: "东方财富财经要闻", Provider: "eastmoney", Endpoint: "np-listapi.eastmoney.com", Priority: 10, Selectable: 1, QuotaDaily: 500, QuotaNote: "默认资讯主源，覆盖财经要闻与多媒体系转载"},
		{ID: "sina-news", Category: "news", Name: "新浪财经 7x24", Provider: "sina", Endpoint: "zhibo.sina.com.cn", Priority: 20, Selectable: 1, QuotaDaily: 500, QuotaNote: "7x24 快讯，覆盖宏观、公司与全球市场"},
		{ID: "ths-news", Category: "news", Name: "同花顺财经", Provider: "ths", Endpoint: "news.10jqka.com.cn", Priority: 30, Selectable: 1, QuotaDaily: 500, QuotaNote: "A 股公告与个股关联资讯，含结构化股票标签"},
		{ID: "yicai-news", Category: "news", Name: "第一财经", Provider: "yicai", Endpoint: "www.yicai.com", Priority: 40, Selectable: 1, QuotaDaily: 500, QuotaNote: "宏观、产经、科技与海外市场频道聚合"},
		{ID: "wscn-news", Category: "news", Name: "华尔街见闻", Provider: "wscn", Endpoint: "api-one-wscn.awtmt.com", Priority: 50, Selectable: 1, QuotaDaily: 500, QuotaNote: "全球、A 股与商品快讯"},

		// 检索源：builtin 默认，商业 provider 需管理端配置密钥后发布。
		{ID: "search-builtin", Category: "search", Name: "内置联网检索", Provider: "builtin", Endpoint: "", Priority: 10, Selectable: 1, QuotaDaily: 200, QuotaNote: "无需额外密钥"},
		{ID: "search-tavily", Category: "search", Name: "Tavily", Provider: "tavily", Endpoint: "api.tavily.com", Priority: 20, Selectable: 1, QuotaDaily: 100, QuotaNote: "需管理端配置 API Key"},
		{ID: "search-serper", Category: "search", Name: "Serper", Provider: "serper", Endpoint: "google.serper.dev", Priority: 30, Selectable: 1, QuotaDaily: 100, QuotaNote: "需管理端配置 API Key"},
		{ID: "search-bocha", Category: "search", Name: "博查 Bocha", Provider: "bocha", Endpoint: "api.bochaai.com", Priority: 40, Selectable: 1, QuotaDaily: 100, QuotaNote: "需管理端配置 API Key"},

		// 平台 LLM 由管理端统一配置；用户个人模型在用户端「AI 模型」单独维护。
		{ID: "llm-platform", Category: "llm", Name: "平台默认大模型", Provider: "platform", Endpoint: "", Priority: 10, Selectable: 0, QuotaDaily: 0, QuotaNote: "平台统一配置，用户可查看"},
		{ID: "llm-personal", Category: "llm", Name: "我的大模型", Provider: "personal", Endpoint: "", Priority: 20, Selectable: 0, QuotaDaily: 0, QuotaNote: "用户个人配置，受平台策略约束"},

		// 通知渠道：首版只读展示，用户个人通知渠道在 P1 开放。
		{ID: "notify-wechat", Category: "notify", Name: "企业微信机器人", Provider: "wechat", Endpoint: "qyapi.weixin.qq.com", Priority: 10, Selectable: 0, QuotaDaily: 0, QuotaNote: "平台通知渠道"},
		{ID: "notify-feishu", Category: "notify", Name: "飞书机器人", Provider: "feishu", Endpoint: "open.feishu.cn", Priority: 20, Selectable: 0, QuotaDaily: 0, QuotaNote: "平台通知渠道"},
		{ID: "notify-email", Category: "notify", Name: "SMTP 邮件", Provider: "email", Endpoint: "", Priority: 30, Selectable: 0, QuotaDaily: 0, QuotaNote: "平台通知渠道"},
	}
}

func (d *DB) migrateV48() error {
	return d.seedDataSources()
}

// migrateV48SearchGate 首版只有 builtin 检索真正接入调用。
// 其余 provider 先注册但不发布、不可选；P1 配置密钥并接入后再由管理端发布。
func (d *DB) migrateV48SearchGate() error {
	var done string
	_ = d.db.QueryRow(`SELECT value FROM meta WHERE key='v48_search_gate'`).Scan(&done)
	if done == "1" {
		return nil
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	if _, err := d.db.Exec(`UPDATE data_sources SET published=0,user_selectable=0,updated_at=?
		WHERE id IN ('search-tavily','search-serper','search-bocha')`, now); err != nil {
		return err
	}
	_, err := d.db.Exec(`INSERT INTO meta(key,value) VALUES('v48_search_gate','1')
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`)
	return err
}

// seedDataSources 幂等写入基础来源目录，不覆盖管理员已经调整的发布/优先级。
func (d *DB) seedDataSources() error {
	now := time.Now().Format("2006-01-02 15:04:05")
	for _, s := range sourceSeeds() {
		_, err := d.db.Exec(`INSERT INTO data_sources
			(id,category,name,provider,endpoint,probe_path,status,health,published,user_selectable,priority,weight,quota_daily,quota_note,config_json,created_at,updated_at)
			VALUES(?,?,?,?,?,?,'active','unknown',1,?,?,1,?,?,'{}',?,?)
			ON CONFLICT(id) DO NOTHING`,
			s.ID, s.Category, s.Name, s.Provider, s.Endpoint, s.ProbePath, s.Selectable, s.Priority, s.QuotaDaily, s.QuotaNote, now, now)
		if err != nil {
			return fmt.Errorf("seed data source %s: %w", s.ID, err)
		}
	}
	return nil
}

func scanDataSource(scanner interface{ Scan(...any) error }) (DataSource, error) {
	var s DataSource
	err := scanner.Scan(&s.ID, &s.Category, &s.Name, &s.Provider, &s.Endpoint, &s.ProbePath, &s.Status, &s.Health,
		&s.Published, &s.UserSelectable, &s.Priority, &s.Weight, &s.QuotaDaily, &s.QuotaNote,
		&s.AccessTier, &s.UnitCost, &s.BillingNote,
		&s.ConfigJSON, &s.LatencyMS, &s.LastOKAt, &s.LastError, &s.LastCheckedAt, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

const dataSourceColumns = `id,category,name,provider,endpoint,probe_path,status,health,published,user_selectable,priority,weight,quota_daily,quota_note,access_tier,unit_cost,billing_note,config_json,latency_ms,COALESCE(last_ok_at,''),last_error,COALESCE(last_checked_at,''),created_at,updated_at`

// ListDataSources 按分类与关键词查询来源目录。category 为空时返回全部。
func (d *DB) ListDataSources(category, q string, publishedOnly bool) []DataSource {
	where := []string{"1=1"}
	args := []any{}
	if strings.TrimSpace(category) != "" {
		where = append(where, "category=?")
		args = append(args, strings.TrimSpace(category))
	}
	if strings.TrimSpace(q) != "" {
		where = append(where, "(name LIKE ? OR id LIKE ? OR provider LIKE ?)")
		kw := "%" + strings.TrimSpace(q) + "%"
		args = append(args, kw, kw, kw)
	}
	if publishedOnly {
		where = append(where, "published=1")
	}
	rows, err := d.db.Query(`SELECT `+dataSourceColumns+` FROM data_sources WHERE `+strings.Join(where, " AND ")+` ORDER BY category, priority, id`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]DataSource, 0, 16)
	for rows.Next() {
		s, err := scanDataSource(rows)
		if err == nil {
			out = append(out, s)
		}
	}
	return out
}

func (d *DB) GetDataSource(id string) (DataSource, bool) {
	row := d.db.QueryRow(`SELECT `+dataSourceColumns+` FROM data_sources WHERE id=?`, strings.TrimSpace(id))
	s, err := scanDataSource(row)
	if err != nil {
		return DataSource{}, false
	}
	return s, true
}

// CreateDataSource 登记一个来源。ID/分类由调用方校验，存储层只做基础兜底。
func (d *DB) CreateDataSource(s DataSource) error {
	s.ID = strings.TrimSpace(s.ID)
	if s.ID == "" {
		return fmt.Errorf("来源 ID 不能为空")
	}
	if s.Status == "" {
		s.Status = "active"
	}
	if s.Health == "" {
		s.Health = "unknown"
	}
	if s.Weight <= 0 {
		s.Weight = 1
	}
	if s.AccessTier == "" {
		s.AccessTier = "free"
	}
	now := nowText()
	_, err := d.db.Exec(`INSERT INTO data_sources
		(id,category,name,provider,endpoint,probe_path,status,health,published,user_selectable,priority,weight,quota_daily,quota_note,access_tier,unit_cost,billing_note,config_json,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'{}',?,?)`,
		s.ID, s.Category, s.Name, s.Provider, s.Endpoint, s.ProbePath, s.Status, s.Health,
		s.Published, s.UserSelectable, s.Priority, s.Weight, s.QuotaDaily, s.QuotaNote,
		s.AccessTier, s.UnitCost, s.BillingNote, now, now)
	if err != nil {
		return fmt.Errorf("创建来源失败: %w", err)
	}
	return nil
}

// UpdateDataSource 更新来源的非健康字段；健康字段由探活单独维护。
func (d *DB) UpdateDataSource(s DataSource) error {
	if s.Status == "" {
		s.Status = "active"
	}
	if s.Weight <= 0 {
		s.Weight = 1
	}
	if s.AccessTier == "" {
		s.AccessTier = "free"
	}
	res, err := d.db.Exec(`UPDATE data_sources SET
		name=?,provider=?,endpoint=?,probe_path=?,status=?,published=?,user_selectable=?,
		priority=?,weight=?,quota_daily=?,quota_note=?,access_tier=?,unit_cost=?,billing_note=?,updated_at=? WHERE id=?`,
		s.Name, s.Provider, s.Endpoint, s.ProbePath, s.Status, s.Published, s.UserSelectable,
		s.Priority, s.Weight, s.QuotaDaily, s.QuotaNote, s.AccessTier, s.UnitCost, s.BillingNote, nowText(), strings.TrimSpace(s.ID))
	if err != nil {
		return fmt.Errorf("更新来源失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("来源不存在")
	}
	return nil
}

// DeleteDataSource 硬删除自定义来源，并清理依赖的个人偏好、健康流水与用量。
func (d *DB) DeleteDataSource(id string) error {
	id = strings.TrimSpace(id)
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM user_source_prefs WHERE source_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM source_health_checks WHERE source_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM source_usage_daily WHERE source_id=?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM data_sources WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("来源不存在")
	}
	return tx.Commit()
}

// SourceHealthSettings 返回自动探活开关、间隔秒数和最近一次运行时间。
func (d *DB) SourceHealthSettings() (bool, int, string) {
	auto := strings.TrimSpace(d.metaValue("source_health_auto", "0"))
	interval, _ := strconv.Atoi(strings.TrimSpace(d.metaValue("source_health_interval", "300")))
	if interval < 60 {
		interval = 60
	}
	if interval > 86400 {
		interval = 86400
	}
	return auto == "1", interval, strings.TrimSpace(d.metaValue("source_health_last_run", ""))
}

// SetSourceHealthSettings 持久化自动探活设置。
func (d *DB) SetSourceHealthSettings(enabled bool, intervalSec int) error {
	if intervalSec < 60 {
		intervalSec = 60
	}
	if intervalSec > 86400 {
		intervalSec = 86400
	}
	auto := "0"
	if enabled {
		auto = "1"
	}
	if err := d.setMetaValue("source_health_auto", auto); err != nil {
		return err
	}
	return d.setMetaValue("source_health_interval", strconv.Itoa(intervalSec))
}

// MarkSourceHealthRun 记录自动探活最近一次运行时间。
func (d *DB) MarkSourceHealthRun(at string) error {
	return d.setMetaValue("source_health_last_run", at)
}

// AddSourceHealthCheck 写入一条探活流水。
func (d *DB) AddSourceHealthCheck(c SourceHealthCheck) error {
	if c.TriggerType == "" {
		c.TriggerType = "manual"
	}
	if c.Health == "" {
		c.Health = "unknown"
	}
	if c.CheckedAt == "" {
		c.CheckedAt = nowText()
	}
	_, err := d.db.Exec(`INSERT INTO source_health_checks
		(source_id,trigger_type,health,status_code,latency_ms,error,checked_at)
		VALUES(?,?,?,?,?,?,?)`,
		strings.TrimSpace(c.SourceID), c.TriggerType, c.Health, c.StatusCode, c.LatencyMS, c.Error, c.CheckedAt)
	return err
}

// PruneSourceHealthChecks 只保留最近 max 条流水，防止自动检查长期运行撑大数据库。
func (d *DB) PruneSourceHealthChecks(max int) error {
	if max < 100 {
		max = 100
	}
	_, err := d.db.Exec(`DELETE FROM source_health_checks WHERE id NOT IN (
		SELECT id FROM source_health_checks ORDER BY id DESC LIMIT ?)`, max)
	return err
}

// ListSourceHealthChecks 返回最近的探活流水。
func (d *DB) ListSourceHealthChecks(limit int) []SourceHealthCheck {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	rows, err := d.db.Query(`SELECT id,source_id,trigger_type,health,status_code,latency_ms,error,checked_at
		FROM source_health_checks ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]SourceHealthCheck, 0, limit)
	for rows.Next() {
		var c SourceHealthCheck
		if err := rows.Scan(&c.ID, &c.SourceID, &c.TriggerType, &c.Health, &c.StatusCode, &c.LatencyMS, &c.Error, &c.CheckedAt); err == nil {
			out = append(out, c)
		}
	}
	return out
}

func (d *DB) metaValue(key, def string) string {
	var v string
	if err := d.db.QueryRow(`SELECT value FROM meta WHERE key=?`, key).Scan(&v); err != nil {
		return def
	}
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func (d *DB) setMetaValue(key, value string) error {
	_, err := d.db.Exec(`INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

func (d *DB) SetDataSourcePublished(id string, published bool) error {
	_, err := d.db.Exec(`UPDATE data_sources SET published=?, updated_at=? WHERE id=?`, boolInt(published), nowText(), strings.TrimSpace(id))
	return err
}

func (d *DB) SetDataSourcePriority(id string, priority int) error {
	if priority < 0 {
		priority = 0
	}
	if priority > 9999 {
		priority = 9999
	}
	_, err := d.db.Exec(`UPDATE data_sources SET priority=?, updated_at=? WHERE id=?`, priority, nowText(), strings.TrimSpace(id))
	return err
}

func (d *DB) SetDataSourceQuota(id string, quota int, note string) error {
	if quota < 0 {
		quota = 0
	}
	_, err := d.db.Exec(`UPDATE data_sources SET quota_daily=?, quota_note=?, updated_at=? WHERE id=?`, quota, strings.TrimSpace(note), nowText(), strings.TrimSpace(id))
	return err
}

// UpdateDataSourceHealth 持久化行情源最近一次健康快照。
func (d *DB) UpdateDataSourceHealth(id, health string, latencyMS int, lastOK, lastErr string) error {
	if latencyMS < 0 {
		latencyMS = 0
	}
	if health == "" {
		health = "unknown"
	}
	_, err := d.db.Exec(`UPDATE data_sources SET health=?, latency_ms=?, last_ok_at=?, last_error=?, last_checked_at=?, updated_at=? WHERE id=?`,
		health, latencyMS, nullableText(lastOK), lastErr, nowText(), nowText(), strings.TrimSpace(id))
	return err
}

// ListUserSourcePrefs 返回用户在某类来源下的个人选择；category 为空时返回全部。
func (d *DB) ListUserSourcePrefs(uid int64, category string) []UserSourcePref {
	query := `SELECT user_id,category,source_id,priority,enabled,updated_at FROM user_source_prefs WHERE user_id=?`
	args := []any{uid}
	if strings.TrimSpace(category) != "" {
		query += ` AND category=?`
		args = append(args, strings.TrimSpace(category))
	}
	query += ` ORDER BY category, priority, source_id`
	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]UserSourcePref, 0, 8)
	for rows.Next() {
		var p UserSourcePref
		if err := rows.Scan(&p.UserID, &p.Category, &p.SourceID, &p.Priority, &p.Enabled, &p.UpdatedAt); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// SaveUserSourcePrefs 全量替换用户某类来源选择；sourceIDs 为空表示恢复平台默认。
func (d *DB) SaveUserSourcePrefs(uid int64, category string, sourceIDs []string) error {
	if uid <= 0 {
		return fmt.Errorf("invalid user")
	}
	category = strings.TrimSpace(category)
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM user_source_prefs WHERE user_id=? AND category=?`, uid, category); err != nil {
		return err
	}
	seen := map[string]bool{}
	now := nowText()
	priority := 0
	for _, id := range sourceIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		priority++
		if _, err := tx.Exec(`INSERT INTO user_source_prefs(user_id,category,source_id,priority,enabled,updated_at) VALUES(?,?,?,?,1,?)`,
			uid, category, id, priority, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// AddSourceUsage 累加一次来源调用，供用户「我的用量」与管理端调用统计使用。
func (d *DB) AddSourceUsage(uid int64, sourceID string, calls, failures int, cost float64, latencyMS int) error {
	if uid < 0 {
		uid = 0
	}
	if calls < 0 {
		calls = 0
	}
	if failures < 0 {
		failures = 0
	}
	if cost < 0 {
		cost = 0
	}
	if latencyMS < 0 {
		latencyMS = 0
	}
	_, err := d.db.Exec(`INSERT INTO source_usage_daily(date,user_id,source_id,calls,failures,cost,latency_ms,updated_at)
		VALUES(?,?,?,?,?,?,?,?)
		ON CONFLICT(date,user_id,source_id) DO UPDATE SET
		calls=calls+excluded.calls, failures=failures+excluded.failures,
		cost=cost+excluded.cost,
		latency_ms=CASE WHEN excluded.latency_ms>0 THEN (latency_ms+excluded.latency_ms)/2 ELSE latency_ms END,
		updated_at=excluded.updated_at`,
		time.Now().Format("2006-01-02"), uid, strings.TrimSpace(sourceID), calls, failures, cost, latencyMS, nowText())
	return err
}

// SourceUsageSummary 返回某用户当天来源用量与总配额口径。
// SourceUsageToday 返回平台今日某来源调用次数（用于配额展示）。
func (d *DB) SourceUsageToday(sourceID string) int {
	var n int
	_ = d.db.QueryRow(`SELECT COALESCE(SUM(calls),0) FROM source_usage_daily
		WHERE date=? AND user_id=0 AND source_id=?`, time.Now().Format("2006-01-02"), strings.TrimSpace(sourceID)).Scan(&n)
	return n
}

// SourceUsageSummary 返回用户今日各来源用量。
func (d *DB) SourceUsageSummary(uid int64) map[string]any {
	today := time.Now().Format("2006-01-02")
	rows, err := d.db.Query(`SELECT u.source_id,COALESCE(s.name,u.source_id),COALESCE(s.category,''),COALESCE(s.quota_daily,0),
		u.calls,u.failures,u.cost,u.latency_ms
		FROM source_usage_daily u LEFT JOIN data_sources s ON s.id=u.source_id
		WHERE u.user_id=? AND u.date=? ORDER BY u.calls DESC`, uid, today)
	items := make([]map[string]any, 0, 8)
	totalCalls, totalFailures := 0, 0
	totalCost := 0.0
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, name, category string
			var quota, calls, failures, latency int
			var cost float64
			if err := rows.Scan(&id, &name, &category, &quota, &calls, &failures, &cost, &latency); err != nil {
				continue
			}
			totalCalls += calls
			totalFailures += failures
			totalCost += cost
			items = append(items, map[string]any{
				"source_id": id, "name": name, "category": category, "quota_daily": quota,
				"calls": calls, "failures": failures, "cost": cost, "latency_ms": latency,
			})
		}
	}
	// LLM 调用沿用 ai_traces 的真实成本与次数，避免重复记录。
	var llmCalls, llmFailure int
	var llmCost float64
	_ = d.db.QueryRow(`SELECT COUNT(1),COALESCE(SUM(CASE WHEN fallback<>'' THEN 1 ELSE 0 END),0),COALESCE(SUM(cost_usd),0)
		FROM ai_traces WHERE user_id=? AND date=?`, uid, today).Scan(&llmCalls, &llmFailure, &llmCost)
	if llmCalls > 0 {
		totalCalls += llmCalls
		totalFailures += llmFailure
		totalCost += llmCost
		items = append(items, map[string]any{
			"source_id": "llm-personal", "name": "AI 模型调用", "category": "llm", "quota_daily": 0,
			"calls": llmCalls, "failures": llmFailure, "cost": llmCost, "latency_ms": 0,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		return int(items[i]["calls"].(int)) > int(items[j]["calls"].(int))
	})
	return map[string]any{
		"date": today, "calls": totalCalls, "failures": totalFailures, "cost": totalCost,
		"quota": 0, "remaining": 0, "items": items,
	}
}

// AdminSourceUsage 返回全平台当天来源调用汇总。
func (d *DB) AdminSourceUsage() []map[string]any {
	today := time.Now().Format("2006-01-02")
	return d.adminRows(`SELECT u.source_id,COALESCE(s.name,u.source_id) AS name,COALESCE(s.category,'') AS category,
		SUM(u.calls) AS calls,SUM(u.failures) AS failures,SUM(u.cost) AS cost,
		CAST(AVG(NULLIF(u.latency_ms,0)) AS INTEGER) AS latency_ms
		FROM source_usage_daily u LEFT JOIN data_sources s ON s.id=u.source_id
		WHERE u.date=? GROUP BY u.source_id ORDER BY calls DESC`, today)
}

// AdminSourceQuality 返回日线来源覆盖与质量摘要。
func (d *DB) AdminSourceQuality() map[string]any {
	rows := d.adminRows(`SELECT COALESCE(NULLIF(source,''),'未标记') AS source,COUNT(1) AS bars,COUNT(DISTINCT code) AS codes,
		MIN(date) AS first_date,MAX(date) AS last_date FROM daily_bars GROUP BY source ORDER BY bars DESC`)
	var totalBars int
	var latest string
	for _, r := range rows {
		if n, ok := r["bars"].(int64); ok {
			totalBars += int(n)
		} else if n, ok := r["bars"].(int); ok {
			totalBars += n
		}
		if s, ok := r["last_date"].(string); ok && s > latest {
			latest = s
		}
	}
	counts := d.adminRows(`SELECT category,COUNT(1) AS total,SUM(CASE WHEN published=1 THEN 1 ELSE 0 END) AS published
		FROM data_sources WHERE category IN ('market','news','search') GROUP BY category ORDER BY category`)
	var missing int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM stock_meta s WHERE NOT EXISTS (SELECT 1 FROM daily_bars b WHERE b.code=s.code)`).Scan(&missing)
	return map[string]any{
		"items": rows, "total_bars": totalBars, "latest_date": latest,
		"categories": counts, "missing_codes": missing,
		"source_count":  d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE category IN ('market','news','search')`),
		"service_count": d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE category IN ('llm','notify')`),
	}
}

// AdminSourceEntitlements 返回用户来源授权、选择与今日用量概览。
func (d *DB) AdminSourceEntitlements() map[string]any {
	rows := d.adminRows(`SELECT u.id AS user_id,u.username,u.nickname,u.status,
		(SELECT COUNT(1) FROM user_source_prefs p WHERE p.user_id=u.id) AS prefs,
		(SELECT COUNT(1) FROM user_source_prefs p WHERE p.user_id=u.id AND p.category='news') AS news_prefs,
		(SELECT COUNT(1) FROM user_source_prefs p WHERE p.user_id=u.id AND p.category='search') AS search_prefs,
		(SELECT COALESCE(SUM(x.calls),0) FROM source_usage_daily x WHERE x.user_id=u.id AND x.date=date('now','localtime')) AS calls_today
		FROM users u WHERE u.role<>'admin' ORDER BY u.id`)
	return map[string]any{
		"items":      rows,
		"total":      len(rows),
		"quota_note": "首版按平台配额只读展示；用户个人配额编辑在 v4.8.1 开放。",
	}
}

// AdminSourceRuns 返回同步任务流水。
func (d *DB) AdminSourceRuns(limit int) []map[string]any {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return d.adminRows(`SELECT id,type,status,progress,total,message,result_json,created_by,created_at,started_at,finished_at
		FROM admin_jobs ORDER BY id DESC LIMIT ?`, limit)
}

// SourceCounts 返回财经数据来源分类统计；AI/通知属于服务通道，不计入。
func (d *DB) SourceCounts() map[string]any {
	rows := d.adminRows(`SELECT category,COUNT(1) AS total,SUM(CASE WHEN published=1 THEN 1 ELSE 0 END) AS published,
		SUM(CASE WHEN user_selectable=1 AND published=1 THEN 1 ELSE 0 END) AS selectable
		FROM data_sources WHERE category IN ('market','news','search') GROUP BY category ORDER BY category`)
	return map[string]any{"categories": rows,
		"total":     d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE category IN ('market','news','search')`),
		"published": d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE published=1 AND category IN ('market','news','search')`)}
}

// ServiceSourceCounts 返回 AI 模型与通知渠道服务统计，不作为财经数据来源计数。
func (d *DB) ServiceSourceCounts() map[string]any {
	rows := d.adminRows(`SELECT category,COUNT(1) AS total,SUM(CASE WHEN published=1 THEN 1 ELSE 0 END) AS published
		FROM data_sources WHERE category IN ('llm','notify') GROUP BY category ORDER BY category`)
	return map[string]any{"categories": rows,
		"total":     d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE category IN ('llm','notify')`),
		"published": d.adminCount(`SELECT COUNT(1) FROM data_sources WHERE published=1 AND category IN ('llm','notify')`)}
}

func nowText() string { return time.Now().Format("2006-01-02 15:04:05") }

func nullableText(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return strings.TrimSpace(v)
}
