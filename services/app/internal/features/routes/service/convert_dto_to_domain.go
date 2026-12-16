package routes_service

import (
	"errors"
	"fmt"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	route_generator_common_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/common/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// errStopWithoutCoordinates is returned when a generated stop has no
// coordinates: a place without a location is useless to the product.
var errStopWithoutCoordinates = errors.New("route stop has no coordinates")

// routeDomainFromDTO converts the generator response into the domain route
// payload. It fails when a stop is missing its coordinates.
func routeDomainFromDTO(generatedRoute *route_generator_api_v1.GenerateRouteResponse) (*domain.RouteCreate, error) {
	days, err := daysDomainFromDTO(generatedRoute.Days)
	if err != nil {
		return nil, fmt.Errorf("convert route days: %w", err)
	}
	return &domain.RouteCreate{
		Status: statusDomainFromDTO(generatedRoute.Status),
		Days:   days,
	}, nil
}

func statusDomainFromDTO(status route_generator_api_v1.RouteStatus) domain.RouteStatus {
	mapStatus := map[route_generator_api_v1.RouteStatus]domain.RouteStatus{
		route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED: domain.RouteStatusGenerated,
		route_generator_api_v1.RouteStatus_ROUTE_STATUS_EDITED:    domain.RouteStatusEdited,
	}

	mappedStatus, _ := mapStatus[status]

	return mappedStatus
}

func daysDomainFromDTO(days []*route_generator_api_v1.RouteDay) ([]domain.RouteDay, error) {
	convertedDays := make([]domain.RouteDay, 0, len(days))
	for _, day := range days {
		if day == nil {
			continue
		}
		stops, err := stopsDomainFromDTO(day.Stops)
		if err != nil {
			return nil, fmt.Errorf("convert stops of day %d: %w", day.DayNumber, err)
		}
		convertedDay := domain.RouteDay{
			ID:        day.Id,
			Date:      day.Date.AsTime(),
			DayNumber: int(day.DayNumber),
			Stops:     stops,
			Legs:      legsDomainFromDTO(day.Legs),
		}
		convertedDays = append(convertedDays, convertedDay)
	}
	return convertedDays, nil
}

func legsDomainFromDTO(legs []*route_generator_api_v1.RouteLeg) []domain.RouteLeg {
	convertedDays := make([]domain.RouteLeg, 0, len(legs))
	for _, leg := range legs {
		if leg == nil {
			continue
		}
		convertedDay := domain.RouteLeg{
			ID:         leg.Id,
			FromStopID: leg.FromStopId,
			ToStopID:   leg.ToStopId,
			TravelMode: travelModeDTOToDomain(leg.TravelMode),
			Distance:   int(leg.Distance),
			Duration:   leg.Duration.AsDuration(),
		}
		convertedDays = append(convertedDays, convertedDay)
	}
	return convertedDays
}

func travelModeDTOToDomain(travelMode route_generator_api_v1.TravelMode) domain.TravelMode {
	mapTravelModes := map[route_generator_api_v1.TravelMode]domain.TravelMode{
		route_generator_api_v1.TravelMode_TRAVEL_MODE_WALKING: domain.TravelModeWalking,
		route_generator_api_v1.TravelMode_TRAVEL_MODE_CYCLING: domain.TravelModeCycling,
		route_generator_api_v1.TravelMode_TRAVEL_MODE_DRIVING: domain.TravelModeDriving,
		route_generator_api_v1.TravelMode_TRAVEL_MODE_TRANSIT: domain.TravelModeTransit,
	}
	mappedTravelMode, _ := mapTravelModes[travelMode]

	return mappedTravelMode
}

func stopsDomainFromDTO(stops []*route_generator_api_v1.RouteStop) ([]domain.RouteStop, error) {
	convertedDays := make([]domain.RouteStop, 0, len(stops))
	mapOpeningHoursStatusGRPCToDomain := map[route_generator_api_v1.OpeningHoursStatus]domain.OpeningHoursStatus{
		route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_KNOWN:        domain.OpeningHoursStatusKnown,
		route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_UNRESTRICTED: domain.OpeningHoursStatusUnrestricted,
		route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_UNKNOWN:      domain.OpeningHoursStatusUnknown,
	}
	for _, stop := range stops {
		if stop == nil {
			continue
		}
		if stop.Coordinates == nil {
			return nil, fmt.Errorf("convert stop %d %q: %w", stop.PlaceId, stop.Name, errStopWithoutCoordinates)
		}
		openingHoursStatus, _ := mapOpeningHoursStatusGRPCToDomain[stop.OpeningHoursStatus]

		convertedDay := domain.RouteStop{
			PlaceID:              stop.PlaceId,
			Position:             int(stop.Position),
			Name:                 stop.Name,
			Description:          stop.Description,
			Categories:           categoriesDomainFromDTO(stop.Categories),
			Interests:            interestsDomainFromDTO(stop.Interests),
			Address:              stop.Address,
			WebsiteURL:           stop.WebsiteUrl,
			Phone:                stop.Phone,
			VisitDurationMinutes: int(stop.VisitDurationMinutes),
			OpeningHoursStatus:   openingHoursStatus,
			WorkingHours:         workingHoursDomainFromDTO(stop.WorkingHours),
			Coordinates: domain.Coordinates{
				Latitude:  stop.Coordinates.Latitude,
				Longitude: stop.Coordinates.Longitude,
			},
			ArrivalTime:   stop.ArrivalTime.AsTime(),
			DepartureTime: stop.DepartureTime.AsTime(),
		}
		convertedDays = append(convertedDays, convertedDay)
	}
	return convertedDays, nil
}

func interestsDomainFromDTO(interests []route_generator_api_v1.Interest) []domain.Interest {
	mapInterests := map[route_generator_api_v1.Interest]domain.Interest{
		route_generator_api_v1.Interest_INTEREST_HISTORY:      domain.InterestHistory,
		route_generator_api_v1.Interest_INTEREST_NATURE:       domain.InterestNature,
		route_generator_api_v1.Interest_INTEREST_FOOD:         domain.InterestFood,
		route_generator_api_v1.Interest_INTEREST_ARCHITECTURE: domain.InterestArchitecture,
	}
	convertedInterests := make([]domain.Interest, len(interests))
	for ind, interest := range interests {
		mappedInterest, _ := mapInterests[interest]
		convertedInterests[ind] = mappedInterest
	}
	return convertedInterests
}

func categoriesDomainFromDTO(categories []route_generator_api_v1.Category) []domain.Category {
	mapCategories := map[route_generator_api_v1.Category]domain.Category{
		route_generator_api_v1.Category_CATEGORY_MUSEUM:        domain.CategoryMuseum,
		route_generator_api_v1.Category_CATEGORY_ART_GALLERY:   domain.CategoryArtGallery,
		route_generator_api_v1.Category_CATEGORY_THEATER:       domain.CategoryTheater,
		route_generator_api_v1.Category_CATEGORY_CINEMA:        domain.CategoryCinema,
		route_generator_api_v1.Category_CATEGORY_MONUMENT:      domain.CategoryMonument,
		route_generator_api_v1.Category_CATEGORY_HISTORICAL:    domain.CategoryHistorical,
		route_generator_api_v1.Category_CATEGORY_RELIGIOUS:     domain.CategoryReligious,
		route_generator_api_v1.Category_CATEGORY_PARK:          domain.CategoryPark,
		route_generator_api_v1.Category_CATEGORY_GARDEN:        domain.CategoryGarden,
		route_generator_api_v1.Category_CATEGORY_SQUARE:        domain.CategorySquare,
		route_generator_api_v1.Category_CATEGORY_STREET:        domain.CategoryStreet,
		route_generator_api_v1.Category_CATEGORY_ARCHITECTURE:  domain.CategoryArchitecture,
		route_generator_api_v1.Category_CATEGORY_OBSERVATION:   domain.CategoryObservation,
		route_generator_api_v1.Category_CATEGORY_ENTERTAINMENT: domain.CategoryEntertainment,
		route_generator_api_v1.Category_CATEGORY_RESTAURANT:    domain.CategoryRestaurant,
		route_generator_api_v1.Category_CATEGORY_CAFE:          domain.CategoryCafe,
		route_generator_api_v1.Category_CATEGORY_BAR:           domain.CategoryBar,
		route_generator_api_v1.Category_CATEGORY_SHOPPING:      domain.CategoryShopping,
		route_generator_api_v1.Category_CATEGORY_MARKET:        domain.CategoryMarket,
		route_generator_api_v1.Category_CATEGORY_NATURE:        domain.CategoryNature,
		route_generator_api_v1.Category_CATEGORY_ZOO:           domain.CategoryZoo,
		route_generator_api_v1.Category_CATEGORY_AQUARIUM:      domain.CategoryAquarium,
		route_generator_api_v1.Category_CATEGORY_SPORTS:        domain.CategorySports,
		route_generator_api_v1.Category_CATEGORY_EVENT_VENUE:   domain.CategoryEventVenue,
	}
	convertedCategories := make([]domain.Category, len(categories))
	for ind, category := range categories {
		mappedCategory, _ := mapCategories[category]
		convertedCategories[ind] = mappedCategory
	}
	return convertedCategories
}

func workingHoursDomainFromDTO(workingHours []*route_generator_common_v1.WorkingHours) []domain.WorkingHours {
	convertedOpeningHours := make([]domain.WorkingHours, 0, len(workingHours))
	for ind, wh := range workingHours {
		if wh == nil {
			continue
		}

		switch {
		case wh.IsClosed:
			convertedOpeningHour := domain.WorkingHours{
				Date:     wh.Date.AsTime(),
				IsClosed: true,
			}
			convertedOpeningHours = append(convertedOpeningHours, convertedOpeningHour)
		case workingHours[ind].OpensAt != nil && wh.ClosesAt != nil:
			convertedOpeningHour := domain.WorkingHours{
				Date:     wh.Date.AsTime(),
				OpensAt:  new(int(*wh.OpensAt)),
				ClosesAt: new(int(*wh.ClosesAt)),
			}
			convertedOpeningHours = append(convertedOpeningHours, convertedOpeningHour)
		}
	}
	return convertedOpeningHours
}
