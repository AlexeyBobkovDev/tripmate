package places_osm_provider

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// tagRule maps one OSM tag to domain values. An empty value matches any
// non-empty tag value.
type tagRule struct {
	key        string
	value      string
	placeType  domain.PlaceType
	categories []domain.Category
	interests  []domain.Interest
	// duration is the visit duration in minutes.
	duration int
}

// matches reports whether the rule applies to tags.
func (r tagRule) matches(tags map[string]string) bool {
	value, exists := tags[r.key]
	if !exists || value == "" {
		return false
	}
	return r.value == "" || value == r.value
}

// tagRules are ordered: the first matching rule decides the place type and
// visit duration, while categories and interests are merged across matches.
//
//nolint:goconst // rule tables are data: OSM tag values and domain enums read better as literals
var tagRules = []tagRule{
	{key: "tourism", value: "museum", categories: []domain.Category{domain.CategoryMuseum}, interests: []domain.Interest{domain.InterestHistory}, placeType: domain.PlaceTypeInterior, duration: 90},
	{key: "tourism", value: "gallery", categories: []domain.Category{domain.CategoryArtGallery}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 60},
	{key: "tourism", value: "attraction", categories: []domain.Category{domain.CategoryHistorical}, interests: []domain.Interest{domain.InterestHistory}, placeType: domain.PlaceTypeExterior, duration: 45},
	{key: "tourism", value: "viewpoint", categories: []domain.Category{domain.CategoryObservation}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 30},
	{key: "tourism", value: "zoo", categories: []domain.Category{domain.CategoryZoo}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 120},
	{key: "tourism", value: "aquarium", categories: []domain.Category{domain.CategoryAquarium}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeInterior, duration: 90},
	{key: "historic", categories: []domain.Category{domain.CategoryHistorical}, interests: []domain.Interest{domain.InterestHistory}, placeType: domain.PlaceTypeExterior, duration: 45},
	{key: "leisure", value: "park", categories: []domain.Category{domain.CategoryPark}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 60},
	{key: "leisure", value: "garden", categories: []domain.Category{domain.CategoryGarden}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 45},
	{key: "amenity", value: "place_of_worship", categories: []domain.Category{domain.CategoryReligious, domain.CategoryArchitecture}, interests: []domain.Interest{domain.InterestArchitecture, domain.InterestHistory}, placeType: domain.PlaceTypeInterior, duration: 30},
	{key: "amenity", value: "theatre", categories: []domain.Category{domain.CategoryTheater}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 120}, //nolint:misspell // OSM uses the British spelling for the amenity tag
	{key: "amenity", value: "cinema", categories: []domain.Category{domain.CategoryCinema}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 120},
	{key: "amenity", value: "restaurant", categories: []domain.Category{domain.CategoryRestaurant}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 90},
	{key: "amenity", value: "fast_food", categories: []domain.Category{domain.CategoryRestaurant}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 30},
	{key: "amenity", value: "cafe", categories: []domain.Category{domain.CategoryCafe}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 45},
	{key: "amenity", value: "bar", categories: []domain.Category{domain.CategoryBar}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 90},
	{key: "amenity", value: "marketplace", categories: []domain.Category{domain.CategoryMarket}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeExterior, duration: 45},
	{key: "tourism", value: "theme_park", categories: []domain.Category{domain.CategoryEntertainment}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 120},
	{key: "leisure", value: "water_park", categories: []domain.Category{domain.CategoryEntertainment}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 120},
	{key: "leisure", value: "stadium", categories: []domain.Category{domain.CategorySports}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeExterior, duration: 60},
	{key: "amenity", value: "nightclub", categories: []domain.Category{domain.CategoryEntertainment}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 90},
	{key: "amenity", value: "concert_hall", categories: []domain.Category{domain.CategoryEventVenue}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 120},
	{key: "amenity", value: "events_venue", categories: []domain.Category{domain.CategoryEventVenue}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 120},
	{key: "amenity", value: "exhibition_centre", categories: []domain.Category{domain.CategoryEventVenue}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 120}, //nolint:misspell // OSM uses the British spelling
}

// defaultLanguage is the place language used when Mapper.Language is empty.
const defaultLanguage = "ru"

// localLanguage selects the plain OSM name and description tags: no language
// suffix is preferred.
const localLanguage = "local"

// defaultPhoneCountryCode is the country code used for national phone numbers
// without an explicit plus when Mapper.PhoneCountryCode is empty.
const defaultPhoneCountryCode = "7"

