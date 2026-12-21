package places_twogis_provider

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// testItem returns a mapped museum object.
func testItem() item {
	return item{
		ID:          "70000001018276833",
		Name:        "Музей истории, музей",
		Type:        "attraction",
		AddressName: "Большая Покровская, 1",
		Point:       &point{Lat: 56.32, Lon: 44.0},
		Rubrics:     []rubric{{Name: "Музеи", Alias: "muzeyi"}},
	}
}

func TestMapItem_MapsARubricOntoTheDomain(t *testing.T) {
	t.Parallel()

	place, ok := MapItem(testItem(), "Нижний Новгород")

	require.True(t, ok)
	assert.Equal(t, "Музей истории", place.Name)
	assert.Equal(t, "Большая Покровская, 1, Нижний Новгород", place.Address)
	assert.Equal(t, "Музеи в городе Нижний Новгород.", place.Description)
	assert.Equal(t, []domain.Category{domain.CategoryMuseum}, place.Categories)
	assert.Equal(t, []domain.Interest{domain.InterestHistory}, place.Interests)
	assert.Equal(t, domain.PlaceTypeInterior, place.PlaceType)
	assert.Equal(t, 90, place.VisitDurationMinutes)
	assert.Equal(t, domain.PlaceStatusActive, place.Status)
	assert.Equal(t, domain.OpeningHoursStatusUnknown, place.OpeningHoursStatus)
	assert.InDelta(t, 56.32, place.Latitude, 1e-9)
	assert.InDelta(t, 44.0, place.Longitude, 1e-9)
}

func TestMapItem_PrefersTheFullAddress(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.FullAddressName = "Нижний Новгород, Большая Покровская, 1"

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	assert.Equal(t, "Нижний Новгород, Большая Покровская, 1", place.Address)
}

func TestMapItem_ConvertsTheWeeklySchedule(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Schedule = map[string]daySchedule{
		"Mon": {WorkingHours: []workingHour{{From: new("10:00"), To: new("18:00")}}},
		"Tue": {DayOff: true},
		"Wed": {WorkingHours: []workingHour{{From: new("22:00"), To: new("02:00")}}},
		"Sun": {Is24x7: true},
	}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	assert.Equal(t, domain.OpeningHoursStatusKnown, place.OpeningHoursStatus)
	assert.Equal(t, []domain.OpeningHours{
		{DayOfWeek: 1, OpensAt: new(600), ClosesAt: new(1080)},
		{DayOfWeek: 2, IsClosed: true},
		{DayOfWeek: 3, OpensAt: new(4200), ClosesAt: new(4440)},
		{DayOfWeek: 7, OpensAt: new(8640), ClosesAt: new(10080)},
	}, place.OpeningHours)
}

func TestMapItem_ConvertsSpecialDatesToExceptions(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.ScheduleSpecial = []scheduleSpecial{
		{Date: "2026-12-31", WorkingHours: []workingHour{{From: new("10:00"), To: new("14:00")}}},
		{Date: "2027-01-01"},
		{Date: "not a date"},
	}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	require.Len(t, place.Exceptions, 2)
	assert.Equal(t, time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC), place.Exceptions[0].ExceptionDate)
	assert.False(t, place.Exceptions[0].IsClosed)
	require.Len(t, place.Exceptions[0].Intervals, 1)
	assert.Equal(t, 600, *place.Exceptions[0].Intervals[0].OpensAt)
	assert.Equal(t, 840, *place.Exceptions[0].Intervals[0].ClosesAt)
	assert.True(t, place.Exceptions[1].IsClosed)
}

func TestMapItem_MarksAnOpenAirCategoryAsUnrestricted(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Rubrics = []rubric{{Name: "Парки"}}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	assert.Equal(t, domain.OpeningHoursStatusUnrestricted, place.OpeningHoursStatus)
}

func TestMapItem_PrefersTheSpecificRubricKeyword(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Rubrics = []rubric{{Name: "Кинотеатры"}}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	assert.Equal(t, []domain.Category{domain.CategoryCinema}, place.Categories)
}

func TestMapItem_DoesNotMistakeAZooForAPark(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Rubrics = []rubric{{Name: "Зоопарки"}}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	assert.Equal(t, []domain.Category{domain.CategoryZoo}, place.Categories)
}

func TestMapItem_IgnoresAKindergarten(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Rubrics = []rubric{{Name: "Детские сады"}}

	_, ok := MapItem(object, "Нижний Новгород")

	assert.False(t, ok)
}

func TestMapItem_MergesTheCategoriesOfAllRubrics(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Rubrics = []rubric{{Name: "Парки"}, {Name: "Достопримечательности"}}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	assert.ElementsMatch(t, []domain.Category{domain.CategoryPark, domain.CategoryHistorical}, place.Categories)
	assert.ElementsMatch(t, []domain.Interest{domain.InterestNature, domain.InterestHistory}, place.Interests)
}

func TestMapItem_SkipsAnUnmappedRubric(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Rubrics = []rubric{{Name: "Магазины"}}

	_, ok := MapItem(object, "Нижний Новгород")

	assert.False(t, ok)
}

func TestMapItem_SkipsAnObjectWithoutCoordinates(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.Point = nil

	_, ok := MapItem(object, "Нижний Новгород")

	assert.False(t, ok)
}

func TestMapItem_ReadsValidContacts(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.ContactGroups = []contactGroup{{Contacts: []contact{
		{Type: "phone", Value: "+7 (495) 795-37-95"},
		{Type: "phone", Value: "+74957953795"},
		{Type: "website", URL: "HTTPS://Example.COM/Path"},
	}}}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok)
	require.NotNil(t, place.Phone)
	assert.Equal(t, "+74957953795", *place.Phone)
	require.NotNil(t, place.WebsiteURL)
	assert.Equal(t, "https://example.com/Path", *place.WebsiteURL)
}
