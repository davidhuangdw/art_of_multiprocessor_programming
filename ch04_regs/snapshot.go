// Package regs implements shared-memory register algorithms from Chapter 4.
package regs

// Snapshot holds n single-writer registers and supports atomic Scan.
type Snapshot interface {
	Update(i, v int)
	Scan() []int
}

func validateSize(n int) {
	if n <= 0 {
		panic("regs: snapshot size must be positive")
	}
}

func checkIndex(i, n int) {
	if i < 0 || i >= n {
		panic("regs: register index out of range")
	}
}
