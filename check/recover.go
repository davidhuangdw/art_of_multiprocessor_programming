package check

import (
	"runtime/debug"
	"testing"
)

// Recover turns a panic in the calling test into a test failure.
func Recover(tb testing.TB) {
	tb.Helper()
	if r := recover(); r != nil {
		tb.Errorf("panic: %v\n%s", r, debug.Stack())
	}
}
