package routes_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
)

var errStopIDMappingMissing = errors.New("stop id mapping is missing")

// finishRouteTx commits tx when err is nil and rolls it back otherwise,
// joining a rollback failure with err.
func finishRouteTx(ctx context.Context, tx core_postgres_pool.Tx, err error) error {
	if err != nil {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
			return errors.Join(err, rollbackErr)
		}
		return err
	}

	return tx.Commit(ctx)
}

const createRouteQuery = `
INSERT INTO app.routes (
	trip_id,
	trip_version,
	status
)
VALUES($1, $2, $3)
RETURNING
	id,
	trip_id,
	trip_version,
	version,
	status,
	created_at,
	updated_at;
`

const createRouteDayQuery = `
INSERT INTO app.route_days (
	route_id,
	date,
	day_number
)
VALUES($1, $2, $3)
RETURNING
	id,
	date,
	day_number;
`

const createRouteStopQuery = `
INSERT INTO app.route_stops (
	route_day_id,
	place_id,
	position,
	name,
	description,
	categories,
	interests,
	address,
	website_url,
	phone,
	visit_duration_minutes,
	opening_hours_status,
	latitude,
	longitude,
	arrival_time,
	departure_time
)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING
	id,
	place_id,
	position,
	name,
	description,
	categories,
	interests,
	address,
	website_url,
	phone,
	visit_duration_minutes,
	opening_hours_status,
	latitude,
	longitude,
	arrival_time,
	departure_time;
`

const createRouteLegQuery = `
INSERT INTO app.route_legs (
	route_day_id,
	from_stop_id,
	to_stop_id,
	travel_mode,
	distance,
	duration
)
VALUES($1, $2, $3, $4, $5, $6)
RETURNING
	id,
	from_stop_id,
	to_stop_id,
	travel_mode,
	distance,
	duration;
`

const createOpeningHoursQuery = `
INSERT INTO app.opening_hours (
	route_stop_id,
	opens_at,
	closes_at,
	is_closed
)
VALUES($1, $2, $3, $4)
RETURNING opens_at,
	closes_at,
	is_closed;
`

