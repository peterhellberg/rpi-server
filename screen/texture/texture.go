// Package texture holds an RGB565 pixel buffer for the LED matrix.
package texture

import "rpi-server/screen/color"

// Texture is an RGB565 image of arbitrary size.
type Texture struct {
	width, height int
	Pixels        []color.Color
}

// New allocates an empty texture.
func New(width, height int) *Texture {
	return &Texture{
		width:  width,
		height: height,
		Pixels: make([]color.Color, width*height),
	}
}

// SetPixel sets a pixel in the texture.
func (tx *Texture) SetPixel(x, y int, c color.Color) {
	tx.Pixels[y*tx.width+x] = c
}

// GetPixel returns a pixel from the texture.
func (tx *Texture) GetPixel(x, y int) color.Color {
	return tx.Pixels[y*tx.width+x]
}
