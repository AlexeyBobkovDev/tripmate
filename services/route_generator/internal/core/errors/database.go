package core_errors

import "errors"

var (
	errInvalidWorkingHoursData = errors.New("invalid working hours data: opening and closing times are inconsistent")
	ErrInvalidWorkingHoursData = NewError(errInvalidWorkingHoursData, CategoryDatabase)
)
