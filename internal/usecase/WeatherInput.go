// Package usecase coordinates weather retrieval and prepares data for presentation.
package usecase

// WeatherInput specifies a place and the weather or forecast data to retrieve.
type WeatherInput struct {
	Name      string // Place name used in the reply; an empty name falls back to the API location.
	Lat       string // Latitude sent to the weather API.
	Lon       string // Longitude sent to the weather API.
	Day       int    // Forecast days ahead, from 1 through 4; other values request current weather.
	Umbrella  bool   // Whether to include umbrella advice; ignored when Week is set.
	LocalDate bool   // Whether forecast days use the location's local date instead of JST.
	Week      bool   // Whether to request a five-day forecast; Day is then ignored.
}
