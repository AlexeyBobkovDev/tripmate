package places_twogis_provider

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// weekdayNumbers maps the 2GIS schedule keys to ISO weekdays.
var weekdayNumbers = map[string]int{
	"Mon": 1,
	"Tue": 2,
	"Wed": 3,
	"Thu": 4,
	"Fri": 5,
	"Sat": 6,
	"Sun": 7,
}

// weekdayOrder fixes the iteration order so the stored rows are deterministic.
var weekdayOrder = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

// scheduleReason is stored on the one-off exceptions built from special dates.
const scheduleReason = "2GIS special schedule"

// openingHoursFor converts the 2GIS weekly schedule and special dates into the
// stored status, weekly rows and one-off exceptions. Without a schedule the
// status comes from the categories, like the OSM provider does.
func openingHoursFor(
	schedule map[string]daySchedule,
	special []scheduleSpecial,
	categories []domain.Category,
) (domain.OpeningHoursStatus, []domain.OpeningHours, []domain.OpeningHourException) {
	weekly := make([]domain.OpeningHours, 0, len(schedule))
	for _, key := range weekdayOrder {
		day, ok := schedule[key]
		if !ok {
			continue
		}
		weekly = append(weekly, dayHours(weekdayNumbers[key], day)...)
	}
	weekly = uniqueHours(weekly)

	exceptions := make([]domain.OpeningHourException, 0, len(special))
	for _, entry := range special {
		if exception, ok := specialException(entry); ok {
			exceptions = append(exceptions, exception)
		}
	}

	if len(weekly) > 0 {
		return domain.OpeningHoursStatusKnown, weekly, exceptions
	}
	return openingHoursStatusFor(categories), nil, exceptions
}

// dayHours converts one day entry into weekly rows: a day off becomes an
// explicit closed row, a 24/7 day a full-day row, and every working range its
// own row with a close after midnight moved past the end of the day.
func dayHours(dayOfWeek int, day daySchedule) []domain.OpeningHours {
	if day.DayOff || day.IsDayOff {
		return []domain.OpeningHours{{DayOfWeek: dayOfWeek, IsClosed: true}}
	}

	offset := domain.DayOffset(dayOfWeek)
	if day.Is24x7 {
		opens, closes := offset, offset+domain.MinutesPerDay
		return []domain.OpeningHours{{DayOfWeek: dayOfWeek, OpensAt: &opens, ClosesAt: &closes}}
	}

	rows := make([]domain.OpeningHours, 0, len(day.WorkingHours))
	for _, hours := range day.WorkingHours {
		opensAt, ok := clockMinutes(hours.From)
		if !ok {
			continue
		}
		closesAt, ok := clockMinutes(hours.To)
		if !ok {
			continue
		}
		if closesAt <= opensAt {
			closesAt += domain.MinutesPerDay
		}
		opens, closes := offset+opensAt, offset+closesAt
		row := domain.OpeningHours{DayOfWeek: dayOfWeek, OpensAt: &opens, ClosesAt: &closes}
		if err := row.Validate(); err != nil {
			continue
		}
		rows = append(rows, row)
	}
	return rows
}

// specialException converts one special date. An entry without working hours
// means the object is closed that day; an unparsable date or empty set of
// intervals is dropped.
func specialException(entry scheduleSpecial) (domain.OpeningHourException, bool) {
	date, err := time.Parse("2006-01-02", strings.TrimSpace(entry.Date))
	if err != nil {
		return domain.OpeningHourException{}, false
	}
	exception := domain.OpeningHourException{
		ExceptionDate: date,
		Reason:        scheduleReason,
	}
	if len(entry.WorkingHours) == 0 {
		exception.IsClosed = true
		return exception, true
	}
	for _, hours := range entry.WorkingHours {
		opensAt, ok := clockMinutes(hours.From)
		if !ok {
			continue
		}
		closesAt, ok := clockMinutes(hours.To)
		if !ok {
			continue
		}
		if closesAt <= opensAt {
			closesAt += domain.MinutesPerDay
		}
		opens, closes := opensAt, closesAt
		interval := domain.OpeningHourInterval{OpensAt: &opens, ClosesAt: &closes}
		if err := interval.Validate(); err != nil {
			continue
		}
		exception.Intervals = append(exception.Intervals, interval)
	}
	if len(exception.Intervals) == 0 {
		return domain.OpeningHourException{}, false
	}
	return exception, true
}

// clockMinutes parses an "HH:MM" time into minutes from midnight. "24:00" is
// accepted as a close time and rejected later when used as an opening time.
func clockMinutes(value *string) (int, bool) {
	if value == nil {
		return 0, false
	}
	parts := strings.Split(strings.TrimSpace(*value), ":")
	if len(parts) != 2 {
		return 0, false
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil || hours < 0 || hours > 24 {
		return 0, false
	}
	minutes, err := strconv.Atoi(parts[1])
	if err != nil || minutes < 0 || minutes > 59 {
		return 0, false
	}
	total := hours*60 + minutes
	if total > domain.MinutesPerDay {
		return 0, false
	}
	return total, true
}

// uniqueHours drops duplicate rows, comparing pointer fields by value.
func uniqueHours(rows []domain.OpeningHours) []domain.OpeningHours {
	seen := make(map[string]struct{}, len(rows))
	unique := rows[:0]
	for _, row := range rows {
		key := hoursKey(row)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, row)
	}
	return unique
}

// hoursKey renders one row for deduplication.
func hoursKey(row domain.OpeningHours) string {
	opens, closes := -1, -1
	if row.OpensAt != nil {
		opens = *row.OpensAt
	}
	if row.ClosesAt != nil {
		closes = *row.ClosesAt
	}
	return fmt.Sprintf("%d/%d/%d/%t", row.DayOfWeek, opens, closes, row.IsClosed)
}

// unrestrictedCategories are categories that are open to everyone at any time.
var unrestrictedCategories = map[domain.Category]struct{}{
	domain.CategoryPark:        {},
	domain.CategoryGarden:      {},
	domain.CategorySquare:      {},
	domain.CategoryStreet:      {},
	domain.CategoryObservation: {},
	domain.CategoryMonument:    {},
	domain.CategoryHistorical:  {},
}

// openingHoursStatusFor marks open-air categories as unrestricted and
// everything else as unknown when the source has no schedule.
func openingHoursStatusFor(categories []domain.Category) domain.OpeningHoursStatus {
	for _, category := range categories {
		if _, ok := unrestrictedCategories[category]; !ok {
			return domain.OpeningHoursStatusUnknown
		}
	}
	return domain.OpeningHoursStatusUnrestricted
}
