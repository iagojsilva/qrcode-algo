package core

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"slices"
	"strings"
)

const whiteBit Bit = 0
const blackBit Bit = 1
const debugBit Bit = 2
const redBit Bit = 3
const greenBit Bit = 4

var blackColor = color.RGBA{0, 0, 0, 255}
var grayColor = color.RGBA{216, 216, 216, 255}
var redColor = color.RGBA{255, 0, 0, 255}
var whiteColor = color.RGBA{255, 255, 255, 255}
var debugColor = color.RGBA{0, 0, 255, 255}
var greenColor = color.RGBA{0, 255, 0, 255}

var bitToColor = map[Bit]color.Color{
	whiteBit: whiteColor,
	blackBit: blackColor,
	debugBit: debugColor,
	redBit:   redColor,
	greenBit: greenColor,
}

func getDarkModule(img draw.Image, sp image.Point) Coord {
	point := image.Pt(sp.X, sp.Y)
	coord := NewCoord(point, 1, false)
	return coord
}

type Direction string

const (
	up       Direction = "up"
	down     Direction = "down"
	sideUp   Direction = "sideUp"
	sideDown Direction = "sideDown"
)

func toggleDirection(direction Direction) Direction {
	if direction == up {
		return down
	}
	return up
}

func isEdge(dx, dy, x, y int, direction Direction) (Direction, bool) {
	isUpwards := direction == up
	hitEdge := (y == 0 && isUpwards == true) || (y == 20 && isUpwards == false)
	if direction == sideUp {
		return down, true
	}
	if direction == sideDown {
		return up, true
	}
	if hitEdge && dx == -1 {
		if isUpwards {
			return sideUp, true
		}
		return sideDown, true
	}
	return direction, false
}

func changeDirection(dx, dy, x, y int, direction Direction) (int, int, int, Direction) {
	if d, ok := isEdge(dx, dy, x, y, direction); ok {
		direction = d
		return -1, 0, x, direction
	}

	ySign := 1

	if direction == down {
		ySign = -1
	}

	if x == 0 {
		return 0, -1 * ySign, x, direction
	}

	if dx == -1 && dy == 0 {
		return 1, -1 * ySign, x, direction
	}
	return -1, 0, x, direction
}

func applyDirection(dx, dy, x, y int) (int, int) {
	x, y = dx+x, dy+y
	if x < 0 {
		x = 0
	}
	if y < 0 {
		x = 0
	}
	return x, y
}

func applyReverseDirection(dx, dy, x, y int) (int, int) {
	return dx - x, dy - y
}

func (q *QRCode) getDataBitsCoords(bits []Bit) []Coord {
	x := q.OriginalSize - 1
	y := q.OriginalSize - 1
	direction := up
	dx, dy := 0, 0
	coords := []Coord{}
	for _, bit := range bits {
		pattern, match := q.PatternOverlap(x, y)
		if match == true {
			dx, dy, x, y, direction = q.findNextAvailablePoint(dx, dy, x, y, direction, pattern)
		}
		coords = append(coords, NewCoord(image.Pt(x, y), bit, false))
		dx, dy, x, direction = changeDirection(dx, dy, x, y, direction)
		x, y = applyDirection(dx, dy, x, y)
	}
	return coords
}

func (q *QRCode) findNextAvailablePoint(dx, dy, x, y int, direction Direction, pattern *Pattern) (int, int, int, int, Direction) {
	for {
		dx, dy, x, direction = changeDirection(dx, dy, x, y, direction)
		x, y = applyDirection(dx, dy, x, y)
		match := isWithin(image.Pt(x, y), pattern.Coords)
		if match == false {
			overlapPattern, overlapMatch := q.PatternOverlap(x, y)
			if overlapMatch == false {
				if pattern.Type == Finder {
					toggleDirection(direction)
				}
				return dx, dy, x, y, direction
			}
			pattern = overlapPattern
		}
	}
}

func (q *QRCode) PatternOverlap(x, y int) (*Pattern, bool) {
	for _, pattern := range q.Patterns {
		match := isWithin(image.Pt(x, y), pattern.Coords)
		if match {
			return &pattern, true
		}
	}
	return nil, false
}

func isWithin(target image.Point, coords []Coord) bool {
	for _, coord := range coords {
		if coord.point == target {
			return true
		}
	}
	return false
}

