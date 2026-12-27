package presenter

// WeatherPresenterIF formats weather output as reply text and structured report data.
type WeatherPresenterIF interface {
	// GetWeatherText formats output as plain-text reply content.
	GetWeatherText(output *WeatherOutput) string
	// GetWeatherReport formats output as reply text and optional card data.
	GetWeatherReport(output *WeatherOutput) *WeatherReport
}
