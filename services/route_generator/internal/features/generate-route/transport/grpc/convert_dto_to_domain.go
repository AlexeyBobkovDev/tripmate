package transport_grpc_generate_route

import (
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	route_generator_common_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/common/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

// convertMealRequirementsDTOToDomain maps meal requirements, formatting the
// protobuf window times as UTC HH:MM and mapping unknown meal types to the empty
// value.
func convertMealRequirementsDTOToDomain(mealRequirements []*route_generator_common_v1.MealRequirement) []domain.MealRequirement {
	mealRequirementTypes := map[route_generator_common_v1.MealType]domain.MealType{
		route_generator_common_v1.MealType_MEAL_TYPE_BREAKFAST: domain.MealBreakfast,
		route_generator_common_v1.MealType_MEAL_TYPE_LUNCH:     domain.MealLunch,
		route_generator_common_v1.MealType_MEAL_TYPE_DINNER:    domain.MealDinner,
	}
	convertedMealRequirements := make([]domain.MealRequirement, len(mealRequirements))
	for ind, mealRequirement := range mealRequirements {
		if mealRequirement == nil {
			convertedMealRequirements[ind] = domain.MealRequirement{}
			continue
		}
		mealRequirementType, _ := mealRequirementTypes[mealRequirement.Type]
		convertedMealRequirements[ind] = domain.MealRequirement{
			Type: mealRequirementType,
			Window: domain.TimeWindow{
				Start: timestampToLocalTime(mealRequirement.StartTime),
				End:   timestampToLocalTime(mealRequirement.EndTime),
			},
			Duration: durationOrZero(mealRequirement.Duration),
			Budget:   convertBudgetDTOToDomain(mealRequirement.Budget),
		}
	}
	return convertedMealRequirements
}

// convertDailyScheduleDTOToDomain maps the protobuf timestamps to HH:MM
// wall-clock times in UTC.
func convertDailyScheduleDTOToDomain(dailySchedule *route_generator_common_v1.DailySchedule) domain.DailySchedule {
	if dailySchedule == nil {
		return domain.DailySchedule{}
	}
	return domain.DailySchedule{
		StartTime: timestampToLocalTime(dailySchedule.StartTime),
		EndTime:   timestampToLocalTime(dailySchedule.EndTime),
	}
}

func timestampToLocalTime(timestamp *timestamppb.Timestamp) domain.LocalTime {
	if timestamp == nil {
		return ""
	}
	return domain.LocalTime(timestamp.AsTime().UTC().Format("15:04"))
}

func durationOrZero(duration *durationpb.Duration) time.Duration {
	if duration == nil {
		return 0
	}
	return duration.AsDuration()
}

// convertTripDTOToDomain maps a GenerateRouteRequest to a domain trip, taking
// the protobuf timestamps as they are.
func convertTripDTOToDomain(trip *route_generator_api_v1.GenerateRouteRequest) *domain.Trip {
	return &domain.Trip{
		Name:             trip.Name,
		PlanningArea:     trip.PlanningArea,
		StartCoordinates: convertStartCoordinatesDTOToDomain(trip.StartCoordinates),
		StartDate:        trip.StartDate.AsTime(),
		EndDate:          trip.EndDate.AsTime(),
		DailySchedule:    convertDailyScheduleDTOToDomain(trip.DailySchedule),
		MealRequirements: convertMealRequirementsDTOToDomain(trip.MealRequirements),
		Budget:           convertBudgetDTOToDomain(trip.Budget),
		Interests:        convertInterestsDTOToDomain(trip.Interests),
		TimeZone:         trip.TimeZone,
	}
}

func convertStartCoordinatesDTOToDomain(startCoordinates *route_generator_common_v1.Coordinates) domain.Coordinates {
	if startCoordinates == nil {
		return domain.Coordinates{}
	}
	return domain.Coordinates{
		Latitude:  startCoordinates.Latitude,
		Longitude: startCoordinates.Longitude,
	}
}

func convertBudgetDTOToDomain(budget *route_generator_common_v1.Money) domain.Money {
	if budget == nil {
		return domain.Money{}
	}
	return domain.Money{
		AmountMinorUnits: budget.AmountMinorUnits,
		Currency:         budget.Currency,
	}
}

// convertInterestsDTOToDomain maps interest enums, leaving unknown values empty.
func convertInterestsDTOToDomain(interests []route_generator_api_v1.Interest) []domain.Interest {
	mapInterestDTOToDomain := map[route_generator_api_v1.Interest]domain.Interest{
		route_generator_api_v1.Interest_INTEREST_HISTORY:      domain.InterestHistory,
		route_generator_api_v1.Interest_INTEREST_NATURE:       domain.InterestNature,
		route_generator_api_v1.Interest_INTEREST_FOOD:         domain.InterestFood,
		route_generator_api_v1.Interest_INTEREST_ARCHITECTURE: domain.InterestArchitecture,
	}
	convertedInterests := make([]domain.Interest, len(interests))
	for ind, interest := range interests {
		mappedInterest := mapInterestDTOToDomain[interest]
		convertedInterests[ind] = mappedInterest
	}

	return convertedInterests
}
