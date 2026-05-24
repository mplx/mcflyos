McFly OS
========

This is a tiny educational kernel written in Go (TinyGo) targeting
i386 / 32-bit x86. It boots via multiboot1 from GRUB inside QEMU and
drops you into a small command shell.

Built-in commands:
  help     show command list
  echo X   print X
  ver      print version
  clear    clear the screen
  mem      print total memory (from the multiboot info)
  halt     stop the CPU
  ls       list files in the in-memory filesystem
  cat F    print file F
  type F   same as cat (DOS-style alias)

This file lives in the kernel image; it has no real disk.
