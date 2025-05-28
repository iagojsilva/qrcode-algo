package core

type PatternType int

const (
	Finder PatternType = iota + 1
	ModuleSeparator
	Timing
	DarkModule
	ReservedArea
)

type PatternCoords struct {
	x,y int
}

type Pattern struct {
   Type    PatternType
   Coords  PatternCoords 
}

func NewPattern(patternType PatternType, x, y int) Pattern {
	return Pattern{
		Type: patternType,
		Coords: PatternCoords{x,y},
	}
}
