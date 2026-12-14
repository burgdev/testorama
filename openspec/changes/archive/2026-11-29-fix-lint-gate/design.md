# Design: fix the lint gate

Advice carried as content: the opus advisor's answer of 2026-11-29,
kept verbatim at `openspec/advice/2026-11-29-open-questions.md`
(landed `47d4de30`; the gitignored original is
`_work/advice-2026-11-29-open-questions.md`), its LINT sections (a),
(c) and (d) and the ledger's order (item 1), written for the owner's
delegation "Keep finishing all open tasks, use opus advisor if u have
questions." (verbatim). The standing order at the head of
`openspec/FOLLOWUPS.md` governs the landing: commits on the branch,
the committed-tree battery as the last gate. The preface the master
wrote above the advice reconciles the two counts of the void
directives (31 and 95); section 1.3 is this change's reconciliation.

## 1. Context: what exists, verified in the tree at `47d4de30`

(The justfile, `.golangci.yml`, the scripts and the main specs are
unchanged since `3d1b9cc4`, the sha the dispatch named.)

### 1.1 The two lint call sites

- `justfile:687` to `:689`, the `lint` recipe: `@command -v
  golangci-lint >/dev/null && golangci-lint run ./... || go vet ./...`.
  Shell precedence makes it `(installed AND lint) OR vet`: a lint
  failure reaches `vet`, and `vet` is green, so the leg is green.
- `justfile:1980`, inside `_check-committed-full`'s archive subshell:
  `if command -v golangci-lint >/dev/null; then golangci-lint run
  ./...; else go vet ./...; fi`. This one is honest (the battery's log
  is red at the lint), and it is the form the `lint` recipe takes.
- `_ci: fmt lint _test-tier2 ...` (`justfile:944`) and `_ci-release`
  (`justfile:977`) reach the lint through the recipe; CI's pull-request
  job runs `just check` (`.github/workflows/ci.yaml:64`).

### 1.2 The count, whole

`~/.tmp-ci/ats-battery-final.log` (1022 lines; the battery on
`84291c69`): line 2 the void directives, lines 3 to 1006 the findings,
line 1007 the summary. 332 printed and MORE, and TWO CAPS truncate it:
the per-linter 50 (`max-issues-per-linter`, the default: `unused`,
`staticcheck`, `gosec`, `errcheck` and `contextcheck` stand at it) and
the same-text 3 (`max-same-issues`, the default: every text the log
repeats stands at exactly 3, so `rowserrcheck: 3`, `bodyclose: 3` and
`sqlclosecheck: 3` in the summary are the cap, not counts; `rows.Err
must be checked` is printed three times). The lane gate's log
(`~/.tmp-ci/ats-gates-check.log`, 5993 lines) carries the same block in
its first thousand lines and then fell through to `vet`.

### 1.3 The void directives, counted where they are

| Where | Dashed form | Bare reason | Files |
| --- | --- | --- | --- |
| tracked tree (`git ls-files '*.go'`) | 31 (28 `noctx`, 3 `gosec`) | 2 (`errors_e2e_test.go:59`, `:117`) | 8, all `cmd/testorama/*_e2e_test.go` |
| `_work/tail-probe/buildtree/` (gitignored) | 32 | 2 | the same eight, an older copy |
| `_work/resume-probe/buildtree/` (gitignored) | 32 | 2 | the same eight, an older copy |

The dispatch's grep over `.` prints 95 for the dashed form: 31 tracked
plus 64 in the two build copies, which no gate lints and which this
change does not touch (they are scratch, owned by nobody, removed with
their probes). THE NUMBER THIS CHANGE OWES IS 33, in eight tracked
files. The tracked per-file count: `autodiscovery_e2e_test.go` 5,
`configfile_e2e_test.go` 1, `e2e_test.go` 8, `errors_e2e_test.go` 2
(bare), `mcp_e2e_test.go` 5, `testo_e2e_test.go` 5, `tus_e2e_test.go`
4, `upload_url_e2e_test.go` 3.