// Mapper converts OSM tags into TripMate places. The zero value keeps the
// original Russian/RUB output. Language "local" reads the plain name and
// description tags; any other code (for example "en") prefers name:<code> and
// description:<code>.
type Mapper struct {
	// Language is the preferred output language: "ru" by default, "local" for
	// the plain OSM tags, or an OSM language code such as "en".
	Language string
	// Currency is assumed for a free place whose OSM tags carry no currency.
	// Empty means RUB.
	Currency string
	// PhoneCountryCode is prepended to national phone numbers without a plus.
	// Empty means 7, which keeps the Russian 8/7 expansion.
	PhoneCountryCode string
}

// language returns the normalized preferred language.
func (m Mapper) language() string {
	if language := strings.ToLower(strings.TrimSpace(m.Language)); language != "" {
		return language
	}
	return defaultLanguage
}

// currency returns the normalized default ticket currency.
func (m Mapper) currency() string {
	if currency := strings.ToUpper(strings.TrimSpace(m.Currency)); currency != "" {
		return currency
	}
	return defaultTicketCurrency
}

// localize returns the value of key:<language>, falling back to the plain key.
// "local" reads only the plain key.
func (m Mapper) localize(tags map[string]string, key string) string {
	if language := m.language(); language != localLanguage {
		if value := tags[key+":"+language]; value != "" {
			return value
		}
	}
	return tags[key]
}

// phoneCountryCode returns the normalized country code used for national
// phone numbers without a plus.
func (m Mapper) phoneCountryCode() string {
	if code := strings.TrimPrefix(strings.TrimSpace(m.PhoneCountryCode), "+"); code != "" {
		return code
	}
	return defaultPhoneCountryCode
}

// tagMapping is the TripMate projection of one OSM tag set.
type tagMapping struct {
	// PlaceType is the first matched rule's place type.
	PlaceType domain.PlaceType
	// Categories are the merged categories of all matched rules.
	Categories []domain.Category
	// Interests are the merged interests of all matched rules.
	Interests []domain.Interest
	// Duration is the first matched rule's visit duration in minutes.
	Duration int
}

