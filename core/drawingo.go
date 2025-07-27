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
	"sort"
	"strings"

	d "qrcode-algo/debug"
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

func (q *QRCode) getDarkModule(sp image.Point) {
	point := image.Pt(sp.X, sp.Y)
	coord := NewCoordV2(point, 1, false, DarkModule)
	q.replaceCoords([]CoordV2{coord})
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

func (q *QRCode) getDataBitsCoords(bits []Bit) {
	for _, bit := range bits {
	inner:
		for i, qrcoord := range q.All {
			if qrcoord.pattern == NotAPattern && qrcoord.bit == redBit && qrcoord.bit != debugBit {
				qrcoord.bit = bit
				q.All[i] = qrcoord
				break inner
			}
		}
	}
}

func (q *QRCode) getReservedArea(bits []Bit) {
	coords := []CoordV2{}
	for i := range 6 {
		// top-left finder pattern
		bitIndex1 := 14 - i
		bit1 := getBit(bitIndex1, bits)
		point1 := image.Pt(8, i)
		coord1 := NewCoordV2(point1, bit1, false, ReservedArea)

		bitIndex2 := i
		bit2 := getBit(bitIndex2, bits)
		point2 := image.Pt(i, 8)
		coord2 := NewCoordV2(point2, bit2, false, ReservedArea)
		coords = append(coords, []CoordV2{coord1, coord2}...)
	}

	// right after timing patter
	point1 := image.Pt(7, 8)
	coord1 := NewCoordV2(point1, getBit(6, bits), false, ReservedArea)
	coords = append(coords, coord1)

	point2 := image.Pt(8, 8)
	coord2 := NewCoordV2(point2, getBit(7, bits), false, ReservedArea)
	coords = append(coords, coord2)

	point3 := image.Pt(8, 7)
	coord3 := NewCoordV2(point3, getBit(8, bits), false, ReservedArea)
	coords = append(coords, coord3)

	for i := range 8 {
		// top-right finder pattern
		bitIndex := 7 + i
		bit := getBit(bitIndex, bits)
		point := image.Pt(13+i, 8)
		coord := NewCoordV2(point, bit, false, ReservedArea)
		coords = append(coords, coord)
	}
	for i := range 7 {
		// bottom-left finder pattern
		bitIndex := 6 - i
		bit := getBit(bitIndex, bits)
		point := image.Pt(8, 14+i)
		coord := NewCoordV2(point, bit, false, ReservedArea)
		coords = append(coords, coord)
	}
	q.replaceCoords(coords)
}

func getBit(bitIndex int, bits []Bit) Bit {
	if slices.Equal(bits, []Bit{}) {
		return debugBit
	}
	return bits[bitIndex]
}

func (q *QRCode) getModuleSeparator(sp image.Point) {
	coords := []CoordV2{}
	for i := range 8 {
		// outer black square
		if sp.X == 0 {
			point := image.Pt(sp.X+7, i+sp.Y)
			coord := NewCoordV2(point, whiteBit, false, ModuleSeparator)
			coords = append(coords, coord)
		} else {
			point := image.Pt(sp.X, i+sp.Y)
			coord := NewCoordV2(point, whiteBit, false, ModuleSeparator)
			coords = append(coords, coord)
		}

		if sp.Y != 0 {
			point := image.Pt(sp.X+i, sp.Y)
			coord := NewCoordV2(point, whiteBit, false, ModuleSeparator)
			coords = append(coords, coord)
		} else {
			point := image.Pt(sp.X+i, 7+sp.Y)
			coord := NewCoordV2(point, whiteBit, false, ModuleSeparator)
			coords = append(coords, coord)
		}
	}
	q.replaceCoords(coords)
}

func (q *QRCode) getTimingPatternVertical() {
	// 7 size of finder pattern
	// 1 from the separator module
	start := 6 + 1
	qtd := q.OriginalSize - ((6 + 1) * 2)
	row := 6

	coords := []CoordV2{}

	for i := range qtd {
		i++
		bit := func() Bit {
			if i%2 == 0 {
				return whiteBit
			}
			return blackBit
		}()
		point1 := image.Pt(row, start+i)
		coord1 := NewCoordV2(point1, bit, false, Timing)

		coords = append(coords, coord1)
	}
	q.replaceCoords(coords)
}

func (q *QRCode) getTimingPatternHorizontal() {
	// 7 size of finder pattern
	// 1 from the separator module
	start := 6 + 1
	qtd := q.OriginalSize - ((6 + 1) * 2)
	row := 6

	coords := []CoordV2{}

	for i := range qtd {
		i++
		bit := func() Bit {
			if i%2 == 0 {
				return whiteBit
			}
			return blackBit
		}()

		point1 := image.Pt(start+i, row)
		coord1 := NewCoordV2(point1, bit, false, Timing)

		coords = append(coords, coord1)
	}
	q.replaceCoords(coords)
}

func (q *QRCode) getFinderPatterns(sp image.Point) {
	coords := []CoordV2{}
	for i := range 7 {
		// outer black square
		point1 := image.Pt(i+sp.X, sp.Y)
		coord1 := NewCoordV2(point1, blackBit, false, Finder)

		point2 := image.Pt(i+sp.X, 6+sp.Y)
		coord2 := NewCoordV2(point2, blackBit, false, Finder)

		point3 := image.Pt(sp.X, i+sp.Y)
		coord3 := NewCoordV2(point3, blackBit, false, Finder)

		point4 := image.Pt(sp.X+6, i+sp.Y)
		coord4 := NewCoordV2(point4, blackBit, false, Finder)

		coords = append(coords, []CoordV2{coord1, coord2, coord3, coord4}...)
	}

	for i := range 5 {
		// outer black square
		point1 := image.Pt(i+sp.X+1, 1+sp.Y)
		coord1 := NewCoordV2(point1, whiteBit, false, Finder)

		point2 := image.Pt(i+sp.X+1, 5+sp.Y)
		coord2 := NewCoordV2(point2, whiteBit, false, Finder)

		point3 := image.Pt(sp.X+1, i+sp.Y+1)
		coord3 := NewCoordV2(point3, whiteBit, false, Finder)

		point4 := image.Pt(sp.X+5, i+sp.Y+1)
		coord4 := NewCoordV2(point4, whiteBit, false, Finder)

		coords = append(coords, []CoordV2{coord1, coord2, coord3, coord4}...)
	}

	for i := range 3 {
		// inner black square

		point1 := image.Pt(i+2+sp.X, 2+sp.Y)
		coord1 := NewCoordV2(point1, blackBit, false, Finder)

		point2 := image.Pt(i+2+sp.X, 3+sp.Y)
		coord2 := NewCoordV2(point2, blackBit, false, Finder)

		point3 := image.Pt(i+2+sp.X, 4+sp.Y)
		coord3 := NewCoordV2(point3, blackBit, false, Finder)

		coords = append(coords, []CoordV2{coord1, coord2, coord3}...)
	}
	q.replaceCoords(coords)
}

func (q *QRCode) replaceCoords(coords []CoordV2) {
	for _, coord := range coords {
		for i, qrcoord := range q.All {
			if coord.point == qrcoord.point {
				q.All[i] = coord
			}
		}
	}
}

type QRCode struct {
	OriginalSize int
	Size         int
	Scale        int
	Patterns     []Pattern
	DataCoords   []Coord
	All          []CoordV2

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

	all := func() []CoordV2 {
		coords := []CoordV2{}
		x := originalSize - 1
		direction := up

		for x > 0 {
			// due to vertical timing pattern
			// we draw it last to not disturb
			// the drawing of the data bits
			if x == 6 {
				x = x - 1
				continue
			} else {
				coords = append(coords, doubleLine(x, x-1, direction)...)
				x = x - 2
			}
			direction = toggleDirection(direction)
		}

		coords = append(coords, line(6, direction)...)
		return coords
	}()

	return &QRCode{
		OriginalSize: originalSize,
		Size:         size,
		Scale:        scale,
		All:          all,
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

func (q *QRCode) drawCoordsV2() {
	for i, coord := range q.All {
		if i == 45 {
			// break
		}
		color := bitToColor[coord.bit]
		if color == nil {
			panic("no color found for bit")
		}
		q.drawModule(q.img, 5, coord.point, color)
	}
}

func (q *QRCode) AddFinderPattern(x, y int) {
	q.getFinderPatterns(image.Pt(x, y))
}

func (q *QRCode) AddModuleSeparator(x, y int) {
	q.getModuleSeparator(image.Pt(x, y))
}

func (q *QRCode) AddTimingPattern() {
	q.getTimingPatternVertical()
	q.getTimingPatternHorizontal()
}

func (q *QRCode) AddDarkModule(x, y int) {
	q.getDarkModule(image.Pt(x, y))
}

func (q *QRCode) AddReservedArea(bits []Bit) {
	q.getReservedArea(bits)
}

func (q *QRCode) AddDataBits(bits []Bit) {
	q.getDataBitsCoords(bits)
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

	// ([(((V-1)*4)+21) - 7], 0)
	qrCode.AddFinderPattern(14, 0)
	qrCode.AddModuleSeparator(13, 0)

	// (0,[(((V-1)*4)+21) - 7])
	qrCode.AddFinderPattern(0, 14)
	qrCode.AddModuleSeparator(0, 13)

	// TODO: Add the Alignment Pattern for version 2 and higher
	qrCode.AddTimingPattern()

	// (8, [(4 * V) + 9])
	// Version 1
	// (8, [(4 * 1) + 9])
	// (8, 13)
	qrCode.AddDarkModule(8, 13)

	// TODO: QRCode version 7 are larger
	qrCode.AddReservedArea([]Bit{})

	// Place data bits
	// TODO: patterns is not being take into account
	qrCode.AddDataBits(toBits(stringBits))

	maskN := qrCode.Mask()

	fivebits := DecimalToBinary(ErrorCorrection[ErrorCorrectionLevelQ], 2)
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

	result := XorBit(bits, generatorPoly)

	// We must divide the polynomials until the resulting format string is 10
	// or fewer bits long. Therefore, before each division step, check to make sure
	// that the current format string is 11 bits or longer (11 bits is the length
	// of the generator polynomial).
	// Our current string, 11000000000000, is 14 bits long.
	for len(result) >= 11 {
		generatorPoly = Pad0Right(generatorPolyOri, len(result))
		result = Clear0Left(XorBit(result, generatorPoly))
	}

	if len(result) < 10 {
		result = Pad0Left(result, 10)
	}

	formatString := append(fivebits, result...)

	binaryString := []Bit{
		Bit(1), Bit(0), Bit(1), Bit(0), Bit(1), Bit(0), Bit(0), Bit(0), Bit(0), Bit(0), Bit(1), Bit(0), Bit(0), Bit(1), Bit(0),
	}
	finalBits := XorBit(formatString, binaryString)

	// // TODO: QRCode version 7 are larger
	qrCode.AddReservedArea(finalBits)

	qrCode.drawCoords(qrCode.DataCoords)

	qrCode.drawCoordsV2()

	qrcodeFilename := "qrcode.png"

	file, err := os.Create(qrcodeFilename)
	if err != nil {
		panic(err)
	}

	if err := png.Encode(file, qrCode.img); err != nil {
		panic(err)
	}

	d.Logf("%s image was generated", "QRCode")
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
		div := math.Floor(float64(y/2)) + math.Floor(float64(x/3))
		return int(div)%2 == 0
	},
}

func applyMask(coords []CoordV2, maskNumber int) {
	for i, coord := range coords {
		if coord.pattern != NotAPattern {
			continue
		}
		shouldMask := masks[maskNumber](coord.point.X, coord.point.Y)
		bit := func() Bit {
			if shouldMask {
				return flipBit(coord.bit)
			}
			return coord.bit
		}()
		coord := NewCoordV2(
			coord.point,
			bit,
			shouldMask,
			NotAPattern,
		)
		coords[i] = coord
	}
}

func (q *QRCode) Mask() int {
	// Mask 0
	maskN := 0
	// q.DataCoords = applyMask(q.DataCoords, maskN)

	maskN = 4
	applyMask(q.All, maskN)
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
	// d.Logf("p1(x: %d, y: %d), p2(x: %d, y: %d)\n", p0,p1,p2,p3)
	// d.Logf("x: %d, y: %d\n", x, y)

	rect := image.Rect(p0, p1, p2, p3)
	draw.Draw(img, rect, &image.Uniform{fgcolor}, image.ZP, draw.Src)
}

func line(x int, direction Direction) []CoordV2 {
	coords := []CoordV2{}
	// TODO:
	size := 21
	iterate := func() []int {
		array := []int{}
		for n := range size {
			array = append(array, n)
		}
		if direction == up {
			sort.Sort(sort.Reverse(sort.IntSlice(array)))
		}
		return array
	}()
	for _, y := range iterate {
		point := image.Pt(x, y)
		coord := NewCoordV2(point, redBit, false, NotAPattern)
		coords = append(coords, coord)
	}
	return coords
}

func doubleLine(x1, x2 int, direction Direction) []CoordV2 {
	coords := []CoordV2{}
	// TODO:
	size := 21
	iterate := func() []int {
		array := []int{}
		for n := range size {
			array = append(array, n)
		}
		if direction == up {
			sort.Sort(sort.Reverse(sort.IntSlice(array)))
		}
		return array
	}()
	for _, y := range iterate {
		point1 := image.Pt(x1, y)
		point2 := image.Pt(x2, y)
		coord1 := NewCoordV2(point1, redBit, false, NotAPattern)
		coord2 := NewCoordV2(point2, redBit, false, NotAPattern)
		coords = append(coords, []CoordV2{coord1, coord2}...)
	}
	return coords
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
