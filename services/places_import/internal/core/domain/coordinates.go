package domain

import (
	"math"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// Coordinates is a WGS84 point in degrees.
type Coordinates struct {
	Latitude  float64
	Longitude float64
}

// Validate checks that the point is finite and inside the WGS84 ranges,
// mirroring the GEOGRAPHY(POINT, 4326) column.
func (c Coordinates) Validate() error {
	return ValidateLatitude(c.Latitude, ValidateLongitude(c.Longitude, nil))
}

// ValidateLatitude checks that latitude is finite and between -90 and 90,
// joining the error with next.
func ValidateLatitude(latitude float64, next error) error {
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
		return joinError(core_errors.ErrInvalidLatitude, next)
	}
	return next
}

// ValidateLongitude checks that longitude is finite and between -180 and 180,
// joining the error with next.
func ValidateLongitude(longitude float64, next error) error {
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return joinError(core_errors.ErrInvalidLongitude, next)
	}
	return next
}
