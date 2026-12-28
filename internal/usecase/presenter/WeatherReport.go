package presenter

// WeatherReport contains the reply text and optional structured card data.
type WeatherReport struct {
	Text string       // Plain-text reply suitable for sending when card data is unavailable.
	Card *WeatherCard // Structured weather-card data, or nil when no card can be built.
}

// WeatherCard contains the title, conditions, advice, and forecast details shown on a weather card.
type WeatherCard struct {
	Title         string         // Card heading.
	Place         string         // Location name displayed on the card.
	Answer        string         // Umbrella advice text; empty when it was not requested.
	Umbrella      UmbrellaAdvice // Umbrella advice behind Answer.
	Kind          WeatherKind    // Weather category used to choose the card appearance.
	Condition     string         // Localized condition description.
	Temp          string         // Formatted current temperature; empty for forecasts.
	Details       []CardItem     // Current-weather detail labels and values.
	Forecast      []CardItem     // Forecast detail labels and values for a single day.
	ForecastTitle string         // Heading for the forecast details.
	Hours         []HourForecast // Three-hour forecast entries.
	Note          string         // Precipitation start-time note.
	Days          []DayForecast  // Daily entries for a multi-day forecast card.
}

// HourForecast contains the formatted conditions for one forecast time.
type HourForecast struct {
	Time string      // Local time of the forecast.
	Kind WeatherKind // Weather category used to choose the icon.
	Temp string      // Formatted temperature in Celsius.
	Pop  string      // Formatted precipitation probability.
}

// DayForecast contains the formatted conditions and precipitation chance for one forecast day.
type DayForecast struct {
	Date string      // Text that names the day, such as a date or 今日これから.
	Kind WeatherKind // Weather category used to choose the day's icon.
	High string      // Formatted daily high temperature in Celsius.
	Low  string      // Formatted daily low temperature in Celsius.
	Pop  string      // Formatted precipitation probability as a percentage.
}

// CardItem pairs a display label with its formatted value.
type CardItem struct{ Label, Value string }

// WeatherKind identifies the weather category used to select a card icon.
type WeatherKind int

const (
	// Unknown represents a condition that does not match a supported category.
	Unknown WeatherKind = iota
	// Thunder represents a thunderstorm.
	Thunder
	// Rain represents rain.
	Rain
	// Snow represents snow.
	Snow
	// Fog represents fog or mist.
	Fog
	// Sunny represents sunny daytime conditions.
	Sunny
	// ClearNight represents clear nighttime conditions.
	ClearNight
	// PartlyCloudy represents partly cloudy conditions.
	PartlyCloudy
	// Cloudy represents cloudy conditions.
	Cloudy
)
