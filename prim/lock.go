// Package prim holds the interfaces shared by the chapter implementations.
package prim

// Lock is the classic mutex interface used from Chapter 7 onward.
type Lock interface {
	Lock()
	Unlock()
}

// ThreadLock is the thread-indexed mutex interface used in Chapter 2.
type ThreadLock interface {
	Lock(i int)
	Unlock(i int)
}
