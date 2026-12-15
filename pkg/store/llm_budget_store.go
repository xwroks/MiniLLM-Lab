package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// SQLite 共享预算账本：在 llm_daily_spend 之外记录未完成的预留，
// 通过 BEGIN IMMEDIATE 事务串行化同一数据库上的预留/结算，跨 Budget 实例生效。
const (
	llmBudgetOpTimeout       = 10 * time.Second
	llmBudgetTxAttempts      = 5
	llmBudgetCleanupAfter    = 24 * time.Hour
	llmDefaultReservationTTL = 15 * time.Minute
)

const llmBudgetReservationsSchema = `
CREATE TABLE IF NOT EXISTS llm_daily_spend (
	scope TEXT NOT NULL,
	day TEXT NOT NULL,
	spent_usd REAL NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (scope, day)
);
CREATE TABLE IF NOT EXISTS llm_budget_reservations (
	id TEXT PRIMARY KEY,
	scope TEXT NOT NULL,
	day TEXT NOT NULL,
	amount_usd REAL NOT NULL,
	created_at INTEGER NOT NULL,
	expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_llm_budget_reservations_scope_expires
	ON llm_budget_reservations(scope, expires_at);
`

var (
	llmBudgetSchemaMu    sync.Mutex
	llmBudgetSchemaReady = map[*DB]bool{}
)

func (d *DB) ensureLLMBudgetSchema() error {
	llmBudgetSchemaMu.Lock()
	defer llmBudgetSchemaMu.Unlock()
	if llmBudgetSchemaReady[d] {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), llmBudgetOpTimeout)
	defer cancel()
	if _, err := d.db.ExecContext(ctx, llmBudgetReservationsSchema); err != nil {
		return fmt.Errorf("初始化 LLM 预算预留表: %w", err)
	}
	llmBudgetSchemaReady[d] = true
	return nil
}

func llmBudgetCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), llmBudgetOpTimeout)
}

func normalizeBudgetDayTime(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now()
	}
	return t
}

func sanitizeBudgetAmount(v float64) float64 {
	if v < 0 || math.IsNaN(v) {
		return 0
	}
	if math.IsInf(v, 1) {
		return 0
	}
	return v
}

func llmBudgetBusyErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "sqlite_busy") || strings.Contains(s, "database is locked") ||
		strings.Contains(s, "database table is locked") || strings.Contains(s, "sqlite_locked")
}

func newLLMReservationID() (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// withLLMBudgetTx 在独立连接上执行 BEGIN IMMEDIATE 事务，并在锁冲突时有限重试。
// 先获取写锁再读取预算状态，避免 DEFERRED 事务升级写锁时出现快照冲突。
func (d *DB) withLLMBudgetTx(ctx context.Context, fn func(conn *sql.Conn) error) error {
	var lastErr error
	for attempt := 0; attempt < llmBudgetTxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := d.runLLMBudgetTx(ctx, fn)
		if err == nil {
			return nil
		}
		lastErr = err
		if !llmBudgetBusyErr(err) || attempt == llmBudgetTxAttempts-1 {
			return err
		}
		select {
		case <-ctx.Done():
			return lastErr
		case <-time.After(time.Duration(attempt+1) * 20 * time.Millisecond):
		}
	}
	return lastErr
}

func (d *DB) runLLMBudgetTx(ctx context.Context, fn func(conn *sql.Conn) error) error {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			rbCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			_, _ = conn.ExecContext(rbCtx, "ROLLBACK")
			cancel()
		}
	}()
	if err := fn(conn); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

func queryLLMBudgetState(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, scope, day string, nowNS int64) (spent, reserved float64, err error) {
	err = q.QueryRowContext(ctx, `
		SELECT
			COALESCE((SELECT spent_usd FROM llm_daily_spend WHERE scope=? AND day=?), 0),
			COALESCE((SELECT SUM(amount_usd) FROM llm_budget_reservations
				WHERE scope=? AND expires_at > ?), 0)`,
		scope, day, scope, nowNS).Scan(&spent, &reserved)
	return spent, reserved, err
}

// BudgetState 返回共享账本中某 scope/day 的已结算消费与全部未过期预留。
// 已过期但仍未清理的预留不计入占用；它保留至结算或清理，避免误伤正常回写。
func (d *DB) BudgetState(scope, day string, now time.Time) (float64, float64, error) {
	if err := d.ensureLLMBudgetSchema(); err != nil {
		return 0, 0, err
	}
	now = normalizeBudgetDayTime(now)
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	return queryLLMBudgetState(ctx, d.db, scope, day, now.UnixNano())
}

