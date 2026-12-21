package places_osm_provider

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// openHour expects an open row of the given day with times relative to midnight.
func openHour(day, opens, closes int) domain.OpeningHours {
	opensAt := domain.DayOffset(day) + opens
	closesAt := domain.DayOffset(day) + closes
	return domain.OpeningHours{DayOfWeek: day, OpensAt: &opensAt, ClosesAt: &closesAt}
}

// closedHour expects a closed row of the given day.
func closedHour(day int) domain.OpeningHours {
	return domain.OpeningHours{DayOfWeek: day, IsClosed: true}
}

// interruptedException expects an exception with one interval.
func interruptedException(date time.Time, opens, closes int) domain.OpeningHourException {
	return domain.OpeningHourException{
		ExceptionDate: date,
		Reason:        defaultExceptionReason,
		Intervals:     []domain.OpeningHourInterval{{OpensAt: &opens, ClosesAt: &closes}},
	}
}

// closedException expects a full-day closure exception.
func closedException(date time.Time) domain.OpeningHourException {
	return domain.OpeningHourException{ExceptionDate: date, IsClosed: true, Reason: defaultExceptionReason}
}

// annualRecurring expects a closed annual recurring exception.
func annualRecurring(month, day int) domain.RecurringException {
	reason := defaultExceptionReason
	return domain.RecurringException{
		RecurrenceType: domain.RecurrenceAnnualDate,
		Month:          &month,
		DayOfMonth:     &day,
		ValidFrom:      validFromDate(fixedNow),
		IsClosed:       true,
		Reason:         &reason,
	}
}

// nthWeekdayRecurring expects a closed nth weekday recurring exception.
func nthWeekdayRecurring(day, week int) domain.RecurringException {
	reason := defaultExceptionReason
	return domain.RecurringException{
		RecurrenceType: domain.RecurrenceNthWeekdayOfMonth,
		DayOfWeek:      &day,
		WeekOfMonth:    &week,
		ValidFrom:      validFromDate(fixedNow),
		IsClosed:       true,
		Reason:         &reason,
	}
}

