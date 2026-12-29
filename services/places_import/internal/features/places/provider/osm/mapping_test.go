package places_osm_provider

import (
	"maps"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// fixedNow is the clock used by mapping tests.
var fixedNow = time.Date(2026, time.December, 17, 12, 0, 0, 0, time.UTC)

func TestMapElement(t *testing.T) {
	t.Parallel()

	const city = "Nizhny Novgorod"

	tests := []struct {
		wantPhone       string
		wantStatus      domain.OpeningHoursStatus
		name            string
		wantName        string
		wantType        domain.PlaceType
		wantAddress     string
		wantWebsite     string
		wantDescription string
		wantCategories  []domain.Category
		wantInterests   []domain.Interest
		element         overpassElement
		wantDuration    int
		wantOK          bool
	}{
		{
			name: "museum prefers the Russian name",
			element: overpassElement{
				Type: "node", ID: 42, Lat: 56.32, Lon: 44.0,
				Tags: map[string]string{"name": "Kremlin museum", "name:ru": "Музей Кремля", "tourism": "museum"},
			},
			wantName:        "Музей Кремля",
			wantCategories:  []domain.Category{domain.CategoryMuseum},
			wantInterests:   []domain.Interest{domain.InterestHistory},
			wantType:        domain.PlaceTypeInterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    90,
			wantDescription: "Музей в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "park uses the center and is unrestricted",
			element: overpassElement{
				Type:   "way",
				ID:     7,
				Center: &overpassCenter{Lat: 56.3, Lon: 44.0},
				Tags:   map[string]string{"name": "Парк", "leisure": "park"},
			},
			wantName:        "Парк",
			wantCategories:  []domain.Category{domain.CategoryPark},
			wantInterests:   []domain.Interest{domain.InterestNature},
			wantType:        domain.PlaceTypeExterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnrestricted,
			wantDuration:    60,
			wantDescription: "Парк в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "historic building and museum merge categories",
			element: overpassElement{
				Type: "node", ID: 8, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Старый дом", "historic": "yes", "tourism": "museum"},
			},
			wantName:        "Старый дом",
			wantCategories:  []domain.Category{domain.CategoryMuseum, domain.CategoryHistorical},
			wantInterests:   []domain.Interest{domain.InterestHistory},
			wantType:        domain.PlaceTypeInterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    90,
			wantDescription: "Музей в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "church is architecture and religious site",
			element: overpassElement{
				Type: "node", ID: 9, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Храм", "amenity": "place_of_worship"},
			},
			wantName:        "Храм",
			wantCategories:  []domain.Category{domain.CategoryReligious, domain.CategoryArchitecture},
			wantInterests:   []domain.Interest{domain.InterestArchitecture, domain.InterestHistory},
			wantType:        domain.PlaceTypeInterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    30,
			wantDescription: "Храм в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "restaurant normalizes the phone and address",
			element: overpassElement{
				Type: "node", ID: 10, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{
					"name":             "Кафе",
					"amenity":          "cafe",
					"phone":            "8 (831) 123-45-67",
					"website":          "https://cafe.example",
					"addr:street":      "Большая Покровская",
					"addr:housenumber": "10",
				},
			},
			wantName:        "Кафе",
			wantCategories:  []domain.Category{domain.CategoryCafe},
			wantInterests:   []domain.Interest{domain.InterestFood},
			wantType:        domain.PlaceTypeInterior,
			wantAddress:     "Большая Покровская, 10, Nizhny Novgorod",
			wantPhone:       "+78311234567",
			wantWebsite:     "https://cafe.example",
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    45,
			wantDescription: "Кафе в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "OSM description wins over the generated one",
			element: overpassElement{
				Type: "node", ID: 11, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Музей", "tourism": "museum", "description": "Старинный музей"},
			},
			wantName:        "Музей",
			wantCategories:  []domain.Category{domain.CategoryMuseum},
			wantInterests:   []domain.Interest{domain.InterestHistory},
			wantType:        domain.PlaceTypeInterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    90,
			wantDescription: "Старинный музей",
			wantOK:          true,
		},
		{
			name: "nameless element is skipped",
			element: overpassElement{
				Type: "node", ID: 12, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"tourism": "museum"},
			},
			wantOK: false,
		},
		{
			name: "unrecognized tags are skipped",
			element: overpassElement{
				Type: "node", ID: 13, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Магазин", "shop": "supermarket"},
			},
			wantOK: false,
		},
		{
			name: "closed cafe is skipped",
			element: overpassElement{
				Type: "node", ID: 16, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Закрытое кафе", "amenity": "cafe", "disused:amenity": "cafe"},
			},
			wantOK: false,
		},
		{
			name: "abandoned museum is skipped",
			element: overpassElement{
				Type: "node", ID: 17, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Старый музей", "tourism": "museum", "abandoned": "yes"},
			},
			wantOK: false,
		},
		{
			name: "element without coordinates is skipped",
			element: overpassElement{
				Type: "node", ID: 14,
				Tags: map[string]string{"name": "Музей", "tourism": "museum"},
			},
			wantOK: false,
		},
		{
			name: "invalid website scheme is dropped",
			element: overpassElement{
				Type: "node", ID: 15, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Парк", "leisure": "park", "website": "ftp://example.com"},
			},
			wantName:        "Парк",
			wantCategories:  []domain.Category{domain.CategoryPark},
			wantInterests:   []domain.Interest{domain.InterestNature},
			wantType:        domain.PlaceTypeExterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnrestricted,
			wantDuration:    60,
			wantDescription: "Парк в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "theme park is entertainment",
			element: overpassElement{
				Type: "node", ID: 18, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Парк развлечений", "tourism": "theme_park"},
			},
			wantName:        "Парк развлечений",
			wantCategories:  []domain.Category{domain.CategoryEntertainment},
			wantInterests:   []domain.Interest{domain.InterestNature},
			wantType:        domain.PlaceTypeExterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    120,
			wantDescription: "Развлечения в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "stadium is a sports venue",
			element: overpassElement{
				Type: "node", ID: 19, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Стадион", "leisure": "stadium"},
			},
			wantName:        "Стадион",
			wantCategories:  []domain.Category{domain.CategorySports},
			wantInterests:   []domain.Interest{domain.InterestArchitecture},
			wantType:        domain.PlaceTypeExterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    60,
			wantDescription: "Спорт в городе Nizhny Novgorod.",
			wantOK:          true,
		},
		{
			name: "concert hall is an event venue",
			element: overpassElement{
				Type: "node", ID: 20, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Концертный зал", "amenity": "concert_hall"},
			},
			wantName:        "Концертный зал",
			wantCategories:  []domain.Category{domain.CategoryEventVenue},
			wantInterests:   []domain.Interest{domain.InterestArchitecture},
			wantType:        domain.PlaceTypeInterior,
			wantAddress:     city,
			wantStatus:      domain.OpeningHoursStatusUnknown,
			wantDuration:    120,
			wantDescription: "Площадка для событий в городе Nizhny Novgorod.",
			wantOK:          true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			place, ok := MapElement(tt.element, city, fixedNow)

			require.Equal(t, tt.wantOK, ok)
			if !tt.wantOK {
				return
			}
			assert.Equal(t, tt.wantName, place.Name)
			assert.Equal(t, tt.wantCategories, place.Categories)
			assert.Equal(t, tt.wantInterests, place.Interests)
			assert.Equal(t, tt.wantType, place.PlaceType)
			assert.Equal(t, tt.wantAddress, place.Address)
			assert.Equal(t, tt.wantStatus, place.OpeningHoursStatus)
			assert.Equal(t, tt.wantDuration, place.VisitDurationMinutes)
			assert.Equal(t, tt.wantDescription, place.Description)
			assert.Equal(t, domain.PlaceStatusActive, place.Status)

			if tt.wantPhone == "" {
				assert.Nil(t, place.Phone)
			} else {
				require.NotNil(t, place.Phone)
				assert.Equal(t, tt.wantPhone, *place.Phone)
			}
			if tt.wantWebsite == "" {
				assert.Nil(t, place.WebsiteURL)
			} else {
				require.NotNil(t, place.WebsiteURL)
				assert.Equal(t, tt.wantWebsite, *place.WebsiteURL)
			}
		})
	}
}

