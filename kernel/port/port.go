// Package port wraps x86 port I/O and CPU control primitives implemented
// in boot/portio.s. The actual instructions live in assembly because Go
// has no inline assembler.
package port

import _ "unsafe" // for go:linkname

//go:linkname outbAsm mcfly_outb
func outbAsm(port uint16, val uint8)

//go:linkname inbAsm mcfly_inb
func inbAsm(port uint16) uint8

//go:linkname outwAsm mcfly_outw
func outwAsm(port uint16, val uint16)

//go:linkname inwAsm mcfly_inw
func inwAsm(port uint16) uint16

//go:linkname hltAsm mcfly_hlt
func hltAsm()

//go:linkname cliAsm mcfly_cli
func cliAsm()

//go:linkname stiAsm mcfly_sti
func stiAsm()

//go:linkname ioWaitAsm mcfly_io_wait
func ioWaitAsm()

// Outb writes an 8-bit value to the given x86 I/O port.
//
//go:nosplit
func Outb(p uint16, v uint8) { outbAsm(p, v) }

// Inb reads an 8-bit value from the given x86 I/O port.
//
//go:nosplit
func Inb(p uint16) uint8 { return inbAsm(p) }

// Outw writes a 16-bit value to the given x86 I/O port.
//
//go:nosplit
func Outw(p uint16, v uint16) { outwAsm(p, v) }

// Inw reads a 16-bit value from the given x86 I/O port.
//
//go:nosplit
func Inw(p uint16) uint16 { return inwAsm(p) }

// Hlt halts the CPU until the next interrupt.
//
//go:nosplit
func Hlt() { hltAsm() }

// Cli disables maskable interrupts.
//
//go:nosplit
func Cli() { cliAsm() }

// Sti enables maskable interrupts.
//
//go:nosplit
func Sti() { stiAsm() }

// IOWait gives slow legacy devices (e.g. the PIC) a beat to settle.
//
//go:nosplit
func IOWait() { ioWaitAsm() }
