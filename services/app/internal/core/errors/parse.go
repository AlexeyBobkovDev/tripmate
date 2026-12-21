package core_errors

import "errors"

// ErrInvalidBirthDateFormat means a birth date is not in YYYY-MM-DD form.
var (
	errInvalidBirthDateFormat = errors.New("invalid birth date format: expected YYYY-MM-DD")
	ErrInvalidBirthDateFormat = NewError(errInvalidBirthDateFormat, CategoryBadRequest)
)
