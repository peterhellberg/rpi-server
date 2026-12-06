// Package pressure drives the LPS25H pressure and temperature sensor.
package pressure

import (
	"fmt"

	"rpi-server/sensehat/i2c"
)

const (
	addr      = 0x5C
	busNumber = 1
)

const (
	regCtrl1   = 0x20
	regPressXL = 0x28
	regTempL   = 0x2B
	regTempH   = 0x2C
)

// Sensor is an LPS25H sensor.
type Sensor struct {
	dev *i2c.Device
}

// New opens and initializes the sensor.
func New() (*Sensor, error) {
	dev, err := i2c.Open(busNumber, addr)
	if err != nil {
		return nil, err
	}

	s := &Sensor{dev: dev}
	if err := s.init(); err != nil {
		dev.Close()
		return nil, err
	}

	return s, nil
}

// Close closes the sensor.
func (s *Sensor) Close() error {
	return s.dev.Close()
}

// Pressure returns pressure in hPa.
func (s *Sensor) Pressure() (float64, error) {
	b, err := s.dev.ReadBytes(regPressXL|0x80, 3)
	if err != nil {
		return 0, err
	}

	raw := int32(b[2])<<16 | int32(b[1])<<8 | int32(b[0])
	if raw&0x800000 != 0 {
		raw |= ^int32(0xFFFFFF)
	}

	return float64(raw) / 4096.0, nil
}

// Temperature returns degrees Celsius.
func (s *Sensor) Temperature() (float64, error) {
	b, err := s.dev.ReadBytes(regTempL|0x80, 2)
	if err != nil {
		return 0, fmt.Errorf("read temperature: %w", err)
	}

	raw := int16(b[1])<<8 | int16(b[0])

	return 42.5 + float64(raw)/480.0, nil
}

// Read returns pressure and temperature.
func (s *Sensor) Read() (pressure, temperature float64, err error) {
	if pressure, err = s.Pressure(); err != nil {
		return
	}

	temperature, err = s.Temperature()

	return
}

func (s *Sensor) init() error {
	// Active mode, 25 Hz output.
	return s.dev.WriteReg(regCtrl1, 0xC0)
}
