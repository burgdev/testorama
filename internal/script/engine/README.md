# The vendored JS engine (QuickJS-WASM)

The engine artifact for the JS detector runtime: quickjs-ng compiled
to wasm32-wasip1 as a host-driven command module — no qjs shell, no
quickjs-libc, no stdio — plus the one custom host import
`env.should_interrupt` (the interrupt design's named callback:
QuickJS-ng's interpreter AND regex engine poll it between operations).

## The pin

| artifact | value |
|---|---|
| quickjs-ng | tag **v0.18.0**, commit `d7215b0ad3fc2c562e8317fd9bca058fd4863804` (2026-11-01) |
| toolchain | **wasi-sdk-34.0** x86_64-linux (clang 23.1.0-wasi-sdk, target wasm32-unknown-wasip1); tarball sha256 `b761e3a0721dbae9c09a0059e5fdb2bf917d1b4a8a7b430fb3b5aafb0984b2c4` |
| shim | `build/engine_shim.c` (vendored here — the ABI + the interrupt import) |
| recipe | `build/build.sh` (vendored here — checks the source pin itself) |
| output | `quickjs-ng.wasm`, 1,041,813 bytes, sha256 `b1e3c3b961082f0f56ecbfd0b2ea67f84d2b43799fc3ffe092440fe1f2e41db3` (also pinned in `quickjs-ng.wasm.sha256`, asserted by `internal/script/imports_test.go`) |

The revision pin exists for exactly one reason: v0.18.0's regex
engine calls the interrupt handler between operations
(libregexp.c's interrupt counter). A rebuild from a different
revision, or with different flags, that misses the checksum fails
the vendor step (the repo-side test above).

## The reproducible build

```sh
git clone https://github.com/quickjs-ng/quickjs.git quickjs-ng
git -C quickjs-ng checkout d7215b0ad3fc2c562e8317fd9bca058fd4863804
curl -LO https://github.com/WebAssembly/wasi-sdk/releases/download/wasi-sdk-34/wasi-sdk-34.0-x86_64-linux.tar.gz
# (verify the tarball against the sha256 above)
tar xzf wasi-sdk-34.0-x86_64-linux.tar.gz
WASI_SDK=$PWD/wasi-sdk-34.0-x86_64-linux QUICKJS_SRC=$PWD/quickjs-ng \
    bash internal/script/engine/build/build.sh
# → rewrites quickjs-ng.wasm + quickjs-ng.wasm.sha256 in THIS directory
# a byte-identical rebuild keeps the checksum; drift fails the repo test
```

Exact flags (build.sh spells them): `-O2 -DNDEBUG -std=gnu11
-funsigned-char -ffunction-sections -fdata-sections` per translation
unit; link with `--export-memory --export=malloc --export=free
-z stack-size=1048576 (1MB) --gc-sections --strip-all`. Only the four
libquickjs core files (quickjs.c, libregexp.c, libunicode.c, dtoa.c)
compile in — the shell and libc front-ends are excluded by
construction, which is what keeps the import section inside the
stub-WASI allowlist.

## The import section (the module's exact, pinned set)

```
env.should_interrupt
wasi_snapshot_preview1.clock_time_get
wasi_snapshot_preview1.fd_close
wasi_snapshot_preview1.fd_fdstat_get
wasi_snapshot_preview1.fd_seek
wasi_snapshot_preview1.fd_write
wasi_snapshot_preview1.proc_exit
```

Zero `path_*`, zero `sock_*`, zero `poll_oneoff` — nothing that
could reach a file, a socket or a wait exists to be stubbed.
`internal/script/imports_test.go` asserts this set against the
allowlist on every test run (the parse-test contract, checked before
any engine work).

## The host ABI (exported functions)

`_start` (empty — instantiation only), `malloc`/`free` + exported
`memory` (the host's (ptr,len) string protocol), and:

- `tjs_rt_init(memory_limit, stack_limit)` / `tjs_rt_dispose()` —
  the QuickJS runtime with JS_SetMemoryLimit / JS_SetMaxStackSize
  and the interrupt handler wired to `env.should_interrupt`.
- `tjs_ctx_new()` / `tjs_ctx_free(slot)` — one JSContext = one
  purity boundary.
- `tjs_ctx_eval(slot, ptr, len, flags)` — evaluate source.
- `tjs_ctx_compile(slot, ptr, len)` — compile to bytecode (the
  out window), for the cached-bytecode purity arm.
- `tjs_ctx_eval_bytecode(slot, ptr, len)` — JS_ReadObject + run.
- `tjs_ctx_freeze(slot)` — freeze globalThis (the frozen purity arm).
- `tjs_ctx_call(slot, fn, arg)` — call a global function with ONE
  string argument; the string result lands in the out window. The
  host loops this per result — the batch is never shown to user code.
- `tjs_out_ptr/len`, `tjs_err_ptr/len` — the out/err windows.

QuickJS's own limits the host sets (the design's named settings):
`JS_SetMemoryLimit(48MB)`, `JS_SetMaxStackSize(768KB)`; wazero's
`WithMemoryLimitPages(1024)` (64MB) stays host-side.
