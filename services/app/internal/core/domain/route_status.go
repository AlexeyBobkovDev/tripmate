package domain

// RouteStatus is the lifecycle state of a route.
type RouteStatus string

const (
	RouteStatusGenerated = "generated"
	RouteStatusEdited    = "edited"
)
