package rpi

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"rpi-server/screen"
	"time"
)

type kofiData struct {
	MessageID string    `json:"message_id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	FromName  string    `json:"from_name"`
	Message   string    `json:"message"`
	Amount    string    `json:"amount"`
	URL       string    `json:"url"`
}

func (s *Server) kofi(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("key") != s.kofiKey || len(s.kofiKey) == 0 {
		w.WriteHeader(http.StatusUnauthorized)

		return
	}

	var data kofiData

	if err := r.ParseForm(); err != nil {
		s.log("Error: %v", err)

		return
	}

	if err := json.Unmarshal([]byte(r.Form.Get("data")), &data); err != nil {
		s.log("Unable to decode Ko-fi webhook data: %v", err)
	}

	s.log("Ko-fi: %+v", data)

	img, err := png.Decode(bytes.NewReader(kofiImage))
	if err != nil {
		s.log("Error: %v", err)

		return
	}

	if img.Bounds().Eq(image.Rect(0, 0, 8, 8)) {
		framebufferMu.Lock()
		defer framebufferMu.Unlock()

		if framebuffer != nil {
			framebuffer.SetImage(img)

			screen.Draw(framebuffer)
		}
	}
}

var kofiImage = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\b\x00\x00\x00\b\b\x06\x00\x00\x00\xc4\x0f\xbe\x8b\x00\x00\x00\x04gAMA\x00\x00\xb1\x8f\v\xfca\x05\x00\x00\x00 cHRM\x00\x00z&\x00\x00\x80\x84\x00\x00\xfa\x00\x00\x00\x80\xe8\x00\x00u0\x00\x00\xea`\x00\x00:\x98\x00\x00\x17p\x9c\xbaQ<\x00\x00\x01\xd5iTXtXML:com.adobe.xmp\x00\x00\x00\x00\x00<x:xmpmeta xmlns:x=\"adobe:ns:meta/\" x:xmptk=\"XMP Core 5.4.0\">\n   <rdf:RDF xmlns:rdf=\"http://www.w3.org/1999/02/22-rdf-syntax-ns#\">\n      <rdf:Description rdf:about=\"\"\n            xmlns:tiff=\"http://ns.adobe.com/tiff/1.0/\">\n         <tiff:Compression>1</tiff:Compression>\n         <tiff:Orientation>1</tiff:Orientation>\n         <tiff:PhotometricInterpretation>2</tiff:PhotometricInterpretation>\n      </rdf:Description>\n   </rdf:RDF>\n</x:xmpmeta>\n\x02\u0600\x05\x00\x00\x00_IDAT\x18\x19c|\xf9\xf4\xe1\u007f\x06,@\\Z\x9e\x11$\xcc\x02\"\xae?\xfb\r\xa2\xe0@S\x8a\x15\xce\x06+\xf8W\x1f\f\x17\x003fob\xf8\xb7\xce\x04l2\x13\xaa\f\x82\xc7\x14t\x06a\x856P\a.\xc0\xf8\xbc\xc7\xf8\xbf\xb8\x12X1B\x8d\xa5.\x03\xc3\xf1\xcb\f S\bZ\x81S\x01\xcc8\x00]\x8a\x16\xcb\xe3F\x1e\xb1\x00\x00\x00\x00IEND\xaeB`\x82")
