package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

func TestOpeningHours_Validate(t *testing.T) {
	t.Parallel()

	intPointer := func(value int) *int { return &value }

	tests := []struct {
		wantErr error
		name    string
		hours   OpeningHours
	}{
		{
			name:  "closed day without times",
			hours: OpeningHours{DayOfWeek: 1, IsClosed: true},
		},
		{
			name:  "open day",
			hours: OpeningHours{DayOfWeek: 1, OpensAt: intPointer(600), ClosesAt: intPointer(1200)},
		},
		{
			name:  "overnight close of the last day fits the week",
			hours: OpeningHours{DayOfWeek: 7, OpensAt: intPointer(7*MinutesPerDay - 60), ClosesAt: intPointer(7*MinutesPerDay + 60)},
		},
		{
			name:    "day zero",
			hours:   OpeningHours{DayOfWeek: 0, IsClosed: true},
			wantErr: core_errors.ErrInvalidDayOfWeek,
		},
		{
			name:    "day eight",
			hours:   OpeningHours{DayOfWeek: 8, IsClosed: true},
			wantErr: core_errors.ErrInvalidDayOfWeek,
		},
		{
			name:    "closed day with times",
			hours:   OpeningHours{DayOfWeek: 1, IsClosed: true, OpensAt: intPointer(600), ClosesAt: intPointer(1200)},
			wantErr: core_errors.ErrInvalidOpeningHours,
		},
		{
			name:    "open day without times",
			hours:   OpeningHours{DayOfWeek: 1},
			wantErr: core_errors.ErrInvalidOpeningHours,
		},
		{
			name:    "close before open",
			hours:   OpeningHours{DayOfWeek: 1, OpensAt: intPointer(1200), ClosesAt: intPointer(600)},
			wantErr: core_errors.ErrInvalidOpeningHours,
		},
		{
			name:    "close equals open",
			hours:   OpeningHours{DayOfWeek: 1, OpensAt: intPointer(600), ClosesAt: intPointer(600)},
			wantErr: core_errors.ErrInvalidOpeningHours,
		},
		{
			name:    "longer than a day",
			hours:   OpeningHours{DayOfWeek: 1, OpensAt: intPointer(0), ClosesAt: intPointer(MinutesPerDay + 1)},
			wantErr: core_errors.ErrInvalidOpeningHours,
		},
		{
			name:    "open before its day",
			hours:   OpeningHours{DayOfWeek: 2, OpensAt: intPointer(1), ClosesAt: intPointer(100)},
			wantErr: core_errors.ErrInvalidOpeningHours,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.hours.Validate()

			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestOpeningHourInterval_Validate(t *testing.T) {
	t.Parallel()

	intPointer := func(value int) *int { return &value }

	tests := []struct {
		wantErr  error
		interval OpeningHourInterval
		name     string
	}{
		{name: "full day effect", interval: OpeningHourInterval{}},
		{name: "lunch break", interval: OpeningHourInterval{OpensAt: intPointer(600), ClosesAt: intPointer(840)}},
		{name: "overnight", interval: OpeningHourInterval{OpensAt: intPointer(1320), ClosesAt: intPointer(1560)}},
		{
			name:     "only one bound",
			interval: OpeningHourInterval{OpensAt: intPointer(600)},
			wantErr:  core_errors.ErrInvalidExceptionInterval,
		},
		{
			name:     "negative open",
			interval: OpeningHourInterval{OpensAt: intPointer(-1), ClosesAt: intPointer(600)},
			wantErr:  core_errors.ErrInvalidExceptionInterval,
		},
		{
			name:     "open beyond the day",
			interval: OpeningHourInterval{OpensAt: intPointer(MinutesPerDay), ClosesAt: intPointer(MinutesPerDay + 60)},
			wantErr:  core_errors.ErrInvalidExceptionInterval,
		},
		{
			name:     "close before open",
			interval: OpeningHourInterval{OpensAt: intPointer(900), ClosesAt: intPointer(600)},
			wantErr:  core_errors.ErrInvalidExceptionInterval,
		},
		{
			name:     "longer than a day",
			interval: OpeningHourInterval{OpensAt: intPointer(0), ClosesAt: intPointer(MinutesPerDay + 1)},
			wantErr:  core_errors.ErrInvalidExceptionInterval,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.interval.Validate()

			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestOpeningHourException_Validate(t *testing.T) {
	t.Parallel()

	intPointer := func(value int) *int { return &value }
	valid := func() OpeningHourException {
		return OpeningHourException{
			ExceptionDate: time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC),
			Reason:        "New Year closure",
			IsClosed:      true,
		}
	}

	t.Run("valid closed day", func(t *testing.T) {
		t.Parallel()
		require.NoError(t, valid().Validate())
	})

	t.Run("valid partial day with source", func(t *testing.T) {
		t.Parallel()
		source := "https://example.com/news"
		exception := valid()
		exception.IsClosed = false
		exception.SourceURL = &source
		exception.Intervals = []OpeningHourInterval{{OpensAt: intPointer(600), ClosesAt: intPointer(840)}}
		require.NoError(t, exception.Validate())
	})

	t.Run("missing date", func(t *testing.T) {
		t.Parallel()
		exception := valid()
		exception.ExceptionDate = time.Time{}
		assert.ErrorIs(t, exception.Validate(), core_errors.ErrInvalidExceptionDate)
	})

	t.Run("empty reason", func(t *testing.T) {
		t.Parallel()
		exception := valid()
		exception.Reason = "  "
		assert.ErrorIs(t, exception.Validate(), core_errors.ErrInvalidExceptionReason)
	})

	t.Run("bad source", func(t *testing.T) {
		t.Parallel()
		source := "not a url"
		exception := valid()
		exception.SourceURL = &source
		assert.ErrorIs(t, exception.Validate(), core_errors.ErrInvalidWebsiteURL)
	})

	t.Run("bad interval", func(t *testing.T) {
		t.Parallel()
		exception := valid()
		exception.Intervals = []OpeningHourInterval{{OpensAt: intPointer(900), ClosesAt: intPointer(600)}}
		assert.ErrorIs(t, exception.Validate(), core_errors.ErrInvalidExceptionInterval)
	})
}

func TestRecurringException_Validate(t *testing.T) {
	t.Parallel()

	intPointer := func(value int) *int { return &value }
	annual := func() RecurringException {
		return RecurringException{
			RecurrenceType: RecurrenceAnnualDate,
			Month:          intPointer(12),
			DayOfMonth:     intPointer(31),
			ValidFrom:      time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			IsClosed:       true,
		}
	}
	nthWeekday := func() RecurringException {
		return RecurringException{
			RecurrenceType: RecurrenceNthWeekdayOfMonth,
			DayOfWeek:      intPointer(1),
			WeekOfMonth:    intPointer(1),
			ValidFrom:      time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			IsClosed:       true,
		}
	}

	tests := []struct {
		wantErr error
		mutate  func(exception *RecurringException)
		base    func() RecurringException
		name    string
	}{
		{name: "annual date", base: annual, mutate: func(*RecurringException) {}},
		{name: "nth weekday", base: nthWeekday, mutate: func(*RecurringException) {}},
		{
			name: "last weekday",
			base: nthWeekday,
			mutate: func(e *RecurringException) {
				*e.WeekOfMonth = -1
			},
		},
		{
			name: "leap day is allowed",
			base: annual,
			mutate: func(e *RecurringException) {
				*e.Month = 2
				*e.DayOfMonth = 29
			},
		},
		{
			name: "february 30 is rejected",
			base: annual,
			mutate: func(e *RecurringException) {
				*e.Month = 2
				*e.DayOfMonth = 30
			},
			wantErr: core_errors.ErrInvalidRecurrenceDay,
		},
		{
			name: "april 31 is rejected",
			base: annual,
			mutate: func(e *RecurringException) {
				*e.Month = 4
				*e.DayOfMonth = 31
			},
			wantErr: core_errors.ErrInvalidRecurrenceDay,
		},
		{
			name: "month zero",
			base: annual,
			mutate: func(e *RecurringException) {
				*e.Month = 0
			},
			wantErr: core_errors.ErrInvalidRecurrenceMonth,
		},
		{
			name: "annual with a weekday",
			base: annual,
			mutate: func(e *RecurringException) {
				e.DayOfWeek = intPointer(1)
			},
			wantErr: core_errors.ErrInvalidRecurrenceFields,
		},
		{
			name: "nth weekday without a week",
			base: nthWeekday,
			mutate: func(e *RecurringException) {
				e.WeekOfMonth = nil
			},
			wantErr: core_errors.ErrInvalidRecurrenceFields,
		},
		{
			name: "nth weekday out of range",
			base: nthWeekday,
			mutate: func(e *RecurringException) {
				*e.DayOfWeek = 8
			},
			wantErr: core_errors.ErrInvalidRecurrenceWeekday,
		},
		{
			name: "week zero",
			base: nthWeekday,
			mutate: func(e *RecurringException) {
				*e.WeekOfMonth = 0
			},
			wantErr: core_errors.ErrInvalidRecurrenceWeek,
		},
		{
			name: "week six",
			base: nthWeekday,
			mutate: func(e *RecurringException) {
				*e.WeekOfMonth = 6
			},
			wantErr: core_errors.ErrInvalidRecurrenceWeek,
		},
		{
			name: "unknown recurrence",
			base: annual,
			mutate: func(e *RecurringException) {
				e.RecurrenceType = "weekly"
			},
			wantErr: core_errors.ErrInvalidRecurrenceType,
		},
		{
			name: "missing valid from",
			base: annual,
			mutate: func(e *RecurringException) {
				e.ValidFrom = time.Time{}
			},
			wantErr: core_errors.ErrInvalidValidFrom,
		},
		{
			name: "valid until before valid from",
			base: annual,
			mutate: func(e *RecurringException) {
				until := e.ValidFrom.AddDate(-1, 0, 0)
				e.ValidUntil = &until
			},
			wantErr: core_errors.ErrInvalidValidUntil,
		},
		{
			name: "empty reason pointer",
			base: annual,
			mutate: func(e *RecurringException) {
				empty := " "
				e.Reason = &empty
			},
			wantErr: core_errors.ErrInvalidExceptionReason,
		},
		{
			name: "bad source",
			base: annual,
			mutate: func(e *RecurringException) {
				bad := "ftp://example.com"
				e.SourceURL = &bad
			},
			wantErr: core_errors.ErrInvalidWebsiteURL,
		},
		{
			name: "bad interval",
			base: annual,
			mutate: func(e *RecurringException) {
				e.Intervals = []OpeningHourInterval{{OpensAt: intPointer(10)}}
			},
			wantErr: core_errors.ErrInvalidExceptionInterval,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			exception := tt.base()
			tt.mutate(&exception)

			err := exception.Validate()

			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
