# Tasks: fix-micro-2026-12-24-owner-defaults

THE LAWS: private clone on branch `fix-micro-2026-12-24-owner-defaults`
at `f1873dd8` (`main` at the dispatch); logs under
`~/.tmp-ci/defaults-logs/`; never commit (the master lands by
pathspec); never an install through the symlinked `web/node_modules`;
no design (A13's form: this spec-as-list and its implementation are
one pass); zero `web/`, zero `web/src`, zero migrations, zero justfile;
one heavy gate at a time; `dev lint` ONCE, at the end. The PATH:
`/home/tobias/.nvm/versions/node/v24.13.0/bin:/usr/lib/go-1.27/bin`
first; `TMPDIR=$HOME/.tmp-ci`. THE FORM: the archived micros (the Dec
24 batch-files-default micro nearest) and the previous lanes' rooted
assemblers.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, the ruling's record (whole), AGENTS.md, the
  lane-worker skill, the design-system letter's "The UI copy of the
  anatomy", `web/STYLEGUIDE.md`'s copy laws, the loader
  (`dir.go`'s `decodeDeclaredRepo` and the refusal wordings block),
  the parser's R1, the pin file (`projectsfile_repo_test.go`), the
  API route's cells (`repo_test.go`, `it_repo_test.go`), the keep
  rule's code (`gc_packs.go`'s `PackHeld`, `handleStorageDelete`), the
  cells that pin it (`it_packs_test.go`), the storage page whole, the
  monitoring page's "Disk hygiene" block, the `config` letter's "The
  projects file", the `storage` letter's "Disk hygiene floor", the
  vocabulary gate and its AGENTS.md allowlist entries.
  EVIDENCE: the proposal's "The facts" (every count by the lane's
  greps over the tree at the base); the storage page carries no
  `retained`; the parser's R1 is pinned by three files, the loader's
  cell the only one in the file's mouth.
- [x] 1.2 `just dev-build`: "devtool: built ./devtool"
  (`00-dev-build.log`).
  EVIDENCE: `00-dev-build.log`: "devtool: built ./devtool (instant
  mode: ./devtool <command>)".
- [x] 1.3 `pins.sh` under the lane's logs, run on the untouched tree
  FIRST: RED at `f1873dd8` (`20-pins-baseline.log`): 10 PASS, 6 FAIL —
  P1-scope, P1-scope-UI, P1-old, P3-retained, P3-shape FAIL (the pins
  red at the base), P4-zone FAIL (the zone forms with the items), and
  the legs that stand green at the base as the proposal reads them:
  P2-grep (the loader's source carries no "DELETE" — the leg exists to
  kill the mutant), P2-route-untouched, P3-monitoring-untouched, the
  change-folder legs.
  EVIDENCE: `20-pins-baseline.log`: "pins: 10 PASS, 6 FAIL"; P1-scope
  "x0, want 1", P1-scope-UI "x0, want 1", P1-old "x1, want 0",
  P3-retained "x0, want 1", P3-shape "x0, want 1"; P2-grep "DELETE x0",
  P2-route-untouched "x1", P3-monitoring-untouched "x1".

## 2. The spec-as-list (A13: one lane; the deltas by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted
  form, base rev `f1873dd8`): the `config` requirement "The projects
  file" carried whole with TWO declared spans (the body's half-pair
  attribution, the refusal scenario's THEN); the `storage`
  requirement "Disk hygiene floor" carried whole with TWO declared
  spans (the keep-rule sentence in the letter, the scenario appended);
  written (`10-assembler-write.log`), `--check --root` rc 0, zero lost
  words (`11-assembler-check.log`).
  EVIDENCE: `10-assembler-write.log`: "config :: The projects file
  (MODIFIED): base 921 words -> delta 991 words; declared spans 2"
  (scenarios 5/5); "storage :: Disk hygiene floor (MODIFIED): base 48
  words -> delta 163 words; declared spans 2" (scenarios 1/2); "lost
  words 0" on both; the write run rc=1 only for the proposal and
  tasks not yet written. `11-assembler-check.log`: every check ok, "TOTAL
  lost words: 0", rc 0 (after one repair: the proposal's first draft
  quoted the AGENTS.md law line with the banned word spelled —
  reworded to "the banned synonym" before any gate read it);
  `openspec/specs/{config,storage}/spec.md` untouched (equals the base
  letter).
- [x] 2.2 `proposal.md` (the ruling's three defaults carried, the
  facts, the three items, the zone, the pins and the mutants, the
  deltas, "Silent on the brief": ten decisions).
  EVIDENCE: `proposal.md`, 253 lines: the record's words carried, the
  three items, the zone (four tracked files), P1 to P4 with their
  mutants, the two deltas, ten decisions.
