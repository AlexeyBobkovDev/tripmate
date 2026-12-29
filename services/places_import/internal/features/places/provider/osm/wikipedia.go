package places_osm_provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	// defaultWikidataAPI is the public Wikidata API endpoint.
	defaultWikidataAPI = "https://www.wikidata.org/w/api.php"
	// defaultWikiLanguage is used by wikipedia tags without a language prefix.
	defaultWikiLanguage = "ru"
	// defaultWikiBatch is the MediaWiki limit for titles and ids per request.
	defaultWikiBatch = 50
	// defaultWikiParamBytes bounds the encoded titles or ids parameter of one
	// request: percent-encoded non-ASCII titles overflow the URL limit of the
	// API (HTTP 414) long before the batch size is reached.
	defaultWikiParamBytes = 6000
	// defaultWikiResponseBytes bounds one decoded MediaWiki response.
	defaultWikiResponseBytes = 8 << 20
	// defaultWikiUserAgent identifies the tool to the Wikimedia APIs.
	defaultWikiUserAgent = "TripMate places sync/1.0"
	// wikiRequestTimeout bounds one MediaWiki request.
	wikiRequestTimeout = 30 * time.Second
	// defaultWikiAttempts bounds how often a transient MediaWiki failure is
	// retried.
	defaultWikiAttempts = 3
	// defaultWikiBackoff is the first retry delay; it doubles per attempt.
	defaultWikiBackoff = time.Second
	// defaultWikiMaxBackoff caps the retry delay.
	defaultWikiMaxBackoff = 15 * time.Second
)

// WikiEnricher fills missing descriptions and websites of OSM elements from
// their wikipedia and wikidata tags through the public MediaWiki APIs. It only
// fills gaps: a description or website already present in the OSM tags is
// never replaced.
type WikiEnricher struct {
	// HTTPClient performs the API requests. A nil value uses a client with a
	// 30 second timeout.
	HTTPClient *http.Client
	// WikipediaAPI returns the MediaWiki API endpoint for a language code.
	// A nil value uses https://<lang>.wikipedia.org/w/api.php.
	WikipediaAPI func(lang string) string
	// sleep waits between retries. It is a field so tests can avoid real
	// delays; nil uses a context-aware timer.
	sleep func(ctx context.Context, delay time.Duration) error
	// WikidataAPI is the Wikidata API endpoint. Empty uses the public one.
	WikidataAPI string
	// DefaultLanguage is used by wikipedia tags without a language prefix.
	DefaultLanguage string
	// UserAgent identifies the tool to the Wikimedia APIs.
	UserAgent string
	// MaxBatch is the maximum number of titles or ids per request.
	MaxBatch int
	// MaxParamBytes bounds the encoded length of the joined titles or ids of
	// one request. Zero uses 6000 bytes.
	MaxParamBytes int
	// MaxAttempts bounds how often one MediaWiki request is tried. Zero
	// uses 3 attempts.
	MaxAttempts int
	// MaxResponseBytes bounds one decoded response.
	MaxResponseBytes int64
	// BaseBackoff is the first retry delay; it doubles per attempt up to
	// MaxBackoff. Zero uses one second.
	BaseBackoff time.Duration
	// MaxBackoff caps the retry delay. Zero uses 15 seconds.
	MaxBackoff time.Duration
}

// NewWikiEnricher returns an enricher with the public endpoints and defaults.
func NewWikiEnricher() *WikiEnricher {
	return &WikiEnricher{}
}

// wikiRef is the wikipedia/wikidata identity of one OSM element.
type wikiRef struct {
	// lang is the language code of the wikipedia tag.
	lang string
	// title is the article title of the wikipedia tag.
	title string
	// id is the wikidata entity id of the wikidata tag.
	id string
}

// wikiTitle is one article title on one Wikipedia language.
type wikiTitle struct {
	lang  string
	title string
}

// wikiExtract is the fetched article summary of one requested title.
type wikiExtract struct {
	extract string
	// wikibase is the Wikidata id from the page props, empty when absent.
	wikibase string
}

