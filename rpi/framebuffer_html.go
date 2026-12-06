package rpi

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image/png"
	"net/http"
)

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
