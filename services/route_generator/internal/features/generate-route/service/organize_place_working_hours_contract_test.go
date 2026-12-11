package generate_route_service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

// These are contract tests: they describe the behavior the functions must have,
// not the behavior they happen to have today. A failing test here means the
// implementation must change, not the test.
//
// Unit contract assumed here: OpensAt/ClosesAt are minutes from midnight of
// WorkingHours.Date for BOTH the recurring schedule and the exceptions
// (ClosesAt may exceed 1440 for an interval that ends after midnight). The
// repository normalizes the database representation to this unit before
// calling organizeWorkingHours.

func dateAtMidnight(year int, month time.Month, dayOfMonth int, location *time.Location) time.Time {
	return time.Date(year, month, dayOfMonth, 0, 0, 0, 0, location)
}

var closedOpeningHours = domain.OpeningHours{IsClosed: true}

func TestOrganizeWorkingHours_Contract_IsDeterministicAndChronological(t *testing.T) {
	monday := dateAtMidnight(2030, time.May, 6, time.UTC)
	want := []domain.WorkingHours{
		{Date: monday, OpensAt: new(9), ClosesAt: new(18)},
		{Date: monday.AddDate(0, 0, 1), OpensAt: new(10), ClosesAt: new(19)},
		{Date: monday.AddDate(0, 0, 2), OpensAt: new(11), ClosesAt: new(20)},
	}

	// The map-based implementation randomizes iteration order, so one run can
	// accidentally be correct. Repeating the call makes the check honest.
	for attempt := range 10 {
		workingHours, err := organizeWorkingHours(
			monday,
			monday.AddDate(0, 0, 2),
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(3, 11, 20),
				scheduleForWeekDay(1, 9, 18),
				scheduleForWeekDay(2, 10, 19),
			},
			nil,
		)

		require.NoError(t, err)
		require.Equalf(
			t,
			want,
			workingHours,
			"attempt %d: the result must be deterministic and in chronological order",
			attempt,
		)
	}
}

func TestOrganizeWorkingHours_Contract_ExceptionShape(t *testing.T) {
	monday := dateAtMidnight(2030, time.May, 6, time.UTC)

	t.Run("open exception without intervals is invalid", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, []generate_route_dto.Exception{
			{ExceptionDate: monday},
		})

		require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
		assert.Nil(t, workingHours)
	})

	t.Run("closed exception without intervals is kept", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, []generate_route_dto.Exception{
			{ExceptionDate: monday, IsClosed: true},
		})

		require.NoError(t, err)
		require.Equal(t, []domain.WorkingHours{
			{Date: monday, OpeningHours: closedOpeningHours},
		}, workingHours)
	})

	t.Run("exception with an opening but no closing time is invalid", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, []generate_route_dto.Exception{
			{ExceptionDate: monday, OpensAt: new(9)},
		})

		require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
		assert.Nil(t, workingHours)
	})

	t.Run("exception with a closing but no opening time is invalid", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, []generate_route_dto.Exception{
			{ExceptionDate: monday, ClosesAt: new(18)},
		})

		require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
		assert.Nil(t, workingHours)
	})

	t.Run("closed exception with intervals is invalid", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, []generate_route_dto.Exception{
			{ExceptionDate: monday, IsClosed: true, OpensAt: new(9), ClosesAt: new(12)},
		})

		require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
		assert.Nil(t, workingHours)
	})
}

func TestOrganizeWorkingHours_Contract_ExceptionOnMiddleDayOverridesOnlyThatDay(t *testing.T) {
	monday := dateAtMidnight(2030, time.May, 6, time.UTC)
	tuesday := monday.AddDate(0, 0, 1)
	wednesday := monday.AddDate(0, 0, 2)

	workingHours, err := organizeWorkingHours(
		monday,
		wednesday,
		[]generate_route_dto.Schedule{
			scheduleForWeekDay(1, 9, 18),
			scheduleForWeekDay(2, 9, 18),
			scheduleForWeekDay(3, 9, 18),
		},
		[]generate_route_dto.Exception{
			{ExceptionDate: tuesday, OpensAt: new(12), ClosesAt: new(16)},
		},
	)

	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.WorkingHours{
		{Date: monday, OpensAt: new(9), ClosesAt: new(18)},
		{Date: tuesday, OpensAt: new(12), ClosesAt: new(16)},
		{Date: wednesday, OpensAt: new(9), ClosesAt: new(18)},
	}, workingHours)
}

func TestOrganizeWorkingHours_Contract_ClosedExceptionOnMiddleDayOnlyClosesThatDay(t *testing.T) {
	monday := dateAtMidnight(2030, time.May, 6, time.UTC)
	tuesday := monday.AddDate(0, 0, 1)
	wednesday := monday.AddDate(0, 0, 2)

	workingHours, err := organizeWorkingHours(
		monday,
		wednesday,
		[]generate_route_dto.Schedule{
			scheduleForWeekDay(1, 9, 18),
			scheduleForWeekDay(2, 9, 18),
			scheduleForWeekDay(3, 9, 18),
		},
		[]generate_route_dto.Exception{
			{ExceptionDate: tuesday, IsClosed: true},
		},
	)

	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.WorkingHours{
		{Date: monday, OpensAt: new(9), ClosesAt: new(18)},
		{Date: tuesday, OpeningHours: closedOpeningHours},
		{Date: wednesday, OpensAt: new(9), ClosesAt: new(18)},
	}, workingHours)
}

