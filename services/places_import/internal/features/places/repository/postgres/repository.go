// Package places_postgres_repository stores imported places in the
// route_generator PostgreSQL schema. It implements the repository interfaces
// of the service layer, including batch transactions, so the importer never
// depends on SQL details.
package places_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	places_service "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/service"
)

// DB is the subset of a PostgreSQL pool used by the repository.
// *pgxpool.Pool satisfies it directly.
type DB interface {
	// Begin starts a transaction that the caller must commit or roll back.
	Begin(ctx context.Context) (pgx.Tx, error)
	// Query runs a statement returning rows.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	// QueryRow runs a statement expected to return at most one row.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	// Exec runs a statement that returns no rows.
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Repository stores imported places in the route_generator schema.
type Repository struct {
	pool DB
	// tx, when set, is the transaction of an enclosing InBatch call: every
	// operation runs on it instead of the pool.
	tx pgx.Tx
	// OpTimeout bounds one repository operation including its transaction.
	// Zero disables the bound and uses the caller context as is.
	OpTimeout time.Duration
}

// New returns a repository backed by pool.
func New(pool DB) *Repository {
	return &Repository{pool: pool}
}

// Ensure the repository satisfies the interfaces the service consumes.
var (
	_ places_service.PlaceRepository = (*Repository)(nil)
	_ places_service.BatchRepository = (*Repository)(nil)
)

// opCtx bounds one repository operation with OpTimeout when it is set, so a
// hung query or lock wait cannot block the import forever.
func (r *Repository) opCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	if r.OpTimeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, r.OpTimeout)
}

// queryRow runs a statement on the batch transaction when one is active, or
// on the pool otherwise.
func (r *Repository) queryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if r.tx != nil {
		return r.tx.QueryRow(ctx, sql, args...)
	}
	return r.pool.QueryRow(ctx, sql, args...)
}

// exec runs a statement on the batch transaction when one is active, or on the
// pool otherwise.
func (r *Repository) exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if r.tx != nil {
		return r.tx.Exec(ctx, sql, args...)
	}
	return r.pool.Exec(ctx, sql, args...)
}

// InBatch runs fn with a repository bound to one database transaction, so a
// batch of operations commits or rolls back together. A nested call reuses the
// outer transaction.
func (r *Repository) InBatch(ctx context.Context, fn func(places_service.PlaceRepository) error) (err error) {
	if r.tx != nil {
		return fn(r)
	}
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin batch transaction: %w", err)
	}
	inner := &Repository{pool: r.pool, OpTimeout: r.OpTimeout, tx: tx}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
			return
		}
		err = tx.Commit(ctx)
	}()
	return fn(inner)
}

// CityID returns the id of the city, creating it when missing.
func (r *Repository) CityID(ctx context.Context, name string) (int64, error) {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	var id int64
	err := r.queryRow(ctx, `
INSERT INTO route_generator.cities (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
RETURNING id`, name).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert city %q: %w", name, err)
	}
	return id, nil
}

// FindSource returns the stored source row for an upstream identity together
// with the status of its place, or nil when the record has not been imported.
func (r *Repository) FindSource(
	ctx context.Context,
	provider, externalType string,
	externalID int64,
) (*places_service.StoredSource, error) {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	var (
		source places_service.StoredSource
		status string
	)
	err := r.queryRow(ctx, `
SELECT s.id, s.place_id, s.source_updated_at, p.status
FROM route_generator.place_sources AS s
JOIN route_generator.places AS p ON p.id = s.place_id
WHERE s.provider = $1 AND s.external_type = $2 AND s.external_id = $3`,
		provider, externalType, externalID,
	).Scan(&source.ID, &source.PlaceID, &source.UpdatedAt, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find source %s/%s/%d: %w", provider, externalType, externalID, err)
	}
	source.Status = domain.PlaceStatus(status)
	return &source, nil
}

