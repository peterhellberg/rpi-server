package rpi

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"time"
)

type Data struct {
	Booted             time.Time
	Framebuffer        string
	TibberCurrentPrice tibberPrice
	SenseHat           SenseHatReading
	RuuviTags          RuuviTags
}

func newTibberCurrentPrice(tcp tibberPrice) tibberPrice {
	return tibberPrice{
		Total:  math.Round(tcp.Total * 100),
		Energy: math.Round(tcp.Energy * 100),
		Tax:    math.Round(tcp.Tax * 100),
	}
}

func (s *Server) collectData(ctx context.Context) Data {
	data := s.Data

	if tcp, err := s.tibberCurrentPrice(ctx); err == nil {
		data.TibberCurrentPrice = newTibberCurrentPrice(tcp)

		s.log("TibberCurrentPrice: %v", data.TibberCurrentPrice)
	} else {
		s.log("Error: %v", err)
	}

	data.RuuviTags = s.ruuvi.snapshot()

	if s.senseHat != nil {
		reading, err := s.senseHat.readings()
		if err != nil {
			s.log("SenseHatReading error: %v", err)
		}

		data.SenseHat = reading
	}

	return data
}

func (s *Server) data(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if err := json.NewEncoder(w).Encode(s.collectData(r.Context())); err != nil {
		s.log("Error encoding index: %v", err)
	}
}
