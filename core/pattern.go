package core

import (
	"fmt"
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

func Clear0Left(bits []Bit) []Bit {
	newBits := []Bit{}
	foundBit := false
	for _, bit := range bits {
		if bit == Bit(0) && !foundBit {
			continue
		}
		foundBit = true
		newBits = append(newBits, bit)
	}
	return newBits
}

func Pad0Right(bits []Bit, size int) []Bit {
	newBits := []Bit{}
	if l := len(bits); l < size {
		for index := range l {
			newBits = append(newBits, bits[index])
		}
		left := size - l
		for range left {
			newBits = append(newBits, Bit(0))
		}
		return newBits
	}
	return bits
}

func Pad0Left(bits []Bit, size int) []Bit {
	newBits := []Bit{}
	if l := len(bits); l < size {
		left := size - l
		for range left {
			newBits = append(newBits, Bit(0))
		}
		for index := range l {
			newBits = append(newBits, bits[index])
		}
		return newBits
	}
	return bits
}

func XorBit(bitsA, bitsB []Bit) []Bit {
	la := len(bitsA)
	lb := len(bitsB)
	if la != lb {
		err := fmt.Sprintf("cannot xor different lengths: bitsA: %d, bitsB: %d", la, lb)
		panic(err)
	}

	result := []Bit{}
	for index := range bitsA {
		bit := bitsA[index] ^ bitsB[index]
		result = append(result, Bit(bit))
	}
	return result
}

type CoordV2 struct {
	point   image.Point
	bit     Bit
	masked  bool
	pattern PatternType
}

func NewCoordV2(point image.Point, bit Bit, masked bool, pattern PatternType) CoordV2 {
	return CoordV2{
		point,
		bit,
		masked,
		pattern,
	}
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
	NotAPattern PatternType = iota
	Finder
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
