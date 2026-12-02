//go:build ignore

package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	const size = 1024
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	cx, cy := float64(size)/2, float64(size)/2
	radius := 220.0

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx, fy := float64(x), float64(y)
			// 圆角矩形遮罩
			dx := math.Max(math.Abs(fx-cx)-(float64(size)/2-radius), 0)
			dy := math.Max(math.Abs(fy-cy)-(float64(size)/2-radius), 0)
			distCorner := math.Hypot(dx, dy)
			if distCorner > radius {
				continue
			}
			alpha := uint8(255)
			if distCorner > radius-1.5 {
				alpha = uint8(255 * (radius - distCorner) / 1.5)
			}

			// 深邃黑灰径向渐变 + 柔和白色光晕
			d := math.Hypot(fx-cx, fy-cy) / (float64(size) * 0.65)
			glow := math.Exp(-d * d * 2.4)
			base := 14.0 + 36.0*glow
			r := uint8(math.Min(255, base))
			g := uint8(math.Min(255, base+2))
			b := uint8(math.Min(255, base+8))

			// 居中播放三角形
			px, py := (fx-cx)/220.0, (fy-cy)/220.0
			inTri := px >= -0.45 && px <= 0.75 && math.Abs(py) <= (0.75-px)*0.62
			if inTri {
				r, g, b = 250, 250, 252
			}

			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: alpha})
		}
	}

	out := "icon_1024.png"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	f, err := os.Create(out)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
