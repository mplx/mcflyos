// Package serial drives COM1 (port 0x3F8) at 38400 8N1 — used as a
// debug log channel mirroring everything written to VGA.
package serial

import "mcfly/kernel/port"

const (
	com1     = 0x3F8
	lsrOff   = 5
	thrEmpty = 0x20
	dataReady = 0x01
)

// Init configures COM1 at 38400 8N1, FIFO enabled.
//
//go:nosplit
func Init() {
	port.Outb(com1+1, 0x00) // disable interrupts
	port.Outb(com1+3, 0x80) // enable DLAB
	port.Outb(com1+0, 0x03) // divisor low: 38400 = 115200/3
	port.Outb(com1+1, 0x00) // divisor high
	port.Outb(com1+3, 0x03) // 8N1, DLAB off
	port.Outb(com1+2, 0xC7) // FIFO enable, clear, 14-byte threshold
	port.Outb(com1+4, 0x0B) // OUT2 + RTS + DTR
}

//go:nosplit
func WriteByte(b byte) {
	for port.Inb(com1+lsrOff)&thrEmpty == 0 {
	}
	port.Outb(com1, b)
}

//go:nosplit
func WriteString(s string) {
	for i := 0; i < len(s); i++ {
		WriteByte(s[i])
	}
}

//go:nosplit
func WriteHex(v uint32) {
	const digits = "0123456789ABCDEF"
	WriteString("0x")
	for shift := 28; shift >= 0; shift -= 4 {
		WriteByte(digits[(v>>uint(shift))&0xF])
	}
}

// HasByte reports whether an input byte is ready on COM1.
//
//go:nosplit
func HasByte() bool {
	return port.Inb(com1+lsrOff)&dataReady != 0
}

// ReadByte returns the next received byte. Blocks (busy-waits) until one
// arrives. Use HasByte() to peek non-blocking.
//
//go:nosplit
func ReadByte() byte {
	for port.Inb(com1+lsrOff)&dataReady == 0 {
		port.IOWait()
	}
	return port.Inb(com1)
}
