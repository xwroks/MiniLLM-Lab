package replay

import (
	"aiguling/pkg/model"
	"encoding/json"
	"os"
)

// Replay 交易回放
type Replay struct {
	path string
}

func New(path string) *Replay { return &Replay{path: path} }

// Save 保存回放数据
func (r *Replay) Save(days []model.LedgerDay) error {
	data, err := json.MarshalIndent(days, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.path, data, 0644)
}

// Load 加载回放数据
func (r *Replay) Load() ([]model.LedgerDay, error) {
	data, err := os.ReadFile(r.path)
	if err != nil {
		return nil, err
	}
	var days []model.LedgerDay
	if err := json.Unmarshal(data, &days); err != nil {
		return nil, err
	}
	return days, nil
}
