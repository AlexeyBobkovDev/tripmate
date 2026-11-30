package generate_route_service

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

func organizePlacesWorkingHours(
	trip *domain.Trip,
	places []generate_route_dto.PlaceRecord,
) ([]domain.Place, error) {
	organizedPlaces := make([]domain.Place, len(places))

	for placeInd, place := range places {
		organizedPlaces[placeInd] = domain.Place{
			ID:                   place.ID,
			CityName:             place.CityName,
			Name:                 place.Name,
			Description:          place.Description,
			PlaceType:            place.PlaceType,
			Categories:           place.Categories,
			Interests:            place.Interests,
			Latitude:             place.Latitude,
			Longitude:            place.Longitude,
			Address:              place.Address,
			WebsiteURL:           place.WebsiteURL,
			Phone:                place.Phone,
			VisitDurationMinutes: place.VisitDurationMinutes,
			Status:               place.Status,
			WorkingHours: organizeWorkingHours(
				trip.StartDate,
				trip.EndDate,
				place.Schedule,
				place.Exceptions,
			),
		}
	}

	return organizedPlaces, nil
}

func organizeWorkingHours(
	startDate time.Time,
	endDate time.Time,
	schedule []generate_route_dto.Schedule,
	exceptions []generate_route_dto.Exception,
) []domain.WorkingHours {
	tripDuration := int(endDate.Sub(startDate).Hours()) / 24
	workingHoursMap := make(map[time.Time][]domain.OpeningHours, tripDuration)

	dateToException := make(map[time.Time][]generate_route_dto.Exception)
	exceptionsOpeningHoursByDay := make(map[time.Time][]domain.OpeningHours)
	for _, exception := range exceptions {
		dateToException[exception.ExceptionDate] = append(dateToException[exception.ExceptionDate], exception)

		exceptionsOpeningHoursByDay[exception.ExceptionDate] = append(exceptionsOpeningHoursByDay[exception.ExceptionDate], exception.OpeningHours)
	}

	openingHoursByDay := make(map[int][]domain.OpeningHours)
	for _, openingHour := range schedule {
		openingHoursByDay[openingHour.WeekDayNumber] = append(openingHoursByDay[openingHour.WeekDayNumber], openingHour.OpeningHours)
	}

	for date := startDate; date.Before(endDate); date = date.Add(24 * time.Hour) {
		if _, ok := dateToException[date]; ok {
			exceptionOpeningHours, _ := exceptionsOpeningHoursByDay[date]
			workingHoursMap[date] = exceptionOpeningHours
			continue
		}
		openingHours, _ := openingHoursByDay[int(date.Weekday())]
		workingHoursMap[date] = openingHours
	}

	workingHours := make([]domain.WorkingHours, len(schedule))
	workingHoursInd := 0
	for date, openingHours := range workingHoursMap {
		for _, openingHour := range openingHours {
			workingHours[workingHoursInd] = domain.WorkingHours{
				Date:         date,
				OpeningHours: openingHour,
			}
			workingHoursInd++
		}
	}

	return workingHours
}
