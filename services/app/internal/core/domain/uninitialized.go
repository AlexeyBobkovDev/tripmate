package domain

const (
	// UninitializedID marks an entity that has not been persisted yet.
	UninitializedID = -1
	// UninitializedVersion marks an entity whose optimistic-lock version is not
	// assigned yet.
	UninitializedVersion = -1
)