func TestOrganizeWorkingHours_Contract_EndDateWithEarlierClockTimeStillIncludesItsDay(t *testing.T) {
	start := time.Date(2030, time.May, 6, 9, 30, 0, 0, time.UTC)
	end := time.Date(2030, time.May, 7, 0, 0, 0, 0, time.UTC)

	workingHours, err := organizeWorkingHours(
		start,
		end,
		[]generate_route_dto.Schedule{
			scheduleForWeekDay(1, 9, 18),
			scheduleForWeekDay(2, 10, 19),
		},
		nil,
	)

	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.WorkingHours{
		{Date: dateAtMidnight(2030, time.May, 6, time.UTC), OpensAt: new(9), ClosesAt: new(18)},
		{Date: dateAtMidnight(2030, time.May, 7, time.UTC), OpensAt: new(10), ClosesAt: new(19)},
	}, workingHours)
}

func TestOrganizeWorkingHours_Contract_RangeAcrossYearBoundary(t *testing.T) {
	// 2030-12-30 is a Monday.
	monday := dateAtMidnight(2030, time.December, 30, time.UTC)

	workingHours, err := organizeWorkingHours(
		monday,
		monday.AddDate(0, 0, 3), // Monday..Thursday, crossing into 2031
		[]generate_route_dto.Schedule{
			scheduleForWeekDay(1, 9, 18),
			scheduleForWeekDay(2, 10, 19),
			scheduleForWeekDay(3, 11, 20),
			scheduleForWeekDay(4, 12, 21),
		},
		nil,
	)

	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.WorkingHours{
		{Date: monday, OpensAt: new(9), ClosesAt: new(18)},
		{Date: monday.AddDate(0, 0, 1), OpensAt: new(10), ClosesAt: new(19)},
		{Date: monday.AddDate(0, 0, 2), OpensAt: new(11), ClosesAt: new(20)},
		{Date: monday.AddDate(0, 0, 3), OpensAt: new(12), ClosesAt: new(21)},
	}, workingHours)
}

func TestOrganizeWorkingHours_Contract_KeepsOvernightAndFullDayIntervals(t *testing.T) {
	monday := dateAtMidnight(2030, time.May, 6, time.UTC)

	t.Run("overnight interval", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, []generate_route_dto.Exception{
			{ExceptionDate: monday, OpensAt: new(22 * 60), ClosesAt: new(26 * 60)},
		})

		require.NoError(t, err)
		require.Len(t, workingHours, 1)
		require.NotNil(t, workingHours[0].OpensAt)
		require.NotNil(t, workingHours[0].ClosesAt)
		assert.Equal(t, 22*60, *workingHours[0].OpensAt)
		assert.Equal(t, 26*60, *workingHours[0].ClosesAt, "an interval ending after midnight keeps a closing time above 1440")
	})

	t.Run("all-day interval", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, []generate_route_dto.Exception{
			{ExceptionDate: monday, OpensAt: new(0), ClosesAt: new(24 * 60)},
		})

		require.NoError(t, err)
		require.Len(t, workingHours, 1)
		require.NotNil(t, workingHours[0].OpensAt)
		require.NotNil(t, workingHours[0].ClosesAt)
		assert.Equal(t, 0, *workingHours[0].OpensAt)
		assert.Equal(t, 24*60, *workingHours[0].ClosesAt)
	})
}

func TestOrganizeWorkingHours_Contract_WeeklyClosedDayIsKept(t *testing.T) {
	monday := dateAtMidnight(2030, time.May, 6, time.UTC)

	workingHours, err := organizeWorkingHours(
		monday,
		monday,
		[]generate_route_dto.Schedule{
			{WeekDayNumber: 1, IsClosed: true},
		},
		nil,
	)

	require.NoError(t, err)
	require.Equal(t, []domain.WorkingHours{
		{Date: monday, OpeningHours: closedOpeningHours},
	}, workingHours)
}

func TestDateToKey_Contract_RoundTripsEveryDayOfALeapYear(t *testing.T) {
	date := dateAtMidnight(2032, time.January, 1, time.UTC)
	keys := make(map[int]time.Time, 366)

	for date.Year() == 2032 {
		key := dateToKey(date)

		previous, duplicate := keys[key]
		require.Falsef(t, duplicate, "key %d is produced by both %s and %s", key, previous, date)
		keys[key] = date

		decoded := keyToDate(key, time.UTC)
		require.Equalf(t, date, decoded, "date %s must round-trip through its key", date)

		date = date.AddDate(0, 0, 1)
	}

	require.Len(t, keys, 366)
}

func TestOrganizePlacesWorkingHours_Contract_ExceptionOnSecondDayIsUsed(t *testing.T) {
	start := dateAtMidnight(2030, time.May, 6, time.UTC)
	secondDay := start.AddDate(0, 0, 1)

	places := []generate_route_dto.PlaceRecord{
		{
			ID:                 1,
			Name:               "Kremlin",
			OpeningHoursStatus: domain.OpeningHoursStatusKnown,
			Schedule: []generate_route_dto.Schedule{
				scheduleForWeekDay(1, 9, 18),
				scheduleForWeekDay(2, 9, 18),
			},
			// The repository must fetch exceptions for the whole trip range,
			// not only for the first day.
			Exceptions: []generate_route_dto.Exception{
				{ExceptionDate: secondDay, OpensAt: new(12), ClosesAt: new(16)},
			},
		},
	}

	organized, err := organizePlacesWorkingHours(&domain.Trip{StartDate: start, EndDate: secondDay}, places)

	require.NoError(t, err)
	require.Len(t, organized, 1)
	assert.ElementsMatch(t, []domain.WorkingHours{
		{Date: start, OpensAt: new(9), ClosesAt: new(18)},
		{Date: secondDay, OpensAt: new(12), ClosesAt: new(16)},
	}, organized[0].WorkingHours)
}
