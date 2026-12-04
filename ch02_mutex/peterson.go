package mutex

import "sync/atomic"

// Peterson is the two-thread lock (Figure 2.4).
type Peterson struct {
	flag   [2]atomic.Bool
	victim atomic.Int32
}

// NewPeterson returns a two-thread Peterson lock.
func NewPeterson() *Peterson { return &Peterson{} }

// Lock acquires the lock on behalf of thread i (0 or 1).
func (p *Peterson) Lock(i int) {
	p.flag[i].Store(true)
	p.victim.Store(int32(i))
	j := i ^ 1
	for p.flag[j].Load() && p.victim.Load() == int32(i) {
	}
}

// Unlock releases the lock held by thread i.
func (p *Peterson) Unlock(i int) {
	p.flag[i].Store(false)
}
