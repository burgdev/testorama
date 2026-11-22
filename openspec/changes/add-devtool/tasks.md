# Tasks

- [x] 1. cmd/devtool skeleton: the command registry, common flags
      (--quiet/--json/--dry-run), the just-exec core (background,
      streaming, exit codes) + `just dev`/`just devtool`/`just dev-build`
      — done: registry.go (name → runner+flags+help+group, reserved
      names dev/devtool/dev-build), common.go (pflag long+short),
      exec.go (RecipeRunner: TTY passthrough / tee / capture, tail 20,
      exit codes, wall duration), help.go (grouped menu + closest
      match), main.go (dispatch + exit-code taxonomy); the three
      justfile recipes appended after the examples group (append-only,
      31 insertions / 0 deletions).
- [x] 2. The delegate commands (setup/check/test/build/web/docs/demo/
      shots/openapi/release/help)
      — done: delegates.go, planners pure + pinned by tests. Rulings
      (recorded for review): check --tier fast multi-pkg targets
      `_fast` directly (the public `check fast` dispatcher rejects
      multiple pkgs); `dev web lint` is a thin NATIVE exec of
      `pnpm run lint` in web/ (no just recipe exists — the lint slice
      lives inside `just web test`); docs/demo REQUIRE an explicit
      action (just's defaults block).
- [x] 3. THE NATIVE examples command (series/runs loops, per-run
      links, the summary) + dev report
      — done: examples.go (per-run generate with -run k under a
      series / seed+k-1 without, upload via .demo/testorama watch
      --once, per-run JSONL + append-only state .demo/dev-
      examples.jsonl, summary table, RUN-<last7> display ids, failed
      run N keeps N-1's links and rides the failed step's exit code),
      report.go (state file first, then the live list API across
      examples-huge/examples-large/demo with
      filter=external_ref=="REF").
- [x] 4. Gates: go tests, the live round-trip (a check + a 2-run
      examples series), `--json` shape pinned
      — done: 36 tests green (registry/flags/exec/help/examples/
      report; mocked runner for the link collection; JSON envelope
      pinned byte-level by TestResultJSONShapePinned); live: `just dev
      check --tier fast -q` (the tree-wide fast tier fails in
      OTHER-lane/pre-existing packages — cmd/testorama-srv,
      internal/orgs, internal/server families; proven pre-existing by
      a HEAD-archive A/B: TestOrgCRUDLifecycle fails identically at
      b486b5ae; the devtool zone is green: `just dev check --tier
      fast --pkgs ./cmd/devtool` exit 0, `just testf Test
      ./cmd/devtool` race-clean), `just dev examples large 60 -s
      probe -r 2` against a scratch server on :8671 (isolated sqlite
      under ~/.tmp-ci): 2/2 runs, per-run refs
      large-60-…-r1/large-61-…-r2, links + summary, state append-only
      across invocations; `dev report` verified on all three paths
      (state hit, API hit with title, honest miss); `--dry-run`
      verified on delegates and the huge 5-run loop; the direct `just
      examples` path untouched (justfile diff = pure append).
- [ ] 5. Phase 2 (own slice): the MCP frontend over the core
