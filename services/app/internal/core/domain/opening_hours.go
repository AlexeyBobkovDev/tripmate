package domain

// OpeningHours is a place's opening and closing times in minutes since
// midnight. OpensAt and ClosesAt are nil when IsClosed is true, which marks a
// place that is closed all day.
type OpeningHours struct {
	OpensAt  *int
	ClosesAt *int
	IsClosed bool
}
