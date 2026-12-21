package places_osm_provider

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

const (
	// minutesPerDay is the number of minutes in one day.
	minutesPerDay = domain.MinutesPerDay
	// daysPerWeek is the number of days in a week.
	daysPerWeek = domain.DaysPerWeek
	// defaultExceptionReason is stored as the exception reason, which the
	// database requires to be non-empty; OSM rarely carries a reason.
	defaultExceptionReason = "OSM opening_hours exception"
)

// weekdayAbbreviations maps the OSM day abbreviations to ISO day numbers
// (Monday = 1), which is the encoding of place_opening_hours.day_of_week.
var weekdayAbbreviations = map[string]int{
	"Mo": 1,
	"Tu": 2,
	"We": 3,
	"Th": 4,
	"Fr": 5,
	"Sa": 6,
	"Su": 7,
}

// monthAbbreviations maps the OSM month abbreviations to time.Month.
var monthAbbreviations = map[string]time.Month{
	"Jan": time.January,
	"Feb": time.February,
	"Mar": time.March,
	"Apr": time.April,
	"May": time.May,
	"Jun": time.June,
	"Jul": time.July,
	"Aug": time.August,
	"Sep": time.September,
	"Oct": time.October,
	"Nov": time.November,
	"Dec": time.December,
}

// openingHours is the parsed projection of one OSM opening_hours value.
type openingHours struct {
	// Weekly are the rows of place_opening_hours.
	Weekly []domain.OpeningHours
	// Exceptions are the one-off rows of place_opening_hour_exceptions.
	Exceptions []domain.OpeningHourException
	// Recurring are the rows of place_opening_hour_recurring_exceptions.
	Recurring []domain.RecurringException
}

// minuteRange is a start and end offset in minutes from midnight. The end may
// exceed one day for ranges that close after midnight.
type minuteRange struct {
	start int
	end   int
}

// ruleDate is the date prefix of an exception rule. A zero year means an
// annual date that repeats every year.
type ruleDate struct {
	month time.Month
	day   int
	year  int
}

// openRule is one parsed rule of an opening_hours expression: a weekly rule,
// a date exception (date set) or a monthly exception (week set).
type openRule struct {
	// date is set for a date exception.
	date *ruleDate
	// week is set for a monthly exception.
	week *int
	// days are the ISO weekdays the rule applies to.
	days []int
	// ranges are opening times in minutes from midnight.
	ranges []minuteRange
	// closed marks a rule that closes instead of opens.
	closed bool
}

// parseOpeningHours parses the conservative subset of the OSM opening_hours
// syntax that maps cleanly onto the route_generator tables: weekly rows plus
// date and monthly exceptions. Anything outside the subset reports false, so
// the caller keeps the place without hours instead of storing a wrong
// schedule. now anchors the valid_from of recurring exceptions.
func parseOpeningHours(value string, now time.Time) (openingHours, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return openingHours{}, false
	}
	if value == "24/7" {
		return openingHours{Weekly: fullWeek()}, true
	}

	var rules []openRule
	lastDays := []int(nil)
	for raw := range strings.SplitSeq(value, ";") {
		rule, ok := parseOpeningRule(strings.TrimSpace(raw))
		if !ok {
			return openingHours{}, false
		}
		if rule.date == nil {
			if len(rule.days) == 0 {
				if len(lastDays) == 0 {
					return openingHours{}, false
				}
				rule.days = lastDays
			}
			if rule.week == nil {
				lastDays = rule.days
			}
		}
		rules = append(rules, rule)
	}
	return assembleOpeningHours(rules, now)
}

