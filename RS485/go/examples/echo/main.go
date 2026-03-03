// echo — RS485 echo example (equivalent to RS485/python/examples/main.py and RS485/c/examples/main.c)
//
// On startup, sends a greeting string via RS485 Channel 1.
// Then enters a loop: reads bytes one at a time, and when a newline is
// received it prints the line and echoes it back over RS485.
//
// Run: sudo ./echo
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"waveshare/rs485/pkg/rs485"
)

const (
	device   = "/dev/ttySC0"
	txden    = 27 // GPIO BCM 27 — TXDEN_1
	baudrate = 115200
)

func main() {
	port, err := rs485.Open(device, baudrate, txden)
	if err != nil {
		log.Fatal(err)
	}
	defer port.Close()

	// Ctrl+C / SIGTERM: close port so ReadByte() unblocks and main loop exits
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Println("\nProgram stopped")
		port.Close()
	}()

	// Send greeting
	if err := port.SendString("Waveshare RS485 CAN HAT B\r\n"); err != nil {
		log.Fatal("send greeting:", err)
	}

	// Echo loop: collect bytes until '\n', then echo.
	// Break on any error (including port closed on shutdown).
	var buf []byte
	for {
		b, err := port.ReadByte()
		if err != nil {
			break
		}
		buf = append(buf, b)
		if b == '\n' {
			fmt.Printf("%s", buf)
			port.Send(buf)
			buf = buf[:0]
		}
	}
}
