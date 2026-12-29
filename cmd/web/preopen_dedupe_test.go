package main

import (
	"testing"

	"aiguling/pkg/model"
)

func TestSamePreopenDecisions(t *testing.T) {
	a := []model.Decision{{Code: "sh600000", Action: "buy", Shares: 100, Price: 10.5, Stop: 9.8, Target: 12, Confidence: 0.7}}
	b := []model.Decision{{Code: "sh600000", Action: "buy", Shares: 100, Price: 10.5, Stop: 9.8, Target: 12, Confidence: 0.7}}
	if !samePreopenDecisions(a, b) {
		t.Fatal("identical plans should be deduped")
	}
	b[0].Price = 10.6
	if samePreopenDecisions(a, b) {
		t.Fatal("changed price plan should not be deduped")
	}
	if samePreopenDecisions(a, nil) {
		t.Fatal("different lengths should not be deduped")
	}
}

func TestIsLocalMySQLHost(t *testing.T) {
	for _, h := range []string{"", "127.0.0.1", "localhost", "::1"} {
		if !isLocalMySQLHost(h) {
			t.Fatalf("%q should be local", h)
		}
	}
	for _, h := range []string{"10.0.0.2", "db.example.com"} {
		if isLocalMySQLHost(h) {
			t.Fatalf("%q should not be local", h)
		}
	}
}
