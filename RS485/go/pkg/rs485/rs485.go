// Package rs485 wraps a serial port with RS485 half-duplex direction control.
//
// RS485 is half-duplex: only one side can transmit at a time.
// The Waveshare HAT B uses GPIO pins to switch direction:
//
//	TXDEN_1 = GPIO 27  (Channel 1, /dev/ttySC0)
//	TXDEN_2 = GPIO 22  (Channel 2, /dev/ttySC1)
//
//	GPIO LOW  → TX mode (transmit)
//	GPIO HIGH → RX mode (receive, default)
package rs485

import (
	"fmt"
	"time"

	"go.bug.st/serial"
	"waveshare/rs485/pkg/gpio"
)

// Port is an RS485 serial port with GPIO-based direction control.
type Port struct {
	port  serial.Port
	txden int // BCM GPIO pin number for TX-direction-enable
}

// Open opens the serial device at the given baud rate and sets up the
// direction-control GPIO pin. The port starts in RX mode (GPIO HIGH).
func Open(dev string, baudrate, txden int) (*Port, error) {
	if err := gpio.Setup(txden); err != nil {
		return nil, fmt.Errorf("rs485: gpio setup: %w", err)
	}
	// Default to receive mode
	if err := gpio.Write(txden, gpio.High); err != nil {
		return nil, fmt.Errorf("rs485: gpio init high: %w", err)
	}

	mode := &serial.Mode{
		BaudRate: baudrate,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}
	p, err := serial.Open(dev, mode)
	if err != nil {
		gpio.Cleanup(txden)
		return nil, fmt.Errorf("rs485: open %s: %w", dev, err)
	}
	return &Port{port: p, txden: txden}, nil
}

// Close closes the serial port and releases the GPIO pin.
func (p *Port) Close() {
	p.port.Close()
	gpio.Cleanup(p.txden)
}

// Send transmits data over RS485.
// It switches to TX mode, writes the data, waits for the UART FIFO to drain,
// then switches back to RX mode — matching the Python/C examples.
func (p *Port) Send(data []byte) error {
	if err := gpio.Write(p.txden, gpio.Low); err != nil { // TX mode
		return err
	}
	_, err := p.port.Write(data)
	time.Sleep(5 * time.Millisecond) // Wait for transmission to complete
	gpio.Write(p.txden, gpio.High)   // RX mode
	return err
}

// SendString transmits a string over RS485.
func (p *Port) SendString(s string) error {
	return p.Send([]byte(s))
}

// ReadByte reads a single byte from the RS485 bus.
func (p *Port) ReadByte() (byte, error) {
	buf := make([]byte, 1)
	_, err := p.port.Read(buf)
	return buf[0], err
}

// ReadString reads exactly n bytes and returns them as a string.
// It loops until all bytes have been received.
func (p *Port) ReadString(n int) (string, error) {
	buf := make([]byte, n)
	total := 0
	for total < n {
		nr, err := p.port.Read(buf[total:])
		total += nr
		if err != nil {
			return string(buf[:total]), err
		}
	}
	return string(buf), nil
}
