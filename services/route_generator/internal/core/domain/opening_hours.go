package domain

// OpeningHours describes one day's opening interval. OpensAt and ClosesAt are
// minutes from midnight and are nil when unknown; ClosesAt may exceed 1440 for
// an interval that ends after midnight. IsClosed reports a full-day closure.
type OpeningHours struct {
	OpensAt  *int
	ClosesAt *int
	IsClosed bool
}
