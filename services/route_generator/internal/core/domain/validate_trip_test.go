package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func TestValidateTripDatesOrder(t *testing.T) {
	base := time.Date(2030, time.January, 1, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		start time.Time
		end   time.Time
		want  error
		name  string
	}{
		{name: "valid start equals end", start: base.Add(time.Hour), end: base.Add(time.Hour)},
		{name: "start before end is a multi-day trip and is rejected", start: base.Add(1 * time.Hour), end: base.Add(2 * time.Hour), want: core_errors.ErrInvalidTripEndDate},
		{name: "start after end", start: base.Add(2 * time.Hour), end: base.Add(1 * time.Hour), want: core_errors.ErrInvalidTripEndDate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTripDatesOrder(tt.start, tt.end)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateBudget(t *testing.T) {
	require.ErrorIs(t, validateBudget(Money{}), core_errors.ErrInvalidBudget)
	require.NoError(t, validateBudget(Money{AmountMinorUnits: 1, Currency: "RUB"}))
	require.ErrorIs(t, validateBudget(Money{AmountMinorUnits: 0, Currency: "RUB"}), core_errors.ErrInvalidBudget)
	require.ErrorIs(t, validateBudget(Money{AmountMinorUnits: 100, Currency: "USD"}), core_errors.ErrUnsupportedCurrency)
}

func TestValidateTripName(t *testing.T) {
	for _, value := range []string{"Trip", "Поездка", "Trip 2026", "   Trip   "} {
		require.NoError(t, validateTripName(value), "value: %q", value)
	}
	for _, value := range []string{"", " ", "\t\n"} {
		require.ErrorIs(t, validateTripName(value), core_errors.ErrInvalidTripName, "value: %q", value)
	}
}

func TestValidateTripPlanningArea(t *testing.T) {
	for _, value := range []string{"Nizhny Novgorod", "Paris, France", "Москва"} {
		require.NoError(t, validatePlanningArea(value), "value: %q", value)
	}
	for _, value := range []string{"", " ", "\t\n"} {
		require.ErrorIs(t, validatePlanningArea(value), core_errors.ErrInvalidPlanningArea, "value: %q", value)
	}
}

func TestValidateCoordinates(t *testing.T) {
	require.NoError(t, validateCoordinates(Coordinates{}))
	require.NoError(t, validateCoordinates(Coordinates{Latitude: 55.75, Longitude: 37.62}))
	require.NoError(t, validateCoordinates(Coordinates{Latitude: 55.75, Longitude: 37.62}))
	require.ErrorIs(t, validateCoordinates(Coordinates{Latitude: 91, Longitude: 37.62}), core_errors.ErrInvalidLatitude)
	require.ErrorIs(t, validateCoordinates(Coordinates{Latitude: 55.75, Longitude: 181}), core_errors.ErrInvalidLongitude)
}

func TestValidateInterests(t *testing.T) {
	tests := []struct {
		want   error
		name   string
		values []Interest
	}{
		{name: "nil list", want: core_errors.ErrInvalidInterest},
		{name: "empty list", values: []Interest{}, want: core_errors.ErrInvalidInterest},
		{name: "single supported", values: []Interest{InterestHistory}},
		{name: "multiple supported", values: []Interest{InterestHistory, InterestNature, InterestFood, InterestArchitecture}},
		{name: "blank interest", values: []Interest{" "}, want: core_errors.ErrInvalidInterest},
		{name: "unsupported interest", values: []Interest{"shopping"}, want: core_errors.ErrUnsupportedInterest},
		{name: "supported then unsupported", values: []Interest{InterestFood, "shopping"}, want: core_errors.ErrUnsupportedInterest},
		{name: "blank precedes unsupported", values: []Interest{" ", "shopping"}, want: core_errors.ErrInvalidInterest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateInterests(tt.values)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateTimeZone(t *testing.T) {
	tests := []struct {
		want  error
		name  string
		value string
	}{
		{name: "supported Moscow", value: "Europe/Moscow"},
		{name: "empty", value: "", want: core_errors.ErrInvalidTimeZone},
		{name: "whitespace", value: " \t ", want: core_errors.ErrInvalidTimeZone},
		{name: "invalid IANA zone", value: "Mars/Olympus", want: core_errors.ErrUnsupportedTimezone},
		{name: "valid UTC but unsupported by product policy", value: "UTC", want: core_errors.ErrUnsupportedTimezone},
		{name: "valid New York but unsupported by product policy", value: "America/New_York", want: core_errors.ErrUnsupportedTimezone},
		{name: "Moscow with whitespace currently rejected", value: " Europe/Moscow ", want: core_errors.ErrUnsupportedTimezone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTimeZone(tt.value)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateTripStartDate(t *testing.T) {
	frozenTime := freezeTimeNow(t)

	for _, tt := range tripMomentCases(frozenTime) {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTripStartDate(tt.moment)
			if tt.wantErrDay {
				require.ErrorIs(t, err, core_errors.ErrInvalidTripStartDate)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateTripEndDate(t *testing.T) {
	frozenTime := freezeTimeNow(t)

	for _, tt := range tripMomentCases(frozenTime) {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTripEndDate(tt.moment)
			if tt.wantErrDay {
				require.ErrorIs(t, err, core_errors.ErrInvalidTripEndDate)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateTripStartTime(t *testing.T) {
	frozenTime := freezeTimeNow(t)

	for _, tt := range tripMomentCases(frozenTime) {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTripStartTime(tt.moment)
			if tt.wantErr {
				require.ErrorIs(t, err, core_errors.ErrInvalidTripStartTime)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateTripEndTime(t *testing.T) {
	frozenTime := freezeTimeNow(t)

	for _, tt := range tripMomentCases(frozenTime) {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTripEndTime(tt.moment)
			if tt.wantErr {
				require.ErrorIs(t, err, core_errors.ErrInvalidTripEndTime)
				return
			}
			require.NoError(t, err)
		})
	}
}

// freezeTimeNow pins timeNow for the duration of the test.
func freezeTimeNow(t *testing.T) time.Time {
	t.Helper()

	frozenTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	timeNow = func() time.Time { return frozenTime }
	t.Cleanup(func() { timeNow = time.Now })

	return frozenTime
}

type tripMomentCase struct {
	moment     time.Time
	name       string
	wantErr    bool
	wantErrDay bool
}

// tripMomentCases returns the moment cases shared by the trip moment
// validators. Each test decides which error a rejected moment must produce.
// Dates are calendar days, so a moment earlier on the same day is still a
// valid date (wantErrDay), while an explicit start/end time must not be in the
// past (wantErr).
func tripMomentCases(frozenTime time.Time) []tripMomentCase {
	return []tripMomentCase{
		{name: "valid future moment", moment: frozenTime.Add(24 * time.Hour)},
		{name: "valid current moment", moment: frozenTime},
		{name: "zero moment", moment: time.Time{}, wantErr: true, wantErrDay: true},
		{name: "past moment", moment: frozenTime.Add(-24 * time.Hour), wantErr: true, wantErrDay: true},
		{name: "far future moment", moment: frozenTime.Add(365 * 24 * time.Hour)},
		{name: "just one second in the past", moment: frozenTime.Add(-time.Second), wantErr: true},
		{name: "different timezone representing the same moment", moment: frozenTime.In(time.FixedZone("UTC+3", 3*3600))},
	}
}
