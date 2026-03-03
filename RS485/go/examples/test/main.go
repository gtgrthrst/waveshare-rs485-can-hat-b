// test — RS485 dual-channel loopback test (equivalent to RS485/python/examples/test.py)
//
// Requires CH1 (/dev/ttySC0) and CH2 (/dev/ttySC1) to be physically connected
// (RS485 A/B terminals wired together).
//
// Alternately sends from CH1→CH2 and CH2→CH1, verifying the received data matches.
//
// Run: sudo ./test
package main

import (
	"fmt"
	"log"
	"time"

	"waveshare/rs485/pkg/rs485"
)

func main() {
	ch1, err := rs485.Open("/dev/ttySC0", 115200, 27) // TXDEN_1 = GPIO 27
	if err != nil {
		log.Fatal("open CH1:", err)
	}
	defer ch1.Close()

	ch2, err := rs485.Open("/dev/ttySC1", 115200, 22) // TXDEN_2 = GPIO 22
	if err != nil {
		log.Fatal("open CH2:", err)
	}
	defer ch2.Close()

	data1 := "waveshare_2_CH_RS485_HAT_1to2\r\n"
	data2 := "waveshare_2_CH_RS485_HAT_2to1\r\n"

	for {
		// CH1 sends → CH2 receives
		ch1.SendString(data1)
		recv1, _ := ch2.ReadString(len(data1))
		if recv1 == data1 {
			fmt.Println("Channel 1 send channel 2 received successfully")
			fmt.Print(recv1)
		}

		// CH2 sends → CH1 receives
		ch2.SendString(data2)
		recv2, _ := ch1.ReadString(len(data2))
		if recv2 == data2 {
			fmt.Println("Channel 2 send channel 1 received successfully")
			fmt.Print(recv2)
		}

		fmt.Println()
		time.Sleep(1 * time.Second)
	}
}
