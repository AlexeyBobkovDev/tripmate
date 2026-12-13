package domain

// OpeningHours describes one day's opening interval. OpensAt and ClosesAt are
// optional opening and closing times; IsClosed reports a full-day closure.
type OpeningHours struct {
	OpensAt  *int
	ClosesAt *int
	IsClosed bool
}