func TestParseOpeningHours(t *testing.T) {
	t.Parallel()

	allWeek := fullWeek()

	tests := []struct {
		name           string
		value          string
		wantWeekly     []domain.OpeningHours
		wantExceptions []domain.OpeningHourException
		wantRecurring  []domain.RecurringException
		wantOK         bool
	}{
		{
			name:   "weekday range",
			value:  "Mo-Fr 10:00-19:00",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1140),
				openHour(2, 600, 1140),
				openHour(3, 600, 1140),
				openHour(4, 600, 1140),
				openHour(5, 600, 1140),
			},
		},
		{
			name:   "closed weekend",
			value:  "Mo-Fr 09:00-18:00; Sa-Su off",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 540, 1080),
				openHour(2, 540, 1080),
				openHour(3, 540, 1080),
				openHour(4, 540, 1080),
				openHour(5, 540, 1080),
				closedHour(6),
				closedHour(7),
			},
		},
		{name: "round the clock", value: "24/7", wantOK: true, wantWeekly: allWeek},
		{name: "round the clock as one rule", value: "Mo-Fr 10:00-18:00; 24/7", wantOK: true, wantWeekly: allWeek},
		{
			name:   "overnight range",
			value:  "Sa 22:00-02:00",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(6, 1320, 120+minutesPerDay),
			},
		},
		{
			name:   "inherited days",
			value:  "Mo-Fr 08:00-12:00; 13:00-17:00",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 480, 720), openHour(1, 780, 1020),
				openHour(2, 480, 720), openHour(2, 780, 1020),
				openHour(3, 480, 720), openHour(3, 780, 1020),
				openHour(4, 480, 720), openHour(4, 780, 1020),
				openHour(5, 480, 720), openHour(5, 780, 1020),
			},
		},
		{
			name:   "day list",
			value:  "Mo,We 10:00-12:00",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 720), openHour(3, 600, 720),
			},
		},
		{
			name:   "range wrapping over Sunday",
			value:  "Sa-Mo 10:00-12:00",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 720), openHour(6, 600, 720), openHour(7, 600, 720),
			},
		},
		{
			name:       "overlapping ranges merge",
			value:      "Mo 10:00-14:00; Mo 12:00-16:00",
			wantOK:     true,
			wantWeekly: []domain.OpeningHours{openHour(1, 600, 960)},
		},
		{
			name:       "midnight end",
			value:      "Mo 10:00-24:00",
			wantOK:     true,
			wantWeekly: []domain.OpeningHours{openHour(1, 600, minutesPerDay)},
		},
		{
			name:   "one-off closed date",
			value:  "Mo-Su 10:00-20:00; 2026 Dec 31 off",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1200), openHour(2, 600, 1200), openHour(3, 600, 1200),
				openHour(4, 600, 1200), openHour(5, 600, 1200), openHour(6, 600, 1200),
				openHour(7, 600, 1200),
			},
			wantExceptions: []domain.OpeningHourException{
				closedException(time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)),
			},
		},
		{
			name:   "one-off shortened date",
			value:  "Mo-Fr 10:00-19:00; 2026 Dec 31 10:00-12:00",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1140), openHour(2, 600, 1140), openHour(3, 600, 1140),
				openHour(4, 600, 1140), openHour(5, 600, 1140),
			},
			wantExceptions: []domain.OpeningHourException{
				interruptedException(time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC), 600, 720),
			},
		},
		{
			name:   "annual closed date",
			value:  "Mo-Fr 10:00-19:00; Dec 25 off",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1140), openHour(2, 600, 1140), openHour(3, 600, 1140),
				openHour(4, 600, 1140), openHour(5, 600, 1140),
			},
			wantRecurring: []domain.RecurringException{annualRecurring(12, 25)},
		},
		{
			name:   "annual leap day is allowed",
			value:  "Mo-Fr 10:00-19:00; Feb 29 off",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1140), openHour(2, 600, 1140), openHour(3, 600, 1140),
				openHour(4, 600, 1140), openHour(5, 600, 1140),
			},
			wantRecurring: []domain.RecurringException{annualRecurring(2, 29)},
		},
		{
			name:   "first Monday of the month",
			value:  "Mo-Fr 10:00-19:00; Mo[1] off",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1140), openHour(2, 600, 1140), openHour(3, 600, 1140),
				openHour(4, 600, 1140), openHour(5, 600, 1140),
			},
			wantRecurring: []domain.RecurringException{nthWeekdayRecurring(1, 1)},
		},
		{
			name:   "last Sunday of the month",
			value:  "Mo-Fr 10:00-19:00; Su[-1] off",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1140), openHour(2, 600, 1140), openHour(3, 600, 1140),
				openHour(4, 600, 1140), openHour(5, 600, 1140),
			},
			wantRecurring: []domain.RecurringException{nthWeekdayRecurring(7, -1)},
		},
		{
			name:   "a later exception for the same date wins",
			value:  "Mo-Fr 10:00-19:00; Dec 25 off; Dec 25 10:00-12:00",
			wantOK: true,
			wantWeekly: []domain.OpeningHours{
				openHour(1, 600, 1140), openHour(2, 600, 1140), openHour(3, 600, 1140),
				openHour(4, 600, 1140), openHour(5, 600, 1140),
			},
			wantRecurring: []domain.RecurringException{
				func() domain.RecurringException {
					exception := annualRecurring(12, 25)
					exception.IsClosed = false
					opens, closes := 600, 720
					exception.Intervals = []domain.OpeningHourInterval{{OpensAt: &opens, ClosesAt: &closes}}
					return exception
				}(),
			},
		},
		{name: "empty", value: ""},
		{name: "days without times", value: "Mo"},
		{name: "sunrise and sunset", value: "Mo-Fr sunrise-sunset"},
		{name: "public holidays", value: "Mo-Fr 10:00-19:00; PH off"},
		{name: "comment", value: `Mo-Fr 10:00-19:00 || "по записи"`},
		{name: "week numbers", value: "week 1-5 Mo-Fr 10:00-19:00"},
		{name: "open ended time", value: "Mo-Fr 10:00+"},
		{name: "conflicting open and closed day", value: "Mo 10:00-14:00; Mo off"},
		{name: "impossible annual date", value: "Mo-Fr 10:00-19:00; Feb 30 off"},
		{name: "impossible one-off date", value: "Mo-Fr 10:00-19:00; 2026 Feb 29 off"},
		{name: "mixed week modifier", value: "Mo-Fr 10:00-19:00; Mo[1],Tu off"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := parseOpeningHours(tt.value, fixedNow)

			require.Equal(t, tt.wantOK, ok)
			if !tt.wantOK {
				assert.Empty(t, got.Weekly)
				assert.Empty(t, got.Exceptions)
				assert.Empty(t, got.Recurring)
				return
			}
			assert.Equal(t, tt.wantWeekly, got.Weekly)
			assert.Equal(t, tt.wantExceptions, got.Exceptions)
			assert.Equal(t, tt.wantRecurring, got.Recurring)
		})
	}
}