// wikiValue is a language value, as returned for Wikidata descriptions.
type wikiValue struct {
	Language string `json:"language"`
	Value    string `json:"value"`
}

// wikiSitelink is one Wikimedia project page of a Wikidata entity.
type wikiSitelink struct {
	Site  string `json:"site"`
	Title string `json:"title"`
}

// wikiClaim is one Wikidata statement. Only the raw value is kept because
// statements of different properties carry different value types.
type wikiClaim struct {
	MainSnak struct {
		DataValue struct {
			Value json.RawMessage `json:"value"`
		} `json:"datavalue"`
	} `json:"mainsnak"`
}

// wikiEntity is the subset of a Wikidata entity the enricher reads.
type wikiEntity struct {
	Descriptions map[string]wikiValue    `json:"descriptions"`
	Claims       map[string][]wikiClaim  `json:"claims"`
	Sitelinks    map[string]wikiSitelink `json:"sitelinks"`
	ID           string                  `json:"id"`
}

// sitelinkTitles returns the article titles of the entity per language.
func (e wikiEntity) sitelinkTitles() []wikiTitle {
	titles := make([]wikiTitle, 0, len(e.Sitelinks))
	for site, link := range e.Sitelinks {
		if !strings.HasSuffix(site, "wiki") || len(site) <= len("wiki") || link.Title == "" {
			continue
		}
		titles = append(titles, wikiTitle{lang: strings.TrimSuffix(site, "wiki"), title: link.Title})
	}
	sort.Slice(titles, func(i, j int) bool {
		if titles[i].lang != titles[j].lang {
			return titles[i].lang < titles[j].lang
		}
		return titles[i].title < titles[j].title
	})
	return titles
}

// sitelink returns the article title of one Wikimedia project.
func (e wikiEntity) sitelink(site string) string {
	return e.Sitelinks[site].Title
}

// description returns the first non-empty description in the given languages.
func (e wikiEntity) description(languages ...string) string {
	for _, language := range languages {
		if value := strings.TrimSpace(e.Descriptions[language].Value); value != "" {
			return value
		}
	}
	return ""
}

// website returns the official website (P856) of the entity.
func (e wikiEntity) website() string {
	for _, claim := range e.Claims["P856"] {
		var value string
		if err := json.Unmarshal(claim.MainSnak.DataValue.Value, &value); err != nil {
			continue
		}
		if normalized := normalizeWebsite(value); normalized != "" {
			return normalized
		}
	}
	return ""
}

