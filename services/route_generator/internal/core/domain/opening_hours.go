package domain

import core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"

// OpeningHours describes one day's opening interval. OpensAt and ClosesAt are
// minutes from midnight. IsClosed reports a full-day closure and requires both
// times to be nil; otherwise both times are required with
// 0 <= OpensAt < ClosesAt <= OpensAt+1440 (ClosesAt may exceed 1440 for an
// interval that ends after midnight).
type OpeningHours struct {
	OpensAt  *int
	ClosesAt *int
	IsClosed bool
}

func (h OpeningHours) Validate() error {
	if h.IsClosed {
		if h.OpensAt != nil || h.ClosesAt != nil {
			return core_errors.ErrInvalidWorkingHoursData
		}
		return nil
	}

	if h.OpensAt == nil || h.ClosesAt == nil {
		return core_errors.ErrInvalidWorkingHoursData
	}

	if *h.OpensAt < 0 || *h.OpensAt >= 1440 || *h.ClosesAt < 0 || *h.ClosesAt > *h.OpensAt+1440 || *h.OpensAt >= *h.ClosesAt {
		return core_errors.ErrInvalidWorkingHoursData
	}

	return nil
}
