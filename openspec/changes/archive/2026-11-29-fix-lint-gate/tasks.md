# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows the
last implementation task (sonnet: the advice's tier for L1, because
the change alters no behaviour and the gate's own oracle is a planted
finding going red); fix-first verdicts get a fix round. Every task
names its ZONE (design section 9) and its ORACLE (design section 8).
Implementers never commit; the master lands by strict pathspec and
re-checks the committed tree. Commands go through `just`. THE ORDER:
this change lands FIRST; `fix-race-battery-shape` lands after it (both
touch the justfile: one owner at a time). A BEFORE red is recorded,
never asserted: its log lands under `TMPDIR` with this change's prefix
(`flg-`), never a bare `/tmp` name. No product file is edited and no
debt is paid here: the debt is L2 to L5's (design section 10). While
the lane runs, before the baseline is born, the lane's own gate runs
with `LINT_BASELINE=$TMPDIR/flg-baseline.txt`, a scratch file the lane
writes with the script's `write` mode on its working tree and never
commits (design 4.1); the master's battery reads the committed file
through the pinned route (design 4.1). The lint form with a dash may be
quoted only inside backticks, and is better described.

- [x] 0. THE OPUS SPEC REVIEW. The review rules on design sections 2
      to 7 (R-L0 to R-L6: the honest recipe, the caps, the two modes,
      the dated debt list against hard rule 9, the directive-form
      guard, and the four scoping rulings that amend SG-1's "no
      path-wide excludes") and on the debt changes' contract (section
      10); its verdict is folded into design.md. ORACLE: the review
      record; `npx --no-install openspec validate fix-lint-gate
      --strict` ends `Change 'fix-lint-gate' is valid`. (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota ran out at about 10:30, so the GLM fallback reviewer took the brief; FIX-FIRST, ten items and the pair's three, folded in one round; a fresh fallback re-review APPROVED, every item folded with its meaning intact, the two judgments of the fix lane verified against the linter's source, with one non-blocking note for the opus confirmation, taken into the implementation brief. THE OPUS CONFIRMATION IS OWED on the record once the quota returns, 23:00 Europe/Zurich, against the same briefs: _work/briefs/spec-review-gates-1.md and spec-rereview-gates-1.md.)
- [x] 1. THE BEFORE RED, recorded from the two logs (zone: none, a
      reading). The lane gate's log (`$TMPDIR/ats-gates-check.log`):
      the lint block in its first thousand lines, then `go vet`'s
      output and a green leg. The battery's log
      (`$TMPDIR/ats-battery-final.log`): line 2 (the void directives),
      lines 3 to 1006 (the findings), line 1007 (332 issues, five
      linters at 50). The tracked count of the void form: 31 dashed
      plus 2 bare-reason lines in eight `cmd/testorama/*_e2e_test.go`
      files; the dispatch's grep over `.` prints 95 because it walks
      the two gitignored build copies under `_work/` (32 each). ORACLE:
      the task's note carries the figures, each with its file and
      line, and the battery's exit line (`error: Recipe
      '_check-committed-full' failed with exit code 1`).
- [x] 2. THE HONEST RECIPE AND THE CAPS OFF (zones A and B). The
      `lint` recipe takes the `if` form in the shebang recipe (design
      2's block verbatim: under this justfile a recipe without a
      shebang runs line by line, and the multi-line `if` across `@`
      lines would not parse): golangci-lint when installed (through
      the script's `check`, task 4), `go vet ./...` only when not, with
      the reduced-leg line printed first. `.golangci.yml` gains
      `issues: max-issues-per-linter: 0`, `max-same-issues: 0` and
      `uniq-by-line: false`, and `linters.exclusions.warn-unused:
      true`. ORACLE: `just -n lint` prints the recipe without a parse
      error; M7: with `golangci-lint` hidden from `PATH` in a
      scratch run, `just lint` prints the reduced-leg line and runs
      `vet` (recorded); with it present, the recipe runs the script
      and never `vet` (the output shows the script's verdict line);
      the caps off: a run prints more than 50 findings for one linter
      (the count for `unused`, `staticcheck`, `gosec`, `errcheck` or
      `contextcheck` read from the output, each above the 50 the
      battery's log printed, recorded), and a text the battery printed
      three times (`rows.Err must be checked`) prints more than three
      after (the same-text cap off, recorded).
- [x] 3. THE 33 DIRECTIVES AND THE CONFIG COMMENT (zones D and B).
      Every void directive in the eight files is rewritten to the
      parsed form with its reason's words kept (a dash in a reason
      becomes a comma or a colon); `.golangci.yml`'s comment (lines 4
      to 6) teaches the parsed form and names the four rulings'
      exclusions as the only path-wide ones. ORACLE: the guard's own
      check over the tracked tree (design 6.3: every `//nolint:` line's
      linter list, the text between the colon and the next `//`, must
      match `^[a-z0-9_]+(\s*,\s*[a-z0-9_]+)*$`) prints nothing, where before
      it printed the 33 (recorded; the `_work/` copies are not tracked
      and not touched);
      `golangci-lint run ./...` prints no "Found unknown linters"
      warning (its line 2 class, recorded); the per-linter count
      before and after the rewrite is recorded, with each moved number
      explained (a directive that now suppresses, or an `unused`
      finding of nolintlint); `gofmt -l` names no file of zone D; the
      e2e package compiles (`go vet ./cmd/testorama/`, recorded).
