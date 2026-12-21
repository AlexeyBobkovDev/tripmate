package places_osm_provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// wikiTestAPI is a fake Wikipedia/Wikidata API server.
//
//nolint:govet // a fake server reads better grouped by purpose than by alignment
type wikiTestAPI struct {
	entities map[string]wikiEntity
	// pages are the articles per language and title.
	pages map[string]map[string]wikiPage
	// normalized and redirects are the title pairs per language.
	normalized map[string][]wikiTitlePair
	redirects  map[string][]wikiTitlePair
	// fail makes the given path suffix answer with HTTP 500.
	fail              string
	wikidataRequests  int
	wikipediaRequests int
	server            *httptest.Server
}

// newWikiTestAPI starts the fake server and closes it with the test.
func newWikiTestAPI(t *testing.T) *wikiTestAPI {
	t.Helper()
	api := &wikiTestAPI{
		entities:   make(map[string]wikiEntity),
		pages:      make(map[string]map[string]wikiPage),
		normalized: make(map[string][]wikiTitlePair),
		redirects:  make(map[string][]wikiTitlePair),
	}
	api.server = httptest.NewServer(http.HandlerFunc(api.handle))
	t.Cleanup(api.server.Close)
	return api
}

// enricher returns a WikiEnricher pointed at the fake server. The backoff is
// tiny so retried failures do not slow the suite down.
func (a *wikiTestAPI) enricher() *WikiEnricher {
	return &WikiEnricher{
		HTTPClient: a.server.Client(),
		WikipediaAPI: func(lang string) string {
			return a.server.URL + "/" + lang + "/w/api.php"
		},
		WikidataAPI: a.server.URL + "/wikidata",
		BaseBackoff: time.Millisecond,
	}
}

// setPage registers one article.
func (a *wikiTestAPI) setPage(lang, title, extract, wikibase string) {
	if a.pages[lang] == nil {
		a.pages[lang] = make(map[string]wikiPage)
	}
	page := wikiPage{Title: title, Extract: extract}
	page.PageProps.WikibaseItem = wikibase
	a.pages[lang][title] = page
}

