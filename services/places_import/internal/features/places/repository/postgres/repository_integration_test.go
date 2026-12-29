//go:build integration

package places_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	places_service "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/service"
	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/testutils"
)

// setupRepository returns a repository on a fresh migrated database together
// with the id of the test city.
func setupRepository(t *testing.T) (*Repository, *pgxpool.Pool, int64) {
	t.Helper()

	pool := testutils.SetupPostgres(t)
	repository := New(pool)
	cityID, err := repository.CityID(context.Background(), "Nizhny Novgorod")
	require.NoError(t, err)
	return repository, pool, cityID
}

// integrationSource returns a complete source row.
func integrationSource() domain.PlaceSource {
	return domain.PlaceSource{
		Provider:        "osm",
		ExternalType:    "node",
		ExternalID:      42,
		SourceURL:       "https://www.openstreetmap.org/node/42",
		SourceUpdatedAt: time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC),
	}
}

// integrationPlace returns a place with every detail row filled.
func integrationPlace() domain.Place {
	opens, closes := 600, 1140
	intervalOpens, intervalCloses := 600, 840
	website := "https://museum.example"
	phone := "+78311234567"
	currency := "RUB"
	amount := int64(30000)
	reason := "OSM opening_hours exception"
	exceptionDate := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	month, dayOfMonth := 12, 25

	return domain.Place{
		Name:                 "Музей",
		Description:          "Городской музей.",
		Address:              "Большая Покровская, 1",
		PlaceType:            domain.PlaceTypeInterior,
		Categories:           []domain.Category{domain.CategoryMuseum},
		Interests:            []domain.Interest{domain.InterestHistory},
		WebsiteURL:           &website,
		Phone:                &phone,
		Latitude:             56.32,
		Longitude:            44.0,
		VisitDurationMinutes: 90,
		Status:               domain.PlaceStatusActive,
		OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
		OpeningHours: []domain.OpeningHours{
			{DayOfWeek: 1, OpensAt: &opens, ClosesAt: &closes},
			{DayOfWeek: 2, IsClosed: true},
		},
		Exceptions: []domain.OpeningHourException{{
			ExceptionDate: exceptionDate,
			Reason:        reason,
			Intervals:     []domain.OpeningHourInterval{{OpensAt: &intervalOpens, ClosesAt: &intervalCloses}},
		}},
		RecurringExceptions: []domain.RecurringException{{
			RecurrenceType: domain.RecurrenceAnnualDate,
			Month:          &month,
			DayOfMonth:     &dayOfMonth,
			ValidFrom:      exceptionDate,
			IsClosed:       true,
		}},
		TicketPrices: []domain.TicketPrice{{
			VisitorCategory: domain.VisitorCategoryAdult,
			PriceStatus:     domain.PriceStatusPaid,
			PriceMinorUnits: &amount,
			Currency:        &currency,
			ValidFrom:       exceptionDate,
			VerifiedAt:      integrationSource().SourceUpdatedAt,
		}},
	}
}

// assertRowCount checks how many rows of table belong to placeID.
func assertRowCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, table string, placeID int64, want int) {
	t.Helper()

	var count int
	require.NoError(t, pool.QueryRow(ctx, "SELECT COUNT(*) FROM "+table+" WHERE place_id = $1", placeID).Scan(&count))
	assert.Equal(t, want, count, table)
}

