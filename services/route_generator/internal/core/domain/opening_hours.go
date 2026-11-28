package domain

type OpeningHours struct {
	OpensAt  int
	ClosesAt int
}

func NewOpeningHours(
	opensAt int,
	closesAt int,
) OpeningHours {
	return OpeningHours{}
}