WHY THEY ARE VOID. golangci-lint v2.15.0 (the box's: `golangci-lint
version`) takes a directive's linter list as the text between the
colon and the explanation separator `//`, split on commas. In the
dashed form the list is `gosec` followed by a dash and the reason's
words, so the filter reads "linters" whose names are `gosec` followed
by a dash and the reason's first words, and `not crypto` (the log's
line 2 lists both strings), warns,
and drops the directive. The bare-reason form `//nolint:noctx (e2e)`
is one "linter" named `noctx (e2e)`. nolintlint caught two of the 33
(the log's lines 674 and 677: "should match"), so nolintlint alone is
not the guard: the design adds one (section 6.3).

### 1.4 What the battery cannot use

The committed-tree battery runs in a `git archive` extract with no
`.git` (`justfile:1974` to `:1976`). `--new-from-rev` and
`new-from-merge-base` read the history; both are out (the advice's
F2). A comparison against a committed file needs no history.

### 1.5 The versions in play

The box: golangci-lint v2.15.0, go 1.27.4, jq at `/usr/bin/jq`, just
1.40.0. CI's action step pins v2.1.0 (a different gate, a ledger item
in the proposal). The script reads the linter's JSON, whose shape
(`Issues[].FromLinter`, `.Pos.Filename`, `.Text`) is stable across v2.

## 2. The honest recipe (RULING R-L0)

```
lint:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    if command -v golangci-lint >/dev/null; then
        bash scripts/lint-baseline.sh check
    else
        echo "lint: golangci-lint is not installed, running go vet (the reduced leg)"
        go vet ./...
    fi
```

The `if` form is the advice's, verbatim in its condition: only a
missing linter reaches `vet`. WHY THE SHEBANG FORM: this justfile has
no `set shell`, so Just runs each `@` line of a recipe WITHOUT a
shebang in its own `sh -c`, line by line (the manual, Multi-Line
Constructs); a multi-line `if` spread over `@` lines is a syntax error
on its second line, and `just lint` would exit 2 before anything is
linted. The shebang form is the one every other gate here uses (all 74
multi-line `if`s in this justfile live in shebang recipes); the one
precedent of a multi-line construct without a shebang, `testf`
(`justfile:644`), is a single `@` line with backslash continuations.
`just -n lint` is the oracle: it prints the recipe without a parse
error. Two additions, each with its reason:

- THE FALLBACK PRINTS ITSSELF. A leg that ran reduced says so; the
  test strategy's finding was a leg that never ran and said nothing.
  The line is the recipe's, before `vet`'s output.
- THE INSTALLED LEG IS THE SCRIPT'S `check`, not a bare run: the
  recipe and the battery must compare against the same file with the
  same code (section 4). A bare `golangci-lint run ./...` would be
  red with 332 findings on day one, which is the state the baseline
  exists to make honest.

## 3. The caps off (RULING R-L1)

`.golangci.yml` gains, under `issues:`:

```
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  uniq-by-line: false
```

and, under `linters.exclusions`, `warn-unused: true`.

WHY THE TWO CAPS OFF: the baseline must be the true count, and two
caps truncate it today: five linters printed "50" (the per-linter cap,
not their count) and three printed "3" (`rowserrcheck`, `bodyclose`,
`sqlclosecheck`: the same-text cap, not their counts). The human
reading of a red run grows with it: every finding prints. That is the
cost of an honest gate, and the debt changes shrink it by zone.

WHY `uniq-by-line: false`: by default (`uniq-by-line`, true) golangci
keeps ONE issue per line, so a second finding on a line that already
carries one is never printed, never counted, never red: a lane that
adds a `noctx` on a line that already carries an `errcheck` sees green
while the true count rose. With the flag off every finding is its own
row, and the baseline's claim ("every finding is counted") is true
(the mutant: section 8, M9).

