package prim

// StampedVal pairs an immutable value with a per-register unique version stamp.
type StampedVal[T any] struct {
	Stamp int
	Value T
}

func EqualStampedVal[T any](a, b *StampedVal[T]) bool {
	return a.Stamp == b.Stamp
}

func EqualStampedArr[T any](a, b []*StampedVal[T]) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !EqualStampedVal(a[i], b[i]) {
			return false
		}
	}
	return true
}