- [x] 4. THE SCRIPT, `scripts/lint-baseline.sh` (zone C): the `check`
      mode (the directive-form guard first; the run with
      `--output.json.path` into a `mktemp` file under `$TMPDIR`,
      removed on every exit path, `FAIL_ON_WARNINGS=1` in its
      environment; the grouping by package directory
      and linter with `jq`; the comparison and the four verdicts NEW
      KEY, HIGHER, LOWER WITHOUT LOWERING, EQUAL; the red lines per
      key and the summary; exit 1 on red; the linter's own failure
      exit passed through, nothing compared); the `write` mode (the
      birth with no file; the refusal of a new key or a higher count;
      the lowering and the dropping of a key at zero; the header with
      the day and the sha); the file parser (comments, the line shape,
      a positive integer count, no duplicate, sorted; anything else
      fails the script); the `LINT_BASELINE` route; `jq` named when
      absent; the file walk's two branches (git, and `find` with the
      vocabulary gate's exclusions and its fewer-than-ten refusal).
      The script's header comment states its law (who writes the
      file, downward only, the deletion by the last debt change).
      ORACLE (each on a scratch baseline under `$TMPDIR`, the
      committed file untouched): M1, a planted finding in a new key is
      red (and was green before task 2: recorded); M2, a count written
      one lower is red naming both numbers; M3, a finding removed in a
      scratch copy with the file unchanged is red; M4, `write` refuses
      a planted rise and a planted new key and writes nothing, lowers
      a fixed key, drops a key at zero, and births with no file
      present; M6, a scratch directive with a dashed reason is refused
      before the linter runs, naming file and line, and the same file
      without it passes the guard; a scratch file line of the wrong
      shape, a zero count and a duplicate key each fail the script;
      `PATH` without `jq` fails naming it; a linter run that fails for
      another reason (an unknown linter planted in a scratch
      `.golangci.yml`: probed exit 3) is passed through with its code
      and nothing compared; M9, a scratch line carrying one `unused`
      finding and one `errcheck` finding moves both linters' counts by
      one (`uniq-by-line` off; with the flag at its default one of the
      two never prints, recorded); M10, a config-own exclusion rule
      matching no file turns `just lint` red (exit 2, nothing compared;
      with the `Report.Warnings` check absent the comparison reads
      green: recorded).