WHY `warn-unused: true`: by default (false) an exclusion rule that
matches nothing is silent. With it the linter prints a WARNING per dead
rule of the config's own (`Skipped 0 issues by rules: [...]`), so the
rulings' rules cannot die unsaid; task 5's oracle depends on it. The
preset's rules are the linter's own (EXC0001) and are not subject to
it. The warning changes the exit code only on a tree with no findings
and only under `FAIL_ON_WARNINGS=1` (exit 2), which the script sets
(section 4.2, step 2); on a tree with findings it prints, and the
JSON's `Report.Warnings` carries it.

## 4. The baseline script, `scripts/lint-baseline.sh`

### 4.1 The two modes and the two callers

- `check` (the default): run the linter, group, compare, verdict. The
  `lint` recipe calls it; `_check-committed-full` reaches it through
  `just lint` inside the archive (the archive carries the justfile and
  the script), so the two callers cannot drift, and it pins the
  committed file's path when it does (the scratch route, below).
- `write`: the master's regeneration at landing (section 5).
- THE SCRATCH ROUTE: the file's path comes from `LINT_BASELINE`
  (default `scripts/lint-baseline.txt`). A lane runs its gate with
  `LINT_BASELINE=$TMPDIR/flg-baseline.txt`, a file it writes with
  `write` on its working tree and never commits. THE COMMITTED FILE'S
  ROUTE IS PINNED, NOT ASSUMED: the archive subshell runs
  `LINT_BASELINE=scripts/lint-baseline.txt just lint`, so a
  `LINT_BASELINE` the master exported for a lane run never reaches the
  committed-tree battery (unset, it would: the battery would compare
  the archive against a scratch file and read its verdict on the
  wrong list). The pin, not `env -u LINT_BASELINE just lint`, because
  the pin names the file in the recipe a reader sees and holds if the
  script's default ever moves; the unsetting only restores a default,
  in silence. The default file absent reads as an EMPTY list (every
  finding is new: red), never as "nothing to check".

### 4.2 `check`, step by step

1. THE DIRECTIVE-FORM GUARD (section 6.3) runs first and fails the
   script before any linter runs.
2. THE RUN: `golangci-lint run ./... --output.json.path <file>` with
   the file made by `mktemp` under `$TMPDIR` with the template
   `lint-baseline.XXXXXX`, removed on every exit path. The run's
   environment carries `FAIL_ON_WARNINGS=1`, so on a tree with no
   findings a warning (a dead exclusion rule under `warn-unused`, an
   unknown linter in a directive) is exit 2 instead of a silent green.
   The script ALSO fails on any entry of the linter's `Report.Warnings`
   in the JSON output (a dead exclusion rule, or an unknown linter name
   in a directive, is red, not printed): on a tree with findings the exit
   stays 1 and only the JSON carries them (the re-review's note, taken;
   its mutant: section 8, M10). The linter's text output stays on stdout (every finding, the caps
   off), then the verdict. Exit 0: no findings (probed: "0 issues"). Exit 1: findings
   (probed: an unexported unused function; the comparison decides).
   Any other exit, 2 (a warning in the configuration) or 3 and above
   (a failure the linter names: an unknown linter in the
   configuration, probed, a timeout, a typecheck failure): the run
   produced nothing comparable, and the script fails with that exit
   code and says so. It never compares a partial run.
3. THE KEYS: for each issue, the package directory is `dirname` of
   `Pos.Filename`, normalised to a path from the repository root (an
   absolute path is made relative to the working directory, a leading
   `./` dropped); the linter is `FromLinter`. The count per key. A
   file outside the module (the linter never reports one) would be
   its own key, named.
4. THE COMPARISON with the file (parsed under section 4.4):
   - NEW KEY: a counted key the file does not hold: RED.
   - HIGHER: a counted key above its recorded count: RED.
   - LOWER WITHOUT LOWERING: a counted key below its recorded count:
     RED, with the lower number, so the master lowers the file at
     landing (the list stays tight; a stale count is room to hide a
     future finding in).
   - EQUAL: green for that key.
