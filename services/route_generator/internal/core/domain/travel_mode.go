package domain

// TravelMode is the means of transport used for a route leg.
type TravelMode string

const (
	TravelModeWalking TravelMode = "walking"
	TravelModeCycling TravelMode = "cycling"
	TravelModeDriving TravelMode = "driving"
	TravelModeTransit TravelMode = "transit"
)