func TestMapElement_DropReasons(t *testing.T) {
	t.Parallel()

	const city = "Nizhny Novgorod"

	tests := []struct { //nolint:govet // a test table reads better in this order
		element    overpassElement
		name       string
		wantReason string
	}{
		{
			name:       "no tags",
			element:    overpassElement{Type: "node", ID: 1, Lat: 56.3, Lon: 44.0},
			wantReason: dropReasonNoTags,
		},
		{
			name: "missing name",
			element: overpassElement{
				Type: "node", ID: 2, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"tourism": "museum"},
			},
			wantReason: dropReasonNoName,
		},
		{
			name: "missing coordinates",
			element: overpassElement{
				Type: "node", ID: 3,
				Tags: map[string]string{"name": "Музей", "tourism": "museum"},
			},
			wantReason: dropReasonNoCoordinates,
		},
		{
			name: "closed place",
			element: overpassElement{
				Type: "node", ID: 4, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Кафе", "amenity": "cafe", "construction:amenity": "cafe"},
			},
			wantReason: dropReasonClosed,
		},
		{
			name: "unmapped category",
			element: overpassElement{
				Type: "node", ID: 5, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": "Гостиница", "tourism": "hotel"},
			},
			wantReason: dropReasonNoCategory,
		},
		{
			name: "invalid place",
			element: overpassElement{
				Type: "node", ID: 6, Lat: 56.3, Lon: 44.0,
				Tags: map[string]string{"name": strings.Repeat("Длинное имя", 30), "tourism": "museum"},
			},
			wantReason: dropReasonInvalidPlace,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, reason, ok := Mapper{}.MapElement(tt.element, city, fixedNow)

			require.False(t, ok)
			assert.Equal(t, tt.wantReason, reason)
		})
	}
}

