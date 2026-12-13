package domain

// TravelMode is how a traveler moves between two stops.
type TravelMode string

const (
	TravelModeWalking TravelMode = "walking"
	TravelModeCycling TravelMode = "cycling"
	TravelModeDriving TravelMode = "driving"
	TravelModeTransit TravelMode = "transit"
)
