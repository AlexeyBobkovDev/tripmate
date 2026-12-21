package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// BBox is a parsed "south,west,north,east" bounding box in degrees.
type BBox struct {
	South, West, North, East float64
}

// ParseBBox validates bbox and returns it as a BBox. It returns an error
// wrapping ErrInvalidBBox on failure, like ValidateBBox.
func ParseBBox(bbox string) (BBox, error) {
	if err := ValidateBBox(bbox); err != nil {
		return BBox{}, err
	}
	parts := strings.Split(bbox, ",")
	var values [4]float64
	for index, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return BBox{}, fmt.Errorf("%w: %q: %w", core_errors.ErrInvalidBBox, bbox, err)
		}
		values[index] = value
	}
	return BBox{South: values[0], West: values[1], North: values[2], East: values[3]}, nil
}

// Contains reports whether the coordinate lies inside the box, borders
// included.
func (b BBox) Contains(latitude, longitude float64) bool {
	return latitude >= b.South && latitude <= b.North &&
		longitude >= b.West && longitude <= b.East
}

// ValidateBBox checks that bbox is "south,west,north,east" with latitudes in
// [-90, 90], longitudes in [-180, 180] and a non-empty area. It returns an
// error wrapping ErrInvalidBBox on failure.
func ValidateBBox(bbox string) error {
	parts := strings.Split(bbox, ",")
	if len(parts) != 4 {
		return fmt.Errorf("%w: %q must be south,west,north,east", core_errors.ErrInvalidBBox, bbox)
	}

	var values [4]float64
	for index, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return fmt.Errorf("%w: %q: %w", core_errors.ErrInvalidBBox, bbox, err)
		}
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("%w: %q has non-finite coordinates", core_errors.ErrInvalidBBox, bbox)
		}
		values[index] = value
	}

	south, west, north, east := values[0], values[1], values[2], values[3]
	if south < -90 || north > 90 || south >= north {
		return fmt.Errorf("%w: %q has invalid latitudes", core_errors.ErrInvalidBBox, bbox)
	}
	if west < -180 || east > 180 || west >= east {
		return fmt.Errorf("%w: %q has invalid longitudes", core_errors.ErrInvalidBBox, bbox)
	}
	return nil
}
