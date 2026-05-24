// Package kbd is a minimal PS/2 keyboard driver.
//
// v1 polls the controller's status register (port 0x64) and translates
// scancode set 1 make codes into ASCII bytes. No IRQ wiring yet — see
// the plan's "Known risks / open questions" section.
package kbd

import (
	"mcfly/kernel/port"
	"mcfly/kernel/serial"
)

const (
	dataPort   = 0x60
	statusPort = 0x64

	statusOutputFull = 0x01
)

// Modifier state (only Shift implemented for v1; Caps Lock / Ctrl / Alt left as TODO).
var shiftDown bool

// PollByte blocks until a key produces a printable ASCII byte and returns it.
// It also handles backspace (returns 0x08), newline (returns '\n'), and ignores
// keys with no ASCII mapping.
//
// v1 spins rather than `hlt`-ing because we run with interrupts disabled —
// once an IDT/IRQ path is wired up we can switch to a sleeping wait.
//
//go:nosplit
func PollByte() byte {
	for {
		if b, ok := readScan(); ok {
			return b
		}
		if serial.HasByte() {
			b := serial.ReadByte()
			// xterm sends DEL (0x7F) for backspace; map to our \b.
			if b == 0x7F {
				b = '\b'
			}
			// Some terminals send \r for Enter.
			if b == '\r' {
				b = '\n'
			}
			return b
		}
		port.IOWait()
	}
}

// HasByte reports whether the output buffer has data ready. Used by the
// runtime "buffered" hook so that printing routines can flush stdin-like
// state without blocking.
//
//go:nosplit
func HasByte() bool {
	if port.Inb(statusPort)&statusOutputFull != 0 {
		return true
	}
	return serial.HasByte()
}

// readScan reads one scancode (if any) and returns the corresponding ASCII
// byte. ok=false means "nothing to give caller right now" (no scancode
// available, or a key event that doesn't map to ASCII).
//
//go:nosplit
func readScan() (byte, bool) {
	if port.Inb(statusPort)&statusOutputFull == 0 {
		return 0, false
	}
	sc := port.Inb(dataPort)

	// Break codes have the top bit set. We only care about Shift release.
	if sc&0x80 != 0 {
		released := sc & 0x7F
		if released == 0x2A || released == 0x36 {
			shiftDown = false
		}
		return 0, false
	}

	switch sc {
	case 0x2A, 0x36: // Left / right shift make
		shiftDown = true
		return 0, false
	case 0x1D, 0x38, 0x3A: // Ctrl, Alt, CapsLock — ignored for v1
		return 0, false
	}

	var table *[128]byte
	if shiftDown {
		table = &scanShift
	} else {
		table = &scanLower
	}
	if int(sc) >= len(table) {
		return 0, false
	}
	c := table[sc]
	if c == 0 {
		return 0, false
	}
	return c, true
}

// Scancode set 1 (US QWERTY) lookup tables. 0 means "no ASCII mapping".
//
// Generated from the standard PS/2 set 1 reference. We map the keypad
// digits to their normal digits so a basic shell works on QEMU's default
// translated input.
var scanLower = [128]byte{
	0x00, 0x1B, '1', '2', '3', '4', '5', '6', '7', '8', '9', '0', '-', '=', '\b', '\t',
	'q', 'w', 'e', 'r', 't', 'y', 'u', 'i', 'o', 'p', '[', ']', '\n', 0x00, 'a', 's',
	'd', 'f', 'g', 'h', 'j', 'k', 'l', ';', '\'', '`', 0x00, '\\', 'z', 'x', 'c', 'v',
	'b', 'n', 'm', ',', '.', '/', 0x00, '*', 0x00, ' ', 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, '7', '8', '9', '-', '4', '5', '6', '+', '1',
	'2', '3', '0', '.',
}

var scanShift = [128]byte{
	0x00, 0x1B, '!', '@', '#', '$', '%', '^', '&', '*', '(', ')', '_', '+', '\b', '\t',
	'Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P', '{', '}', '\n', 0x00, 'A', 'S',
	'D', 'F', 'G', 'H', 'J', 'K', 'L', ':', '"', '~', 0x00, '|', 'Z', 'X', 'C', 'V',
	'B', 'N', 'M', '<', '>', '?', 0x00, '*', 0x00, ' ',
}
