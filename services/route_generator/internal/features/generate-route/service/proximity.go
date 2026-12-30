package generate_route_service

import (
	"math"
	"slices"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

const (
	earthRadiusMeters      = 6_371_000.0
	maxStartDeviationM     = 25_000.0 // 25 km: fallback to city median if start coordinates belong to another city
	maxCityDistanceM       = 20_000.0 // 20 km: cutoff beyond which distant outliers receive 0 points
	proximityDecayScaleM   = 5_000.0  // 5 km: characteristic decay distance where score drops by a factor of e
	maxCityProximityPoints = 10.0
)

// haversineMeters returns the great-circle distance in meters between two
// geographic coordinates on Earth.
func haversineMeters(a, b domain.Coordinates) float64 {
	lat1 := a.Latitude * math.Pi / 180
	lat2 := b.Latitude * math.Pi / 180
	dLat := (b.Latitude - a.Latitude) * math.Pi / 180
	dLon := (b.Longitude - a.Longitude) * math.Pi / 180

	sinDLat := math.Sin(dLat / 2)
	sinDLon := math.Sin(dLon / 2)

	h := sinDLat*sinDLat + math.Cos(lat1)*math.Cos(lat2)*sinDLon*sinDLon
	return 2 * earthRadiusMeters * math.Asin(math.Min(1, math.Sqrt(h)))
}

// resolveReferencePoint returns userStart if it is set and within 25 km of the
// candidate places' median coordinates; otherwise it falls back to the median.
func resolveReferencePoint(places []domain.Place, userStart domain.Coordinates) domain.Coordinates {
	if len(places) == 0 {
		return userStart
	}

	lats := make([]float64, len(places))
	lons := make([]float64, len(places))
	for i, p := range places {
		lats[i] = p.Latitude
		lons[i] = p.Longitude
	}

	slices.Sort(lats)
	slices.Sort(lons)

	median := domain.Coordinates{
		Latitude:  lats[len(lats)/2],
		Longitude: lons[len(lons)/2],
	}

	// Fallback to the city median when start coordinates are omitted (0, 0).
	if userStart.Latitude == 0 && userStart.Longitude == 0 {
		return median
	}

	// Guard against mismatched start coordinates (e.g., Moscow start for Nizhny Novgorod places).
	if haversineMeters(userStart, median) > maxStartDeviationM {
		return median
	}

	return userStart
}

// scoreCityProximity scores how close a place is to the reference point on a
// 0 to 10 scale using exponential decay, returning 0 beyond 20 km.
func scoreCityProximity(place domain.Place, ref domain.Coordinates) float64 {
	placeCoords := domain.Coordinates{
		Latitude:  place.Latitude,
		Longitude: place.Longitude,
	}

	dist := haversineMeters(placeCoords, ref)
	if dist > maxCityDistanceM {
		return 0
	}

	return maxCityProximityPoints * math.Exp(-dist/proximityDecayScaleM)
}
