package places_osm_provider

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestWikiEnricher_LiveMediaWiki calls the real MediaWiki APIs. It is skipped
// unless TRIPMATE_LIVE_WIKI=1, so the offline suite never depends on the
// network:
//
//	TRIPMATE_LIVE_WIKI=1 go test -count=1 -run TestWikiEnricher_LiveMediaWiki -v ./internal/features/places/provider/osm/
func TestWikiEnricher_LiveMediaWiki(t *testing.T) {
	if os.Getenv("TRIPMATE_LIVE_WIKI") != "1" {
		t.Skip("TRIPMATE_LIVE_WIKI is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	elements := []overpassElement{
		{Type: "node", ID: 1, Tags: map[string]string{"wikipedia": "ru:Нижегородский кремль"}},
		{Type: "node", ID: 2, Tags: map[string]string{"wikipedia": "en:Nizhny Novgorod Kremlin"}},
	}
	require.NoError(t, NewWikiEnricher().Enrich(ctx, elements))

	require.NotEmpty(t, elements[0].Tags["description"], "the Russian article must yield a description")
	t.Logf("ru description=%q website=%q", elements[0].Tags["description"], elements[0].Tags["website"])
	t.Logf("en description=%q website=%q", elements[1].Tags["description"], elements[1].Tags["website"])
}