// MatchPlaceByName returns the nearest place with the same name (ignoring case)
// within 150 meters of the coordinates in the city, or nil when none exists.
func (r *Repository) MatchPlaceByName(
	ctx context.Context,
	cityID int64,
	name string,
	coordinates domain.Coordinates,
) (*places_service.PlaceMatch, error) {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	var match places_service.PlaceMatch
	err := r.queryRow(ctx, `
SELECT id, name, ST_Y(location::geometry), ST_X(location::geometry)
FROM route_generator.places
WHERE city_id = $1
  AND LOWER(name) = LOWER($2)
  AND ST_DWithin(location, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, 150)
ORDER BY ST_Distance(location, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography)
LIMIT 1`, cityID, name, coordinates.Longitude, coordinates.Latitude).
		Scan(&match.PlaceID, &match.Name, &match.Latitude, &match.Longitude)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("match place %q by name: %w", name, err)
	}
	return &match, nil
}

// MatchPlaceByWebsite returns the place that already owns the website, or nil
// when it is free.
func (r *Repository) MatchPlaceByWebsite(
	ctx context.Context,
	website string,
) (*places_service.PlaceMatch, error) {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	var match places_service.PlaceMatch
	err := r.queryRow(ctx, `
SELECT id, name, ST_Y(location::geometry), ST_X(location::geometry)
FROM route_generator.places
WHERE website_url = $1
LIMIT 1`, website).Scan(&match.PlaceID, &match.Name, &match.Latitude, &match.Longitude)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("match place by website %q: %w", website, err)
	}
	match.ByWebsite = true
	return &match, nil
}

// WebsiteAvailable reports whether no place except excludePlaceID uses the
// website. A zero excludePlaceID checks all places because ids are positive.
func (r *Repository) WebsiteAvailable(ctx context.Context, website string, excludePlaceID int64) (bool, error) {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	var exists bool
	err := r.queryRow(ctx, `
SELECT EXISTS (
    SELECT 1
    FROM route_generator.places
    WHERE website_url = $1 AND id <> $2
)`, website, excludePlaceID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check website %q: %w", website, err)
	}
	return !exists, nil
}

// InsertPlace stores a new place with its source, opening hours, exceptions
// and ticket prices in one transaction.
func (r *Repository) InsertPlace(
	ctx context.Context,
	cityID int64,
	source domain.PlaceSource,
	place domain.Place,
) error {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	return r.withTransaction(ctx, "place", func(tx pgx.Tx) error {
		var placeID int64
		err := tx.QueryRow(ctx, `
INSERT INTO route_generator.places (
    city_id, name, description, place_type, categories, interests,
    location, address, website_url, phone, visit_duration_minutes,
    status, opening_hours_status
) VALUES (
    $1, $2, $3,
    $4::text::route_generator.place_type,
    $5::text[]::route_generator.place_category[],
    $6::text[]::route_generator.place_interest[],
    ST_SetSRID(ST_MakePoint($7, $8), 4326)::geography,
    $9, $10, $11, $12, $13, $14::text::route_generator.opening_hours_status
) RETURNING id`,
			cityID,
			place.Name,
			place.Description,
			string(place.PlaceType),
			stringsOf(place.Categories),
			stringsOf(place.Interests),
			place.Longitude,
			place.Latitude,
			place.Address,
			place.WebsiteURL,
			place.Phone,
			place.VisitDurationMinutes,
			string(place.Status),
			string(place.OpeningHoursStatus),
		).Scan(&placeID)
		if err != nil {
			return fmt.Errorf("insert place %q: %w", place.Name, err)
		}

		if err := insertSource(ctx, tx, placeID, source); err != nil {
			return err
		}
		return insertDetails(ctx, tx, placeID, place)
	})
}