5. THE VERDICT: on red, one line per red key (`lint-baseline: RED:
   <key>: counted N, recorded M`) and a summary naming the file and
   its date; exit 1. On green: `lint-baseline: green: <total>
   findings in <k> keys, none above the baseline (<file>, <date>)`.
6. THE TOOLS: `jq` reads the JSON; the script fails naming it when it
   is absent (never passes silently: law L4, "an oracle that cannot
   check refuses to pass"). GitHub's runners carry jq; the box does.

### 4.3 `write`, the regeneration

- With NO file present (the birth, section 5): every key is written.
- With a file present: the same run and grouping; the script REFUSES
  (exit 1, nothing written) on any NEW KEY or HIGHER count, printing
  them: a regeneration never launders a rise. A LOWER count is
  written at its new value; a key at zero is dropped (the list only
  shrinks). The header is rewritten with the day, the sha (when `git`
  is present; the master runs it in a checkout) and the total.
- Raising a count needs the file deleted first, which is a visible
  diff the review refuses (section 5).

### 4.4 The file, `scripts/lint-baseline.txt`

```
# scripts/lint-baseline.txt: the lint gate's dated debt list
# (openspec fix-lint-gate, design 5). One key a line, sorted:
# <package directory> <linter> <count>. Written by the master only, at
# landing, downward (scripts/lint-baseline.sh write). A lane never
# edits it. The owner changes, by zone, drive the keys to zero:
# fix-lint-mechanical, fix-lint-resources, fix-lint-context,
# fix-lint-gosec; the last deletes this file and the script.
# Born 2026-11-29 at <sha>: <total> findings in <k> keys.
cmd/testorama errcheck 12
internal/commands errcheck 9
...
```

- Lines that start with `#` are comments; every other line is
  `<package directory> <linter> <count>` with a positive integer count.
  A line of any other shape, a count of zero, a duplicate key or an
  unsorted file fails the script (the manifest precedent: the file
  stays honest).
- The keys are sorted in byte order, so a regeneration's diff is one
  line per changed key.

## 5. The baseline as a dated debt list, not a ratchet (RULING R-L2; hard rule 9)

AGENTS.md rule 9 pins the design-system laws' ratchet lists EMPTY.
This file is a different thing, in four checkable ways:

1. DATED. The header names the day of the birth and the sha; every
   regeneration rewrites the day and the sha. A debt list without a
   date is a ratchet.
2. OWNED. Every key lies in a zone of the advice's table (L2 to L5,
   section 10): each class walks the zones Z1 to Z7 and drives its
   keys to zero; a debt change cannot archive while a key of its
   classes remains in its zones. The quarantine (R3) is the precedent:
   a dated, owned list that only lifts.
3. EMPTIED, THEN DELETED. When no key remains, the last debt change
   deletes the script and the file, and `just lint` returns to the
   plain `golangci-lint run ./...`. The ratchet lists must stay empty
   forever; this one is born full on purpose and is gone by design.
4. DOWNWARD ONLY, BY THE MASTER. `write` refuses a rise (section 4.3);
   a lane never edits the file, so it is never a shared file between
   lanes; the master regenerates it at landing, from the committed
   tree, after the change's tests are green and before the
   committed-tree battery.