func getReservedArea(bits []Bit) []Coord {
	coords := []Coord{}
	for i := range 6 {
		// top-left finder pattern
		bitIndex1 := 14 - i
		bit1 := getBit(bitIndex1, bits)
		point1 := image.Pt(8, i)
		coord1 := NewCoord(point1, bit1, false)

		bitIndex2 := i
		bit2 := getBit(bitIndex2, bits)
		point2 := image.Pt(i, 8)
		coord2 := NewCoord(point2, bit2, false)
		coords = append(coords, []Coord{coord1, coord2}...)
	}

	// right after timing patter
	point1 := image.Pt(7, 8)
	coord1 := NewCoord(point1, getBit(6, bits), false)
	coords = append(coords, coord1)

	point2 := image.Pt(8, 8)
	coord2 := NewCoord(point2, getBit(7, bits), false)
	coords = append(coords, coord2)

	point3 := image.Pt(8, 7)
	coord3 := NewCoord(point3, getBit(8, bits), false)
	coords = append(coords, coord3)

	for i := range 8 {
		// top-right finder pattern
		bitIndex := 7 + i
		bit := getBit(bitIndex, bits)
		point := image.Pt(13+i, 8)
		coord := NewCoord(point, bit, false)
		coords = append(coords, coord)
	}
	for i := range 7 {
		// bottom-left finder pattern
		bitIndex := 6 - i
		bit := getBit(bitIndex, bits)
		point := image.Pt(8, 14+i)
		coord := NewCoord(point, bit, false)
		coords = append(coords, coord)
	}
	return coords
}

func getBit(bitIndex int, bits []Bit) Bit {
	if slices.Equal(bits, []Bit{}) {
		return debugBit
	}
	return bits[bitIndex]
}

func getModuleSeparator(img draw.Image, sp image.Point) []Coord {
	coords := []Coord{}
	for i := range 8 {
		// outer black square
		if sp.X == 0 {
			point := image.Pt(sp.X+7, i+sp.Y)
			coord := NewCoord(point, whiteBit, false)
			coords = append(coords, coord)
		} else {
			point := image.Pt(sp.X, i+sp.Y)
			coord := NewCoord(point, whiteBit, false)
			coords = append(coords, coord)
		}

		if sp.Y != 0 {
			point := image.Pt(sp.X+i, sp.Y)
			coord := NewCoord(point, whiteBit, false)
			coords = append(coords, coord)
		} else {
			point := image.Pt(sp.X+i, 7+sp.Y)
			coord := NewCoord(point, whiteBit, false)
			coords = append(coords, coord)
		}
	}
	return coords
}

func getTimingPatterns(img draw.Image, qrcodeSize int) []Coord {
	// 7 size of finder pattern
	// 1 from the separator module
	start := 6 + 1
	qtd := qrcodeSize - ((6 + 1) * 2)
	row := 6

	coords := []Coord{}

	for i := range qtd {
		i++
		bit := func() Bit {
			if i%2 == 0 {
				return whiteBit
			}
			return blackBit
		}()
		point1 := image.Pt(row, start+i)
		coord1 := NewCoord(point1, bit, false)

		point2 := image.Pt(start+i, row)
		coord2 := NewCoord(point2, bit, false)

		coords = append(coords, []Coord{coord1, coord2}...)
	}
	return coords
}

func getFinderPatterns(img draw.Image, sp image.Point) []Coord {
	coords := []Coord{}
	for i := range 7 {
		// outer black square
		point1 := image.Pt(i+sp.X, sp.Y)
		coord1 := NewCoord(point1, blackBit, false)

		point2 := image.Pt(i+sp.X, 6+sp.Y)
		coord2 := NewCoord(point2, blackBit, false)

		point3 := image.Pt(sp.X, i+sp.Y)
		coord3 := NewCoord(point3, blackBit, false)

		point4 := image.Pt(sp.X+6, i+sp.Y)
		coord4 := NewCoord(point4, blackBit, false)

		coords = append(coords, []Coord{coord1, coord2, coord3, coord4}...)
	}

	for i := range 5 {
		// outer black square
		point1 := image.Pt(i+sp.X+1, 1+sp.Y)
		coord1 := NewCoord(point1, whiteBit, false)

		point2 := image.Pt(i+sp.X+1, 5+sp.Y)
		coord2 := NewCoord(point2, whiteBit, false)

		point3 := image.Pt(sp.X+1, i+sp.Y+1)
		coord3 := NewCoord(point3, whiteBit, false)

		point4 := image.Pt(sp.X+5, i+sp.Y+1)
		coord4 := NewCoord(point4, whiteBit, false)

		coords = append(coords, []Coord{coord1, coord2, coord3, coord4}...)
	}

	for i := range 3 {
		// inner black square

		point1 := image.Pt(i+2+sp.X, 2+sp.Y)
		coord1 := NewCoord(point1, blackBit, false)

		point2 := image.Pt(i+2+sp.X, 3+sp.Y)
		coord2 := NewCoord(point2, blackBit, false)

		point3 := image.Pt(i+2+sp.X, 4+sp.Y)
		coord3 := NewCoord(point3, blackBit, false)

		coords = append(coords, []Coord{coord1, coord2, coord3}...)
	}
	return coords
}

