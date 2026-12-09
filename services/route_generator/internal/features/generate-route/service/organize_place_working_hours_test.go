package generate_route_service

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

func scheduleForWeekDay(weekDay int, opensAt, closesAt int) generate_route_dto.Schedule {
	return generate_route_dto.Schedule{
		WeekDayNumber: weekDay,
		OpeningHours: domain.OpeningHours{
			OpensAt:  new(opensAt),
			ClosesAt: new(closesAt),
		},
	}
}

func TestDateToKey(t *testing.T) {
	tests := []struct {
		name string
		date time.Time
		want int
	}{
		{
			name: "monday",
			date: time.Date(2030, time.January, 7, 15, 30, 0, 0, time.UTC),
			want: 203000000 + 1*1000 + 7*10 + 0,
		},
		{
			name: "sunday",
			date: time.Date(2030, time.January, 13, 0, 0, 0, 0, time.UTC),
			want: 203000000 + 1*1000 + 13*10 + 6,
		},
		{
			name: "leap day",
			date: time.Date(2032, time.February, 29, 23, 59, 0, 0, time.UTC),
			want: 203200000 + 2*1000 + 29*10 + 6,
		},
		{
			name: "year boundary",
			date: time.Date(2030, time.December, 31, 12, 0, 0, 0, time.UTC),
			want: 203000000 + 12*1000 + 31*10 + 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, dateToKey(tt.date))
		})
	}
}

