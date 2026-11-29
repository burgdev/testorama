# Fix the lint gate: the honest recipe, a dated debt list and the directives that parse

## Why

THE RECIPE HIDES ITS LEG. `justfile:689` reads `command -v
golangci-lint >/dev/null && golangci-lint run ./... || go vet ./...`.
The OR was written for "linter not installed", but it also catches a
lint FAILURE (golangci-lint exits 1 on findings), so on any finding the
recipe runs `go vet` and the leg is green. It is the class the test
strategy's final review named (a gate leg that never ran). The
committed-tree battery's honest copy (`justfile:1980`) has been red at
the lint since the strict set was enabled on 2026-11-06
(`.golangci.yml`, add-security-gates SG-1); the lane gate has never
seen one of its findings.

THE COUNT. `$TMPDIR/ats-battery-final.log:1007` reads "332 issues",
and more: five linters are capped at the linter's default of 50
(`unused`, `staticcheck`, `gosec`, `errcheck`, `contextcheck`); then
`noctx` 30, `ineffassign` 23, `errorlint` 13, `nolintlint` 5,
`sqlclosecheck` 3, `rowserrcheck` 3, `bodyclose` 3, `govet` 2. Two caps
truncate the count: the per-linter 50 (five linters stand at it) and
the same-text 3 (the linter's default: `rowserrcheck`, `bodyclose` and
`sqlclosecheck` stand at it because every text they repeat is printed
three times; 3 is the cap, not their count). By
area: `internal/server` 80, `cmd/testorama` 46, `internal/query` 32,
`examples/synthetic` 25, `internal/commands` 23, `internal/triage` 20,
`internal/importfmt` 18, `internal/snapshot` 15; 159 in product code
and 173 in tests (the ledger's entry, corrected the same day at HEAD
`3d1b9cc4`: 332 printed and more, not twenty).

