# Design — fix-guards-complete-legible

Measured on tip `412eeea5` (`~/.tmp-ci/guards-spec-logs/`); CodeQL Go library
verified directly against `github/codeql`. Zero edits under `web/src` (A18:
code review alone, no UI review owed). Code cited by symbol (A4).

## 1. Rulings

- **R1 — Complete `go/bad-redirect-check` guards (Item 1, 2 alerts)**:
  - `storage.ValidateKey` (`internal/storage/storage.go`): after the NUL-byte
    check and before `strings.Contains(key, "\\")` and `strings.HasPrefix(key,
    "/")`, reject `strings.HasPrefix(key, "//") || strings.HasPrefix(key,
    "/\\")` with `"storage: scheme-relative key %q"`.
  - `importfmt.safeRel` (`internal/importfmt/safe.go`): right after the empty
    check (`if p == ""`) and before `strings.Contains(p, "\\")` (existing
    control-byte and leading-slash checks stay unmoved), reject
    `strings.HasPrefix(p, "//") || strings.HasPrefix(p, "/\\")` with
    `fmt.Errorf("%w: %q: scheme-relative path", ErrUnsafePath, p)`. Because
    `//` carries no backslash, placing the prefix check ahead of
    `strings.Contains(p, "\\")` makes both arms reachable with zero
    accept/reject outcome change (measured in `measure-importfmt.log`).
  - Both satisfy `BadRedirectCheck.ql`'s `isCheckedForSecondSlash` (`"//"`) and
    `isCheckedForSecondBackslash` (`"/\\"`) on unmodified SSA parameters without
    altering acceptance of any legitimate key or path (including single-letter
    leading segments `p/...` and `a/b.json`, where byte index 1 is `'/'`).
- **R2 — `go/request-forgery` library ruling & baseline update (Item 1, 6 alerts)**:
  - `RequestForgeryCustomizations.qll` + `NetHttp.qll` model no transport-level
    SSRF barrier (`http.Client.Transport`, `DialContext`, `CheckRedirect`).
    `HostnameSanitizer`, `UrlCheckBarrier` (compile-time constant string only),
    `SafeUrlFlow` (`Request.Host`/`URL` only), `SimpleTypeSanitizer`, and
    `ExternalRequestForgerySanitizer` (no stdlib models) do not fit arbitrary
    public URL imports guarded by `netguard.Guard`. `RedirectCheckBarrier`
    (name regex `isLocalUrl`/`isValidRedirect`) and `RegexpCheckBarrier`
    (overapproximate regex) are refused as dishonest barriers that would blind
    SSRF checks if `guardedImportClient` were ever removed.
  - Refusing a `query-filters` exclusion of `go/request-forgery` (protects
    every other outbound HTTP fetch in the repo), all 6 `internal/importfmt/`
    alerts stay on the owner's post-merge UI dismissal list. Update
    `DEVELOPMENT.md` (`Security gates`) from 8 down to 6 dismissals. Live
    CodeQL target on the PR head: **6 alerts** (both `go/bad-redirect-check`
    alerts GONE; only the 6 `go/request-forgery` alerts remain).
- **R3 — Exported `server.ListenTCP` across all shipped server binds (Item 2)**:
  - Add `server.ListenTCP(ctx context.Context, addr string) (net.Listener,
    error)` in `internal/server/listen.go`: guard `if ctx == nil { return nil,
    errors.New("server: nil context") }` (fail closed: never panic, never
    substitute `context.Background()`, never bind), then non-blocking `select`
    on `<-ctx.Done()` before `(*net.ListenConfig).Listen`. `internal/server` is
    imported by `internal/commands/full`, `internal/offline`, and
    `cmd/testorama-srv` (`TestSrvClosureGuard` keep-list) and banned from
    `cmd/testo-client` (`TestThinNoHeavyDeps`).
  - `internal/commands/full/serve.go`: replace private `listenTCP` with
    `server.ListenTCP` at all three bind sites (plain `Serve`, `:80` redirect
    `Serve`, and `newTLSListener`).
  - `internal/offline/offline.go`: change `(*Scratch).Listen` to
    `Listen(ctx context.Context) (*Listener, error)` binding via
    `server.ListenTCP(ctx, cfg.Addr)` before `server.New` (retiring
    `//nolint:noctx`); callers `tuiOffline` (`tui_offline.go`) and `Report`
    (`report.go`) pass `guard.ctx`; offline tests pass `t.Context()`.
  - `cmd/testorama-srv/serve.go`: bind via `server.ListenTCP(ctx, cfg.Addr)`
    and declare function-valued `var srvSignalContext = func() (context.Context,
    context.CancelFunc) { return signal.NotifyContext(context.Background(),
    os.Interrupt, syscall.SIGTERM) }` at declaration (keeping `serve` free of
    a `ctx` parameter for `contextcheck` while direct `serve(args)` calls
    always receive a live non-nil context).
