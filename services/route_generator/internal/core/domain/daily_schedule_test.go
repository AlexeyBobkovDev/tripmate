package domain

import (
	"testing"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func validDailySchedule() DailySchedule {
	return DailySchedule{
		StartTime: "09:00",
		EndTime:   "18:00",
	}
}

// timeRangeCases covers the LocalTime window rules shared by start/end pair
// validators. It only holds data; each test keeps its own loop and assertions.
type timeRangeCase struct {
	wantErr error
	name    string
	start   LocalTime
	end     LocalTime
}

var timeRangeCases = []timeRangeCase{
	{name: "typical window", start: "09:00", end: "18:00"},
	{name: "same start and end", start: "12:00", end: "12:00", wantErr: core_errors.ErrInvalidTripEndTime},
	{name: "midnight to almost midnight", start: "00:00", end: "23:59"},
	{name: "single digit start hour", start: "9:00", end: "18:00"},
	{name: "single digit end hour", start: "09:00", end: "9:30"},
	{name: "one minute long window", start: "09:00", end: "09:01"},
	{name: "one minute before midnight", start: "23:58", end: "23:59"},
	{name: "empty start time", start: "", end: "18:00", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "empty end time", start: "09:00", end: "", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "invalid start time", start: "9", end: "18:00", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "invalid end time", start: "09:00", end: "25:00", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "end hour out of range", start: "09:00", end: "24:00", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "invalid start minute", start: "09:5", end: "18:00", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "invalid end minute", start: "09:00", end: "18:5", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "start time with whitespace", start: " 09:00", end: "18:00", wantErr: core_errors.ErrInvalidLocalTime},
	{name: "start after end", start: "18:00", end: "09:00", wantErr: core_errors.ErrInvalidTripEndTime},
	{name: "start one minute after end", start: "09:01", end: "09:00", wantErr: core_errors.ErrInvalidTripEndTime},
	{name: "typical hours in wrong order", start: "10:00", end: "09:59", wantErr: core_errors.ErrInvalidTripEndTime},
	{name: "almost full day in wrong order", start: "23:59", end: "00:00", wantErr: core_errors.ErrInvalidTripEndTime},
	{name: "both times invalid reports start error first", start: "", end: "25:00", wantErr: core_errors.ErrInvalidLocalTime},
}

func TestDailySchedule_Validate(t *testing.T) {
	t.Parallel()

	for _, tt := range timeRangeCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := DailySchedule{StartTime: tt.start, EndTime: tt.end}.Validate()

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestDailySchedule_Validate_ZeroValue(t *testing.T) {
	t.Parallel()

	var schedule DailySchedule

	require.ErrorIs(t, schedule.Validate(), core_errors.ErrInvalidLocalTime)
}

func TestDailySchedule_Validate_DoesNotMutateSchedule(t *testing.T) {
	t.Parallel()

	schedule := validDailySchedule()
	before := schedule

	require.NoError(t, schedule.Validate())
	require.Equal(t, before, schedule)
}
