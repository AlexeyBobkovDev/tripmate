package domain

// OpeningHoursStatus describes how much is known about a place's opening
// hours.
type OpeningHoursStatus string

const (
	OpeningHoursStatusKnown        OpeningHoursStatus = "known"
	OpeningHoursStatusUnrestricted OpeningHoursStatus = "unrestricted"
	OpeningHoursStatusUnknown      OpeningHoursStatus = "unknown"
)
