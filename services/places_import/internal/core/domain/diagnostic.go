package domain

// Diagnostic is one counted import anomaly: an upstream value or a drop reason
// together with the number of records it affected. Importers report them so
// data that could not be mapped is never discarded silently.
type Diagnostic struct {
	// Reason describes the anomaly, such as "no matching category" or
	// "unknown tourism=theme_park".
	Reason string
	// Count is how many records carried the anomaly in one run.
	Count int
}
