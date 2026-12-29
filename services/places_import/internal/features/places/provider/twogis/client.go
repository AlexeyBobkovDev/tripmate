// Package places_twogis_provider fetches places from the 2GIS Places API and
// maps them onto the TripMate domain. It is an enrichment provider: its paged
// results are partial, so the pipeline never prunes places from them.
package places_twogis_provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// ProviderName identifies 2GIS in place_sources.
	ProviderName = "2gis"
	// DefaultBaseURL is the 2GIS Catalog API endpoint.
	DefaultBaseURL = "https://catalog.api.2gis.com"
	// twogisUserAgent identifies the tool to the API.
	twogisUserAgent = "TripMate places sync/1.0 (+https://github.com/AlexeyBobkovDev/tripmate)"
	// defaultLocale asks for Russian names, matching 2GIS data coverage.
	defaultLocale = "ru_RU"
	// defaultPageSize is the largest page the Places API returns.
	defaultPageSize = 50
	// defaultMaxPages caps how many pages one query reads, so one broad query
	// cannot run forever. A capped query is a partial result; the 2GIS
	// provider never deactivates places from its fetch for that reason.
	defaultMaxPages = 50
	// defaultAttempts is the number of tries per request.
	defaultAttempts = 3
	// defaultBackoff is the first retry delay; it doubles per attempt.
	defaultBackoff = time.Second
	// defaultMaxResponseBytes bounds one decoded response body.
	defaultMaxResponseBytes = 16 << 20
	// itemQueryFields are the additional object fields every search requests:
	// coordinates, address, rubrics and schedule drive the mapping, contacts
	// are optional and may be absent without an extra key permission.
	itemQueryFields = "items.point,items.full_address_name,items.rubrics,items.schedule,items.schedule_special,items.contact_groups"
)

// ErrAPIResponse is returned when 2GIS answers with an unsuccessful meta code.
var ErrAPIResponse = errors.New("2gis: unsuccessful response")

// ErrCityNotFound is returned when the coordinates resolve to no 2GIS city.
var ErrCityNotFound = errors.New("2gis: city not found")

// apiResponse is the envelope of a 2GIS Catalog response.
type apiResponse struct {
	Meta   apiMeta   `json:"meta"`
	Result apiResult `json:"result"`
}

// apiMeta is the response metadata with the result code and error details.
type apiMeta struct {
	Error *apiError `json:"error"`
	Code  int       `json:"code"`
}

// apiError describes why a request failed.
type apiError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

// apiResult is the payload of one Catalog response.
type apiResult struct {
	Items []item `json:"items"`
	Total int    `json:"total"`
}

// item is one 2GIS catalog object: an organization branch, a building or a
// map object such as an attraction.
type item struct {
	Point           *point                 `json:"point"`
	ID              string                 `json:"id"`
	Name            string                 `json:"name"`
	Type            string                 `json:"type"`
	AddressName     string                 `json:"address_name"`
	FullAddressName string                 `json:"full_address_name"`
	Rubrics         []rubric               `json:"rubrics"`
	Schedule        map[string]daySchedule `json:"schedule"`
	ScheduleSpecial []scheduleSpecial      `json:"schedule_special"`
	ContactGroups   []contactGroup         `json:"contact_groups"`
}

// point is the WGS84 position of an object.
type point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// rubric is one 2GIS category of an object.
type rubric struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Alias    string `json:"alias"`
	Kind     string `json:"kind"`
	ParentID string `json:"parent_id"`
}

// daySchedule is the working hours of one weekday. Both day_off spellings are
// decoded because 2GIS uses them inconsistently across object types.
type daySchedule struct {
	WorkingHours []workingHour `json:"working_hours"`
	IsDayOff     bool          `json:"is_day_off"`
	DayOff       bool          `json:"day_off"`
	Is24x7       bool          `json:"is_24x7"`
}

// workingHour is one time range of a day or of a special date.
type workingHour struct {
	From *string `json:"from"`
	To   *string `json:"to"`
}

// scheduleSpecial is the working hours of one exceptional date.
type scheduleSpecial struct {
	Date         string        `json:"date"`
	WorkingHours []workingHour `json:"working_hours"`
}

