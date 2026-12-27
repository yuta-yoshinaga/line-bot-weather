package presenter

// UmbrellaAdvice は傘の案内種別を表す。
type UmbrellaAdvice int

const (
	UmbrellaNone UmbrellaAdvice = iota
	UmbrellaNotNeeded
	UmbrellaFolding
	UmbrellaNeeded
	UmbrellaUnknown
)
