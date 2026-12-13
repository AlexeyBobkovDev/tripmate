package core_errors

import "errors"

// ErrInvalidWorkingHoursData signals inconsistent opening and closing times
// read from the database; it matches with errors.Is.
var (
	errInvalidWorkingHoursData = errors.New("invalid working hours data: opening and closing times are inconsistent")
	ErrInvalidWorkingHoursData = NewError(errInvalidWorkingHoursData, CategoryDatabase)
)
