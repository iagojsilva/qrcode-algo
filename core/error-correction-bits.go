package core

type ErrorCorrectionLevel = string

const (
	ErrorCorrectionLevelL ErrorCorrectionLevel = "L"
	ErrorCorrectionLevelM ErrorCorrectionLevel = "M"
	ErrorCorrectionLevelQ ErrorCorrectionLevel = "Q"
	ErrorCorrectionLevelH ErrorCorrectionLevel = "H"
)

var ErrorCorrection = map[string]int{
	ErrorCorrectionLevelL: 1,
	ErrorCorrectionLevelM: 0,
	ErrorCorrectionLevelQ: 3,
	ErrorCorrectionLevelH: 2,
}
