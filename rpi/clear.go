package rpi

import (
	"net/http"
	"rpi-server/screen"
)

func (s *Server) clear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)

		return
	}

	clear()
}

func clear() {
	framebufferMu.Lock()
	defer framebufferMu.Unlock()

	framebuffer = screen.NewFrameBuffer()

	// Clear the Sense HAT screen
	screen.Clear()
}
