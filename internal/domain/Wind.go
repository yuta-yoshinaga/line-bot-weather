package domain

// Wind contains wind speed in meters per second and direction in degrees.
type Wind struct {
	Speed     float64 `json:"speed"`      // Wind speed in meters per second.
	Deg       int     `json:"deg"`        // Wind direction in meteorological degrees.
	GrndLevel int     `json:"grnd_level"` // Atmospheric pressure at ground level in hectopascals.
}
