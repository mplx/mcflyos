#!/usr/bin/env bash
# build-kernel.sh — drive the McFly OS kernel link manually.
#
# Why this script exists: TinyGo's bundled lld is a Go library, not an
# external command, so we can't intercept the final link via a PATH
# wrapper. Instead we ask TinyGo to compile Go to main.o and keep the
# work dir (-work), capture the link command it would have run (-x),
# augment it with our boot.o + portio.o, and run the system ld.lld
# ourselves.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

KERNEL="$ROOT/kernel.elf"
TARGET="$ROOT/targets/i386-mcfly.json"
BOOT_O="$ROOT/boot/boot.o"
PORTIO_O="$ROOT/boot/portio.o"

for f in "$BOOT_O" "$PORTIO_O" "$TARGET" "$ROOT/boot/linker.ld"; do
    [[ -e "$f" ]] || { echo "missing: $f" >&2; exit 1; }
done

# Stage 1: invoke TinyGo with -work -x to capture the work dir and
# the exact link command it would have used.
TINYGO_LOG="$(mktemp)"
trap 'rm -f "$TINYGO_LOG"' EXIT

# The output ELF tinygo produces is discarded; we re-link ourselves.
TINYGO_OUT="$(mktemp -u --suffix=.elf)"

# tinygo prints "WORK=/tmp/tinygoXXXX" on the first line then the
# command. We tolerate that prefix even if tinygo returns nonzero,
# because its bad link is what we're working around.
tinygo build -work -x \
    -target "$TARGET" -opt 1 -no-debug \
    -o "$TINYGO_OUT" "$ROOT/kernel" >"$TINYGO_LOG" 2>&1 || true

WORK=$(grep -oE '^WORK=/tmp/tinygo[0-9]+' "$TINYGO_LOG" | head -1 | cut -d= -f2)
if [[ -z "$WORK" || ! -d "$WORK" ]]; then
    echo "build-kernel.sh: could not locate TinyGo work dir" >&2
    cat "$TINYGO_LOG" >&2
    exit 1
fi
MAIN_O="$WORK/main.o"
if [[ ! -f "$MAIN_O" ]]; then
    echo "build-kernel.sh: main.o not produced at $MAIN_O" >&2
    exit 1
fi

# Capture the link command tinygo would have run, so we inherit its
# library/flag set automatically (compiler-rt path, mllvm flags, etc.).
LINK_LINE=$(grep -E '^ld\.lld ' "$TINYGO_LOG" | tail -1 || true)
if [[ -z "$LINK_LINE" ]]; then
    echo "build-kernel.sh: did not see an ld.lld invocation in tinygo -x output" >&2
    cat "$TINYGO_LOG" >&2
    exit 1
fi

# Replace `-o $WORK/main ` (trailing space distinguishes the output
# argument from the `$WORK/main.o` input bitcode) with our output path,
# then append our boot objects.
TINYGO_OUT_NAME="$WORK/main"
LINK_CMD=$(echo "$LINK_LINE" | sed "s|-o $TINYGO_OUT_NAME |-o $KERNEL |")
LINK_CMD="$LINK_CMD $BOOT_O $PORTIO_O"

echo "+ $LINK_CMD"
eval "$LINK_CMD"

# Tidy up tinygo's preserved work dir.
rm -rf "$WORK"

echo "built $KERNEL ($(stat -c%s "$KERNEL") bytes)"
