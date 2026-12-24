# Tasks: fix-micro-2026-12-24-batch-files-default

THE LAWS: private clone on branch `fix-micro-2026-12-24-batch-files-default`
at `a0068c98` (`main` at the dispatch); logs under
`~/.tmp-ci/batch-default-logs/`; never commit (the master lands by
pathspec); never an install through the symlinked `web/node_modules`; no
design (A13's form: this spec-as-list and its implementation are one
pass); zero `web/`, zero `web/src`, zero migrations, zero justfile; one
heavy gate at a time; `dev lint` ONCE, at the end. The PATH:
`/home/tobias/.nvm/versions/node/v24.13.0/bin:/usr/lib/go-1.27/bin` first;
`TMPDIR=$HOME/.tmp-ci`. THE FORM: the archived micros (the Dec 24
ci-and-docs micro nearest) and the previous lanes' rooted assemblers.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, the ruling's record (whole), AGENTS.md, the
  lane-worker skill, the two registrations and their wiring, the adaptive
  laws (`initialLiveSize`, `growIfFast`, `throttle`), the backpressure
  pins (`newBpAgent`, pins 8 and 9), the existing in-process harnesses
  (`captureOutput`, `Watch` end to end, `Run --help` captured), the CLI
  page's paragraph, the storage page's subsection, the docs letter, the
  `cli` letter's "Live agent" requirement, the generator and the drift
  gate, the alpha.7 note. The inventory: FIVE places carry the default
  500 outside history (the two registrations, the backpressure test
  file, the CLI page, the letter); `Upload`'s 256 is another flag.
  EVIDENCE: the proposal's "The facts" (every count by the brief's own greps: `git grep` over the tree at the base); the storage page's subsection and the docs letter name no default of the flag; the generated reference page is gitignored (`docs-site/.gitignore`).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
  EVIDENCE: `00-dev-build.log`: "devtool: built ./devtool (instant mode: ./devtool <command>)", 1.4 s.
- [x] 1.3 `pins.sh` under the lane's logs, run on the untouched tree
  FIRST: RED at `a0068c98` (`20-pins-baseline.log`): P1's grep two sites
  at 500; P3 the CLI page's line; the built binary's help "(default 500)"
  on both commands. P4 (the zone) red at the base: the zone forms with
  the items.
  EVIDENCE: `20-pins-baseline.log`, 8 PASS, 7 FAIL, rc 1: P1-grep "run.go 50 x0 500 x1; watch.go 50 x0 500 x1"; P1-grep-whole two files; P3-docs "500-by-default x1 and (default `50`) x0"; P3-docs-whole one line; P3-help-run and P3-help-watch "(default 50) x0, 500 x1" (the binary built from the base under the slot); P4-zone the change folder alone; green at the base as the proposal reads them: P1-upload-untouched (256), P3-history (the alpha.7 note stands), the change's files (no path:line, no L-word, no em dash in a heading).

