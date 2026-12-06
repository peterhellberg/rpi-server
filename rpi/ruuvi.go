package rpi

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/go-ble/ble"
	"github.com/go-ble/ble/linux"
	"github.com/go-ble/ble/linux/hci/cmd"
	"github.com/peterhellberg/ruuvitag"
)

type ruuviV1 struct {
	ruuvitag.RAWv1
	Time time.Time
}

type ruuviV2 struct {
	ruuvitag.RAWv2
	Time time.Time
}

type RuuviTags struct {
	RAWv1 map[string]ruuviV1
	RAWv2 map[string]ruuviV2
}

type ruuviStore struct {
	mu   sync.RWMutex
	tags RuuviTags
}

const ruuviTTL = 15 * time.Minute

func newRuuviStore() *ruuviStore {
	return &ruuviStore{tags: RuuviTags{
		RAWv1: make(map[string]ruuviV1),
		RAWv2: make(map[string]ruuviV2),
	}}
}

func (s *ruuviStore) setV1(addr string, raw ruuvitag.RAWv1) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tags.RAWv1[addr] = ruuviV1{RAWv1: raw, Time: time.Now()}
}

func (s *ruuviStore) setV2(addr string, raw ruuvitag.RAWv2) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if old, ok := s.tags.RAWv2[addr]; ok && old.Sequence > raw.Sequence {
		return
	}

	s.tags.RAWv2[addr] = ruuviV2{RAWv2: raw, Time: time.Now()}
}

func (s *ruuviStore) snapshot() RuuviTags {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cutoff := time.Now().Add(-ruuviTTL)

	tags := RuuviTags{
		RAWv1: make(map[string]ruuviV1),
		RAWv2: make(map[string]ruuviV2),
	}

	for addr, raw := range s.tags.RAWv1 {
		if raw.Time.After(cutoff) {
			tags.RAWv1[addr] = raw
		}
	}

	for addr, raw := range s.tags.RAWv2 {
		if raw.Time.After(cutoff) {
			tags.RAWv2[addr] = raw
		}
	}

	return tags
}

func ruuviMAC(mac [6]byte) string {
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", mac[0], mac[1], mac[2], mac[3], mac[4], mac[5])
}

func scanRuuviTags(ctx context.Context, logger *log.Logger, store *ruuviStore) {
	// Passive scanning with a full-duty window gives weak radios the best chance
	// of catching the short, non-connectable RuuviTag advertisements.
	params := cmd.LESetScanParameters{
		LEScanType:     0x00,
		LEScanInterval: 0x4000,
		LEScanWindow:   0x4000,
	}

	handle := func(a ble.Advertisement) {
		data := a.ManufacturerData()

		switch {
		case ruuvitag.IsRAWv2(data):
			raw, err := ruuvitag.ParseRAWv2(data)
			if err != nil {
				return
			}

			addr := a.Addr().String()
			if addr == "" {
				addr = ruuviMAC(raw.MAC)
			}

			store.setV2(addr, raw)
		case ruuvitag.IsRAWv1(data):
			raw, err := ruuvitag.ParseRAWv1(data)
			if err != nil {
				return
			}

			if addr := a.Addr().String(); addr != "" {
				store.setV1(addr, raw)
			}
		}
	}

	filter := func(a ble.Advertisement) bool {
		data := a.ManufacturerData()

		return ruuvitag.IsRAWv1(data) || ruuvitag.IsRAWv2(data)
	}

	for ctx.Err() == nil {
		d, err := linux.NewDevice(ble.OptScanParams(params))
		if err != nil {
			logger.Printf("BLE init failed: %v; retrying", err)

			time.Sleep(10 * time.Second)

			continue
		}

		ble.SetDefaultDevice(d)

		if err := ble.Scan(ctx, true, handle, filter); ctx.Err() != nil {
			return
		} else {
			logger.Printf("BLE scan stopped: %v; restarting", err)
		}

		time.Sleep(5 * time.Second)
	}
}
