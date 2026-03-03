# Waveshare RS485 CAN HAT B — Go Implementation

RS485 and CAN examples for the [Waveshare RS485 CAN HAT B](https://www.waveshare.com/rs485-can-hat-b.htm) on Raspberry Pi, with a full **Go language** implementation for the RS485 interface.

## Hardware

| Item | Detail |
|------|--------|
| Board | Waveshare RS485 CAN HAT B |
| Host | Raspberry Pi 4 Model B |
| RS485 chip | SC16IS752 (dual UART → `/dev/ttySC0`, `/dev/ttySC1`) |
| CAN chip | MCP2515 (SPI → `can0`) |
| TXDEN_1 | BCM GPIO 27 — CH1 direction control |
| TXDEN_2 | BCM GPIO 22 — CH2 direction control |

## Repository Structure

```
├── CAN/
│   ├── python/          # python-can send / receive
│   └── wiringPi/        # C SocketCAN send / receive
└── RS485/
    ├── c/               # C implementation (Waveshare original)
    ├── python/          # Python implementation (Waveshare original)
    └── go/              # Go implementation (this project)
        ├── go.mod
        ├── pkg/
        │   ├── gpio/    # sysfs GPIO direction control
        │   └── rs485/   # RS485 serial port wrapper
        └── examples/
            ├── echo/    # CH1 echo server
            ├── test/    # dual-channel loopback test
            └── ch2send/ # CH2 interactive sender
```

## Raspberry Pi Setup

### Enable SC16IS752 UART (RS485)

Add to `/boot/firmware/config.txt`:

```
dtoverlay=sc16is752-spi1,int_pin=24
```

### Enable MCP2515 CAN

Add to `/boot/firmware/config.txt`:

```
dtparam=spi=on
dtoverlay=mcp2515-can0,oscillator=8000000,interrupt=25,spimaxfrequency=1000000
```

Reboot after editing.

---

## RS485 Go Implementation

### Prerequisites

```bash
sudo apt-get install golang-go
```

### Build

```bash
cd RS485/go
go mod tidy
go build -o echo_demo   ./examples/echo/
go build -o test_demo   ./examples/test/
go build -o ch2send_demo ./examples/ch2send/
```

### Examples

#### 1. Echo Server (CH1)

Sends a greeting on startup, then echoes every line received back to the sender.

```bash
sudo ./echo_demo
```

#### 2. Dual-Channel Loopback Test

Requires CH1 A/B wired to CH2 A/B. Alternately sends from CH1→CH2 and CH2→CH1, verifying data integrity each round.

```bash
sudo ./test_demo
```

Expected output:
```
Channel 1 send channel 2 received successfully
waveshare_2_CH_RS485_HAT_1to2
Channel 2 send channel 1 received successfully
waveshare_2_CH_RS485_HAT_2to1
```

#### 3. CH2 Interactive Sender

Run alongside `echo_demo`. Type messages in the terminal; CH2 sends them, receives the CH1 echo, and displays both.

```bash
# Terminal 1
sudo ./echo_demo

# Terminal 2
sudo ./ch2send_demo
```

Expected output:
```
[CH2 received greeting]: Waveshare RS485 CAN HAT B
輸入文字後按 Enter 發送（Ctrl+C 結束）：
> Hello from CH2
[CH2 send]   : Hello from CH2
[CH2 got echo]: Hello from CH2
```

---

## Package Design

### `pkg/gpio` — sysfs GPIO

Controls RS485 direction-enable pins via `/sys/class/gpio/`.

On Raspberry Pi with kernel 6.x the BCM GPIO chip base is no longer 0 (it is 512 on RPi 4 with kernel 6.12). The package auto-detects the correct offset by scanning for the `pinctrl-bcm271x` chip label.

```go
gpio.Setup(27)        // export + set as output
gpio.Write(27, gpio.Low)   // TX mode
gpio.Write(27, gpio.High)  // RX mode (default)
gpio.Cleanup(27)      // unexport
```

### `pkg/rs485` — RS485 Port

Wraps `go.bug.st/serial` with automatic GPIO direction switching.

```go
port, err := rs485.Open("/dev/ttySC0", 115200, 27)
defer port.Close()

port.SendString("hello\r\n")   // GPIO LOW → write → wait 5ms → GPIO HIGH
b, err := port.ReadByte()
s, err := port.ReadString(32)
```

RS485 direction logic:

```
GPIO LOW  → TX mode  (transmit)
GPIO HIGH → RX mode  (receive, default)
```

---

## RS485 vs Original Python/C — Equivalence Table

| Go | Python (`config.py`) | C (`DEV_Config.c`) |
|----|----------------------|--------------------|
| `gpio.Setup(pin)` | `GPIO.setup()` | `SYSFS_GPIO_Export()` + `SYSFS_GPIO_Direction()` |
| `gpio.Write(pin, Low)` | `GPIO.output(TXDEN, LOW)` | `DEV_Digital_Write(TXDEN, 0)` |
| `rs485.Open(dev, baud, pin)` | `config.config(dev=...)` | `DEV_UART_Init()` |
| `port.SendString(s)` | `ser.Uart_SendString(s)` | `UART_Write_nByte()` |
| `port.ReadByte()` | `ser.Uart_ReceiveByte()` | `UART_Read_Byte()` |

---

## Tested Environment

| Item | Version |
|------|---------|
| Hardware | Raspberry Pi 4 Model B Rev 1.5 |
| OS | Raspberry Pi OS (64-bit) |
| Kernel | 6.12.62+rpt-rpi-v8 |
| Go | 1.24 |
| `go.bug.st/serial` | v1.6.2 |
