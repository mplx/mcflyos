// McFly OS kernel entrypoint.
//
// Control arrives here from boot.s via the exported `kmain` symbol. We
// initialise the console, snapshot the multiboot info pointer for the
// `mem` builtin, and hand off to the shell REPL (which never returns).
package main

import (
	_ "unsafe" // for go:linkname

	"mcfly/kernel/port"
	"mcfly/kernel/serial"
	"mcfly/kernel/vga"
	"mcfly/shell"
)

// boot.s saves the multiboot magic + info pointer into .data. We read
// them back through asm accessors because TinyGo's optimiser otherwise
// considers Go-side aliases permanently zero (no Go code writes to them).
//
//go:linkname getMbMagic mcfly_get_mb_magic
func getMbMagic() uint32

//go:linkname getMbInfoPtr mcfly_get_mb_info_ptr
func getMbInfoPtr() uint32

// main is unused — boot.s jumps to kmain directly. TinyGo still requires
// the symbol to exist on a `package main` build.
func main() {}

//export kmain
//go:nosplit
func kmain() {
	serial.Init()
	vga.Init()
	vga.MirrorToSerial = true

	mbMagic := getMbMagic()
	shell.MultibootInfo = uintptr(getMbInfoPtr())
	if mbMagic != 0x2BADB002 {
		vga.SetColor(vga.Yellow, vga.Black)
		vga.WriteString("warning: multiboot magic mismatch (")
		vga.WriteHex(mbMagic)
		vga.WriteString(") - some features disabled\n")
		vga.SetColor(vga.LightGrey, vga.Black)
	}

	serial.WriteString("kmain: entering shell\n")
	shell.Run()
	// shell.Run never returns; if it does, halt.
	port.Cli()
	for {
		port.Hlt()
	}
}
