# Fix the cross-build break in the TUI graphics probe

## Why

The terminal graphics probe added in 63f5f812 (TUI batch 2.8, task 4.2)
speaks termios through Linux-only syscall identifiers: `TCGETS`/`TCSETS`
(undefined on darwin) and `SYS_IOCTL` + `PARMRK`/`ISTRIP`-family flag
constants (undefined on windows). `cmd/testorama` therefore fails to
compile for darwin and windows, and since `release.yml`/`build.yml`
build all five release targets (linux/darwin × amd64/arm64 +
windows/amd64), **any release tag fails**. Confirmed red before this
change:

```
GOOS=darwin  GOARCH=arm64 go build ./cmd/testorama
  graphics.go:116/127/135: undefined: syscall.TCGETS / TCSETS
GOOS=windows GOARCH=amd64 go build ./cmd/testorama
  graphics.go:105: undefined: syscall.SYS_IOCTL (+ Syscall arity)
  graphics.go:116/120/121: undefined: TCGETS, IGNBRK, PARMRK, ISTRIP, …
```

The other binaries (`testo-client`, `testorama-srv`, `gendocs-cli`)
cross-build clean — only the `internal/tui` import chain breaks, i.e.
only `cmd/testorama`.

## What changes

Per-GOOS termios files under `internal/tui/`; shared logic stays in the
common file. **No new go.mod dependency** (no `golang.org/x/term` —
stdlib syscall only, per the one-owner law; the probe is stdlib-only on
purpose).

- `graphics.go` keeps everything OS-independent: `probeGraphics`,
  `parseCaps`, `isAgain`, `kittyImage`, and the open of `/dev/tty`
  (`syscall.O_NONBLOCK` exists on all five targets). The termios pair
  (`termios` type, `ioctl`, `rawMode`, `restoreMode`) moves out.
- `termios_unix.go` (`linux || darwin`): the shared raw-mode pair —
  the flag flips (`IGNBRK…IXON`, `ECHO…IEXTEN`, `CS8`, `VMIN`/`VTIME`
  0/0) and `restoreMode`, over per-OS `termiosGet`/`termiosSet`.
  Uses `syscall.Termios` aliased per OS, so the struct is the real ABI
  shape by construction (linux: `uint32` fields, `Cc [32]`;
  darwin: `uint64` fields, `Cc [20]`, VMIN=16/VTIME=17 in bounds).
- `termios_linux.go`: `termiosGet`/`termiosSet` via `TCGETS`/`TCSETS`
  (today's behavior unchanged).
- `termios_darwin.go`: the BSD pair `TIOCGETA`/`TIOCSETA`
  (0x40487413 / 0x80487414) — the equivalent ioctls on darwin.
- `termios_windows.go`: an honest stub — no termios on windows;
  `rawMode` reports unsupported (`ok=false`), so `probeGraphics`
  returns zero caps and every image degrades to the browser fallback,
  exactly the path the code already takes when a terminal refuses raw
  mode or never answers. No garbage, no panics, no pretending.

## Per-OS unit tests (the contracts)

- `termios_darwin_test.go`: the request constants are the BSD values;
  `VMIN`/`VTIME` index inside `Cc`; `rawMode` refuses a non-tty
  (ENOTTY → ok=false).
- `termios_windows_test.go`: the stub is honest — `rawMode` returns
  false, `restoreMode` is a no-op, `probeGraphics` yields zero caps.
- `termios_unix_test.go` (runs here on linux): `rawMode` refuses a
  non-tty fd; the refusal degrades `probeGraphics` to zero caps.

The darwin/windows test files compile per-GOOS (type-checked by the
per-GOOS `go vet` gates) and run whenever a runner of that OS exists.

## Impact

Release-unblocking: all five targets compile + vet again; linux
behavior is byte-for-byte the current logic; darwin gains the probe it
never had; windows gets graceful degradation instead of a build break.
Zone: `internal/tui` + this spec dir only.