// phone returns the first contact phone (P1329) of the entity, as raw as
// Wikidata stores it: the OSM mapping normalizes and validates it.
func (e wikiEntity) phone() string {
	for _, claim := range e.Claims["P1329"] {
		var value string
		if err := json.Unmarshal(claim.MainSnak.DataValue.Value, &value); err != nil {
			continue
		}
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

// wikiTitlePair is one normalization or redirect entry of the query API.
type wikiTitlePair struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// wikiPage is one page of the query API.
type wikiPage struct {
	Title     string `json:"title"`
	Extract   string `json:"extract"`
	PageProps struct {
		WikibaseItem string `json:"wikibase_item"`
	} `json:"pageprops"`
}

// wikiQuery is the query part of the MediaWiki response.
type wikiQuery struct {
	Pages      map[string]wikiPage `json:"pages"`
	Normalized []wikiTitlePair     `json:"normalized"`
	Redirects  []wikiTitlePair     `json:"redirects"`
}

// wikiQueryResponse is the MediaWiki action=query response.
type wikiQueryResponse struct {
	Query wikiQuery `json:"query"`
}

// Enrich fills missing description, website and phone tags of elements from
// their wikipedia and wikidata tags. It mutates the element tags in place and
// returns an error when a MediaWiki request fails.
func (e *WikiEnricher) Enrich(ctx context.Context, elements []overpassElement) error {
	if e == nil || len(elements) == 0 {
		return nil
	}

	defaultLanguage := e.defaultLanguage()
	refs := make([]wikiRef, len(elements))
	ids := make(map[string]struct{})
	titles := make(map[string]map[string]struct{})
	for index, element := range elements {
		ref := wikiReferencesFromTags(element.Tags, defaultLanguage)
		refs[index] = ref
		if ref.id != "" {
			ids[ref.id] = struct{}{}
		}
		if ref.title != "" {
			addWikiTitle(titles, ref.lang, ref.title)
		}
	}
	if len(ids) == 0 && len(titles) == 0 {
		return nil
	}

	entities, err := e.fetchEntities(ctx, ids)
	if err != nil {
		return err
	}
	for _, entity := range entities {
		for _, title := range entity.sitelinkTitles() {
			addWikiTitle(titles, title.lang, title.title)
		}
	}

	extracts, err := e.fetchExtracts(ctx, titles)
	if err != nil {
		return err
	}

	// Wikipedia-only tags carry the Wikidata id in their page props; fetch
	// those entities too so their official website is available.
	if err := e.fetchMissingEntities(ctx, entities, extracts); err != nil {
		return err
	}

	applyWikiFacts(elements, refs, entities, extracts, e.defaultLanguage())
	return nil
}

// fetchMissingEntities loads the Wikidata entities referenced by the page
// props of the fetched extracts.
func (e *WikiEnricher) fetchMissingEntities(
	ctx context.Context,
	entities map[string]wikiEntity,
	extracts map[string]map[string]wikiExtract,
) error {
	missing := make(map[string]struct{})
	for _, byLang := range extracts {
		for _, extract := range byLang {
			if _, ok := entities[extract.wikibase]; extract.wikibase != "" && !ok {
				missing[extract.wikibase] = struct{}{}
			}
		}
	}
	if len(missing) == 0 {
		return nil
	}
	extra, err := e.fetchEntities(ctx, missing)
	if err != nil {
		return err
	}
	maps.Copy(entities, extra)
	return nil
}

// wikiReferencesFromTags parses the wikipedia and wikidata tags of one element.
func wikiReferencesFromTags(tags map[string]string, defaultLanguage string) wikiRef {
	ref := wikiRef{}
	if value := strings.TrimSpace(tags["wikidata"]); value != "" {
		ref.id = value
	}
	if value := strings.TrimSpace(tags["wikipedia"]); value != "" {
		lang, title, found := strings.Cut(value, ":")
		if found && strings.TrimSpace(lang) != "" && strings.TrimSpace(title) != "" {
			ref.lang = strings.ToLower(strings.TrimSpace(lang))
			ref.title = strings.TrimSpace(title)
		} else {
			ref.lang = defaultLanguage
			ref.title = value
		}
	}
	return ref
}

// addWikiTitle records one article title under its language.
func addWikiTitle(titles map[string]map[string]struct{}, lang, title string) {
	if titles[lang] == nil {
		titles[lang] = make(map[string]struct{})
	}
	titles[lang][title] = struct{}{}
}

// applyWikiFacts writes the resolved description, website and phone into the
// tags of every element that does not have them yet.
func applyWikiFacts(
	elements []overpassElement,
	refs []wikiRef,
	entities map[string]wikiEntity,
	extracts map[string]map[string]wikiExtract,
	language string,
) {
	for index := range elements {
		tags := elements[index].Tags
		if tags == nil {
			continue
		}
		ref := refs[index]
		entity := wikiEntityFor(ref, entities[ref.id], extracts, entities)

		if !hasTagInLanguage(tags, "description", language) {
			if description := wikiDescription(ref, entity, extracts, language); description != "" {
				tags["description"] = description
			}
		}
		if websiteFor(tags) == nil {
			if website := entity.website(); website != "" {
				tags["website"] = website
			}
		}
		if tags["phone"] == "" && tags["contact:phone"] == "" {
			if phone := entity.phone(); phone != "" {
				tags["phone"] = phone
			}
		}
	}
}

// wikiEntityFor returns the Wikidata entity of an element: the one referenced
// by its wikidata tag, or else the one of its Wikipedia article.
func wikiEntityFor(
	ref wikiRef,
	entity wikiEntity,
	extracts map[string]map[string]wikiExtract,
	entities map[string]wikiEntity,
) wikiEntity {
	if ref.id != "" || ref.title == "" {
		return entity
	}
	return entities[extracts[ref.lang][ref.title].wikibase]
}

// hasTagInLanguage reports whether tags already carry key or key:<language>.
// "local" only checks the plain key.
func hasTagInLanguage(tags map[string]string, key, language string) bool {
	if tags[key] != "" {
		return true
	}
	if language == "" || language == localLanguage {
		return false
	}
	return tags[key+":"+language] != ""
}

// wikiDescription returns the first available article summary, preferring the
// output language, then the element's own article, then English, then the
// Wikidata description.
func wikiDescription(ref wikiRef, entity wikiEntity, extracts map[string]map[string]wikiExtract, preferredLanguage string) string {
	candidates := make([]wikiTitle, 0, 3)
	seen := make(map[wikiTitle]struct{}, 3)
	add := func(lang, title string) {
		candidate := wikiTitle{lang: lang, title: title}
		if lang == "" || title == "" {
			return
		}
		if _, ok := seen[candidate]; ok {
			return
		}
		seen[candidate] = struct{}{}
		candidates = append(candidates, candidate)
	}
	add(preferredLanguage, entity.sitelink(preferredLanguage+"wiki"))
	add(ref.lang, ref.title)
	add("en", entity.sitelink("enwiki"))

	for _, candidate := range candidates {
		if extract := strings.TrimSpace(extracts[candidate.lang][candidate.title].extract); extract != "" {
			return extract
		}
	}
	return entity.description(preferredLanguage, "en", "ru")
}

// fetchEntities loads Wikidata entities in batches.
func (e *WikiEnricher) fetchEntities(ctx context.Context, ids map[string]struct{}) (map[string]wikiEntity, error) {
	entities := make(map[string]wikiEntity, len(ids))
	if len(ids) == 0 {
		return entities, nil
	}
	languages := wikiLanguages(e.defaultLanguage())
	sitefilter := make([]string, 0, len(languages))
	for _, language := range languages {
		sitefilter = append(sitefilter, language+"wiki")
	}
	for _, batch := range wikiParamBatches(sortedKeys(ids), e.maxBatch(), e.maxParamBytes()) {
		params := url.Values{}
		params.Set("action", "wbgetentities")
		params.Set("ids", strings.Join(batch, "|"))
		params.Set("props", "claims|sitelinks|descriptions")
		params.Set("languages", strings.Join(languages, "|"))
		params.Set("sitefilter", strings.Join(sitefilter, "|"))

		var response struct {
			Entities map[string]wikiEntity `json:"entities"`
		}
		if err := e.getJSON(ctx, e.wikidataURL(), params, &response); err != nil {
			return nil, fmt.Errorf("wikidata: %w", err)
		}
		maps.Copy(entities, response.Entities)
	}
	return entities, nil
}

// fetchExtracts loads article summaries and page props in batches per language.
func (e *WikiEnricher) fetchExtracts(
	ctx context.Context,
	titles map[string]map[string]struct{},
) (map[string]map[string]wikiExtract, error) {
	extracts := make(map[string]map[string]wikiExtract, len(titles))
	for lang, langTitles := range titles {
		extracts[lang] = make(map[string]wikiExtract, len(langTitles))
		for _, batch := range wikiParamBatches(sortedKeys(langTitles), e.maxBatch(), e.maxParamBytes()) {
			params := url.Values{}
			params.Set("action", "query")
			params.Set("prop", "extracts|pageprops")
			params.Set("exintro", "1")
			params.Set("explaintext", "1")
			params.Set("exsentences", "3")
			params.Set("redirects", "1")
			params.Set("titles", strings.Join(batch, "|"))

			var response wikiQueryResponse
			if err := e.getJSON(ctx, e.wikipediaURL(lang), params, &response); err != nil {
				return nil, fmt.Errorf("wikipedia (%s): %w", lang, err)
			}

			pages := make(map[string]wikiPage, len(response.Query.Pages))
			for _, page := range response.Query.Pages {
				pages[page.Title] = page
			}
			normalized := wikiTitleMap(response.Query.Normalized)
			redirects := wikiTitleMap(response.Query.Redirects)
			for _, title := range batch {
				page, ok := pages[resolveWikiTitle(title, normalized, redirects)]
				if !ok {
					continue
				}
				extracts[lang][title] = wikiExtract{
					extract:  strings.TrimSpace(page.Extract),
					wikibase: page.PageProps.WikibaseItem,
				}
			}
		}
	}
	return extracts, nil
}

// wikiTitleMap indexes title pairs by their source title.
func wikiTitleMap(pairs []wikiTitlePair) map[string]string {
	index := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		index[pair.From] = pair.To
	}
	return index
}

// resolveWikiTitle follows the normalization and redirect chain of a title.
func resolveWikiTitle(title string, normalized, redirects map[string]string) string {
	for range len(normalized) + len(redirects) + 1 {
		next, ok := normalized[title]
		if !ok {
			next, ok = redirects[title]
		}
		if !ok {
			return title
		}
		title = next
	}
	return title
}

// getJSON performs one MediaWiki API request and decodes its JSON response.
// Transient failures - rate limits, server errors and network errors - are
// retried with a doubling backoff that honors Retry-After.
func (e *WikiEnricher) getJSON(ctx context.Context, endpoint string, params url.Values, target any) error {
	params.Set("format", "json")
	attempts := e.maxAttempts()
	backoff := e.baseBackoff()
	for attempt := 1; ; attempt++ {
		retryAfter, err := e.getJSONOnce(ctx, endpoint, params, target)
		if err == nil {
			return nil
		}
		if attempt >= attempts || !retryableWikiError(err) || ctx.Err() != nil {
			return err
		}
		delay := backoff
		if retryAfter > 0 {
			delay = retryAfter
		}
		if sleepErr := e.sleepBetween(ctx, delay); sleepErr != nil {
			return sleepErr
		}
		backoff = min(backoff*2, e.maxBackoff())
	}
}

// getJSONOnce performs one MediaWiki API request. It returns the Retry-After
// delay of a rejected request, if any, together with the error.
func (e *WikiEnricher) getJSONOnce(ctx context.Context, endpoint string, params url.Values, target any) (time.Duration, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return 0, err
	}
	request.Header.Set("User-Agent", e.userAgent())

	response, err := e.httpClient().Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close() //nolint:errcheck // the body is drained below; a close error is not actionable

	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096)) //nolint:errcheck // best-effort drain for connection reuse
		return parseRetryAfter(response.Header.Get("Retry-After")), &wikiStatusError{
			host:   request.URL.Host,
			status: response.StatusCode,
		}
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, e.maxResponseBytes())).Decode(target); err != nil {
		return 0, fmt.Errorf("%s: decode response: %w", request.URL.Host, err)
	}
	return 0, nil
}

