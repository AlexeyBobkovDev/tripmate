package core_errors

import "errors"

var (
	errInvalidBirthDateFormat = errors.New("invalid birth date format: expected YYYY-MM-DD")
	ErrInvalidBirthDateFormat = NewError(errInvalidBirthDateFormat, CategoryBadRequest)
)
