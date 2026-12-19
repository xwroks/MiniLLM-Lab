package marketboard

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/store"
)

type fakeSectorSource struct {
	sectors []Sector
	secErr  error
	listErr error
	secCall int
}

func (f *fakeSectorSource) List(context.Context, string, string, int, int, int) (Page, error) {
	return Page{}, f.listErr
}
func (f *fakeSectorSource) Indexes(context.Context) ([]IndexQuote, error) { return nil, nil }
func (f *fakeSectorSource) Sectors(context.Context, string) ([]Sector, error) {
	f.secCall++
	return f.sectors, f.secErr
}

func TestSectorsNonTradingDayUsesReadModel(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "sector_rm.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	today := time.Now().Format("2006-01-02")
	if err := db.SetCalendar(today, false, "test holiday"); err != nil {
		t.Fatalf("SetCalendar: %v", err)
	}
	if err := db.SaveMarketSectorDaily(today, "industry", []store.MarketSectorRow{
		{Name: "银行", Pct: 1.5, Leader: "平安银行", LeaderCode: "sz000001"},
	}); err != nil {
		t.Fatalf("seed read model: %v", err)
	}
	src := &fakeSectorSource{}
	svc := NewServiceWithSource(db, src)
	rows, stale, _, err := svc.Sectors(context.Background(), "industry")
	if err != nil || stale || len(rows) != 1 || rows[0].Name != "银行" {
		t.Fatalf("read model sectors: rows=%+v stale=%v err=%v", rows, stale, err)
	}
	if src.secCall != 0 {
		t.Fatalf("non-trading day should not call source, calls=%d", src.secCall)
	}
}

func TestSectorsTradingDayWritesReadModelAndFallsBack(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "sector_rm2.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	today := time.Now().Format("2006-01-02")
	_ = db.SetCalendar(today, true, "")
	src := &fakeSectorSource{sectors: []Sector{{Kind: "industry", Name: "半导体", Pct: 2.2, Leader: "中芯国际", LeaderCode: "sh688981"}}}
	svc := NewServiceWithSource(db, src)
	rows, _, _, err := svc.Sectors(context.Background(), "industry")
	if err != nil || len(rows) != 1 || src.secCall != 1 {
		t.Fatalf("trading sectors: rows=%+v calls=%d err=%v", rows, src.secCall, err)
	}
	date, saved, ok := db.MarketSectorDailyLatest("industry")
	if !ok || date != today || len(saved) != 1 || saved[0].Name != "半导体" {
		t.Fatalf("read model not saved: date=%s rows=%+v ok=%v", date, saved, ok)
	}
	// 外部源与内存快照都不可用时，回退到持久化读模型。
	bad := &fakeSectorSource{secErr: errors.New("source down"), listErr: errors.New("snapshot down")}
	svc2 := NewServiceWithSource(db, bad)
	rows2, stale, _, err := svc2.Sectors(context.Background(), "industry")
	if err != nil || !stale || len(rows2) != 1 || rows2[0].Name != "半导体" {
		t.Fatalf("fallback read model: rows=%+v stale=%v err=%v", rows2, stale, err)
	}
}
