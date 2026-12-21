package places_service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// ErrUnknownCityBBox is returned when no bounding box was given and no
// geocoder is configured to resolve the city.
var ErrUnknownCityBBox = errors.New("unknown city bounding box")

// ErrEmptyCityName is returned when a run would store an empty city name.
var ErrEmptyCityName = errors.New("city name must not be empty")

// Geocoder resolves a free-form city name to a canonical city.
type Geocoder interface {
	// Geocode returns the canonical English name and the bounding box of
	// city. It must honor ctx and return an error wrapping
	// core_errors.ErrGeocodingFailed when the city cannot be resolved.
	Geocode(ctx context.Context, city string) (domain.City, error)
}

// DefaultCity is the city imported when -city is omitted.
const DefaultCity = "Nizhny Novgorod"

// ResolveCity returns the canonical city name and bounding box for a run.
// Nothing is prepared offline: an explicit bbox is used as given, and every
// other city goes through the geocoder, so both the name and the area come
// from the internet.
//
// It returns core_errors.ErrInvalidBBox for a malformed explicit box,
// ErrUnknownCityBBox when no geocoder is configured, ErrEmptyCityName when an
// explicit box has no city name, and an error wrapping
// core_errors.ErrGeocodingFailed when geocoding fails or returns nothing
// usable.
func ResolveCity(ctx context.Context, city, bbox string, geocoder Geocoder) (domain.City, error) {
	name := strings.Join(strings.Fields(city), " ")

	if trimmed := strings.TrimSpace(bbox); trimmed != "" {
		if err := domain.ValidateBBox(trimmed); err != nil {
			return domain.City{}, err
		}
		if name == "" {
			return domain.City{}, ErrEmptyCityName
		}
		return domain.City{Name: name, BBox: trimmed}, nil
	}
	if geocoder == nil {
		return domain.City{}, fmt.Errorf("%w: %q (pass -bbox)", ErrUnknownCityBBox, city)
	}

	geocoded, err := geocoder.Geocode(ctx, city)
	if err != nil {
		return domain.City{}, fmt.Errorf("resolve city %q: %w", city, err)
	}
	geocoded.Name = strings.Join(strings.Fields(geocoded.Name), " ")
	if geocoded.Name == "" {
		return domain.City{}, fmt.Errorf("%w: geocoder returned an empty name for %q", core_errors.ErrGeocodingFailed, city)
	}
	if err := domain.ValidateBBox(geocoded.BBox); err != nil {
		return domain.City{}, fmt.Errorf("%w: geocoder returned %q for %q: %w", core_errors.ErrGeocodingFailed, geocoded.BBox, city, err)
	}
	return geocoded, nil
}
