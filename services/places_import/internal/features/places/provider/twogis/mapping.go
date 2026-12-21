package places_twogis_provider

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// rubricRule maps rubric name keywords to domain values. An ignore rule drops
// objects that a broader keyword would otherwise match, such as a kindergarten
// matching "сад".
type rubricRule struct {
	placeType  domain.PlaceType
	keywords   []string
	categories []domain.Category
	interests  []domain.Interest
	// duration is the visit duration in minutes.
	duration int
	ignore   bool
}

// matches reports whether any keyword appears in the lowercased rubric name.
func (r rubricRule) matches(name string) bool {
	for _, keyword := range r.keywords {
		if strings.Contains(name, keyword) {
			return true
		}
	}
	return false
}

// rubricRules are ordered: the first matching rule of one rubric decides the
// place type and visit duration, while categories and interests are merged
// across rubrics. Specific keywords come before broad ones: "зоопарк" before
// "парк" and "кинотеатр" before "театр".
var rubricRules = []rubricRule{
	{keywords: []string{"детский сад", "детские сады"}, ignore: true},
	{keywords: []string{"зоопарк", "zoo"}, categories: []domain.Category{domain.CategoryZoo}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 120},
	{keywords: []string{"океанариум", "aquarium"}, categories: []domain.Category{domain.CategoryAquarium}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeInterior, duration: 90},
	{keywords: []string{"аквапарк", "water park"}, categories: []domain.Category{domain.CategoryEntertainment}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeInterior, duration: 120},
	{keywords: []string{"кинотеатр", "cinema", "movie"}, categories: []domain.Category{domain.CategoryCinema}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 120},
	{keywords: []string{"театр", "theater", "theatre", "оперн"}, categories: []domain.Category{domain.CategoryTheater}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 120}, //nolint:misspell // OSM and 2GIS use the British spelling
	{keywords: []string{"музе", "museum"}, categories: []domain.Category{domain.CategoryMuseum}, interests: []domain.Interest{domain.InterestHistory}, placeType: domain.PlaceTypeInterior, duration: 90},
	{keywords: []string{"галере", "gallery"}, categories: []domain.Category{domain.CategoryArtGallery}, interests: []domain.Interest{domain.InterestArchitecture}, placeType: domain.PlaceTypeInterior, duration: 60},
	{keywords: []string{"храм", "церков", "собор", "монастыр", "мечет", "синагог", "church", "cathedral", "temple", "mosque", "monastery"}, categories: []domain.Category{domain.CategoryReligious, domain.CategoryArchitecture}, interests: []domain.Interest{domain.InterestArchitecture, domain.InterestHistory}, placeType: domain.PlaceTypeInterior, duration: 30},
	{keywords: []string{"смотров", "observation"}, categories: []domain.Category{domain.CategoryObservation}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 30},
	{keywords: []string{"памятник", "монумент", "скульптур", "monument"}, categories: []domain.Category{domain.CategoryMonument}, interests: []domain.Interest{domain.InterestHistory}, placeType: domain.PlaceTypeExterior, duration: 20},
	{keywords: []string{"достопримечательност", "attraction", "туристическ"}, categories: []domain.Category{domain.CategoryHistorical}, interests: []domain.Interest{domain.InterestHistory}, placeType: domain.PlaceTypeExterior, duration: 45},
	{keywords: []string{"сквер", "square"}, categories: []domain.Category{domain.CategorySquare}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 30},
	{keywords: []string{"парк", "park"}, categories: []domain.Category{domain.CategoryPark}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 60},
	{keywords: []string{"сад", "garden"}, categories: []domain.Category{domain.CategoryGarden}, interests: []domain.Interest{domain.InterestNature}, placeType: domain.PlaceTypeExterior, duration: 45},
	{keywords: []string{"ресторан", "restaurant"}, categories: []domain.Category{domain.CategoryRestaurant}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 90},
	{keywords: []string{"фастфуд", "быстрое питание", "fast food", "бургер"}, categories: []domain.Category{domain.CategoryRestaurant}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 30},
	{keywords: []string{"кафе", "кофей", "cafe", "coffee"}, categories: []domain.Category{domain.CategoryCafe}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 45},
	{keywords: []string{"барбершоп"}, ignore: true},
	{keywords: []string{"бар", "bar", "паб", "pub"}, categories: []domain.Category{domain.CategoryBar}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeInterior, duration: 90},
	{keywords: []string{"рынок", "market"}, categories: []domain.Category{domain.CategoryMarket}, interests: []domain.Interest{domain.InterestFood}, placeType: domain.PlaceTypeExterior, duration: 45},
}

// rubricMapping is the TripMate projection of the rubrics of one object.
type rubricMapping struct {
	// PlaceType is the first matched rule's place type.
	PlaceType domain.PlaceType
	// Categories are the merged categories of all matched rubrics.
	Categories []domain.Category
	// Interests are the merged interests of all matched rubrics.
	Interests []domain.Interest
	// Duration is the first matched rule's visit duration in minutes.
	Duration int
}

