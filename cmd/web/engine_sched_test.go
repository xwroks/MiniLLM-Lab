package main

import "testing"

// 后台定时调度使用非阻塞抢占，槽位满时应立即返回 false，而不是创建等待中的 goroutine。
func TestTryAcquireHeavyPlanSlotIsNonBlocking(t *testing.T) {
	old := heavyPlanSlots
	heavyPlanSlots = make(chan struct{}, 1)
	t.Cleanup(func() { heavyPlanSlots = old })

	if !tryAcquireHeavyPlanSlot() {
		t.Fatal("空槽位应可立即获取")
	}
	if tryAcquireHeavyPlanSlot() {
		t.Fatal("槽位已满时不应重复获取或阻塞")
	}
	releaseHeavyPlanSlot()
	if !tryAcquireHeavyPlanSlot() {
		t.Fatal("释放后应可再次获取")
	}
	releaseHeavyPlanSlot()
}
