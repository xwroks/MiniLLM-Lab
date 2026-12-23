package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"aiguling/pkg/marketboard"
	"aiguling/pkg/source"
	"aiguling/pkg/store"
	"aiguling/pkg/verify"
)

// minSnapshotStocks 是一次快照的最低条数门槛，低于此值视为半成品，不落库。
const minSnapshotStocks = 1000

// captureMarketSnapshot 把当日全市场收盘快照落到 SQLite，供自建历史与对账使用。
func (a *app) captureMarketSnapshot(ctx context.Context) {
	today := time.Now().Format("2006-01-02")
	if !a.db.IsTradingDay(today) {
		log.Printf("[快照] %s 非交易日，跳过", today)
		return
	}
	snap, err := a.market.Snapshot(ctx)
	if err != nil {
		log.Printf("[快照] 获取全市场快照失败: %v", err)
		return
	}
	if len(snap.Stocks) < minSnapshotStocks {
		log.Printf("[快照] 条数不足（%d < %d），本次不落库", len(snap.Stocks), minSnapshotStocks)
		return
	}

	rows := make([]store.MarketSnapshotRow, 0, len(snap.Stocks))
	for _, s := range snap.Stocks {
		if s.Code == "" || s.Price <= 0 {
			continue
		}
		rows = append(rows, store.MarketSnapshotRow{
			Code:      s.Code,
			Name:      s.Name,
			Close:     s.Price,
			PrevClose: s.PrevClose,
			Pct:       s.Pct,
			Amount:    s.Amount,
			TotalCap:  s.TotalCap,
			FloatCap:  s.FloatCap,
			Turnover:  s.Turnover,
			PE:        s.PE,
			Industry:  s.Industry,
		})
	}

	date := snap.AsOf.Format("2006-01-02")
	if snap.AsOf.IsZero() {
		date = time.Now().Format("2006-01-02")
	}
	n, err := a.db.SaveMarketSnapshot(date, rows)
	if err != nil {
		log.Printf("[快照] %s 落库失败: %v", date, err)
		return
	}
	log.Printf("[快照] %s 已落库 %d 条（来源 %s）", date, n, snap.Source)
	if err := a.db.SaveMarketDailyFromSnapshot(date, rows); err != nil {
		log.Printf("[快照] %s 写入市场日统计失败: %v", date, err)
	}
	if a.shadow != nil {
		if date != time.Now().Format("2006-01-02") {
			log.Printf("[影子] 快照日期 %s 非今日，跳过收盘重估", date)
		} else {
			prices := make(map[string]float64, len(rows))
			for _, r := range rows {
				if r.Code != "" && r.Close > 0 {
					prices[r.Code] = r.Close
				}
			}
			if err := a.shadow.CloseValuation(date, prices); err != nil {
				log.Printf("[影子] %s 收盘重估失败: %v", date, err)
			} else {
				log.Printf("[影子] %s 收盘重估完成（%d 只收盘价）", date, len(prices))
			}
		}
	}
	for _, kind := range []string{"industry", "concept"} {
		sectors := marketboard.BuildSectors(snap.Stocks, kind)
		sectorRows := make([]store.MarketSectorRow, 0, len(sectors))
		for _, s := range sectors {
			sectorRows = append(sectorRows, store.MarketSectorRow{
				Kind: s.Kind, Name: s.Name, Pct: s.Pct, Amount: s.Amount, MainInflow: s.MainInflow,
				Up: s.Up, Down: s.Down, Count: s.Count,
				Leader: s.Leader, LeaderCode: s.LeaderCode, LeaderPct: s.LeaderPct,
				SecondLeader: s.SecondLeader, SecondCode: s.SecondCode,
			})
		}
		if err := a.db.SaveMarketSectorDaily(date, kind, sectorRows); err != nil {
			log.Printf("[快照] %s 写入%s板块读模型失败: %v", date, kind, err)
		}
	}

	// 只保留最近两年热数据：先压缩归档到 data/archive，校验落盘后才从热表删除。
	cutoff := time.Now().AddDate(-2, 0, 0).Format("2006-01-02")
	archiveDir := strings.TrimSpace(os.Getenv("AIGULING_ARCHIVE_DIR"))
	if archived, err := a.db.ArchiveMarketSnapshotsBefore(cutoff, archiveDir); err != nil {
		log.Printf("[快照] 归档历史失败（热数据未删除）: %v", err)
		if a.db != nil {
			a.db.AddAlertReport("warn", "storage", "市场快照冷归档失败", fmt.Sprintf("cutoff=%s：%v；热数据已保留等待下次重试", cutoff, err))
		}
	} else if archived.Rows > 0 {
		log.Printf("[快照] 已归档 %s 之前的 %d 条历史到 %s（%.1f KB，sha256=%s）",
			cutoff, archived.Rows, archived.FilePath, float64(archived.Bytes)/1024, archived.SHA256[:12])
	}
}

