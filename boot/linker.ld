/*
 * McFly OS — kernel linker script.
 *
 * Loads the kernel at the standard multiboot 1 MiB physical address.
 * The .multiboot section must appear within the first 8 KiB of the
 * image, which the SECTIONS order below guarantees.
 */

ENTRY(_start)
OUTPUT_FORMAT(elf32-i386)
OUTPUT_ARCH(i386)

SECTIONS
{
    . = 0x00100000;

    .multiboot : ALIGN(4) {
        KEEP(*(.multiboot))
    }

    .text : ALIGN(4K) {
        *(.text*)
    }

    .rodata : ALIGN(4K) {
        *(.rodata*)
    }

    .data : ALIGN(4K) {
        *(.data*)
    }

    .bss : ALIGN(4K) {
        __bss_start = .;
        *(COMMON)
        *(.bss*)
        __bss_end = .;
    }

    /*
     * Heap follows BSS. TinyGo's "leaking" GC bumps between these two
     * symbols. We give it 4 MiB, which fits comfortably under the default
     * QEMU `-m 32` and is plenty for the v1 shell.
     */
    . = ALIGN(4K);
    __heap_start = .;
    . = . + 0x400000;
    __heap_end = .;

    /*
     * TinyGo also looks up __global_pointer$ on some targets; harmless to
     * define here so missing-symbol errors don't surprise us later.
     */
    PROVIDE(__global_pointer$ = 0);

    /DISCARD/ : {
        *(.comment)
        *(.note*)
        *(.eh_frame*)
    }
}
