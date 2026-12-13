package core_errors

// Category classifies an error so the transport layer can map it to a gRPC
// status code.
type Category uint8

const (
	CategoryBadRequest Category = iota
	CategoryNotFound
	CategoryConflict
	CategoryDatabase
)

// CodedError attaches a Category to an underlying error while preserving
// errors.Is and errors.As through Unwrap.
type CodedError struct {
	Err      error
	Category Category
}

// Error returns the message of the wrapped error.
func (e *CodedError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *CodedError) Unwrap() error {
	return e.Err
}

// NewError wraps err with the given category; the result still matches err with
// errors.Is.
func NewError(err error, category Category) error {
	return &CodedError{
		Err:      err,
		Category: category,
	}
}
