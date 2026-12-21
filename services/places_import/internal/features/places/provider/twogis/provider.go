package places_twogis_provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// DefaultQueries are the text searches covering the mapped rubrics. 2GIS is a
// Russian-first catalog, so the queries are Russian.
var DefaultQueries = []string{
	"музей",
	"галерея",
	"театр",
	"кинотеатр",
	"зоопарк",
	"океанариум",
	"аквапарк",
	"парк",
	"сквер",
	"храм",
	"памятник",
	"достопримечательность",
	"ресторан",
	"кафе",
	"бар",
	"рынок",
}

// Provider fetches 2GIS places through the Places API.
type Provider struct {
	// Client queries the 2GIS Places API.
	Client *Client
	// Queries are the text searches of one run. Empty uses DefaultQueries.
	Queries []string
	// Now supplies the clock for source timestamps. A nil value uses
	// time.Now.
	Now  func() time.Time
	seen []domain.SourceID
	// fetched is the number of unique upstream objects of the last Fetch.
	fetched int
}

// NewProvider returns the 2GIS provider.
func NewProvider(client *Client) *Provider {
	if client == nil {
		client = NewClient("")
	}
	return &Provider{Client: client}
}

// Name returns the stable provider name stored in place_sources.
func (p *Provider) Name() string { return ProviderName }

// Fetched returns the raw upstream record count of the last Fetch call.
func (p *Provider) Fetched() int { return p.fetched }

// Seen returns the upstream identities of the last Fetch call, including
// objects that did not map onto a candidate.
func (p *Provider) Seen() []domain.SourceID { return p.seen }

// Fetch resolves the 2GIS city from the bounding box center, runs every query
// and maps the unique objects. A failed query fails the whole fetch: a partial
// city is never returned as complete.
func (p *Provider) Fetch(ctx context.Context, city domain.City) ([]domain.Candidate, error) {
	latitude, longitude, err := bboxCenter(city.BBox)
	if err != nil {
		return nil, err
	}
	cityID, err := p.Client.CityID(ctx, latitude, longitude)
	if err != nil {
		return nil, err
	}

	now := p.currentTime()
	seen := make(map[domain.SourceID]struct{})
	order := make([]domain.SourceID, 0)
	candidates := make([]domain.Candidate, 0)
	for _, query := range p.queries() {
		objects, err := p.Client.SearchAll(ctx, query, cityID)
		if err != nil {
			return nil, fmt.Errorf("search 2gis %q: %w", query, err)
		}
		for _, object := range objects {
			identity, ok := sourceID(object)
			if !ok {
				continue
			}
			if _, exists := seen[identity]; exists {
				continue
			}
			seen[identity] = struct{}{}
			order = append(order, identity)

			place, ok := MapItem(object, city.Name)
			if !ok {
				continue
			}
			candidates = append(candidates, domain.Candidate{
				Source: domain.PlaceSource{
					Provider:        ProviderName,
					ExternalType:    identity.Type,
					ExternalID:      identity.ID,
					SourceURL:       objectURL(identity.ID),
					SourceUpdatedAt: now.UTC(),
				},
				Place: place,
			})
		}
	}

	p.fetched = len(order)
	p.seen = order
	return candidates, nil
}

// sourceID parses the upstream identity of one object. 2GIS ids are numeric
// strings that fit the BIGINT source identity.
func sourceID(object item) (domain.SourceID, bool) {
	id, err := strconv.ParseInt(object.ID, 10, 64)
	if err != nil || id <= 0 {
		return domain.SourceID{}, false
	}
	externalType := strings.TrimSpace(object.Type)
	if externalType == "" {
		externalType = "object"
	}
	return domain.SourceID{Type: externalType, ID: id}, true
}

// objectURL returns the public 2GIS page of one object. 2GIS firm URLs
// normally carry a city segment; the city-less form is used because the
// provider does not know the city slug.
func objectURL(id int64) string {
	return fmt.Sprintf("https://2gis.ru/firm/%d", id)
}

// bboxCenter returns the center of a south,west,north,east bounding box.
func bboxCenter(bbox string) (latitude, longitude float64, err error) {
	if err := domain.ValidateBBox(bbox); err != nil {
		return 0, 0, err
	}
	parts := strings.Split(bbox, ",")
	values := make([]float64, 4)
	for index, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return 0, 0, fmt.Errorf("parse bbox %q: %w", bbox, err)
		}
		values[index] = value
	}
	return (values[0] + values[2]) / 2, (values[1] + values[3]) / 2, nil
}

// queries returns the configured search queries or the defaults.
func (p *Provider) queries() []string {
	if len(p.Queries) > 0 {
		return p.Queries
	}
	return DefaultQueries
}

// currentTime returns the configured clock or time.Now.
func (p *Provider) currentTime() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}
