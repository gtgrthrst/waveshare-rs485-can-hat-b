// ch2send — 從 CH2 傳送資料，接收 CH1 echo server 回傳的結果
//
// 物理接線：CH1 A/B 與 CH2 A/B 互連（loopback）
// 流程：CH2 送出字串 → CH1 echo_demo 收到後 echo 回 → CH2 讀到回傳
//
// Run: sudo ./ch2send
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"

	"waveshare/rs485/pkg/rs485"
)

const (
	device   = "/dev/ttySC1"
	txden    = 22 // GPIO BCM 22 — TXDEN_2
	baudrate = 115200
)

func main() {
	port, err := rs485.Open(device, baudrate, txden)
	if err != nil {
		log.Fatal(err)
	}
	defer port.Close()

	// 等待 echo_demo 完成開機問候的傳送
	time.Sleep(100 * time.Millisecond)

	// 讀取 echo_demo 開機時發送的問候字串（CH1 送出，CH2 會收到）
	greeting, _ := port.ReadString(27) // "Waveshare RS485 CAN HAT B\r\n"
	fmt.Printf("[CH2 received greeting]: %s\n", greeting)

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("輸入文字後按 Enter 發送（Ctrl+C 結束）：")

	for scanner.Scan() {
		line := scanner.Text() + "\r\n"

		// CH2 發送
		fmt.Printf("[CH2 send]   : %s", line)
		if err := port.SendString(line); err != nil {
			log.Printf("send error: %v", err)
			continue
		}

		// 讀回 CH1 echo 回來的資料
		echo, err := port.ReadString(len(line))
		if err != nil {
			log.Printf("read echo error: %v", err)
			continue
		}
		fmt.Printf("[CH2 got echo]: %s\n", echo)
	}
}
