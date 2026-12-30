// Package icon はアイコンをコードで描きます。ゲームのウィンドウと、配布物のアイコンの両方で使います。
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

// Draw は size×size のアイコンを描きます。絵を変えたいときは、ここを書き換えます。
func Draw(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const sub = 4 // 1 ドットを 4×4 に分けて数え、ふちをなめらかにする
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

// at は 1 点の色を返します。u と v は左上が -1、右下が 1 です。
func at(u, v float64) color.NRGBA {
	switch {
	case math.Hypot(u-0.41, v+0.41) < 0.24:
		return ball
	case math.Abs(math.Hypot(u, v)-0.52) < 0.07:
		return ring
	case math.Pow(math.Abs(u/0.92), 5)+math.Pow(math.Abs(v/0.92), 5) < 1: // 角の丸い四角
		return back
	}
	return color.NRGBA{}
}