// wikiStatusError is a non-200 MediaWiki response.
type wikiStatusError struct {
	host   string
	status int
}

func (e *wikiStatusError) Error() string {
	return fmt.Sprintf("%s: unexpected status %d", e.host, e.status)
}

// retryable reports whether the status is transient.
func (e *wikiStatusError) retryable() bool {
	return e.status == http.StatusTooManyRequests ||
		e.status == http.StatusRequestTimeout ||
		e.status >= 500
}

// retryableWikiError reports whether err is worth another attempt: a transient
// status or a network error that the context did not cause.
func retryableWikiError(err error) bool {
	if statusErr, ok := errors.AsType[*wikiStatusError](err); ok {
		return statusErr.retryable()
	}
	_, ok := errors.AsType[*url.Error](err)
	return ok
}

// sleepBetween waits delay between retries.
func (e *WikiEnricher) sleepBetween(ctx context.Context, delay time.Duration) error {
	if e.sleep != nil {
		return e.sleep(ctx, delay)
	}
	return sleepContext(ctx, delay)
}

// maxAttempts returns the configured attempt count or the default.
func (e *WikiEnricher) maxAttempts() int {
	if e.MaxAttempts > 0 {
		return e.MaxAttempts
	}
	return defaultWikiAttempts
}

// baseBackoff returns the configured first retry delay or the default.
func (e *WikiEnricher) baseBackoff() time.Duration {
	if e.BaseBackoff > 0 {
		return e.BaseBackoff
	}
	return defaultWikiBackoff
}

