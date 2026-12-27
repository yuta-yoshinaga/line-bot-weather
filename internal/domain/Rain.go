package domain

// Rain contains precipitation volumes in millimeters over the preceding hour or three hours.
type Rain struct {
	M1h float64 `json:"1h"` // Precipitation volume in the preceding hour, in millimeters.
	M3h float64 `json:"3h"` // Precipitation volume in the preceding three hours, in millimeters.
}
