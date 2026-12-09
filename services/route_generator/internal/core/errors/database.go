package core_errors

import "errors"

var ErrInvalidWorkingHoursData = NewError(errors.New("invalid working hours data"), CategoryDatabase)