// handle serves the fake API requests.
func (a *wikiTestAPI) handle(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if strings.HasSuffix(r.URL.Path, "/wikidata") {
		a.wikidataRequests++
		if a.fail == "wikidata" {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		entities := make(map[string]wikiEntity)
		for id := range strings.SplitSeq(query.Get("ids"), "|") {
			if entity, ok := a.entities[id]; ok {
				entities[id] = entity
			}
		}
		writeJSON(w, map[string]any{"entities": entities})
		return
	}

	a.wikipediaRequests++
	lang, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if a.fail == "wikipedia" {
		http.Error(w, "boom", http.StatusInternalServerError)
		return
	}
	pages := make(map[string]wikiPage)
	normalized := wikiTitleMap(a.normalized[lang])
	redirects := wikiTitleMap(a.redirects[lang])
	for index, title := range strings.Split(query.Get("titles"), "|") {
		page, ok := a.pages[lang][resolveWikiTitle(title, normalized, redirects)]
		if !ok {
			continue
		}
		pages[strconv.Itoa(index+1)] = page
	}
	writeJSON(w, wikiQueryResponse{Query: wikiQuery{
		Normalized: a.normalized[lang],
		Redirects:  a.redirects[lang],
		Pages:      pages,
	}})
}

// writeJSON writes one JSON response.
func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// wikiElement builds an element with the given tags.
func wikiElement(tags map[string]string) overpassElement {
	return overpassElement{Tags: tags}
}

// wikiEntityFixture builds an entity with an official website and sitelinks.
func wikiEntityFixture(id, ruTitle, website string) wikiEntity {
	entity := wikiEntity{
		ID:           id,
		Descriptions: map[string]wikiValue{"ru": {Language: "ru", Value: "описание из Wikidata"}},
		Sitelinks:    map[string]wikiSitelink{},
		Claims:       map[string][]wikiClaim{},
	}
	if ruTitle != "" {
		entity.Sitelinks["ruwiki"] = wikiSitelink{Site: "ruwiki", Title: ruTitle}
	}
	if website != "" {
		claim := wikiClaim{}
		claim.MainSnak.DataValue.Value = json.RawMessage(`"` + website + `"`)
		entity.Claims["P856"] = []wikiClaim{claim}
	}
	return entity
}

func TestWikiEnricher_FillsMissingDescriptionAndWebsite(t *testing.T) {
	api := newWikiTestAPI(t)
	api.entities["Q100"] = wikiEntityFixture("Q100", "Тестовый музей", "https://museum.example")
	api.setPage("ru", "Тестовый музей", "Тестовый музей - музей в Нижнем Новгороде.", "Q100")
	api.setPage("en", "Test Museum", "The Test Museum is a museum.", "Q100")

	elements := []overpassElement{
		wikiElement(map[string]string{"name": "A", "wikidata": "Q100"}),
		wikiElement(map[string]string{"name": "B", "wikipedia": "ru:Тестовый музей"}),
		wikiElement(map[string]string{
			"name":        "C",
			"description": "existing",
			"website":     "https://existing.example",
			"wikidata":    "Q100",
		}),
	}

	if err := api.enricher().Enrich(context.Background(), elements); err != nil {
		t.Fatalf("Enrich: %v", err)
	}

	if got := elements[0].Tags["description"]; got != "Тестовый музей - музей в Нижнем Новгороде." {
		t.Errorf("wikidata description = %q", got)
	}
	if got := elements[0].Tags["website"]; got != "https://museum.example" {
		t.Errorf("wikidata website = %q", got)
	}
	if got := elements[1].Tags["description"]; got != "Тестовый музей - музей в Нижнем Новгороде." {
		t.Errorf("wikipedia description = %q", got)
	}
	if got := elements[1].Tags["website"]; got != "https://museum.example" {
		t.Errorf("page props website = %q", got)
	}
	if got := elements[2].Tags["description"]; got != "existing" {
		t.Errorf("existing description was replaced: %q", got)
	}
	if got := elements[2].Tags["website"]; got != "https://existing.example" {
		t.Errorf("existing website was replaced: %q", got)
	}
}

func TestWikiEnricher_ResolvesRedirectsAndNormalization(t *testing.T) {
	api := newWikiTestAPI(t)
	api.setPage("ru", "Тестовый музей", "Краткое описание.", "")
	api.normalized["ru"] = []wikiTitlePair{{From: "старое имя", To: "Старое имя"}}
	api.redirects["ru"] = []wikiTitlePair{{From: "Старое имя", To: "Тестовый музей"}}

	elements := []overpassElement{
		wikiElement(map[string]string{"name": "A", "wikipedia": "ru:старое имя"}),
	}
	if err := api.enricher().Enrich(context.Background(), elements); err != nil {
		t.Fatalf("Enrich: %v", err)
	}
	if got := elements[0].Tags["description"]; got != "Краткое описание." {
		t.Errorf("description = %q", got)
	}
}

func TestWikiEnricher_BatchesRequests(t *testing.T) {
	api := newWikiTestAPI(t)
	api.entities["Q1"] = wikiEntityFixture("Q1", "", "")
	api.entities["Q2"] = wikiEntityFixture("Q2", "", "")
	enricher := api.enricher()
	enricher.MaxBatch = 1

	elements := []overpassElement{
		wikiElement(map[string]string{"name": "A", "wikidata": "Q1"}),
		wikiElement(map[string]string{"name": "B", "wikidata": "Q2"}),
	}
	if err := enricher.Enrich(context.Background(), elements); err != nil {
		t.Fatalf("Enrich: %v", err)
	}
	if api.wikidataRequests != 2 {
		t.Errorf("wikidata requests = %d, want 2", api.wikidataRequests)
	}
}

func TestWikiEnricher_IgnoresElementsWithoutWikiTags(t *testing.T) {
	api := newWikiTestAPI(t)
	elements := []overpassElement{wikiElement(map[string]string{"name": "A", "tourism": "museum"})}
	if err := api.enricher().Enrich(context.Background(), elements); err != nil {
		t.Fatalf("Enrich: %v", err)
	}
	if api.wikidataRequests != 0 || api.wikipediaRequests != 0 {
		t.Errorf("unexpected requests: wikidata=%d wikipedia=%d", api.wikidataRequests, api.wikipediaRequests)
	}
}

func TestWikiEnricher_ReturnsAPIFailures(t *testing.T) {
	tests := []struct {
		name       string
		fail       string
		wantErrSub string
	}{
		{name: "wikidata", fail: "wikidata", wantErrSub: "wikidata"},
		{name: "wikipedia", fail: "wikipedia", wantErrSub: "wikipedia (ru)"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newWikiTestAPI(t)
			api.fail = test.fail
			elements := []overpassElement{
				wikiElement(map[string]string{"name": "A", "wikidata": "Q1", "wikipedia": "ru:Статья"}),
			}
			err := api.enricher().Enrich(context.Background(), elements)
			if err == nil || !strings.Contains(err.Error(), test.wantErrSub) {
				t.Fatalf("Enrich error = %v, want substring %q", err, test.wantErrSub)
			}
		})
	}
}

func TestWikiEnricher_FeedsTheElementMapping(t *testing.T) {
	api := newWikiTestAPI(t)
	api.entities["Q100"] = wikiEntityFixture("Q100", "Тестовый музей", "https://museum.example")
	api.setPage("ru", "Тестовый музей", "Тестовый музей - музей в Нижнем Новгороде.", "Q100")

	element := overpassElement{
		Lat: 56.3, Lon: 44.0,
		Tags: map[string]string{
			"name":     "Тестовый музей",
			"tourism":  "museum",
			"wikidata": "Q100",
		},
	}
	if err := api.enricher().Enrich(context.Background(), []overpassElement{element}); err != nil {
		t.Fatalf("Enrich: %v", err)
	}
	place, ok := MapElement(element, "Нижний Новгород", time.Now())
	if !ok {
		t.Fatal("MapElement rejected the enriched element")
	}
	if place.Description != "Тестовый музей - музей в Нижнем Новгороде." {
		t.Errorf("description = %q", place.Description)
	}
	if place.WebsiteURL == nil || *place.WebsiteURL != "https://museum.example" {
		t.Errorf("website = %v", place.WebsiteURL)
	}
}
