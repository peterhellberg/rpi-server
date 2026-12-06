package rpi

import (
	"image"
	"image/color"
)

func scaleImage(img image.Image, scale int) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()*scale, b.Dy()*scale))

	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := img.At(b.Min.X+x, b.Min.Y+y)

			for dy := range scale {
				for dx := range scale {
					out.SetRGBA(x*scale+dx, y*scale+dy, color.RGBAModel.Convert(c).(color.RGBA))
				}
			}
		}
	}

	return out
}
