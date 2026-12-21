package domain

// City is the area a provider fetches places for.
type City struct {
	// Name is the city name used in descriptions, addresses and the database.
	Name string
	// BBox is the Overpass bounding box in south,west,north,east order.
	BBox string
}