func TestRepository_InsertPlace_WritesEveryTable(t *testing.T) {
	repository, pool, cityID := setupRepository(t)
	ctx := context.Background()
	place := integrationPlace()
	source := integrationSource()

	require.NoError(t, repository.InsertPlace(ctx, cityID, source, place))

	var placeID int64
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT place_id FROM route_generator.place_sources WHERE provider = $1 AND external_type = $2 AND external_id = $3`,
		source.Provider, source.ExternalType, source.ExternalID).Scan(&placeID))

	var (
		name, status, openingStatus string
		website, phone              *string
		duration                    int
	)
	require.NoError(t, pool.QueryRow(ctx, `
SELECT name, status, opening_hours_status::text, website_url, phone, visit_duration_minutes
FROM route_generator.places WHERE id = $1`, placeID).Scan(
		&name, &status, &openingStatus, &website, &phone, &duration))
	assert.Equal(t, place.Name, name)
	assert.Equal(t, string(place.Status), status)
	assert.Equal(t, string(place.OpeningHoursStatus), openingStatus)
	require.NotNil(t, website)
	assert.Equal(t, *place.WebsiteURL, *website)
	require.NotNil(t, phone)
	assert.Equal(t, *place.Phone, *phone)
	assert.Equal(t, place.VisitDurationMinutes, duration)

	var sourceUpdatedAt time.Time
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT source_updated_at FROM route_generator.place_sources WHERE place_id = $1`, placeID).Scan(&sourceUpdatedAt))
	assert.True(t, source.SourceUpdatedAt.Equal(sourceUpdatedAt))

	assertRowCount(t, ctx, pool, "route_generator.place_opening_hours", placeID, len(place.OpeningHours))
	assertRowCount(t, ctx, pool, "route_generator.place_opening_hour_exceptions", placeID, len(place.Exceptions))
	assertRowCount(t, ctx, pool, "route_generator.place_opening_hour_recurring_exceptions", placeID, len(place.RecurringExceptions))
	assertRowCount(t, ctx, pool, "route_generator.place_ticket_prices", placeID, len(place.TicketPrices))

	var intervalOpens, intervalCloses int
	require.NoError(t, pool.QueryRow(ctx, `
SELECT i.opens_at, i.closes_at
FROM route_generator.place_opening_hour_exception_intervals AS i
JOIN route_generator.place_opening_hour_exceptions AS e ON e.id = i.exception_id
WHERE e.place_id = $1`, placeID).Scan(&intervalOpens, &intervalCloses))
	assert.Equal(t, 600, intervalOpens)
	assert.Equal(t, 840, intervalCloses)

	var priceStatus string
	var priceAmount int64
	var currency string
	require.NoError(t, pool.QueryRow(ctx, `
SELECT price_status::text, price_minor_units, currency
FROM route_generator.place_ticket_prices WHERE place_id = $1`, placeID).Scan(&priceStatus, &priceAmount, &currency))
	assert.Equal(t, "paid", priceStatus)
	assert.EqualValues(t, 30000, priceAmount)
	assert.Equal(t, "RUB", currency)
}

func TestRepository_UpdatePlace_ReplacesEveryDetail(t *testing.T) {
	repository, pool, cityID := setupRepository(t)
	ctx := context.Background()
	source := integrationSource()
	place := integrationPlace()
	require.NoError(t, repository.InsertPlace(ctx, cityID, source, place))

	stored, err := repository.FindSource(ctx, source.Provider, source.ExternalType, source.ExternalID)
	require.NoError(t, err)
	require.NotNil(t, stored)

	refreshed := integrationPlace()
	refreshed.Name = "Обновлённый музей"
	refreshed.WebsiteURL = nil
	refreshed.OpeningHours = []domain.OpeningHours{{DayOfWeek: 3, IsClosed: true}}
	refreshed.Exceptions = nil
	refreshed.RecurringExceptions = nil
	refreshed.TicketPrices = nil
	refreshedSource := source
	refreshedSource.SourceUpdatedAt = source.SourceUpdatedAt.Add(time.Hour)

	require.NoError(t, repository.UpdatePlace(ctx, *stored, refreshedSource, refreshed))

	var name string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT name FROM route_generator.places WHERE id = $1`, stored.PlaceID).Scan(&name))
	assert.Equal(t, "Обновлённый музей", name)

	assertRowCount(t, ctx, pool, "route_generator.place_opening_hours", stored.PlaceID, 1)
	assertRowCount(t, ctx, pool, "route_generator.place_opening_hour_exceptions", stored.PlaceID, 0)
	assertRowCount(t, ctx, pool, "route_generator.place_opening_hour_recurring_exceptions", stored.PlaceID, 0)
	assertRowCount(t, ctx, pool, "route_generator.place_ticket_prices", stored.PlaceID, 0)

	var sourceUpdatedAt time.Time
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT source_updated_at FROM route_generator.place_sources WHERE id = $1`, stored.ID).Scan(&sourceUpdatedAt))
	assert.True(t, refreshedSource.SourceUpdatedAt.Equal(sourceUpdatedAt))
}

