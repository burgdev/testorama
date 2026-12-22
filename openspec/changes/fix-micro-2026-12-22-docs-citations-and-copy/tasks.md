# Tasks: fix-micro-2026-12-22-docs-citations-and-copy

THE LAWS: private clone on branch `fix-micro-2026-12-22-docs-citations-and-copy`
at `89e45fd4` (`main` at the dispatch); logs under
`~/.tmp-ci/micro-1222-docs-logs/`; never commit (the master lands by
pathspec); never an install through the symlinked `web/node_modules`
(the docs site's install is its own, private under `docs-site/`);
`dev lint` NOT run (no Go file changes); no design; zero `web/src`, zero
Go, zero migrations, zero config; one heavy gate at a time.
`/usr/lib/go-1.27/bin` first on the PATH in every shell;
`TMPDIR=$HOME/.tmp-ci`. A13's form: this spec-as-list and its
implementation are one pass. THE FORM: the archived micros.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, a sibling
  archived micro (proposal, tasks, its deltas, its assembler), the page's
  thirty-six cited lines beside the justfile at each (the
  enclosing-recipe walk), the vocabulary gate, the design-system
  capability's "The UI copy of the anatomy" and its provenance in the
  `add-ui-page-anatomy` design, the ledger's escape contexts.
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
- [x] 1.3 The pins, written once (`pins.sh` under the lane's logs) and run
  on the untouched tree FIRST: RED at `89e45fd4`, rc 1 — P1 thirty-six
  citations on thirty-one lines, P2a DEVELOPMENT.md's noun, P4 1,056 on
  227, P7 the zone untouched; P2b, P3 and P5 green at the base, as the
  proposal reads them (`10-pins-baseline.log`).

## 2. The spec-as-list (A13: one lane; the deltas by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted
  form): the `test-strategy` letter "The strategy document" carried
  whole with two declared spans (the citation law's paragraph, one
  scenario appended); the `docs` requirement "`DEVELOPMENT.md` writes the
  law's words" ADDED with one scenario; written
  (`30-build-deltas-write.log`), `--check --root` rc 0, zero lost words
  (`31-build-deltas-check.log`).
- [x] 2.2 `proposal.md` (the four items, the reading, the zone, the pins
  and the mutants, the deltas, the returns, "Silent on the brief").

## 3. The items (one lane, one zone map — the proposal's "The zone")

- [x] 3.1 Item 1, the page's thirty-six citations, by exact-text
  replacement; the page's hard wraps kept where a drop shortens one
  line, the one sentence edited across six lines re-wrapped. The
  before and after of each (where = the table row's first cell, or the
  sentence's opening words):

  | # | where | before | after | form |
  | --- | --- | --- | --- | --- |
  | 1 | the tier row "Tier 1, `just test`" | "then web vitest (`justfile:234`)" | "then web vitest" | drop |
  | 2 | the tier row "Tier 2, `just check`" | "…the quarantine check (`justfile:1169`)" | "…the quarantine check" | drop |
  | 3 | the tier row "Tier 3, `just release`" | "the docs build (`justfile:1198`)" | "the docs build" | drop |
  | 4 | the same row | "the e2e package `-timeout 5m` (`justfile:953`)" | "…(`just e2e`)" | fill |
  | 5 | the row "`just test-saturated`" | "one busy loop per core for the whole run (`justfile:323`)" | "…for the whole run" | drop |
  | 6 | the row "`just check committed-full`" | "then the docs leg (`justfile:2193`)" | "then the docs leg (`just battery-docs`)" | fill |
  | 7 | the row "`just testf …`" | "at `-race` (`justfile:855`)" | "at `-race`" | drop |
  | 8 | the row "`just check fast`" | "no forced race (`justfile:867`)" | "no forced race" | drop |
  | 9 | the kind row "Journey (Playwright)" | "one seeded scratch server (`justfile:1889`)" | "one seeded scratch server (`_journey-serve`)" | fill |
  | 10 | the kind row "Visual (Playwright)" | "the same scratch server (`justfile:2050`)" | "the same scratch server (`_journey-serve`)" | fill |
  | 11 | the kind row "On demand" | "the scale family (`justfile:2007`)" | "the scale family (`just scale`)" | fill |
  | 12 | "Precedent: …" | "`just test-saturated` (`justfile:323`) runs" | "`just test-saturated` runs" | drop |
  | 13 | "`just test-saturated` is `bash scripts/stress-run.sh …`" | "(…) (`justfile:323`)." | "(…)." | drop |
  | 14 | "landing sha whose manifest…" | "`just _test-tier2` (`justfile:376`)" | "`just _test-tier2`" | drop |
  | 15 | the same sentence | "at the measured `RACE_P` (`justfile:366`)" | "at the measured `RACE_P`" | drop |
  | 16 | "`-race -count=1` through `just testf …`" | "(…) (`justfile:868`)" | "(…)" | drop |
  | 17 | "take a machine-wide slot before any of their work runs" | "(`justfile:370`, `justfile:589`)" | "(`just _test-tier2`, `just _test-full`)" | fill |
  | 18 | the same | (the pair's second) | (the pair's second) | fill |
  | 19 | "The count is one variable" | "`RACE_SLOTS` (`justfile:340`)" | "`RACE_SLOTS`" | drop |
  | 20 | "The batteries' parallelism is one variable too" | "`RACE_P` (`justfile:361`)" | "`RACE_P`" | drop |
  | 21 | "`just testf '<focus>' <pkg> [timeout]` … is the lane's" | "(…) (`justfile:855`)" | "(…)" | drop |
  | 22 | "`just check fast` … keeps honouring" | "(…) (`justfile:867`)" | "(…)" | drop |
  | 23 | "Eight sites call it" | "`_demo-live` twice (`justfile:1329`," | "`_demo-live` twice," | drop |
  | 24 | the same | "`justfile:1374`)," | (gone with the pair) | drop |
  | 25 | the same | "the SSE stop (`justfile:1403`)" | "the SSE stop (`_demo-all`)" | fill |
  | 26 | the same | "`_demo-stop` (`justfile:1421`," | "`_demo-stop`" | drop |
  | 27 | the same | "its port-holder branch at `justfile:1425`)" | "(its port-holder branch too)" | branch |
  | 28 | the same | "`_demo-clean` (`justfile:1455`)" | "`_demo-clean`" | drop |
  | 29 | the same | "`dogfood-clean` (`justfile:1819`)" | "`dogfood-clean`" | drop |
  | 30 | the same | "`_journey-stop` (`justfile:1913`," | "`_journey-stop`" | drop |
  | 31 | the same | "its port-holder branch at `justfile:1917`)" | "(its port-holder branch too)" | branch |
  | 32 | "The 10k scroll proof …" | "through `just scale` (`justfile:1961`)" | "through `just scale`" | drop |
  | 33 | the same | "which filters the file out (`justfile:1898`)" | "which filters the file out (`just journey`)" | fill |
  | 34 | "on a pristine copy of the commit" | "`just check committed-full` (`justfile:2193`)" | "`just check committed-full`" | drop |
  | 35 | "The docs build in the lane gate" | "the strict docs build last (`justfile:1169`)" | "the strict docs build last (`_docs-build`)" | fill |
  | 36 | "The build takes an exclusive lock" | "before its first step (`justfile:1098`)" | "before its first step (`_docs-build`)" | fill |

  Twenty-three drops, eleven fills, two branches; each fill's recipe read
  in the justfile first (P5). Applied by `apply-item1.py` (each
  replacement asserted to match exactly once; `20-apply-item1.log`):
  36 → 0; `git diff --numstat` +31/−33 (the re-wrapped sentence two
  lines shorter).
- [x] 3.2 Item 2, DEVELOPMENT.md's demo-suite sentence: the noun's two
  words → `testrun`, the one word, by exact-text replacement (one line,
  asserted once). The page's three verb hits untouched (the proposal's
  Item 2).
- [x] 3.3 Item 4, the ledger: one substitution over
  `openspec/FOLLOWUPS.md`, the two characters backslash + backtick →
  backtick, by ``sed 's/\\`/`/g'`` (1,056 before; after: ONE, and it is content —
  below); the proof:
  `diff` empty against `git show HEAD:openspec/FOLLOWUPS.md` through the
  same substitution, and `git diff --word-diff-regex=.` carrying
  backslash deletions alone (`33-followups-proof.log`). THE COUNT AFTER
  IS ONE, not zero: the key validator's `` `/\` `` prefix in its code
  span is content (the base carried one content backslash and the
  escaped closing backtick; the substitution consumes the escape and
  leaves the prefix the Go literal
  `strings.HasPrefix(raw, "/\\")` denotes); P4 exempts those four
  characters alone (`34-followups-the-one-spot.log`). The proofs: `diff`
  empty; the one-char word diff exactly `1056 -\` and nothing else
  (`33b-followups-worddiff.txt`); the byte classes: backslash 2545 →
  1489, every other byte equal, the file −1056 bytes; 162 hunks, the
  last at the file's line 41104 of 41108 — the END appends land past it.

## 4. The pins and the mutants (red, then green; the mutants in copies)

- [x] 4.1 `pins.sh` green on the edited tree: "pins: OK" — P1 0, P2a
  none, P2b none (singular and plural), P3 the empty diff under `web/`,
  P4 0, P5 every name found, P6 the change's files clean, P7 exactly
  the zone (`40-pins-green.log`, again after everything:
  `61-pins-final.log`, "pins: OK").
- [x] 4.2 The mutants, each applied to a SCRATCH copy of the zone under
  the lane's logs `mut/` (never the tree) and read with `ROOT=<scratch>`
  (`mutants.sh`, `41-mutants.log`): M1 one citation put back reds P1;
  M2a the noun put back in DEVELOPMENT.md reds P2a; M2b a two-word
  plural noun on the page reds P2b; M4 one `\`` put back reds P4; the
  scratch removed; the clone green again after the run
  (`42-pins-green-after-mutants.log`). No M3 (item 3 returned). RESULT:
  "4 of 4 red at their pins" — M1 at P1 ONLY, M2a at P2a ONLY, M2b at
  P2b-plural ONLY, M4 at P4 ONLY (9 pins passing beside each); the
  control, an untouched copy, "pins: OK"; the scratch removed
  (`41-mutants.log`).

## 5. The gates

- [x] 5.1 The docs build ONCE, cold, at the end: `./devtool docs build
  --quiet --json` (the pid recorded, the streams closed): `"ok": true`,
  exit 0; the tree clean of tracked rewrites after it (`50-docs-build.log`,
  `51-tree-after-docs-build.log`). RESULT: pid 2232989, its cwd the clone;
  `"ok": true`, exit_code 0, 82,260 ms (cold: the docs site's own install
  first), "Generated static files", `check-explorer-assets: OK`; the
  status before and after the build identical (`51-tree-*.txt`).
- [x] 5.2 `openspec validate fix-micro-2026-12-22-docs-citations-and-copy
  --strict`: "valid", rc 0 (`52-validate.log`; valid before the first edit
  too: `32-validate-spec-before-impl.log`).
- [x] 5.3 The assembler's rooted check at the end: `build-deltas.py
  --check --root <clone>` rc 0, "TOTAL lost words: 0"
  (`53-build-deltas-final.log`: "TOTAL lost words: 0 (test-strategy: 163
  -> 307 words over 2 declared spans; docs: +134 words)").
- [x] 5.4 `./devtool build`: `"ok": true`, rc 0, 8 s, compile slot 1 of 2
  (`54-build.log`).
- [x] 5.5 `bash scripts/check-vocabulary.sh`: "vocab: OK — 3335 files
  walked" (`55-vocab.log`); the L-word nowhere in the untracked change
  folder by hand (the gate walks tracked files alone).
- [x] 5.6 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (both findings pre-existing in `web/` files this lane
  did not touch; `56-typos.log`).
- [x] 5.7 The design-system law cell by hand, once:
  `pnpm exec vitest run tests/designSystemLaw.spec.ts --maxWorkers=2`
  (`web/`): 1 file passed, 105 passed | 1 skipped, 9 s (`57-ds-law.log`);
  nothing under `web/` changed (the status under `web/` empty), the
  cell read as the brief's gate alone (A18: no pair, no UI review).
- [x] 5.8 No `path:line` citation in the change's files, the L-word
  never, the two-word noun nowhere in them (P6: green in
  `61-pins-final.log`).

## 6. The returns (named for the master; A16)

- [x] 6.1 Item 3 RETURNED: the view's copy is a contested ruling (the
  proposal's Item 3): the design-system capability's "The UI copy of the
  anatomy" SHALLs the two words in UI copy; `add-ui-page-anatomy`'s
  design moved the empty title to them on purpose; 287 lines in 83
  files under `web/src` carry them; the brief's three strings would
  split the UI's vocabulary. For the owner (A19).
- [x] 6.2 The cells that pin the two-word ruling by title, and the
  strings the brief did not name (`20-item3-return.log`: twelve cells
  carry the two-word noun in a title, six naming the ruling; 116 cell
  files name the noun; the view's fifteen unnamed strings, seven comment
  lines beside them; `CasesView`'s error subject and `EntityCard`'s
  pruned note the same class).
- [x] 6.3 The page's sixty-two other `path:line` citations (34 files)
  (`15-page-other-line-cites.log`: 62 citations, 34 files) and
  README.md's one noun (the exact patch in `20-item3-return.log` for an
  A8 fold: its feature list's SSE bullet, the noun's two words →
  `testruns`).

## 7. The handoff

- [x] 7.1 The handoff report (the lane-worker skill's format): per item
  what changed; the pins' red and green logs; the mutants' log; the
  COMPLETE files-touched list (the zone: three tracked files + the
  change folder's four); the gates' results; the returns; what the brief
  was silent on and the decisions. Then STOP and PARK for the one GLM
  review (A13, A7). NEVER COMMIT — the master lands by strict pathspec.