func TestKeyToDate(t *testing.T) {
	tests := []struct {
		name string
		key  int
		want time.Time
	}{
		{
			name: "monday",
			key:  dateToKey(time.Date(2030, time.January, 7, 0, 0, 0, 0, time.UTC)),
			want: time.Date(2030, time.January, 7, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "leap day",
			key:  dateToKey(time.Date(2032, time.February, 29, 0, 0, 0, 0, time.UTC)),
			want: time.Date(2032, time.February, 29, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "year boundary",
			key:  dateToKey(time.Date(2030, time.December, 31, 0, 0, 0, 0, time.UTC)),
			want: time.Date(2030, time.December, 31, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := keyToDate(tt.key, time.UTC)
			require.Equal(t, tt.want.Year(), got.Year())
			require.Equal(t, tt.want.Month(), got.Month())
			require.Equal(t, tt.want.Day(), got.Day())
			require.Equal(t, 0, got.Hour())
			require.Equal(t, 0, got.Minute())
			require.Equal(t, 0, got.Second())
			require.Equal(t, 0, got.Nanosecond())
		})
	}
}

func TestKeyToDate_PreservesTheLocation(t *testing.T) {
	location, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	date := time.Date(2030, time.May, 6, 10, 0, 0, 0, location)

	got := keyToDate(dateToKey(date), location)

	require.Equal(t, location, got.Location(), "the date must stay in the location it was built for")
	require.Equal(t, 2030, got.Year())
	require.Equal(t, time.May, got.Month())
	require.Equal(t, 6, got.Day())
}

func TestKeyToDate_NilLocationFallsBackToUTC(t *testing.T) {
	date := time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC)

	got := keyToDate(dateToKey(date), nil)

	require.Equal(t, time.UTC, got.Location())
	require.Equal(t, 2030, got.Year())
	require.Equal(t, time.May, got.Month())
	require.Equal(t, 6, got.Day())
}

func TestOrganizeWorkingHours(t *testing.T) {
	monday := time.Date(2030, time.May, 6, 9, 30, 0, 0, time.UTC)

	t.Run("single day with multiple intervals", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(1, 9, 13),
				scheduleForWeekDay(1, 14, 18),
			},
			nil,
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(13)}},
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(14), ClosesAt: new(18)}},
		}, workingHours)
	})

	t.Run("date range uses the matching weekday", func(t *testing.T) {
		end := monday.AddDate(0, 0, 2) // Monday..Wednesday
		workingHours, err := organizeWorkingHours(
			monday,
			end,
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(1, 9, 18),
				scheduleForWeekDay(2, 10, 19),
				scheduleForWeekDay(3, 11, 20),
			},
			nil,
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(18)}},
			{Date: time.Date(2030, time.May, 7, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(10), ClosesAt: new(19)}},
			{Date: time.Date(2030, time.May, 8, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(11), ClosesAt: new(20)}},
		}, workingHours)
	})

	t.Run("exception overrides recurring schedule", func(t *testing.T) {
		end := monday.AddDate(0, 0, 1)
		exceptionDate := monday

		workingHours, err := organizeWorkingHours(
			monday,
			end,
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(1, 9, 18),
				scheduleForWeekDay(2, 9, 18),
			},
			[]generate_route_dto.Exception{
				{
					ExceptionDate: exceptionDate,
					OpeningHours:  domain.OpeningHours{OpensAt: new(12), ClosesAt: new(16)},
				},
			},
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(12), ClosesAt: new(16)}},
			{Date: time.Date(2030, time.May, 7, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(18)}},
		}, workingHours)
	})

	t.Run("multiple exceptions on the same date are all kept", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			nil,
			[]generate_route_dto.Exception{
				{ExceptionDate: monday, OpeningHours: domain.OpeningHours{OpensAt: new(8), ClosesAt: new(12)}},
				{ExceptionDate: monday.Add(3 * time.Hour), OpeningHours: domain.OpeningHours{OpensAt: new(13), ClosesAt: new(17)}},
			},
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(8), ClosesAt: new(12)}},
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(13), ClosesAt: new(17)}},
		}, workingHours)
	})

	t.Run("closed exception is preserved", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{scheduleForWeekDay(1, 9, 18)},
			[]generate_route_dto.Exception{
				{ExceptionDate: monday, OpeningHours: domain.OpeningHours{IsClosed: true}},
			},
		)

		require.NoError(t, err)
		require.Len(t, workingHours, 1)
		assert.True(t, workingHours[0].IsClosed)
		assert.Nil(t, workingHours[0].OpensAt)
		assert.Nil(t, workingHours[0].ClosesAt)
	})

	t.Run("missing schedule for a date is an error", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{scheduleForWeekDay(2, 9, 18)},
			nil,
		)

		require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
		assert.Nil(t, workingHours)
	})

	t.Run("empty schedule without exceptions is an error", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday, monday, nil, nil)

		require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
		assert.Nil(t, workingHours)
	})

	t.Run("start after end produces no entries", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(monday.AddDate(0, 0, 1), monday, nil, nil)

		require.NoError(t, err)
		assert.NotNil(t, workingHours)
		assert.Empty(t, workingHours)
	})

	t.Run("closing time may be nil and is preserved", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{{
				WeekDayNumber: 1,
				OpeningHours:  domain.OpeningHours{OpensAt: new(9)},
			}},
			nil,
		)

		require.NoError(t, err)
		require.Len(t, workingHours, 1)
		require.NotNil(t, workingHours[0].OpensAt)
		assert.Equal(t, 9, *workingHours[0].OpensAt)
		assert.Nil(t, workingHours[0].ClosesAt)
	})
}

