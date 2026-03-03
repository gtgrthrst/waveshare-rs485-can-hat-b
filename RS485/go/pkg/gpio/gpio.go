// Package gpio provides sysfs-based GPIO control for Raspberry Pi.
// It mirrors the sysfs_gpio.c used in the Waveshare RS485 CAN HAT B driver.
//
// On newer kernels (6.x+), the BCM GPIO chip is no longer at base 0;
// it uses a dynamic offset (e.g. 512 on RPi 4 with kernel 6.12).
// bcmBase() auto-detects this offset by scanning for the pinctrl-bcm271x chip.
package gpio

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	High = 1
	Low  = 0
	Out  = "out"
	In   = "in"
)

// bcmBase returns the sysfs base offset for the BCM GPIO chip.
// Falls back to 0 if detection fails (older kernels where base is 0).
func bcmBase() int {
	chips, _ := filepath.Glob("/sys/class/gpio/gpiochip*")
	for _, chip := range chips {
		label, err := os.ReadFile(chip + "/label")
		if err != nil {
			continue
		}
		if strings.HasPrefix(string(label), "pinctrl-bcm") {
			base, err := os.ReadFile(chip + "/base")
			if err != nil {
				continue
			}
			n, err := strconv.Atoi(strings.TrimSpace(string(base)))
			if err == nil {
				return n
			}
		}
	}
	return 0
}

// sysfsPin converts a BCM pin number to the sysfs pin number.
func sysfsPin(bcm int) int {
	return bcmBase() + bcm
}

// Setup exports the GPIO pin and configures it as an output.
// pin is the BCM GPIO number (e.g. 27).
// If the pin is already exported, the export step is silently ignored.
func Setup(pin int) error {
	sp := sysfsPin(pin)

	f, err := os.OpenFile("/sys/class/gpio/export", os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("gpio: open export: %w", err)
	}
	fmt.Fprintf(f, "%d", sp)
	f.Close()

	path := fmt.Sprintf("/sys/class/gpio/gpio%d/direction", sp)
	df, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("gpio: set direction BCM%d (sysfs%d): %w", pin, sp, err)
	}
	defer df.Close()
	_, err = df.WriteString(Out)
	return err
}

// Cleanup unexports the GPIO pin, releasing the kernel resource.
// pin is the BCM GPIO number.
func Cleanup(pin int) {
	f, err := os.OpenFile("/sys/class/gpio/unexport", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%d", sysfsPin(pin))
}

// Write sets the GPIO pin to High (1) or Low (0).
// pin is the BCM GPIO number.
func Write(pin, value int) error {
	path := fmt.Sprintf("/sys/class/gpio/gpio%d/value", sysfsPin(pin))
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("gpio: write BCM%d: %w", pin, err)
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%d", value)
	return err
}
