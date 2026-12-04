package monitor

import "sync"

// FifoReadersWriter is an approximately FIFO readers-writer lock.
// Readers batch together; writers are FIFO among themselves.
type FifoReadersWriter struct {
	lock               sync.Locker
	cond               *sync.Cond
	reads              int
	write              bool
	nextWrite, serving int
}

// NewFifoReadersWriter returns an unlocked FIFO readers-writer lock.
func NewFifoReadersWriter() *FifoReadersWriter {
	lock := &sync.Mutex{}
	cond := sync.NewCond(lock)
	return &FifoReadersWriter{lock: lock, cond: cond}
}

// ReadLock acquires the lock for reading.
func (rw *FifoReadersWriter) ReadLock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()

	me := rw.nextWrite
	for me > rw.serving || rw.write {
		rw.cond.Wait()
	}

	rw.reads++
}

// ReadUnlock releases a read lock.
func (rw *FifoReadersWriter) ReadUnlock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()

	rw.reads--
	if rw.reads == 0 {
		rw.cond.Broadcast()
	}
}

// WriteLock acquires the lock for writing.
func (rw *FifoReadersWriter) WriteLock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()

	me := rw.nextWrite
	rw.nextWrite++

	for rw.serving != me || rw.reads > 0 {
		rw.cond.Wait()
	}
	rw.write = true
}

// WriteUnlock releases a write lock.
func (rw *FifoReadersWriter) WriteUnlock() {
	rw.lock.Lock()
	defer rw.lock.Unlock()

	rw.serving++
	rw.write = false
	rw.cond.Broadcast()
}
