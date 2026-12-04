package stack

import (
	"sync/atomic"

	"github.com/davidhuangdw/art_of_multiprocessor_programming/prim"
)

// Only opposite operations pair: push expects nil, pop expects a non-nil pointer.
func pushPaired(other *int) bool { return other == nil }
func popPaired(other *int) bool  { return other != nil }

// EliminationStack is the elimination backoff stack of Chapter 11 §11.5.
type EliminationStack struct {
	stack      *LockFreeStack
	arena      *EliminationArray
	policy     *rangePolicy
	eliminated atomic.Int64
}

// NewEliminationStack returns an empty stack.
func NewEliminationStack() *EliminationStack {
	return newEliminationStack(defaultEliminationSlots)
}

func newEliminationStack(slots int) *EliminationStack {
	return &EliminationStack{
		stack:  NewLockFreeStack(),
		arena:  NewEliminationArray(slots),
		policy: newRangePolicy(),
	}
}

// Push adds v on top, handing it straight to a waiting Pop when it can.
func (s *EliminationStack) Push(v int) {
	for {
		if s.stack.tryPush(&sNode{v: v}) {
			return
		}
		other, paired := s.arena.Visit(&v, s.policy.wait())
		if paired {
			s.policy.success()
			if pushPaired(other) {
				s.eliminated.Add(1)
				return
			}
			continue
		}
		s.policy.timeout()
	}
}

// Pop removes and returns the top value.
func (s *EliminationStack) Pop() (int, bool) {
	for {
		v, ok, retry := s.stack.tryPop()
		if !retry {
			return v, ok
		}
		other, paired := s.arena.Visit(nil, s.policy.wait())
		if paired {
			s.policy.success()
			if popPaired(other) {
				s.eliminated.Add(1)
				return *other, true
			}
			continue
		}
		s.policy.timeout()
	}
}

var _ prim.Stack = (*EliminationStack)(nil)
