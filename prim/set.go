package prim

// Set is the concurrent sorted-set interface (Chapter 9).
type Set interface {
	Add(v int) bool
	Remove(v int) bool
	Contains(v int) bool
}
