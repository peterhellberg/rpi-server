// Package color defines the 16-bit RGB565 color used by the Sense HAT.
package color

// Color of a pixel (16-bit RGB565).
type Color uint16

// New creates a color from 8-bit RGB components.
func New(red, green, blue uint8) Color {
	r := red >> 3
	g := green >> 2
	b := blue >> 3

	return Color(r)<<11 + Color(g)<<5 + Color(b)
}
