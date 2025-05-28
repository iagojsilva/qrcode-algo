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

func placeDarkModule(img draw.Image, sp image.Point) {
	drawModule(img, 5, image.Pt(sp.X+1, sp.Y+1), black)
}

func placeDataBits(img draw.Image, stringBits string) {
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

	for i, stringBits := range bits {
		i++
		for innerI, bit := range stringBits {
			innerI++
			color := func() color.Color {
				if string(bit) == "0" {
					return white
				}
				return black
			}()
			y, sign := func() (int, int) {
				if i % 2 == 0 {
					return 9, +1
				}
				return 21, -1
			}()
			y = y + (innerI * sign)
			x := 21 - i
			drawModule(img, 5, image.Pt(x, y), color)
		}
	}

}

func placeReservedArea(img draw.Image) {
	for i := range 9 {
		// top-left finder pattern
		i++
		if i == 6 {
			continue
		}
		drawModule(img, 5, image.Pt(9, i), debugColor)
		drawModule(img, 5, image.Pt(i, 9), debugColor)
	}
	for i := range 8 {
		// top-right finder pattern
		drawModule(img, 5, image.Pt(14+i, 9), debugColor)
	}
	for i := range 7 {
		// bottom-left finder pattern
		drawModule(img, 5, image.Pt(9, 15+i), debugColor)
	}
}

func placeModuleSeparator(img draw.Image, sp image.Point) {
	for i := range 9 {
		// outer black square
		if sp.X == 0 {
			drawModule(img, 5, image.Pt(sp.X+8, i+sp.Y), white)
		} else {
			drawModule(img, 5, image.Pt(sp.X, i+sp.Y), white)
		}

		if sp.Y != 0 {
			drawModule(img, 5, image.Pt(sp.X+i, sp.Y), white)
		} else {
			drawModule(img, 5, image.Pt(sp.X+i, 8+sp.Y), white)
		}
	}
}

func placeTimingPatterns(img draw.Image, qrcodeSize int) {
	// 7 size of finder pattern
	// 1 from the separator module
	start := 7 + 1
	qtd := qrcodeSize - ((7 + 1) * 2)
	row := 6

	for i := range qtd {
		i++
		color := func() color.Color {
			if i%2 == 0 {
				return white
			}
			return black
		}()
		drawModule(img, 5, image.Pt(row, start+i), color)
		drawModule(img, 5, image.Pt(start+i, row), color)
	}
}

func placeFinderPatterns(img draw.Image, sp image.Point) {
	for i := range 7 {
		// outer black square
		i++
		drawModule(img, 5, image.Pt(i+sp.X, 1+sp.Y), black)
		drawModule(img, 5, image.Pt(i+sp.X, 7+sp.Y), black)
		drawModule(img, 5, image.Pt(sp.X+1, i+sp.Y), black)
		drawModule(img, 5, image.Pt(sp.X+7, i+sp.Y), black)
	}

	for i := range 3 {
		// inner black square
		drawModule(img, 5, image.Pt(i+3+sp.X, 3+sp.Y), black)
		drawModule(img, 5, image.Pt(i+3+sp.X, 4+sp.Y), black)
		drawModule(img, 5, image.Pt(i+3+sp.X, 5+sp.Y), black)
	}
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

func (q *QRCode) AddFinderPattern(x, y int) {
	placeFinderPatterns(q.img, image.Pt(x, y));
	q.Patterns = append(q.Patterns, NewPattern(Finder, x, y))
}

func (q *QRCode) AddModuleSeparator(x, y int) {
	placeModuleSeparator(q.img, image.Pt(x, y))
	q.Patterns = append(q.Patterns, NewPattern(ModuleSeparator, x, y))
}

func (q *QRCode) AddTimingPattern() {
	placeTimingPatterns(q.img, q.OriginalSize)
	q.Patterns = append(q.Patterns, NewPattern(Timing, 0, 0))
}

func (q *QRCode) AddDarkModule(x, y int) {
	placeDarkModule(q.img, image.Pt(x, y))
	q.Patterns = append(q.Patterns, NewPattern(DarkModule, x, y))
}

func (q *QRCode) AddReservedArea() {
	placeReservedArea(q.img)
    q.Patterns = append(q.Patterns, NewPattern(ReservedArea, 0, 0))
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
	placeDataBits(qrCode.img, stringBits.String())
	fmt.Println(qrCode.Patterns)

	file, err := os.Create("/home/iago/Desktop/img.png")
	if err != nil {
		panic(err)
	}

	if err := png.Encode(file, qrCode.img); err != nil {
		panic(err)
	}

	fmt.Println("An image was generated")
}
