package stack

import (
	"sync/atomic"
	"time"
)

const (
	minRange = time.Microsecond
	maxRange = time.Millisecond
)

// rangePolicy adapts how long an operation waits in the elimination arena.
type rangePolicy struct {
	ns atomic.Int64
}

func newRangePolicy() *rangePolicy {
	p := &rangePolicy{}
	p.ns.Store(int64(minRange))
	return p
}

func (p *rangePolicy) wait() time.Duration { return time.Duration(p.ns.Load()) }

func (p *rangePolicy) success() { p.scale(0.5) }
func (p *rangePolicy) timeout() { p.scale(2) }

func (p *rangePolicy) scale(f float64) {
	for {
		old := p.ns.Load()
		next := min(int64(maxRange), max(int64(minRange), int64(float64(old)*f)))
		if p.ns.CompareAndSwap(old, next) {
			return
		}
	}
}
