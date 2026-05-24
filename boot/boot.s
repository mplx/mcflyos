/*
 * McFly OS — multiboot1 entry point.
 *
 * GNU assembler, AT&T syntax, 32-bit code.
 * Builds with: as --32 -o boot.o boot.s
 *
 * Provides the multiboot1 header GRUB looks for, an initial stack, and
 * the _start symbol the linker uses as the ELF entry point. Control is
 * then handed to the Go-side `kmain` symbol provided by kernel/main.go.
 */

.set MB_MAGIC,    0x1BADB002
.set MB_FLAGS,    0x00000003          /* page-align modules + memory info */
.set MB_CHECKSUM, -(MB_MAGIC + MB_FLAGS)

.section .multiboot, "a"
.align 4
    .long MB_MAGIC
    .long MB_FLAGS
    .long MB_CHECKSUM

.section .bss
.align 16
stack_bottom:
    .skip 16384                        /* 16 KiB kernel stack */
stack_top:

.section .text
.global _start
.type _start, @function
_start:
    cli                                /* interrupts off until the IDT is up */
    movl   $stack_top, %esp            /* set up the stack */
    xorl   %ebp, %ebp                  /* clear frame pointer */

    /*
     * GRUB hands us:
     *   EAX = multiboot magic (0x2BADB002 if valid)
     *   EBX = pointer to the multiboot info structure
     *
     * Save those for Go-side consumers (the `mem` builtin reads memory size).
     */
    movl   %eax, mb_magic
    movl   %ebx, mb_info_ptr

    /* Zero BSS so Go's globals start clean. */
    movl   $__bss_start, %edi
    movl   $__bss_end, %ecx
    subl   %edi, %ecx
    xorl   %eax, %eax
    rep    stosb

    /*
     * Enable SSE. TinyGo's LLVM backend emits xorps/movaps for stack
     * zeroing even when target features exclude SSE, so we have to make
     * those instructions legal or the first stack-clearing function in
     * the kernel will triple-fault.
     *   CR0: clear EM (bit 2, "emulate FPU"), set MP (bit 1, "monitor coproc")
     *   CR4: set OSFXSR (bit 9, fxsave/restore) + OSXMMEXCPT (bit 10)
     */
    movl   %cr0, %eax
    andl   $0xFFFFFFFB, %eax
    orl    $0x00000002, %eax
    movl   %eax, %cr0

    movl   %cr4, %eax
    orl    $0x00000600, %eax
    movl   %eax, %cr4

    call   kmain                       /* into Go: kernel.main / kmain */

.hang:
    cli
    hlt
    jmp    .hang

.size _start, . - _start

.section .data
.global mb_magic
.global mb_info_ptr
mb_magic:    .long 0
mb_info_ptr: .long 0
