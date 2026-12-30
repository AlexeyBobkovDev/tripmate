package generate_route_service

import (
	"slices"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

func basicScorePlaces(trip *domain.Trip, places []domain.Place) []generate_route_dto.Place {
	scoredPlaces := make([]generate_route_dto.Place, 0, len(places))

	referencePoint := resolveReferencePoint(places, trip.StartCoordinates)

	for _, place := range places {
		scoredPlaces = append(scoredPlaces, basicScorePlace(trip, place, referencePoint))
	}

	return scoredPlaces
}

func basicScorePlace(
	trip *domain.Trip,
	place domain.Place,
	referencePoint domain.Coordinates,
) generate_route_dto.Place {
	score := 0.0

	score += 40 * matchInterests(trip.Interests, place.Interests) / float64(len(trip.Interests))

	score += isDescriptionFull(place)

	score += confidenceInTimetable(place)

	score += scoreCityProximity(place, referencePoint)

	return generate_route_dto.Place{Place: place, BasicScore: score}
}

func matchInterests(tripInterests, interests []domain.Interest) float64 {
	counter := 0.0

	for _, interest := range interests {
		if slices.Contains(tripInterests, interest) {
			counter += 1
		}
	}

	return counter
}

func isDescriptionFull(place domain.Place) float64 {
	counter := 0.0

	if place.Phone != nil {
		counter += 5
	}

	if place.WebsiteURL != nil {
		counter += 5
	}

	return counter
}

func confidenceInTimetable(place domain.Place) float64 {
	switch place.OpeningHoursStatus {
	case domain.OpeningHoursStatusKnown, domain.OpeningHoursStatusUnrestricted:
		return 10
	}

	return 0
}
