// Runtime hooks: TinyGo's runtime package declares a handful of "extern"
// functions that the target is expected to provide (putchar/getchar/abort/
// ticks/sleepTicks/...). On hosted builds these would be syscalls; on a
// bare-metal target like McFly OS we supply them ourselves.
//
// The exact symbol list and signatures shift slightly between TinyGo
// releases. If a build fails with "undefined reference to runtime.xxx",
// add a matching stub here.

package main

import (
	"unsafe"

	"mcfly/kernel/kbd"
	"mcfly/kernel/port"
	"mcfly/kernel/vga"
)

// timeUnit matches TinyGo's runtime.timeUnit (int64 nanoseconds-ish).
type timeUnit = int64

//go:linkname putchar runtime.putchar
//go:nosplit
func putchar(c byte) { vga.WriteByte(c) }

//go:linkname getchar runtime.getchar
//go:nosplit
func getchar() byte { return kbd.PollByte() }

//go:linkname buffered runtime.buffered
//go:nosplit
func buffered() int {
	if kbd.HasByte() {
		return 1
	}
	return 0
}

//go:linkname exit runtime.exit
//go:nosplit
func exit(code int) {
	port.Cli()
	for {
		port.Hlt()
	}
}

//go:linkname tinyAbort runtime.abort
//go:nosplit
func tinyAbort() {
	vga.SetColor(vga.White, vga.Red)
	vga.WriteString("\n*** McFly OS halted ***\n")
	port.Cli()
	for {
		port.Hlt()
	}
}

//go:linkname ticks runtime.ticks
//go:nosplit
func ticks() timeUnit { return 0 }

//go:linkname sleepTicks runtime.sleepTicks
//go:nosplit
func sleepTicks(d timeUnit) {
	// No real timer wired up in v1 — busy-wait a small amount per "tick".
	for i := timeUnit(0); i < d; i++ {
		port.IOWait()
	}
}

//go:linkname nanotime runtime.nanotime
//go:nosplit
func nanotime() int64 { return 0 }

//go:linkname monotime runtime.monotime
//go:nosplit
func monotime() uint64 { return 0 }

// C-symbol stubs pulled in by TinyGo's "linux" runtime files. We link
// them to Go functions of our own so the kernel doesn't drag in libc.

//go:linkname abortC abort
//go:nosplit
func abortC() {
	vga.SetColor(vga.White, vga.Red)
	vga.WriteString("\n*** abort() ***\n")
	port.Cli()
	for {
		port.Hlt()
	}
}

// write(fd, buf, count) — only used by runtime.printstring / printptr etc.
// We route every fd to the VGA console.
//
//go:linkname writeC write
//go:nosplit
func writeC(fd int32, buf *byte, count int32) int32 {
	p := (*[1 << 20]byte)(unsafe.Pointer(buf))
	for i := int32(0); i < count; i++ {
		vga.WriteByte(p[i])
	}
	return count
}
