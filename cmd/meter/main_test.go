package main

import (
	"testing"
	"time"
)

func TestPeriod(t *testing.T) {
	x := State{Plan: Plan{Limit: 150, Enabled: true, Warn: 80, Day: 15}}
	now := time.Date(2026, 1, 14, 23, 59, 0, 0, zone)
	x.update(now, "a", [4]int64{10, 20, 30, 40})
	if x.over() || x.RX != 40 || x.TX != 60 || x.Period != "2025-12-15" {
		t.Fatal(x)
	}
	x.update(now, "a", [4]int64{10, 70, 30, 40})
	if !x.over() {
		t.Fatal(x)
	}
	x.update(now, "b", [4]int64{15})
	if x.RX != 55 {
		t.Fatal(x)
	}
	x.update(now.Add(time.Minute), "b", [4]int64{18})
	if x.RX != 3 || x.TX != 0 || x.over() {
		t.Fatal(x)
	}
}