// maxBackoff returns the configured retry cap or the default.
func (e *WikiEnricher) maxBackoff() time.Duration {
	if e.MaxBackoff > 0 {
		return e.MaxBackoff
	}
	return defaultWikiMaxBackoff
}

// httpClient returns the configured client or a bounded default one.
func (e *WikiEnricher) httpClient() *http.Client {
	if e.HTTPClient != nil {
		return e.HTTPClient
	}
	return &http.Client{Timeout: wikiRequestTimeout}
}

// wikipediaURL returns the MediaWiki API endpoint of one language.
func (e *WikiEnricher) wikipediaURL(lang string) string {
	if e.WikipediaAPI != nil {
		return e.WikipediaAPI(lang)
	}
	return fmt.Sprintf("https://%s.wikipedia.org/w/api.php", lang)
}

// wikidataURL returns the Wikidata API endpoint.
func (e *WikiEnricher) wikidataURL() string {
	if e.WikidataAPI != "" {
		return e.WikidataAPI
	}
	return defaultWikidataAPI
}

// defaultLanguage returns the language of unprefixed wikipedia tags. The
// "local" pseudo-language has no Wikipedia of its own and uses English.
func (e *WikiEnricher) defaultLanguage() string {
	language := strings.ToLower(strings.TrimSpace(e.DefaultLanguage))
	switch language {
	case "":
		return defaultWikiLanguage
	case localLanguage:
		return "en"
	default:
		return language
	}
}

