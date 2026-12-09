package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func TestValidateCategories(t *testing.T) {
	tests := []struct {
		name       string
		categories []Category
		want       error
	}{
		{name: "nil", categories: nil},
		{name: "empty", categories: []Category{}},
		{name: "single allowed", categories: []Category{CategoryMuseum}},
		{name: "all allowed", categories: func() []Category {
			all := make([]Category, 0, len(AllowedCategories))
			for category := range AllowedCategories {
				all = append(all, category)
			}
			return all
		}()},
		{name: "blank", categories: []Category{" "}, want: core_errors.ErrInvalidCategory},
		{name: "empty string", categories: []Category{""}, want: core_errors.ErrInvalidCategory},
		{name: "unsupported", categories: []Category{"unsupported"}, want: core_errors.ErrUnsupportedCategory},
		{name: "blank before unsupported", categories: []Category{" ", "unsupported"}, want: core_errors.ErrInvalidCategory},
		{name: "allowed before unsupported", categories: []Category{CategoryMuseum, "unsupported"}, want: core_errors.ErrUnsupportedCategory},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCategories(tt.categories)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidatePhoneNumber(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		want  error
	}{
		{name: "valid Russian E164", phone: "+79001234567"},
		{name: "valid US E164", phone: "+12025550123"},
		{name: "empty", phone: "", want: core_errors.ErrInvalidPhoneNumber},
		{name: "too short", phone: "12345", want: core_errors.ErrInvalidPhoneNumber},
		{name: "parses but is not a valid number", phone: "+1234567890", want: core_errors.ErrInvalidPhoneNumber},
		{name: "letters", phone: "not-a-phone", want: core_errors.ErrInvalidPhoneNumber},
		{name: "valid but not E164 formatting", phone: "+7 900 123-45-67", want: core_errors.ErrInvalidPhoneNumber},
		{name: "national formatting without country code", phone: "8 900 123 45 67", want: core_errors.ErrInvalidPhoneNumber},
		{name: "leading whitespace", phone: " +79001234567", want: core_errors.ErrInvalidPhoneNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePhoneNumber(tt.phone)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateRouteStopWorkingHours(t *testing.T) {
	tests := []struct {
		name         string
		workingHours []WorkingHours
		want         error
	}{
		{name: "nil"},
		{name: "empty", workingHours: []WorkingHours{}},
		{
			name:         "opens before closes",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{OpensAt: new(9), ClosesAt: new(18)}}},
		},
		{
			name:         "equal opens and closes",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{OpensAt: new(9), ClosesAt: new(9)}}},
			want:         core_errors.ErrInvalidRouteStopOpeningHours,
		},
		{
			name:         "opens after closes",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{OpensAt: new(19), ClosesAt: new(18)}}},
			want:         core_errors.ErrInvalidRouteStopOpeningHours,
		},
		{
			// app.opening_hours requires both times unless is_closed.
			name:         "only opens is rejected",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{OpensAt: new(9)}}},
			want:         core_errors.ErrInvalidRouteStopOpeningHours,
		},
		{
			name:         "only closes is rejected",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{ClosesAt: new(9)}}},
			want:         core_errors.ErrInvalidRouteStopOpeningHours,
		},
		{
			name:         "negative opens is rejected",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{OpensAt: new(-1), ClosesAt: new(9)}}},
			want:         core_errors.ErrInvalidRouteStopOpeningHours,
		},
		{
			name:         "closed entry is accepted",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{IsClosed: true}}},
		},
		{
			name:         "closed entry with times is rejected",
			workingHours: []WorkingHours{{OpeningHours: OpeningHours{OpensAt: new(9), ClosesAt: new(18), IsClosed: true}}},
			want:         core_errors.ErrInvalidRouteStopOpeningHours,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteStopWorkingHours(tt.workingHours)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateRouteStopTimesOrder_Extra(t *testing.T) {
	base := time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		arrival       time.Time
		visitDuration int
		departure     time.Time
		want          error
	}{
		{name: "exact fit", arrival: base, visitDuration: 60, departure: base.Add(time.Hour)},
		{name: "zero visit duration", arrival: base, visitDuration: 0, departure: base},
		{name: "negative visit duration", arrival: base, visitDuration: -1, departure: base, want: core_errors.ErrInvalidRouteStopDatesOrder},
		{name: "arrival after departure", arrival: base.Add(time.Hour), visitDuration: 0, departure: base, want: core_errors.ErrInvalidRouteStopDatesOrder},
		{name: "visit does not fit", arrival: base, visitDuration: 61, departure: base.Add(time.Hour), want: core_errors.ErrInvalidRouteStopDatesOrder},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteStopTimesOrder(tt.arrival, tt.visitDuration, tt.departure)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateRouteStopVisitDurationMinutes(t *testing.T) {
	// places.visit_duration_minutes is SMALLINT with CHECK (> 0).
	require.ErrorIs(t, validateRouteStopVisitDurationMinutes(0), core_errors.ErrInvalidRouteStopVisitDurationMinutes)
	require.NoError(t, validateRouteStopVisitDurationMinutes(1))
	require.ErrorIs(t, validateRouteStopVisitDurationMinutes(-1), core_errors.ErrInvalidRouteStopVisitDurationMinutes)
}

// BUG(T16): visit_duration_minutes is stored in a SMALLINT column. The domain
// accepts arbitrarily large values, so a value above 32767 only fails later,
// deep inside PostgreSQL. Validation must reject it at the boundary.
func TestValidateRouteStopVisitDurationMinutes_SmallintUpperBound_Bug16(t *testing.T) {
	require.NoError(t, validateRouteStopVisitDurationMinutes(32767), "SMALLINT max must be accepted")
	require.ErrorIs(
		t,
		validateRouteStopVisitDurationMinutes(32768),
		core_errors.ErrInvalidRouteStopVisitDurationMinutes,
	)
}