THE BIRTH, AND ITS WINDOW'S LAW. The file is born by the master,
once, on the committed tree after this change's code lands and its 33
directives parse (the count moves once, section 6.1), as its own
commit, and the battery runs after it: green at the lint leg for the
first time since 2026-11-06. The birth is the one upward move, from
nothing, and its header says so. THE WINDOW between the recipe's
landing and the birth is not airtight by "one sitting" alone: in it
`just lint` compares every finding against an absent file (the empty
list: every finding is new), and `_ci` runs `lint` before
`_test-tier2` (`justfile:944`), so EVERY `just check` on the box, the
siblings' lanes' included (`fix-load-class-reds`,
`quarantine-web-red-set`, neither spec naming `LINT_BASELINE`), is red
at its lint leg for that span. The window's law, three lines: (1) the
two commits are CONSECUTIVE, nothing lands between the recipe and the
file; (2) NO LANE GATE IS READ between them, the master's own
included; (3) the master TELLS the lanes in flight when the recipe
lands and when the file is born, and until the second a lane reads its
lint leg through `LINT_BASELINE=$TMPDIR/<change>-baseline.txt`, a
scratch file it writes with `write` on its own working tree (section
4.1), never as a red of its own. The sentence for the siblings' task
files is theirs to carry (their fix round writes it); this paragraph
is the law it rests on.

THE KNOWN COST, RECORDED. The baseline counts per key, not per
finding: a lane that adds one finding to a key that is already above
zero (a second `errcheck` in `internal/commands`) does not redden the
gate. That is the price of a count baseline, and it is bounded three
ways: the product zones are paid first (the advice's order within each
class), an emptied key that refills is red at once, and every
regeneration reads every number at every landing. A per-finding
baseline (hashes of file and line) was rejected: it breaks on every
refactor, so the file would be regenerated by every lane, which is the
shared file this design avoids.

## 6. The directives and the comment

### 6.1 The 33 rewrites (zone D)

Each directive keeps its linter and its reason's words; the separator
becomes `//`; a dash in a reason becomes a comma or a colon (the copy
law). Examples: the `noctx` directive whose reason is `e2e probe`,
written with a dash, becomes `//nolint:noctx // e2e probe`; the
`gosec` one whose reason is `fixture bytes, not crypto` becomes
`//nolint:gosec // fixture bytes, not crypto`;
`//nolint:noctx (e2e)` becomes `//nolint:noctx // e2e`. No other line
of the eight files changes (the files are otherwise out of this
change's zone; their other findings are the debt classes').

WHAT MOVES. A directive that now suppresses lowers its linter's count
(the 3 `gosec` ones: gosec stays on tests, section 7); one that
suppresses nothing becomes an `unused` finding of nolintlint (L2's
class). The 28 `noctx` ones (30 with the two that never suppressed)
suppress nothing under R-L3 (noctx is out of the gate in `_test.go`
files) and so become nolintlint `unused` findings, 30 more at birth
(nolintlint 7 to 37), L2's class, which deletes them; their rewrite is
still owed: a void
directive is a lie on its line, and the guard (6.3) refuses it. The
per-linter count before and after the rewrite is recorded in the task.

### 6.2 The config comment (zone B)

