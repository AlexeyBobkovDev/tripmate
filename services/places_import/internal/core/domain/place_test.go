package domain

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// validPlace returns a place that passes every validation, for tests that
// break exactly one field.
func validPlace() Place {
	opens, closes := 600, 1200
	website := "https://museum.example"
	phone := "+78311234567"
	return Place{
		Name:                 "Музей",
		Description:          "Городской музей.",
		Address:              "Большая Покровская, 1",
		PlaceType:            PlaceTypeInterior,
		Categories:           []Category{CategoryMuseum},
		Interests:            []Interest{InterestHistory},
		WebsiteURL:           &website,
		Phone:                &phone,
		Latitude:             56.32,
		Longitude:            44.0,
		VisitDurationMinutes: 90,
		Status:               PlaceStatusActive,
		OpeningHoursStatus:   OpeningHoursStatusKnown,
		OpeningHours:         []OpeningHours{{DayOfWeek: 1, OpensAt: &opens, ClosesAt: &closes}},
	}
}

func TestPlace_Validate(t *testing.T) {
	t.Parallel()

	longName := strings.Repeat("ы", maxNameLength+1)

	tests := []struct {
		mutate  func(place *Place)
		wantErr error
		name    string
	}{
		{name: "valid place", mutate: func(*Place) {}},
		{
			name: "empty name",
			mutate: func(p *Place) {
				p.Name = "  "
			},
			wantErr: core_errors.ErrInvalidPlaceName,
		},
		{
			name: "name longer than the column",
			mutate: func(p *Place) {
				p.Name = longName
			},
			wantErr: core_errors.ErrInvalidPlaceName,
		},
		{
			name: "max length name is accepted",
			mutate: func(p *Place) {
				p.Name = strings.Repeat("ы", maxNameLength)
			},
		},
		{
			name: "empty description",
			mutate: func(p *Place) {
				p.Description = " "
			},
			wantErr: core_errors.ErrInvalidDescription,
		},
		{
			name: "empty address",
			mutate: func(p *Place) {
				p.Address = ""
			},
			wantErr: core_errors.ErrInvalidAddress,
		},
		{
			name: "unsupported place type",
			mutate: func(p *Place) {
				p.PlaceType = "virtual"
			},
			wantErr: core_errors.ErrInvalidPlaceType,
		},
		{
			name: "empty categories",
			mutate: func(p *Place) {
				p.Categories = nil
			},
			wantErr: core_errors.ErrInvalidCategories,
		},
		{
			name: "unknown category",
			mutate: func(p *Place) {
				p.Categories = []Category{"brewery"}
			},
			wantErr: core_errors.ErrInvalidCategories,
		},
		{
			name: "empty interests",
			mutate: func(p *Place) {
				p.Interests = nil
			},
			wantErr: core_errors.ErrInvalidInterests,
		},
		{
			name: "unknown interest",
			mutate: func(p *Place) {
				p.Interests = []Interest{"shopping"}
			},
			wantErr: core_errors.ErrInvalidInterests,
		},
		{
			name: "NaN latitude",
			mutate: func(p *Place) {
				p.Latitude = math.NaN()
			},
			wantErr: core_errors.ErrInvalidLatitude,
		},
		{
			name: "latitude out of range",
			mutate: func(p *Place) {
				p.Latitude = 90.5
			},
			wantErr: core_errors.ErrInvalidLatitude,
		},
		{
			name: "longitude out of range",
			mutate: func(p *Place) {
				p.Longitude = -180.5
			},
			wantErr: core_errors.ErrInvalidLongitude,
		},
		{
			name: "website without a scheme",
			mutate: func(p *Place) {
				bad := "museum.example"
				p.WebsiteURL = &bad
			},
			wantErr: core_errors.ErrInvalidWebsiteURL,
		},
		{
			name: "nil website is allowed",
			mutate: func(p *Place) {
				p.WebsiteURL = nil
			},
		},
		{
			name: "phone with letters",
			mutate: func(p *Place) {
				bad := "+7 call the museum"
				p.Phone = &bad
			},
			wantErr: core_errors.ErrInvalidPhoneNumber,
		},
		{
			name: "nil phone is allowed",
			mutate: func(p *Place) {
				p.Phone = nil
			},
		},
		{
			name: "zero visit duration",
			mutate: func(p *Place) {
				p.VisitDurationMinutes = 0
			},
			wantErr: core_errors.ErrInvalidVisitDuration,
		},
		{
			name: "visit duration beyond SMALLINT",
			mutate: func(p *Place) {
				p.VisitDurationMinutes = math.MaxInt16 + 1
			},
			wantErr: core_errors.ErrInvalidVisitDuration,
		},
		{
			name: "unsupported status",
			mutate: func(p *Place) {
				p.Status = "deleted"
			},
			wantErr: core_errors.ErrInvalidPlaceStatus,
		},
		{
			name: "unsupported opening hours status",
			mutate: func(p *Place) {
				p.OpeningHoursStatus = "sometimes"
			},
			wantErr: core_errors.ErrInvalidOpeningStatus,
		},
		{
			name: "invalid weekly hours",
			mutate: func(p *Place) {
				p.OpeningHours = []OpeningHours{{DayOfWeek: 9}}
			},
			wantErr: core_errors.ErrInvalidDayOfWeek,
		},
		{
			name: "invalid exception",
			mutate: func(p *Place) {
				p.Exceptions = []OpeningHourException{{}}
			},
			wantErr: core_errors.ErrInvalidExceptionDate,
		},
		{
			name: "invalid recurring exception",
			mutate: func(p *Place) {
				p.RecurringExceptions = []RecurringException{{}}
			},
			wantErr: core_errors.ErrInvalidRecurrenceType,
		},
		{
			name: "invalid ticket price",
			mutate: func(p *Place) {
				p.TicketPrices = []TicketPrice{{}}
			},
			wantErr: core_errors.ErrInvalidVisitorCategory,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			place := validPlace()
			tt.mutate(&place)

			err := place.Validate()

			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestPlace_Validate_JoinsEveryFailure(t *testing.T) {
	t.Parallel()

	place := validPlace()
	place.Name = ""
	place.Address = ""
	place.VisitDurationMinutes = -1

	err := place.Validate()

	require.Error(t, err)
	require.ErrorIs(t, err, core_errors.ErrInvalidPlaceName)
	require.ErrorIs(t, err, core_errors.ErrInvalidAddress)
	require.ErrorIs(t, err, core_errors.ErrInvalidVisitDuration)
}

func TestCoordinates_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		wantErr     error
		name        string
		coordinates Coordinates
	}{
		{name: "origin", coordinates: Coordinates{}},
		{name: "north east", coordinates: Coordinates{Latitude: 90, Longitude: 180}},
		{name: "south west", coordinates: Coordinates{Latitude: -90, Longitude: -180}},
		{
			name:        "infinite latitude",
			coordinates: Coordinates{Latitude: math.Inf(1)},
			wantErr:     core_errors.ErrInvalidLatitude,
		},
		{
			name:        "NaN longitude",
			coordinates: Coordinates{Longitude: math.NaN()},
			wantErr:     core_errors.ErrInvalidLongitude,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.coordinates.Validate()

			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestPlaceSource_Validate(t *testing.T) {
	t.Parallel()

	valid := func() PlaceSource {
		return PlaceSource{
			Provider:        "osm",
			ExternalType:    "node",
			ExternalID:      42,
			SourceURL:       "https://www.openstreetmap.org/node/42",
			SourceUpdatedAt: time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC),
		}
	}

	tests := []struct {
		mutate  func(source *PlaceSource)
		wantErr error
		name    string
	}{
		{name: "valid source", mutate: func(*PlaceSource) {}},
		{
			name:    "empty provider",
			mutate:  func(s *PlaceSource) { s.Provider = " " },
			wantErr: core_errors.ErrInvalidProvider,
		},
		{
			name:    "empty external type",
			mutate:  func(s *PlaceSource) { s.ExternalType = "" },
			wantErr: core_errors.ErrInvalidExternalType,
		},
		{
			name:    "non-positive external id",
			mutate:  func(s *PlaceSource) { s.ExternalID = 0 },
			wantErr: core_errors.ErrInvalidExternalID,
		},
		{
			name:    "ftp source url",
			mutate:  func(s *PlaceSource) { s.SourceURL = "ftp://osm.example" },
			wantErr: core_errors.ErrInvalidSourceURL,
		},
		{
			name:    "zero updated at",
			mutate:  func(s *PlaceSource) { s.SourceUpdatedAt = time.Time{} },
			wantErr: core_errors.ErrInvalidSourceUpdatedAt,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			source := valid()
			tt.mutate(&source)

			err := source.Validate()

			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
