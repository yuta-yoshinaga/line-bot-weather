package domain

// Weather describes a weather condition using its API condition code and text.
type Weather struct {
	ID          int    `json:"id"`          // Numeric weather condition code.
	Main        string `json:"main"`        // Broad condition group, such as Rain or Snow.
	Description string `json:"description"` // Localized description of the condition.
	Icon        string `json:"icon"`        // Weather API icon identifier.
}

// IsRainOrSnow reports whether the condition ID represents rain or snow.
func (weather Weather) IsRainOrSnow() bool {
	return weather.ID >= 200 && weather.ID <= 699
}
