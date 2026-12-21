package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	llmBudgetOpTimeout       = 10 * time.Second
	llmBudgetTxAttempts      = 5
	llmBudgetCleanupAfter    = 24 * time.Hour
	llmDefaultReservationTTL = 15 * time.Minute
)

type llmReservation struct {
	ID        string  `json:"id"`
	AmountUSD float64 `json:"amount_usd"`
	CreatedAt int64   `json:"created_at"`
	ExpiresAt int64   `json:"expires_at"`
}

type llmBudgetRow struct {
	Scope        string
	Day          string
	SpentUSD     float64
	Reservations []llmReservation
	UpdatedAt    string
}

func (d *DB) ensureLLMBudgetSchema() error { return nil }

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

// withLLMBudgetTx 在独立连接上执行写事务，并在锁冲突时有限重试。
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
	if d.isMySQL {
		var got sql.NullInt64
		if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK('aiguling_llm_budget', 5)").Scan(&got); err != nil {
			return err
		}
		if !got.Valid || got.Int64 != 1 {
			return fmt.Errorf("database is locked: llm budget lock timeout")
		}
		defer func() {
			rctx, cancel := context.WithTimeout(context.Background(), time.Second)
			_, _ = conn.ExecContext(rctx, "SELECT RELEASE_LOCK('aiguling_llm_budget')")
			cancel()
		}()
		if _, err := conn.ExecContext(ctx, "START TRANSACTION"); err != nil {
			return err
		}
	} else {
		if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
			return err
		}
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

func loadLLMBudgetRow(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, scope, day string) (llmBudgetRow, bool, error) {
	row := llmBudgetRow{Scope: scope, Day: day, Reservations: []llmReservation{}}
	var raw sql.NullString
	err := q.QueryRowContext(ctx, `SELECT data_json,updated_at FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND bucket_date=? AND ref_key=? AND item_key=''`, day, scope).Scan(&raw, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return row, false, nil
	}
	if err != nil {
		return row, false, err
	}
	if raw.Valid && strings.TrimSpace(raw.String) != "" {
		var doc struct {
			SpentUSD     float64          `json:"spent_usd"`
			Reservations []llmReservation `json:"reservations"`
		}
		_ = json.Unmarshal([]byte(raw.String), &doc)
		row.SpentUSD = doc.SpentUSD
		row.Reservations = doc.Reservations
	}
	if row.Reservations == nil {
		row.Reservations = []llmReservation{}
	}
	return row, true, nil
}

