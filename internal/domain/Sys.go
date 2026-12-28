package domain

// Sys contains system metadata including country code and sunrise and sunset times.
type Sys struct {
	Type    int     `json:"type"`    // API system type identifier.
	ID      int     `json:"id"`      // API system identifier.
	Message float64 `json:"message"` // API system message value.
	Country string  `json:"country"` // Two-letter country code.
	Sunrise int     `json:"sunrise"` // Sunrise time as Unix seconds in UTC.
	Sunset  int     `json:"sunset"`  // Sunset time as Unix seconds in UTC.
}
