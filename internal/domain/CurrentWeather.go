package domain

// CurrentWeather contains current weather conditions and metadata returned by the weather API.
// See https://openweathermap.org/current for the fields.
type CurrentWeather struct {
	Coord      Coord     `json:"coord"`      // Location coordinates in degrees.
	Weather    []Weather `json:"weather"`    // Current weather conditions.
	Base       string    `json:"base"`       // API source metadata.
	Main       Main      `json:"main"`       // Temperature, pressure, and humidity measurements.
	Visibility int       `json:"visibility"` // Visibility in meters.
	Wind       Wind      `json:"wind"`       // Wind speed and direction.
	Clouds     Clouds    `json:"clouds"`     // Cloud cover percentage.
	Rain       Rain      `json:"rain"`       // Recent rain volume in millimeters.
	Snow       Rain      `json:"snow"`       // Recent snow volume in millimeters.
	Dt         int       `json:"dt"`         // Observation time as Unix seconds in UTC.
	Sys        Sys       `json:"sys"`        // Country and sunrise or sunset metadata.
	Timezone   int       `json:"timezone"`   // Location's UTC offset in seconds.
	ID         int       `json:"id"`         // Weather API location identifier.
	Name       string    `json:"name"`       // Weather API location name.
	Cod        int       `json:"cod"`        // API response status code.
}