type QRCode struct {
	OriginalSize int
	Size         int
	Scale        int
	Patterns     []Pattern
	DataCoords   []Coord

	img draw.Image
}

func NewQRCode(originalSize int) *QRCode {
	// Scale the size if it is to small
	// Optional step
	// TODO: Define scale based on the size of the QR. If it is too small it needs to be scaled up.
	scale := 1
	if originalSize < 105 {
		scale = 5
	}
	size := originalSize * scale
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), &image.Uniform{grayColor}, image.ZP, draw.Src)
	return &QRCode{
		OriginalSize: originalSize,
		Size:         size,
		Scale:        scale,
		img:          img,
	}
}

func (q *QRCode) drawCoords(coords []Coord) {
	for _, coord := range coords {
		color := bitToColor[coord.bit]
		if color == nil {
			panic("no color found for bit")
		}
		q.drawModule(q.img, 5, coord.point, color)
	}
}

func (q *QRCode) AddFinderPattern(x, y int) {
	coords := getFinderPatterns(q.img, image.Pt(x, y))
	q.drawCoords(coords)
	q.Patterns = append(q.Patterns, NewPattern(Finder, coords))
}

func (q *QRCode) AddModuleSeparator(x, y int) {
	coords := getModuleSeparator(q.img, image.Pt(x, y))
	q.drawCoords(coords)
	q.Patterns = append(q.Patterns, NewPattern(ModuleSeparator, coords))
}

func (q *QRCode) AddTimingPattern() {
	coords := getTimingPatterns(q.img, q.OriginalSize)
	q.drawCoords(coords)
	q.Patterns = append(q.Patterns, NewPattern(Timing, coords))
}

func (q *QRCode) AddDarkModule(x, y int) {
	coord := getDarkModule(q.img, image.Pt(x, y))
	coords := []Coord{coord}
	q.drawCoords(coords)
	q.Patterns = append(q.Patterns, NewPattern(DarkModule, coords))
}

func (q *QRCode) AddReservedArea(bits []Bit) {
	coords := getReservedArea(bits)
	q.drawCoords(coords)
	q.Patterns = append(q.Patterns, NewPattern(ReservedArea, coords))
}

func (q *QRCode) AddDataBits(bits []Bit) {
	coords := q.getDataBitsCoords(bits)
	q.DataCoords = coords
}

func (q *QRCode) GetPattern(patternType PatternType) *Pattern {
	for _, pattern := range q.Patterns {
		if pattern.Type == patternType {
			return &pattern
		}
	}
	return nil
}

