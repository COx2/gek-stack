// Package icon draws the icon in code. Both the window of the game and the installed app use it.
package icon

import (
	"image"
	"image/color"
	"math"
)

var (
	back = color.NRGBA{0x15, 0x18, 0x1b, 0xff}
	ring = color.NRGBA{0xf1, 0xf1, 0xef, 0xff}
	ball = color.NRGBA{0xff, 0xc8, 0x3d, 0xff}
)

// Draw draws the icon at size×size. To change the picture, edit at below.
func Draw(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const sub = 4 // look at 4×4 points in each pixel for smooth edges
	for y := range size {
		for x := range size {
			var r, g, b, n int
			for i := range sub * sub {
				u := (float64(x)+(float64(i%sub)+0.5)/sub)/float64(size)*2 - 1
				v := (float64(y)+(float64(i/sub)+0.5)/sub)/float64(size)*2 - 1
				if c := at(u, v); c.A > 0 {
					r, g, b, n = r+int(c.R), g+int(c.G), b+int(c.B), n+1
				}
			}
			if n > 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(n * 255 / (sub * sub))})
			}
		}
	}
	return img
}

// at returns the color of one point. u and v go from -1 (top left) to 1 (bottom right).
func at(u, v float64) color.NRGBA {
	switch {
	case math.Hypot(u-0.41, v+0.41) < 0.24:
		return ball
	case math.Abs(math.Hypot(u, v)-0.52) < 0.07:
		return ring
	case math.Pow(math.Abs(u/0.92), 5)+math.Pow(math.Abs(v/0.92), 5) < 1: // a square with round corners
		return back
	}
	return color.NRGBA{}
}
