# server-ops Specification (delta)

## ADDED Requirements

### Requirement: A cancelled serve refuses every TCP listener bind

An already-cancelled serve context SHALL refuse every TCP listener bind
— numeric address, empty-host redirect address, or named address —
immediately with `ctx.Err()` and a `nil` listener without reaching
`bind(2)` or relying on the standard library resolver's incidental
context check. In `internal/commands/full/serve.go` this law binds all
three listener bind sites (TLS, plain HTTP, and HTTP-to-HTTPS redirect)
and pairs with the deferred `closeServer` stop path on refusal
(`fix-test-mechanics-batch-4`, hardening `fix-lint-context` R-LC-5).

#### Scenario: A cancelled serve refuses a bind to a numeric address
- **WHEN** a serve listener bind runs on an already-cancelled context
  against a free numeric address, an already-occupied loopback address,
  or an empty-host redirect address
- **THEN** the bind is refused immediately with `context.Canceled` and a
  `nil` listener without reaching `bind(2)`, never binding the free
  address and never returning `EADDRINUSE` or `EACCES` on an occupied or
  privileged address