func TestMapElement_AttachesOpeningHoursSource(t *testing.T) {
	t.Parallel()

	element := overpassElement{
		Type: "node", ID: 1, Lat: 56.3, Lon: 44.0,
		Tags: map[string]string{
			"name":              "Музей",
			"tourism":           "museum",
			"opening_hours":     "Mo-Fr 10:00-19:00; Dec 25 off",
			"opening_hours:url": "https://museum.example/hours",
		},
	}

	place, ok := MapElement(element, "Nizhny Novgorod", fixedNow)

	require.True(t, ok)
	require.Len(t, place.RecurringExceptions, 1)
	require.NotNil(t, place.RecurringExceptions[0].SourceURL)
	assert.Equal(t, "https://museum.example/hours", *place.RecurringExceptions[0].SourceURL)
}

func TestMapElement_DropsAnInvalidOpeningHoursSource(t *testing.T) {
	t.Parallel()

	element := overpassElement{
		Type: "node", ID: 1, Lat: 56.3, Lon: 44.0,
		Tags: map[string]string{
			"name":              "Музей",
			"tourism":           "museum",
			"opening_hours":     "Mo-Fr 10:00-19:00; Dec 25 off",
			"opening_hours:url": "ftp://museum.example/hours",
		},
	}

	place, ok := MapElement(element, "Nizhny Novgorod", fixedNow)

	require.True(t, ok)
	require.Len(t, place.RecurringExceptions, 1)
	assert.Nil(t, place.RecurringExceptions[0].SourceURL)
}

func TestNormalizeWebsite(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "keeps a clean url", raw: "https://cafe.example", want: "https://cafe.example"},
		{name: "lowercases scheme and host", raw: "HTTPS://Example.COM/Menu", want: "https://example.com/Menu"},
		{name: "trims spaces", raw: "  http://example.com  ", want: "http://example.com"},
		{name: "keeps query without a path", raw: "https://example.com?id=1", want: "https://example.com?id=1"},
		{name: "drops a non-http scheme", raw: "ftp://example.com", want: ""},
		{name: "drops a relative url", raw: "example.com", want: ""},
		{name: "drops an inner space", raw: "https://exa mple.com", want: ""},
		{name: "empty", raw: " ", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, normalizeWebsite(tt.raw))
		})
	}
}

