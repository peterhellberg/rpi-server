// Package i2c provides minimal access to a Linux I2C bus.
package i2c

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

const (
	i2cSlave      = 0x0703
	i2cSlaveForce = 0x0706
)

// Device is an I2C slave device on a bus.
type Device struct {
	file *os.File
}

// Open opens a bus and selects the slave address.
func Open(bus int, addr uint8) (*Device, error) {
	path := fmt.Sprintf("/dev/i2c-%d", bus)

	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	if err := setSlaveAddr(f, addr); err != nil {
		f.Close()
		return nil, err
	}

	return &Device{file: f}, nil
}

// Close closes the device.
func (d *Device) Close() error {
	return d.file.Close()
}

// ReadReg reads one byte from a register.
func (d *Device) ReadReg(reg byte) (byte, error) {
	if err := d.write([]byte{reg}); err != nil {
		return 0, err
	}

	var buf [1]byte
	if _, err := io.ReadFull(d.file, buf[:]); err != nil {
		return 0, fmt.Errorf("read register 0x%02X: %w", reg, err)
	}

	return buf[0], nil
}

// ReadBytes reads n consecutive bytes from a register.
func (d *Device) ReadBytes(reg byte, n int) ([]byte, error) {
	if n < 0 {
		return nil, fmt.Errorf("negative read length: %d", n)
	}

	if err := d.write([]byte{reg}); err != nil {
		return nil, err
	}

	buf := make([]byte, n)
	if _, err := io.ReadFull(d.file, buf); err != nil {
		return nil, fmt.Errorf("read register 0x%02X: %w", reg, err)
	}

	return buf, nil
}

// WriteReg writes one byte to a register.
func (d *Device) WriteReg(reg, value byte) error {
	return d.write([]byte{reg, value})
}

func (d *Device) write(data []byte) error {
	for len(data) > 0 {
		n, err := d.file.Write(data)
		if err != nil {
			return err
		}

		if n == 0 {
			return io.ErrShortWrite
		}

		data = data[n:]
	}

	return nil
}

func setSlaveAddr(f *os.File, addr uint8) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), i2cSlave, uintptr(addr))
	if errno == syscall.EBUSY {
		// A kernel driver may hold the address; force access to the sensor.
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), i2cSlaveForce, uintptr(addr))
	}

	if errno != 0 {
		return fmt.Errorf("set I2C slave address 0x%02X: %w", addr, errno)
	}

	return nil
}
