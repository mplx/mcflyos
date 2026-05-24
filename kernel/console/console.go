// Package console wraps the VGA + keyboard pair into a basic
// line-buffered terminal: Print* helpers for output, ReadLine for input.
//
// All buffers are fixed-size to avoid heap traffic under TinyGo's
// `gc: leaking` allocator.
package console

import (
	"mcfly/kernel/kbd"
	"mcfly/kernel/vga"
)

const MaxLine = 128

// Print writes s.
//
//go:nosplit
func Print(s string) { vga.WriteString(s) }

// Println writes s followed by a newline.
//
//go:nosplit
func Println(s string) {
	vga.WriteString(s)
	vga.WriteByte('\n')
}

// PrintBytes writes b.
//
//go:nosplit
func PrintBytes(b []byte) { vga.WriteBytes(b) }

// WriteByte writes one byte.
//
//go:nosplit
func WriteByte(b byte) { vga.WriteByte(b) }

// PrintUint writes a decimal integer.
//
//go:nosplit
func PrintUint(v uint32) { vga.WriteUint(v) }

// PrintHex writes 0x followed by 8 hex digits.
//
//go:nosplit
func PrintHex(v uint32) { vga.WriteHex(v) }

// ReadLine reads a line from the keyboard into buf, echoing as the user
// types. It returns the slice of buf containing the entered bytes
// (newline excluded). Lines longer than buf are truncated.
//
//go:nosplit
func ReadLine(buf []byte) []byte {
	n := 0
	for {
		c := kbd.PollByte()
		switch c {
		case '\n':
			vga.WriteByte('\n')
			return buf[:n]
		case '\b':
			if n > 0 {
				n--
				vga.WriteByte('\b')
			}
		default:
			if n < len(buf) && c >= 0x20 && c < 0x7F {
				buf[n] = c
				n++
				vga.WriteByte(c)
			}
		}
	}
}