// FuzzNormalizePhone checks that an accepted number matches the database CHECK.
func FuzzNormalizePhone(f *testing.F) {
	for _, raw := range []string{"+78311234567", "8 (831) 123-45-67", "12345", "", "call the museum"} {
		f.Add(raw)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		phone := normalizePhone(raw, "")
		if phone == nil {
			return
		}
		assert.Regexp(t, phonePattern, *phone)
	})
}

// FuzzNormalizeWebsite checks that an accepted website is an absolute http(s)
// URL without whitespace.
func FuzzNormalizeWebsite(f *testing.F) {
	for _, raw := range []string{"https://cafe.example", "HTTPS://Example.COM/Menu", "ftp://example.com", "", "http://exa mple.com"} {
		f.Add(raw)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		website := normalizeWebsite(raw)
		if website == "" {
			return
		}
		assert.True(t, strings.HasPrefix(website, "http://") || strings.HasPrefix(website, "https://"))
		assert.False(t, strings.ContainsAny(website, " \t\n\r"))
	})
}

// FuzzMapElement checks that a mapped place always passes the domain
// validation and never panics, whatever tags and coordinates it gets.
func FuzzMapElement(f *testing.F) {
	f.Add("name=Музей;tourism=museum;opening_hours=Mo-Fr 10:00-19:00", 56.32, 44.0)
	f.Add("name=Парк;leisure=park;phone=8 (831) 123-45-67;website=https://park.example", 56.33, 44.01)
	f.Add("name=;fee=no;charge=300 RUB", math.NaN(), math.Inf(1))
	f.Add("", 0.0, 0.0)

	f.Fuzz(func(t *testing.T, raw string, latitude, longitude float64) {
		element := overpassElement{
			Type: "node", ID: 1, Lat: latitude, Lon: longitude,
			Timestamp: "2026-05-01T10:00:00Z",
			Tags:      parseTagPairs(raw),
		}
		place, ok := MapElement(element, "Nizhny Novgorod", fixedNow)
		if !ok {
			return
		}
		require.NoError(t, place.Validate())
	})
}

// parseTagPairs turns a fuzz string such as "name=Park;tourism=museum" into an
// OSM tag map.
func parseTagPairs(raw string) map[string]string {
	tags := make(map[string]string)
	for pair := range strings.SplitSeq(raw, ";") {
		key, value, found := strings.Cut(pair, "=")
		if !found || key == "" {
			continue
		}
		tags[key] = value
	}
	return tags
}

func TestMapper_Language(t *testing.T) {
	t.Parallel()

	const city = "Berlin"
	baseTags := map[string]string{
		"name":           "Berliner Museum",
		"name:ru":        "Берлинский музей",
		"name:en":        "Berlin Museum",
		"description":    "Ein Museum.",
		"description:ru": "Музей.",
		"description:en": "A museum.",
		"tourism":        "museum",
	}
	tests := []struct {
		mapper          Mapper
		name            string
		wantName        string
		wantDescription string
	}{
		{name: "zero value prefers Russian", mapper: Mapper{}, wantName: "Берлинский музей", wantDescription: "Музей."},
		{name: "Russian explicitly", mapper: Mapper{Language: "ru"}, wantName: "Берлинский музей", wantDescription: "Музей."},
		{name: "English prefers English tags", mapper: Mapper{Language: "en"}, wantName: "Berlin Museum", wantDescription: "A museum."},
		{name: "unknown language falls back to plain tags", mapper: Mapper{Language: "fr"}, wantName: "Berliner Museum", wantDescription: "Ein Museum."},
		{name: "local reads only plain tags", mapper: Mapper{Language: "local"}, wantName: "Berliner Museum", wantDescription: "Ein Museum."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			element := overpassElement{Type: "node", ID: 1, Lat: 52.5, Lon: 13.4, Tags: maps.Clone(baseTags)}
			place, _, ok := tt.mapper.MapElement(element, city, fixedNow)

			require.True(t, ok)
			assert.Equal(t, tt.wantName, place.Name)
			assert.Equal(t, tt.wantDescription, place.Description)
		})
	}
}

