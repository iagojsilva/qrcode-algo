package core

import (
	"image"
	"strings"
)

type Bit int

func toBit(str rune) Bit {
	return Bit(int(str - '0'))
}

func toBits(sb strings.Builder) []Bit {
	bits := []Bit{}
	for _, char := range sb.String() {
		bits = append(bits, toBit(char))
	}
	return bits
}

type Coord struct {
	point  image.Point
	bit    Bit
	masked bool
}

func NewCoord(point image.Point, bit Bit, masked bool) Coord {
	return Coord{
		point,
		bit,
		masked,
	}
}

type PatternType int

const (
	Finder PatternType = iota + 1
	ModuleSeparator
	Timing
	DarkModule
	ReservedArea
)

type Pattern struct {
	Type   PatternType
	Coords []Coord
}

func NewPattern(patternType PatternType, coords []Coord) Pattern {
	return Pattern{
		Type:   patternType,
		Coords: coords,
	}
}
