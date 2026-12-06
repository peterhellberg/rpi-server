package main

import (
	"encoding/json"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"
)

func TestIndexJSONIncludesSensors(t *testing.T) {
	b, err := json.Marshal(Index{
		Booted:    time.Unix(0, 0),
		SenseHat:  SenseHatReading{Temperature: 21.5, Humidity: 40, Pressure: 1013},
		RuuviTags: newRuuviStore().snapshot(),
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{`"SenseHat"`, `"Temperature"`, `"Humidity"`, `"Pressure"`, `"PressureTemperature"`, `"RuuviTags"`, `"RAWv1"`, `"RAWv2"`} {
		if !strings.Contains(string(b), key) {
			t.Errorf("missing %s in %s", key, b)
		}
	}
}

func TestScaleImage(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	src.Set(1, 1, color.RGBA{B: 255, A: 255})

	out := scaleImage(src, 2)
	if want := image.Rect(0, 0, 4, 4); out.Bounds() != want {
		t.Fatalf("bounds = %v, want %v", out.Bounds(), want)
	}

	if got := out.At(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("top-left = %v", got)
	}

	if got := out.At(3, 3); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("bottom-right = %v", got)
	}
}
