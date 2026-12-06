package rpi

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"rpi-server/input"
	"rpi-server/screen"
	"rpi-server/screen/color"
	"time"
)

func Run(path string, dev bool, logger *log.Logger) error {
	handleSignals(logger)

	if dev {
		return runDev(logger)
	}

	server := NewServer(
		logWith(logger),
		withSenseHatSensors(),
		kofiKeyFromEnv(),
		tibberTokenFromEnv(),
	)

	go scanRuuviTags(context.Background(), logger, server.ruuvi)

	srv := newHTTPServer(server, ":80")

	if path == "" {
		fmt.Println(srv.ListenAndServe())
	} else {
		go srv.ListenAndServe()
	}

	var toggle bool

	if path != "" {
		screen.Init()

		device, err := input.Open(path)
		if err != nil {
			logger.Printf("Unable to open input device: %s\nError: %v\n", path, err)
			os.Exit(1)
		}

		logger.Println(device)

		clear()

		for {
			ev, err := device.Read()
			if err != nil {
				fmt.Printf("device.Read() Error: %v\n", err)

				os.Exit(1)
			}

			if ev.Type != input.EV_KEY || ev.Value != input.KeyDown {
				continue
			}

			// Create a new framebuffer
			fb := screen.NewFrameBuffer()

			switch ev.Code {
			case input.KEY_ENTER:
				toggle = !toggle

				fmt.Println("[ENTER]", toggle)

				if toggle {
					draw(fb, 0, 0, 8, 8, color.New(255, 255, 255))
				}
			case input.KEY_UP:
				fmt.Println("[UP] YELLOW")

				draw(fb, 0, 0, 8, 4, color.New(255, 255, 0))
			case input.KEY_DOWN:
				fmt.Println("[DOWN] RED")

				draw(fb, 0, 4, 8, 8, color.New(255, 0, 0))
			case input.KEY_LEFT:
				fmt.Println("[LEFT] BLUE")

				draw(fb, 0, 0, 4, 8, color.New(0, 0, 255))
			case input.KEY_RIGHT:
				fmt.Println("[RIGHT] GREEN")

				draw(fb, 4, 0, 8, 8, color.New(0, 128, 0))
			}

			framebufferMu.Lock()
			framebuffer = fb

			screen.Draw(fb)

			framebufferMu.Unlock()
		}
	}

	return nil
}

func newHTTPServer(server *Server, fallbackAddr string) *http.Server {
	return &http.Server{
		Addr:         getAddr(fallbackAddr),
		Handler:      server,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func getAddr(fallback string) string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}

	return fallback
}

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
