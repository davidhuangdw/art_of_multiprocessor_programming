package spin

import (
	"sync/atomic"

	"github.com/davidhuangdw/art_of_multiprocessor_programming/prim"
)

// CLHLock is the CLH queue lock from Chapter 7.
type CLHLock struct {
	tail  atomic.Pointer[Node]
	nodes []*Node
	pres  []*Node
}

// NewCLHLock returns a CLH lock for n threads.
func NewCLHLock(n int) *CLHLock {
	validateThreads(n)

	tail := &Node{}
	tail.free.Store(true)

	nodes := make([]*Node, n)
	for i := range nodes {
		nodes[i] = &Node{}
	}

	l := &CLHLock{nodes: nodes, pres: make([]*Node, n)}
	l.tail.Store(tail)
	return l
}

// Lock acquires the lock on behalf of thread i in [0, n).
func (l *CLHLock) Lock(i int) {
	me := l.nodes[i]

	pre := l.tail.Swap(me)
	l.pres[i] = pre
	for !pre.free.Load() {
	}

	pre.free.Store(false) // keep at most one free=true node
}

// Unlock releases the lock held by thread i.
func (l *CLHLock) Unlock(i int) {
	l.nodes[i].free.Store(true)
	l.nodes[i], l.pres[i] = l.pres[i], nil // reuse predecessor node
}

var _ prim.ThreadLock = (*CLHLock)(nil)
