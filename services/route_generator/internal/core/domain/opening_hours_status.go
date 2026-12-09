package domain

type OpeningHoursStatus string

const (
	OpeningHoursStatusKnown        OpeningHoursStatus = "known"
	OpeningHoursStatusUnrestricted OpeningHoursStatus = "unrestricted"
	OpeningHoursStatusUnknown      OpeningHoursStatus = "unknown"
)
