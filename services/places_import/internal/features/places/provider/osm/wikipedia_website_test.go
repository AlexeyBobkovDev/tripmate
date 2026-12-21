package places_osm_provider

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWikiEntity_WebsiteParsesRealWikidataJSON decodes the payload shape the
// real wbgetentities API returns: a P856 datavalue is
// {"value": "https://...", "type": "string"}.
func TestWikiEntity_WebsiteParsesRealWikidataJSON(t *testing.T) {
	t.Parallel()

	const payload = `{
		"id": "Q100",
		"claims": {
			"P856": [{
				"mainsnak": {
					"snaktype": "value",
					"property": "P856",
					"datavalue": {"value": "https://museum.example", "type": "string"}
				},
				"type": "statement",
				"rank": "normal"
			}]
		}
	}`

	var entity wikiEntity
	require.NoError(t, json.Unmarshal([]byte(payload), &entity))

	assert.Equal(t, "https://museum.example", entity.website())
}
