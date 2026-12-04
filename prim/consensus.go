package prim

// Consensus is the wait-free consensus interface from Chapter 5.
type Consensus[T any] interface {
	Decide(value T) T
}
