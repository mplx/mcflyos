// Package vga drives the legacy 80x25 VGA text-mode console at 0xB8000.
//
// Each cell is two bytes: low byte is the character, high byte is the
// attribute (foreground in low nibble, background in high nibble).
package vga

import (
	"unsafe"

	"mcfly/kernel/port"
	"mcfly/kernel/serial"
)

// MirrorToSerial, if true, sends every byte written to VGA out COM1 too.
// Set this from kmain when running under -serial stdio so the host's
// terminal becomes a usable console.
var MirrorToSerial = false

const (
	Width  = 80
	Height = 25

	bufferAddr = 0xB8000

	crtcIndex = 0x3D4
	crtcData  = 0x3D5
)

// Color constants for attribute bytes.
const (
	Black        uint8 = 0
	Blue         uint8 = 1
	Green        uint8 = 2
	Cyan         uint8 = 3
	Red          uint8 = 4
	Magenta      uint8 = 5
	Brown        uint8 = 6
	LightGrey    uint8 = 7
	DarkGrey     uint8 = 8
	LightBlue    uint8 = 9
	LightGreen   uint8 = 10
	LightCyan    uint8 = 11
	LightRed     uint8 = 12
	LightMagenta uint8 = 13
	Yellow       uint8 = 14
	White        uint8 = 15
)

var (
	buffer = (*[Width * Height]uint16)(unsafe.Pointer(uintptr(bufferAddr)))
	row    int
	col    int
	attr   = Attr(LightGrey, Black)
)

// Attr packs a foreground+background pair into a VGA attribute byte.
func Attr(fg, bg uint8) uint8 { return (bg << 4) | (fg & 0x0F) }

// SetColor changes the attribute used for subsequent writes.
//
//go:nosplit
func SetColor(fg, bg uint8) { attr = Attr(fg, bg) }

// Clear blanks the screen and parks the cursor at (0,0).
//
//go:nosplit
func Clear() {
	blank := uint16(' ') | (uint16(attr) << 8)
	for i := 0; i < Width*Height; i++ {
		buffer[i] = blank
	}
	row, col = 0, 0
	updateHWCursor()
}

// WriteByte writes one character, interpreting \n, \r, \b, and \t.
//
//go:nosplit
func WriteByte(b byte) {
	if MirrorToSerial {
		switch b {
		case '\n':
			serial.WriteByte('\r')
			serial.WriteByte('\n')
		case '\b':
			// VT100: cursor left, write space, cursor left again.
			serial.WriteByte('\b')
			serial.WriteByte(' ')
			serial.WriteByte('\b')
		default:
			serial.WriteByte(b)
		}
	}
	switch b {
	case '\n':
		col = 0
		row++
	case '\r':
		col = 0
	case '\b':
		if col > 0 {
			col--
			buffer[row*Width+col] = uint16(' ') | (uint16(attr) << 8)
		}
	case '\t':
		// Tabs expand to next multiple of 8.
		next := (col + 8) &^ 7
		for col < next && col < Width {
			buffer[row*Width+col] = uint16(' ') | (uint16(attr) << 8)
			col++
		}
	default:
		buffer[row*Width+col] = uint16(b) | (uint16(attr) << 8)
		col++
	}

	if col >= Width {
		col = 0
		row++
	}
	if row >= Height {
		scroll()
	}
	updateHWCursor()
}

// WriteString writes every byte of s.
//
//go:nosplit
func WriteString(s string) {
	for i := 0; i < len(s); i++ {
		WriteByte(s[i])
	}
}

// WriteBytes writes b as-is.
//
//go:nosplit
func WriteBytes(b []byte) {
	for i := 0; i < len(b); i++ {
		WriteByte(b[i])
	}
}

// WriteUint prints v in decimal.
//
//go:nosplit
func WriteUint(v uint32) {
	if v == 0 {
		WriteByte('0')
		return
	}
	var buf [10]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	WriteBytes(buf[i:])
}

// WriteHex prints v as 0x... with eight hex digits.
//
//go:nosplit
func WriteHex(v uint32) {
	const digits = "0123456789ABCDEF"
	WriteString("0x")
	for shift := 28; shift >= 0; shift -= 4 {
		WriteByte(digits[(v>>uint(shift))&0xF])
	}
}

//go:nosplit
func scroll() {
	for i := 0; i < Width*(Height-1); i++ {
		buffer[i] = buffer[i+Width]
	}
	blank := uint16(' ') | (uint16(attr) << 8)
	for i := Width * (Height - 1); i < Width*Height; i++ {
		buffer[i] = blank
	}
	row = Height - 1
}

//go:nosplit
func updateHWCursor() {
	pos := uint16(row*Width + col)
	port.Outb(crtcIndex, 0x0F)
	port.Outb(crtcData, uint8(pos&0xFF))
	port.Outb(crtcIndex, 0x0E)
	port.Outb(crtcData, uint8((pos>>8)&0xFF))
}

// Init clears the screen with the default attribute.
//
//go:nosplit
func Init() {
	attr = Attr(LightGrey, Black)
	Clear()
}
