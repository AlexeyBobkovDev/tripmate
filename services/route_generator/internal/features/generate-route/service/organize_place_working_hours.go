package generate_route_service

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

func organizePlacesWorkingHours(
	trip *domain.Trip,
	places []generate_route_dto.PlaceRecord,
) ([]domain.Place, error) {
	organizedPlaces := make([]domain.Place, len(places))

	for placeInd, place := range places {
		workingHours, err := organizeWorkingHours(
			trip.StartDate,
			trip.EndDate,
			place.Schedule,
			place.Exceptions,
		)
		if err != nil {
			return nil, err
		}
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
			WorkingHours:         workingHours,
		}
	}

	return organizedPlaces, nil
}

func organizeWorkingHours(
	startDate time.Time,
	endDate time.Time,
	schedule []generate_route_dto.Schedule,
	exceptions []generate_route_dto.Exception,
) ([]domain.WorkingHours, error) {
	// pp.Println(exceptions)
	exceptionsOpeningHoursByDay := make(map[time.Time][]domain.OpeningHours)
	for _, exception := range exceptions {
		// pp.Println(exception)
		exceptionsOpeningHoursByDay[exception.ExceptionDate] = append(exceptionsOpeningHoursByDay[exception.ExceptionDate], exception.OpeningHours)
	}

	// pp.Println(exceptionsOpeningHoursByDay)

	openingHoursByDay := make(map[int][]domain.OpeningHours)
	for _, openingHour := range schedule {
		openingHoursByDay[openingHour.WeekDayNumber] = append(openingHoursByDay[openingHour.WeekDayNumber], openingHour.OpeningHours)
	}

	// pp.Println(openingHoursByDay)

	openingHoursMap := map[time.Time][]domain.OpeningHours{}
	for date := startDate; date.Before(endDate); date = date.Add(24 * time.Hour) {
		openingHoursMap[date] = []domain.OpeningHours{}
	}

	for date := range openingHoursMap {
		if exception, ok := exceptionsOpeningHoursByDay[time.Now()]; ok {
			openingHoursMap[date] = exception
			continue
		}

		if openingHour, ok := openingHoursByDay[int(date.Weekday())]; ok {
			openingHoursMap[date] = openingHour
			continue
		}
		return nil, core_errors.ErrInvalidWorkingHoursData
	}

	workingHours := make([]domain.WorkingHours, 0, len(openingHoursMap))
	for date, openingHours := range openingHoursMap {
		for _, openingHour := range openingHours {
			workingHours = append(workingHours, domain.WorkingHours{
				Date:         date,
				OpeningHours: openingHour,
			})
		}
	}

	// pp.Println(workingHours)

	return workingHours, nil
}
