package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

// badgedIconPNG 在应用图标右下角叠加红色圆点，用于托盘同步异常提示。
// 输入必须是 PNG；解码失败时返回错误，由调用方回退原图标。
func badgedIconPNG(raw []byte) ([]byte, error) {
	source, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	bounds := source.Bounds()
	canvas := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(canvas, canvas.Bounds(), source, bounds.Min, draw.Src)

	size := bounds.Dx()
	if bounds.Dy() < size {
		size = bounds.Dy()
	}
	radius := size / 4
	if radius < 3 {
		radius = 3
	}
	cx := bounds.Max.X - radius - 1
	cy := bounds.Max.Y - radius - 1
	drawCircle(canvas, cx, cy, radius+2, color.White)
	drawCircle(canvas, cx, cy, radius, color.RGBA{R: 220, G: 38, B: 38, A: 255})

	var out bytes.Buffer
	if err := png.Encode(&out, canvas); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func drawCircle(target *image.RGBA, cx, cy, radius int, fill color.Color) {
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx := x - cx
			dy := y - cy
			if dx*dx+dy*dy <= radius*radius {
				target.Set(x, y, fill)
			}
		}
	}
}
