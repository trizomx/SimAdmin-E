package main

import (
	"encoding/json"
	"testing"
	"time"
)

func date(day string) time.Time { t, _ := time.ParseInLocation(time.DateOnly, day, zone); return t }
func initial() State {
	x := State{Plan: Plan{Limit: 100, Enabled: true, Day: 1, Warn: 80, Rollover: true}}
	x.update(date("2026-12-27"), "a", [4]int64{})
	return x
}
func use(x *State, day string, n int64) { raw := x.Raw; raw[0] += n; x.update(date(day), "a", raw) }
func add(t *testing.T, x *State, expiry string, n int64) {
	t.Helper()
	if err := x.change(Change{Action: "add", Name: "测试", Amount: n, Expiry: expiry, Revision: x.Revision}, date(x.Today)); err != nil {
		t.Fatal(err)
	}
}
func TestRolloverAndExpiry(t *testing.T) {
	x := initial()
	x.Cap = 40
	x.Carry = 20
	add(t, &x, "2027-01-12", 90)
	add(t, &x, "2026-12-27", 50)
	use(&x, x.Today, 30)
	if x.Packs[0].Used != 30 {
		t.Fatal(x)
	}
	use(&x, "2026-12-28", 45)
	if x.balance(x.Today).Left != 165 || x.CarryUsed != 20 {
		t.Fatal(x)
	}
	use(&x, "2027-01-01", 95)
	if x.Carry != 40 || x.CarryUsed != 5 || x.Packs[0].Used != 90 || x.History[0].CarryOut != 40 {
		t.Fatal(x)
	}
	x.Cap = 0
	use(&x, "2027-02-01", 0)
	if x.Carry != 100 || len(x.Packs) != 0 {
		t.Fatal(x)
	}
	use(&x, "2027-04-01", 0)
	if x.Carry != 0 {
		t.Fatal(x)
	}
}
func TestBlockedTopup(t *testing.T) {
	x := initial()
	use(&x, x.Today, 120)
	x.Blocked = x.over()
	use(&x, x.Today, 11)
	add(t, &x, x.Today, 10)
	if x.RX != 120 || x.over() || x.balance(x.Today).Left != 10 {
		t.Fatal(x)
	}
	x.Blocked = false
	use(&x, x.Today, 5)
	b, _ := json.Marshal(x)
	var y State
	if json.Unmarshal(b, &y) != nil || y.balance(y.Today).Left != 5 {
		t.Fatal(y)
	}
	use(&y, "2026-12-28", 0)
	if !y.over() {
		t.Fatal(y)
	}
}
func TestPriorities(t *testing.T) {
	for _, prio := range []string{"expiry", "base", "packs"} {
		x := initial()
		x.Priority = prio
		x.Carry = 20
		add(t, &x, "2027-01-03", 40)
		use(&x, x.Today, 30)
		if x.balance(x.Today).Left != 130 {
			t.Fatal(x)
		}
		if prio == "expiry" && x.CarryUsed != 20 || prio == "base" && x.balance(x.Today).BaseUsed != 30 || prio == "packs" && x.Packs[0].Used != 30 {
			t.Fatal(x)
		}
		if x.change(Change{Action: "close", ID: 1}, date(x.Today)) == nil {
			t.Fatal("stale revision")
		}
		if x.change(Change{Action: "close", ID: 1, Revision: 1}, date(x.Today)) != nil || x.balance(x.Today).PackLeft != 0 {
			t.Fatal(x)
		}
	}
}
func TestUpgradeAndOffset(t *testing.T) {
	var x State
	if json.Unmarshal([]byte(`{"Limit":100,"Offset":10,"RX":30,"TX":10,"Day":1,"Warn":80,"Enabled":true}`), &x) != nil || !x.valid() {
		t.Fatal(x)
	}
	now := date("2026-12-27")
	if x.change(Change{Action: "carry", Amount: 25}, now) != nil {
		t.Fatal(x)
	}
	p := x.Plan
	p.Offset = 45
	if x.change(Change{Plan: p, Revision: 1}, now) != nil || x.balance("").Left != 40 {
		t.Fatal(x)
	}
	p.Offset = 0
	if x.change(Change{Plan: p, Revision: 2}, now) != nil || x.balance("").Left != 85 {
		t.Fatal(x)
	}
}
