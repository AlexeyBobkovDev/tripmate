package domain

// Interest is a traveler preference used to match candidate places.
type Interest string

const (
	InterestHistory      Interest = "history"
	InterestNature       Interest = "nature"
	InterestFood         Interest = "food"
	InterestArchitecture Interest = "architecture"
)

// AllowedInterests is the set of interests accepted by validation.
var AllowedInterests = map[Interest]struct{}{
	InterestHistory:      {},
	InterestNature:       {},
	InterestFood:         {},
	InterestArchitecture: {},
}
