package domain

// RouteStatus is the lifecycle state of a route.
type RouteStatus string

const (
	// RouteStatusGenerated marks a route produced by the generator.
	RouteStatusGenerated = "generated"
	// RouteStatusEdited marks a route modified after generation.
	RouteStatusEdited = "edited"
)