- [x] 5. THE SCOPING RULINGS IN `.golangci.yml` (zone B): R-L3 (the
      `_test.go` exclusion for `noctx` and `contextcheck`), R-L4 (the
      `std-error-handling` preset), R-L5 and R-L6 as comments stating
      what is NOT excluded and why (so the config carries all four
      rulings: two rules, two refusals), the dead rule
      `cmd/testorama/main.go` to `forbidigo` removed (design 6.2: it
      excluded nothing and is M10's class under the warning), and
      `linters.exclusions.warn-unused: true` (design 3). ORACLE: the
      per-linter count before and after each of
      R-L3 and R-L4 is recorded (the honest reading of what each
      ruling removes, from the script's own grouping); M8: a planted
      `http.Get` without a context in a product file is red; a planted
      `bodyclose` in a `_test.go` file is red (R-L5's bound);
      `golangci-lint config verify` passes; `golangci-lint run` prints
      no `Skipped 0 issues by rules` warning for R-L3's rule, an
      oracle proven non-vacuous by a scratch rule matching no file
      (the warning prints for it, recorded; the scratch rule removed;
      the preset's rules are the linter's own, EXC0001, and are not
      subject to the warning).
- [x] 6. THE CALLERS (zone A): `_check-committed-full`'s lint line
      becomes `just lint` inside the archive subshell (the archive
      carries the justfile and the script, so the two callers cannot
      drift), with the route pinned there:
      `LINT_BASELINE=scripts/lint-baseline.txt just lint` (design 4.1:
      a `LINT_BASELINE` the master exported for a lane run never
      reaches the committed-tree battery). ORACLE: in a scratch clone
      of the working tree at a scratch commit, `just check
      committed-full` reaches the lint leg and prints the script's
      verdict naming `scripts/lint-baseline.txt` (the run may be
      stopped there by hand, the log recorded), and it prints the same
      name with `LINT_BASELINE` exported to a scratch file in the
      invoking shell (the pin holds: recorded); `just check lint` and
      `just lint` print the same verdict on the same tree.
- [x] 7. THE DOCS (zone E): `docs-site/docs/developers/test-strategy.md`
      gains a section "The lint gate's debt list" (the honest recipe,
      the two modes, who writes the file and when, the scratch route
      for a lane, the known cost of a count baseline, the deletion by
      the last debt change) and its gates table rows name the script
      where they say lint; `DEVELOPMENT.md`'s catchup battery row
      says the lint compares with the debt list. The page and
      `DEVELOPMENT.md` are shared: this change's edits land FIRST among
      the four changes in flight (then `fix-race-battery-shape`,
      `fix-load-class-reds`'s L3 paragraph, `quarantine-web-red-set`'s
      L7 paragraph; design 9), so the task waits its turn if another
      holds the page. ORACLE: `just docs
      build` is green with the page; every recipe the section names
      exists in `just --list` (a grep, zero misses); the vocabulary
      gate; no em-dash on an added line (a grep over the diff, zero);
      sentence case.
- [x] 8. THE CODE REVIEW (sonnet, fresh context, by mutation over the
      mutants M1 to M9: the reviewer re-plants at least M1, M3, M6 and
      M9 and reads the script's four verdicts against design 4.2).
      Fix-first verdicts get a fix round. ORACLE: the review record;
      the lane gate `LINT_BASELINE=$TMPDIR/flg-baseline.txt just check`
      green on the lane's tree except where this change's own birth is
      owed (read so, never silently), and its race leg's reds read as
      `fix-race-battery-shape`'s BEFORE red (the six cuts at 20 m and
      the two reds under load, named with their lines in the task
      note), never silently. (THE SONNET REVIEW OF RECORD, 2026-11-29, after the quota returned: by mutation in a clone at b90a1794, every oracle as the spec says: green at 2487 in 193 with the keys summing to 2487; M1 red naming the new key; M2 red "counted 2, recorded 1"; M3 red "fell without the file being lowered"; M6 a dashed directive refused with nothing linted; M7 the reduced leg printing itself; M9 five linters on one line all counted; M10 exit 2; write refusing a rise, lowering counts, dropping stale keys, its Born and Regenerated lines, the birth; the pin reading the committed file with the variable exported to a nonexistent path, the battery stopped by its pid tree; the root probe reading its own tree from an extract inside the clone; the 33 directives with their code identical and reasons intact; the config rulings carried; both spec records present. FIX-FIRST on ONE item: the page's citations stale by the battery's landing, already folded by the master at c61bdac1 before this review's clone was made. Rulings: jq lawful, with one optional line that just lint needs it, added; the dead forbidigo rule recorded; the thirty unused-by-ruling directives left for fix-lint-mechanical.)
- [x] 9. THE MASTER LANDS AND THE BASELINE IS BORN (zones A to E by
      strict pathspec; then zone C's file, the master alone). The code
      lands; on the committed tree the master runs `bash
      scripts/lint-baseline.sh write` (the birth: the file's header
      with the day, the sha and the total), reads its numbers against
      task 3's recorded count, and lands the file as its own commit;
      then the committed-tree battery, whose lint leg is green for the
      first time since 2026-11-06. THE WINDOW'S LAW (design 5): the two
      commits are consecutive, no lane gate is read between them, and
      the master tells the lanes in flight (`fix-load-class-reds`,
      `quarantine-web-red-set`) when the recipe lands and when the
      file is born. ORACLE: the battery's log shows the
      lint leg green with the born file (its verdict line quoted) and
      the legs after it running; `git log` shows the two commits
      consecutive on the branch, nothing between them; the notice to
      the lanes in flight is recorded (its two moments); M5: a planted
      finding in a scratch commit of a scratch clone stops the battery at the lint leg,
      naming the key, before any test runs (recorded, the clone
      removed); `git diff` of the birth commit is the file alone; the
      vocabulary gate on the committed tree.
      (DONE 2026-11-29. Tasks 1 to 8 landed `91c6928c` at 12:15:32: the shebang
      recipe, the caps off, the baseline script, the 33 directives in the
      parsed form, the four rulings in the config, the dead `forbidigo`
      rule removed (design 6.2), the callers, the docs page's section
      FIRST in the page's order, DEVELOPMENT.md's row. THE TRUE COUNT
      the baseline was born from: 2487 findings in 193 keys (product
      1013, test 1474; gosec 1258, bodyclose 269, errorlint 162,
      sqlclosecheck 153, staticcheck 149, rowserrcheck 116, errcheck 108,
      contextcheck 75, unused 71, ineffassign 60, nolintlint 37, noctx 27,
      govet 2), against the 332 the leaking recipe had printed. Task 9:
      the baseline BORN `882bb398` at 12:16:53 from a clone of the committed
      tree, eighty-one seconds after the recipe, nothing between
      (`git log` consecutive); the file's diff is the file alone; the
      notice to the lane in flight sent at both moments. THE CODE
      REVIEW on the fallback (the Claude weekly quota being out), by
      mutation in a clone: every oracle re-run and read true, FIX-FIRST
      on three items, all folded by the master: the page's 23 line
      references shifted by the recipe's fourteen lines; the script's
      root resolved from its own location and tested for a `.git` there
      (an extract inside a checkout had read the outer tree: the
      reviewer's probe, re-run by the master: 2487 read from the
      extract, the plant red in the outer tree); the design's two
      records (design 6.1: R-L3, not R-L4, and the 30 rewritten `noctx`
      suppressions become 30 nolintlint findings at birth, L2's class;
      design 6.2: the dead rule). THE SONNET REVIEW IS OWED on the
      record. THE BATTERY's lint leg on the committed tree
      (`$TMPDIR/mvg-battery-lint.log`): `lint-baseline: green: 2487
      findings in 193 keys, none above the baseline
      (scripts/lint-baseline.txt, 2026-11-29)`, then `race-slot: took
      slot 1 of 2`: the leg after it running, the first green lint leg
      since 2026-11-06. The master's own verification on a pristine
      copy: `$TMPDIR/mvg-flg-verify.log`, `$TMPDIR/mvg-flg2-verify.log`
      (write, check, M1, M6, the probe).)
