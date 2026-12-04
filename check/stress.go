package check

import (
	"runtime/debug"
	"sync"
	"testing"
	"time"
)

// Stress runs fn in goroutines goroutines, iters times each, recovering panics.
func Stress(tb testing.TB, goroutines, iters int, fn func(g int)) {
	tb.Helper()

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(g int) {
			defer wg.Done()

			var it int
			defer func() {
				if r := recover(); r != nil {
					tb.Errorf("goroutine %d, iteration %d: panic: %v\n%s",
						g, it, r, debug.Stack())
				}
			}()

			for it = 0; it < iters; it++ {
				fn(g)
			}
		}(g)
	}
	wg.Wait()
}

// StressTimeout runs Stress and fails the test if it does not finish within timeout.
func StressTimeout(tb testing.TB, timeout time.Duration, goroutines, iters int, fn func(g int)) {
	tb.Helper()

	done := make(chan struct{})
	go func() {
		Stress(tb, goroutines, iters, fn)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(timeout):
		tb.Errorf("stress (%d goroutines x %d iterations) did not finish within %s: deadlock?",
			goroutines, iters, timeout)
	}
}
