package main

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// W1-04：挂单 Worker 续撮成交累计 DayTrades/DayAmount，只统计 ai_auto 且不跨日污染。
func TestOnOrderWorkerFillAccumulatesAutoStats(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "worker_fill.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := &app{db: db, autopilot: autopilot.New(db)}
	uid := int64(7)
	today := time.Now().In(chinaTZ).Format("2006-01-02")
	if err := db.SaveAutoRuntime(uid, &model.AutoRuntime{
		UserID: uid, Day: today, Status: "armed", DayTrades: 1, DayAmount: 100,
	}); err != nil {
		t.Fatal(err)
	}
	// ai_auto 续撮成交：计入。
	a.onOrderWorkerFill(model.Order{UserID: uid, Actor: "ai_auto"}, model.Trade{Amount: 500})
	rt, err := a.autopilot.Runtime(uid)
	if err != nil {
		t.Fatal(err)
	}
	if rt.DayTrades != 2 || rt.DayAmount != 600 {
		t.Fatalf("ai_auto 续撮成交应累计: trades=%d amount=%.2f", rt.DayTrades, rt.DayAmount)
	}
	// 人工订单与风控订单不计入“当日自动成交”额度。
	a.onOrderWorkerFill(model.Order{UserID: uid, Actor: "human"}, model.Trade{Amount: 999})
	a.onOrderWorkerFill(model.Order{UserID: uid, Actor: "risk_exit"}, model.Trade{Amount: 999})
	rt, _ = a.autopilot.Runtime(uid)
	if rt.DayTrades != 2 || rt.DayAmount != 600 {
		t.Fatalf("非 ai_auto 订单不应计入: trades=%d amount=%.2f", rt.DayTrades, rt.DayAmount)
	}
	// 隔日 runtime 不被旧订单续撮污染。
	if err := db.SaveAutoRuntime(uid, &model.AutoRuntime{
		UserID: uid, Day: "2000-01-01", Status: "armed", DayTrades: 0, DayAmount: 0,
	}); err != nil {
		t.Fatal(err)
	}
	a.onOrderWorkerFill(model.Order{UserID: uid, Actor: "ai_auto"}, model.Trade{Amount: 500})
	rt, _ = a.autopilot.Runtime(uid)
	if rt.DayTrades != 0 || rt.DayAmount != 0 {
		t.Fatalf("跨日不应累计: trades=%d amount=%.2f", rt.DayTrades, rt.DayAmount)
	}
}
