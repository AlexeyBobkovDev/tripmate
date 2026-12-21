package domain

import (
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// Category identifies the kind of place, such as a museum or a park. The
// values mirror the route_generator.place_category enum.
type Category string

// Supported categories, one per route_generator.place_category value.
const (
	CategoryMuseum        Category = "museum"
	CategoryArtGallery    Category = "art_gallery"
	CategoryTheater       Category = "theater"
	CategoryCinema        Category = "cinema"
	CategoryMonument      Category = "monument"
	CategoryHistorical    Category = "historical_site"
	CategoryReligious     Category = "religious_site"
	CategoryPark          Category = "park"
	CategoryGarden        Category = "garden"
	CategorySquare        Category = "square"
	CategoryStreet        Category = "street"
	CategoryArchitecture  Category = "architecture"
	CategoryObservation   Category = "observation_deck"
	CategoryEntertainment Category = "entertainment"
	CategoryRestaurant    Category = "restaurant"
	CategoryCafe          Category = "cafe"
	CategoryBar           Category = "bar"
	CategoryShopping      Category = "shopping"
	CategoryMarket        Category = "market"
	CategoryNature        Category = "nature"
	CategoryZoo           Category = "zoo"
	CategoryAquarium      Category = "aquarium"
	CategorySports        Category = "sports"
	CategoryEventVenue    Category = "event_venue"
)

// AllowedCategories is the set of categories the database enum accepts.
var AllowedCategories = map[Category]struct{}{
	CategoryMuseum:        {},
	CategoryArtGallery:    {},
	CategoryTheater:       {},
	CategoryCinema:        {},
	CategoryMonument:      {},
	CategoryHistorical:    {},
	CategoryReligious:     {},
	CategoryPark:          {},
	CategoryGarden:        {},
	CategorySquare:        {},
	CategoryStreet:        {},
	CategoryArchitecture:  {},
	CategoryObservation:   {},
	CategoryEntertainment: {},
	CategoryRestaurant:    {},
	CategoryCafe:          {},
	CategoryBar:           {},
	CategoryShopping:      {},
	CategoryMarket:        {},
	CategoryNature:        {},
	CategoryZoo:           {},
	CategoryAquarium:      {},
	CategorySports:        {},
	CategoryEventVenue:    {},
}

// validateCategories checks that the list is neither empty nor contains an
// unsupported value, mirroring the places_categories constraint.
func validateCategories(categories []Category) error {
	if len(categories) == 0 {
		return core_errors.ErrInvalidCategories
	}
	for _, category := range categories {
		if _, ok := AllowedCategories[category]; !ok {
			return core_errors.ErrInvalidCategories
		}
	}
	return nil
}