`.golangci.yml:4` to `:6` is corrected: suppressions are inline, in
the parsed form (`//nolint:<linter> // <reason>`: the linter list ends
at the first `//`, a reason never follows a dash or a space), nolintlint
enforces explanation and specificity, and no path-wide exclude is
added except the four rulings of section 7. A FIFTH EDIT IN ZONE B,
found at implementation: the rule `cmd/testorama/main.go` to
`forbidigo` (from `497a4f23`, the security gates' first change) excluded
nothing, since `forbidigo` was never enabled in any committed config;
under `warn-unused: true` it is M10's dead rule and would redden the
gate at birth. It is removed.

### 6.3 The directive-form guard (zone C, in the script)

The script walks the Go files (`git ls-files '*.go'` in a checkout;
in an extract, `find` with the vocabulary gate's exclusions, and the
same refusal on fewer than ten files: `scripts/check-vocabulary.sh`
is the precedent, both branches). For every line holding `//nolint:`,
the text between the colon and the next `//` (or the end of the line)
is the linter list: trimmed, it must match
`^[a-z0-9_]+(\s*,\s*[a-z0-9_]+)*$` (awk's POSIX spelling:
`^[a-z0-9_]+([[:space:]]*,[[:space:]]*[a-z0-9_]+)*$`): linter names
separated by commas, the blanks around a comma allowed because
golangci trims each name (`//nolint:a, b` is valid for it). No such
line exists today: the regex refuses exactly the 33. Anything else is
VOID, and the script fails naming file and line:
`lint-baseline: void //nolint directive at <file>:<line>: the linter
list is read up to the first //; write //nolint:<linter> // <reason>`.
WHY A GUARD AND NOT NOLINTLINT: nolintlint caught 2 of 33 (section
1.3), and the linter's own filter only WARNS (probed on 2026-11-29:
the void directive leaves the finding on its line reported and prints
`Found unknown linters in //nolint directives`, while the parsed form
suppresses it). WHY IN THIS CHANGE: the config taught the form for three weeks
(section 1.3); a guard is what stops the next lane from being taught
again. It is one awk block, and its mutant is a scratch directive
(section 8, M6). THE GUARD IS TEXTUAL, the linter's parser is not:
golangci reads comments only, the guard reads every line, so a Go
comment or a string that QUOTES the bad form (a line holding
`//nolint:` and, after it, a dash and the reason's words) is refused
too. Such a hit is resolved by REWORDING the line (the bad form is
described, never quoted, on a `//nolint:` line), never by weakening
the guard: a guard with an exception is the next void directive's
door.

## 7. The scoping rulings (the advice's (c)): RULINGS R-L3 to R-L6, each amending SG-1's "no path-wide excludes" openly

The security spec's "Hardened static analysis" says: "Path-wide or
linter-wide excludes for these security linters SHALL NOT be added."
The advice rules four scoped exclusions, and this change carries them
as a MODIFIED requirement rather than silent drift (hard rule 6's
spirit: a ruling, never drift). Each is carried in `.golangci.yml`
with its comment naming the ruling and the reason: R-L3 and R-L4 as
exclusion rules (the preset is a rule too), R-L5 and R-L6 as recorded
REFUSALS, comments stating what is NOT excluded and why (task 5).

- R-L3 `noctx` AND `contextcheck` IN `_test.go` FILES ARE OUT OF THE
  GATE: `path: _test\.go$`, `linters: [noctx, contextcheck]`. WHY:
  they are hygiene linters, not security linters. A test's request
  without a context is harmless (it ends with the binary), and most
  of today's findings and directives are exactly this (`internal/server`'s
  `it_orgs_tenancy_test.go` alone carries 18). WHAT STAYS: a product
  file's `noctx` or `contextcheck` finding is red (a new key or a
  higher count), and L4 (`fix-lint-context`) pays those.
- R-L4 THE `std-error-handling` PRESET for errcheck: `presets:
  [std-error-handling]`. WHY: the standard, well-understood exclusion,
  golangci's own (its v1 default EXC0001): errcheck does not report an
  unchecked `Error return value of ((os.)?std(out|err)\..*|.*Close|.*Flush|os.Remove(All)?|.*print(f|ln)?|os.(Un)?Setenv)`.
  STATED WIDER THAN ITS NAME: it covers `Close` and `Flush`, the print
  family, `os.Remove` and `os.Setenv`, in product code too. The known
  cost: an unchecked `Close` on a written file is a real defect class
  the preset does not see; L3 (`fix-lint-resources`) judges each such
  site it meets, and one that matters gets its check and a test.
