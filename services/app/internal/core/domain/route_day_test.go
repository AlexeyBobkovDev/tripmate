package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

func TestRouteDay_Validate(t *testing.T) {
	futureDate := time.Now().Add(24 * time.Hour).UTC()

	tests := []struct {
		wantErr error
		mutate  func(*RouteDay)
		name    string
	}{
		{name: "valid route day"},
		{
			name:    "invalid ID",
			mutate:  func(d *RouteDay) { d.ID = -1 },
			wantErr: core_errors.ErrInvalidID,
		},
		{
			name:    "invalid date",
			mutate:  func(d *RouteDay) { d.Date = time.Time{} },
			wantErr: core_errors.ErrInvalidRouteDayDate,
		},
		{
			name:    "invalid day number",
			mutate:  func(d *RouteDay) { d.DayNumber = 0 },
			wantErr: core_errors.ErrInvalidRouteDayDayNumber,
		},
		{
			name:    "invalid stops amount",
			mutate:  func(d *RouteDay) { d.Stops = []RouteStop{} },
			wantErr: core_errors.ErrInvalidRouteDayStopsAmount,
		},
		{
			name:    "invalid leg stop reference",
			mutate:  func(d *RouteDay) { d.Legs[0].FromStopID = 999 },
			wantErr: core_errors.ErrInvalidRouteLegStopReference,
		},
		{
			name: "invalid leg start equals end",
			mutate: func(d *RouteDay) {
				d.Legs[0].ToStopID = d.Legs[0].FromStopID
			},
			wantErr: core_errors.ErrInvalidRouteLegStopReference,
		},
		{
			name:    "invalid leg start not in stops",
			mutate:  func(d *RouteDay) { d.Stops[0].ID = 3 },
			wantErr: core_errors.ErrInvalidRouteLegStopReference,
		},
		{
			name:    "invalid leg end not in stops",
			mutate:  func(d *RouteDay) { d.Legs[0].ToStopID = 999 },
			wantErr: core_errors.ErrInvalidRouteLegStopReference,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			day := validRouteDay(futureDate)
			if tt.mutate != nil {
				tt.mutate(&day)
			}

			err := day.Validate()

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestRouteDay_ValidationOrder(t *testing.T) {
	day := validRouteDay(time.Now().Add(24 * time.Hour).UTC())

	// The whole fixture must be valid before checking the order of checks.
	require.NoError(t, day.Validate())

	// ID is checked before the date.
	day.ID = -1
	require.ErrorIs(t, day.Validate(), core_errors.ErrInvalidID)

	day.ID = 1
	day.Date = time.Time{}
	require.ErrorIs(t, day.Validate(), core_errors.ErrInvalidRouteDayDate)
}