## 2. The spec-as-list (A13: one lane; the delta by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted
  form, base rev `a0068c98`): the `cli` requirement "Live agent" carried
  whole with ONE declared span (the growth scenario's WHEN and THEN
  re-cut; the scenario "The default ceiling holds the live batch size at
  50" appended in the same span); written
  (`10-assembler-write.log`), `--check --root` rc 0, zero lost words
  (`11-assembler-check.log`).
  EVIDENCE: `10-assembler-write.log`: "cli :: Live agent (MODIFIED): base 216 words -> delta 298 words; declared spans 1", scenarios base 4, delta 5, the anchor found once; `11-assembler-check.log`: every check ok, "TOTAL lost words: 0; TOTAL gained outside the declared spans: 0", rc 0; `openspec/specs/cli/spec.md` untouched (equals the base letter).
- [x] 2.2 `proposal.md` (the owner's words verbatim, the facts, the four
  items, the zone, the pins and the mutants, the delta, "Silent on the
  brief": nine decisions).
  EVIDENCE: `proposal.md`, 221 lines: the words verbatim, the facts, four items, the zone, the pins P1 to P4 with their mutants, the delta, nine decisions.
- [x] 2.3 `openspec validate fix-micro-2026-12-24-batch-files-default
  --strict` on the spec-as-list (`60-validate-before-impl.log`).
  EVIDENCE: `60-validate-before-impl.log`: "Change 'fix-micro-2026-12-24-batch-files-default' is valid", rc 0 (run once the change folder was whole; the items touch no file of it, and 4.7 runs it again on the final folder).

## 3. The items (one lane, one zone map: the proposal's "The zone")

- [x] 3.1 The cells FIRST, run RED on the untouched product code
  (`30-cells-red-at-base.log`): `TestPin10TheDefaultIsFiftyInTheHelp`
  red on both commands (the help renders "(default 500)" and lacks the
  two phrases the default needs); `TestPin11TheCeilingIsTheFlagValue`
  red on its default leg (1000 files read 50, 50, 100, 100, 200, 200,
  300, want twenty 50s) and green on its passed leg (a passed ceiling is
  honoured at the base too). Pins 8 and 9 on the re-cut helper green at
  the base (`32-pins89-recut-at-base.log`).
  EVIDENCE: `30-cells-red-at-base.log`, rc 1: "--- FAIL: TestPin10TheDefaultIsFiftyInTheHelp/run" and "/watch" (each four lines: the default rendered "(default 500)", "still names 500", lacks "up to this value", lacks "at the default the size stays 50"); "--- FAIL: TestPin11TheCeilingIsTheFlagValue/the_default_holds_the_size_at_50": "the batches read [50 50 100 100 200 200 300], want [50 x20] (1000 files)"; the passed leg green. `32-pins89-recut-at-base.log`: `ok github.com/burgdev/testorama/internal/commands 8.156s` (pins 8 and 9 under the helper's new parameter).
- [x] 3.2 Item 1: both registrations default to 50, the help's words true
  to it (`40-diff-item1.log`).
  EVIDENCE: `40-diff-item1.log`: `run.go` +1/−1 and `watch.go` +1/−1, the one line each: `fs.Int("batch-files", 50, "… up to this value … at the default the size stays 50")`.
- [x] 3.3 Item 2: `newBpAgent` takes its ceiling (pins 8 pass 50, the
  default; pins 9 pass 500, a passed value: their sequences unchanged);
  `newBpServer` gains the create route the `Watch` lane needs;
  `TestPin10TheDefaultIsFiftyInTheHelp` and
  `TestPin11TheCeilingIsTheFlagValue` added; the file's header names
  pins 10 and 11 (`41-diff-item2.log`).
  EVIDENCE: `41-diff-item2.log`: `backpressure_test.go` +147/−15: the header, two imports (`slices`, `cienv`), the create route, `newBpAgent(…, n, ceiling)` with its five callers, the two cells with `flagLine`, `bpResults` (the package's `writeResults` is another shape) and `repeatInt`.
- [x] 3.4 Item 4: the CLI page's paragraph ("(default `50`)", the size
  stays at 50 at the default, a larger `--batch-files` lets it grow);
  the storage page untouched (names no default of the flag); the
  reference page untouched by hand (`42-diff-item4.log`).
  EVIDENCE: `42-diff-item4.log`: `docs-site/docs/send-results/cli.md` +5/−3, the paragraph's first sentence alone; `97-diff-stat.log`: zero diff under `docs-site/docs/self-hosting/database-storage.md`, `docs-site/docs/reference/cli.md`, `openspec/specs`, `web/src`, `internal/commands/upload.go`, `CHANGELOG.md`.
- [x] 3.5 The cells GREEN on the tree (`31-cells-green.log`); the pins
  green (`70-pins-green.log`).
  EVIDENCE: `31-cells-green.log`: `ok github.com/burgdev/testorama/internal/commands 9.418s` (pins 8, 9, 10, 11, -race); `31b-cells-green.json`: the two new cells `"ok": true`, 3.1 s; `70-pins-green.log`: 16 PASS, 0 FAIL, rc 0 (P1-grep 1/1 and 0 at 500; P3-docs 500-by-default x0, (default `50`) x1; P3-help-run and -watch "(default 50) x1, 500 x0" on the binary built from the tree; P4-zone exact).

## 4. The proofs

- [x] 4.1 The mutants, each in a COPY of the touched file under the
  lane's logs `scratch/` (a copy of the tree; the mutant applied to the
  copy; the focused cells run there under the compile slot at the
  devtool's cap), each red (`71-mutants.log`); the tree untouched
  throughout (`72-tree-after-mutants.txt`).
  EVIDENCE: `71-mutants.log`, "mutants: summary rc=0", six mutants each "MUTANT KILLED by exactly its pins": M1a `run.go` at 500: P1-grep, P1-grep-whole, P3-help-run, the cells' `TestPin10…/run` alone; M1b `watch.go` at 500: P1-grep, P1-grep-whole, P3-help-watch, `TestPin10…/watch`, `TestPin11…/the_default…` ("[50 50 100 100 200 200 300]"); M2a the ceiling a constant 500: `TestPin11` both legs (the passed leg reads "[50 50 100 100 200 200 400 400 500 500 200]"); M2b a constant 50: the passed leg alone (fifty-four 50s); M2c `growIfFast` without its cap: both legs ("[… 400 400 800 400]"); M3 the page at "(default `500`)": P3-docs and P3-docs-whole. `72-tree-before-mutants.txt` and `72-tree-after-mutants.txt` identical (the four tracked files' sha256). The copies: `scratch/M1a-run-500 … M3-docs-500/` (hard links to `scratch/pristine`, the mutated file rewritten after its link was removed).
- [x] 4.2 `./devtool build` (`80-build.log`).
  EVIDENCE: `80-build.log`: `"ok": true`, exit 0, 1.6 s, "compile-slot: took slot 1 of 2".
- [x] 4.3 The focused cells of `./internal/commands` through the
  devtool (`81-cells-focused.log`); the reference page's drift gate,
  `./cmd/gendocs-cli` whole (`82-gendocs-drift-gate.log`).
  EVIDENCE: `81-cells-focused.log`: `just testf . ./internal/commands`: `"ok": true`, `ok … 21.435s` (-race, -count=1, the package whole: neither heavy nor serial). `82-gendocs-drift-gate.log`: `./cmd/gendocs-cli` whole `"ok": true`, 4.9 s, run before the docs site's toolchain was installed (its compile leg skips there, by the gate's own law). `82b-gendocs-drift-gate-v.log`: the same cells verbosely AFTER the docs build's private install: `TestCLICaptureAgainstFreshBinary` PASS (the help captured from a freshly built binary), the scanner leg PASS on both pages, `TestGeneratedReferencesCompileAsMDX/cli.md` PASS (the regenerated page compiles as MDX with the new help text), `ok … 7.938s`.
- [x] 4.4 The docs build ONCE, cold, at the end, through the devtool
  (`"ok": true`; the tree clean after it) (`90-docs-build.log`,
  `91-tree-after-docs-build.txt`); the regenerated reference page read
  once for P3 (`92-reference-page.txt`).
  EVIDENCE: `90-docs-build.log`: `"ok": true`, exit 0, 114 s, cold ("cold: no docs-site/node_modules" before it; `_docs-install` made the docs site's own private install), "gendocs-cli: cli.md (17 commands) + config.md (74 keys) staged", Docusaurus strict compiled, "check-explorer-assets: OK". `91-tree-before-docs-build.txt` and `91-tree-after-docs-build.txt` identical (the four tracked files and the change folder). `92-reference-page.txt`: the generated page's `run` and `watch` lines end "(default 50)" (`upload`'s "(default 256)"); the two other "(default 500)" of that page are another command's `--chunk`; the built reference HTML: "(default 50)" after `--batch-files` twice, "(default 500)" never; the built send-results page: "(default 50)", no 500-by-default spelling, the example clause present. The sweep after it: no process of the build alive (the only processes with a cwd under the clone are the session's own LSP servers).
- [x] 4.5 `dev lint` ONCE, at the end (`85-lint.log`).
  EVIDENCE: `85-lint.log`: `"ok": true`, "lint-directives: green: 1407 Go file(s) walked", "0 issues.", 75.5 s.
- [x] 4.6 `bash scripts/check-vocabulary.sh` and the same grep over the
  untracked files by hand (`93-vocab.log`); `./devtool typos`
  (`94-typos.log`).
  EVIDENCE: `93-vocab.log`: "vocab: OK — 3423 files walked, no stray L-word outside the 44 allowlisted legitimate uses"; the gate's source is `git ls-files`, so the change folder was grepped by hand: no L-word; its three "test run" lines are the standing letter's own words carried whole (outside the span). `94-typos.log`: `"ok": true`, "2 findings over 5276 files … at or under the dictionary's recorded count 2" (both pre-existing under `web/`; none in this change's files).
- [x] 4.7 `openspec validate … --strict` after the items
  (`95-validate-final.log`); the assembler's `--check --root` again
  (`96-build-deltas-final.log`); the pins a last time on the final tree
  (`96b-pins-final.log`); the diff stat and the zone (`97-diff-stat.log`).
  EVIDENCE: `95-validate-final.log`: "Change 'fix-micro-2026-12-24-batch-files-default' is valid", rc 0. `96-build-deltas-final.log`: every check ok, "TOTAL lost words: 0", rc 0. `96b-pins-final.log`: 16 PASS, 0 FAIL, rc 0. `97-diff-stat.log`: four tracked files, +154/−20 (`cli.md` +5/−3, `backpressure_test.go` +147/−15, `run.go` +1/−1, `watch.go` +1/−1); the change folder three files (373 lines); the zone exactly the four tracked files and the change folder.
