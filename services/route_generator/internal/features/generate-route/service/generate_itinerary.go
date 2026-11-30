package generate_route_service

import (
	"context"
	"time"

	core_consts "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/consts"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

func generateItinerary(
	ctx context.Context,
	trip *domain.Trip,
	places []domain.Place,
) (*domain.Route, error) {
	date, err := time.Parse("2006-01-02", trip.StartDate.Format(core_consts.Layout))
	if err != nil {
		return nil, err
	}

	var routeStops []domain.RouteStop
	for ind, place := range places {
		var openingHours []domain.OpeningHours
		for _, openHour := range place.WorkingHours {
			openingHours = append(openingHours, openHour.OpeningHours)
		}
		routeStops = append(routeStops, domain.RouteStop{
			PlaceID:              place.ID,
			Position:             ind + 1,
			Name:                 place.Name,
			Description:          place.Description,
			Categories:           place.Categories,
			Interests:            place.Interests,
			Address:              place.Address,
			WebsiteURL:           place.WebsiteURL,
			Phone:                place.Phone,
			VisitDurationMinutes: place.VisitDurationMinutes,
			Coordinates: domain.Coordinates{
				Latitude:  place.Latitude,
				Longitude: place.Longitude,
			},
			WorkingHours:  place.WorkingHours,
			ArrivalTime:   time.Now().Add(time.Duration(ind+1) * time.Hour),
			DepartureTime: time.Now().Add(time.Duration(ind+1) * time.Hour),
		})
	}
	route := &domain.Route{
		Status: domain.RouteStatusGenerated,
		Days: []domain.RouteDay{
			{
				ID:        1,
				Date:      date,
				DayNumber: 1,
				Stops:     routeStops,
				Legs: []domain.RouteLeg{
					{
						ID:         1,
						FromStopID: 1,
						ToStopID:   2,
						TravelMode: domain.TravelModeWalking,
						Distance:   1000,
						Duration:   7200 * time.Second,
					},
				},
			},
		},
	}
	return route, nil
}
