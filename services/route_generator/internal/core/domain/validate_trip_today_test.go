package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A trip date is a calendar date: the app stores and sends it as midnight of
// the selected day. Comparing it as an instant against time.Now() rejects the
// current day for its whole length, so a trip dated today cannot be planned -
// the same defect that was fixed for route day dates in validateRouteDayDate.
func TestValidateTripDates_AcceptTheCurrentDay(t *testing.T) {
	frozen := time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC)
	original := timeNow
	timeNow = func() time.Time { return frozen }
	t.Cleanup(func() { timeNow = original })

	today := time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC)

	require.NoError(t, validateTripStartDate(today), "a trip starting today is not in the past")
	require.NoError(t, validateTripEndDate(today), "a trip ending today is not in the past")
}
