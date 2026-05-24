# McFly OS — build orchestration.
#
# Targets:
#   make kernel.elf  build the bare-metal kernel ELF via TinyGo
#   make iso         wrap kernel.elf in a GRUB-bootable ISO
#   make run         run the ISO in QEMU (VGA window)
#   make run-serial  run with serial mirrored to host stdio (for debugging)
#   make generate    regenerate kernel/memfs/files_gen.go from content/
#   make clean       remove build artifacts

KERNEL    := kernel.elf
ISO       := mcfly.iso
TARGET_IN := targets/i386-mcfly.json.in
TARGET    := targets/i386-mcfly.json
PKG       := ./kernel

TINYGO    ?= tinygo
GO        ?= go
AS        ?= as
QEMU      ?= qemu-system-i386
GRUB_MKR  ?= grub-mkrescue

ROOT := $(abspath .)

BOOT_OBJS := boot/boot.o boot/portio.o

TINYGO_FLAGS := -target $(TARGET) -opt 1 -no-debug

.PHONY: all kernel iso run run-serial generate clean check-tools

all: $(ISO)

check-tools:
	@command -v $(TINYGO)   >/dev/null || { echo "missing: $(TINYGO)";   exit 1; }
	@command -v $(GO)       >/dev/null || { echo "missing: $(GO)";       exit 1; }
	@command -v $(AS)       >/dev/null || { echo "missing: $(AS)";       exit 1; }
	@command -v $(GRUB_MKR) >/dev/null || { echo "missing: $(GRUB_MKR)"; exit 1; }
	@command -v $(QEMU)     >/dev/null || { echo "missing: $(QEMU)";     exit 1; }

generate:
	$(GO) run ./tools/embed.go

# Materialise the TinyGo target JSON with absolute paths substituted in.
$(TARGET): $(TARGET_IN) Makefile
	sed 's|@ROOT@|$(ROOT)|g' $(TARGET_IN) > $(TARGET)

# Explicit recipes (not pattern rules) so make can't substitute its built-in
# %.o:%.s rule, which doesn't pass --32.
boot/boot.o: boot/boot.s
	$(AS) --32 -o $@ $<
boot/portio.o: boot/portio.s
	$(AS) --32 -o $@ $<

$(KERNEL): generate $(TARGET) $(BOOT_OBJS) boot/linker.ld tools/build-kernel.sh \
           $(wildcard kernel/*.go kernel/**/*.go shell/*.go)
	tools/build-kernel.sh

kernel: $(KERNEL)

$(ISO): $(KERNEL)
	mkdir -p iso/boot
	cp $(KERNEL) iso/boot/kernel.elf
	$(GRUB_MKR) -o $(ISO) iso \
	    -d /usr/lib/grub/i386-pc \
	    --modules="multiboot biosdisk iso9660 normal configfile" \
	    --fonts="" --themes="" --locales=""

iso: $(ISO)

run: $(ISO)
	$(QEMU) -cdrom $(ISO) -m 32 -no-reboot

# Run inside the current terminal — no display server, no VNC needed.
# Exit with Esc-2 (monitor), then `quit`.  Esc-1 returns to the VGA.
run-curses: $(ISO)
	$(QEMU) -cdrom $(ISO) -m 32 -no-reboot -display curses

run-serial: $(ISO)
	$(QEMU) -cdrom $(ISO) -m 32 -no-reboot -serial stdio

# Same as run-curses but with serial mirrored to a logfile for debugging.
run-debug: $(ISO)
	$(QEMU) -cdrom $(ISO) -m 32 -no-reboot -display curses \
	        -serial file:mcfly.serial.log -d guest_errors,cpu_reset -D mcfly.qemu.log

clean:
	rm -f $(KERNEL) $(ISO) $(TARGET)
	rm -f iso/boot/kernel.elf
	rm -f boot/*.o
