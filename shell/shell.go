// Package shell implements McFly OS's tiny interactive command interpreter.
package shell

import (
	"unsafe"

	"mcfly/kernel/console"
	"mcfly/kernel/kbd"
	"mcfly/kernel/memfs"
	"mcfly/kernel/port"
	"mcfly/kernel/vga"
)

const prompt = "mcfly> "

// MultibootInfo is the raw multiboot info pointer that boot.s saved away.
var MultibootInfo uintptr

// Run never returns. Prints the banner and then drops into a REPL.
//
//go:nosplit
func Run() {
	console.Println("McFly OS v0.1 - type 'help' for commands")

	var buf [128]byte
	for {
		console.Print(prompt)
		n := readLine(buf[:])
		if n > 0 {
			runCommand(buf[:n])
		}
		port.IOWait() // keep the loop visibly side-effecting
	}
}

// readLine reads bytes from the keyboard into buf, echoing as the user
// types. Returns the number of bytes received before Enter (excluding
// the newline itself).
//
//go:nosplit
func readLine(buf []byte) int {
	n := 0
	for {
		c := kbd.PollByte()
		switch c {
		case '\n':
			console.WriteByte('\n')
			return n
		case '\b':
			if n > 0 {
				n--
				console.WriteByte('\b')
			}
		default:
			if n < len(buf) && c >= 0x20 && c < 0x7F {
				buf[n] = c
				n++
				console.WriteByte(c)
			}
		}
		port.IOWait()
	}
}

// runCommand parses the first whitespace-separated word and dispatches
// to a builtin. Everything is byte-slice based to avoid touching the GC.
//
//go:nosplit
func runCommand(line []byte) {
	// Find command word [cmdStart, cmdEnd).
	cmdStart := 0
	for cmdStart < len(line) && line[cmdStart] == ' ' {
		cmdStart++
	}
	cmdEnd := cmdStart
	for cmdEnd < len(line) && line[cmdEnd] != ' ' {
		cmdEnd++
	}
	cmd := line[cmdStart:cmdEnd]
	if len(cmd) == 0 {
		return
	}
	// Args = the rest after the next whitespace run.
	argStart := cmdEnd
	for argStart < len(line) && line[argStart] == ' ' {
		argStart++
	}
	args := line[argStart:]

	switch {
	case bytesEqStr(cmd, "help") || bytesEqStr(cmd, "?"):
		cmdHelp()
	case bytesEqStr(cmd, "echo"):
		cmdEcho(args)
	case bytesEqStr(cmd, "ver") || bytesEqStr(cmd, "version"):
		cmdVer()
	case bytesEqStr(cmd, "clear") || bytesEqStr(cmd, "cls"):
		vga.Clear()
	case bytesEqStr(cmd, "halt"):
		cmdHalt()
	case bytesEqStr(cmd, "mem"):
		cmdMem()
	case bytesEqStr(cmd, "ls") || bytesEqStr(cmd, "dir"):
		cmdLs()
	case bytesEqStr(cmd, "cat") || bytesEqStr(cmd, "type"):
		cmdCat(args)
	default:
		console.Print("unknown command: ")
		console.PrintBytes(cmd)
		console.WriteByte('\n')
	}
}

//go:nosplit
func bytesEqStr(b []byte, s string) bool {
	if len(b) != len(s) {
		return false
	}
	for i := 0; i < len(b); i++ {
		if b[i] != s[i] {
			return false
		}
	}
	return true
}

//go:nosplit
func cmdHelp() {
	console.Println("Commands:")
	console.Println("  help            show this list")
	console.Println("  echo <args>     print arguments")
	console.Println("  ver             show version")
	console.Println("  clear           clear the screen")
	console.Println("  mem             show memory size")
	console.Println("  halt            halt the CPU")
	console.Println("  ls              list files")
	console.Println("  cat <file>      print a file (alias: type)")
}

//go:nosplit
func cmdEcho(args []byte) {
	console.PrintBytes(args)
	console.WriteByte('\n')
}

//go:nosplit
func cmdVer() {
	console.Println("McFly OS v0.1 (i386 / TinyGo)")
}

//go:nosplit
func cmdHalt() {
	console.Println("Powering off...")

	// Try ACPI shutdown via the magic ports each emulator exposes.
	// Writing to a port the emulator doesn't recognise is harmless on
	// these architectures — it just becomes a no-op out instruction.
	port.Outw(0x604, 0x2000)  // QEMU (modern, since 2.0)
	port.Outw(0xB004, 0x2000) // QEMU (legacy / Bochs)
	port.Outw(0x4004, 0x3400) // VirtualBox

	// Nothing accepted the shutdown signal — fall back to a CPU halt
	// loop and ask the user to close the VM window.
	console.Println("(emulator did not accept shutdown; close the VM manually)")
	port.Cli()
	for {
		port.Hlt()
	}
}

// Multiboot info layout (subset we care about). Offsets are bytes from
// the structure pointer GRUB hands the kernel.
const (
	mbFlagsOff = 0 // uint32
	mbMemLoOff = 4 // uint32, KiB of lower memory
	mbMemHiOff = 8 // uint32, KiB of upper memory
)

//go:nosplit
func cmdMem() {
	if MultibootInfo == 0 {
		console.Println("mem: no multiboot info available")
		return
	}
	flags := *(*uint32)(unsafe.Pointer(MultibootInfo + mbFlagsOff))
	if flags&0x1 == 0 {
		console.Println("mem: bootloader did not provide memory info")
		return
	}
	lo := *(*uint32)(unsafe.Pointer(MultibootInfo + mbMemLoOff))
	hi := *(*uint32)(unsafe.Pointer(MultibootInfo + mbMemHiOff))
	total := lo + hi
	console.Print("memory: lower=")
	console.PrintUint(lo)
	console.Print(" KiB, upper=")
	console.PrintUint(hi)
	console.Print(" KiB, total=")
	console.PrintUint(total)
	console.Println(" KiB")
}

//go:nosplit
func cmdLs() {
	if len(memfs.Files) == 0 {
		console.Println("(no files)")
		return
	}
	for i := range memfs.Files {
		console.Print("  ")
		console.Print(memfs.Files[i].Name)
		console.Print("  (")
		console.PrintUint(uint32(len(memfs.Files[i].Data)))
		console.Println(" bytes)")
	}
}

//go:nosplit
func cmdCat(name []byte) {
	if len(name) == 0 {
		console.Println("usage: cat <file>")
		return
	}
	// Trim trailing spaces if any.
	end := len(name)
	for end > 0 && name[end-1] == ' ' {
		end--
	}
	target := name[:end]
	for i := range memfs.Files {
		if bytesEqStr(target, memfs.Files[i].Name) {
			console.PrintBytes(memfs.Files[i].Data)
			return
		}
	}
	console.Print("cat: ")
	console.PrintBytes(target)
	console.Println(": no such file")
}
