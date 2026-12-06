package rpi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDataJSONIncludesSensors(t *testing.T) {
	b, err := json.Marshal(Data{
		Booted:    time.Unix(0, 0),
		SenseHat:  SenseHatReading{Temperature: 21.5, Humidity: 40, Pressure: 1013},
		RuuviTags: newRuuviStore().snapshot(),
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{
		`"SenseHat"`,
		`"Temperature"`,
		`"Humidity"`,
		`"Pressure"`,
		`"PressureTemperature"`,
		`"RuuviTags"`,
		`"RAWv1"`,
		`"RAWv2"`,
	} {
		if !strings.Contains(string(b), key) {
			t.Errorf("missing %s in %s", key, b)
		}
	}
}
