package monitor

import "sync"

// ReadersWriter is the writer-preferring readers-writer lock from Chapter 8.
type ReadersWriter struct {
	lock  sync.Locker
	cond  *sync.Cond
	reads int
	write bool
}

// NewReadersWriter returns an unlocked readers-writer lock.
func NewReadersWriter() *ReadersWriter {
	lock := &sync.Mutex{}
	return &ReadersWriter{
		lock: lock, cond: sync.NewCond(lock),
	}
}

// ReadLock acquires the lock for reading, blocking while a writer holds it.
func (rw *ReadersWriter) ReadLock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()

	for rw.write {
		rw.cond.Wait()
	}
	rw.reads++
}

// ReadUnlock releases a read lock.
func (rw *ReadersWriter) ReadUnlock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()

	rw.reads--
	if rw.reads == 0 && rw.write {
		rw.cond.Signal()
	}
}

// WriteLock acquires the lock for writing, blocking while anyone holds it.
func (rw *ReadersWriter) WriteLock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()

	for rw.write {
		rw.cond.Wait()
	}
	rw.write = true
	for rw.reads > 0 {
		rw.cond.Wait()
	}
}

// WriteUnlock releases a write lock.
func (rw *ReadersWriter) WriteUnlock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()
	rw.write = false
	rw.cond.Broadcast()
}
