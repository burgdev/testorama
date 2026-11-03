## 1. Credential store + seam

- [x] 1.1 `internal/commands/credstore.go`: the cli.json store (0600,
      TESTORAMA_CLI_STATE override, best-effort read, corrupt-file note),
      `StoredAPIURL` / `StoredAPIKey` resolution helpers with the
      token-only-to-its-own-server rule
- [x] 1.2 run/watch/upload: the stored layer in `resolveClientAPIURL` +
      the key layer at each `newClient` call site (skip note on stderr)
- [x] 1.3 testo family (`testoEnv.finish`), `tui` (before the saved
      wizard state), `mcp` (between env and the loopback default; notes
      via slog) — same helpers, same precedence
- [x] 1.4 precedence matrix unit tests (flag/env/[cli]/stored URL;
      flag/env/stored key; origin mismatch skips + notes)

## 2. Commands

- [x] 2.1 `testo login [--api-url URL] [--pat NAME] [--session-name N]`:
      prompts (URL pre-filled from env, login, password never echoed;
      non-TTY refuses), the one-trip password exchange, session or PAT
      store, honest 401/429/503 mapping
- [x] 2.2 `testo logout`: session revoke server-side then clear; PAT
      clear-with-note; idempotent when not logged in
- [x] 2.3 `testo whoami [-a] [-k] [-j]`: family resolution + source
      report, me rendering (user shape + flat principal), `-j` verbatim
- [x] 2.4 dispatch + usage in cmd/testorama/main.go (shared wiring,
      flagged)
- [x] 2.5 command tests against an in-process fake user plane (session,
      PAT, refusals, logout paths, whoami matrix, -j)

## 3. Docs + spec

- [x] 3.1 docs/how-to/cli.md: "Log in once" section + URL precedence
      chain
- [x] 3.2 docs/how-to/users.md: cross-link to the CLI flow
- [x] 3.3 openspec specs/cli-login delta
