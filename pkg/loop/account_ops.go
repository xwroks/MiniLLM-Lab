package loop

import (
	"fmt"
	"time"

	"aiguling/pkg/model"
)

// UpdateAccount 在同一把引擎账户锁内修改并保存账户。
// 资金操作与自动决策/下单共用 l.mu，避免 HTTP 请求直接改实时账户造成并发覆盖。
func (l *Loop) UpdateAccount(fn func(acct *model.Account) error) (*model.Account, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	before := cloneAccount(l.acct)
	if err := fn(l.acct); err != nil {
		l.acct = before
		return nil, err
	}
	l.acct.UpdatedAt = time.Now()
	if err := l.store.SaveAccount(l.acct); err != nil {
		l.acct = before
		return nil, err
	}
	return cloneAccount(l.acct), nil
}

// Deposit 按游戏规则注资：单次下限与累计投入上限在账户锁内校验。
func (l *Loop) Deposit(amount, minDeposit, maxCapital float64) (*model.Account, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("金额必须大于0")
	}
	if amount < minDeposit {
		return nil, fmt.Errorf("单次注资不得低于%.0f元", minDeposit)
	}
	return l.UpdateAccount(func(acct *model.Account) error {
		if acct.InvestedCapital+amount > maxCapital {
			return fmt.Errorf("累计注资超过上限%.0f元（已注资%.0f元）", maxCapital, acct.InvestedCapital)
		}
		acct.Cash += amount
		acct.InvestedCapital += amount
		acct.InitialCapital += amount
		return nil
	})
}

// Withdraw 提现：可用现金需扣除未完成买单的冻结资金。
func (l *Loop) Withdraw(amount float64) (*model.Account, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("金额必须大于0")
	}
	return l.UpdateAccount(func(acct *model.Account) error {
		available := acct.Cash - l.pendingBuyFrozen()
		if available < 0 {
			available = 0
		}
		if amount > available {
			return fmt.Errorf("现金不足（含在途冻结），可提现 %.2f 元", available)
		}
		acct.Cash -= amount
		if acct.InvestedCapital >= amount {
			acct.InvestedCapital -= amount
		} else {
			acct.InvestedCapital = 0
		}
		return nil
	})
}

// pendingBuyFrozen 统计当前用户未完成买单冻结的现金；需在 l.mu 内调用。
func (l *Loop) pendingBuyFrozen() float64 {
	reader, ok := l.store.(interface {
		PendingOrders() ([]model.Order, error)
	})
	if !ok {
		return 0
	}
	orders, err := reader.PendingOrders()
	if err != nil {
		return 0
	}
	var frozen float64
	for _, o := range orders {
		if o.Side == "buy" && o.FrozenCash > 0 {
			frozen += o.FrozenCash
		}
	}
	return frozen
}
