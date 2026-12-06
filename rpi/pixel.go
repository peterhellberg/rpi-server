package rpi

import (
	"encoding/json"
	"image/color"
	"net/http"
	"rpi-server/screen"
)

func (s *Server) pixel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)

		return
	}

	var p struct {
		X int
		Y int
		R uint8
		G uint8
		B uint8
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	framebufferMu.Lock()
	defer framebufferMu.Unlock()

	if framebuffer == nil {
		w.WriteHeader(http.StatusServiceUnavailable)

		return
	}

	c := color.RGBA{
		R: p.R,
		G: p.G,
		B: p.B,
		A: 0xff,
	}

	framebuffer.Set(p.X, p.Y, c)

	screen.Draw(framebuffer)
}
