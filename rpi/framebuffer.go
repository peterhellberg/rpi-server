package rpi

import (
	"image"
	"image/png"
	"log"
	"net/http"
	"os"
	"os/signal"
	"rpi-server/screen"
	"rpi-server/screen/color"
	"strconv"
	"sync"
)

var (
	framebuffer   *screen.FrameBuffer
	framebufferMu sync.RWMutex
)

func handleSignals(logger *log.Logger) {
	c := make(chan os.Signal, 1)

	signal.Notify(c, os.Interrupt)

	go func() {
		for range c {
			framebufferMu.RLock()

			initialized := framebuffer != nil

			framebufferMu.RUnlock()

			if initialized {
				logger.Println("Clearing the screen...")

				clear()
			}

			os.Exit(0)
		}
	}()
}

func draw(fb *screen.FrameBuffer, x0, y0, x1, y1 int, c color.Color) {
	for x := x0; x < x1; x++ {
		for y := y0; y < y1; y++ {
			fb.SetPixel(x, y, c)
		}
	}
}

func (s *Server) framebuffer(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.updateFramebuffer(w, r)

		return
	}

	framebufferMu.RLock()
	defer framebufferMu.RUnlock()

	if framebuffer == nil {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")

	var img image.Image = framebuffer

	if scale, err := strconv.Atoi(
		r.URL.Query().Get("scale"),
	); err == nil && scale > 1 && scale <= 100 {
		img = scaleImage(framebuffer, scale)
	}

	if err := png.Encode(w, img); err != nil {
		s.log("Error encoding framebuffer: %v", err)
	}
}

func (s *Server) updateFramebuffer(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	img, err := png.Decode(r.Body)
	if err != nil {
		s.log("Error: %v", err)
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	framebufferMu.Lock()
	defer framebufferMu.Unlock()

	if framebuffer == nil {
		w.WriteHeader(http.StatusServiceUnavailable)

		return
	}

	bounds := img.Bounds()

	if bounds.Eq(image.Rect(0, 0, 8, 8)) {
		framebuffer.SetImage(img)

		screen.Draw(framebuffer)
	} else {
		s.log("Wrong image bounds %v", bounds)
	}
}