// parseOpeningRule parses one semicolon separated rule such as
// "Mo-Fr 10:00-19:00", "Su off", "Dec 25 off" or "Mo[1] 10:00-12:00". The date
// prefix is read before spaces are removed, because "Dec 31 10:00" and
// "Dec 3 110:00" are ambiguous once compacted.
func parseOpeningRule(raw string) (openRule, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return openRule{}, false
	}
	if date, rest, ok := parseDatePrefix(raw); ok {
		return parseDateRule(date, strings.ReplaceAll(rest, " ", ""))
	}

	rule := strings.ReplaceAll(raw, " ", "")
	if rule == "24/7" {
		return openRule{days: allDays(), ranges: []minuteRange{{start: 0, end: minutesPerDay}}}, true
	}

	items, times, ok := splitDayPrefix(rule)
	if !ok {
		return openRule{}, false
	}
	days, week, ok := collectDayItems(items)
	if !ok {
		return openRule{}, false
	}
	if times == "off" || times == "closed" {
		return openRule{days: days, week: week, closed: true}, true
	}
	ranges, ok := parseTimeRanges(times)
	if !ok {
		return openRule{}, false
	}
	return openRule{days: days, week: week, ranges: ranges}, true
}

// parseDateRule builds the exception rule for a date prefix.
func parseDateRule(date ruleDate, times string) (openRule, bool) {
	if times == "off" || times == "closed" {
		return openRule{date: &date, closed: true}, true
	}
	ranges, ok := parseTimeRanges(times)
	if !ok {
		return openRule{}, false
	}
	return openRule{date: &date, ranges: ranges}, true
}

// collectDayItems flattens parsed day tokens. A week modifier turns the rule
// into a monthly exception, so it must be equal for every token of the rule.
func collectDayItems(items []dayItem) ([]int, *int, bool) {
	days := make([]int, 0, len(items))
	week := (*int)(nil)
	withWeek := 0
	for _, item := range items {
		days = append(days, item.days...)
		if item.week == nil {
			continue
		}
		withWeek++
		if week != nil && *week != *item.week {
			return nil, nil, false
		}
		week = item.week
	}
	if withWeek != 0 && withWeek != len(items) {
		return nil, nil, false
	}
	return days, week, true
}

// parseDatePrefix reads an optional year, a month abbreviation and a day
// number from the start of a rule that still contains its spaces. It reports
// false when the rule does not start with a date.
func parseDatePrefix(rule string) (ruleDate, string, bool) {
	rest := strings.TrimSpace(rule)
	year := 0
	if len(rest) >= 5 && isDigits(rest[:4]) && rest[4] == ' ' {
		parsedYear, parseErr := strconv.Atoi(rest[:4])
		if parseErr != nil {
			return ruleDate{}, "", false
		}
		year = parsedYear
		rest = strings.TrimSpace(rest[4:])
		if year < 1 {
			return ruleDate{}, "", false
		}
	}
	if len(rest) < 4 {
		return ruleDate{}, "", false
	}
	month, ok := monthAbbreviations[rest[:3]]
	if !ok {
		return ruleDate{}, "", false
	}
	rest = strings.TrimPrefix(rest[3:], " ")
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return ruleDate{}, "", false
	}
	day, err := strconv.Atoi(rest[:end])
	if err != nil || day < 1 || day > 31 {
		return ruleDate{}, "", false
	}
	return ruleDate{year: year, month: month, day: day}, strings.TrimSpace(rest[end:]), true
}

