package prim

// Stack is the non-blocking concurrent LIFO stack interface (Chapter 11).
type Stack interface {
	Push(v int)
	Pop() (v int, ok bool)
}