// contactGroup groups the contacts of one organization.
type contactGroup struct {
	Contacts []contact `json:"contacts"`
}

// contact is one phone, website, email or other contact value.
type contact struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	URL   string `json:"url"`
	Value string `json:"value"`
}

// Client queries the 2GIS Places API. The zero value is usable: missing
// settings fall back to the defaults, but Key must be set.
type Client struct {
	// HTTPClient performs requests. A nil value uses http.DefaultClient.
	HTTPClient *http.Client
	// sleep waits between retries; tests inject a fake.
	sleep func(context.Context, time.Duration) error
	// BaseURL is the Catalog API endpoint. Empty uses DefaultBaseURL.
	BaseURL string
	// Key is the 2GIS API key.
	Key string
	// Locale is the language of names and search, ru_RU by default.
	Locale string
	// PageSize is the number of objects per page. Zero uses the default.
	PageSize int
	// MaxPages caps the pages read per query. Zero uses the default.
	MaxPages int
	// Attempts is the number of tries per request. Values below one mean one.
	Attempts int
	// BaseBackoff is the first retry delay. Zero uses the default.
	BaseBackoff time.Duration
	// MaxResponseBytes bounds the decoded response body. Zero uses the
	// default.
	MaxResponseBytes int64
}

// NewClient returns a client for the given 2GIS API key.
func NewClient(key string) *Client {
	return &Client{
		HTTPClient:  &http.Client{},
		Key:         key,
		Locale:      defaultLocale,
		PageSize:    defaultPageSize,
		MaxPages:    defaultMaxPages,
		Attempts:    defaultAttempts,
		BaseBackoff: defaultBackoff,
		sleep:       sleepContext,
	}
}

// CityID resolves the 2GIS city id at the coordinates. 2GIS ids are numeric
// strings that fit the BIGINT source identity.
func (c *Client) CityID(ctx context.Context, latitude, longitude float64) (int64, error) {
	params := url.Values{}
	params.Set("lon", strconv.FormatFloat(longitude, 'f', -1, 64))
	params.Set("lat", strconv.FormatFloat(latitude, 'f', -1, 64))
	params.Set("type", "adm_div.city")

	payload, err := c.get(ctx, "/3.0/items", params)
	if err != nil {
		return 0, err
	}
	if len(payload.Result.Items) == 0 {
		return 0, fmt.Errorf("%w at %v,%v", ErrCityNotFound, latitude, longitude)
	}
	id := payload.Result.Items[0].ID
	parsed, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("2gis: parse city id %q: %w", id, err)
	}
	return parsed, nil
}

// Search reads one page of objects matching the text query in the city and
// returns them with the total number of matches.
func (c *Client) Search(ctx context.Context, query string, cityID int64, page int) ([]item, int, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("city_id", strconv.FormatInt(cityID, 10))
	params.Set("fields", itemQueryFields)
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(c.pageSize()))

	payload, err := c.get(ctx, "/3.0/items", params)
	if err != nil {
		return nil, 0, err
	}
	return payload.Result.Items, payload.Result.Total, nil
}

// SearchAll reads every page of one query until the total is read or MaxPages
// is reached. A capped result is partial, which the provider never treats as
// proof that an object disappeared.
func (c *Client) SearchAll(ctx context.Context, query string, cityID int64) ([]item, error) {
	all := make([]item, 0, c.pageSize())
	for page := 1; page <= c.maxPages(); page++ {
		items, total, err := c.Search(ctx, query, cityID, page)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if len(items) == 0 || page*c.pageSize() >= total {
			break
		}
	}
	return all, nil
}

// get performs one API request with retries and returns the decoded response.
func (c *Client) get(ctx context.Context, path string, params url.Values) (*apiResponse, error) {
	params.Set("key", c.Key)
	if c.Locale != "" {
		params.Set("locale", c.Locale)
	}
	endpoint := strings.TrimRight(c.baseURL(), "/") + path + "?" + params.Encode()

	attempts := max(c.Attempts, 1)
	delay := c.baseBackoff()

	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if attempt > 1 {
			if err := c.wait(ctx, delay); err != nil {
				return nil, fmt.Errorf("wait before retry: %w", err)
			}
			delay *= 2
		}

		payload, retryAfter, err := c.attempt(ctx, endpoint)
		if err == nil {
			return payload, nil
		}
		lastErr = err
		if retryAfter > 0 {
			delay = retryAfter
		}
		if !retryableError(err) {
			break
		}
	}
	return nil, lastErr
}

