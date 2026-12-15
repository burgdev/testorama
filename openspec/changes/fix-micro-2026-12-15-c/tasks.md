# Tasks: fix-micro-2026-12-15-c

THE LAWS: private clone at `~/.tmp-ci/micro-1215c` on branch
`fix-micro-2026-12-15-c` from `8d772194fb8f65a75451513c924a5454170bbf06`
(that commit is `main`; the change contains only its own files on top of
it); the worktree READ-ONLY; logs under `~/.tmp-ci/micro-1215c-logs/`;
`TMPDIR=~/.tmp-ci`; no design; zero `web/src`; zero product code; test
mechanics only. The owner's words are spec content, carried verbatim in
the proposal.

## 1. The measure

- [x] 1.1 The clean seed's window, read before anything ran (`00-baseline-titles.txt`): sixteen testruns in `demo`, the newest with 0 results, three listed titles containing "nightly" at indexes 13, 14 and 15 — the reason a short run stays green and the "nightly" preference is load-bearing on a clean seed.
- [x] 1.2 Alone on the clean seed: `7 passed (28.7s)` (`journey-A-alone-clean-seed.log`).
- [x] 1.3 The master's two measurements carried: the file alone repeated 6 green (42/42); `live-resume-reset` then the file in file order, each repeated 3, green (27/27). The pair is NOT the reproducer; the hypothesis that one file caused the red is not claimed.
- [x] 1.4 The condition, through the public API alone (`make-condition.sh`, `fill-condition.py`, in the logs folder): twenty testruns `Micro 1215c condition #1` … `#20`; #1 to #19 with ONE passed result of the same case and finished; #20, the newest, EMPTY (`01-make-condition.txt`, `01b-fill-condition.txt`, `02-condition-titles.txt`).
- [x] 1.5 The red under the condition, the OLD setup, with the temporary diagnostic logging the twenty newest right before the fixture (removed before the commit): `1 failed, 6 did not run`; `expect(results.length).toBeGreaterThan(0)` received 0; the fallback chose `Micro 1215c condition #20` (`journey-B-old-setup-under-condition.log`).

## 2. Item 1: the fixture's anchor choice, by need and never by position

- [x] 2.1 `web/tests/journey/helpers.ts`: `firstRunWithResults` and `NoRunWithResultsError` (the preferred runs first, then the rest, each group in listing order; results listed once per run; the named error when every run is empty).
- [x] 2.2 `web/tests/journey/product-follow-ups-batch-3.e2e.ts`: the setup chooses through the helper; the "nightly" preference kept; J7's history-preference loop untouched; the diagnostic gone (`grep -c 'DIAG micro'` = 0).
- [x] 2.3 The fix under the condition: `7 passed (30.3s)`, the anchor `Micro 1215c condition #19` (`journey-C-fix-b-under-condition.log`).
- [x] 2.4 `web/tests/journeyAnchorRun.spec.ts` (vitest; the journey directory carries no `*.spec.ts` by its own law): nine cells over the table — an empty newest run is skipped; a "nightly" run with results wins; "nightly" in any case; order kept inside each group; a run listed once; a caller's preference; all empty throws the named error with the walk order; an empty listing throws; the error's name. Alone: `9 passed` (`vitest-focused.log`).

## 3. Item 2: `live-resume-reset.e2e.ts` removes the runs it creates (hygiene)

- [x] 3.1 The run's id read off the 201 answer and handed to the cleanup the moment it exists (`onRunCreated`); the removal in each cell's `finally` through `DELETE /api/v1/projects/demo/testruns/{id}` (the public API's delete: hide with purge intent, 202 — `internal/server/routes_hiding.go`), its status logged and never asserted.
- [x] 3.2 The cell's LAST step: `GET …/testruns?limit=50` holds no run titled "W2 reset journey" (`expectNoOwnRunLeft`).
- [x] 3.3 The `beforeAll` sweep of a kept scratch server's pre-fix leftovers (the spec's "every cell passes on both a clean seed and a grown one"), so each last step reads its own cell's cleanup.
- [x] 3.4 Green with the cleanup: `4 passed (25.1s)` repeated twice; the four runs created, none visible after (four under `show=hidden`) (`journey-D-w2-with-cleanup.log`).

## 4. The mutants (each red, then restored)

