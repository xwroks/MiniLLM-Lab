package main

import (
	"fmt"
	"log"
	"strings"

	"aiguling/pkg/config"
)

const stableSwitchCancelBuyReason = "切换至稳重模式，自动撤销未成交买单"

// switchingToStable 判断本次风险模式变更是否进入稳重模式。
func switchingToStable(oldRisk, newRisk string) bool {
	return config.NormalizeRiskLevel(newRisk) == config.RiskModeConservative &&
		config.NormalizeRiskLevel(oldRisk) != config.RiskModeConservative
}

// cancelAllPendingOrders 撤销指定用户全部未成交订单（买单与卖单，含条件单与部分成交剩余）。
// 冻结交易/管理员强制干预时调用；并发下已被成交/撤销的订单跳过，不视为失败。
func (a *app) cancelAllPendingOrders(uid int64, reason string) (int, []string) {
	if a == nil || a.db == nil || a.orders == nil {
		return 0, nil
	}
	pending, err := a.db.User(uid).PendingOrders()
	if err != nil {
		msg := fmt.Sprintf("读取未成交订单失败: %v", err)
		log.Printf("[管理干预] 用户%d %s", uid, msg)
		return 0, []string{msg}
	}
	canceled := 0
	var errs []string
	for _, o := range pending {
		if err := a.orders.Cancel(uid, o.ID, reason); err != nil {
			msg := err.Error()
			if strings.Contains(msg, "不可撤") {
				continue
			}
			errs = append(errs, fmt.Sprintf("订单#%d: %v", o.ID, err))
			continue
		}
		canceled++
	}
	if len(errs) > 0 {
		log.Printf("[管理干预] 用户%d 撤销未成交订单部分失败: %s", uid, strings.Join(errs, "; "))
	}
	return canceled, errs
}

// cancelPendingBuyOrders 撤销指定用户所有未成交买单（含条件单与部分成交剩余）。
// 切换至稳重模式时调用：此前较激进模式下挂出的开仓/加仓买单不再等待成交；
// 卖单与已有持仓不处理。并发下已被成交/撤销的订单跳过，不视为失败。
func (a *app) cancelPendingBuyOrders(uid int64) (int, []string) {
	if a == nil || a.db == nil || a.orders == nil {
		return 0, nil
	}
	pending, err := a.db.User(uid).PendingOrders()
	if err != nil {
		msg := fmt.Sprintf("读取未成交订单失败: %v", err)
		log.Printf("[风险模式] 用户%d %s", uid, msg)
		return 0, []string{msg}
	}
	canceled := 0
	var errs []string
	for _, o := range pending {
		if o.Side != "buy" {
			continue
		}
		if err := a.orders.Cancel(uid, o.ID, stableSwitchCancelBuyReason); err != nil {
			msg := err.Error()
			if strings.Contains(msg, "不可撤") {
				continue
			}
			errs = append(errs, fmt.Sprintf("订单#%d: %v", o.ID, err))
			continue
		}
		canceled++
	}
	if len(errs) > 0 {
		log.Printf("[风险模式] 用户%d 撤销未成交买单部分失败: %s", uid, strings.Join(errs, "; "))
	}
	return canceled, errs
}