- R-L5 `gosec`, `bodyclose`, `sqlclosecheck` AND `rowserrcheck` STAY
  ON TEST FILES: no exclusion. WHY: a leak in a test hides a real leak
  signal (the advice's words).
- R-L6 NO GOSEC TEST EXCLUSION IN THIS CHANGE: G101 (fixture
  credentials) and G304 (test file paths) are ruled only after the
  uncapped count by rule is read, and only if they dominate. That
  reading is L5's (`fix-lint-gosec`), from the output the caps-off
  gate now prints; it is a follow-up (the proposal's ledger).

The born baseline is generated AFTER these rules apply, so its numbers
are the gate's numbers. The counts before and after each rule are
recorded in the task (the honest reading of what each ruling removes).

## 8. The oracles (law L4: a gate is proven red under a named mutant)

The BEFORE is recorded, never asserted: the lane gate's log, green at
the leg with the block in its first thousand lines.

- M1 THE PLANTED FINDING (a new key): a scratch file in a package
  whose key is absent, carrying an unexported function nothing calls
  (`func g() {}`, which the `unused` linter reports; an exported one
  it does not, probed), turns `just lint` RED naming the key. BEFORE
  this change: green (the recipe fell through to `vet`).
- M2 THE COUNT THAT RISES BY ONE: a scratch baseline whose count for
  a non-zero key is written one LOWER than the tree's, OR a second
  finding planted in a non-zero key: RED naming the key, both numbers.
- M3 THE COUNT THAT FALLS WITHOUT LOWERING: a scratch copy of the
  tree with one finding of a non-zero key removed, the file unchanged:
  RED "counted N, recorded M" with N below M.
- M4 THE REGENERATION: `write` with a finding planted (a rise or a new
  key) refuses and writes nothing; `write` after a fix rewrites the
  key lower and drops a key at zero; the birth with no file writes
  every key. Only the master runs `write` (the task says so; the
  script cannot see who runs it, so the law is the review's).
- M5 THE COMMITTED-TREE BATTERY STOPS AT A PLANTED FINDING: in a
  scratch clone at a scratch commit (never the lane's branch), the
  battery's lint leg is RED naming the key, before any test runs.
- M6 THE VOID DIRECTIVE: a scratch `//nolint:noctx` with a dashed
  reason in a tracked file: the guard fails the script before the
  linter runs, naming file and line.
- M7 THE FALLBACK PRINTS: with `golangci-lint` hidden from `PATH` (a
  scratch run), `just lint` prints the reduced-leg line and runs
  `vet`.
- M8 A PRODUCT `noctx` STAYS RED (R-L3's bound): a planted
  `http.Get` without a context in a product file: RED naming the key.
- M9 TWO FINDINGS ON ONE LINE (`uniq-by-line` off): a scratch line
  carrying one `unused` finding and one `errcheck` finding moves BOTH
  linters' counts by one in the script's grouping; with the flag at
  its default one of the two is never printed and its count never
  moves.
- M10 THE LINTER'S WARNING (the re-review's note): a config-own exclusion
  rule matching no file, under `warn-unused: true`, on a tree WITH
  findings: the linter exits 1 and prints the warning, so the comparison
  alone reads green. The script reads `Report.Warnings` from the JSON
  and fails with exit 2, nothing compared. BEFORE: green (probed: the
  warning printed, the counts equal).

## 9. The zones (one owner per file while this change is in flight)

- Zone A, recipes: `justfile` (`lint`, `_check-committed-full`).
- Zone B, the linter's config: `.golangci.yml`.
- Zone C, the script and its file: `scripts/lint-baseline.sh` (new);
  `scripts/lint-baseline.txt` is born by the master alone (task 9).
- Zone D, the directives: `cmd/testorama/autodiscovery_e2e_test.go`,
  `configfile_e2e_test.go`, `errors_e2e_test.go`, `e2e_test.go`,
  `mcp_e2e_test.go`, `testo_e2e_test.go`, `tus_e2e_test.go`,
  `upload_url_e2e_test.go`: 33 lines, nothing else.
- Zone E, the docs: `docs-site/docs/developers/test-strategy.md`
  (the gates table and a section "The lint gate's debt list"),
  `DEVELOPMENT.md` (the catchup battery's row).

THE PAGE IS SHARED: `docs-site/docs/developers/test-strategy.md` has
one owner at a time (AGENTS.md rule 3), and four changes in flight
want a paragraph in it. The order follows the gates' own, and is the
same on both sides of this pair: this change FIRST (the gates table
and the lint section), `fix-race-battery-shape` second (the tiers
table, the slots section, the load contract paragraph),
`fix-load-class-reds`'s L3 paragraph third, and
`quarantine-web-red-set`'s L7 paragraph fourth (the two siblings'
specs carry the order; this section and the race design's section 7
carry it on this side). `DEVELOPMENT.md` is shared under the same
order (this change's catchup battery row, then the race change's
battery rows). Each change's docs task waits its turn; its code
zones do not.

THE ORDER: `fix-lint-gate` lands first; `fix-race-battery-shape`
second (both touch the justfile: one owner at a time). The lane gate's
own lint leg is RED from the moment this change's recipe lands until
the master births the file (task 9): the lane reads its gate with the
scratch route (section 4.1), and the master lands and births in one
sitting, under the window's law (section 5: consecutive commits, no
gate read between them, the lanes in flight told).

## 10. What the debt changes inherit (the advice's (d), carried)

The baseline keys ARE the budgets. Each lane takes a zone of package
directories and drives its keys to zero; file-disjoint zones, two at
a time:

- Z1 `internal/server` product files (`routes_*`, `middleware_*`,
  `tus.go`).
- Z2 `internal/server` `it_*_test.go` (disjoint files from Z1).
- Z3 `cmd/testorama` + `internal/commands`.
- Z4 `internal/query` + `internal/snapshot`.
- Z5 `internal/triage` + `internal/importfmt`.
- Z6 `examples/synthetic` + `plugins/**`.
- Z7 the rest (auth, live, ops, offline, db, netguard, tui).

Classes L2 to L5 each walk the zones; never two lanes in one zone at
once, even of different classes. The master regenerates the file
downward at each landing; the last class's last zone deletes the
script and the file. The review tiers are the advice's (L2 and L3
sonnet; L4 and L5 opus on product files).

WHAT A DEBT LANE SEES, AND ITS ROUTE. The moment a debt change's fix
is in its working tree, `just lint` against the committed file is RED
by LOWER WITHOUT LOWERING (counted N below recorded M): that is the
rule working (section 4.2), never the lane's defect, and never a
reason to edit the committed file. The lane's route: it copies the
committed file to `$TMPDIR/<change>-baseline.txt`, runs
`LINT_BASELINE=$TMPDIR/<change>-baseline.txt bash
scripts/lint-baseline.sh write` on its working tree, which lowers
every key it shrank or emptied and REFUSES any rise or new key (a
planted finding is still red on this route, section 4.3), and reads
its gate with the same `LINT_BASELINE`. The copy's diff against the
committed file is the lane's EVIDENCE of what it removed, each key
with both numbers, quoted in its task note; the master lowers the
committed file at landing, from the committed tree (point 4 above). A
copy that differs from the committed file by anything but lowered
counts is a rise the lane answers for.

## 11. Risks and trade-offs

- A new finding in a non-zero key does not redden the gate (section 5,
  the known cost).
- The count moves once at the birth (the directives parse): recorded,
  and the birth is taken after the rewrite.
- The `std-error-handling` preset is wider than "Close and Flush"
  (R-L4): stated, and L3 judges the sites it meets.
- `jq` is a new dependency of the gate: named by the script when
  absent; present on the box and on the runners.
- The red reading of a gate with the caps off is long (every finding
  prints): the verdict's summary line is last, and the debt changes
  shrink it.
- The window between the recipe's landing and the birth (section 5):
  every `just check` on the box is red at its lint leg for it; the
  window's law bounds it, and the siblings carry its sentence.

## 12. Open questions

None blocking. The gosec test exclusions wait on L5's reading
(R-L6). The CI workflow's own lint step is a ledger item for the day
pull requests resume (the proposal).