// CreateRoute persists a generated route for trip in one transaction, creating
// its days, stops, opening hours, and legs. It returns the stored route with
// assigned IDs. The transaction is committed on success and rolled back on
// error; ctx is bounded by the pool's operation timeout.
func (r *RoutesRepository) CreateRoute(
	ctx context.Context,
	ownerID int64,
	trip *domain.Trip,
	generatedRoute *domain.RouteCreate,
) (route *domain.Route, err error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}
	defer func() {
		err = finishRouteTx(ctx, tx, err)
		if err != nil {
			route = nil
		}
	}()

	var routeResponse domain.Route

	if err := tx.QueryRow(
		ctx,
		createRouteQuery,
		trip.ID,
		trip.Version,
		generatedRoute.Status,
	).Scan(
		&routeResponse.ID,
		&routeResponse.TripID,
		&routeResponse.TripVersion,
		&routeResponse.Version,
		&routeResponse.Status,
		&routeResponse.CreatedAt,
		&routeResponse.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("failed to create route: %w", err)
	}

	for day_ind, day := range generatedRoute.Days {
		routeResponse.Days = append(routeResponse.Days, domain.RouteDay{})
		if err := tx.QueryRow(
			ctx,
			createRouteDayQuery,
			routeResponse.ID,
			day.Date,
			day.DayNumber,
		).Scan(
			&routeResponse.Days[day_ind].ID,
			&routeResponse.Days[day_ind].Date,
			&routeResponse.Days[day_ind].DayNumber,
		); err != nil {
			return nil, fmt.Errorf("failed to create route day: %w", err)
		}

		// Legs from the generator reference stops by position, so map each
		// position to the database ID assigned above.
		mapStopIDInTripToStopIDInDB := map[int64]int64{}

		for stop_ind, stop := range day.Stops {
			routeResponse.Days[day_ind].Stops = append(routeResponse.Days[day_ind].Stops, domain.RouteStop{})

			if err := tx.QueryRow(
				ctx,
				createRouteStopQuery,
				routeResponse.Days[day_ind].ID,
				stop.PlaceID,
				stop.Position,
				stop.Name,
				stop.Description,
				stop.Categories,
				stop.Interests,
				stop.Address,
				stop.WebsiteURL,
				stop.Phone,
				stop.VisitDurationMinutes,
				stop.OpeningHoursStatus,
				stop.Coordinates.Latitude,
				stop.Coordinates.Longitude,
				stop.ArrivalTime,
				stop.DepartureTime,
			).Scan(
				&routeResponse.Days[day_ind].Stops[stop_ind].ID,
				&routeResponse.Days[day_ind].Stops[stop_ind].PlaceID,
				&routeResponse.Days[day_ind].Stops[stop_ind].Position,
				&routeResponse.Days[day_ind].Stops[stop_ind].Name,
				&routeResponse.Days[day_ind].Stops[stop_ind].Description,
				&routeResponse.Days[day_ind].Stops[stop_ind].Categories,
				&routeResponse.Days[day_ind].Stops[stop_ind].Interests,
				&routeResponse.Days[day_ind].Stops[stop_ind].Address,
				&routeResponse.Days[day_ind].Stops[stop_ind].WebsiteURL,
				&routeResponse.Days[day_ind].Stops[stop_ind].Phone,
				&routeResponse.Days[day_ind].Stops[stop_ind].VisitDurationMinutes,
				&routeResponse.Days[day_ind].Stops[stop_ind].OpeningHoursStatus,
				&routeResponse.Days[day_ind].Stops[stop_ind].Coordinates.Latitude,
				&routeResponse.Days[day_ind].Stops[stop_ind].Coordinates.Longitude,
				&routeResponse.Days[day_ind].Stops[stop_ind].ArrivalTime,
				&routeResponse.Days[day_ind].Stops[stop_ind].DepartureTime,
			); err != nil {
				return nil, fmt.Errorf("failed to create route stop: %w", err)
			}
			mapStopIDInTripToStopIDInDB[int64(generatedRoute.Days[day_ind].Stops[stop_ind].Position)] = routeResponse.Days[day_ind].Stops[stop_ind].ID

			for _, openingHour := range stop.WorkingHours {
				var scannedOpeningHour domain.WorkingHours

				if err := tx.QueryRow(
					ctx,
					createOpeningHoursQuery,
					routeResponse.Days[day_ind].Stops[stop_ind].ID,
					openingHour.OpensAt,
					openingHour.ClosesAt,
					openingHour.IsClosed,
				).Scan(
					&scannedOpeningHour.OpensAt,
					&scannedOpeningHour.ClosesAt,
					&scannedOpeningHour.IsClosed,
				); err != nil {
					return nil, fmt.Errorf("failed to insert opening hours: %w", err)
				}
				scannedOpeningHour.Status = routeResponse.Days[day_ind].Stops[stop_ind].OpeningHoursStatus
				scannedOpeningHour.Date = routeResponse.Days[day_ind].Date
				routeResponse.Days[day_ind].Stops[stop_ind].WorkingHours = append(routeResponse.Days[day_ind].Stops[stop_ind].WorkingHours, scannedOpeningHour)
			}
		}

		for leg_ind, leg := range day.Legs {
			routeResponse.Days[day_ind].Legs = append(routeResponse.Days[day_ind].Legs, domain.RouteLeg{})

			var durationSeconds int64
			legFromStopID, ok := mapStopIDInTripToStopIDInDB[leg.FromStopID]
			if !ok {
				return nil, fmt.Errorf(
					"create route leg %d: from stop position %d: %w",
					leg_ind,
					leg.FromStopID,
					errStopIDMappingMissing,
				)
			}
			legToStopID, ok := mapStopIDInTripToStopIDInDB[leg.ToStopID]
			if !ok {
				return nil, fmt.Errorf(
					"create route leg %d: to stop position %d: %w",
					leg_ind,
					leg.ToStopID,
					errStopIDMappingMissing,
				)
			}

			if err := tx.QueryRow(
				ctx,
				createRouteLegQuery,
				routeResponse.Days[day_ind].ID,
				legFromStopID,
				legToStopID,
				leg.TravelMode,
				leg.Distance,
				durationToSeconds(leg.Duration),
			).Scan(
				&routeResponse.Days[day_ind].Legs[leg_ind].ID,
				&routeResponse.Days[day_ind].Legs[leg_ind].FromStopID,
				&routeResponse.Days[day_ind].Legs[leg_ind].ToStopID,
				&routeResponse.Days[day_ind].Legs[leg_ind].TravelMode,
				&routeResponse.Days[day_ind].Legs[leg_ind].Distance,
				&durationSeconds,
			); err != nil {
				return nil, fmt.Errorf("failed to create route leg: %w", err)
			}
			routeResponse.Days[day_ind].Legs[leg_ind].Duration = durationFromSeconds(durationSeconds)
		}
	}
	return &routeResponse, nil
}
