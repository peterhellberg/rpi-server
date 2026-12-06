package input

import (
	"bytes"
	"encoding/binary"
	"syscall"
	"testing"
)

func TestReadEvent(t *testing.T) {
	want := Event{
		Time:  syscall.Timeval{Sec: 123, Usec: 456},
		Type:  EV_KEY,
		Code:  KEY_ENTER,
		Value: KeyDown,
	}

	var buf bytes.Buffer
	if err := binary.Write(&buf, binary.LittleEndian, want); err != nil {
		t.Fatal(err)
	}

	got, err := readEvent(&buf)
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