// UpdatePlace rewrites a stored place and its source from changed upstream
// data in one transaction. Opening hours, exceptions and ticket prices are
// replaced, so the stored copy never mixes old and new details.
func (r *Repository) UpdatePlace(
	ctx context.Context,
	stored places_service.StoredSource,
	source domain.PlaceSource,
	place domain.Place,
) error {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	return r.withTransaction(ctx, "refresh", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
UPDATE route_generator.places SET
    name = $2,
    description = $3,
    address = $4,
    website_url = $5,
    phone = $6,
    location = ST_SetSRID(ST_MakePoint($7, $8), 4326)::geography,
    categories = $9::text[]::route_generator.place_category[],
    interests = $10::text[]::route_generator.place_interest[],
    place_type = $11::text::route_generator.place_type,
    visit_duration_minutes = $12,
    opening_hours_status = $13::text::route_generator.opening_hours_status,
    status = 'active',
    updated_at = NOW()
WHERE id = $1`,
			stored.PlaceID,
			place.Name,
			place.Description,
			place.Address,
			place.WebsiteURL,
			place.Phone,
			place.Longitude,
			place.Latitude,
			stringsOf(place.Categories),
			stringsOf(place.Interests),
			string(place.PlaceType),
			place.VisitDurationMinutes,
			string(place.OpeningHoursStatus),
		)
		if err != nil {
			return fmt.Errorf("refresh place %q: %w", place.Name, err)
		}

		err = replaceDetails(ctx, tx, stored.PlaceID, place)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
UPDATE route_generator.place_sources
SET source_url = $2, source_updated_at = $3, last_synced_at = NOW()
WHERE id = $1`,
			stored.ID, source.SourceURL, source.SourceUpdatedAt)
		if err != nil {
			return fmt.Errorf("refresh place source for %q: %w", place.Name, err)
		}
		return nil
	})
}

// EnrichPlace merges provider-owned details into an existing place: opening
// hours, one-off exceptions, the opening status, phone and website. Detail
// rows owned by other providers - recurring exceptions and ticket prices - are
// kept. The source row is upserted, so it works for a new or a stored source.
func (r *Repository) EnrichPlace(
	ctx context.Context,
	placeID int64,
	source domain.PlaceSource,
	place domain.Place,
) error {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	return r.withTransaction(ctx, "enrich", func(tx pgx.Tx) error {
		// A nil status keeps the stored one: without weekly rows the provider
		// knows nothing about the opening status.
		var status any
		if len(place.OpeningHours) > 0 {
			status = string(place.OpeningHoursStatus)
		}
		_, err := tx.Exec(ctx, `
UPDATE route_generator.places SET
    opening_hours_status = COALESCE($2::text::route_generator.opening_hours_status, opening_hours_status),
    phone = COALESCE($3, phone),
    website_url = COALESCE($4, website_url),
    updated_at = NOW()
WHERE id = $1`,
			placeID, status, place.Phone, place.WebsiteURL)
		if err != nil {
			return fmt.Errorf("enrich place %d: %w", placeID, err)
		}

		if len(place.OpeningHours) > 0 {
			_, execErr := tx.Exec(ctx, `DELETE FROM route_generator.place_opening_hours WHERE place_id = $1`, placeID)
			if execErr != nil {
				return fmt.Errorf("clear opening hours of place %d: %w", placeID, execErr)
			}
			if insertErr := insertOpeningHours(ctx, tx, placeID, place.OpeningHours); insertErr != nil {
				return insertErr
			}
		}
		if len(place.OpeningHours) > 0 || len(place.Exceptions) > 0 {
			_, execErr := tx.Exec(ctx, `DELETE FROM route_generator.place_opening_hour_exceptions WHERE place_id = $1`, placeID)
			if execErr != nil {
				return fmt.Errorf("clear opening hour exceptions of place %d: %w", placeID, execErr)
			}
			if insertErr := insertExceptions(ctx, tx, placeID, place.Exceptions); insertErr != nil {
				return insertErr
			}
		}

		_, err = tx.Exec(ctx, `
INSERT INTO route_generator.place_sources (
    place_id, provider, external_type, external_id, source_url, source_updated_at, last_synced_at
) VALUES ($1, $2, $3, $4, $5, $6, NOW())
ON CONFLICT (provider, external_type, external_id) DO UPDATE SET
    source_url = EXCLUDED.source_url,
    source_updated_at = EXCLUDED.source_updated_at,
    last_synced_at = NOW()`,
			placeID, source.Provider, source.ExternalType, source.ExternalID,
			source.SourceURL, source.SourceUpdatedAt)
		if err != nil {
			return fmt.Errorf("upsert place source %s/%s/%d: %w",
				source.Provider, source.ExternalType, source.ExternalID, err)
		}
		return nil
	})
}