// attempt performs one HTTP request and decodes the answer.
func (c *Client) attempt(
	ctx context.Context,
	endpoint string,
) (payload *apiResponse, retryAfter time.Duration, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("build request: %w", redactRequestError(err))
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", twogisUserAgent)

	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("request: %w", redactRequestError(err))
	}
	defer func() {
		if closeErr := response.Body.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	if response.StatusCode != http.StatusOK {
		return nil, parseRetryAfter(response.Header.Get("Retry-After")), &apiStatusError{
			status:     response.StatusCode,
			statusText: response.Status,
		}
	}

	var decoded apiResponse
	limitedBody := io.LimitReader(response.Body, c.maxResponseBytes())
	if decodeErr := json.NewDecoder(limitedBody).Decode(&decoded); decodeErr != nil {
		return nil, 0, fmt.Errorf("decode response: %w", decodeErr)
	}
	if decoded.Meta.Code != 0 && decoded.Meta.Code != http.StatusOK {
		message := ""
		if decoded.Meta.Error != nil {
			message = decoded.Meta.Error.Message
		}
		return nil, 0, fmt.Errorf("%w: code %d: %s", ErrAPIResponse, decoded.Meta.Code, message)
	}
	return &decoded, 0, nil
}

// apiStatusError is a non-200 answer from the 2GIS API.
type apiStatusError struct {
	statusText string
	status     int
}

// Error returns the failed status line.
func (e *apiStatusError) Error() string {
	return fmt.Sprintf("query 2gis: unexpected status %s", e.statusText)
}

// retryable reports whether the same request may succeed later.
func (e *apiStatusError) retryable() bool {
	return e.status == http.StatusTooManyRequests ||
		e.status == http.StatusRequestTimeout ||
		e.status >= http.StatusInternalServerError
}

// retryableError reports whether another attempt may succeed.
func retryableError(err error) bool {
	if statusErr, ok := errors.AsType[*apiStatusError](err); ok {
		return statusErr.retryable()
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	return true
}

// redactRequestError removes the request URL from a transport error: the 2GIS
// URL carries the API key in its query string, and *url.Error prints the full
// URL. The underlying cause is kept, so callers can still classify the error.
func redactRequestError(err error) error {
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		return fmt.Errorf("%s: %w", urlErr.Op, urlErr.Err)
	}
	return err
}

// parseRetryAfter accepts the delay-seconds form of Retry-After.
func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

// baseURL returns the configured endpoint or the default.
func (c *Client) baseURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return DefaultBaseURL
}

// pageSize returns the configured page size or the default.
func (c *Client) pageSize() int {
	if c.PageSize > 0 {
		return c.PageSize
	}
	return defaultPageSize
}

// maxPages returns the configured page cap or the default.
func (c *Client) maxPages() int {
	if c.MaxPages > 0 {
		return c.MaxPages
	}
	return defaultMaxPages
}

// baseBackoff returns the configured first retry delay or the default.
func (c *Client) baseBackoff() time.Duration {
	if c.BaseBackoff > 0 {
		return c.BaseBackoff
	}
	return defaultBackoff
}

// maxResponseBytes returns the configured body limit or the default.
func (c *Client) maxResponseBytes() int64 {
	if c.MaxResponseBytes > 0 {
		return c.MaxResponseBytes
	}
	return defaultMaxResponseBytes
}

// wait sleeps unless the context is canceled first.
func (c *Client) wait(ctx context.Context, duration time.Duration) error {
	if c.sleep != nil {
		return c.sleep(ctx, duration)
	}
	return sleepContext(ctx, duration)
}

// sleepContext waits for duration or until the context is done.
func sleepContext(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return nil
	}

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
