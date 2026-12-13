package domain

// Nullable distinguishes an absent value from an explicitly set one in patch
// requests. Value is meaningful only when Set is true.
type Nullable[T any] struct {
	Value *T
	Set   bool
}
