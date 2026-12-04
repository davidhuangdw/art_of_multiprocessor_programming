package queue

import (
	"runtime"
	"sync/atomic"

	"github.com/davidhuangdw/art_of_multiprocessor_programming/prim"
)

type dNode[T any] struct {
	request bool
	item    atomic.Pointer[T]
	next    atomic.Pointer[dNode[T]]
}

// DualQueue is a synchronous lock-free dual queue following the offer/request protocol.
type DualQueue[T any] struct {
	head, tail atomic.Pointer[dNode[T]]
}

// NewDualQueue returns a queue of int, the prim.BlockingQueue implementation.
func NewDualQueue() *DualQueue[int] { return NewDualQueueOf[int]() }

// NewDualQueueOf returns an empty queue of any element type.
func NewDualQueueOf[T any]() *DualQueue[T] {
	sentinel := &dNode[T]{}
	q := &DualQueue[T]{}
	q.head.Store(sentinel)
	q.tail.Store(sentinel)
	return q
}

func (q *DualQueue[T]) appendNode(n *dNode[T]) bool {
	t := q.tail.Load()
	if next := t.next.Load(); next != nil {
		q.tail.CompareAndSwap(t, next)
		return false
	}
	if t != q.head.Load() && t.request != n.request {
		return false
	}
	if !t.next.CompareAndSwap(nil, n) {
		return false
	}
	q.tail.CompareAndSwap(t, n)
	return true
}

// Enqueue offers v and blocks until a Dequeue takes it.
func (q *DualQueue[T]) Enqueue(v T) {
	offer := &dNode[T]{}
	offer.item.Store(&v)

	for {
		h := q.head.Load()
		first := h.next.Load()

		if first != nil && first.request {
			if first.item.CompareAndSwap(nil, &v) {
				q.head.CompareAndSwap(h, first)
				return
			}
			q.head.CompareAndSwap(h, first)
			continue
		}

		if q.appendNode(offer) {
			for offer.item.Load() != nil {
				runtime.Gosched()
			}
			return
		}
	}
}

// Dequeue takes the oldest offered value, blocking until one is offered.
func (q *DualQueue[T]) Dequeue() T {
	request := &dNode[T]{request: true}

	for {
		h := q.head.Load()
		first := h.next.Load()

		if first != nil && !first.request {
			v := first.item.Load()
			if v != nil && first.item.CompareAndSwap(v, nil) {
				q.head.CompareAndSwap(h, first)
				return *v
			}
			q.head.CompareAndSwap(h, first)
			continue
		}

		if q.appendNode(request) {
			for request.item.Load() == nil {
				runtime.Gosched()
			}
			return *request.item.Load()
		}
	}
}

var _ prim.BlockingQueue = (*DualQueue[int])(nil)
