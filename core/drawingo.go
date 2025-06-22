package core

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"

	"os"
)

var black = color.RGBA{0, 0, 0, 255}
var gray = color.RGBA{216, 216, 216, 255}
var red = color.RGBA{255, 0, 0, 255}
var white = color.RGBA{255, 255, 255, 255}
var debugColor = color.RGBA{0, 0, 255, 255}
var purple = color.RGBA{138, 43, 226, 255}

func getDarkModule(img draw.Image, sp image.Point) []Coord {
	point := image.Pt(sp.X, sp.Y)
	coord := NewCoord(point, black)
	return []Coord{coord}
}

type Direction string

const (
	up   Direction = "up"
	down Direction = "down"
	sideUp Direction = "sideUp"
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
		fmt.Println("falling here")
		return sideDown, true
	}
	return direction, false
}

func changeDirection(dx, dy, x, y int, direction Direction) (int, int, int, Direction) {
	if d, ok := isEdge(dx, dy, x, y, direction); ok {
		fmt.Printf("isEdge: past direction: %s\n", direction)
		direction = d
		fmt.Printf("isEdge: new direction: %s\n", direction)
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
	x, y = dx + x, dy + y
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

func (q *QRCode) getDataBitsCoords(stringBits string) []Coord {
	x := q.OriginalSize - 1
	y := q.OriginalSize - 1
	direction := up
	dx := 0
	dy := 0
	fmt.Printf("stringBitsLength: %d\n", len(stringBits))
	count := 0
	for i, bit := range stringBits {
		pattern, match := q.PatternOverlap(x, y)
		if match == true {
			fmt.Printf("OVERLAP AT: x: %d, y: %d, dx: %d, dy: %d, direction: %s\n", x, y, dx, dy, direction)
			dx, dy, x, y, direction = q.findNextAvailablePoint(dx, dy, x, y, direction, pattern)
			fmt.Printf("OVERLAP ESCAPE: x: %d, y: %d, dx: %d, dy: %d, direction: %s\n", x, y, dx, dy, direction)
		}
		fmt.Printf("Drew: x: %d, y: %d, dx: %d, dy: %d\n", x, y, dx, dy)
		q.drawModule(q.img, q.Scale, image.Pt(x, y), moduleColor(bit))
		count++
		if i == 206 {
			fmt.Printf("BREAK: x: %d, y: %d, dx: %d, dy: %d, direction: %s\n", x, y, dx, dy, direction)
			// break
		}
		dx, dy, x, direction = changeDirection(dx, dy, x, y, direction)
		x, y = applyDirection(dx, dy, x, y)
	}
	fmt.Printf("Count %d\n", count)
	return []Coord{}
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

func moduleColor(bit rune) color.Color {
	if string(bit) == "0" {
		return white
	}
	return black
}

func getReservedArea(img draw.Image) []Coord {
	coords := []Coord{}
	for i := range 9 {
		// top-left finder pattern
		if i == 6 {
			continue
		}
		point1 := image.Pt(8, i)
		coord1 := NewCoord(point1, debugColor)

		point2 := image.Pt(i, 8)
		coord2 := NewCoord(point2, debugColor)
		coords = append(coords, []Coord{coord1, coord2}...)
	}
	for i := range 8 {
		// top-right finder pattern
		point := image.Pt(13+i, 8)
		coord := NewCoord(point, debugColor)
		coords = append(coords, coord)
	}
	for i := range 7 {
		// bottom-left finder pattern
		point := image.Pt(8, 14+i)
		coord := NewCoord(point, debugColor)
		coords = append(coords, coord)
	}
	return coords
}

func getModuleSeparator(img draw.Image, sp image.Point) []Coord {
	coords := []Coord{}
	for i := range 8 {
		// outer black square
		if sp.X == 0 {
			point := image.Pt(sp.X+7, i+sp.Y)
			coord := NewCoord(point, white)
			coords = append(coords, coord)
		} else {
			point := image.Pt(sp.X, i+sp.Y)
			coord := NewCoord(point, white)
			coords = append(coords, coord)
		}

		if sp.Y != 0 {
			point := image.Pt(sp.X+i, sp.Y)
			coord := NewCoord(point, white)
			coords = append(coords, coord)
		} else {
			point := image.Pt(sp.X+i, 7+sp.Y)
			coord := NewCoord(point, white)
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
		color := func() color.Color {
			if i%2 == 0 {
				return white
			}
			return black
		}()
		point1 := image.Pt(row, start+i)
		coord1 := NewCoord(point1, color)

		point2 := image.Pt(start+i, row)
		coord2 := NewCoord(point2, color)

		coords = append(coords, []Coord{coord1, coord2}...)
	}
	return coords
}

func getFinderPatterns(img draw.Image, sp image.Point) []Coord {
	coords := []Coord{}
	for i := range 7 {
		// outer black square
		point1 := image.Pt(i+sp.X, sp.Y)
		coord1 := NewCoord(point1, black)

		point2 := image.Pt(i+sp.X, 6+sp.Y)
		coord2 := NewCoord(point2, black)

		point3 := image.Pt(sp.X, i+sp.Y)
		coord3 := NewCoord(point3, black)

		point4 := image.Pt(sp.X+6, i+sp.Y)
		coord4 := NewCoord(point4, black)

		coords = append(coords, []Coord{coord1, coord2, coord3, coord4}...)
	}

	for i := range 5 {
		// outer black square
		point1 := image.Pt(i+sp.X+1, 1+sp.Y)
		coord1 := NewCoord(point1, white)

		point2 := image.Pt(i+sp.X+1, 5+sp.Y)
		coord2 := NewCoord(point2, white)

		point3 := image.Pt(sp.X+1, i+sp.Y+1)
		coord3 := NewCoord(point3, white)

		point4 := image.Pt(sp.X+5, i+sp.Y+1)
		coord4 := NewCoord(point4, white)

		coords = append(coords, []Coord{coord1, coord2, coord3, coord4}...)
	}

	for i := range 3 {
		// inner black square

		point1 := image.Pt(i+2+sp.X, 2+sp.Y)
		coord1 := NewCoord(point1, black)

		point2 := image.Pt(i+2+sp.X, 3+sp.Y)
		coord2 := NewCoord(point2, black)

		point3 := image.Pt(i+2+sp.X, 4+sp.Y)
		coord3 := NewCoord(point3, black)

		coords = append(coords, []Coord{coord1, coord2, coord3}...)
	}
	return coords
}

type QRCode struct {
	OriginalSize int
	Size         int
	Scale        int
	Patterns     []Pattern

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
	draw.Draw(img, img.Bounds(), &image.Uniform{gray}, image.ZP, draw.Src)
	return &QRCode{
		OriginalSize: originalSize,
		Size:         size,
		Scale:        scale,
		img:          img,
	}
}

func (q *QRCode) drawCoords(coords []Coord) {
	for _, coord := range coords {
		q.drawModule(q.img, 5, coord.point, coord.color)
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
	coords := getDarkModule(q.img, image.Pt(x, y))
	q.drawCoords(coords)
	q.Patterns = append(q.Patterns, NewPattern(DarkModule, coords))
}

func (q *QRCode) AddReservedArea() {
	coords := getReservedArea(q.img)
	q.drawCoords(coords)
	q.Patterns = append(q.Patterns, NewPattern(ReservedArea, coords))
}

func (q *QRCode) AddDataBits(stringBits string) {
	coords := q.getDataBitsCoords(stringBits)
	q.drawCoords(coords)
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
	// // placeTimingPatterns(qrCode.img, qrCode.OriginalSize)
	qrCode.AddTimingPattern()

	// (8, [(4 * V) + 9])
	// Version 1
	// (8, [(4 * 1) + 9])
	// (8, 13)
	qrCode.AddDarkModule(8, 13)

	// // TODO: QRCode version 7 are larger
	qrCode.AddReservedArea()

	// // Place data bits
	// // TODO: patterns is not being take into account
	qrCode.AddDataBits(stringBits.String())
	fmt.Printf("count from maindrawing: %d\n", count)

	file, err := os.Create("/home/iago/Desktop/img.png")
	if err != nil {
		panic(err)
	}

	if err := png.Encode(file, qrCode.img); err != nil {
		panic(err)
	}

	fmt.Println("An image was generated")
}

var count = 0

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

	if fgcolor == purple {
		count++
	}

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
