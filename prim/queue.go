package prim

// Queue is the non-blocking concurrent FIFO queue interface (Chapter 10).
type Queue interface {
	Enqueue(v int)
	Dequeue() (v int, ok bool)
}

// BlockingQueue is a FIFO queue whose Dequeue parks instead of failing.
type BlockingQueue interface {
	Enqueue(v int)
	Dequeue() int
}