func TestOrganizeWorkingHours_EdgeCases(t *testing.T) {
	monday := time.Date(2030, time.May, 6, 9, 30, 0, 0, time.UTC)

	t.Run("date range crosses a month boundary", func(t *testing.T) {
		friday := time.Date(2030, time.May, 31, 0, 0, 0, 0, time.UTC)
		sunday := time.Date(2030, time.June, 2, 0, 0, 0, 0, time.UTC)

		workingHours, err := organizeWorkingHours(
			friday,
			sunday,
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(5, 9, 18),
				scheduleForWeekDay(6, 10, 16),
				scheduleForWeekDay(7, 11, 15),
			},
			nil,
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: friday, OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(18)}},
			{Date: friday.AddDate(0, 0, 1), OpeningHours: domain.OpeningHours{OpensAt: new(10), ClosesAt: new(16)}},
			{Date: sunday, OpeningHours: domain.OpeningHours{OpensAt: new(11), ClosesAt: new(15)}},
		}, workingHours)
	})

	t.Run("exception outside the trip range is ignored", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{scheduleForWeekDay(1, 9, 18)},
			[]generate_route_dto.Exception{
				{ExceptionDate: monday.AddDate(0, 0, 1), OpeningHours: domain.OpeningHours{IsClosed: true}},
			},
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(18)}},
		}, workingHours)
	})

	t.Run("exception replaces a missing recurring schedule", func(t *testing.T) {
		tuesday := monday.AddDate(0, 0, 1)

		workingHours, err := organizeWorkingHours(
			tuesday,
			tuesday,
			nil,
			[]generate_route_dto.Exception{
				{ExceptionDate: tuesday, OpeningHours: domain.OpeningHours{OpensAt: new(12), ClosesAt: new(16)}},
			},
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 7, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(12), ClosesAt: new(16)}},
		}, workingHours)
	})

	t.Run("duplicate recurring intervals are preserved", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(1, 9, 12),
				scheduleForWeekDay(1, 9, 12),
			},
			nil,
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(12)}},
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(12)}},
		}, workingHours)
	})

	t.Run("schedule entries for weekdays outside the range are ignored", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(1, 9, 18),
				scheduleForWeekDay(2, 10, 16),
				scheduleForWeekDay(7, 11, 15),
			},
			nil,
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(18)}},
		}, workingHours)
	})

	t.Run("exception overrides the recurring schedule for the same date", func(t *testing.T) {
		workingHours, err := organizeWorkingHours(
			monday,
			monday,
			[]generate_route_dto.Schedule{scheduleForWeekDay(1, 9, 18)},
			[]generate_route_dto.Exception{
				{ExceptionDate: monday, OpeningHours: domain.OpeningHours{IsClosed: true}},
			},
		)

		require.NoError(t, err)
		require.Len(t, workingHours, 1)
		assert.Equal(t, time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC), workingHours[0].Date)
		assert.True(t, workingHours[0].IsClosed)
		assert.Nil(t, workingHours[0].OpensAt)
		assert.Nil(t, workingHours[0].ClosesAt)
	})

	t.Run("multiple exceptions for the same date are all kept", func(t *testing.T) {
		mondayMidnight := time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC)

		workingHours, err := organizeWorkingHours(
			mondayMidnight,
			mondayMidnight,
			nil,
			[]generate_route_dto.Exception{
				{ExceptionDate: mondayMidnight, OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(12)}},
				{ExceptionDate: mondayMidnight, OpeningHours: domain.OpeningHours{OpensAt: new(14), ClosesAt: new(18)}},
			},
		)

		require.NoError(t, err)
		assert.ElementsMatch(t, []domain.WorkingHours{
			{Date: mondayMidnight, OpeningHours: domain.OpeningHours{OpensAt: new(9), ClosesAt: new(12)}},
			{Date: mondayMidnight, OpeningHours: domain.OpeningHours{OpensAt: new(14), ClosesAt: new(18)}},
		}, workingHours)
	})

	t.Run("a full week maps every weekday", func(t *testing.T) {
		mondayMidnight := time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC)
		sunday := mondayMidnight.AddDate(0, 0, 6)
		schedule := make([]generate_route_dto.Schedule, 0, 7)
		for weekDay := 1; weekDay <= 7; weekDay++ {
			schedule = append(schedule, scheduleForWeekDay(weekDay, 9+weekDay, 18+weekDay))
		}

		workingHours, err := organizeWorkingHours(mondayMidnight, sunday, schedule, nil)

		require.NoError(t, err)
		require.Len(t, workingHours, 7)

		byDate := make(map[time.Time]domain.WorkingHours, len(workingHours))
		for _, workingHour := range workingHours {
			byDate[workingHour.Date] = workingHour
		}
		for offset := 0; offset < 7; offset++ {
			date := mondayMidnight.AddDate(0, 0, offset)
			workingHour, ok := byDate[date]
			require.Truef(t, ok, "missing working hours for %s", date)
			require.NotNil(t, workingHour.OpensAt)
			assert.Equal(t, 9+offset+1, *workingHour.OpensAt)
		}
	})

	t.Run("date range across a DST transition keeps calendar days", func(t *testing.T) {
		location, err := time.LoadLocation("Europe/Berlin")
		require.NoError(t, err)

		saturday := time.Date(2030, time.March, 30, 12, 0, 0, 0, location)
		mondayAfterDST := time.Date(2030, time.April, 1, 12, 0, 0, 0, location)

		workingHours, err := organizeWorkingHours(
			saturday,
			mondayAfterDST,
			[]generate_route_dto.Schedule{
				scheduleForWeekDay(6, 9, 18), // Saturday
				scheduleForWeekDay(7, 9, 18), // Sunday (DST starts)
				scheduleForWeekDay(1, 9, 18), // Monday
			},
			nil,
		)

		require.NoError(t, err)
		require.Len(t, workingHours, 3)

		days := make([]int, 0, 3)
		for _, workingHour := range workingHours {
			assert.Equal(t, location, workingHour.Date.Location())
			assert.Equal(t, 0, workingHour.Date.Hour())
			days = append(days, workingHour.Date.Day())
		}
		assert.ElementsMatch(t, []int{30, 31, 1}, days)
	})

	t.Run("invalid weekday numbers cannot match a date", func(t *testing.T) {
		for _, weekDay := range []int{-1, 0, 8} {
			t.Run(fmt.Sprintf("weekday %d", weekDay), func(t *testing.T) {
				workingHours, err := organizeWorkingHours(
					monday,
					monday,
					[]generate_route_dto.Schedule{scheduleForWeekDay(weekDay, 9, 18)},
					nil,
				)

				require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
				assert.Nil(t, workingHours)
			})
		}
	})
}

