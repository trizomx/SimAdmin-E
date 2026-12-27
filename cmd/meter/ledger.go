package main

import (
	"errors"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const maxBytes int64 = 1_000_000_000_000_000

type Pack struct {
	ID                       int64
	Name, Expiry             string // inclusive Beijing date
	Amount, Used, ThisPeriod int64
	Closed                   bool
}
type Summary struct {
	Period                                                  string
	RX, TX, Offset, CarryUsed, PackUsed, BaseUsed, CarryOut int64
}
type Ledger struct {
	Carry, CarryUsed int64
	Packs            []Pack
	History          []Summary
	Revision         int64
}
type Balance struct {
	BaseLeft, CarryLeft, PackLeft, Left, PackUsed, BaseUsed, CarryOut int64
	Today                                                             string
}
type Change struct {
	Plan
	Action, Name, Expiry string
	Amount, ID, Revision int64
}

func (x State) balance(today string) Balance {
	b := Balance{Today: today, CarryLeft: x.Carry - x.CarryUsed}
	for _, p := range x.Packs {
		b.PackUsed += p.ThisPeriod
		if !p.Closed && p.Expiry >= today {
			b.PackLeft += p.Amount - p.Used
		}
	}
	b.BaseUsed = x.RX + x.TX + x.Offset - x.CarryUsed - b.PackUsed
	b.BaseLeft = max(0, x.Limit-b.BaseUsed)
	b.Left = b.BaseLeft + b.CarryLeft + b.PackLeft
	if x.Rollover {
		b.CarryOut = b.BaseLeft
		if x.Cap > 0 {
			b.CarryOut = min(b.CarryOut, x.Cap)
		}
	}
	return b
}
func (x *State) closePeriod(period string) {
	b := x.balance(period)
	// Never invent a full rollover after a gap of one or more whole cycles.
	if period != x.Next {
		b.CarryOut = 0
	}
	row := Summary{x.Period, x.RX, x.TX, x.Offset, x.CarryUsed, b.PackUsed, b.BaseUsed, b.CarryOut}
	x.History = append([]Summary{row}, x.History...)
	if len(x.History) > 12 {
		x.History = x.History[:12]
	}
	x.Carry, x.CarryUsed = b.CarryOut, 0
	kept := x.Packs[:0]
	for _, p := range x.Packs {
		if !p.Closed && p.Expiry >= period && p.Amount > p.Used {
			p.ThisPeriod = 0
			kept = append(kept, p)
		}
	}
	x.Packs = kept
	x.Revision++
}

// Apply only new usage. A new pack cannot retroactively pay for old traffic.
func (x *State) allocate(n int64, today string) {
	if n <= 0 {
		return
	}
	b := x.balance(today)
	base := b.BaseLeft
	take := func(left int64) int64 { v := min(n, left); n -= v; return v }
	carry := func() { x.CarryUsed += take(b.CarryLeft) }
	regular := func() { take(base) }
	extras := func(beforeOnly bool) {
		for i := range x.Packs {
			p := &x.Packs[i]
			if p.Closed || p.Expiry < today || (beforeOnly && p.Expiry >= x.Next) {
				continue
			}
			v := take(p.Amount - p.Used)
			p.Used += v
			p.ThisPeriod += v
		}
	}
	switch x.Priority {
	case "base":
		regular()
		carry()
		extras(false)
	case "packs":
		extras(false)
		carry()
		regular()
	default:
		extras(true)
		carry()
		regular()
		extras(false)
	}
}
func (x *State) correct(delta int64, today string) {
	if delta >= 0 {
		x.allocate(delta, today)
		return
	}
	n := -delta - x.balance(today).BaseUsed
	for i := len(x.Packs) - 1; i >= 0 && n > 0; i-- {
		p := &x.Packs[i]
		v := min(n, p.ThisPeriod)
		p.Used -= v
		p.ThisPeriod -= v
		n -= v
	}
	if n > 0 {
		x.CarryUsed -= min(n, x.CarryUsed)
	}
}
func (x *State) change(c Change, t time.Time) error {
	today := t.In(zone).Format(time.DateOnly)
	if c.Revision != x.Revision {
		return errors.New("设置已变化，请刷新后重试")
	}
	switch c.Action {
	case "", "plan":
		if !c.Plan.valid() {
			return errors.New("请检查额度、月结日和预警比例")
		}
		x.correct(c.Offset-x.Offset, today)
		x.Plan = c.Plan
		x.Period, x.Next = cycle(t, x.Day)
	case "add":
		name := strings.TrimSpace(c.Name)
		if name == "" || utf8.RuneCountInString(name) > 30 || c.Amount <= 0 || c.Amount > maxBytes {
			return errors.New("请检查加油包名称和容量")
		}
		if _, e := time.Parse(time.DateOnly, c.Expiry); e != nil || c.Expiry < today {
			return errors.New("到期日不能早于今天")
		}
		if len(x.Packs) >= 64 {
			return errors.New("本期最多登记 64 个加油包")
		}
		x.Packs = append(x.Packs, Pack{ID: x.Revision + 1, Name: name, Amount: c.Amount, Expiry: c.Expiry})
		sort.SliceStable(x.Packs, func(i, j int) bool { return x.Packs[i].Expiry < x.Packs[j].Expiry })
	case "close":
		found := false
		for i := range x.Packs {
			if x.Packs[i].ID == c.ID && !x.Packs[i].Closed {
				x.Packs[i].Closed = true
				found = true
				break
			}
		}
		if !found {
			return errors.New("加油包已失效或不存在")
		}
	case "carry":
		if c.Amount < 0 || c.Amount > maxBytes {
			return errors.New("请检查结转余额")
		}
		x.Carry = x.CarryUsed + c.Amount
	default:
		return errors.New("未知操作")
	}
	x.Revision++
	return nil
}
