// Package humidity drives the HTS221 humidity and temperature sensor.
package humidity

import (
	"fmt"

	"rpi-server/sensehat/i2c"
)

const (
	addr      = 0x5F
	busNumber = 1
)

const (
	regCtrl1   = 0x20
	regHumidL  = 0x28
	regHumidH  = 0x29
	regTempL   = 0x2A
	regTempH   = 0x2B
	regH0rH    = 0x30
	regH1rH    = 0x31
	regH0T0Out = 0x36
	regH1T0Out = 0x3A
	regT0degC8 = 0x32
	regT1degC8 = 0x33
	regT1T0msb = 0x35
	regT0Out   = 0x3C
	regT1Out   = 0x3E
)

type calibration struct {
	h0, h1       float64
	h0Out, h1Out int16
	t0, t1       float64
	t0Out, t1Out int16
}

// Sensor is an HTS221 sensor.
type Sensor struct {
	dev *i2c.Device
	cal calibration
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

// Humidity returns relative humidity in percent.
func (s *Sensor) Humidity() (float64, error) {
	b, err := s.dev.ReadBytes(regHumidL|0x80, 2)
	if err != nil {
		return 0, err
	}

	raw := int16(b[1])<<8 | int16(b[0])

	return (float64(raw)-float64(s.cal.h0Out))/float64(s.cal.h1Out-s.cal.h0Out)*
		(s.cal.h1-s.cal.h0) + s.cal.h0, nil
}

// Temperature returns degrees Celsius.
func (s *Sensor) Temperature() (float64, error) {
	b, err := s.dev.ReadBytes(regTempL|0x80, 2)
	if err != nil {
		return 0, err
	}

	raw := int16(b[1])<<8 | int16(b[0])

	return (float64(raw)-float64(s.cal.t0Out))/float64(s.cal.t1Out-s.cal.t0Out)*
		(s.cal.t1-s.cal.t0) + s.cal.t0, nil
}

// Read returns humidity and temperature.
func (s *Sensor) Read() (humidity, temperature float64, err error) {
	if humidity, err = s.Humidity(); err != nil {
		return
	}

	temperature, err = s.Temperature()

	return
}

// shortcut: no warm-up wait, so a read before the first 1 Hz sample may be stale
func (s *Sensor) init() error {
	// Active mode, 1 Hz output, block data update.
	if err := s.dev.WriteReg(regCtrl1, 0x87); err != nil {
		return err
	}

	return s.loadCalibration()
}

func (s *Sensor) loadCalibration() error {
	h0rH, err := s.dev.ReadReg(regH0rH)
	if err != nil {
		return fmt.Errorf("read humidity calibration: %w", err)
	}

	h1rH, err := s.dev.ReadReg(regH1rH)
	if err != nil {
		return fmt.Errorf("read humidity calibration: %w", err)
	}

	s.cal.h0 = float64(h0rH) / 2.0
	s.cal.h1 = float64(h1rH) / 2.0

	h0Data, err := s.dev.ReadBytes(regH0T0Out|0x80, 2)
	if err != nil {
		return fmt.Errorf("read humidity calibration: %w", err)
	}

	h1Data, err := s.dev.ReadBytes(regH1T0Out|0x80, 2)
	if err != nil {
		return fmt.Errorf("read humidity calibration: %w", err)
	}

	s.cal.h0Out = int16(h0Data[1])<<8 | int16(h0Data[0])
	s.cal.h1Out = int16(h1Data[1])<<8 | int16(h1Data[0])

	t0degC8, err := s.dev.ReadReg(regT0degC8)
	if err != nil {
		return fmt.Errorf("read temperature calibration: %w", err)
	}

	t1degC8, err := s.dev.ReadReg(regT1degC8)
	if err != nil {
		return fmt.Errorf("read temperature calibration: %w", err)
	}

	msb, err := s.dev.ReadReg(regT1T0msb)
	if err != nil {
		return fmt.Errorf("read temperature calibration: %w", err)
	}

	s.cal.t0 = float64(uint16(t0degC8)|uint16(msb&0x03)<<8) / 8.0
	s.cal.t1 = float64(uint16(t1degC8)|uint16((msb>>2)&0x03)<<8) / 8.0

	t0Data, err := s.dev.ReadBytes(regT0Out|0x80, 2)
	if err != nil {
		return fmt.Errorf("read temperature calibration: %w", err)
	}

	t1Data, err := s.dev.ReadBytes(regT1Out|0x80, 2)
	if err != nil {
		return fmt.Errorf("read temperature calibration: %w", err)
	}

	s.cal.t0Out = int16(t0Data[1])<<8 | int16(t0Data[0])
	s.cal.t1Out = int16(t1Data[1])<<8 | int16(t1Data[0])

	return nil
}
