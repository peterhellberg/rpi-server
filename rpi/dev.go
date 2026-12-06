package rpi

import (
	"context"
	"image/color"
	"log"
	"math/rand/v2"
	"rpi-server/screen"
	"time"

	"github.com/peterhellberg/ruuvitag"
)

// runDev starts the HTTP server without any Raspberry Pi hardware,
// feeding the dashboard with simulated data.
func runDev(logger *log.Logger) error {
	server := NewServer(
		logWith(logger),
		tibberTokenFromEnv(),
	)

	server.Framebuffer = "/framebuffer.png?scale=64"

	if server.tibberToken == "" {
		// Cache a fake price forever instead of calling Tibber without a token.
		server.cachedPrice = tibberPrice{Total: 1.23, Energy: 0.85, Tax: 0.38}
		server.tibberAt = time.Now().AddDate(100, 0, 0)
	}

	framebufferMu.Lock()
	framebuffer = screen.NewFrameBuffer()
	framebufferMu.Unlock()

	go simulate(context.Background(), server.ruuvi)

	srv := newHTTPServer(server, ":8080")

	logger.Printf("Development mode, listening on http://localhost%s", srv.Addr)

	return srv.ListenAndServe()
}

// simulate updates fake RuuviTags and framebuffer pixels until ctx is done.
func simulate(ctx context.Context, store *ruuviStore) {
	tags := map[string]*ruuvitag.RAWv2{
		"de:ad:be:ef:00:01": {Temperature: 21.5, Humidity: 40, Pressure: 51300, Battery: 2950},
		"de:ad:be:ef:00:02": {Temperature: 4.0, Humidity: 85, Pressure: 51200, Battery: 2300},
		"de:ad:be:ef:00:03": {Temperature: 29.5, Humidity: 30, Pressure: 51250, Battery: 2100},
	}

	v1 := ruuvitag.RAWv1{Temperature: 18.0, Humidity: 55}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		for addr, t := range tags {
			t.Temperature += rand.Float64() - 0.5
			t.Humidity = min(max(t.Humidity+rand.Float64()*2-1, 0), 100)
			t.Sequence++

			if rand.IntN(10) == 0 {
				t.Movement++
			}

			store.setV2(addr, *t)
		}

		v1.Temperature += rand.Float64() - 0.5
		store.setV1("de:ad:be:ef:00:04", v1)

		framebufferMu.Lock()
		framebuffer.Set(rand.IntN(8), rand.IntN(8), color.RGBA{
			R: uint8(rand.IntN(256)),
			G: uint8(rand.IntN(256)),
			B: uint8(rand.IntN(256)),
			A: 0xff,
		})
		framebufferMu.Unlock()

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
