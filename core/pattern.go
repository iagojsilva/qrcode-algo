package core

import (
	"image"
	"image/color"
)

type PatternType int

const (
	Finder PatternType = iota + 1
	ModuleSeparator
	Timing
	DarkModule
	ReservedArea
)

func NewCoord(point image.Point, color color.Color) Coord {
	return Coord{
		point,
		color,
	}
}

type Coord struct {
	point image.Point 
	color color.Color
}

type Pattern struct {
   Type    PatternType
   Coords  []Coord
}

func NewPattern(patternType PatternType, coords []Coord) Pattern {
	return Pattern{
		Type: patternType,
		Coords: coords,
	}
}