// mapTags projects OSM tags onto categories, interests, place type and visit
// duration. Categories and interests merge across matching rules, while the
// first matching rule decides the place type and duration.
func mapTags(tags map[string]string) tagMapping {
	mapping := tagMapping{
		Categories: make([]domain.Category, 0, 2),
		Interests:  make([]domain.Interest, 0, 2),
	}
	for _, rule := range tagRules {
		if !rule.matches(tags) {
			continue
		}
		mapping.Categories = appendUnique(mapping.Categories, rule.categories...)
		mapping.Interests = appendUnique(mapping.Interests, rule.interests...)
		if mapping.PlaceType == "" {
			mapping.PlaceType = rule.placeType
			mapping.Duration = rule.duration
		}
	}
	return mapping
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

// categoryLabels are short Russian nouns used when OSM has no description.
var categoryLabels = map[domain.Category]string{
	domain.CategoryMuseum:        "Музей",
	domain.CategoryArtGallery:    "Галерея",
	domain.CategoryTheater:       "Театр",
	domain.CategoryCinema:        "Кинотеатр",
	domain.CategoryMonument:      "Памятник",
	domain.CategoryHistorical:    "Историческое место",
	domain.CategoryReligious:     "Храм",
	domain.CategoryPark:          "Парк",
	domain.CategoryGarden:        "Сад",
	domain.CategorySquare:        "Площадь",
	domain.CategoryStreet:        "Улица",
	domain.CategoryArchitecture:  "Архитектурный объект",
	domain.CategoryObservation:   "Смотровая площадка",
	domain.CategoryEntertainment: "Развлечения",
	domain.CategoryRestaurant:    "Ресторан",
	domain.CategoryCafe:          "Кафе",
	domain.CategoryBar:           "Бар",
	domain.CategoryShopping:      "Магазин",
	domain.CategoryMarket:        "Рынок",
	domain.CategoryNature:        "Природа",
	domain.CategoryZoo:           "Зоопарк",
	domain.CategoryAquarium:      "Океанариум",
	domain.CategorySports:        "Спорт",
	domain.CategoryEventVenue:    "Площадка для событий",
}

// categoryLabelsEnglish are short English nouns used for non-Russian output.
var categoryLabelsEnglish = map[domain.Category]string{
	domain.CategoryMuseum:        "Museum",
	domain.CategoryArtGallery:    "Art gallery",
	domain.CategoryTheater:       "Theater",
	domain.CategoryCinema:        "Cinema",
	domain.CategoryMonument:      "Monument",
	domain.CategoryHistorical:    "Historical site",
	domain.CategoryReligious:     "Religious site",
	domain.CategoryPark:          "Park",
	domain.CategoryGarden:        "Garden",
	domain.CategorySquare:        "Square",
	domain.CategoryStreet:        "Street",
	domain.CategoryArchitecture:  "Architectural landmark",
	domain.CategoryObservation:   "Observation deck",
	domain.CategoryEntertainment: "Entertainment",
	domain.CategoryRestaurant:    "Restaurant",
	domain.CategoryCafe:          "Cafe",
	domain.CategoryBar:           "Bar",
	domain.CategoryShopping:      "Shop",
	domain.CategoryMarket:        "Market",
	domain.CategoryNature:        "Nature",
	domain.CategoryZoo:           "Zoo",
	domain.CategoryAquarium:      "Aquarium",
	domain.CategorySports:        "Sports venue",
	domain.CategoryEventVenue:    "Event venue",
}

// categoryLabelsFor returns the fallback labels of one output language. Only
// Russian has its own labels; every other language falls back to English.
func categoryLabelsFor(language string) map[domain.Category]string {
	if language == defaultLanguage {
		return categoryLabels
	}
	return categoryLabelsEnglish
}

// Drop reasons explain why an Overpass element did not become a candidate.
// They are counted in the import report.
const (
	dropReasonNoTags        = "no tags"
	dropReasonNoName        = "missing name"
	dropReasonNoCoordinates = "missing coordinates"
	dropReasonClosed        = "closed or disused upstream"
	dropReasonNoCategory    = "no matching category"
	dropReasonInvalidPlace  = "invalid place"
)

// lifecyclePrefixes mark OSM features that no longer operate: the original key
// is prefixed, such as "disused:amenity" or "abandoned:tourism".
var lifecyclePrefixes = []string{"disused:", "abandoned:", "construction:", "demolished:", "razed:"}

// lifecycleFlags are the boolean forms of the same lifecycle tagging.
var lifecycleFlags = []string{"disused", "abandoned", "construction", "demolished"}

// closedReason returns the OSM tag that marks the element as closed, disused or
// under construction, or an empty string for an operating place. A
// permanently closed place must not enter route generation as an active one.
func closedReason(tags map[string]string) string {
	matches := make([]string, 0, 1)
	for key, value := range tags {
		if value == "" {
			continue
		}
		for _, prefix := range lifecyclePrefixes {
			if strings.HasPrefix(key, prefix) {
				matches = append(matches, key+"="+value)
				break
			}
		}
	}
	for _, flag := range lifecycleFlags {
		if tags[flag] == "yes" {
			matches = append(matches, flag+"=yes")
		}
	}
	if len(matches) == 0 {
		return ""
	}
	// The tag map iterates in random order; sort so reports stay stable.
	slices.Sort(matches)
	return matches[0]
}

// MapElement converts one Overpass element into a domain place using the
// default Russian/RUB mapping. It reports false when the element is closed,
// has no name, no coordinates, no recognizable TripMate category, or when the
// mapped place violates a schema constraint. now is the clock used for
// elements without an upstream timestamp.
func MapElement(element overpassElement, city string, now time.Time) (domain.Place, bool) {
	place, _, ok := Mapper{}.MapElement(element, city, now)
	return place, ok
}

// MapElement converts one Overpass element into a domain place and also
// returns why the element was dropped, so the import report can explain what
// was discarded. The reason is empty when the element mapped.
func (m Mapper) MapElement(element overpassElement, city string, now time.Time) (domain.Place, string, bool) {
	tags := element.Tags
	if len(tags) == 0 {
		return domain.Place{}, dropReasonNoTags, false
	}
	if strings.TrimSpace(m.localize(tags, "name")) == "" {
		return domain.Place{}, dropReasonNoName, false
	}
	latitude, longitude, ok := element.coordinates()
	if !ok {
		return domain.Place{}, dropReasonNoCoordinates, false
	}
	return m.MapTags(tags, latitude, longitude, elementURL(element), city, elementUpdatedAt(element.Timestamp, now))
}

// MapTags converts one tag set with known coordinates into a domain place.
// sourceURL is stored as the ticket price provenance and updatedAt is the
// upstream timestamp used as the clock of opening hours. It returns why the
// tags were dropped when they do not map: a missing name, a closed place, no
// matching category or an invalid place.
func (m Mapper) MapTags(
	tags map[string]string,
	latitude, longitude float64,
	sourceURL, city string,
	updatedAt time.Time,
) (domain.Place, string, bool) {
	name := strings.TrimSpace(m.localize(tags, "name"))
	if name == "" {
		return domain.Place{}, dropReasonNoName, false
	}
	if reason := closedReason(tags); reason != "" {
		return domain.Place{}, dropReasonClosed, false
	}

	mapping := mapTags(tags)
	if len(mapping.Categories) == 0 || len(mapping.Interests) == 0 || mapping.Duration <= 0 {
		return domain.Place{}, dropReasonNoCategory, false
	}

	openingHoursStatus, weekly, exceptions, recurring := openingHoursFor(tags, mapping.Categories, updatedAt)

	place := domain.Place{
		Name:                 name,
		Description:          descriptionFor(tags, mapping.Categories, city, m),
		Address:              addressFor(tags, city),
		PlaceType:            mapping.PlaceType,
		Categories:           mapping.Categories,
		Interests:            mapping.Interests,
		Latitude:             latitude,
		Longitude:            longitude,
		WebsiteURL:           websiteFor(tags),
		Phone:                normalizePhone(firstNonEmpty(tags["phone"], tags["contact:phone"]), m.phoneCountryCode()),
		VisitDurationMinutes: mapping.Duration,
		Status:               domain.PlaceStatusActive,
		OpeningHoursStatus:   openingHoursStatus,
		OpeningHours:         weekly,
		Exceptions:           exceptions,
		RecurringExceptions:  recurring,
		TicketPrices:         ticketPricesFor(tags, sourceURL, updatedAt, m.currency()),
	}
	if err := place.Validate(); err != nil {
		return domain.Place{}, dropReasonInvalidPlace, false
	}
	return place, "", true
}

// elementUpdatedAt parses the OSM timestamp and falls back to now when it is
// missing or malformed. A fallback timestamp differs between runs, so such an
// element is refreshed on every run instead of being skipped as current.
func elementUpdatedAt(timestamp string, now time.Time) time.Time {
	if parsed, err := time.Parse(time.RFC3339, timestamp); err == nil {
		return parsed
	}
	return now.UTC()
}

// coordinates returns the element position, using the center for ways and
// relations.
func (e overpassElement) coordinates() (float64, float64, bool) {
	if e.Center != nil {
		return e.Center.Lat, e.Center.Lon, true
	}
	if e.Lat == 0 && e.Lon == 0 {
		return 0, 0, false
	}
	return e.Lat, e.Lon, true
}

// openingHoursFor maps the OSM opening_hours tag onto the stored status,
// weekly rows and exceptions. A schedule outside the supported subset is
// ignored: the category fallback decides the status and no partial hours are
// stored. The opening_hours:url tag, when present, is the source of the
// exception rows.
func openingHoursFor(
	tags map[string]string,
	categories []domain.Category,
	now time.Time,
) (domain.OpeningHoursStatus, []domain.OpeningHours, []domain.OpeningHourException, []domain.RecurringException) {
	parsed, ok := parseOpeningHours(tags["opening_hours"], now)
	if ok {
		attachExceptionSource(&parsed, normalizeWebsite(tags["opening_hours:url"]))
		return domain.OpeningHoursStatusKnown, parsed.Weekly, parsed.Exceptions, parsed.Recurring
	}
	return openingHoursStatusFor(categories), nil, nil, nil
}

// attachExceptionSource fills the source URL of the exception rows when OSM
// provides one.
func attachExceptionSource(parsed *openingHours, sourceURL string) {
	if sourceURL == "" {
		return
	}
	for index := range parsed.Exceptions {
		if parsed.Exceptions[index].SourceURL == nil {
			parsed.Exceptions[index].SourceURL = &sourceURL
		}
	}
	for index := range parsed.Recurring {
		if parsed.Recurring[index].SourceURL == nil {
			parsed.Recurring[index].SourceURL = &sourceURL
		}
	}
}

// openingHoursStatusFor marks open-air categories as unrestricted and
// everything else as unknown until weekly schedules are imported.
func openingHoursStatusFor(categories []domain.Category) domain.OpeningHoursStatus {
	for _, category := range categories {
		if _, ok := unrestrictedCategories[category]; !ok {
			return domain.OpeningHoursStatusUnknown
		}
	}
	return domain.OpeningHoursStatusUnrestricted
}

// descriptionFor prefers the OSM description in the output language and falls
// back to a short factual line built from the main category.
func descriptionFor(tags map[string]string, categories []domain.Category, city string, mapper Mapper) string {
	if description := mapper.localize(tags, "description"); description != "" {
		return description
	}
	language := mapper.language()
	labels := categoryLabelsFor(language)
	label := ""
	if len(categories) > 0 {
		label = labels[categories[0]]
	}
	if label == "" {
		if language == defaultLanguage {
			label = "Место"
		} else {
			label = "Place"
		}
	}
	if language == defaultLanguage {
		return fmt.Sprintf("%s в городе %s.", label, city)
	}
	return fmt.Sprintf("%s in %s.", label, city)
}

// addressFor joins the OSM address parts and falls back to the city name,
// which the database requires to be non-empty.
func addressFor(tags map[string]string, city string) string {
	parts := make([]string, 0, 3)
	for _, key := range []string{"addr:street", "addr:housenumber"} {
		if value := strings.TrimSpace(tags[key]); value != "" {
			parts = append(parts, value)
		}
	}
	if len(parts) == 0 {
		return city
	}
	return strings.Join(parts, ", ") + ", " + city
}

// websiteFor returns the first http(s) website tag, normalized for stable
// uniqueness and matching.
func websiteFor(tags map[string]string) *string {
	for _, key := range []string{"website", "contact:website", "website:ru"} {
		value := normalizeWebsite(tags[key])
		if value != "" {
			return &value
		}
	}
	return nil
}

// normalizeWebsite trims a website and lowercases its scheme and host, which
// OSM contributors write inconsistently. The path, query and fragment are kept
// as is. It returns an empty string for a missing, non-http(s) or malformed URL.
func normalizeWebsite(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.IndexFunc(raw, unicode.IsSpace) >= 0 {
		return ""
	}
	scheme, rest, found := strings.Cut(raw, "://")
	if !found {
		return ""
	}
	scheme = strings.ToLower(scheme)
	if scheme != "http" && scheme != "https" {
		return ""
	}
	host, tail := rest, ""
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		host, tail = rest[:end], rest[end:]
	}
	if host == "" {
		return ""
	}
	return scheme + "://" + strings.ToLower(host) + tail
}

