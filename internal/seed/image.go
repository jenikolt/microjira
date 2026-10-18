package seed

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

// Generated images are PNG, 1200×800, a vertical two-color gradient plus three
// filled circles, no text (seed.md "Images").

const (
	// imageWidth and imageHeight are the size of every generated image.
	imageWidth  = 1200
	imageHeight = 800
	// circleAlpha is the opacity of the three circles drawn over the gradient.
	circleAlpha = 89
)

// gradientCircles are the three circles of seed.md "Images", in draw order.
var gradientCircles = [3]circle{
	{center: image.Point{X: 300, Y: 400}, radius: 150},
	{center: image.Point{X: 650, Y: 300}, radius: 110},
	{center: image.Point{X: 950, Y: 520}, radius: 170},
}

// gradientPNG draws one Attachment image: a vertical gradient from top to
// bottom with the three translucent white circles over it, encoded as PNG.
func gradientPNG(top, bottom color.RGBA) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, imageWidth, imageHeight))

	for y := range imageHeight {
		row := color.RGBA{
			R: gradientChannel(top.R, bottom.R, y),
			G: gradientChannel(top.G, bottom.G, y),
			B: gradientChannel(top.B, bottom.B, y),
			A: 0xff,
		}

		draw.Draw(img, image.Rect(0, y, imageWidth, y+1), image.NewUniform(row), image.Point{}, draw.Src)
	}

	white := image.NewUniform(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: circleAlpha})

	for _, mask := range gradientCircles {
		draw.DrawMask(img, img.Bounds(), white, image.Point{}, mask, image.Point{}, draw.Over)
	}

	var buffer bytes.Buffer

	if err := png.Encode(&buffer, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}

	return buffer.Bytes(), nil
}

// gradientChannel is one channel of row y of the gradient: seed.md's
// `round(top + (bottom − top) × y / 799)`.
func gradientChannel(top, bottom uint8, y int) uint8 {
	value := float64(top) + float64(int(bottom)-int(top))*float64(y)/float64(imageHeight-1)

	return uint8(math.Round(value))
}

// circle is the drawing mask of one circle: alpha 255 inside the radius and 0
// outside. It answers the whole image, so the mask sits at the destination
// coordinates.
type circle struct {
	center image.Point
	radius int
}

// ColorModel implements image.Image with the alpha model.
func (c circle) ColorModel() color.Model {
	return color.AlphaModel
}

// Bounds implements image.Image: the whole generated image.
func (c circle) Bounds() image.Rectangle {
	return image.Rect(0, 0, imageWidth, imageHeight)
}

// At implements image.Image: opaque inside the circle, transparent outside.
func (c circle) At(x, y int) color.Color {
	dx, dy := x-c.center.X, y-c.center.Y

	if dx*dx+dy*dy <= c.radius*c.radius {
		return color.Alpha{A: 0xff}
	}

	return color.Alpha{}
}