func TestMapElement_ParsesOpeningHours(t *testing.T) {
	t.Parallel()

	element := overpassElement{
		Type: "node", ID: 1, Lat: 56.3, Lon: 44.0,
		Tags: map[string]string{
			"name":          "Музей",
			"tourism":       "museum",
			"opening_hours": "Mo-Fr 10:00-19:00; Sa-Su off",
		},
	}

	place, ok := MapElement(element, "Nizhny Novgorod", fixedNow)

	require.True(t, ok)
	assert.Equal(t, domain.OpeningHoursStatusKnown, place.OpeningHoursStatus)
	require.Len(t, place.OpeningHours, 7)
	assert.Equal(t, openHour(1, 600, 1140), place.OpeningHours[0])
	assert.Equal(t, closedHour(6), place.OpeningHours[5])
}

func TestMapElement_IgnoresUnsupportedOpeningHours(t *testing.T) {
	t.Parallel()

	element := overpassElement{
		Type: "node", ID: 1, Lat: 56.3, Lon: 44.0,
		Tags: map[string]string{
			"name":          "Музей",
			"tourism":       "museum",
			"opening_hours": "Mo-Fr sunrise-sunset",
		},
	}

	place, ok := MapElement(element, "Nizhny Novgorod", fixedNow)

	require.True(t, ok)
	assert.Equal(t, domain.OpeningHoursStatusUnknown, place.OpeningHoursStatus)
	assert.Empty(t, place.OpeningHours)
}

// FuzzParseOpeningHours checks that the parser never panics and that every
// accepted row satisfies its database constraints.
func FuzzParseOpeningHours(f *testing.F) {
	for _, value := range []string{
		"Mo-Fr 10:00-19:00",
		"Mo-Fr 09:00-18:00; Sa-Su off",
		"24/7",
		"Sa 22:00-02:00",
		"Mo-Fr 08:00-12:00; 13:00-17:00",
		"Mo,We 10:00-12:00",
		"Sa-Mo 10:00-12:00",
		"Mo-Su 00:00-24:00",
		"Mo 00:00-24:00; Mo 23:00-01:00",
		"Mo-Su 10:00-20:00; Sa 12:00-18:00; PH off",
		"Mo-Fr 10:00-19:00; Dec 25 off",
		"Mo-Fr 10:00-19:00; 2026 Dec 31 10:00-12:00",
		"Mo-Fr 10:00-19:00; Mo[1] off",
		"",
	} {
		f.Add(value)
	}

	f.Fuzz(func(t *testing.T, value string) {
		parsed, ok := parseOpeningHours(value, fixedNow)
		if !ok {
			assert.Empty(t, parsed.Weekly)
			return
		}
		require.NotEmpty(t, parsed.Weekly)
		for _, hour := range parsed.Weekly {
			require.NoError(t, hour.Validate())
		}
		for _, exception := range parsed.Exceptions {
			require.NoError(t, exception.Validate())
		}
		for _, exception := range parsed.Recurring {
			require.NoError(t, exception.Validate())
		}
	})
}

func BenchmarkParseOpeningHours(b *testing.B) {
	for _, value := range []string{
		"Mo-Fr 10:00-19:00",
		"Mo-Su 10:00-20:00; Sa 12:00-18:00; PH off",
		"Mo-Fr 10:00-19:00; Dec 25 off; 2026 Dec 31 off; Mo[1] off",
	} {
		b.Run(value, func(b *testing.B) {
			for b.Loop() {
				parseOpeningHours(value, fixedNow)
			}
		})
	}
}