func TestDateToKey_AllWeekDays(t *testing.T) {
	monday := time.Date(2030, time.May, 6, 0, 0, 0, 0, time.UTC)

	for offset := range 7 {
		date := monday.AddDate(0, 0, offset)
		want := 203000000 + 5*1000 + (6+offset)*10 + offset

		require.Equalf(t, want, dateToKey(date), "date %s", date)
	}
}

func TestOrganizePlacesWorkingHours(t *testing.T) {
	startDate := time.Date(2030, time.May, 6, 12, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 0, 1)

	t.Run("maps every place field", func(t *testing.T) {
		websiteURL := "https://example.com"
		phone := "+7-900-000-00-00"
		places := []generate_route_dto.PlaceRecord{
			{
				ID:                   10,
				CityName:             "Nizhny Novgorod",
				Name:                 "Kremlin",
				Description:          "Old fortress",
				PlaceType:            domain.PlaceTypeExterior,
				Categories:           []domain.Category{domain.CategoryHistorical},
				Interests:            []domain.Interest{domain.InterestHistory},
				Latitude:             56.3287,
				Longitude:            44.0020,
				Address:              "Kremlin st.",
				WebsiteURL:           &websiteURL,
				Phone:                &phone,
				VisitDurationMinutes: 90,
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Status:               "active",
				Schedule: []generate_route_dto.Schedule{
					scheduleForWeekDay(1, 9, 18),
					scheduleForWeekDay(2, 9, 18),
				},
			},
			{
				ID:                   20,
				Name:                 "Museum",
				PlaceType:            domain.PlaceTypeInterior,
				Latitude:             56.0,
				Longitude:            44.0,
				VisitDurationMinutes: 60,
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule: []generate_route_dto.Schedule{
					scheduleForWeekDay(1, 10, 17),
					scheduleForWeekDay(2, 10, 17),
				},
			},
		}

		organized, err := organizePlacesWorkingHours(&domain.Trip{StartDate: startDate, EndDate: endDate}, places)

		require.NoError(t, err)
		require.Len(t, organized, 2)

		first := organized[0]
		assert.Equal(t, 10, first.ID)
		assert.Equal(t, "Nizhny Novgorod", first.CityName)
		assert.Equal(t, "Kremlin", first.Name)
		assert.Equal(t, "Old fortress", first.Description)
		assert.Equal(t, domain.PlaceType(domain.PlaceTypeExterior), first.PlaceType)
		assert.Equal(t, []domain.Category{domain.CategoryHistorical}, first.Categories)
		assert.Equal(t, []domain.Interest{domain.InterestHistory}, first.Interests)
		assert.InDelta(t, 56.3287, first.Latitude, 1e-6)
		assert.InDelta(t, 44.0020, first.Longitude, 1e-6)
		assert.Equal(t, "Kremlin st.", first.Address)
		require.NotNil(t, first.WebsiteURL)
		assert.Equal(t, websiteURL, *first.WebsiteURL)
		require.NotNil(t, first.Phone)
		assert.Equal(t, phone, *first.Phone)
		assert.Equal(t, 90, first.VisitDurationMinutes)
		assert.Equal(t, domain.OpeningHoursStatusKnown, first.OpeningHoursStatus)
		assert.Equal(t, "active", first.Status)
		assert.Len(t, first.WorkingHours, 2)

		assert.Equal(t, 20, organized[1].ID)
	})

	t.Run("unrestricted place without a schedule is allowed", func(t *testing.T) {
		places := []generate_route_dto.PlaceRecord{
			{
				ID:                 1,
				Name:               "Embankment",
				OpeningHoursStatus: domain.OpeningHoursStatusUnrestricted,
			},
		}

		organized, err := organizePlacesWorkingHours(
			&domain.Trip{StartDate: startDate, EndDate: startDate},
			places,
		)

		require.NoError(t, err, "a place that is always open does not need a weekly schedule")
		require.Len(t, organized, 1)
		assert.Empty(t, organized[0].WorkingHours)
	})

	t.Run("empty input returns a non-nil empty slice", func(t *testing.T) {
		organized, err := organizePlacesWorkingHours(&domain.Trip{}, nil)

		require.NoError(t, err)
		require.NotNil(t, organized)
		assert.Empty(t, organized)
	})

	t.Run("error from any place stops processing", func(t *testing.T) {
		places := []generate_route_dto.PlaceRecord{
			{
				ID:                 1,
				OpeningHoursStatus: domain.OpeningHoursStatusKnown,
				Schedule:           []generate_route_dto.Schedule{scheduleForWeekDay(1, 9, 18)},
			},
			{
				ID:                 2,
				OpeningHoursStatus: domain.OpeningHoursStatusKnown,
				Schedule:           []generate_route_dto.Schedule{scheduleForWeekDay(2, 9, 18)},
			},
		}

		organized, err := organizePlacesWorkingHours(
			&domain.Trip{StartDate: startDate, EndDate: startDate},
			places,
		)

		require.ErrorIs(t, err, core_errors.ErrInvalidWorkingHoursData)
		assert.Nil(t, organized)
	})
}

// BUG(T10b): the "unknown" opening-hours status is a first-class domain value,
// but organizePlacesWorkingHours treats it as an unsupported status and aborts
// the whole route. Unknown hours must behave like unrestricted hours.
func TestOrganizePlacesWorkingHours_UnknownStatusIsAccepted_Bug10b(t *testing.T) {
	date := time.Date(2030, time.May, 6, 12, 0, 0, 0, time.UTC)
	places := []generate_route_dto.PlaceRecord{
		{
			ID:                 1,
			Name:               "Place with unknown hours",
			OpeningHoursStatus: domain.OpeningHoursStatusUnknown,
		},
	}

	organized, err := organizePlacesWorkingHours(
		&domain.Trip{StartDate: date, EndDate: date},
		places,
	)

	require.NoError(t, err, "the unknown status is valid and must not be rejected")
	require.Len(t, organized, 1)
	assert.Equal(t, domain.OpeningHoursStatusUnknown, organized[0].OpeningHoursStatus)
	assert.Empty(t, organized[0].WorkingHours)
}