- **R4 — Strict scope (Item 3)**: Test-mechanics follow-ups, help strings, and
  `examples/synthetic/audit/harness.go` are excluded and returned by name.

## 2. Acceptance (Pins & Mutants)

| ID | Pin (behavioural test) | Mutant (must red the pin) |
|---|---|---|
| M1a | `storage.ValidateKey` rejects `//evil.example/x`, `/\evil.example/x`, `//`, `/\` with explicit scheme-relative rejection while keeping `/etc/passwd`, `a\b` refused and `p/demo/l/r1/raw/result-1.json`, `a/b.json`, `tus-staging` accepted | Drop `strings.HasPrefix(key, "//")` or `strings.HasPrefix(key, "/\\")` (or the whole check) in `storage.ValidateKey` |
| M1b | `importfmt.safeRel` (scheme-relative check right after `if p == ""` and before `strings.Contains(p, "\\")`) rejects `//evil.example/x`, `/\evil.example/x`, `//`, `/\` with `ErrUnsafePath` + scheme-relative rejection while keeping `/etc/passwd`, `a\b` refused and `""`, `a/b.json`, `widgets/summary.json` accepted | Drop `strings.HasPrefix(p, "//")`, `strings.HasPrefix(p, "/\\")`, or the whole check right after `if p == ""` before `strings.Contains(p, "\\")` in `importfmt.safeRel` |
| M2a | `server.ListenTCP` fails closed on `nil` `ctx` (`nil` listener + `"server: nil context"`, no panic, no bind), refuses cancelled `ctx` on free numeric (`127.0.0.1:0`), occupied loopback (never `EADDRINUSE`), and empty-host (`:0`) with `nil` listener + `context.Canceled`, binds live `ctx`; `serve.go` routes all 3 binds through `server.ListenTCP(ctx, ...)` with zero direct `.Listen(` | Drop the `ctx == nil` guard (panic returns), remove or reorder `select <-ctx.Done()` in `server.ListenTCP`, or revert a `serve.go` bind to direct `.Listen(` / `context.Background()` |
| M2b | `(*offline.Scratch).Listen(dead)` refuses `127.0.0.1:0` with `nil` listener + `context.Canceled` before `server.New`, binds live `ctx`; `offline.go` carries zero bare `net.Listen`/`.Listen(`; `tuiOffline` and `Report` pass `guard.ctx` | Replace `server.ListenTCP` in `(*Scratch).Listen` with `net.Listen` or raw `net.ListenConfig.Listen`, or pass `context.Background()` in `tui_offline.go`/`report.go` |
| M3 | `cmd/testorama-srv` `serve` called directly without setup uses its initialized default `srvSignalContext` (never sees `nil` `ctx`); with cancelled `srvSignalContext` refuses both free numeric (`127.0.0.1:0`) and occupied loopback with `context.Canceled` (never `EADDRINUSE`); `cmd/testorama-srv/serve.go` has zero direct `.Listen(` and 1 `server.ListenTCP(ctx, ...)`; `TestSrvClosureGuard` & `TestThinNoHeavyDeps` stay green | Revert `server.ListenTCP(ctx, cfg.Addr)` in `cmd/testorama-srv/serve.go` to `listenCfg.Listen(ctx, "tcp", cfg.Addr)` |

## 3. Zone Map (disjoint; `web/src` untouched)

- `internal/storage/storage.go`, `internal/storage/storage_test.go`
- `internal/importfmt/safe.go`, `internal/importfmt/adversarial_test.go`
- `internal/server/listen.go` (new), `internal/server/listen_test.go` (new)
- `internal/commands/full/serve.go`, `internal/commands/full/serve_context_test.go`, `internal/commands/full/tui_offline.go`, `internal/commands/full/report.go`
- `internal/offline/offline.go`, `internal/offline/offline_test.go`, `internal/offline/export_test.go`, `internal/offline/rss_test.go`
- `cmd/testorama-srv/serve.go`, `cmd/testorama-srv/srv_test.go`
- `DEVELOPMENT.md`
- `openspec/changes/fix-guards-complete-legible/`
- **OUTSIDE (never touched)**: `web/src/**`, `web/tests/**`, `docs/`, `.github/codeql/codeql-config.yml`, `openspec/changes/fix-codeql-first-sweep/`, `cmd/testo-client/**`, `examples/synthetic/audit/harness.go`.