func TestMapper_FallbackDescriptionLanguage(t *testing.T) {
	t.Parallel()

	element := overpassElement{
		Type: "node", ID: 1, Lat: 52.5, Lon: 13.4,
		Tags: map[string]string{"name": "Museum", "tourism": "museum"},
	}

	tests := []struct {
		mapper Mapper
		name   string
		want   string
	}{
		{name: "Russian fallback", mapper: Mapper{}, want: "Музей в городе Berlin."},
		{name: "English fallback", mapper: Mapper{Language: "en"}, want: "Museum in Berlin."},
		{name: "local fallback is English", mapper: Mapper{Language: "local"}, want: "Museum in Berlin."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			place, _, ok := tt.mapper.MapElement(element, "Berlin", fixedNow)
			require.True(t, ok)
			assert.Equal(t, tt.want, place.Description)
		})
	}
}

func TestMapper_DefaultTicketCurrency(t *testing.T) {
	t.Parallel()

	element := overpassElement{
		Type: "node", ID: 1, Lat: 52.5, Lon: 13.4,
		Tags: map[string]string{"name": "Museum", "tourism": "museum", "fee": "no"},
	}

	place, _, ok := (Mapper{Currency: "EUR"}).MapElement(element, "Berlin", fixedNow)

	require.True(t, ok)
	require.Len(t, place.TicketPrices, 1)
	require.NotNil(t, place.TicketPrices[0].Currency)
	assert.Equal(t, "EUR", *place.TicketPrices[0].Currency)
}

func TestCategoryLabels_CoverEveryAllowedCategory(t *testing.T) {
	t.Parallel()

	for _, language := range []string{defaultLanguage, "en", localLanguage} {
		labels := categoryLabelsFor(language)
		for category := range domain.AllowedCategories {
			assert.NotEmpty(t, labels[category], "language %s is missing a label for %s", language, category)
		}
	}
}

func TestNormalizePhone_CountryCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		want        *string
		name        string
		raw         string
		countryCode string
	}{
		{name: "default expands Russian 8 prefix", raw: "8 (831) 123-45-67", want: new("+78311234567")},
		{name: "default expands Russian 7 prefix", raw: "7 (831) 123-45-67", want: new("+78311234567")},
		{name: "explicit plus is kept", raw: "+44 20 7946 0958", want: new("+442079460958")},
		{name: "US national with code 1", raw: "(212) 555-1234", countryCode: "1", want: new("+12125551234")},
		{name: "German national with code 49 drops the trunk zero", raw: "030 12345678", countryCode: "49", want: new("+493012345678")},
		{name: "country code with a plus is accepted", raw: "020 7946 0958", countryCode: "+44", want: new("+442079460958")},
		{name: "empty", raw: " ", want: nil},
		{name: "too short", raw: "12345", countryCode: "1", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := normalizePhone(tt.raw, tt.countryCode)

			if tt.want == nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, *tt.want, *got)
		})
	}
}

func BenchmarkMapElement(b *testing.B) {
	element := overpassElement{
		Type: "node", ID: 42, Lat: 56.32, Lon: 44.0,
		Timestamp: "2026-05-01T10:00:00Z",
		Tags: map[string]string{
			"name": "Музей Кремля", "name:ru": "Музей Кремля", "tourism": "museum",
			"opening_hours": "Mo-Fr 10:00-19:00; Sa-Su 11:00-17:00",
			"addr:street":   "Кремль", "addr:housenumber": "1",
			"phone": "+7 831 123-45-67", "website": "https://kremlin.example",
		},
	}
	b.ReportAllocs()
	for b.Loop() {
		MapElement(element, "Nizhny Novgorod", fixedNow)
	}
}