// wikiLanguages returns the languages requested from Wikidata: the preferred
// one first, then Russian and English as fallbacks, without duplicates.
func wikiLanguages(preferred string) []string {
	languages := make([]string, 0, 3)
	for _, language := range []string{preferred, "ru", "en"} {
		if language == "" || slices.Contains(languages, language) {
			continue
		}
		languages = append(languages, language)
	}
	return languages
}

// userAgent returns the User-Agent sent to the Wikimedia APIs.
func (e *WikiEnricher) userAgent() string {
	if e.UserAgent != "" {
		return e.UserAgent
	}
	return defaultWikiUserAgent
}

// maxBatch returns the maximum number of titles or ids per request.
func (e *WikiEnricher) maxBatch() int {
	if e.MaxBatch > 0 {
		return e.MaxBatch
	}
	return defaultWikiBatch
}

// maxParamBytes returns the encoded titles or ids length limit.
func (e *WikiEnricher) maxParamBytes() int {
	if e.MaxParamBytes > 0 {
		return e.MaxParamBytes
	}
	return defaultWikiParamBytes
}

// maxResponseBytes returns the response size limit.
func (e *WikiEnricher) maxResponseBytes() int64 {
	if e.MaxResponseBytes > 0 {
		return e.MaxResponseBytes
	}
	return defaultWikiResponseBytes
}

// sortedKeys returns the sorted keys of a set.
func sortedKeys[T any](set map[string]T) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// wikiParamBatches splits values into batches that respect both an item limit
// and the encoded length of the joined parameter: percent-encoded non-ASCII
// titles can exceed the URL limit of the API long before the item limit is
// reached.
func wikiParamBatches(values []string, maxItems, maxBytes int) [][]string {
	batches := make([][]string, 0, (len(values)+maxItems-1)/maxItems)
	current := make([]string, 0, maxItems)
	length := 0
	for _, value := range values {
		encoded := len(url.QueryEscape(value))
		if len(current) > 0 && (len(current) >= maxItems || length+1+encoded > maxBytes) {
			batches = append(batches, current)
			current = make([]string, 0, maxItems)
			length = 0
		}
		if len(current) > 0 {
			length++ // the "|" separator
		}
		current = append(current, value)
		length += encoded
	}
	if len(current) > 0 {
		batches = append(batches, current)
	}
	return batches
}
