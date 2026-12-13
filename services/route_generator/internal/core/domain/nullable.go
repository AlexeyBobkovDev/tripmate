package domain

// Nullable distinguishes an unset value from one explicitly set to nil: Set
// reports whether a value was provided and Value holds it when non-nil.
type Nullable[T any] struct {
	Value *T
	Set   bool
}
