package stack

import (
	"runtime"
	"sync/atomic"

	"github.com/davidhuangdw/art_of_multiprocessor_programming/prim"
)

type sNode struct {
	v    int
	next *sNode
}

// LockFreeStack is the Treiber stack from Chapter 11.
type LockFreeStack struct {
	top atomic.Pointer[sNode]
}

// NewLockFreeStack returns an empty stack.
func NewLockFreeStack() *LockFreeStack {
	return &LockFreeStack{}
}

// Push adds v on top.
func (s *LockFreeStack) Push(v int) {
	add := &sNode{v: v}
	for !s.tryPush(add) {
		backoff()
	}
}

func (s *LockFreeStack) tryPush(add *sNode) bool {
	t := s.top.Load()
	add.next = t
	return s.top.CompareAndSwap(t, add)
}

// Pop removes and returns the top value.
func (s *LockFreeStack) Pop() (int, bool) {
	v, succ, retry := s.tryPop()
	for retry {
		backoff()
		v, succ, retry = s.tryPop()
	}
	return v, succ
}

// tryPop removes the top node; retry is true on a lost CAS.
func (s *LockFreeStack) tryPop() (v int, succ, retry bool) {
	t := s.top.Load()
	if t == nil {
		return 0, false, false
	}
	if s.top.CompareAndSwap(t, t.next) {
		return t.v, true, false
	}
	return 0, false, true

}

func backoff() {
	runtime.Gosched()
}

var _ prim.Stack = (*LockFreeStack)(nil)
