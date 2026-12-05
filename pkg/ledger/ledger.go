package ledger

import (
	"aiguling/pkg/model"
	"encoding/json"
	"os"
	"sync"
	"time"
)

// Ledger 账本：记录每日资产与成交
type Ledger struct {
	mu   sync.Mutex
	path string
	Days []model.LedgerDay `json:"days"`
}

// New 加载或创建账本
func New(path string) *Ledger {
	l := &Ledger{path: path, Days: []model.LedgerDay{}}
	data, err := os.ReadFile(path)
	if err == nil {
		json.Unmarshal(data, l)
	}
	return l
}

// RecordDay 记录一天的资产快照
func (l *Ledger) RecordDay(acct *model.Account, trades []model.Trade) {
	l.mu.Lock()
	defer l.mu.Unlock()
	today := time.Now().Format("2006-01-02")
	dayProfit := 0.0
	if len(l.Days) > 0 {
		dayProfit = acct.TotalAssets() - l.Days[len(l.Days)-1].TotalAssets
	}
	day := model.LedgerDay{
		Date:        today,
		TotalAssets: acct.TotalAssets(),
		Cash:        acct.Cash,
		Positions:   acct.PositionCount(),
		DayProfit:   dayProfit,
		Trades:      trades,
	}
	// 同一天覆盖
	if len(l.Days) > 0 && l.Days[len(l.Days)-1].Date == today {
		l.Days[len(l.Days)-1] = day
	} else {
		l.Days = append(l.Days, day)
	}
	l.save()
}

// Save 持久化
func (l *Ledger) save() {
	data, _ := json.MarshalIndent(l, "", "  ")
	tmp := l.path + ".tmp"
	os.WriteFile(tmp, data, 0644)
	os.Rename(tmp, l.path)
}

// Recent 返回最近 n 天记录
func (l *Ledger) Recent(n int) []model.LedgerDay {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.Days) <= n {
		return l.Days
	}
	return l.Days[len(l.Days)-n:]
}
