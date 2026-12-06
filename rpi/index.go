package rpi

import "net/http"

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`<h1>RPI-SERVER</h1>`))
}
