# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

McFly OS — a minimal 32-bit x86 hobby kernel written in Go (compiled with
TinyGo), booted from GRUB via multiboot1 into QEMU or VirtualBox. v1
provides VGA text-mode console, polled PS/2 keyboard, COM1 serial, a
read-only in-memory FS, and a small shell (`help`, `echo`, `ver`,
`clear`, `mem`, `halt`, `ls`, `cat`/`type`).

User-visible strings say "**McFly OS**". Filenames, Go packages, and the
module path stay lowercase `mcfly`.

## Common commands

```
make iso          # full pipeline: codegen → tinygo → manual link → ISO
make run          # qemu with default display
make run-serial   # qemu, serial mirrored to host terminal (preferred when no display)
make run-debug    # qemu with curses + fault logs at mcfly.{serial,qemu}.log
make generate     # regenerate kernel/memfs/files_gen.go from content/
make clean
make check-tools  # report missing host prereqs
```

The kernel mirrors VGA output to COM1 (`vga.MirrorToSerial = true` in
`kernel/main.go`), and accepts input from serial too (`kernel/kbd/kbd.go`
falls back to `serial.ReadByte` when the PS/2 buffer is empty). That
means `make run-serial` is a real interactive shell, not just a log.

When verifying behaviour from a script (no display), drive QEMU via the
monitor: `pmemsave 0xb8000 4000 "/tmp/vga.bin"` dumps the text buffer
(decode 2 bytes per cell: char, attr), `sendkey <name>` injects PS/2
events (e.g. `ret`, `spc`, `dot`, `shift-x`).

## Architecture — the boot path

`boot/boot.s` → Go `kmain` → `shell.Run`. Concretely:

1. `boot/boot.s` provides the multiboot1 header (in `.multiboot`
   section), `_start` (entry per linker script), and saves GRUB's `eax`
   (magic) + `ebx` (info ptr) into globals `mb_magic` / `mb_info_ptr` in
   `.data`. It then zeroes BSS, **enables SSE in CR0/CR4**, and calls
   `kmain`.
2. `kernel/main.go` is `package main`. `kmain` is `//export`-ed so the
   asm can call it. It initialises serial + VGA, reads the multiboot
   values via asm accessors (see below), and hands off to `shell.Run`.
3. `kernel/runtime_hooks.go` supplies the TinyGo runtime extern symbols
   (`runtime.putchar`, `getchar`, `abort`, `ticks`, `sleepTicks`, plus
   the C-level `abort` and `write` that `goos: linux`'s
   `runtime_unix.go` references). Touch this when bumping TinyGo —
   undefined-reference errors at link time usually mean a hook signature
   drifted.

`boot/linker.ld` anchors `.multiboot` first at 1 MiB and reserves
`__bss_start`/`__bss_end` plus a 4 MiB `__heap_start`/`__heap_end`
region for TinyGo's leaking allocator. Don't remove the heap reservation
or the GC silently breaks.

## Architecture — the build pipeline (the genuinely weird part)

TinyGo 0.41 has no native i386 bare-metal target, and three of the
mechanisms that *look* like they'd help us **don't**:

- `extra-files` in target JSON is string-concatenated with the TinyGo
  install dir — paths outside `/usr/lib/tinygo` are unreachable.
- `tinygo build -ldflags` is Go-link-tool ldflags (`-X foo=bar`), not
  raw linker flags. The target JSON's `ldflags` array IS raw lld args.
- `ld.lld` is linked into TinyGo as a Go library, not exec'd. A
  PATH-shadow wrapper named `ld.lld` is never invoked. The `linker`
  field in the target JSON only accepts the literal strings `"ld.lld"`
  or `"wasm-ld"`.

So the build goes through `tools/build-kernel.sh`:

1. `make` materialises `targets/i386-mcfly.json` from
   `targets/i386-mcfly.json.in` by sed-substituting `@ROOT@` for the
   absolute project path (TinyGo invokes the linker from a tmpdir, so
   relative paths in `ldflags` don't resolve).
2. `as --32` assembles `boot/boot.s` and `boot/portio.s` → `.o`. Use the
   explicit recipes in the Makefile, not pattern rules — Make's
   built-in `%.o:%.s` doesn't pass `--32`.
3. `tools/build-kernel.sh` runs `tinygo build -work -x …` to capture
   (a) the work directory `/tmp/tinygoNNNN/`, where TinyGo leaves
   `main.o` as LLVM bitcode, and (b) the link command TinyGo would have
   used. The script substitutes the output path, appends `boot.o` +
   `portio.o`, and invokes system `ld.lld` ourselves with everything
   wired up. The system lld accepts the bitcode via LTO.

If TinyGo emits new symbols or changes its link line format, this is
where to adjust.

## Coding constraints (non-obvious; we hit each of these in v1)

- **Don't read asm-set globals via Go `var` + `//go:linkname`.** The
  optimiser treats them as permanently zero-initialised (no Go code
  writes them, so Go semantics say they're zero). Even
  `unsafe.Pointer(&aliasedByte)` gets constant-folded. The reliable
  pattern is a pure-asm accessor function — see `mcfly_get_mb_magic` /
  `mcfly_get_mb_info_ptr` in `boot/portio.s`, exposed to Go via
  `//go:linkname getMbMagic mcfly_get_mb_magic; func getMbMagic() uint32`.
- **SSE must be enabled before any Go code runs.** TinyGo's LLVM
  backend emits `xorps`/`movaps` for stack zeroing regardless of
  `features` or `cflags`. `boot/boot.s` clears `CR0.EM`, sets `CR0.MP`,
  and sets `CR4.OSFXSR | CR4.OSXMMEXCPT` before `call kmain`. **Do not
  remove that block** — without it, the first stack-zeroing function
  triple-faults.
- **Each loop iteration needs an LLVM-visible side effect.** TinyGo +
  ThinLTO replaces infinite loops that LLVM considers effect-free with
  a trap (LLVM's UB rule for infinite loops). Calls to asm-defined port
  I/O can get inlined and lose their opacity. Either write to VGA each
  iteration or call `port.IOWait()`.
- **Avoid `append` + `string([]byte)` on the shell hot path.** With
  `gc: leaking` the heap allocation can confuse the optimiser into
  DCE-ing the entire post-allocation code path and substituting
  `runtime.slicePanic`. The current `shell` package works on `[]byte`
  end-to-end for this reason — don't "tidy" it by reintroducing
  string allocation.
- **`//go:nosplit` everywhere in kernel code.** TinyGo otherwise
  inserts stack-grow trampolines that depend on a Go runtime we don't
  have. Keep this on all kernel functions.

## Generated files

- `kernel/memfs/files_gen.go` — committed for convenience but is
  generated. `make generate` (or any `make iso`) rebuilds it from
  whatever's under `content/`. Don't hand-edit it.
- `targets/i386-mcfly.json` — generated from `…json.in` at build time.
  Edit the template, not the materialised file.

## Debugging recipes

- **Triple fault, blank screen.** Run with
  `-d cpu_reset,guest_errors,int -D /tmp/qemu.log` and look at the
  faulting EIP. Then `objdump -d kernel.elf | awk '/<symbol>/,...'` to
  find what's there. Common causes: SSE block removed, an asm-defined
  function returning garbage (check the asm cdecl convention), or
  unhandled `int3` from the DCE-to-trap pattern (see coding constraints).
- **"runtime error at 0x….: slice out of range".** TinyGo DCE'd a code
  path and replaced it with a panic. Inspect the panic address with
  `objdump -d kernel.elf` and trace back — almost always introduced by
  a new allocation in the shell loop.
- **VirtualBox-specific.** Disable EFI (Settings → System → Motherboard
  → uncheck "Enable EFI"), keep graphics controller on VBoxVGA. The ISO
  is BIOS-only by design (`grub-mkrescue -d /usr/lib/grub/i386-pc`)
  because EFI doesn't guarantee text-mode VGA at 0xB8000.
