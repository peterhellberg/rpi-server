package rpi

import (
	"log"
	"os"
)

type Option func(*Server)

func kofiKeyFromEnv() Option {
	return func(s *Server) {
		s.kofiKey = os.Getenv("KOFI_KEY")
	}
}

func tibberTokenFromEnv() Option {
	return func(s *Server) {
		s.tibberToken = os.Getenv("TIBBER_TOKEN")
	}
}

func logWith(logger *log.Logger) Option {
	return func(s *Server) {
		s.logger = logger
	}
}
