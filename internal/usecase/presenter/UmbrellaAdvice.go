// Package presenter defines weather output data and presentation interfaces.
package presenter

// UmbrellaAdvice identifies the umbrella guidance to include in a weather reply.
type UmbrellaAdvice int

const (
	// UmbrellaNone indicates that no umbrella guidance was requested.
	UmbrellaNone UmbrellaAdvice = iota
	// UmbrellaNotNeeded indicates that an umbrella is not needed.
	UmbrellaNotNeeded
	// UmbrellaFolding recommends carrying a folding umbrella.
	UmbrellaFolding
	// UmbrellaNeeded indicates that an umbrella is needed.
	UmbrellaNeeded
	// UmbrellaUnknown indicates that available weather data cannot determine whether an umbrella is needed.
	UmbrellaUnknown
)
