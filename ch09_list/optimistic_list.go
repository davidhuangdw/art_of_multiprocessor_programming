package list

import (
	"math"
	"sync"
	"sync/atomic"

	"github.com/davidhuangdw/art_of_multiprocessor_programming/prim"
)

// OptimisticList is an optimistic sorted list that traverses without locking and validates under locks.
type oNode struct {
	key  int
	next atomic.Pointer[oNode]
	sync.Mutex
	removed atomic.Bool // only used by LazyList
}

func newONode(key int, nxt *oNode) *oNode {
	res := &oNode{key: key}
	res.next.Store(nxt)
	return res
}

type OptimisticList struct {
	head *oNode
}

// NewOptimisticList returns an empty list.
func NewOptimisticList() *OptimisticList {
	tail := &oNode{key: math.MaxInt}
	head := &oNode{key: math.MinInt}
	head.next.Store(tail)
	return &OptimisticList{head}
}

// Add inserts v and reports whether it was absent.
func (s *OptimisticList) Add(v int) bool {
	pre, cur := s.traverseTillSucc(v)
	defer pre.Unlock()
	defer cur.Unlock()
	if cur.key == v {
		return false
	}
	pre.next.Store(newONode(v, cur))
	return true
}

// Remove deletes v and reports whether it was present.
func (s *OptimisticList) Remove(v int) bool {
	pre, cur := s.traverseTillSucc(v)
	defer pre.Unlock()
	defer cur.Unlock()
	if cur.key != v {
		return false
	}
	pre.next.Store(cur.next.Load())
	return true
}

// Contains reports whether v is present.
func (s *OptimisticList) Contains(v int) bool {
	pre, cur := s.traverseTillSucc(v)
	defer pre.Unlock()
	defer cur.Unlock()
	return cur.key == v
}

func (s *OptimisticList) traverseTillSucc(v int) (pre, cur *oNode) {
	pre, cur = s.traverseWithoutLock(v)
	pre.Lock()
	cur.Lock()
	for {
		_pre, _cur := s.traverseWithoutLock(v)
		if pre == _pre && cur == _cur {
			return pre, cur
		}
		cur.Unlock()
		pre.Unlock()
		pre, cur = _pre, _cur
		pre.Lock()
		cur.Lock()
	}
}

func (s *OptimisticList) traverseWithoutLock(v int) (pre, cur *oNode) {
	pre, cur = s.head, s.head.next.Load()
	for cur.key < v {
		pre, cur = cur, cur.next.Load()
	}
	return pre, cur
}

var _ prim.Set = (*OptimisticList)(nil)