// LinkSource attaches an upstream source to an already stored place. The
// insert is idempotent in case another run linked the same source concurrently.
func (r *Repository) LinkSource(ctx context.Context, placeID int64, source domain.PlaceSource) error {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	return r.withTransaction(ctx, "link", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO route_generator.place_sources (
    place_id, provider, external_type, external_id, source_url, source_updated_at, last_synced_at
) VALUES ($1, $2, $3, $4, $5, $6, NOW())
ON CONFLICT (provider, external_type, external_id) DO NOTHING`,
			placeID, source.Provider, source.ExternalType, source.ExternalID,
			source.SourceURL, source.SourceUpdatedAt)
		if err != nil {
			return fmt.Errorf("link place source %s/%s/%d: %w",
				source.Provider, source.ExternalType, source.ExternalID, err)
		}
		return nil
	})
}

// SetPlaceStatus updates the status of one place.
func (r *Repository) SetPlaceStatus(ctx context.Context, placeID int64, status domain.PlaceStatus) error {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	_, err := r.exec(ctx,
		`UPDATE route_generator.places SET status = $2, updated_at = NOW() WHERE id = $1`,
		placeID, string(status))
	if err != nil {
		return fmt.Errorf("set place %d status %q: %w", placeID, status, err)
	}
	return nil
}

// CleanupCandidate is a place that a cleanup run may remove.
type CleanupCandidate struct {
	// Name identifies the place.
	Name string
	// ID is the place id.
	ID int64
	// Sources is the number of source rows the place owns.
	Sources int
}

// rowsQuerier is the read side shared by a pool and a transaction.
type rowsQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// PlacesCreatedAfter finds the places created after since whose every source
// was synchronized after since: the fingerprint of the rows one import run
// wrote. When apply is true it deletes them (details and sources cascade) in
// the same transaction and returns the same list, so the caller can report
// before and after.
func (r *Repository) PlacesCreatedAfter(ctx context.Context, since time.Time, apply bool) (candidates []CleanupCandidate, err error) {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	if !apply {
		return r.placesCreatedAfter(ctx, r.pool, since)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cleanup transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
		}
	}()

	candidates, err = r.placesCreatedAfter(ctx, tx, since)
	if err != nil {
		return nil, err
	}
	if len(candidates) > 0 {
		ids := make([]int64, 0, len(candidates))
		for _, candidate := range candidates {
			ids = append(ids, candidate.ID)
		}
		if _, err = tx.Exec(ctx, `DELETE FROM route_generator.places WHERE id = ANY($1)`, ids); err != nil {
			return nil, fmt.Errorf("delete places %v: %w", ids, err)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cleanup transaction: %w", err)
	}
	return candidates, nil
}

// placesCreatedAfter runs the cleanup candidate query on a pool or a
// transaction.
func (r *Repository) placesCreatedAfter(
	ctx context.Context,
	queryer rowsQuerier,
	since time.Time,
) ([]CleanupCandidate, error) {
	rows, err := queryer.Query(ctx, `
SELECT p.id, p.name, COUNT(s.id)
FROM route_generator.places AS p
JOIN route_generator.place_sources AS s ON s.place_id = p.id
WHERE p.created_at >= $1
GROUP BY p.id
HAVING BOOL_AND(s.last_synced_at >= $1)
ORDER BY p.id`, since)
	if err != nil {
		return nil, fmt.Errorf("find places created after %s: %w", since.Format(time.RFC3339), err)
	}
	candidates, collectErr := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CleanupCandidate, error) {
		var candidate CleanupCandidate
		err := row.Scan(&candidate.ID, &candidate.Name, &candidate.Sources)
		return candidate, err
	})
	if collectErr != nil {
		return nil, fmt.Errorf("collect places created after %s: %w", since.Format(time.RFC3339), collectErr)
	}
	return candidates, nil
}

// DeactivateMissing marks the active places of the city that have a source of
// the provider but no longer appear upstream as inactive. It returns the
// number of deactivated places. An empty seen list changes nothing: it would
// mean the upstream returned no records at all, which callers must not treat
// as a complete fetch.
func (r *Repository) DeactivateMissing(
	ctx context.Context,
	cityID int64,
	provider string,
	seen []domain.SourceID,
) (int, error) {
	ctx, cancel := r.opCtx(ctx)
	defer cancel()

	if len(seen) == 0 {
		return 0, nil
	}

	types := make([]string, 0, len(seen))
	ids := make([]int64, 0, len(seen))
	for _, source := range seen {
		types = append(types, source.Type)
		ids = append(ids, source.ID)
	}

	tag, err := r.exec(ctx, `
UPDATE route_generator.places AS p
SET status = 'inactive', updated_at = NOW()
WHERE p.city_id = $1
  AND p.status = 'active'
  AND EXISTS (
      SELECT 1
      FROM route_generator.place_sources AS s
      WHERE s.place_id = p.id AND s.provider = $2
  )
  AND NOT EXISTS (
      SELECT 1
      FROM route_generator.place_sources AS s
      JOIN unnest($3::text[], $4::bigint[]) AS upstream(external_type, external_id)
        ON s.external_type = upstream.external_type AND s.external_id = upstream.external_id
      WHERE s.place_id = p.id AND s.provider = $2
  )`, cityID, provider, types, ids)
	if err != nil {
		return 0, fmt.Errorf("deactivate missing places: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

// insertSource writes the source row of a new place inside the transaction.
func insertSource(ctx context.Context, tx pgx.Tx, placeID int64, source domain.PlaceSource) error {
	_, err := tx.Exec(ctx, `
INSERT INTO route_generator.place_sources (
    place_id, provider, external_type, external_id, source_url, source_updated_at
) VALUES ($1, $2, $3, $4, $5, $6)`,
		placeID, source.Provider, source.ExternalType, source.ExternalID,
		source.SourceURL, source.SourceUpdatedAt)
	if err != nil {
		return fmt.Errorf("insert place source %s/%s/%d: %w",
			source.Provider, source.ExternalType, source.ExternalID, err)
	}
	return nil
}

// insertDetails writes the opening hours, exception and ticket price rows of
// a new place inside the transaction.
func insertDetails(ctx context.Context, tx pgx.Tx, placeID int64, place domain.Place) error {
	if err := insertOpeningHours(ctx, tx, placeID, place.OpeningHours); err != nil {
		return err
	}
	if err := insertExceptions(ctx, tx, placeID, place.Exceptions); err != nil {
		return err
	}
	if err := insertRecurringExceptions(ctx, tx, placeID, place.RecurringExceptions); err != nil {
		return err
	}
	return insertTicketPrices(ctx, tx, placeID, place.TicketPrices)
}

// replaceDetails clears and rewrites every detail row of a refreshed place
// inside the transaction.
func replaceDetails(ctx context.Context, tx pgx.Tx, placeID int64, place domain.Place) error {
	for _, statement := range []string{
		`DELETE FROM route_generator.place_opening_hours WHERE place_id = $1`,
		`DELETE FROM route_generator.place_opening_hour_exceptions WHERE place_id = $1`,
		`DELETE FROM route_generator.place_opening_hour_recurring_exceptions WHERE place_id = $1`,
		`DELETE FROM route_generator.place_ticket_prices WHERE place_id = $1`,
	} {
		if _, err := tx.Exec(ctx, statement, placeID); err != nil {
			return fmt.Errorf("clear place %d details: %w", placeID, err)
		}
	}
	return insertDetails(ctx, tx, placeID, place)
}

// insertOpeningHours writes the weekly opening hours of one place.
func insertOpeningHours(ctx context.Context, tx pgx.Tx, placeID int64, hours []domain.OpeningHours) error {
	for _, hour := range hours {
		_, err := tx.Exec(ctx, `
INSERT INTO route_generator.place_opening_hours (place_id, day_of_week, opens_at, closes_at, is_closed)
VALUES ($1, $2, $3, $4, $5)`,
			placeID, hour.DayOfWeek, hour.OpensAt, hour.ClosesAt, hour.IsClosed)
		if err != nil {
			return fmt.Errorf("insert opening hours for place %d: %w", placeID, err)
		}
	}
	return nil
}

// insertExceptions writes the one-off opening hour exceptions and their
// intervals of one place.
func insertExceptions(ctx context.Context, tx pgx.Tx, placeID int64, exceptions []domain.OpeningHourException) error {
	for _, exception := range exceptions {
		var exceptionID int64
		err := tx.QueryRow(ctx, `
INSERT INTO route_generator.place_opening_hour_exceptions
    (place_id, exception_date, is_closed, reason, source_url)
VALUES ($1, $2, $3, $4, $5)
RETURNING id`,
			placeID, exception.ExceptionDate, exception.IsClosed, exception.Reason, exception.SourceURL,
		).Scan(&exceptionID)
		if err != nil {
			return fmt.Errorf("insert opening hour exception for place %d: %w", placeID, err)
		}
		for _, interval := range exception.Intervals {
			_, err := tx.Exec(ctx, `
INSERT INTO route_generator.place_opening_hour_exception_intervals (exception_id, opens_at, closes_at)
VALUES ($1, $2, $3)`, exceptionID, interval.OpensAt, interval.ClosesAt)
			if err != nil {
				return fmt.Errorf("insert exception interval for place %d: %w", placeID, err)
			}
		}
	}
	return nil
}

// insertRecurringExceptions writes the recurring opening hour exceptions and
// their intervals of one place.
func insertRecurringExceptions(
	ctx context.Context,
	tx pgx.Tx,
	placeID int64,
	exceptions []domain.RecurringException,
) error {
	for _, exception := range exceptions {
		var exceptionID int64
		err := tx.QueryRow(ctx, `
INSERT INTO route_generator.place_opening_hour_recurring_exceptions
    (place_id, recurrence_type, month, day_of_month, day_of_week, week_of_month,
     valid_from, valid_until, is_closed, reason, source_url)
VALUES ($1, $2::text::route_generator.exception_recurrence_type, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id`,
			placeID, string(exception.RecurrenceType), exception.Month, exception.DayOfMonth,
			exception.DayOfWeek, exception.WeekOfMonth, exception.ValidFrom, exception.ValidUntil,
			exception.IsClosed, exception.Reason, exception.SourceURL,
		).Scan(&exceptionID)
		if err != nil {
			return fmt.Errorf("insert recurring exception for place %d: %w", placeID, err)
		}
		for _, interval := range exception.Intervals {
			_, err := tx.Exec(ctx, `
INSERT INTO route_generator.place_opening_hour_recurring_exception_intervals
    (exception_id, opens_at, closes_at)
VALUES ($1, $2, $3)`, exceptionID, interval.OpensAt, interval.ClosesAt)
			if err != nil {
				return fmt.Errorf("insert recurring exception interval for place %d: %w", placeID, err)
			}
		}
	}
	return nil
}

// insertTicketPrices writes the ticket price rows of one place.
func insertTicketPrices(ctx context.Context, tx pgx.Tx, placeID int64, prices []domain.TicketPrice) error {
	for _, price := range prices {
		_, err := tx.Exec(ctx, `
INSERT INTO route_generator.place_ticket_prices
    (place_id, visitor_category, price_status, price_minor_units, currency,
     valid_from, valid_to, source_url, verified_at)
VALUES ($1, $2::text::route_generator.visitor_category, $3::text::route_generator.price_status,
        $4, $5, $6, $7, $8, $9)`,
			placeID, string(price.VisitorCategory), string(price.PriceStatus), price.PriceMinorUnits,
			price.Currency, price.ValidFrom, price.ValidTo, price.SourceURL, price.VerifiedAt)
		if err != nil {
			return fmt.Errorf("insert ticket price for place %d: %w", placeID, err)
		}
	}
	return nil
}

// withTransaction runs operation in one database transaction. It commits when
// operation returns nil and rolls back otherwise, joining rollback or commit
// errors with the operation error.
func (r *Repository) withTransaction(
	ctx context.Context,
	name string,
	operation func(tx pgx.Tx) error,
) (err error) {
	if r.tx != nil {
		return operation(r.tx)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin %s transaction: %w", name, err)
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
			return
		}
		err = tx.Commit(ctx)
	}()
	return operation(tx)
}

// stringsOf converts a slice of string-backed values for array parameters.
func stringsOf[T ~string](values []T) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}
