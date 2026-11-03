# Design: CLI login

## Context

The user-management change shipped the server plane (POST /auth/login,
sessions, /me, /me/tokens PATs) but the CLI still demands a hand-copplied
key on every invocation. This change adds the interactive credential lane
and makes it the last precedence layer of the existing connection seam.

## Decisions

- **Store shape** — `~/.config/testorama/cli.json`, `0600`, next to the
  TUI's `tui.json` (the established client-state precedent). Fields:
  `api_url`, `token`, `kind` (session|pat), `name`, `login`,
  `expires_at`, `created_at`. Passwords are never written — the password
  makes exactly one trip (the login request). `TESTORAMA_CLI_STATE`
  overrides the path (tests), mirroring `TESTORAMA_TUI_STATE`.
- **Precedence** — flag > env > `[cli]` settings > stored login. The
  stored URL+token travel as a PAIR: a stored token is only sent to its
  own server (trailing-slash-tolerant origin compare). A different origin
  skips the credential with a one-line stderr note naming both servers
  and how to get a credential for the target. A repo's pinned
  `[cli] api_url` (team baseline) intentionally outranks the personal
  login store.
- **Seam placement** — the shared family (`run`/`watch`/`upload`, thin
  client included) resolves through `internal/commands/credstore.go`
  (pure stdlib — the thin closure is unchanged); `resolveClientAPIURL`
  gained the stored layer and each `newClient` call site the key layer.
  The fat-only family members (`testo` env finish, `tui`, `mcp`) apply
  the same helpers after flag parse. `mcp`'s URL default lost the baked-in
  loopback constant so the store can slot between env and the default
  (flag > env > stored > `http://127.0.0.1:8080`); its skip notes go
  through slog (stdout is JSON-RPC).
- **Commands** — fat-only (`internal/commands/full/login.go`): the
  interactive prompt needs a TTY for the no-echo password read
  (charmbracelet/x/term, already in the module graph); a piped stdin
  refuses honestly instead of reading a password in the clear.
  `--pat NAME` mints through the fresh session, stores the PAT, then
  drops the bootstrap session server-side. `logout` revokes a stored
  session server-side; a stored PAT cannot revoke itself (the me/tokens
  plane needs a login session) so it is cleared locally with an honest
  note. `whoami` resolves exactly like the family and REPORTS the source
  of each value (flag/env/stored/none), then renders the me endpoint
  (full user shape for sessions, flat principal for keys/anonymous);
  `-j` passes the me document through verbatim (the family contract).
- **auth mode none** — no client-side oracle: the server's own 503
  `login-unavailable` is relayed with its guidance ("nothing to log
  into"); 401 and 429 likewise map to the server's contracts.
- **URL prompt flow (review fix)** — the prompt is SKIPPED entirely
  when `--api-url`/`TESTORAMA_API_URL` already names a server; the
  original spec/doc wording claimed a "pre-filled prompt". Fixed the
  docs and the spec delta to the real flow instead of implementing a
  prefill prompt: an explicit value is authoritative under the family
  precedence contract, so re-asking for it adds an interactive step
  whose only outcomes are re-typing or typo-ing the value the env
  already pinned. The flag help and the dead prefill machinery in
  `promptLine` were aligned to the same truth.
- **Corrupt-store note at every seam (review fix)** — the
  LoadStoredCredential warning is threaded to stderr at EVERY seam
  (resolveClientAPIURL, testo finish, tui, mcp via slog, whoami) via
  `WarnStoredLogin`; seams that consult both the URL and the key layer
  dedupe by string comparison (a corrupt store yields the identical
  note twice) so it prints once per invocation. stdout stays clean —
  in `testo mcp` the note rides slog (stderr), keeping JSON-RPC
  untouched.

## Risks / notes

- `cmd/testorama/main.go` (the dispatch shell) gained the three top-level
  cases + usage lines — shared wiring, minimal diff, flagged to the
  orchestrator.
- `charmbracelet/x/term` becomes a direct import (it was already an
  indirect dependency of the charm stack; no version changes, no go.mod
  edit needed for build/lint/test — `go mod tidy` would only drop the
  `// indirect` marker).
