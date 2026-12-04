package spin

import (
	"math/rand/v2"
	"sync/atomic"
	"time"

	"github.com/davidhuangdw/art_of_multiprocessor_programming/prim"
)

const (
	cSIZE      = 64
	cMIN_DELAY = time.Microsecond
	cMAX_DELAY = time.Millisecond
)

const (
	cFREE = iota
	cWAITING
	cRELEASED
)

type StampedTail struct{ node *Node }

// CompositeLock is the composite fast-path/queue lock from Chapter 7.
type CompositeLock struct {
	nodes [cSIZE]*Node
	alloc []*Node
	tail  atomic.Pointer[StampedTail] // versioned pointer to avoid ABA
}

// NewCompositeLock returns a CompositeLock for n threads.
func NewCompositeLock(n int) *CompositeLock {
	validateThreads(n)
	l := &CompositeLock{
		alloc: make([]*Node, n),
	}
	for i := range l.nodes {
		l.nodes[i] = &Node{id: i}
	}
	l.tail.Store(&StampedTail{})
	return l
}

// Lock acquires the lock on behalf of thread i in [0, n).
func (l *CompositeLock) Lock(i int) {
	me := l.nodes[rand.N(cSIZE)]
	backoff := prim.NewBackoff(cMIN_DELAY, cMAX_DELAY)
	for {
		if me.state.CompareAndSwap(cFREE, cWAITING) {
			break
		}

		tailSnap := l.tail.Load()
		if me.state.Load() == cRELEASED && tailSnap.node == me &&
			l.tail.CompareAndSwap(tailSnap, &StampedTail{}) {
			me.state.Store(cWAITING)
			break
		}
		backoff.Backoff()
	}
	l.alloc[i] = me

	pre := l.tail.Swap(&StampedTail{me}).node

	if pre != nil {
		for pre.state.Load() != cRELEASED {
		}
		pre.state.Store(cFREE)
	}
}

// Unlock releases the lock held by thread i.
func (l *CompositeLock) Unlock(i int) {
	me := l.alloc[i]
	me.state.Store(cRELEASED)
}

var _ prim.ThreadLock = (*CompositeLock)(nil)