- [x] 2.3 `openspec validate fix-micro-2026-12-24-owner-defaults
  --strict` on the spec-as-list (`60-validate-before-impl.log`).
  EVIDENCE: `60-validate-before-impl.log`: "Change
  'fix-micro-2026-12-24-owner-defaults' is valid", rc 0 (4.7 runs it
  again on the final folder).

## 3. The items (one lane, one zone map: the proposal's "The zone")

- [x] 3.1 The cells FIRST, re-cut, run RED on the untouched product
  code (`30-cells-red-at-base.log`): the R1 cells of
  `TestLoadProjectsFileRepoRefusals` (seven cells) and the spelled-out
  cell of `TestLoadProjectsFileRepoRefusalLines` re-cut to the file's
  tail; the named guard `TestLoadProjectsFileRepoHalfPairTail` added
  (the whole refusal pinned, no "DELETE" in the file's answer). RED at
  the base: the loader answers the parser's wording.
  EVIDENCE: `30-cells-red-at-base.log`, rc 1: "--- FAIL:
  TestLoadProjectsFileRepoHalfPairTail" ("want ... set `url` and
  `provider` together; the file never removes a link ..." got "...
  repo: Set the repository address and the provider together; to
  remove both, use DELETE."), "--- FAIL:
  TestLoadProjectsFileRepoRefusalLines/the_half_pair's_sentence,
  _spelled_out" and the seven R1 subtests of
  `TestLoadProjectsFileRepoRefusals` (each the same got/want pair); the law cells (R2 to R13), L10a/L10b, the
  accepted table, the null rule and `TestLoadDirDeclaredRepo` green
  (only the nine R1 legs fail).
- [x] 3.2 Item 1: AGENTS.md's rule 1 reworded, one sentence, the
  scope words exact (`40-diff-item1.log`).
  EVIDENCE: `40-diff-item1.log`: `AGENTS.md` +4/-2, the rule-1 block
  alone: "in / code, identifiers, URLs and the specs; UI copy follows
  the / design-system law (the two words in sentence case);" with the
  banned-synonym clause kept whole on its own line (decision 10: the
  vocabulary gate's allowlist matches by line).
- [x] 3.3 Item 2: `internal/config/dir.go` — the `declaredRepoHalfPair`
  constant (the refusal wordings block, its provenance named), the
  R1 branch answering the file's tail, the L10c doc comment and the
  block comment re-cut (`41-diff-item2.log`).
  EVIDENCE: `41-diff-item2.log`: `dir.go` +21/-9: the constant with its
  comment, the branch ("repo: "+declaredRepoHalfPair), the L10c
  comment (R1 the file's own tail, R2 to R13 the law's words verbatim),
  the const-block comment; the parser's R1 verbatim at its site
  (P2-route-untouched green); the test file +51/-14 (the header, the
  `repoHalfPairTail` constant, the seven re-cut cells, the spelled-out
  cell, the guard).
- [x] 3.4 Item 3: the storage page's sentence (`42-diff-item3.log`):
  the one-sentence paragraph in the object-layout section, after the
  attachments paragraph.
  EVIDENCE: `42-diff-item3.log`: `database-storage.md` +4/-0, the
  paragraph alone ("A run's storage delete keeps a pack that a live
  attachment or / run-artifact row still names a member of, and the
  response's / `retained` count tells how many packs were kept.");
  the Retention sweep bullet, the ladder and `monitoring.md`
  untouched (`97-diff-stat.log`: the diff stat is exactly the four
  tracked files).
- [x] 3.5 The cells GREEN on the tree (`31-cells-green.log`); the pins
  green (`70-pins-green.log`).
  EVIDENCE: `31-cells-green.log`: "ok github.com/burgdev/testorama/
  internal/config 1.107s" (the re-cut family, -race, -count=1, under
  the compile slot); `70-pins-green.log`: "pins: 17 PASS, 0 FAIL" (all
  legs, the cells included).

## 4. The proofs

- [x] 4.1 The mutants, each in a COPY of the touched file under the
  lane's logs `scratch/` (a copy of the tree; the mutant applied to
  the copy; the focused cells run there under the compile slot at the
  devtool's cap), each red (`71-mutants.log`); the tree untouched
  throughout (`72-tree-after-mutants.txt`).
  EVIDENCE: `71-mutants.log`, "mutants: summary rc=0", four mutants
  each "MUTANT KILLED by exactly its pins": M1 the old AGENTS.md
  wording put back: P1-old, P1-scope, P1-scope-UI; M2a the parser's
  wording leaking back through the call (the old R1 branch restored
  in a copy of `dir.go`): P2-cells (the guard, the re-cut cells and
  the spelled-out cell red — the wording rides the call, so the
  source grep stays clean); M2b the parser's wording leaking back
  into the source (the constant's value rewritten to the parser's
  message in a copy of `dir.go`): P2-cells and P2-grep (the "use
  DELETE" rides the copy); M3 the page's sentence removed: P3-retained
  and P3-shape. `72-tree-before-mutants.txt` and
  `72-tree-after-mutants.txt` identical (the four tracked files'
  sha256).
- [x] 4.2 `./devtool build` (`80-build.log`).
  EVIDENCE: `80-build.log`: `"ok": true`, exit 0, 15.8 s, "GOFLAGS=-p=4
  GOMAXPROCS=4 just build".
- [x] 4.3 The loader's cells through the compile slot
  (`81-cells-focused.log`): the `TestLoadProjectsFile` family and
  `TestLoadDirDeclaredRepo` over `./internal/config` (the touched
  family), through the devtool; the API route's cells untouched and
  still green (`82-route-cells-repo.log`, `82-route-cells-server.log`):
  `TestParseRepoAddressRefusals` over `./internal/repo` and
  `TestRepoRefusalFamiliesE2E` over `./internal/server`; the keep
  rule's own cell, cited by the storage delta's scenario, green too
  (`82b-keep-rule-cell.log`).
  EVIDENCE: `81-cells-focused.log`: `"ok": true`, 2.5 s, "compile-slot:
  took slot 1 of 2"; `82-route-cells-repo.log`: `"ok": true`, 1.4 s;
  `82-route-cells-server.log`: `"ok": true`, 44.0 s; 
  `82b-keep-rule-cell.log`: `"ok": true`, 11.1 s
  (`TestP13ManualDeleteKeepsAHeldPack`).
- [x] 4.4 `dev lint` ONCE, at the end (`85-lint.log`).
  EVIDENCE: `85-lint.log`: `"ok": true`, 75.7 s, "lint-directives:
  green: 1410 Go file(s) walked", "0 issues.".
- [x] 4.5 The docs build ONCE, cold, at the end, through the devtool
  (`"ok": true`; the tree clean after it) (`90-docs-build.log`,
  `91-tree-after-docs-build.txt`).
  EVIDENCE: `90-docs-build.log`: `"ok": true`, exit 0, 135 s, cold
  ("docs cold: no docs-site/node_modules" before it; the build made
  the docs site's own private install under `docs-site/node_modules`,
  never through the symlinked `web/node_modules`); Docusaurus strict
  compiled, 782 generated pages. `91-tree-before-docs-build.txt` and
  `91-tree-after-docs-build.txt` identical (the four tracked files
  and the change folder). The built page renders the sentence:
  `docs-site/build/self-hosting/database-storage/index.html` carries
  "A run's storage delete keeps a pack that a live attachment or" and
  `retained` once. The sweep after it: no process of the build alive
  (the only processes with a cwd under the clone are the session's
  own LSP servers: typos-lsp, opengrep, ast-grep, gopls).
- [x] 4.6 `bash scripts/check-vocabulary.sh` and the same grep over
  the untracked files by hand (`93-vocab.log`); `./devtool typos`
  (`94-typos.log`).
  EVIDENCE: `93-vocab.log`: "vocab: OK — 3428 files walked, no stray
  L-word outside the 44 allowlisted legitimate uses" — after one
  repair: the first rule-1 wrap split the banned-synonym clause
  across lines, and the gate's AGENTS.md allowlist entry (a
  line-content match) missed it; the clause rewrapped whole on one
  line, no allowlist change (decision 10 in the proposal). The change
  folder grepped by hand: the L-word x0. `94-typos.log`: `"ok": true`,
  "2 findings over 5297 files ... at or under the dictionary's
  recorded count 2" (both pre-existing under `web/`; none in this
  change's files).
- [x] 4.7 `openspec validate … --strict` after the items
  (`95-validate-final.log`); the assembler's `--check --root` again
  (`96-build-deltas-final.log`); the pins a last time on the final
  tree (`96b-pins-final.log`); the diff stat and the zone
  (`97-diff-stat.log`).
  EVIDENCE: `95-validate-final.log`: "Change
  'fix-micro-2026-12-24-owner-defaults' is valid", rc 0.
  `96-build-deltas-final.log`: every check ok, "TOTAL lost words: 0",
  rc 0 (after one repair: decision 10's first draft spelled the
  banned word — reworded). `96b-pins-final.log`: "pins: 17 PASS, 0
  FAIL" (the cells included). `97-diff-stat.log`: four tracked files,
  +80/-25 (`AGENTS.md` +4/-2, `database-storage.md` +4/-0, `dir.go`
  +21/-9, `projectsfile_repo_test.go` +51/-14); the change folder four
  files; the zone exactly the four tracked files and the change
  folder.
