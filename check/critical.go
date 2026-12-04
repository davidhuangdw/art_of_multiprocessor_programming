package check

import (
	"sync/atomic"
	"testing"
)

// Critical tracks goroutines inside a critical section and fails the test on overlap.
type Critical struct {
	tb      testing.TB
	inside  atomic.Int64
	entered atomic.Int64
}

// NewCritical returns a checker bound to tb.
func NewCritical(tb testing.TB) *Critical {
	tb.Helper()
	return &Critical{tb: tb}
}

// Enter must be called after acquiring the lock.
func (c *Critical) Enter() {
	if v := c.inside.Add(1); v != 1 {
		c.tb.Errorf("mutual exclusion violated: %d goroutines inside the critical section", v)
	}
}

// Leave must be called before releasing the lock.
func (c *Critical) Leave() {
	c.inside.Add(-1)
	c.entered.Add(1)
}

// Entered reports how many times the critical section was completed.
func (c *Critical) Entered() int64 { return c.entered.Load() }
