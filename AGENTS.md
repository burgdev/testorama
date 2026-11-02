# AGENTS.md — working conventions for agents in this repo

Testorama: self-hosted, Allure-native test-results platform. Go single
static binary, SQLite default / Postgres optional, embedded Allure viewer,
Vue 3 SPA under `web/`. Read `DESIGN.md`, `PRODUCT.md`, `DEVELOPMENT.md`,
and `openspec/` before changing anything architectural.

## Build & test (non-negotiables)

```sh
export TMPDIR=$HOME/.tmp-ci   # MANDATORY for every go test / just ci run
go build ./...                # must pass
just ci                       # fmt + lint + full race suite + web build + docs
```

- Root-fs disk cap ~90%: never run tests with the default /tmp; large
  fixtures and build caches live under `$TMPDIR` (on /home).
- Web: `cd web && npm ci && npm run build` (embedded via `go:embed`);
  docs: Zensical, strict build, nav in `docs/zensical.toml`.

## Hard rules

1. **Vocabulary**: `testrun` / `testcase` everywhere — API paths, DB
   tables (`testruns`, `testrun_id`), Go symbols (`TestRun*`), wire
   protocol, UI, docs. The word "launch" does not exist here. Gate:
   `grep -ri launch` (excluding `archive/ _work/ node_modules/ _site/
   vendor/`) must return zero.
2. **Never commit on a shared checkout.** Implementers leave work
   uncommitted; the orchestrator commits with explicit pathspecs
   (`git commit -- <paths>`) after verification. After every commit,
   verify the **committed tree** builds — not the working tree:
   `git archive HEAD | tar -x -C $TMPDIR/check && (cd $TMPDIR/check && go build ./...)`.
   Working-tree builds have masked pathspec misses twice; don't repeat it.
3. **Parallel lanes own disjoint file zones.** `go.mod`/`go.sum` and
   `web/package.json` have at most one owner at a time. When your zone
   touches a shared wiring file (`server.go`, `openapi.go`, auth tables),
   say so in your final message.
4. **One review per change** (fresh context, max thinking), fix-first,
   then verify, then commit. Security-critical code (SSRF, CSP, auth,
   attachments) gets adversarial tests, not happy paths.
5. **No ORM** — raw portable SQL + sqlc (`internal/db/migrations/`,
   sequential `NNNNN_name.sql`, dev DBs are regenerated, never migrated
   by hand). Migrations are edited in place only during a rename change.
6. **Docs are part of the change**: how-to page + zensical nav + spec
   deltas (`openspec/changes/<id>/specs/**`). A change archives only with
   tasks ticked and specs updated.
7. Skills for agents live under `.agents/skills/` (added only with the
   owner's approval). There is no `.claude/` and no `CLAUDE.md` — do not
   create them.

## Style

- Go: stdlib-first, table-driven tests, `errors` wrapping, context
  everywhere; CLI uses spf13/pflag + Charm; `--` after `testo run` passes
  child argv verbatim.
- Envelopes: `{"data": …}` success, typed error envelopes with codes;
  idempotent upserts over delete+insert.
- Web: brand tokens only (`web/src/styles/`), no hardcoded status colors,
  per-pane scroll, dark/light parity.
