package domain

// Coord contains a location's longitude and latitude in degrees.
type Coord struct {
	Lon float64 `json:"lon"` // Longitude in degrees.
	Lat float64 `json:"lat"` // Latitude in degrees.
}