- [x] 4.1 M1 — the OLD setup under the condition (HEAD's file swapped in): `1 failed, 6 did not run`, line 239, received 0 (`journey-M1-old-setup-under-condition.log`); restored.
- [x] 4.2 M2 — the helper returns the first run regardless of its results: the vitest spec `7 failed | 2 passed (9)` (`mutant-M2-vitest.log`) AND the journey under the condition `1 failed, 6 did not run` (the empty pick reaches `results[0].id`; `journey-M2-helper-first-regardless.log`); restored.
- [x] 4.3 M3 — W2's cleanup dropped: `2 failed`, each cell's last step naming its own leftover (`journey-M3-w2-cleanup-dropped.log`); restored, then `2 passed (12.3s)` with the mutant's leftover swept by the `beforeAll` and none left after (`journey-E-w2-restored-green.log`).

## 5. The delta ruling

- [x] 5.1 Read `openspec/specs/journey-battery/spec.md` and `openspec/specs/test-strategy/spec.md`. Ruling: `A journey states its own preconditions` keeps its body's letter (the sentence read is in the proposal; item 1 brings one journey under it); ONE scenario added, `The newest testruns are journey-made`, stating the acceptance. No sentence demands that cells clean what they create, and none is added (the owner's ruling, returned to the queue).
- [x] 5.2 The ONE `MODIFIED` delta `specs/journey-battery/spec.md` through the rooted assembler (`~/.tmp-ci/micro-1215c-logs/build-deltas.py`, not committed): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0` (369 words in, 474 out; `gate-deltas-check.log`). No other open change touches `journey-battery`.

## 6. The gates

- [x] 6.1 The two journey files in file order on ONE fresh seed (`just journey-clean`, then `just _journey-serve` on the private port 8961, the served asset identical to `web/dist`): `18 passed (1.4m)` — `live-resume-reset` (2 cells × repeat-each 2), then `product-follow-ups-batch-3` (7 × 2); each of the four W2 runs removed with `DELETE answered 202`; none visible after (`journey-G-gate-two-files-fresh-seed.log`).
- [x] 6.2 The vitest spec alone: `9 passed` (`vitest-focused.log`); the whole web unit suite ONCE through `./devtool web test` (`TESTORAMA_WEB_WORKERS=4`): rc 0 in 379 s — token-lint OK (121 `var()` refs + 14 quoted, all defined), vocab OK (3164 files), quarantine OK (325 spec files walked), `vue-tsc -b` OK, vitest `325 files passed`, `5388 passed | 1 skipped (5389)`, eslint `0 errors, 108 warnings` (all pre-existing `vue/one-component-per-file`, none in this change's files) (`web-test.log`).
- [x] 6.3 `openspec validate fix-micro-2026-12-15-c --strict`: "Change 'fix-micro-2026-12-15-c' is valid" (`--all --strict`: 30 passed, 0 failed; `gate-validate.log`).
- [x] 6.4 `bash scripts/check-vocabulary.sh` with the change staged (the gate walks `git ls-files`): "vocab: OK — 3168 files walked, no stray L-word outside the 41 allowlisted legitimate uses" (`gate-vocab.log`).
- [x] 6.5 `./devtool typos`: "typos: OK — 2 at or under the dictionary's recorded count 2" (2 findings over 4608 files, both pre-existing: `web/src/views/TestRunReportView.vue:7079`, `web/tests/navRailRound3.spec.ts:6`; `gate-typos.log`).
- [x] 6.6 `./devtool lint` ONCE, at the end: rc 0 in 63 s — "lint-directives: green: 1257 Go file(s) walked, no void //nolint directive", "0 issues." (`gate-lint.log`). `./devtool token-lint`: the devtool answers "unknown command" (`gate-token-lint-devtool.txt`); the token lint is `scripts/token-lint.sh`, run inside `./devtool web test` (6.2).
- [x] 6.7 A18: `git diff --stat -- web/src` empty; zero product code, zero migration, zero Go; four test files and the change folder.

## 7. The clone commits and review

- [x] 7.1 One commit by strict pathspec on `fix-micro-2026-12-15-c` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`, parent `8d772194`; no other branch touched.
- [x] 7.2 Park for the one GLM review (A13) and the master's landing.

## 8. The review fix round (A7; GLM-5.4's FIX-FIRST, defect 1: the acceptance served "has results", not J7's need)

