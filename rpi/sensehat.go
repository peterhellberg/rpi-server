package rpi

import (
	"errors"
	"rpi-server/sensehat/humidity"
	"rpi-server/sensehat/pressure"
	"sync"
)

func withSenseHatSensors() Option {
	return func(s *Server) {
		h, err := humidity.New()
		if err != nil {
			s.log("Unable to open Sense HAT humidity sensor: %v", err)
			return
		}

		p, err := pressure.New()
		if err != nil {
			h.Close()
			s.log("Unable to open Sense HAT pressure sensor: %v", err)

			return
		}

		s.senseHat = &senseHatReader{humidity: h, pressure: p}
	}
}

type senseHatReader struct {
	mu       sync.Mutex
	humidity *humidity.Sensor
	pressure *pressure.Sensor
}

// SenseHatReading holds the Sense HAT environment sensor values.
type SenseHatReading struct {
	Temperature         float64
	Humidity            float64
	Pressure            float64
	PressureTemperature float64
}

func (s *senseHatReader) readings() (SenseHatReading, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var (
		reading SenseHatReading
		errs    []error
	)

	if t, h, err := s.humidity.Read(); err != nil {
		errs = append(errs, err)
	} else {
		reading.Temperature, reading.Humidity = t, h
	}

	if p, t, err := s.pressure.Read(); err != nil {
		errs = append(errs, err)
	} else {
		reading.Pressure = p
		reading.PressureTemperature = t
	}

	return reading, errors.Join(errs...)
}