// isDigits reports whether value consists of decimal digits only.
func isDigits(value string) bool {
	for index := range len(value) {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}

// dayItem is one parsed day token: one or more ISO days and an optional
// week-of-month modifier from the "[n]" syntax.
type dayItem struct {
	week *int
	days []int
}

// allDays returns every ISO day of the week.
func allDays() []int {
	days := make([]int, 0, daysPerWeek)
	for day := 1; day <= daysPerWeek; day++ {
		days = append(days, day)
	}
	return days
}

// splitDayPrefix splits the leading day list from the time expression. The day
// list is a comma separated list of "Mo", "Mo-Fr" or "Mo[1]" items; an empty
// prefix is allowed because a later rule may inherit the days of the previous
// one.
func splitDayPrefix(rule string) ([]dayItem, string, bool) {
	position := 0
	var items []dayItem
	for position < len(rule) {
		item, next, matched := parseDayToken(rule, position)
		if !matched {
			break
		}
		items = append(items, item)
		position = next
		if position < len(rule) && rule[position] == ',' {
			position++
			continue
		}
		break
	}
	times := rule[position:]
	return items, times, times != ""
}

// parseDayToken reads one day item at position: "Mo", "Mo-Fr" or "Mo[1]".
func parseDayToken(rule string, position int) (dayItem, int, bool) {
	from, next, ok := parseWeekday(rule, position)
	if !ok {
		return dayItem{}, position, false
	}
	if next < len(rule) && rule[next] == '-' {
		to, after, rangeOK := parseWeekday(rule, next+1)
		if !rangeOK {
			return dayItem{}, position, false
		}
		return dayItem{days: expandDayRange(from, to)}, after, true
	}
	if next < len(rule) && rule[next] == '[' {
		closeIndex := strings.IndexByte(rule[next:], ']')
		if closeIndex < 0 {
			return dayItem{}, position, false
		}
		week, err := strconv.Atoi(rule[next+1 : next+closeIndex])
		if err != nil || week == 0 || week < -1 || week > 5 {
			return dayItem{}, position, false
		}
		return dayItem{days: []int{from}, week: &week}, next + closeIndex + 1, true
	}
	return dayItem{days: []int{from}}, next, true
}

// parseWeekday reads a two letter weekday abbreviation.
func parseWeekday(value string, position int) (int, int, bool) {
	if position+2 > len(value) {
		return 0, position, false
	}
	day, ok := weekdayAbbreviations[value[position:position+2]]
	if !ok {
		return 0, position, false
	}
	return day, position + 2, true
}

// expandDayRange expands an inclusive ISO day range, wrapping over Sunday.
func expandDayRange(from, to int) []int {
	days := make([]int, 0, daysPerWeek)
	for day := from; ; day = day%daysPerWeek + 1 {
		days = append(days, day)
		if day == to {
			return days
		}
	}
}

// parseTimeRanges parses a comma separated list of "HH:MM-HH:MM" ranges.
func parseTimeRanges(times string) ([]minuteRange, bool) {
	parts := strings.Split(times, ",")
	ranges := make([]minuteRange, 0, len(parts))
	for _, part := range parts {
		parsed, ok := parseTimeRange(part)
		if !ok {
			return nil, false
		}
		ranges = append(ranges, parsed)
	}
	return ranges, true
}

// parseTimeRange parses one "HH:MM-HH:MM" range and shifts an end before the
// start past midnight.
func parseTimeRange(value string) (minuteRange, bool) {
	startText, endText, found := strings.Cut(value, "-")
	if !found {
		return minuteRange{}, false
	}
	start, ok := parseClock(startText, false)
	if !ok {
		return minuteRange{}, false
	}
	end, ok := parseClock(endText, true)
	if !ok || end == start {
		return minuteRange{}, false
	}
	if end < start {
		end += minutesPerDay
	}
	return minuteRange{start: start, end: end}, true
}

// parseClock parses "HH:MM" into minutes from midnight. 24:00 is accepted only
// as an end time.
func parseClock(value string, allowEndOfDay bool) (int, bool) {
	hoursText, minutesText, found := strings.Cut(value, ":")
	if !found || hoursText == "" || len(hoursText) > 2 || len(minutesText) != 2 {
		return 0, false
	}
	hours, hoursErr := strconv.Atoi(hoursText)
	minutes, minutesErr := strconv.Atoi(minutesText)
	if hoursErr != nil || minutesErr != nil || minutes < 0 || minutes > 59 || hours < 0 {
		return 0, false
	}
	if hours == 24 {
		if minutes != 0 || !allowEndOfDay {
			return 0, false
		}
		return minutesPerDay, true
	}
	if hours > 23 {
		return 0, false
	}
	return hours*60 + minutes, true
}

// fullWeek returns a 24/7 schedule.
func fullWeek() []domain.OpeningHours {
	hours := make([]domain.OpeningHours, 0, daysPerWeek)
	for day := 1; day <= daysPerWeek; day++ {
		opens := domain.DayOffset(day)
		closes := opens + minutesPerDay
		hours = append(hours, domain.OpeningHours{DayOfWeek: day, OpensAt: &opens, ClosesAt: &closes})
	}
	return hours
}

// assembleOpeningHours splits parsed rules into the weekly rows and the
// exception rows. It reports false when the weekly part is empty or conflicting
// or when an exception is not storable.
func assembleOpeningHours(rules []openRule, now time.Time) (openingHours, bool) {
	weeklyRules := make([]openRule, 0, len(rules))
	var exceptions []domain.OpeningHourException
	var recurring []domain.RecurringException
	exceptionIndex := make(map[string]int)
	recurringIndex := make(map[string]int)

	for _, rule := range rules {
		switch {
		case rule.date != nil && rule.date.year > 0:
			exception, ok := oneOffException(*rule.date, rule)
			if !ok {
				return openingHours{}, false
			}
			addUnique(&exceptions, exceptionIndex, exception.ExceptionDate.Format(time.DateOnly), exception)
		case rule.date != nil:
			exception, ok := annualException(*rule.date, rule, now)
			if !ok {
				return openingHours{}, false
			}
			addUnique(&recurring, recurringIndex, recurringKey(exception), exception)
		case rule.week != nil:
			for _, exception := range monthlyExceptions(rule, now) {
				addUnique(&recurring, recurringIndex, recurringKey(exception), exception)
			}
		default:
			weeklyRules = append(weeklyRules, rule)
		}
	}

	weekly, ok := rulesToHours(weeklyRules)
	if !ok {
		return openingHours{}, false
	}
	return openingHours{Weekly: weekly, Exceptions: exceptions, Recurring: recurring}, true
}

// addUnique replaces the item with the same key in items or appends it, so a
// later rule wins without duplicating rows the database rejects.
func addUnique[T any](items *[]T, index map[string]int, key string, item T) {
	if position, exists := index[key]; exists {
		(*items)[position] = item
		return
	}
	index[key] = len(*items)
	*items = append(*items, item)
}

// oneOffException builds the exception for an exact date rule such as
// "2026 Dec 31 off".
func oneOffException(date ruleDate, rule openRule) (domain.OpeningHourException, bool) {
	day := time.Date(date.year, date.month, date.day, 0, 0, 0, 0, time.UTC)
	if day.Month() != date.month || day.Day() != date.day {
		return domain.OpeningHourException{}, false
	}
	exception := domain.OpeningHourException{
		ExceptionDate: day,
		IsClosed:      rule.closed,
		Intervals:     intervalsFor(rule),
		Reason:        defaultExceptionReason,
	}
	return exception, exception.Validate() == nil
}

// annualException builds the recurring exception for a month and day rule
// such as "Dec 25 off". valid_from is the import date because upstream data
// carries no start date.
func annualException(date ruleDate, rule openRule, now time.Time) (domain.RecurringException, bool) {
	reason := defaultExceptionReason
	month, dayOfMonth := int(date.month), date.day
	exception := domain.RecurringException{
		RecurrenceType: domain.RecurrenceAnnualDate,
		Month:          &month,
		DayOfMonth:     &dayOfMonth,
		ValidFrom:      validFromDate(now),
		IsClosed:       rule.closed,
		Intervals:      intervalsFor(rule),
		Reason:         &reason,
	}
	return exception, exception.Validate() == nil
}

// intervalsFor returns the interval rows of a rule; closed rules have none.
func intervalsFor(rule openRule) []domain.OpeningHourInterval {
	if rule.closed {
		return nil
	}
	return intervalsFromRanges(rule.ranges)
}

// monthlyExceptions builds the nth weekday exceptions for a rule such as
// "Mo[1] off".
func monthlyExceptions(rule openRule, now time.Time) []domain.RecurringException {
	reason := defaultExceptionReason
	intervals := intervalsFor(rule)

	exceptions := make([]domain.RecurringException, 0, len(rule.days))
	for _, day := range rule.days {
		dayOfWeek, week := day, *rule.week
		exceptions = append(exceptions, domain.RecurringException{
			RecurrenceType: domain.RecurrenceNthWeekdayOfMonth,
			DayOfWeek:      &dayOfWeek,
			WeekOfMonth:    &week,
			ValidFrom:      validFromDate(now),
			IsClosed:       rule.closed,
			Intervals:      intervals,
			Reason:         &reason,
		})
	}
	return exceptions
}

// recurringKey identifies a recurring exception for de-duplication.
func recurringKey(exception domain.RecurringException) string {
	return fmt.Sprintf("%s/%s/%s/%s/%s",
		exception.RecurrenceType, optionalInt(exception.Month), optionalInt(exception.DayOfMonth),
		optionalInt(exception.DayOfWeek), optionalInt(exception.WeekOfMonth))
}

// optionalInt formats an optional number for stable keys.
func optionalInt(value *int) string {
	if value == nil {
		return "-"
	}
	return strconv.Itoa(*value)
}

// validFromDate returns the UTC midnight of now, the valid_from used for
// recurring exceptions whose upstream data has no start date.
func validFromDate(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// intervalsFromRanges converts parsed time ranges into interval rows.
func intervalsFromRanges(ranges []minuteRange) []domain.OpeningHourInterval {
	intervals := make([]domain.OpeningHourInterval, 0, len(ranges))
	for _, window := range ranges {
		opens, closes := window.start, window.end
		intervals = append(intervals, domain.OpeningHourInterval{OpensAt: &opens, ClosesAt: &closes})
	}
	return intervals
}

// rulesToHours expands weekly rules into weekly rows. It merges overlapping
// ranges on the same day and rejects a schedule that both opens and closes the
// same day, because that conflict cannot be stored faithfully.
func rulesToHours(rules []openRule) ([]domain.OpeningHours, bool) {
	openByDay := make(map[int][]minuteRange)
	closedByDay := make(map[int]bool)
	for _, rule := range rules {
		for _, day := range rule.days {
			if rule.closed {
				closedByDay[day] = true
				continue
			}
			openByDay[day] = append(openByDay[day], rule.ranges...)
		}
	}

	hours := make([]domain.OpeningHours, 0, len(openByDay)+len(closedByDay))
	for day := 1; day <= daysPerWeek; day++ {
		if closedByDay[day] {
			if len(openByDay[day]) > 0 {
				return nil, false
			}
			hours = append(hours, domain.OpeningHours{DayOfWeek: day, IsClosed: true})
			continue
		}
		for _, window := range mergeRanges(openByDay[day]) {
			// A merged window longer than a day cannot satisfy the
			// place_opening_hours CHECK; reject the whole schedule instead of
			// storing a row the database refuses.
			if window.end-window.start > minutesPerDay {
				return nil, false
			}
			opens := domain.DayOffset(day) + window.start
			closes := domain.DayOffset(day) + window.end
			hours = append(hours, domain.OpeningHours{DayOfWeek: day, OpensAt: &opens, ClosesAt: &closes})
		}
	}
	if len(hours) == 0 {
		return nil, false
	}
	return hours, true
}

// mergeRanges sorts ranges and merges overlapping ones.
func mergeRanges(ranges []minuteRange) []minuteRange {
	if len(ranges) == 0 {
		return nil
	}
	sorted := slices.Clone(ranges)
	slices.SortFunc(sorted, func(left, right minuteRange) int {
		return cmp.Compare(left.start, right.start)
	})
	merged := sorted[:1]
	for _, window := range sorted[1:] {
		last := &merged[len(merged)-1]
		if window.start < last.end {
			last.end = max(last.end, window.end)
			continue
		}
		merged = append(merged, window)
	}
	return merged
}
