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

func DrawQRCode(version int, stringBits strings.Builder) {
	// ((V-1)*4)+21), where V is the QR code version.
	qrCodeOriginalSize := ((version - 1) * 4) + 21
	qrCodeSize := qrCodeOriginalSize

	// Scale the size if it is to small
	// Optional step
	if qrCodeSize < 105 {
		scale := 5
		qrCodeSize = qrCodeSize * scale
	}
	img := image.NewRGBA(image.Rect(0, 0, qrCodeSize, qrCodeSize))
	draw.Draw(img, img.Bounds(), &image.Uniform{gray}, image.ZP, draw.Src)

	// (0,0)
	placeFinderPatterns(img, image.Pt(0, 0))
	// Module separator
	placeModuleSeparator(img, image.Pt(0, 0))

	// ([(((V-1)*4)+21) - 7], 0)
	placeFinderPatterns(img, image.Pt(14, 0))
	// Module separator
	placeModuleSeparator(img, image.Pt(14, 0))

	// (0,[(((V-1)*4)+21) - 7])
	placeFinderPatterns(img, image.Pt(0, 14))
	// Module separator
	placeModuleSeparator(img, image.Pt(0, 14))
	// TODO: Add the Alignment Pattern for version 2 and higher

	placeTimingPatterns(img, qrCodeOriginalSize)

	// (8, [(4 * V) + 9])
	// Version 1
	// (8, [(4 * 1) + 9])
	// (8, 13)
	placeDarkModule(img, image.Pt(8, 13))

	// QRCode version 7 are larger
	placeReservedArea(img)

	file, err := os.Create("/home/iago/Desktop/img.png")
	if err != nil {
		panic(err)
	}

	if err := png.Encode(file, img); err != nil {
		panic(err)
	}

	fmt.Println("An image was generated")
}
