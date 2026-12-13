# server-ops Specification (delta)

## MODIFIED Requirements

### Requirement: A cancelled serve refuses every TCP listener bind

An already-cancelled serve context SHALL refuse every TCP listener bind
— numeric address, empty-host redirect address, or named address —
immediately with `ctx.Err()` and a `nil` listener without reaching
`bind(2)` or relying on the standard library resolver's incidental
context check. In `internal/commands/full/serve.go` this law binds all
three listener bind sites (TLS, plain HTTP, and HTTP-to-HTTPS redirect)
and pairs with the deferred `closeServer` stop path on refusal
(`fix-test-mechanics-batch-4`, hardening `fix-lint-context` R-LC-5). The shared guard (`server.ListenTCP` in `internal/server`, imported by
`internal/commands/full`, `internal/offline`, and `cmd/testorama-srv`, and
excluded from `cmd/testo-client`) SHALL enforce this same refusal across
every shipped server TCP listener bind (`fix-guards-complete-legible`),
and SHALL fail closed on a `nil` context before `select` or `bind(2)`
with `(nil, errors.New("server: nil context"))` (never panicking and
never silently substituting `context.Background()`): the full server's
three bind sites (`internal/commands/full/serve.go`), the offline
scratch listener (`(*offline.Scratch).Listen(ctx)` in
`internal/offline/offline.go`, receiving the callers' cancellable
`guard.ctx` from `tui_offline.go` and `report.go`, refusing the bind
before `server.New` and retiring its `//nolint:noctx`), and the
serverless binary's listener bind (`cmd/testorama-srv/serve.go`).

#### Scenario: A cancelled serve refuses a bind to a numeric address
- **WHEN** a serve listener bind runs on an already-cancelled context
  against a free numeric address, an already-occupied loopback address,
  or an empty-host redirect address
- **THEN** the bind is refused immediately with `context.Canceled` and a
  `nil` listener without reaching `bind(2)`, never binding the free
  address and never returning `EADDRINUSE` or `EACCES` on an occupied or
  privileged address

#### Scenario: A nil context fails closed without panicking or binding
- **WHEN** `server.ListenTCP` is called with a `nil` context
- **THEN** it refuses immediately with a non-nil error
  (`server: nil context`) and a `nil` listener without panicking,
  without substituting `context.Background()`, and without reaching
  `bind(2)`

#### Scenario: A cancelled offline guard refuses the scratch listener bind
- **WHEN** `(*offline.Scratch).Listen(ctx)` runs on an already-cancelled
  context (such as `guard.ctx` after a signal in `tuiOffline` or `Report`)
- **THEN** the bind to `127.0.0.1:0` is refused immediately with
  `context.Canceled` and a `nil` listener before reaching `bind(2)` and
  before constructing a `server.Server`

#### Scenario: A cancelled serverless serve refuses its TCP listener bind
- **WHEN** `cmd/testorama-srv`'s serve path reaches its TCP listener bind
  with an already-cancelled signal context against a free numeric or
  already-occupied loopback address
- **THEN** `server.ListenTCP` refuses the bind immediately with
  `context.Canceled` and a `nil` listener without reaching `bind(2)` or
  returning `EADDRINUSE`
