#!/usr/bin/env bash
# build.sh — the REPRODUCIBLE vendored-engine recipe (add-js-detector-runtime,
# the spike's engine artifact).
#
# Inputs (all pinned; a rebuild that misses the recorded checksum fails):
#   QUICKJS_SRC   quickjs-ng v0.18.0, commit d7215b0ad3fc2c562e8317fd9bca058fd4863804
#                 (github.com/quickjs-ng/quickjs, tag v0.18.0, 2026-11-01)
#   WASI_SDK      wasi-sdk-34.0-x86_64-linux (clang 23.1.0-wasi-sdk,
#                 wasm32-unknown-wasip1; release tarball sha256 in README.md)
#   SHIM          engine_shim.c (this directory — vendored with the recipe)
#
# Flags (exact): -O2 -DNDEBUG -std=gnu11 (size/codegen balance, recorded
#               here and in ../README.md), section GC, stack-size 1MB
#               (the design's named flag), exported memory + malloc/free,
#               stripped. Output: quickjs-ng.wasm + quickjs-ng.wasm.sha256
#               (one directory up).
#
# Usage: WASI_SDK=/path/to/wasi-sdk-34.0... QUICKJS_SRC=/path/to/quickjs-ng \
#        bash build.sh
set -euo pipefail

QJS_PIN="d7215b0ad3fc2c562e8317fd9bca058fd4863804" # quickjs-ng v0.18.0
OUT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BUILD="$(mktemp -d)"
trap 'rm -rf "$BUILD"' EXIT

: "${QUICKJS_SRC:?set QUICKJS_SRC to the quickjs-ng v0.18.0 checkout}"
: "${WASI_SDK:?set WASI_SDK to the wasi-sdk-34.0-x86_64-linux tree}"

CC="$WASI_SDK/bin/clang"

# The recipe checks its own pin: the source tree must be exactly the revision
# the vendored .wasm was built from.
rev="$(git -C "$QUICKJS_SRC" rev-parse HEAD)"
if [ "$rev" != "$QJS_PIN" ]; then
    echo "build.sh: QUICKJS_SRC is $rev, expected $QJS_PIN (quickjs-ng v0.18.0)" >&2
    exit 1
fi

# 1) quickjs-ng core (libquickjs: the four .c files of upstream's qjs library
#    target — no quickjs-libc, no qjs shell: nothing that could touch a path,
#    socket or poll import).
for f in quickjs.c libregexp.c libunicode.c dtoa.c; do
    "$CC" --target=wasm32-wasip1 --sysroot="$WASI_SDK/share/wasi-sysroot" \
        -O2 -DNDEBUG -std=gnu11 -funsigned-char \
        -ffunction-sections -fdata-sections \
        -I"$QUICKJS_SRC" -c "$QUICKJS_SRC/$f" -o "$BUILD/${f%.c}.o"
done

# 2) the shim (this directory — the ABI + the env.should_interrupt import).
"$CC" --target=wasm32-wasip1 --sysroot="$WASI_SDK/share/wasi-sysroot" \
    -O2 -DNDEBUG -std=gnu11 -funsigned-char \
    -ffunction-sections -fdata-sections \
    -I"$QUICKJS_SRC" -I"$(dirname "$0")" \
    -c "$(dirname "$0")/engine_shim.c" -o "$BUILD/engine_shim.o"

# 3) link the command module: empty _start, host-driven exports, 1MB stack,
#    exported memory + malloc/free (the host's (ptr,len) string protocol).
"$CC" --target=wasm32-wasip1 --sysroot="$WASI_SDK/share/wasi-sysroot" \
    "$BUILD"/*.o -o "$BUILD/quickjs-ng.wasm" \
    -Wl,--export-memory \
    -Wl,--export=malloc -Wl,--export=free \
    -Wl,-z,stack-size=1048576 \
    -Wl,--gc-sections \
    -Wl,--strip-all

# 4) land the artifact + its checksum (the pin the repo-side test asserts).
cp "$BUILD/quickjs-ng.wasm" "$OUT_DIR/quickjs-ng.wasm"
( cd "$OUT_DIR" && sha256sum quickjs-ng.wasm > quickjs-ng.wasm.sha256 )
echo "build.sh: $(wc -c < "$OUT_DIR/quickjs-ng.wasm") bytes"
cat "$OUT_DIR/quickjs-ng.wasm.sha256"
