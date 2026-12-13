package core_http_types

import (
	"encoding/json"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// Nullable is the HTTP representation of domain.Nullable: it records whether a
// JSON field was present in a patch request.
type Nullable[T any] struct {
	domain.Nullable[T]
}

// UnmarshalJSON marks the field as set and decodes its value; an explicit null
// yields a set field with a nil value.
func (n *Nullable[T]) UnmarshalJSON(b []byte) error {
	n.Set = true

	if string(b) == "null" {
		n.Value = nil
		return nil
	}

	var value T
	if err := json.Unmarshal(b, &value); err != nil {
		return err
	}

	n.Value = &value
	return nil
}

// ToDomain converts the HTTP nullable into its domain counterpart.
func (n *Nullable[T]) ToDomain() domain.Nullable[T] {
	return domain.Nullable[T]{
		Value: n.Value,
		Set:   n.Set,
	}
}