func TestRepository_UpdatePlace_RollsBackOnDetailFailure(t *testing.T) {
	repository, pool, cityID := setupRepository(t)
	ctx := context.Background()
	source := integrationSource()
	place := integrationPlace()
	require.NoError(t, repository.InsertPlace(ctx, cityID, source, place))

	stored, err := repository.FindSource(ctx, source.Provider, source.ExternalType, source.ExternalID)
	require.NoError(t, err)
	require.NotNil(t, stored)

	// An invalid enum value passes the Go types but fails during the insert of
	// the detail rows, after the places row was already updated.
	broken := integrationPlace()
	broken.Name = "Сломанный музей"
	broken.Categories = []domain.Category{"brewery"}

	err = repository.UpdatePlace(ctx, *stored, source, broken)
	require.Error(t, err)

	var name string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT name FROM route_generator.places WHERE id = $1`, stored.PlaceID).Scan(&name))
	assert.Equal(t, place.Name, name, "the places row must roll back")
	assertRowCount(t, ctx, pool, "route_generator.place_opening_hours", stored.PlaceID, len(place.OpeningHours))
}

func TestRepository_InsertPlace_RollsBackOnDetailFailure(t *testing.T) {
	repository, pool, cityID := setupRepository(t)
	ctx := context.Background()

	broken := integrationPlace()
	broken.Name = "Место с некорректной категорией"
	broken.Categories = []domain.Category{"brewery"}
	source := integrationSource()
	source.ExternalID = 99

	require.Error(t, repository.InsertPlace(ctx, cityID, source, broken))

	// The seeded city already contains places, so count only the row that the
	// failed insert had to roll back.
	var count int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM route_generator.places WHERE city_id = $1 AND name = $2`,
		cityID, broken.Name).Scan(&count))
	assert.Zero(t, count, "the places row must roll back")
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM route_generator.place_sources WHERE external_id = $1`,
		source.ExternalID).Scan(&count))
	assert.Zero(t, count, "the source row must roll back")
}

func TestRepository_InBatch_CommitsAndRollsBack(t *testing.T) {
	repository, pool, cityID := setupRepository(t)
	ctx := context.Background()

	batched := func(externalID int64, name string) (domain.PlaceSource, domain.Place) {
		source := integrationSource()
		source.ExternalID = externalID
		source.SourceURL = fmt.Sprintf("https://www.openstreetmap.org/node/%d", externalID)
		place := integrationPlace()
		place.Name = name
		website := fmt.Sprintf("https://%d.example", externalID)
		place.WebsiteURL = &website
		return source, place
	}
	countByName := func(name string) int {
		t.Helper()
		var count int
		require.NoError(t, pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM route_generator.places WHERE city_id = $1 AND name = $2`,
			cityID, name).Scan(&count))
		return count
	}

	firstSource, firstPlace := batched(71, "Первый батч")
	secondSource, secondPlace := batched(72, "Второй батч")
	require.NoError(t, repository.InBatch(ctx, func(batch places_service.PlaceRepository) error {
		if err := batch.InsertPlace(ctx, cityID, firstSource, firstPlace); err != nil {
			return err
		}
		return batch.InsertPlace(ctx, cityID, secondSource, secondPlace)
	}))
	assert.Equal(t, 1, countByName(firstPlace.Name))
	assert.Equal(t, 1, countByName(secondPlace.Name))

	// A failing batch must roll back its successful writes too.
	failingSource, failingPlace := batched(73, "Откатится")
	require.Error(t, repository.InBatch(ctx, func(batch places_service.PlaceRepository) error {
		if err := batch.InsertPlace(ctx, cityID, failingSource, failingPlace); err != nil {
			return err
		}
		return errors.New("boom")
	}))
	assert.Zero(t, countByName(failingPlace.Name))
}