// reconcileSnapshot 用独立第二源对账本地收盘快照，差异写入 source_audit。
// 配了 Tushare token 走 Tushare；没配则用腾讯行情跨源复核，保证链路不空转。
func (a *app) reconcileSnapshot(ctx context.Context) {
	date := time.Now().Format("2006-01-02")
	rows, err := a.db.MarketSnapshot(date)
	if err != nil || len(rows) == 0 {
		log.Printf("[对账] %s 无本地快照，跳过", date)
		return
	}
	if a.tushare == nil || !a.tushare.Enabled() {
		a.crossCheckSnapshot(ctx, date, rows)
		return
	}

	bars, err := a.tushare.Daily(ctx, date)
	if err != nil {
		log.Printf("[对账] Tushare 拉取失败: %v", err)
		return
	}
	if len(bars) == 0 {
		log.Printf("[对账] Tushare %s 数据尚未生成，跳过", date)
		return
	}

	ours := make([]verify.MarketRow, 0, len(rows))
	for _, r := range rows {
		ours = append(ours, verify.MarketRow{Code: r.Code, Close: r.Close})
	}
	mismatches := verify.CompareField(ours, bars, 0.005, "close_tushare")
	a.saveMismatches(date, "Tushare", len(ours), matchedCount(ours, bars), mismatches)
}

// crossCheckSnapshot 无 Tushare token 时的免费兜底：用腾讯行情复核收盘价。
// 腾讯与快照主源（新浪/东财）互相独立，能发现停牌错价、复权错位这类问题。
func (a *app) crossCheckSnapshot(ctx context.Context, date string, rows []store.MarketSnapshotRow) {
	codes := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Close > 0 && r.Code != "" {
			codes = append(codes, r.Code)
		}
	}
	if len(codes) == 0 {
		return
	}
	quotes, err := source.NewTencent().FetchQuotes(codes)
	if err != nil {
		log.Printf("[对账] 腾讯复核拉取失败: %v", err)
		return
	}
	theirs := make(map[string]verify.DailyBar, len(quotes))
	for code, q := range quotes {
		if q.Price > 0 {
			theirs[code] = verify.DailyBar{Code: code, Close: q.Price}
		}
	}
	ours := make([]verify.MarketRow, 0, len(rows))
	for _, r := range rows {
		ours = append(ours, verify.MarketRow{Code: r.Code, Close: r.Close})
	}
	matched := matchedCount(ours, theirs)
	if matched < 100 {
		log.Printf("[对账] 腾讯有效匹配仅 %d 只，样本不足，跳过", matched)
		return
	}
	mismatches := verify.CompareField(ours, theirs, 0.005, "close_tencent")
	a.saveMismatches(date, "腾讯", len(ours), matched, mismatches)
}

// matchedCount 统计本地快照中能在第二源找到有效收盘价的只数。
func matchedCount(ours []verify.MarketRow, theirs map[string]verify.DailyBar) int {
	n := 0
	for _, row := range ours {
		if bar, ok := theirs[row.Code]; ok && bar.Close > 0 && row.Close > 0 {
			n++
		}
	}
	return n
}

func (a *app) saveMismatches(date, sourceName string, compared, matched int, mismatches []verify.Mismatch) {
	if len(mismatches) == 0 {
		log.Printf("[对账] %s 收盘价与 %s 一致（本地 %d 只，匹配 %d 只）", date, sourceName, compared, matched)
		return
	}
	audit := make([]store.SourceAuditRow, 0, len(mismatches))
	for _, m := range mismatches {
		audit = append(audit, store.SourceAuditRow{
			Date: date, Code: m.Code, Field: m.Field,
			Ours: m.Ours, Theirs: m.Theirs, Diff: m.Diff,
		})
	}
	n, err := a.db.SaveSourceAudit(audit)
	if err != nil {
		log.Printf("[对账] 差异落库失败: %v", err)
		return
	}
	log.Printf("[对账] %s 与 %s 偏差超 0.5%% 的有 %d 只（本地 %d / 匹配 %d），已记录 %d 条", date, sourceName, len(mismatches), compared, matched, n)
}

// snapshotOnStart 在启动时立刻跑一遍快照 + 对账，便于验证与演示（由环境变量开启）。
func (a *app) snapshotOnStart() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	a.captureMarketSnapshot(ctx)
	a.reconcileSnapshot(ctx)
}
