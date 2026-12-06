package rpi

import (
	"image"
	"image/color"
	"testing"
)

func TestScaleImage(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	src.Set(1, 1, color.RGBA{B: 255, A: 255})

	out := scaleImage(src, 2)
	if want := image.Rect(0, 0, 4, 4); out.Bounds() != want {
		t.Fatalf("bounds = %v, want %v", out.Bounds(), want)
	}

	if got := out.At(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("top-left = %v", got)
	}

	if got := out.At(3, 3); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("bottom-right = %v", got)
	}
}
