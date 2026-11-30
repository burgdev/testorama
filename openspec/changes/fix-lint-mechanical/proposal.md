# Fix the lint debt's mechanical class: dead code, dead stores, the quickfixes and the directives that suppress nothing

## Why

THE OWNER'S DELEGATION, verbatim: "Keep finishing all open tasks, use
opus advisor if u have questions." The advice it bought
(`openspec/advice/2026-11-29-open-questions.md`, the LINT section) rules
this change as its L2, verbatim: "L2 `fix-lint-mechanical` | unused
(dead code), ineffassign, staticcheck (QF and style), govet, nolintlint
| sonnet. For `unused`, check that nothing is reached through
reflection or plugin glue." And its (d), verbatim: "Per-package
budgets: the baseline keys ARE the budgets. Each lane takes a zone of
package directories and drives its keys to zero. File-disjoint zones,
two at a time" (Z1 to Z7, design 4).

THE MEASURED DEBT, this class. The born reading
(`$HOME/.tmp-ci/flg-R4.json`: 2487 findings in 193 keys, identical key
for key and count for count to the committed `scripts/lint-baseline.txt`,
born 2026-11-29 at `91c6928c`) holds 319 findings of this class in 53
keys, 12.8 percent of the debt: `unused` 71, `ineffassign` 60,
`staticcheck` 149, `govet` 2, `nolintlint` 37. Product code carries
116, test code 203. By zone (design 2 has the table with every file):

| Zone | Directories | Findings | Files | Product | Test | Keys |
| --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 11 | 9 | 11 | 0 | 3 (shared with Z2) |
| Z2 | `internal/server` `_test.go` files | 122 | 31 | 0 | 122 | 4 (3 shared with Z1) |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 52 | 15 | 6 | 46 | 6 |
| Z4 | `internal/query`, `internal/snapshot` | 20 | 7 | 11 | 9 | 3 |
| Z5 | `internal/triage`, `internal/importfmt` | 34 | 22 | 26 | 8 | 6 |
| Z6 | `examples/**`, `plugins/**` | 3 | 3 | 2 | 1 | 3 |
| Z7 | the rest | 77 | 48 | 60 | 17 | 31 |

