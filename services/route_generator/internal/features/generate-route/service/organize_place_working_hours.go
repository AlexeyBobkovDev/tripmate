package generate_route_service

import (
	"fmt"
	"sort"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

// organizePlacesWorkingHours converts repository place records into domain
// places, resolving working hours according to each place's OpeningHoursStatus.
// It returns ErrUnsupportedOpeningHoursStatus for statuses outside the domain enum.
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
			OpeningHoursStatus:   place.OpeningHoursStatus,
			Status:               place.Status,
		}
		switch place.OpeningHoursStatus {
		case domain.OpeningHoursStatusUnrestricted, domain.OpeningHoursStatusUnknown:
			organizedPlaces[placeInd].WorkingHours = []domain.WorkingHours{}
		case domain.OpeningHoursStatusKnown:
			workingHours, err := organizeWorkingHours(
				trip.StartDate,
				trip.EndDate,
				place.Schedule,
				place.Exceptions,
			)
			if err != nil {
				return nil, err
			}
			organizedPlaces[placeInd].WorkingHours = workingHours
		default:
			return nil, core_errors.ErrUnsupportedOpeningHoursStatus
		}
	}

	return organizedPlaces, nil
}

// organizeWorkingHours expands the weekly schedule and date exceptions into
// concrete working hours for every day from startDate to endDate inclusive. It
// returns ErrInvalidWorkingHoursData when a day has neither an exception nor a
// schedule entry.
func organizeWorkingHours(
	startDate time.Time,
	endDate time.Time,
	schedule []generate_route_dto.Schedule,
	exceptions []generate_route_dto.Exception,
) ([]domain.WorkingHours, error) {
	location := startDate.Location()

	exceptionsOpeningHoursByDay := map[int][]domain.OpeningHours{}
	for _, exception := range exceptions {
		if err := exception.Validate(); err != nil {
			return nil, core_errors.ErrInvalidWorkingHoursData
		}
		exceptionDate := exception.ExceptionDate
		key := dateToKey(exceptionDate)
		exceptionsOpeningHoursByDay[key] = append(exceptionsOpeningHoursByDay[key], exception.OpeningHours)
	}

	openingHoursByDay := map[int][]domain.OpeningHours{}
	for _, openingHour := range schedule {
		openingHoursByDay[openingHour.WeekDayNumber-1] = append(openingHoursByDay[openingHour.WeekDayNumber-1], openingHour.OpeningHours)
	}

	openingHoursMap := map[int][]domain.OpeningHours{}
	startDay := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, location)
	endDay := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, endDate.Location())
	for date := startDay; !date.After(endDay); date = date.AddDate(0, 0, 1) {
		key := dateToKey(date)
		openingHoursMap[key] = []domain.OpeningHours{}
	}

	for date := range openingHoursMap {
		if exception, ok := exceptionsOpeningHoursByDay[date]; ok {
			openingHoursMap[date] = exception
			continue
		}

		// dateToKey stores the Monday-based weekday index in the last digit.
		if openingHour, ok := openingHoursByDay[date%10]; ok {
			openingHoursMap[date] = openingHour
			continue
		}
		return nil, core_errors.ErrInvalidWorkingHoursData
	}

	dates := make([]int, 0, len(openingHoursMap))
	for date := range openingHoursMap {
		dates = append(dates, date)
	}
	sort.Ints(dates)

	workingHours := make([]domain.WorkingHours, 0, len(openingHoursMap))
	for _, date := range dates {
		for _, openingHour := range openingHoursMap[date] {
			wh := domain.WorkingHours{
				Date:         keyToDate(date, location),
				OpeningHours: openingHour,
			}
			if err := wh.Validate(); err != nil {
				return nil, fmt.Errorf("validate working hours: %w", err)
			}
			workingHours = append(workingHours, wh)
		}
	}

	return workingHours, nil
}

// dateToKey encodes a date and its weekday as year*100000 + month*1000 + day*10 +
// Monday-based weekday index, for use as a map key.
func dateToKey(timestamp time.Time) int {
	y, m, d := timestamp.Date()
	weekDay := timestamp.Weekday()
	return y*100000 + int(m)*1000 + d*10 + (int(weekDay)+6)%7
}

// keyToDate decodes a key produced by dateToKey into midnight of that day in
// location, defaulting to UTC when location is nil.
func keyToDate(key int, location *time.Location) time.Time {
	y, m, d := key/100000%10000, key/1000%100, key/10%100
	if location == nil {
		location = time.UTC
	}
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, location)
}
