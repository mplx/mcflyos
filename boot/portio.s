/*
 * McFly OS — x86 port I/O and control shims for Go.
 *
 * Go has no inline assembler; these tiny functions are called from
 * kernel/port via //go:linkname. cdecl 32-bit calling convention:
 * arguments on the stack, no callee-saved register requirements
 * (caller saves anything it cares about).
 */

.section .text

/* mcfly_outb(port uint16, val uint8) */
.global mcfly_outb
.type   mcfly_outb, @function
mcfly_outb:
    movw   4(%esp), %dx
    movb   8(%esp), %al
    outb   %al, %dx
    ret
.size mcfly_outb, . - mcfly_outb

/* mcfly_inb(port uint16) uint8 */
.global mcfly_inb
.type   mcfly_inb, @function
mcfly_inb:
    movw   4(%esp), %dx
    xorl   %eax, %eax
    inb    %dx, %al
    ret
.size mcfly_inb, . - mcfly_inb

/* mcfly_outw(port uint16, val uint16) */
.global mcfly_outw
.type   mcfly_outw, @function
mcfly_outw:
    movw   4(%esp), %dx
    movw   8(%esp), %ax
    outw   %ax, %dx
    ret
.size mcfly_outw, . - mcfly_outw

/* mcfly_inw(port uint16) uint16 */
.global mcfly_inw
.type   mcfly_inw, @function
mcfly_inw:
    movw   4(%esp), %dx
    xorl   %eax, %eax
    inw    %dx, %ax
    ret
.size mcfly_inw, . - mcfly_inw

/* mcfly_hlt() — halts until next interrupt */
.global mcfly_hlt
.type   mcfly_hlt, @function
mcfly_hlt:
    hlt
    ret
.size mcfly_hlt, . - mcfly_hlt

/* mcfly_cli() */
.global mcfly_cli
.type   mcfly_cli, @function
mcfly_cli:
    cli
    ret
.size mcfly_cli, . - mcfly_cli

/* mcfly_sti() */
.global mcfly_sti
.type   mcfly_sti, @function
mcfly_sti:
    sti
    ret
.size mcfly_sti, . - mcfly_sti

/* mcfly_io_wait() — write to unused port 0x80 to give slow PIC time to react */
.global mcfly_io_wait
.type   mcfly_io_wait, @function
mcfly_io_wait:
    xorl   %eax, %eax
    outb   %al, $0x80
    ret
.size mcfly_io_wait, . - mcfly_io_wait

/*
 * Accessors for the multiboot globals that boot.s saves into .data.
 * Going through asm is the only way to stop TinyGo's optimiser from
 * constant-folding these to zero — it considers Go vars without an
 * initialiser permanently zero, even via go:linkname + unsafe.Pointer.
 */
.global mcfly_get_mb_magic
.type   mcfly_get_mb_magic, @function
mcfly_get_mb_magic:
    movl   mb_magic, %eax
    ret
.size mcfly_get_mb_magic, . - mcfly_get_mb_magic

.global mcfly_get_mb_info_ptr
.type   mcfly_get_mb_info_ptr, @function
mcfly_get_mb_info_ptr:
    movl   mb_info_ptr, %eax
    ret
.size mcfly_get_mb_info_ptr, . - mcfly_get_mb_info_ptr
