package generate_route_postgres_repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/k0kubun/pp/v3"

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
	status
FROM route_generator.places p
JOIN route_generator.cities c ON p.city_id = c.id
WHERE c.name = $1 AND
	p.status = 'active' AND
	interests && $2::TEXT[];
`

const queryGetOpeningHours = `
SELECT day_of_week,
       opens_at,
       closes_at
FROM route_generator.place_opening_hours
WHERE place_id = $1
  AND is_closed = FALSE;
`

const queryGetOpeningHoursExceptions = `
SELECT e.exception_date,
       ei.opens_at,
       ei.closes_at
FROM route_generator.place_opening_hour_exceptions e
         JOIN route_generator.place_opening_hour_exception_intervals ei ON e.id = ei.exception_id
WHERE place_id = $1
  AND is_closed = FALSE
  AND e.exception_date = $2;
`

func (r *GenerateRouteRepository) FindCandidates(
	ctx context.Context,
	criteria generate_route_service.FindCandidatesCriteria,
) ([]generate_route_dto.PlaceRecord, error) {
	var places []generate_route_dto.PlaceRecord

	rows, err := r.pool.Query(
		ctx,
		queryGetPlaces,
		criteria.CityName,
		criteria.Interests,
	)
	if err != nil {
		return nil, fmt.Errorf("get places: %w", err)
	}
	defer rows.Close()

	// pp.Println("Get rows")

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
		); err != nil {
			return nil, fmt.Errorf("scan places: %w", err)
		}
		places = append(places, routePlace)

		// pp.Println(routePlace)
	}
	if err := rows.Err(); err != nil && err != pgx.ErrNoRows {
		return nil, fmt.Errorf("failed to scan rows: %w", err)
	}

	// pp.Println(places)

	for ind, place := range places {
		openingHours, err := getOpeningHours(ctx, r.pool, place.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan openingHours: %w", err)
		}
		places[ind].Schedule = openingHours
		// pp.Println(openingHours)

		openingHoursException, err := getOpeningHoursExceptions(ctx, r.pool, place.ID, criteria.Date)
		if err != nil {
			return nil, fmt.Errorf("failed to scan openingHoursException: %w", err)
		}
		places[ind].Exceptions = openingHoursException
		// pp.Println(openingHoursException)
	}

	// pp.Println(places)

	return places, nil
}

func getOpeningHours(
	ctx context.Context,
	repository core_postgres_pool.Pool,
	placeID int,
) ([]generate_route_dto.Schedule, error) {
	var openingHours []generate_route_dto.Schedule
	rows, err := repository.Query(
		ctx,
		queryGetOpeningHours,
		placeID,
	)
	if err != nil {
		return []generate_route_dto.Schedule{}, fmt.Errorf("fetch opening hours: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var schedule generate_route_dto.Schedule
		if err := rows.Scan(
			&schedule.WeekDayNumber,
			&schedule.OpensAt,
			&schedule.ClosesAt,
		); err != nil {
			return []generate_route_dto.Schedule{}, fmt.Errorf("scan opening hours: %w", err)
		}
		openingHours = append(openingHours, schedule)
	}
	if err := rows.Err(); err != nil && err != pgx.ErrNoRows {
		return nil, fmt.Errorf("failed to scan openingHours: %w", err)
	}

	return openingHours, nil
}

func getOpeningHoursExceptions(
	ctx context.Context,
	repository core_postgres_pool.Pool,
	placeID int,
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
		return []generate_route_dto.Exception{}, fmt.Errorf("fetch opening hours: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var exception generate_route_dto.Exception
		if err := rows.Scan(
			&exception.ExceptionDate,
			&exception.OpensAt,
			&exception.ClosesAt,
		); err != nil {
			return []generate_route_dto.Exception{}, fmt.Errorf("scan opening hours: %w", err)
		}
		openingHoursException = append(openingHoursException, exception)
	}
	if err := rows.Err(); err != nil && err != pgx.ErrNoRows {
		return nil, fmt.Errorf("failed to scan openingHoursException: %w", err)
	}

	pp.Println(openingHoursException)

	return openingHoursException, nil
}