func TestRepository_PlacesCreatedAfter(t *testing.T) {
	repository, pool, cityID := setupRepository(t)
	ctx := context.Background()

	// Age the seeded rows so only the row written below looks recent.
	_, err := pool.Exec(ctx, `UPDATE route_generator.places SET created_at = NOW() - INTERVAL '30 days'`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE route_generator.place_sources SET last_synced_at = NOW() - INTERVAL '30 days'`)
	require.NoError(t, err)

	since := time.Now().Add(-time.Hour)
	source := integrationSource()
	source.ExternalID = 81
	place := integrationPlace()
	place.Name = "Свежий импорт"
	website := "https://fresh.example"
	place.WebsiteURL = &website
	require.NoError(t, repository.InsertPlace(ctx, cityID, source, place))

	listed, err := repository.PlacesCreatedAfter(ctx, since, false)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, "Свежий импорт", listed[0].Name)
	assert.Equal(t, 1, listed[0].Sources)

	deleted, err := repository.PlacesCreatedAfter(ctx, since, true)
	require.NoError(t, err)
	require.Len(t, deleted, 1)

	remaining, err := repository.PlacesCreatedAfter(ctx, since, false)
	require.NoError(t, err)
	assert.Empty(t, remaining)
}

func TestRepository_DeactivateMissing(t *testing.T) {
	repository, pool, cityID := setupRepository(t)
	ctx := context.Background()

	kept := integrationSource()
	vanished := integrationSource()
	vanished.ExternalID = 43
	vanished.SourceURL = "https://www.openstreetmap.org/node/43"

	keptPlace := integrationPlace()
	vanishedPlace := integrationPlace()
	vanishedPlace.Name = "Театр"
	vanishedPlace.WebsiteURL = nil

	require.NoError(t, repository.InsertPlace(ctx, cityID, kept, keptPlace))
	require.NoError(t, repository.InsertPlace(ctx, cityID, vanished, vanishedPlace))

	// A curated place without any source must never be deactivated.
	var curatedID int64
	require.NoError(t, pool.QueryRow(ctx, `
INSERT INTO route_generator.places
    (city_id, name, description, place_type, categories, interests, location, address,
     visit_duration_minutes, status, opening_hours_status)
SELECT city_id, 'Кураторское место', description, place_type, categories, interests, location, address,
       visit_duration_minutes, 'active', opening_hours_status
FROM route_generator.places WHERE city_id = $1 LIMIT 1
RETURNING id`, cityID).Scan(&curatedID))

	deactivated, err := repository.DeactivateMissing(ctx, cityID, "osm", []domain.SourceID{{Type: "node", ID: 42}})

	require.NoError(t, err)
	assert.Equal(t, 1, deactivated)

	statusOf := func(placeID int64) string {
		t.Helper()
		var status string
		require.NoError(t, pool.QueryRow(ctx,
			`SELECT status FROM route_generator.places WHERE id = $1`, placeID).Scan(&status))
		return status
	}
	keptStored, err := repository.FindSource(ctx, "osm", "node", 42)
	require.NoError(t, err)
	vanishedStored, err := repository.FindSource(ctx, "osm", "node", 43)
	require.NoError(t, err)
	assert.Equal(t, "active", statusOf(keptStored.PlaceID))
	assert.Equal(t, "inactive", statusOf(vanishedStored.PlaceID))
	assert.Equal(t, "active", statusOf(curatedID))
}

func TestRepository_SourcesAndMatching(t *testing.T) {
	repository, _, cityID := setupRepository(t)
	ctx := context.Background()

	// CityID is idempotent.
	sameCityID, err := repository.CityID(ctx, "Nizhny Novgorod")
	require.NoError(t, err)
	assert.Equal(t, cityID, sameCityID)

	source := integrationSource()
	place := integrationPlace()
	require.NoError(t, repository.InsertPlace(ctx, cityID, source, place))

	stored, err := repository.FindSource(ctx, source.Provider, source.ExternalType, source.ExternalID)
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, domain.PlaceStatusActive, stored.Status)
	assert.True(t, source.SourceUpdatedAt.Equal(stored.UpdatedAt))

	missing, err := repository.FindSource(ctx, "osm", "node", 999999)
	require.NoError(t, err)
	assert.Nil(t, missing)

	match, err := repository.MatchPlaceByName(ctx, cityID, place.Name, place.Coordinates())
	require.NoError(t, err)
	require.NotNil(t, match)
	assert.Equal(t, stored.PlaceID, match.PlaceID)
	assert.False(t, match.ByWebsite)

	caseInsensitive, err := repository.MatchPlaceByName(ctx, cityID, strings.ToUpper(place.Name), place.Coordinates())
	require.NoError(t, err)
	require.NotNil(t, caseInsensitive)
	assert.Equal(t, stored.PlaceID, caseInsensitive.PlaceID)

	far, err := repository.MatchPlaceByName(ctx, cityID, place.Name, domain.Coordinates{Latitude: 56.5, Longitude: 44.5})
	require.NoError(t, err)
	assert.Nil(t, far)

	website := *place.WebsiteURL
	byWebsite, err := repository.MatchPlaceByWebsite(ctx, website)
	require.NoError(t, err)
	require.NotNil(t, byWebsite)
	assert.True(t, byWebsite.ByWebsite)

	available, err := repository.WebsiteAvailable(ctx, website, 0)
	require.NoError(t, err)
	assert.False(t, available)
	available, err = repository.WebsiteAvailable(ctx, website, stored.PlaceID)
	require.NoError(t, err)
	assert.True(t, available)

	// LinkSource is idempotent.
	second := source
	second.ExternalID = 77
	second.SourceURL = "https://www.openstreetmap.org/node/77"
	require.NoError(t, repository.LinkSource(ctx, stored.PlaceID, second))
	require.NoError(t, repository.LinkSource(ctx, stored.PlaceID, second))

	require.NoError(t, repository.SetPlaceStatus(ctx, stored.PlaceID, domain.PlaceStatusTemporarilyClosed))
	stored, err = repository.FindSource(ctx, source.Provider, source.ExternalType, source.ExternalID)
	require.NoError(t, err)
	assert.Equal(t, domain.PlaceStatusTemporarilyClosed, stored.Status)
}
