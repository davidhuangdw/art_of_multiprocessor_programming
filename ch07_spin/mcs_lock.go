package spin

import (
	"sync/atomic"

	"github.com/davidhuangdw/art_of_multiprocessor_programming/prim"
)

// MCSLock is the MCS queue lock from Chapter 7.
type MCSLock struct {
	tail  atomic.Pointer[Node]
	nodes []*Node
}

// NewMCSLock returns an MCS lock for n threads.
func NewMCSLock(n int) *MCSLock {
	validateThreads(n)
	nodes := make([]*Node, n)
	for i := range nodes {
		nodes[i] = &Node{}
	}
	return &MCSLock{nodes: nodes}
}

// Lock acquires the lock on behalf of thread i in [0, n).
func (l *MCSLock) Lock(i int) {
	me := l.nodes[i]
	pre := l.tail.Swap(me)
	if pre == nil {
		return
	}
	me.free.Store(false)
	pre.nxt.Store(me)
	for !me.free.Load() {
	}
}

// Unlock releases the lock held by thread i.
func (l *MCSLock) Unlock(i int) {
	me := l.nodes[i]
	if me.nxt.Load() == nil && l.tail.CompareAndSwap(me, nil) {
		return
	}
	for me.nxt.Load() == nil { // wait for next to link
	}
	me.nxt.Load().free.Store(true)
	me.nxt.Store(nil)
}

var _ prim.ThreadLock = (*MCSLock)(nil)
