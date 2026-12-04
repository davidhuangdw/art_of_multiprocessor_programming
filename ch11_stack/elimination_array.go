package stack

import (
	"math/rand/v2"
	"time"
)

// defaultEliminationSlots is the default arena width.
const defaultEliminationSlots = 16

// EliminationArray is a fixed set of exchangers chosen at random (Chapter 11 §11.3).
type EliminationArray struct {
	arena []*Exchanger
}

// NewEliminationArray returns an array of size exchangers.
func NewEliminationArray(size int) *EliminationArray {
	if size <= 0 {
		panic("stack: elimination array must be non-empty")
	}
	a := &EliminationArray{arena: make([]*Exchanger, size)}
	for i := range a.arena {
		a.arena[i] = NewExchanger()
	}
	return a
}

// Visit offers p to a randomly chosen exchanger and reports whether a partner swapped in time.
func (a *EliminationArray) Visit(p *int, timeout time.Duration) (*int, bool) {
	return a.arena[rand.N(len(a.arena))].Exchange(p, timeout)
}
