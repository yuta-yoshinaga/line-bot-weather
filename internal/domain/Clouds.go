// Package domain defines the weather data structures shared by the application.
package domain

// Clouds reports cloud cover as a percentage.
type Clouds struct {
	All int `json:"all"` // Cloud cover as a percentage from 0 to 100.
}