// phonePattern matches the E.164-ish numbers accepted by the places table.
var phonePattern = regexp.MustCompile(`^\+[0-9]{10,15}$`)

// normalizePhone keeps only the digits and a leading plus, expands the
// configured country code, and returns nil when the result is not a valid
// E.164-ish number the database accepts.
func normalizePhone(raw, countryCode string) *string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	digits := normalizePhonePrefix(phoneDigits(raw), countryCode)
	if !phonePattern.MatchString(digits) {
		return nil
	}
	return &digits
}

// phoneDigits keeps digits and a single leading plus from a raw phone value.
func phoneDigits(raw string) string {
	var builder strings.Builder
	for _, symbol := range raw {
		switch {
		case symbol >= '0' && symbol <= '9':
			builder.WriteRune(symbol)
		case symbol == '+' && builder.Len() == 0:
			builder.WriteRune(symbol)
		}
	}
	return builder.String()
}

// normalizePhonePrefix turns a national number into an international one.
// A number with an explicit plus is kept as is. The default country code 7
// keeps the Russian behavior (8/7 prefixes become +7). Any other configured
// code is prepended after dropping the national trunk zero.
func normalizePhonePrefix(digits, countryCode string) string {
	if strings.HasPrefix(digits, "+") {
		return digits
	}
	code := strings.TrimPrefix(strings.TrimSpace(countryCode), "+")
	if code == "" {
		code = defaultPhoneCountryCode
	}
	if code == defaultPhoneCountryCode {
		switch {
		case len(digits) == 11 && strings.HasPrefix(digits, "8"):
			return "+7" + digits[1:]
		case len(digits) == 11 && strings.HasPrefix(digits, "7"):
			return "+" + digits
		default:
			return "+" + digits
		}
	}
	return "+" + code + strings.TrimLeft(digits, "0")
}

// firstNonEmpty returns the first non-empty value.
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// appendUnique appends values that are not in the slice yet.
func appendUnique[T comparable](slice []T, values ...T) []T {
	for _, value := range values {
		if !slices.Contains(slice, value) {
			slice = append(slice, value)
		}
	}
	return slice
}