- [x] 8.1 Read the review brief in full; branch `fix-micro-2026-12-15-c2` from the first tip `83888f89` (a new commit chain, never an amend).
- [x] 8.2 The route read and confirmed registered: `GET /api/v1/projects/{p}/testcases/{case}/results` at `internal/server/routes_query.go` (`handleCaseHistory` → `query.Service.CaseHistory`, the list envelope, one item per result across runs); the request `CompareModeView.loadHistory` itself makes (`limit=100`, `order=created:desc`). No `/history` route exists (`api/openapi-v1.json` lists none; the server answers 404 "no such route").
- [x] 8.3 `helpers.ts`: `AnchorNeed` (`serves`, `state`) and the answer's `result`; the helper's name and `NoRunWithResultsError` kept. `product-follow-ups-batch-3.e2e.ts`: the acceptance through the registered route (once per case), `makeOwnAnchor` (two finished runs of one stamp-scoped case, J7 on the newer's result), `afterAll` removing both through the W2 cell's delete, the sweep (start and end) over runs titled with the file's prefix, the file's last step asserting none remains; the dead `/history` loop deleted. `journeyAnchorRun.spec.ts`: fourteen cells (five new, the need's table); the fold applied with the true count.
- [x] 8.4 The measures, one seed, one worker, file order (`round2/SUMMARY.txt`): (i) distinct case names, newest empty — before `1 failed (J7 :781, Received 1), 6 passed`, after `7 passed (29.5s)`, both own runs gone; (ii) `ds-runs-live` then the file — before `ds-runs-live` 3 passed and `1 failed (J7), 6 passed`, after `10 passed (37.6s)`; (ii′) the leftover passed over to `Nightly regression #3`, 0 own runs made, the file's seven green (`ds-runs-live`'s own cases cell reds on its third run over one seed, identically with the first tip's helpers: attributed, 0 diff lines); (iii) twenty bare runs — before the setup's `NoRunWithResultsError` (`1 failed, 6 did not run`), after `7 passed (28.9s)`, both own runs listed and asserted gone.
- [x] 8.5 The mutants, each red then restored: M4 (the acceptance back to "has results") — vitest `4 failed | 10 passed`, the file under (i) `1 failed (J7), 6 passed`; M5 (the stated precondition removed) — vitest `1 failed | 13 passed`, the file under (iii) reds in its setup. M2 replayed on the fourteen cells: `11 failed | 3 passed` (the fold's count); restored, `14 passed`.
- [x] 8.6 The delta's THEN amended through the assembler (its WHEN unchanged): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0` (369 words in, 505 out; main's block byte for byte above the added scenario) (`round2/gate-deltas-check.log`).
- [x] 8.7 The two journey files in file order on ONE fresh seed, repeat-each 2 (`just journey-clean`, then `just _journey-serve` on 8961, the served asset identical to `web/dist`): `18 passed (1.4m)`; 4× `W2: removed … DELETE answered 202`; after it 16 runs visible, 3 nightly-titled, 0 own runs (the nightly anchor served: no stated precondition needed), 0 W2 runs visible (`round2/journey-G-gate-two-files-fresh-seed.log`).
- [x] 8.8 `web/tests/journeyAnchorRun.spec.ts` alone: `14 passed`; the whole web unit suite ONCE through `./devtool web test` (`TESTORAMA_WEB_WORKERS=4`): rc 0 in 378 s — token-lint OK (121 `var()` + 14 quoted refs), vocab OK (3168 files), quarantine OK (325 spec files), `vue-tsc -b` OK, vitest `325 files passed`, `5393 passed | 1 skipped (5394)`, eslint `0 errors, 108 warnings` (pre-existing, none in this change's files) (`round2/web-test.log`).
- [x] 8.9 `./devtool lint` ONCE, at the end: rc 0 in 40 s — "lint-directives: green: 1257 Go file(s) walked, no void //nolint directive", "0 issues." (`round2/gate-lint.log`).
- [x] 8.10 `openspec validate fix-micro-2026-12-15-c --strict`: "Change 'fix-micro-2026-12-15-c' is valid". `bash scripts/check-vocabulary.sh` with the change staged: "vocab: OK — 3168 files walked". `./devtool typos`: "typos: OK — 2 at or under the dictionary's recorded count 2" (both pre-existing) (`round2/gate-validate.log`, `gate-vocab.log`, `gate-typos.log`).
- [x] 8.11 A18: `git diff --stat 83888f89 -- web/src` empty; zero product code; no skip, sleep, retry or widened deadline, no `//nolint`; the round's scratch servers (pids 680686, 709838) stopped by `just journey-clean`, port 8961 free, `.journey/` removed.

## 9. The round's commit

- [x] 9.1 One NEW commit by strict pathspec on `fix-micro-2026-12-15-c2` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`, parent `83888f89` (never an amend); no other branch touched.
- [x] 9.2 Park for the re-check (A6: the round on GLM-5.3 or Opus, the master's call) and the master's landing.
