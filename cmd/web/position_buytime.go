package main

import "aiguling/pkg/model"

// withPositionBuyTimes 返回账户副本，并为每个当前持仓补上本持仓周期的首笔买入成交时间。
// 不修改共享账户对象，避免并发读写；仅影响接口响应展示。
func (a *app) withPositionBuyTimes(uid int64, acct *model.Account) *model.Account {
	if acct == nil {
		return nil
	}
	cp := *acct
	cp.Positions = append([]model.Position(nil), acct.Positions...)
	if a.db != nil && len(cp.Positions) > 0 {
		us := a.db.User(uid)
		for i := range cp.Positions {
			if t := us.PositionBuyTime(cp.Positions[i].Code, cp.Positions[i].Shares); t != "" {
				cp.Positions[i].BuyTime = t
			}
		}
	}
	return &cp
}