func saveLLMBudgetRow(ctx context.Context, conn *sql.Conn, row llmBudgetRow, now time.Time) error {
	if row.Reservations == nil {
		row.Reservations = []llmReservation{}
	}
	var b []byte
	b, _ = json.Marshal(struct {
		SpentUSD     float64          `json:"spent_usd"`
		Reservations []llmReservation `json:"reservations"`
	}{row.SpentUSD, row.Reservations})
	_, err := conn.ExecContext(ctx, `INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('llm_budget',0,?,?,'',?,?,?)
		ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
		row.Day, row.Scope, string(b), now.Format(time.RFC3339), now.Format(time.RFC3339))
	return err
}

func loadLLMBudgetRows(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, scope string) ([]llmBudgetRow, error) {
	rows, err := q.QueryContext(ctx, `SELECT ref_key,bucket_date,data_json,updated_at FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND ref_key=? AND item_key='' ORDER BY bucket_date`, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []llmBudgetRow{}
	for rows.Next() {
		var r llmBudgetRow
		var raw sql.NullString
		if err := rows.Scan(&r.Scope, &r.Day, &raw, &r.UpdatedAt); err != nil {
			return nil, err
		}
		if raw.Valid && strings.TrimSpace(raw.String) != "" {
			var doc struct {
				SpentUSD     float64          `json:"spent_usd"`
				Reservations []llmReservation `json:"reservations"`
			}
			_ = json.Unmarshal([]byte(raw.String), &doc)
			r.SpentUSD = doc.SpentUSD
			r.Reservations = doc.Reservations
		}
		if r.Reservations == nil {
			r.Reservations = []llmReservation{}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func reservedFromBudgetRows(rows []llmBudgetRow, nowNS int64) float64 {
	reserved := 0.0
	for _, row := range rows {
		for _, r := range row.Reservations {
			if r.ExpiresAt > nowNS {
				reserved += r.AmountUSD
			}
		}
	}
	return reserved
}

// BudgetState 返回共享账本中某 scope/day 的已结算消费与全部未过期预留。
// 预留按 scope 跨日共用容量：前一日未过期/跨日的在途预留继续占用次日额度。
func (d *DB) BudgetState(scope, day string, now time.Time) (float64, float64, error) {
	now = normalizeBudgetDayTime(now)
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	rows, err := loadLLMBudgetRows(ctx, d.db, scope)
	if err != nil {
		return 0, 0, err
	}
	spent := 0.0
	for _, r := range rows {
		if r.Day == day {
			spent = r.SpentUSD
			break
		}
	}
	return spent, reservedFromBudgetRows(rows, now.UnixNano()), nil
}

// ReserveLLM 尝试为一次调用原子预留额度（额度按 scope 跨日统一计算）。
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
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	var id string
	var spent, reserved float64
	err := d.withLLMBudgetTx(ctx, func(conn *sql.Conn) error {
		nowNS := now.UnixNano()
		rows, err := loadLLMBudgetRows(ctx, conn, scope)
		if err != nil {
			return err
		}
		cleanCut := now.Add(-llmBudgetCleanupAfter).UnixNano()
		dirty := make([]bool, len(rows))
		target := -1
		for i := range rows {
			if rows[i].Day == day {
				target = i
			}
			kept := make([]llmReservation, 0, len(rows[i].Reservations)+1)
			for _, r := range rows[i].Reservations {
				if r.ExpiresAt <= cleanCut {
					dirty[i] = true
					continue
				}
				kept = append(kept, r)
			}
			rows[i].Reservations = kept
		}
		if target < 0 {
			rows = append(rows, llmBudgetRow{Scope: scope, Day: day, Reservations: []llmReservation{}})
			dirty = append(dirty, false)
			target = len(rows) - 1
		}
		spent = rows[target].SpentUSD
		reserved = reservedFromBudgetRows(rows, nowNS)
		if limitUSD > 0 && !math.IsInf(limitUSD, 1) {
			if spent >= limitUSD || spent+reserved+amountUSD > limitUSD+1e-9 {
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
			dup := false
			for _, row := range rows {
				for _, r := range row.Reservations {
					if r.ID == id {
						dup = true
						break
					}
				}
			}
			if !dup {
				break
			}
		}
		if ierr != nil {
			return ierr
		}
		rows[target].Reservations = append(rows[target].Reservations, llmReservation{ID: id, AmountUSD: amountUSD, CreatedAt: nowNS, ExpiresAt: expiresAt.UnixNano()})
		dirty[target] = true
		for i := range rows {
			if !dirty[i] {
				continue
			}
			if err := saveLLMBudgetRow(ctx, conn, rows[i], now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return "", spent, reserved, err
	}
	return id, spent, reserved, nil
}

// SettleLLM 原子地消费一条预留：预留可来自同一 scope 的任意日期行，
// 真实费用累加到结算当日（day），实现“结算记入结算当日”的跨日口径。
func (d *DB) SettleLLM(scope, day, id string, actualUSD float64, now time.Time) error {
	actualUSD = sanitizeBudgetAmount(actualUSD)
	now = normalizeBudgetDayTime(now)
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	return d.withLLMBudgetTx(ctx, func(conn *sql.Conn) error {
		rows, err := loadLLMBudgetRows(ctx, conn, scope)
		if err != nil {
			return err
		}
		dirty := make([]bool, len(rows))
		found := false
		for i := range rows {
			kept := make([]llmReservation, 0, len(rows[i].Reservations))
			for _, r := range rows[i].Reservations {
				if r.ID == id {
					found = true
					dirty[i] = true
					continue
				}
				kept = append(kept, r)
			}
			rows[i].Reservations = kept
		}
		if !found {
			return nil
		}
		target := -1
		for i := range rows {
			if rows[i].Day == day {
				target = i
				break
			}
		}
		if target < 0 {
			rows = append(rows, llmBudgetRow{Scope: scope, Day: day, Reservations: []llmReservation{}})
			dirty = append(dirty, false)
			target = len(rows) - 1
		}
		if actualUSD > 0 {
			rows[target].SpentUSD += actualUSD
			dirty[target] = true
		}
		for i := range rows {
			if !dirty[i] {
				continue
			}
			if err := saveLLMBudgetRow(ctx, conn, rows[i], now); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReleaseLLM 释放一条预留；不存在时幂等返回 nil。
func (d *DB) ReleaseLLM(scope, id string) error {
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	return d.withLLMBudgetTx(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx, `SELECT ref_key,bucket_date FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND ref_key=? AND item_key=''`, scope)
		if err != nil {
			return err
		}
		var days []string
		for rows.Next() {
			var s, day string
			if rows.Scan(&s, &day) == nil {
				days = append(days, day)
			}
		}
		_ = rows.Close()
		now := time.Now()
		for _, day := range days {
			row, ok, err := loadLLMBudgetRow(ctx, conn, scope, day)
			if err != nil || !ok {
				continue
			}
			changed := false
			kept := make([]llmReservation, 0, len(row.Reservations))
			for _, r := range row.Reservations {
				if r.ID == id {
					changed = true
					continue
				}
				kept = append(kept, r)
			}
			if !changed {
				continue
			}
			row.Reservations = kept
			if err := saveLLMBudgetRow(ctx, conn, row, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// AddLLMSpend 原子累加已结算消费（供直接 Spend 路径与兼容调用）。
func (d *DB) AddLLMSpend(scope, day string, usd float64, now time.Time) error {
	usd = sanitizeBudgetAmount(usd)
	if usd <= 0 {
		return nil
	}
	now = normalizeBudgetDayTime(now)
	ctx, cancel := llmBudgetCtx()
	defer cancel()
	return d.withLLMBudgetTx(ctx, func(conn *sql.Conn) error {
		row, _, err := loadLLMBudgetRow(ctx, conn, scope, day)
		if err != nil {
			return err
		}
		row.SpentUSD += usd
		return saveLLMBudgetRow(ctx, conn, row, now)
	})
}