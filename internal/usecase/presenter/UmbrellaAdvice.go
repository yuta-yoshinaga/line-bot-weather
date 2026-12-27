package presenter

// UmbrellaAdvice は傘の案内種別を表す。
type UmbrellaAdvice int

const (
	// UmbrellaNone は傘の案内が設定されていない状態。
	UmbrellaNone UmbrellaAdvice = iota
	// UmbrellaNotNeeded は傘が不要な状態。
	UmbrellaNotNeeded
	// UmbrellaFolding は折りたたみ傘があると安心な状態。
	UmbrellaFolding
	// UmbrellaNeeded は傘が必要な状態。
	UmbrellaNeeded
	// UmbrellaUnknown は傘の要否を判断できない状態。
	UmbrellaUnknown
)
