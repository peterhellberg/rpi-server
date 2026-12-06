package rpi

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/png"
	"net/http"
	"rpi-server/screen"
	"strconv"
	"sync"
)

var (
	framebuffer   *screen.FrameBuffer
	framebufferMu sync.RWMutex
)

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

// framebufferHTML serves the framebuffer as an <img> fragment for htmx to swap in.
//
// The PNG is inlined as a data URI, so each poll is a single request and the
// swap never shows a half-loaded image.
func (s *Server) framebufferHTML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	src, err := framebufferDataURI()
	if err != nil {
		s.log("Error encoding framebuffer: %v", err)
	}

	if src == "" {
		fmt.Fprint(w, `<p class="muted">No framebuffer</p>`)

		return
	}

	fmt.Fprintf(w, `<a href="%s" target="_blank"><img id="fb-img" src="%s" alt="framebuffer"></a>`,
		html.EscapeString(s.Framebuffer), src)
}

func framebufferDataURI() (string, error) {
	framebufferMu.RLock()
	defer framebufferMu.RUnlock()

	if framebuffer == nil {
		return "", nil
	}

	var buf bytes.Buffer

	if err := png.Encode(&buf, framebuffer); err != nil {
		return "", err
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
