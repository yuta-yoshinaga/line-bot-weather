package domain

// Forecast contains a location and its available three-hour forecast entries.
type Forecast struct {
	City City            `json:"city"` // Forecast location metadata.
	List []ForecastEntry `json:"list"` // Forecast entries, normally spaced three hours apart.
}

// City contains the forecast location name and its UTC offset in seconds when available.
type City struct {
	Name     string `json:"name"`     // Forecast location name.
	Timezone *int   `json:"timezone"` // UTC offset in seconds, or nil when not supplied.
}

// ForecastEntry contains weather conditions for one forecast time.
type ForecastEntry struct {
	Dt      int64        `json:"dt"`      // Forecast time as Unix seconds in UTC.
	Main    ForecastMain `json:"main"`    // Forecast temperature measurements.
	Pop     float64      `json:"pop"`     // Precipitation probability from 0 to 1.
	Weather []Weather    `json:"weather"` // Conditions expected at this forecast time.
}

// ForecastMain contains the forecast temperature in Celsius.
type ForecastMain struct {
	Temp float64 `json:"temp"` // Forecast temperature in Celsius.
}
