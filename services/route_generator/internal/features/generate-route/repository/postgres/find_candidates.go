package generate_route_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
	generate_route_service "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/service"
)

const queryGetPlaces = `
SELECT p.id,
	c.name,
	p.name,
	description,
	place_type,
	categories,
	interests,
	ST_X(location::geometry) AS longitude,
	ST_Y(location::geometry) AS latitude,
	address,
	website_url,
	phone,
	visit_duration_minutes,
	status,
	opening_hours_status
FROM route_generator.places p
JOIN route_generator.cities c ON p.city_id = c.id
WHERE c.name = $1 AND
	p.status = 'active' AND
	interests && $2::route_generator.place_interest[];
`

const minutesPerDay = 24 * 60

const queryGetOpeningHours = `
SELECT day_of_week,
       opens_at,
       closes_at,
	   is_closed
FROM route_generator.place_opening_hours
WHERE place_id = $1;
`

const queryGetOpeningHoursExceptions = `
SELECT e.exception_date,
       ei.opens_at,
       ei.closes_at,
	   e.is_closed
FROM route_generator.place_opening_hour_exceptions e
LEFT JOIN route_generator.place_opening_hour_exception_intervals ei ON e.id = ei.exception_id
WHERE place_id = $1
  AND e.exception_date = $2;
`

// FindCandidates loads active places in the criteria city matching any of the
// criteria interests, together with their opening hours and the exceptions for
// criteria.Date. Database errors are wrapped with context.
func (r *GenerateRouteRepository) FindCandidates(
	ctx context.Context,
	criteria generate_route_service.FindCandidatesCriteria,
) ([]generate_route_dto.PlaceRecord, error) {
	ctxDB, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var places []generate_route_dto.PlaceRecord

	rows, err := r.pool.Query(
		ctxDB,
		queryGetPlaces,
		criteria.CityName,
		criteria.Interests,
	)
	if err != nil {
		return nil, fmt.Errorf("query candidate places: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var routePlace generate_route_dto.PlaceRecord
		if err := rows.Scan(
			&routePlace.ID,
			&routePlace.CityName,
			&routePlace.Name,
			&routePlace.Description,
			&routePlace.PlaceType,
			&routePlace.Categories,
			&routePlace.Interests,
			&routePlace.Longitude,
			&routePlace.Latitude,
			&routePlace.Address,
			&routePlace.WebsiteURL,
			&routePlace.Phone,
			&routePlace.VisitDurationMinutes,
			&routePlace.Status,
			&routePlace.OpeningHoursStatus,
		); err != nil {
			return nil, fmt.Errorf("scan candidate place: %w", err)
		}
		places = append(places, routePlace)
	}
	if err := rows.Err(); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("iterate candidate places: %w", err)
	}

	for ind, place := range places {
		openingHours, err := getOpeningHours(ctxDB, r.pool, place.ID)
		if err != nil {
			return nil, fmt.Errorf("get opening hours for place %d: %w", place.ID, err)
		}
		places[ind].Schedule = openingHours

		openingHoursException, err := getOpeningHoursExceptions(ctxDB, r.pool, place.ID, criteria.Date)
		if err != nil {
			return nil, fmt.Errorf("get opening hours exceptions for place %d: %w", place.ID, err)
		}
		places[ind].Exceptions = openingHoursException
	}

	return places, nil
}

// getOpeningHours loads the weekly opening hours of a place.
func getOpeningHours(
	ctx context.Context,
	repository core_postgres_pool.Pool,
	placeID int64,
) ([]generate_route_dto.Schedule, error) {
	var openingHours []generate_route_dto.Schedule
	rows, err := repository.Query(
		ctx,
		queryGetOpeningHours,
		placeID,
	)
	if err != nil {
		return []generate_route_dto.Schedule{}, fmt.Errorf("query opening hours for place %d: %w", placeID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var schedule generate_route_dto.Schedule
		if err := rows.Scan(
			&schedule.WeekDayNumber,
			&schedule.OpensAt,
			&schedule.ClosesAt,
			&schedule.IsClosed,
		); err != nil {
			return []generate_route_dto.Schedule{}, fmt.Errorf("scan opening hours: %w", err)
		}
		// place_opening_hours stores minutes since the start of the week
		// (day_of_week 1 = Monday), while the schedule contract expects
		// minutes from midnight of the corresponding day.
		dayOffsetMinutes := (schedule.WeekDayNumber - 1) * minutesPerDay
		if schedule.OpensAt != nil {
			opensAt := *schedule.OpensAt - dayOffsetMinutes
			schedule.OpensAt = &opensAt
		}
		if schedule.ClosesAt != nil {
			closesAt := *schedule.ClosesAt - dayOffsetMinutes
			schedule.ClosesAt = &closesAt
		}
		openingHours = append(openingHours, schedule)
	}
	if err := rows.Err(); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("iterate opening hours: %w", err)
	}

	return openingHours, nil
}

// getOpeningHoursExceptions loads the opening-hours exceptions of a place for date.
func getOpeningHoursExceptions(
	ctx context.Context,
	repository core_postgres_pool.Pool,
	placeID int64,
	date time.Time,
) ([]generate_route_dto.Exception, error) {
	openingHoursException := make([]generate_route_dto.Exception, 0, 1)
	rows, err := repository.Query(
		ctx,
		queryGetOpeningHoursExceptions,
		placeID,
		date,
	)
	if err != nil {
		return []generate_route_dto.Exception{}, fmt.Errorf("query opening hours exceptions for place %d: %w", placeID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var exception generate_route_dto.Exception
		if err := rows.Scan(
			&exception.ExceptionDate,
			&exception.OpensAt,
			&exception.ClosesAt,
			&exception.IsClosed,
		); err != nil {
			return []generate_route_dto.Exception{}, fmt.Errorf("scan opening hours exception: %w", err)
		}
		openingHoursException = append(openingHoursException, exception)
	}
	if err := rows.Err(); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("iterate opening hours exceptions: %w", err)
	}

	return openingHoursException, nil
}