WHAT THE CLASS MEANS. These five linters report what a reader can fix
without changing what the program does: a declaration nothing reaches
(`unused`), a value assigned and overwritten or never read
(`ineffassign`, and `staticcheck`'s SA4006, 62 of the same shape, 56 of
them on lines `ineffassign` also reports), a simplification the tool can name (`staticcheck`'s QF
quickfixes, 45; its S style checks, 21; its ST checks, 5), a deprecated
constant (`govet`'s two `reflect.Ptr` lines), and a `//nolint` directive
that carries no reason or suppresses nothing (`nolintlint`, 37: the 30
`noctx` directives the lint gate rewrote into the parsed form, which
suppress nothing now that R-L3 takes `noctx` out of `_test.go` files, and
became `unused` findings at the birth, as the gate's design 6.1
foretold). The class also holds `staticcheck`'s SA findings beyond the
dead stores (16: nine deprecations, one prose line the linter reads as an
ineffectual `go:generate` directive, one loop that ends at its first turn, one empty branch, and
four smaller ones): the advice's row names "QF and style", but the
baseline key is the LINTER's name, so every `staticcheck` finding is this
class's (RULING R-LM-2, design 3.3); the SA ones that are not dead
stores are read one by one before they are touched, and one that reads as
a product fault is BLOCKED with the finding.

WHY A CLASS OF ITS OWN, AND WHY FIRST. The gate is honest since
`fix-lint-gate` (the recipe, the caps off, the dated debt list); the debt
is paid by linter class, the lowest risk first, so that the later classes
(L3 resources, L4 context, L5 gosec) meet a tree whose dead code and dead
stores are gone: 7 of L5's gosec findings sit on this class's lines and
leave with it (design 6). The advice's (a) rules the file: "Only the
master regenerates the baseline, and only downward, at landing. Lanes
never edit it."

## What changes

1. THE CLASS'S FINDINGS ARE DRIVEN TO ZERO IN ITS ZONES, Z1 to Z7, each
   finding FIXED (the declaration deleted with its comment, the dead
   store removed or its value used where the reading shows it was meant
   to be, the quickfix applied by hand with the linter's reading kept in
   the task note) or, where lawful, SUPPRESSED inline on the offending
   line in the parsed form `//nolint:<linter> // <reason>` naming the
   reason (the form the lint gate's guard enforces before the linter
   runs). No path-wide exclude is added; no count is moved by hand.
2. THE `unused` RULE (design 3.1): nothing is deleted before it is
   classified. Four classes, checked and named per finding: reached
   under a build flavor the linter does not run with (`plainBackend` and
   its fourteen methods in `internal/cli/ui.go`, reached only by
   `styled_none.go` under the `nostyle` tag, the tag the thin client and
   the srv binary are built with: NOT deleted, MOVED into
   `styled_none.go`, the file behind that tag, so the finding never
   arises under either tag set, proven by that flavor's build); reached by reflection
   (the `reflect` surfaces of the product code are named; none of
   the 71 is reached by name); reached through plugin glue (plugins are
   separate binaries started over a stdio wire, no in-process loading, no
   symbol lookup: a plugin's `unused` finding is dead inside its own
   binary); dead under every flavor (the other 56 findings: deleted).
3. THE DIRECTIVES (`nolintlint`, design 3.5): the 30 `noctx` directives
   of `cmd/testorama`'s e2e files that suppress nothing under R-L3 are
   deleted (the lint gate's design 6.1 named them this class's); the two
   multi-liner `gosec,noctx` ones (`cmd/testorama/e2e_test.go`,
   `cmd/gendocs-cli/main_test.go`) lose their `noctx` half and keep
   their `gosec` half with its reason; the three without a reason (`internal/ops/jobs_test.go`
   twice, `internal/tui/wire.go` once) get their reason or go, and the
   finding each suppressed, if any, returns to its class's lane; the two
   unused for `gosec` (`internal/commands/discovery.go`,
   `internal/tui/termios_unix.go`) go, after the lane reads that no gosec
   finding sits on the line next to them.
4. THE LANE'S ROUTE TO THE BASELINE (the lint gate's design 10): the lane
   copies the committed `scripts/lint-baseline.txt` to
   `$TMPDIR/fix-lint-mechanical-baseline.txt`, runs
   `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline.txt bash
   scripts/lint-baseline.sh write` on its working tree (which lowers
   every key it shrank or emptied and REFUSES a rise or a new key), and
   reads its lint leg against the same `LINT_BASELINE`. The copy's diff
   against the committed file is the lane's EVIDENCE, each key with both
   numbers, quoted in its task note. The committed file is never edited
   by a lane; THE MASTER LOWERS IT AT LANDING, from the committed tree,
   with the same `write`, and the committed-tree battery reads it green.
5. THE LETTER (design 7): `ci-release`'s "The lint gate is honest" gains
   one sentence and one scenario: the lint runs under the default build
   tags, so a finding that is false under a build flavor the `justfile`
   builds is moved into the file behind that tag where its whole use is,
   and else suppressed inline naming the flavor and the file that
   reaches the symbol, either way proven by that flavor's build, never
   deleted and never excluded path-wide. `security`'s "Hardened static analysis" is
   unchanged: every suppression this change writes is already in the form
   that requirement rules.

THE ORDER (design 5): the classes walk L2, L3, L4, L5; within a class the
zones in the advice's order, two at a time, file-disjoint: wave 1 Z1 with
Z2, wave 2 Z3 with Z4, wave 3 Z5 with Z6, wave 4 Z7 alone (the rest). A
zone holds one lane at a time, of any class.

## Capabilities

### Modified capabilities

- `ci-release`: "The lint gate is honest" is modified by one sentence and
  one scenario (the lint runs under one build flavor; a finding false
  under another flavor the `justfile` builds is moved behind that tag's
  file where its whole use is, and else suppressed inline, the flavor
  named, either way proven by that flavor's build).

### New capabilities

None.

`security` carries no delta: "Hardened static analysis" already rules
the parsed inline suppression with a reason, and this change adds no
exclusion and no linter. The validator under `--strict` refuses a change
without a delta, and the one this change carries is the letter its class
truly changes (the `unused` linter's blind spot for the build flavors),
written for its own sake; the other three debt changes carry theirs.

## Impact

The files, by zone, read from the JSON (the count is this class's
findings in the file; design 4 carries the per-linter split):

- Z1 (11 findings, 9 product files): `internal/server/routes_snapshot.go`
  2, `routes_reports.go` 2, `handlers.go` 1, `routes_remoteimport.go` 1,
  `tus.go` 1, `routes_oidc.go` 1, `routes_query.go` 1,
  `routes_settings.go` 1, `routes_ui.go` 1.
- Z2 (122 findings, 31 test files): `it_settings_test.go` 24,
  `it_milestones_api_test.go` 12, `it_requirements_sources_test.go` 9,
  `it_space_icons_test.go` 8, `it_templates_test.go` 8,
  `it_case_collab_test.go` 6, `it_requirements_test.go` 6,
  `it_serving_cache_test.go` 6, `it_query_test.go` 4, `it_reports_test.go`
  4, `it_schedules_test.go` 3, `routes_mux_drift_test.go` 2 (the two
  `govet`), and nineteen files with one or two each (design 4.2).
- Z3 (52 findings, 15 files): `cmd/testorama/mcp_e2e_test.go` 14,
  `e2e_test.go` 9, `autodiscovery_e2e_test.go` 5, `testo_e2e_test.go` 5,
  `upload_url_e2e_test.go` 5, `configfile_e2e_test.go` 1,
  `errors_e2e_test.go` 2, `tus_e2e_test.go` 2,
  `internal/commands/upload_stream_test.go` 3, and six product files with
  one each (`discovery.go`, `tus.go`, `watch.go`, `full/aliases.go`,
  `full/mcp.go`, `full/setcmd.go`).
- Z4 (20 findings, 7 files): `internal/query/querycount_test.go` 8,
  `service.go` 7, `compare.go` 1, `dashboards_test.go` 1, `hiding.go` 1,
  `requirements.go` 1, `internal/snapshot/import.go` 1.
- Z5 (34 findings, 22 files): `internal/triage/defect_issues.go` 7,
  `detector_config.go` 3, and twenty more triage and importfmt files with
  one to three each (design 4.5).
- Z6 (3 findings, 3 files): `plugins/examples/defect-automation/engine_test.go`
  1, `config.go` 1, `plugins/examples/email/render.go` 1.
- Z7 (77 findings, 48 files): `internal/cli/ui.go` 15 (the `plainBackend`
  family, moved into `styled_none.go`, never deleted), `internal/plugin/hooks.go` 3,
  `internal/reports/shell.go` 3, `synthesize.go` 3, `internal/live/manager.go`
  3, and forty-three files with one or two each (design 4.7).

- No migration, no API change, no change to the server binary's
  behaviour by design. The findings that could read as a product fault
  are named before a lane meets them (Open questions).
- Zones: disjoint from every other open change's files except the test
  files `add-db-template-fixture` holds (design 5 states the rule: a
  held file is never touched; its findings are the wave's named residue).
- The docs: no paragraph is owed (the strategy page's section "The lint
  gate's debt list" already names this change; the last debt change
  corrects it).

## Open questions

None at spec time. THE LAW FOR A PRODUCT FAULT: a finding whose fix
would change what the program does is not fixed by this class's lane; the
lane stops at that finding, writes it in its task note as BLOCKED with
the finding (file, line, the linter's text, the reading that makes it a
product question), and the master routes it (the ledger's order, item 8:
product correctness); the key keeps that finding until the routed fix
lands, and this change cannot archive while one remains. The reading
names the candidates, so that a sonnet lane does not rule them alone:

- SA4004, `internal/config/cfgfile/file.go:631`: the surrounding loop is
  unconditionally terminated (a `return` or `break` at its first turn).
  A loop that was meant to search further is a product fault.
- SA9009, `internal/plugin/protocol.go:29`: a PROSE line that begins
  `// go:generate renders ...` (the real directive stands at `:33`),
  which the linter reads as an ineffectual directive. The lane rewords
  the line so it does not start with `go:generate`; then
  `go generate ./internal/plugin/` in a scratch copy runs once and its
  diff is empty (mechanical, recorded). Closing the space instead
  would add a second directive running a command named `renders` and
  break `go generate` (the sonnet review of record, 2026-11-30); the
  old "stale artifacts regenerated" branch is dropped.
- The product dead stores (`SA4006` at `internal/server/routes_snapshot.go:288`
  and `internal/plugin/dispatch.go:122`, `events.go:94`; `ineffassign`
  at `internal/importfmt/listing.go`, `internal/triage/fingerprint_hook.go`,
  `internal/ops/gc.go`): a value the next line overwrites where the
  reading shows the value was meant to be returned, logged or written is a
  product fault.
- `uiBaseCSPWith` (`internal/server/routes_ui.go:185`, `unused`) whose
  comment claims a test pins it: no test names it at HEAD (the finding
  says so). The lane either restores the pin it promised or deletes the
  helper with the sentence; a CSP parity claim with no other test is
  routed, not deleted.
- A field finding whose struct is filled by a decoder (a `toml`, `yaml`
  or `json` tag): a documented knob nobody reads. None of the eleven
  field findings (six product, five test) carries a tag at the reading;
  a lane that finds one stops and routes it.
- `sameOrigin` (`internal/server/routes_oidc.go:456`): a superseded
  origin check; the cookie lanes' check is internal/auth's strict
  allowlist; the lane deletes the method with its comment and never
  restores a call.

## Follow-ups to ledger

- THE HELD FILES: 12 of this class's findings sit in test files the
  template fixture's lanes hold (`internal/query/querycount_test.go` 8,
  `internal/db/orgs_stamp_test.go` 2, `internal/ops/jobs_test.go` 2);
  they are the residue task's (tasks 6), paid when the holder lands.
- THE THREE BUILD FLAVORS AND THE PLATFORMS: the lint runs under the
  default tags on linux. A `//go:build` file reached under `windows` or
  `darwin` only is invisible to `unused` the same way `plainBackend` is
  under `nostyle`; no such finding is in the reading (the platform-tagged
  files carry none), and a lane that meets one stops and names it to the
  master, who rules the move where the symbol's whole use is behind the
  tag, else the sentence of "The lint gate is honest". Not swept
  further here.
- THE CI WORKFLOW'S OWN LINT STEP (the lint gate's ledger item): unchanged
  by this change.
