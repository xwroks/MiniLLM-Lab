package source

import (
	"aiguling/pkg/model"
)

// Source 行情数据源接口
type Source interface {
	Name() string
	// FetchQuotes 批量获取实时行情
	FetchQuotes(codes []string) (map[string]model.Stock, error)
	// FetchBars 获取日K线
	FetchBars(code string, count int) ([]model.Bar, error)
}
