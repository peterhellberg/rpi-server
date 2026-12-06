package rpi

import (
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

func NewServer(options ...Option) *Server {
	s := &Server{
		logger:      log.New(io.Discard, "", 0),
		ruuvi:       newRuuviStore(),
		Booted:      time.Now(),
		Framebuffer: "https://71a5013a854c18d844e976d4f264beb6.balena-devices.com/framebuffer.png?scale=64",
	}

	for _, o := range options {
		o(s)
	}

	s.mux = http.NewServeMux()

	s.mux.HandleFunc("/", s.index)
	s.mux.HandleFunc("/data", s.data)
	s.mux.HandleFunc("/dashboard", s.dashboard)
	s.mux.HandleFunc("/clear", s.clear)
	s.mux.HandleFunc("/pixel", s.pixel)
	s.mux.HandleFunc("/framebuffer", s.framebufferHTML)
	s.mux.HandleFunc("/framebuffer.png", s.framebuffer)
	s.mux.HandleFunc("/favicon.ico", s.favicon)
	s.mux.HandleFunc("/webhooks/ko-fi", s.kofi)

	return s
}

type Server struct {
	Data
	mux         *http.ServeMux
	logger      *log.Logger
	senseHat    *senseHatReader
	ruuvi       *ruuviStore
	tibberMu    sync.Mutex
	cachedPrice tibberPrice
	tibberAt    time.Time
	kofiKey     string
	tibberToken string
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.log("%s %s", r.Method, r.URL.Path)

	s.mux.ServeHTTP(w, r)
}

func (s *Server) log(format string, v ...any) {
	s.logger.Printf(format+"\n", v...)
}