// ReserveLLM 尝试为一次调用原子预留额度。
// 返回空 id 且 err=nil 表示额度不足（spent/reserved 为当时观测值）；err 非空表示存储错误。
func (d *DB) ReserveLLM(scope, day string, limitUSD, amountUSD float64, now, expiresAt time.Time) (string, float64, float64, error) {
	if strings.TrimSpace(scope) == "" {
		return "", 0, 0, fmt.Errorf("LLM 预算 scope 不能为空")
	}
	if math.IsInf(amountUSD, 1) {
		return "", 0, 0, fmt.Errorf("LLM 预算预留金额无效")
	}
	amountUSD = sanitizeBudgetAmount(amountUSD)
	now = normalizeBudgetDayTime(now)
	if expiresAt.IsZero() {
		expiresAt = now.Add(llmDefaultReservationTTL)
	}
	if err := d.ensureLLMBudgetSchema(); err != nil {
		return "", 0, 0, err
	}
	ctx, cancel := llmBudgetCtx()
	defer cancel()

	var id string
	var spent, reserved float64
	err := d.withLLMBudgetTx(ctx, func(conn *sql.Conn) error {
		nowNS := now.UnixNano()
		// 清理远早于当前时间、且已不太可能在回写的过期预留，避免表无限增长。
		_, _ = conn.ExecContext(ctx,
			`DELETE FROM llm_budget_reservations WHERE scope=? AND expires_at <= ?`,
			scope, now.Add(-llmBudgetCleanupAfter).UnixNano())

		var qerr error
		spent, reserved, qerr = queryLLMBudgetState(ctx, conn, scope, day, nowNS)
		if qerr != nil {
			return qerr
		}
		if limitUSD > 0 && !math.IsInf(limitUSD, 1) {
			if spent >= limitUSD {
				id = ""
				return nil
			}
			if spent+reserved+amountUSD > limitUSD+1e-9 {
				id = ""
				return nil
			}
		}
		var ierr error
		for attempt := 0; attempt < 3; attempt++ {
			id, ierr = newLLMReservationID()
			if ierr != nil {
				return ierr
			}
			_, ierr = conn.ExecContext(ctx,
				`INSERT INTO llm_budget_reservations(id, scope, day, amount_usd, created_at, expires_at)
				 VALUES(?,?,?,?,?,?)`,
				id, scope, day, amountUSD, now.UnixNano(), expiresAt.UnixNano())
			if ierr == nil {
				return nil
			}
			low := strings.ToLower(ierr.Error())
			if !strings.Contains(low, "unique") && !strings.Contains(low, "primary key") {
				return ierr
			}
		}
		return ierr
	})
	if err != nil {
		return "", spent, reserved, err
	}
	if id == "" {
		return "", spent, reserved, nil
	}
	return id, spent, reserved, nil
}

// SettleLLM 原子地消费一条预留并按真实费用累加到指定 day 的已结算消费。
// 预留不存在（已结算/已释放/已清理）时幂等返回 nil，不重复记账。
func (d *DB) SettleLLM(scope, day, id string, actualUSD float64, now time.Time) error {
	actualUSD = sanitizeBudgetAmount(actualUSD)
	now = normalizeBudgetDayTime(now)
	if err := d.ensureLLMBudgetSchema(); err != nil {
		return err
	}
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	return d.withLLMBudgetTx(ctx, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(ctx,
			`DELETE FROM llm_budget_reservations WHERE id=? AND scope=?`, id, scope)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 || actualUSD <= 0 {
			return nil
		}
		_, err = conn.ExecContext(ctx, `
			INSERT INTO llm_daily_spend(scope, day, spent_usd, updated_at)
			VALUES(?,?,?,?)
			ON CONFLICT(scope, day) DO UPDATE SET
				spent_usd=spent_usd+excluded.spent_usd,
				updated_at=excluded.updated_at`,
			scope, day, actualUSD, now.Format(time.RFC3339))
		return err
	})
}

// ReleaseLLM 释放一条预留；不存在时幂等返回 nil。
func (d *DB) ReleaseLLM(scope, id string) error {
	if err := d.ensureLLMBudgetSchema(); err != nil {
		return err
	}
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	_, err := d.db.ExecContext(ctx,
		`DELETE FROM llm_budget_reservations WHERE id=? AND scope=?`, id, scope)
	return err
}

// AddLLMSpend 原子累加已结算消费（供直接 Spend 路径与兼容调用）。
func (d *DB) AddLLMSpend(scope, day string, usd float64, now time.Time) error {
	usd = sanitizeBudgetAmount(usd)
	if usd <= 0 {
		return nil
	}
	now = normalizeBudgetDayTime(now)
	if err := d.ensureLLMBudgetSchema(); err != nil {
		return err
	}
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO llm_daily_spend(scope, day, spent_usd, updated_at)
		VALUES(?,?,?,?)
		ON CONFLICT(scope, day) DO UPDATE SET
			spent_usd=spent_usd+excluded.spent_usd,
			updated_at=excluded.updated_at`,
		scope, day, usd, now.Format(time.RFC3339))
	return err
}
