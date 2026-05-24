# McFly OS

A tiny educational operating system written in Go (TinyGo) for 32-bit
x86. Boots via multiboot1 from GRUB inside QEMU and drops you into a
small command shell — roughly the feature level of MS-DOS 1.x.

## Quickstart

```
make iso
make run         # VGA window
make run-serial  # mirror to host terminal for debugging
```

Once booted:

```
McFly OS v0.1 - type 'help' for commands
mcfly> help
mcfly> ls
mcfly> cat readme.txt
mcfly> ver
mcfly> halt
```

## Toolchain prerequisites

This project uses TinyGo with a **custom bare-metal i386 target** plus
hand-rolled boot assembly. Install (ArchLinux):

```
sudo pacman -S go qemu-system-x86 grub xorriso lld
yay -S tinygo-bin
```

Verify with `make check-tools`.

## Repository layout

```
boot/        multiboot1 entry, port I/O shims, linker script
targets/     TinyGo custom target JSON (templated, .in -> .json at build)
kernel/      package main: kmain entrypoint, runtime hooks
kernel/vga/  text-mode console
kernel/kbd/  PS/2 keyboard (polling)
kernel/serial/ COM1 debug output
kernel/port/ x86 port I/O wrappers
kernel/console/ thin layer over vga + kbd
kernel/memfs/   read-only in-memory filesystem (baked at build time)
shell/       REPL + builtins
content/     files baked into memfs at build time
tools/       host-side codegen + custom build orchestrator
```

## How the build is wired

TinyGo 0.41 doesn't ship a stock i386 bare-metal target, and three of
its mechanisms that *look* like they'd help us... don't:

- `extra-files` paths get string-concatenated with the TinyGo install
  dir, so paths outside `/usr/lib/tinygo` are unreachable.
- `tinygo build -ldflags` is Go-link-tool ldflags, not raw lld args.
- `ld.lld` is linked as a Go library inside `tinygo`, not exec'd —
  shadow wrappers in `PATH` are never invoked.

So `tools/build-kernel.sh` does a two-stage build: TinyGo runs with
`-work -x`, we capture the work directory and the link command it
*would* have run, then we manually invoke the system `ld.lld` with our
hand-assembled `boot.o` + `portio.o` appended. The target JSON is a
template (`targets/i386-mcfly.json.in`) — `make` substitutes `@ROOT@`
for the absolute project path because the linker runs from a tmpdir.

## Boot-time SSE hazard

TinyGo's LLVM backend emits SSE instructions (`xorps`/`movaps`) for
stack zeroing even when `features` and `cflags` exclude SSE. Without
the OS opting in via `CR0.EM=0`, `CR0.MP=1`, `CR4.OSFXSR=1`,
`CR4.OSXMMEXCPT=1`, the first such instruction triple-faults. `boot.s`
does this before the call to `kmain`. **Don't remove that block.**

## Coding constraints for kernel code

A few non-obvious rules from getting v1 working:

- **Don't read asm-set globals via Go `var` + `//go:linkname`.** The
  compiler treats the var as zero-initialised and constant-folds. Read
  through `unsafe.Pointer` to an opaque external symbol instead.
- **Keep loop bodies visibly side-effecting.** TinyGo + ThinLTO will
  replace "infinite loop with no LLVM-visible effects" with a trap.
  Each iteration should write to VGA memory or call `port.IOWait()`.
- **Avoid `append` + `string([]byte)` in the shell hot path.** With
  `gc: leaking` the heap allocation can confuse the optimiser into
  DCE-ing the entire post-allocation code path and replacing it with a
  `runtime.slicePanic`. Work on `[]byte` directly; only allocate at
  cold paths if at all.

## Debugging recipe (no GUI)

```
# Boot with serial debug + fault logging:
qemu-system-i386 -cdrom mcfly.iso -m 32 -display none \
    -serial file:/tmp/serial.log -no-reboot -no-shutdown \
    -d cpu_reset,guest_errors -D /tmp/qemu.log

# Dump the VGA framebuffer via the QEMU monitor:
echo 'pmemsave 0xb8000 4000 "/tmp/vga.bin"' | \
    qemu-system-i386 ... -monitor stdio
# Each cell is 2 bytes: [char, attr]; decode with python.

# Send keys without a display: monitor `sendkey <name>` works
# (`ret`, `spc`, `dot`, `shift-x`, etc.).
```

## First-build troubleshooting

If `make iso` fails partway through, expect one of these.

**1. "unknown libc"** — remove the `libc` field from the target JSON
(TinyGo doesn't have a "none" libc).

**2. Missing runtime symbols.** TinyGo's runtime expects target hooks
(`putchar`, `getchar`, `abort`, `ticks`, `sleepTicks`, plus the C-level
`abort` / `write` pulled in by `goos: linux`'s `runtime_unix.go`). They
all live in `kernel/runtime_hooks.go`. If the link errors with
`undefined reference to runtime.X`, add a stub for `X` there mirroring
the ones already present.

**3. `//export kmain` not found.** Some TinyGo versions are picky about
`//export` outside cgo files. Alternatives:
- Replace `//export kmain` with `//go:linkname kmain kmain` plus
  `func kmain()`.
- Or call `kmain()` from `main()` and let TinyGo's startup invoke `main`.

**4. Triple fault loops.** If QEMU keeps rebooting, run with
`-no-reboot -no-shutdown -d int,cpu_reset` to get a fault log on stderr.
Most early triple-faults come from BSS not being zeroed (boot.s does this),
the stack being too small, or an attempted system call (don't import `os`).

## What's not here

By design, McFly OS does not have: a real disk driver, paging/virtual
memory, multiple processes, networking, or an executable loader. See
`/home/anyuser/.claude/plans/cozy-napping-eich.md` for the full design
notes and what could be added beyond v1.