func DrawQRCode(version int, stringBits strings.Builder) {
	// ((V-1)*4)+21), where V is the QR code version.
	originalSize := ((version - 1) * 4) + 21
	qrCode := NewQRCode(originalSize)

	// (0,0)
	qrCode.AddFinderPattern(0, 0)
	qrCode.AddModuleSeparator(0, 0)

	// // ([(((V-1)*4)+21) - 7], 0)
	qrCode.AddFinderPattern(14, 0)
	qrCode.AddModuleSeparator(13, 0)

	// (0,[(((V-1)*4)+21) - 7])
	qrCode.AddFinderPattern(0, 14)
	qrCode.AddModuleSeparator(0, 13)

	// // TODO: Add the Alignment Pattern for version 2 and higher
	qrCode.AddTimingPattern()

	// (8, [(4 * V) + 9])
	// Version 1
	// (8, [(4 * 1) + 9])
	// (8, 13)
	qrCode.AddDarkModule(8, 13)

	// // TODO: QRCode version 7 are larger
	qrCode.AddReservedArea([]Bit{})

	// // Place data bits
	// // TODO: patterns is not being take into account
	qrCode.AddDataBits(toBits(stringBits))

	maskN := qrCode.Mask()

	fivebits := DecimalToBinary(ErrorCorrection[ErrorCorrectionLevelM], 2)
	fivebits = append(fivebits, DecimalToBinary(maskN, 3)...)

	ten0 := []Bit{
		Bit(0), Bit(0), Bit(0), Bit(0), Bit(0), Bit(0), Bit(0), Bit(0), Bit(0), Bit(0),
	}

	bits := []Bit{}

	for _, bit := range fivebits {
		bits = append(bits, bit)
	}
	bits = append(bits, ten0...)
	bits = Clear0Left(bits)

	generatorPolyOri := []Bit{
		Bit(1), Bit(0), Bit(1), Bit(0), Bit(0), Bit(1), Bit(1), Bit(0), Bit(1), Bit(1), Bit(1),
	}
	generatorPoly := Pad0Right(generatorPolyOri, len(bits))

	fmt.Printf("bits: %v\n", bits)
	fmt.Printf("generatorPoly: %v\n", generatorPoly)
	fmt.Printf("generatorPoly: %d, bits: %d\n", len(generatorPoly), len(bits))
	fmt.Println("Xoring")
	result := XorBit(bits, generatorPoly)

	// We must divide the polynomials until the resulting format string is 10
	// or fewer bits long. Therefore, before each division step, check to make sure
	// that the current format string is 11 bits or longer (11 bits is the length
	// of the generator polynomial).
	// Our current string, 11000000000000, is 14 bits long.
	for len(result) >= 11 {
		fmt.Printf("result: %d\n", len(result))
		generatorPoly = Pad0Right(generatorPolyOri, len(result))
		result = Clear0Left(XorBit(result, generatorPoly))
	}

	if len(result) < 10 {
		result = Pad0Left(result, 10)
	}

	fmt.Printf("xored: %v\n", result)
	formatString := append(fivebits, result...)
	fmt.Printf("formatString: %v\n", formatString)

	binaryString := []Bit{
		Bit(1), Bit(0), Bit(1), Bit(0), Bit(1), Bit(0), Bit(0), Bit(0), Bit(0), Bit(0), Bit(1), Bit(0), Bit(0), Bit(1), Bit(0),
	}
	finalBits := XorBit(formatString, binaryString)

	fmt.Printf("len: %d, finalString: %v\n", len(finalBits), finalBits)

	// reservedArea := qrCode.GetPattern(ReservedArea)
	// fmt.Println(reservedArea)

	// reservedArea = nil
	// fmt.Println(reservedArea)
	// for _, coord := range reservedArea.Coords {
	// 	if y := coord.point.Y; y < 7 {
	// 		coord.bit = finalBits[y]
	// 	}
	// }
	// fmt.Println(reservedArea)

	// // TODO: QRCode version 7 are larger
	qrCode.AddReservedArea(finalBits)

	qrCode.drawCoords(qrCode.DataCoords)

	qrcodeFilename := "qrcode.png"

	file, err := os.Create(qrcodeFilename)
	if err != nil {
		panic(err)
	}

	if err := png.Encode(file, qrCode.img); err != nil {
		panic(err)
	}

	fmt.Println("QRCode image was generated")
}

func flipBit(bit Bit) Bit {
	if bit == 0 {
		return Bit(1)
	}
	return Bit(0)
}

type maskFunction = func(x int, y int) bool

var masks = map[int]maskFunction{
	0: func(x, y int) bool {
		return (x+y)%2 == 0
	},
	4: func(x, y int) bool {
		div := math.Floor(float64(x/2)) + math.Floor(float64(y/3))
		return int(div)%2 == 0
	},
}

func applyMask(coords []Coord, maskNumber int) []Coord {
	maskedCoords := []Coord{}

	for _, coord := range coords {
		shouldMask := masks[maskNumber](coord.point.X, coord.point.Y)
		bit := func() Bit {
			if shouldMask {
				return flipBit(coord.bit)
			}
			return coord.bit
		}()
		coord := NewCoord(
			coord.point,
			bit,
			shouldMask,
		)
		maskedCoords = append(maskedCoords, coord)
	}
	return maskedCoords
}

func (q *QRCode) Mask() int {
	// Mask 0
	maskN := 0
	q.DataCoords = applyMask(q.DataCoords, maskN)

	maskN = 4
	q.DataCoords = applyMask(q.DataCoords, maskN)
	return maskN
}

func (q *QRCode) drawModule(img draw.Image, moduleSize int, pos image.Point, fgcolor color.Color) {
	x := pos.X
	y := pos.Y
	if !q.inbounds(x, y) {
		errorMessage := fmt.Sprintf("cannot draw x: %d and y: %d is out of bounds", x, y)
		panic(errorMessage)
	}
	x++
	y++
	p0 := (x * moduleSize) - moduleSize
	p1 := (y * moduleSize) - moduleSize
	p2 := x * moduleSize
	p3 := y * moduleSize
	// fmt.Printf("p1(x: %d, y: %d), p2(x: %d, y: %d)\n", p0,p1,p2,p3)
	// fmt.Printf("x: %d, y: %d\n", x, y)

	rect := image.Rect(p0, p1, p2, p3)
	draw.Draw(img, rect, &image.Uniform{fgcolor}, image.ZP, draw.Src)

	// rect = image.Rect(p0+2, p1+2, p2-2, p3-2)
	// draw.Draw(img, rect, &image.Uniform{red}, image.ZP, draw.Src)
}

func (q *QRCode) inbounds(x, y int) bool {
	if x >= q.OriginalSize {
		return false
	}
	if y >= q.OriginalSize {
		return false
	}
	return true
}