// mapRubrics projects the 2GIS rubrics onto categories, interests, place type
// and visit duration. Categories and interests merge across rubrics, the first
// match decides the place type and duration, and an ignore rule drops the
// whole object.
func mapRubrics(rubrics []rubric) rubricMapping {
	mapping := rubricMapping{
		Categories: make([]domain.Category, 0, 2),
		Interests:  make([]domain.Interest, 0, 2),
	}
	for _, rubric := range rubrics {
		name := strings.ToLower(rubric.Name)
		for _, rule := range rubricRules {
			if !rule.matches(name) {
				continue
			}
			if rule.ignore {
				return rubricMapping{}
			}
			mapping.Categories = appendUnique(mapping.Categories, rule.categories...)
			mapping.Interests = appendUnique(mapping.Interests, rule.interests...)
			if mapping.PlaceType == "" {
				mapping.PlaceType = rule.placeType
				mapping.Duration = rule.duration
			}
			break
		}
	}
	return mapping
}

// MapItem converts one 2GIS object into a domain place. It reports false when
// the object has no name, no coordinates, no recognizable TripMate rubric or
// when the mapped place violates a schema constraint.
func MapItem(object item, city string) (domain.Place, bool) {
	name := cleanName(object)
	if name == "" || object.Point == nil {
		return domain.Place{}, false
	}

	mapping := mapRubrics(object.Rubrics)
	if len(mapping.Categories) == 0 || len(mapping.Interests) == 0 || mapping.Duration <= 0 {
		return domain.Place{}, false
	}

	status, weekly, exceptions := openingHoursFor(object.Schedule, object.ScheduleSpecial, mapping.Categories)
	phone, website := contactsFor(object.ContactGroups)

	place := domain.Place{
		Name:                 name,
		Description:          descriptionFor(object, city),
		Address:              addressFor(object, city),
		PlaceType:            mapping.PlaceType,
		Categories:           mapping.Categories,
		Interests:            mapping.Interests,
		Latitude:             object.Point.Lat,
		Longitude:            object.Point.Lon,
		WebsiteURL:           website,
		Phone:                phone,
		VisitDurationMinutes: mapping.Duration,
		Status:               domain.PlaceStatusActive,
		OpeningHoursStatus:   status,
		OpeningHours:         weekly,
		Exceptions:           exceptions,
	}
	if err := place.Validate(); err != nil {
		return domain.Place{}, false
	}
	return place, true
}

// cleanName trims the name and removes the rubric suffix 2GIS appends, such as
// "Формула Кино, кинотеатр", so matching against OSM names works. The suffix
// uses the singular while the rubric list has the plural ("музей" against
// "Музеи"), so a shared stem counts as the same word.
func cleanName(object item) string {
	name := strings.TrimSpace(object.Name)
	comma := strings.LastIndex(name, ", ")
	if comma <= 0 {
		return name
	}
	tail := name[comma+2:]
	for _, rubric := range object.Rubrics {
		if sameStem(tail, rubric.Name) {
			return strings.TrimSpace(name[:comma])
		}
	}
	return name
}

// sameStem reports whether two words likely name the same rubric: they share
// at least four runes or the shorter one is wholly a prefix of the longer.
func sameStem(left, right string) bool {
	leftRunes := []rune(strings.ToLower(strings.TrimSpace(left)))
	rightRunes := []rune(strings.ToLower(strings.TrimSpace(right)))
	shortest := min(len(leftRunes), len(rightRunes))
	if shortest < 3 {
		return false
	}
	common := 0
	for common < shortest && leftRunes[common] == rightRunes[common] {
		common++
	}
	return common >= 4 || common == shortest
}

// descriptionFor builds the short factual description the schema requires.
// 2GIS has no free-form description in the imported fields, so the main rubric
// names the object.
func descriptionFor(object item, city string) string {
	for _, rubric := range object.Rubrics {
		if name := strings.TrimSpace(rubric.Name); name != "" {
			return fmt.Sprintf("%s в городе %s.", name, city)
		}
	}
	return fmt.Sprintf("Место в городе %s.", city)
}

// addressFor prefers the full address with the city and falls back to the
// street address plus city. The database requires a non-empty address.
func addressFor(object item, city string) string {
	if full := strings.TrimSpace(object.FullAddressName); full != "" {
		return full
	}
	if address := strings.TrimSpace(object.AddressName); address != "" {
		return address + ", " + city
	}
	return city
}

// contactsFor returns the first valid phone and website of the contact
// groups. 2GIS returns contacts only with the matching key permission, so both
// are optional.
func contactsFor(groups []contactGroup) (*string, *string) {
	var phone, website *string
	for _, group := range groups {
		for _, contact := range group.Contacts {
			switch contact.Type {
			case "phone":
				if phone == nil {
					phone = validPhone(contact.Value)
				}
			case "website":
				if website == nil {
					website = validWebsite(contact.URL)
					if website == nil {
						website = validWebsite(contact.Value)
					}
				}
			}
		}
	}
	return phone, website
}

// phonePattern matches the E.164-ish numbers accepted by places_phone.
var phonePattern = regexp.MustCompile(`^\+[0-9]{10,15}$`)

// validPhone returns the phone when it already has the stored form. 2GIS
// returns phones as "+74957953795", so no rewriting is needed.
func validPhone(raw string) *string {
	raw = strings.TrimSpace(raw)
	if !phonePattern.MatchString(raw) {
		return nil
	}
	return &raw
}

// validWebsite normalizes an http(s) URL: the scheme and host are lowercased
// for stable uniqueness and matching while the path is kept. It returns nil
// for a missing or malformed URL.
func validWebsite(raw string) *string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	normalized := parsed.String()
	if err := domain.ValidateURL(normalized); err != nil {
		return nil
	}
	return &normalized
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
