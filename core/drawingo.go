package core

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"bufio"
	"io"
	"bytes"

	"os"
)

var black = color.RGBA{0, 0, 0, 255}
var gray = color.RGBA{216, 216, 216, 255}
var white = color.RGBA{255, 255, 255, 255}
var debugColor = color.RGBA{0, 0, 255, 255}

func drawModule(img draw.Image, moduleSize int, pos image.Point, fgcolor color.Color) {
	x := pos.X
	y := pos.Y
	p0 := (x * moduleSize) - moduleSize
	p1 := (y * moduleSize) - moduleSize
	p2 := x * moduleSize
	p3 := y * moduleSize

	rect := image.Rect(p0, p1, p2, p3)
	draw.Draw(img, rect, &image.Uniform{fgcolor}, image.ZP, draw.Src)
}

func getDarkModule(img draw.Image, sp image.Point) []Coord {
	point := image.Pt(sp.X+1, sp.Y+1)
	coord := NewCoord(point, black)
	return []Coord{coord}
}

func (q *QRCode) placeDataBits(stringBits string) {
	reservedAreaX := 9
	bitsPerColumn := 20 - reservedAreaX
	scanner := bufio.NewScanner(bytes.NewReader([]byte(stringBits)))

	split := func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		if atEOF {
			return 0, nil, io.EOF
		}
		if len(data) >= bitsPerColumn {
			return bitsPerColumn, data[:bitsPerColumn], nil
		}
		return len(data), data, nil
	}

	scanner.Split(split)

	bits := []string{}

	for scanner.Scan() {
		stringBits := scanner.Text()
		bits = append(bits, stringBits)
	}

	if err := scanner.Err(); err != nil {
		if err != io.EOF {
			panic(err)
		}
	}

	for columnIndex, columnBits := range bits {
		columnIndex++
		for moduleIndex, bit := range columnBits {
			moduleIndex++
			color := moduleColor(bit)
			y, sign := direction(columnIndex)
			y = y + (moduleIndex * sign)
			x := 21 - columnIndex
			_, match := q.PatternOverlap(x, y)
			if match == true {
				// switch direction
				// fmt.Printf("overlap found at: x: %d, y: %d\n", x, y)
				// fmt.Println(pattern)
				continue
			}
			drawModule(q.img, 5, image.Pt(x, y), color)
		}
	}

}

func (q *QRCode) PatternOverlap(x,y int) (*Pattern, bool) {
	for _, pattern := range q.Patterns {
		match := isWithin(image.Pt(x,y), pattern.Coords)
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

func direction(index int) (int, int) {
	if index % 2 == 0 {
		return 9, +1
	}
	return 21, -1
}

func getReservedArea(img draw.Image) []Coord {
	coords := []Coord{}
	for i := range 9 {
		// top-left finder pattern
		i++
		if i == 6 {
			continue
		}
		point1 := image.Pt(9, i)
		coord1 := NewCoord(point1, debugColor)

		point2 := image.Pt(i, 9)
		coord2 := NewCoord(point2, debugColor)
		coords = append(coords, []Coord{coord1, coord2}...)
	}
	for i := range 8 {
		// top-right finder pattern
		point := image.Pt(14+i, 9)
		coord := NewCoord(point, debugColor)
		coords = append(coords, coord)
	}
	for i := range 7 {
		// bottom-left finder pattern
		point := image.Pt(9, 15+i)
		coord := NewCoord(point, debugColor)
		coords = append(coords, coord)
	}
	return coords
}

func getModuleSeparator(img draw.Image, sp image.Point) []Coord {
	coords := []Coord{}
	for i := range 9 {
		// outer black square
		if sp.X == 0 {
			point := image.Pt(sp.X+8, i+sp.Y)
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
			point := image.Pt(sp.X+i, 8+sp.Y)
			coord := NewCoord(point, white)
			coords = append(coords, coord)
		}
	}
	return coords
}

func getTimingPatterns(img draw.Image, qrcodeSize int) []Coord {
	// 7 size of finder pattern
	// 1 from the separator module
	start := 7 + 1
	qtd := qrcodeSize - ((7 + 1) * 2)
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
		i++
		point1 := image.Pt(i+sp.X, 1+sp.Y)
		coord1 := NewCoord(point1, black)

		point2 := image.Pt(i+sp.X, 7+sp.Y)
		coord2 := NewCoord(point2, black)

		point3 := image.Pt(sp.X+1, i+sp.Y)
		coord3 := NewCoord(point3, black)

		point4 := image.Pt(sp.X+7, i+sp.Y)
		coord4 := NewCoord(point4, black)

		coords = append(coords, []Coord{coord1, coord2, coord3, coord4}...)
	}

	for i := range 3 {
		// inner black square

		point1 := image.Pt(i+3+sp.X, 3+sp.Y)
		coord1 := NewCoord(point1, black)

		point2 := image.Pt(i+3+sp.X, 4+sp.Y)
		coord2 := NewCoord(point2, black)

		point3 := image.Pt(i+3+sp.X, 5+sp.Y)
		coord3 := NewCoord(point3, black)

		coords = append(coords, []Coord{coord1, coord2, coord3}...)
	}
	return coords
}


type QRCode struct {
  OriginalSize int
  Size int
  Scale int
  Patterns []Pattern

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
	size := originalSize * scale;
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), &image.Uniform{gray}, image.ZP, draw.Src)
	return &QRCode{
		OriginalSize: originalSize,
		Size: size,
		Scale: scale,
		img: img,
	}
}

func (q *QRCode) drawCoords(coords []Coord) {
	for _, coord := range coords {
		drawModule(q.img, 5, coord.point, coord.color)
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

func DrawQRCode(version int, stringBits strings.Builder) {
	// ((V-1)*4)+21), where V is the QR code version.
	originalSize := ((version - 1) * 4) + 21
	qrCode := NewQRCode(originalSize)

	// (0,0)
	qrCode.AddFinderPattern(0,0)
	qrCode.AddModuleSeparator(0,0)

	// ([(((V-1)*4)+21) - 7], 0)
	qrCode.AddFinderPattern(14,0)
	qrCode.AddModuleSeparator(14,0)

	// (0,[(((V-1)*4)+21) - 7])
	qrCode.AddFinderPattern(0,14)
	qrCode.AddModuleSeparator(0,14)

	// TODO: Add the Alignment Pattern for version 2 and higher
	// placeTimingPatterns(qrCode.img, qrCode.OriginalSize)
	qrCode.AddTimingPattern()

	// (8, [(4 * V) + 9])
	// Version 1
	// (8, [(4 * 1) + 9])
	// (8, 13)
	qrCode.AddDarkModule(8, 13)

	// TODO: QRCode version 7 are larger
	qrCode.AddReservedArea()

	// Place data bits
	// TODO: patterns is not being take into account
	qrCode.placeDataBits(stringBits.String())

	file, err := os.Create("/home/iago/Desktop/img.png")
	if err != nil {
		panic(err)
	}

	if err := png.Encode(file, qrCode.img); err != nil {
		panic(err)
	}

	fmt.Println("An image was generated")
}
