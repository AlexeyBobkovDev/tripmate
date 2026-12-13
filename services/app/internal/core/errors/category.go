package core_errors

// Category classifies an error for transport-level status mapping.
type Category uint8

const (
	CategoryBadRequest Category = iota
	CategoryNotFound
	CategoryConflict
	CategoryDatabase
)

// CodedError wraps an error with a Category so transports can choose a status
// code. It supports errors.Is and errors.As through Unwrap.
type CodedError struct {
	Err      error
	Category Category
}

// Error returns the message of the wrapped error.
func (e *CodedError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the wrapped error, so errors.Is and errors.As see through the
// wrapper.
func (e *CodedError) Unwrap() error {
	return e.Err
}

// NewError wraps err with category so transports can map it to a status code.
// err must not be nil.
func NewError(err error, category Category) error {
	return &CodedError{
		Err:      err,
		Category: category,
	}
}
