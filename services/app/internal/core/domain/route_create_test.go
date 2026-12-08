package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

func TestRouteCreate_Validate(t *testing.T) {
	futureDate := time.Now().Add(24 * time.Hour).UTC()

	validCreate := func() RouteCreate {
		return RouteCreate{
			Status: RouteStatusGenerated,
			Days:   []RouteDay{validRouteDay(futureDate)},
		}
	}

	tests := []struct {
		wantErr error
		mutate  func(*RouteCreate)
		name    string
	}{
		{name: "valid route create"},
		{
			name:    "invalid status",
			mutate:  func(c *RouteCreate) { c.Status = "invalid" },
			wantErr: core_errors.ErrUnsupportedRouteStatus,
		},
		{
			name:    "invalid days - empty",
			mutate:  func(c *RouteCreate) { c.Days = []RouteDay{} },
			wantErr: core_errors.ErrInvalidRouteDaysAmount,
		},
		{
			name:    "invalid days - first day invalid",
			mutate:  func(c *RouteCreate) { c.Days[0].ID = -1 },
			wantErr: core_errors.ErrInvalidID,
		},
		{
			name:    "invalid days - invalid date",
			mutate:  func(c *RouteCreate) { c.Days[0].Date = time.Time{} },
			wantErr: core_errors.ErrInvalidRouteDayDate,
		},
		{
			name:    "invalid days - invalid day number",
			mutate:  func(c *RouteCreate) { c.Days[0].DayNumber = 0 },
			wantErr: core_errors.ErrInvalidRouteDayDayNumber,
		},
		{
			name:    "invalid days - invalid stops amount",
			mutate:  func(c *RouteCreate) { c.Days[0].Stops = []RouteStop{} },
			wantErr: core_errors.ErrInvalidRouteDayStopsAmount,
		},
		{
			name:    "invalid days - invalid leg stop reference",
			mutate:  func(c *RouteCreate) { c.Days[0].Legs[0].FromStopID = 999 },
			wantErr: core_errors.ErrInvalidRouteLegStopReference,
		},
		{
			name: "invalid days - duplicate stop ID",
			mutate: func(c *RouteCreate) {
				c.Days[0].Stops[1].ID = c.Days[0].Stops[0].ID
			},
			wantErr: core_errors.ErrDuplicateRouteStopID,
		},
		{
			name:   "valid route create with edited status",
			mutate: func(c *RouteCreate) { c.Status = RouteStatusEdited },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			create := validCreate()
			if tt.mutate != nil {
				tt.mutate(&create)
			}

			err := create.Validate()

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
