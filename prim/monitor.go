package prim

// Condition is a condition variable bound to the monitor that created it.
type Condition interface {
	Await()
	Signal()
	SignalAll()
}

// Monitor is a blocking lock that hands out condition variables (Chapter 8).
type Monitor interface {
	Lock()
	Unlock()
	NewCondition() Condition
}
