package places_twogis_provider

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMapItem_KeepsAPlaceWithASpaceInTheWebsiteQuery expects an unusable
// contact website to be dropped like an unusable phone, instead of rejecting
// the whole object: the query string is the one URL part Go does not
// percent-encode, so validWebsite returns it verbatim and Place.Validate then
// fails on the raw space.
func TestMapItem_KeepsAPlaceWithASpaceInTheWebsiteQuery(t *testing.T) {
	t.Parallel()

	object := testItem()
	object.ContactGroups = []contactGroup{{Contacts: []contact{
		{Type: "website", URL: "https://museum.example/?q=a b"},
	}}}

	place, ok := MapItem(object, "Нижний Новгород")

	require.True(t, ok, "an invalid optional website must not drop the place")
	require.Nil(t, place.WebsiteURL)
}
