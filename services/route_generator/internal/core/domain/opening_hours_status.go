package domain

// OpeningHoursStatus describes how much is known about a place's opening hours.
type OpeningHoursStatus string

const (
	// OpeningHoursStatusKnown means explicit opening hours are available.
	OpeningHoursStatusKnown OpeningHoursStatus = "known"
	// OpeningHoursStatusUnrestricted means no opening-hours restrictions apply.
	OpeningHoursStatusUnrestricted OpeningHoursStatus = "unrestricted"
	// OpeningHoursStatusUnknown means the opening hours are not known.
	OpeningHoursStatusUnknown OpeningHoursStatus = "unknown"
)
