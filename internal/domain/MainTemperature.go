package domain

// Main contains temperature, pressure, and humidity measurements; temperatures are in Celsius.
type Main struct {
	Temp      float64 `json:"temp"`       // Temperature in Celsius.
	FeelsLike float64 `json:"feels_like"` // Perceived temperature in Celsius.
	Pressure  int     `json:"pressure"`   // Atmospheric pressure in hectopascals.
	Humidity  int     `json:"humidity"`   // Relative humidity as a percentage.
	TempMin   float64 `json:"temp_min"`   // Minimum observed temperature in Celsius.
	TempMax   float64 `json:"temp_max"`   // Maximum observed temperature in Celsius.
	SeaLevel  int     `json:"sea_level"`  // Atmospheric pressure at sea level in hectopascals.
	GrndLevel int     `json:"grnd_level"` // Atmospheric pressure at ground level in hectopascals.
}
