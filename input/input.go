// Package input reads key events from a Linux evdev device.
package input

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"syscall"
)

const (
	EV_KEY = 0x01

	KEY_ENTER = 28
	KEY_UP    = 103
	KEY_LEFT  = 105
	KEY_RIGHT = 106
	KEY_DOWN  = 108

	KeyDown = 1
)

// Event is a Linux input_event.
type Event struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

// Device is an open evdev device.
type Device struct {
	file *os.File
}

// Open opens a character device for reading.
func Open(path string) (*Device, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if fi.Mode()&os.ModeCharDevice == 0 {
		return nil, fmt.Errorf("%s: not a character device", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	return &Device{file: f}, nil
}

func (d *Device) String() string {
	return d.file.Name()
}

// Close closes the device.
func (d *Device) Close() error {
	return d.file.Close()
}

// Read reads one event.
func (d *Device) Read() (Event, error) {
	return readEvent(d.file)
}

func readEvent(r io.Reader) (Event, error) {
	var ev Event

	err := binary.Read(r, binary.LittleEndian, &ev)

	return ev, err
}