THE VOID DIRECTIVES. The same log's second line warns of unknown
linters in `//nolint` directives, and the "linters" it lists are the
words of the directives' reasons. `.golangci.yml:6` teaches the form
the warning names: a linter, a dash, the reason. golangci-lint v2.15.0
(the box's version) reads a directive's linter list up to the first
`//` (its own nolintlint message, the log's line 674: a directive
should match `//nolint[:<comma-separated-linters>] [// <explanation>]`),
so a reason written after a dash or a space is parsed as linter names,
the directive is dropped and the suppression is void. In the tracked
tree 31 lines carry the dashed form (28 `noctx`, 3 `gosec`) and 2 more
carry a bare reason in parentheses (`//nolint:noctx (e2e)`): 33 lines
in eight `cmd/testorama/*_e2e_test.go` files. The dispatch's grep for
the dashed form over the working tree (`grep -rnE` with the linter, a
space and the em-dash, over `*.go`, run from the repository root)
prints 95
because it also walks two gitignored build copies under `_work/` (32
lines each), which no gate lints. Once the directives parse, the count
moves: a directive that now suppresses lowers its linter's count, and
one that suppresses nothing becomes an `unused` finding of nolintlint.

WHY A BASELINE, AND WHY NOW. `--new-from-rev` and
`new-from-merge-base` cannot serve: the committed-tree battery lints a
`git archive` that has no `.git` (the advice's F2). Fixing the debt
behind a leaking recipe leaves the gate dishonest for weeks; so the
recipe turns honest NOW, in the same change as a baseline, and the debt
is paid by four debt changes of their own (the advice's L2 to L5), by
linter class and by package zone, under a gate that is already honest.
The advice's sequencing is carried whole; this change is its L1.

## What changes

1. THE HONEST RECIPE. `just lint` runs golangci-lint when it is
   installed and falls back to `go vet` only when it is not, printing
   that the reduced leg ran. A finding fails the recipe.
2. THE CAPS OFF. `.golangci.yml` sets `max-issues-per-linter: 0`,
   `max-same-issues: 0` and `uniq-by-line: false` (two findings on one
   line are both counted), so the true count prints and the baseline
   can be true; `linters.exclusions.warn-unused: true`, so a dead
   exclusion rule is named by the linter.
3. THE BASELINE SCRIPT, `scripts/lint-baseline.sh`: `check` runs the
   linter with JSON output, groups the findings by (package directory,
   linter) and compares the counts with `scripts/lint-baseline.txt`;
   it fails on any new key or a higher count, and fails when a count
   fell but the file was not lowered. `write` is the master's
   regeneration, downward only. Both `just lint` and the
   committed-tree battery call `check`, the battery with the committed
   file's path pinned. The script also refuses a void
   `//nolint` directive before the linter runs, so the form the config
   taught cannot come back.
4. THE BASELINE FILE is a DATED DEBT LIST, not a ratchet: its header
   names the day, the sha and the owner changes (`fix-lint-mechanical`,
   `fix-lint-resources`, `fix-lint-context`, `fix-lint-gosec`); each
   drives its zones' keys to zero; the last deletes the script and the
   file. Only the master writes it, at landing, downward.
5. THE 33 VOID DIRECTIVES are rewritten to the parsed form, and the
   config comment is corrected.
6. THE SCOPING RULINGS, the advice's (c), each a RULING that amends
   SG-1's "no path-wide excludes" openly: `noctx` and `contextcheck`
   out of the gate in `_test.go` files; golangci v2's
   `std-error-handling` exclusion preset for errcheck; `gosec`,
   `bodyclose`, `sqlclosecheck` and `rowserrcheck` kept on tests; no
   gosec test exclusion before the uncapped count by rule is read.

THE ORDER: this change lands FIRST; `fix-race-battery-shape` lands
after it (both touch the justfile: one owner at a time). The baseline
is born in the sitting of the landing, under its window's law (design
5): consecutive commits, no gate read between them, the lanes in
flight told.

## Capabilities

### Modified capabilities

- `ci-release`: two requirements are added, "The lint gate is honest"
  and "The lint baseline is a dated debt list" (the recipe, the caps,
  the script, the file, the two callers).
- `security`: "Hardened static analysis" is modified: the parsed
  suppression form is the law, and the four scoping rulings amend its
  "no path-wide excludes" clause, recorded with their reasons.

## Impact

- `justfile`: the `lint` recipe and the battery's lint line.
- `.golangci.yml`: the caps, the comment, the two exclusion rules.
- `scripts/lint-baseline.sh` (new) and `scripts/lint-baseline.txt`
  (born by the master at landing).
- The eight `cmd/testorama/*_e2e_test.go` files: 33 directive lines,
  nothing else in them.
- `docs-site/docs/developers/test-strategy.md`: the gates table and a
  section on the debt list (the page is shared by four changes in
  flight; this change's paragraphs land first, design 9).
- `DEVELOPMENT.md`: the catchup battery's row (shared, same order).
- No migration, no API change, no change to the server binary, no
  product file.

## Follow-ups to ledger

- THE CI WORKFLOW'S OWN LINT STEP is not this gate. `.github/workflows/ci.yaml:19`
  runs golangci-lint through its action (v2.1.0 pinned) above `just
  check`, uncapped and without the baseline; it would be red on every
  pull request while the debt stands. No pull request runs during the
  initial build (the owner's standing order), so it is a ledger item
  for the day they resume: the action gets `only-new-issues` or the
  same baseline. Not this change's zone.
- THREE DIRECTIVES WITHOUT A REASON (`internal/ops/jobs_test.go:276`,
  `:278`, `//nolint:errcheck`; `internal/tui/wire.go:380`,
  `//nolint:revive`) and TWO UNUSED ONES (`internal/commands/discovery.go:77`,
  `internal/tui/termios_unix.go:20`, the log's lines 680 to 686) are
  findings of the debt classes: nolintlint for L2, errcheck for L3.
  They enter the born baseline with the rest and are paid there.
- THE GOSEC COUNT BY RULE IN TESTS (G101 fixture credentials, G304 test
  file paths) is read in L5 (`fix-lint-gosec`), from the uncapped
  output, before any gosec test exclusion is ruled. Not read here.
