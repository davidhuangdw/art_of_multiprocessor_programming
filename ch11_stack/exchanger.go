package stack

import (
	"runtime"
	"sync/atomic"
	"time"
)

const (
	slotEmpty = iota
	slotWaiting
	slotBusy
)

type slot struct {
	state int
	item  *int // nil means a popper asking for a value
}

// Exchanger is the lock-free exchanger of Chapter 11 §11.4.
// Push offers a value pointer; Pop offers nil.
type Exchanger struct {
	slot atomic.Pointer[slot]
}

// NewExchanger returns an empty exchanger.
func NewExchanger() *Exchanger {
	x := &Exchanger{}
	x.slot.Store(&slot{state: slotEmpty})
	return x
}

// Exchange offers p and returns the partner's payload.
func (x *Exchanger) Exchange(p *int, timeout time.Duration) (*int, bool) {
	till := time.Now().Add(timeout)

	for {
		if time.Now().After(till) {
			return nil, false
		}

		cur := x.slot.Load()
		switch cur.state {
		case slotEmpty:
			mine := &slot{state: slotWaiting, item: p}
			if !x.slot.CompareAndSwap(cur, mine) {
				continue
			}
			for {
				got := x.slot.Load()
				if got.state == slotBusy {
					x.slot.Store(&slot{state: slotEmpty})
					return got.item, true
				}
				if time.Now().After(till) {
					return x.withdraw(mine)
				}
				runtime.Gosched()
			}

		case slotWaiting:
			mine := &slot{state: slotBusy, item: p}
			if x.slot.CompareAndSwap(cur, mine) {
				return cur.item, true
			}
		}
	}
}

// withdraw retires mine: returns false if nobody arrived, or collects the partner's item.
func (x *Exchanger) withdraw(mine *slot) (*int, bool) {
	if x.slot.CompareAndSwap(mine, &slot{state: slotEmpty}) {
		return nil, false
	}
	got := x.slot.Load()
	if got.state != slotBusy {
		panic("stack: exchanger slot changed without a partner")
	}
	x.slot.Store(&slot{state: slotEmpty})
	return got.item, true
}
