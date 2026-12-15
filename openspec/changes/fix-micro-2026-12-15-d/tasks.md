# Tasks: fix-micro-2026-12-15-d

THE LAWS: private clone at `~/.tmp-ci/micro-1215d` on branch
`fix-micro-2026-12-15-d` from `365cb9801cc4ce1d29c8aed1cfb667053fe10790`
(that commit is `main`; the change contains only its own files on top of
it); the worktree READ-ONLY; logs under `~/.tmp-ci/micro-1215d-logs/`;
`TMPDIR=~/.tmp-ci`; no design; zero `web/src`; zero product code; test
mechanics only; Go tests only through `./devtool test` (`-race` is the
recipe's). The owner's words are spec content, carried verbatim in the
proposal.

## 1. The reproduction (the test unchanged on `365cb980`)

- [x] 1.1 Alone under `-race`, `-count=30`: 6 of 30 FAIL, every one at the first wait — `it_live_test.go:309: timed out waiting for SSE event "project.created" (data~"")` (`before-count30-race.log`, 54.9 s; a quiet box, load average 0.6). The master's measure on the same commit: 11 of 30.
- [x] 1.2 Under `scripts/stress-run.sh` (20 hogs), `-count=30`: 3 of 30 FAIL, the same line (`before-stress-count30.log`; `stress: cpu-busy=99% peak-runnable=38 … rc=1`).
- [x] 1.3 The red on CI confirmed: run 49651070631 (push, headSha `365cb980`), job `go race server (3/4)` — `--- FAIL: TestSSEResumeReset (5.30s)`, shard 3 of 4 (207 tests, `parallel=2`, 21:35:22Z) (`ci-49651070631-log-failed.txt`).
- [x] 1.4 The probe (scratch `zz_scratch_probe_test.go`, a copy under the logs folder, NOT committed; `probe-before-12.log`, 12 runs): `allureFixture`'s upload writes 14 outbox rows, `minimalFixture`'s 10 (both with the sweep off, 12 of 12 runs, the type lists in the proposal); at window 8 the outbox holds the newest 8 after the first upload in every run, and in 1 of 12 the stream never saw `project.created` (11 of 12 saw it).
- [x] 1.5 The mechanism read and confirmed: `(*Manager).pruneOutbox` (`internal/live/finisher.go`) returns while `COUNT(*) <= Window + Window/4` (10 at window 8) and else DELETEs outside the newest `Window`; `(*Manager).Start` runs `sweepOnce` on the sweep ticker (50 ms in the test); `(*Manager).tail` reads past its cursor on the poll ticker (30 ms in the test). No product line changes.

## 2. The fix (test mechanics; `internal/server/it_live_test.go` alone)

- [x] 2.1 The FIRST upload uses `minimalFixture` (10 rows = the threshold; the sweep prunes only above it), so nothing it wrote can be deleted before the tail has read it; the marker is still its live `project.created` frame.
- [x] 2.2 The sizing observed, not trusted: after `tenSweeps` (an observation floor, never a deadline), one query reads `COUNT(*) WHERE id <= first.id` (1) and `COUNT(*)` (≤ `window + window/4`); a first upload that outgrows the threshold reds by name — `precondition of the first wait: the first upload left N row(s) (its oldest "…" retained: R); it must write at most window + window/4 = 10 rows, or the wait races the sweep's DELETE against the tail's poll`.
- [x] 2.3 The two later uploads keep `allureFixture` (10 + 11 + 11 = 32 rows — 11 each on this project, no `project.created`, the cases already seen: the sweep prunes to the newest 8, the first id falls out of the window).
- [x] 2.4 The precondition stated before the reconnect, as built: `SELECT (SELECT COUNT(*) FROM event_outbox WHERE id <= ?), (SELECT COUNT(*) FROM event_outbox)` with `first.id`, polled every 50 ms inside the existing 3 s bound; `older == 0` breaks, and a fact that never holds fails naming itself — `precondition: N row(s) with id <= "…" remain in event_outbox (M rows total, err …): the sweep has not pruned the first upload out of the window` (the old poll waited for `COUNT(*) <= 8` and fell through silently after its deadline). No bare sleep; no bound added or widened.
- [x] 2.5 `c.EventWindow = window` with `const window = 8`; the reconnect and pin S2's wire assertions untouched.

## 3. The proof

- [x] 3.1 After, alone, `-count=50 -race`: 50 PASS, 0 FAIL (1.12–1.17 s a run; the first 5.60 s is the binary's first env boot) (`after-count50-race.log`).
- [x] 3.2 After, under `scripts/stress-run.sh` (20 hogs), `-count=20`: 20 PASS, 0 FAIL (`stress: cpu-busy=99% peak-runnable=37 loadavg(start)=0.96 5.24 5.51 loadavg(end)=24.01 15.64 9.69 rc=0`; 5.8–11.5 s a run, the first 35.5 s) (`after-stress-count20.log`).
- [x] 3.3 The three SSE pins together, `-count=10`: `TestSSEResumeReset` 10/10, `TestSSEResumeResetAboveNewest` 10/10, `TestSSEStreamAndResume` 10/10 (`after-three-pins-count10.log`).

## 4. The mutants (each red, then restored; the fixed file kept as `keep-it_live_test.fixed.go` under the logs folder and diffed identical after each)

- [x] 4.1 M1 — the first upload back to `allureFixture` (one word, the fixture argument of the `reset-0` upload), `-count=30 -race`: 30 of 30 FAIL — 14 at the first wait (`it_live_test.go:322: timed out waiting for SSE event "project.created"`), 16 at the sizing precondition by name (`it_live_test.go:336`, the message of 2.2) (`mutant-M1-first-upload-allure-count30.log`). The race's own rate on this pass: 14 of 30 (the master asked for at least 1 of 30). Restored.
- [x] 4.2 M2 — the two later uploads removed (`for i := 1; i < 1`; the outbox stays at 10 rows), `-count=3`: 3 of 3 FAIL by name at `it_live_test.go:363` — `precondition: 1 row(s) with id <= "…" remain in event_outbox (10 rows total, err <nil>): the sweep has not pruned the first upload out of the window` (`mutant-M2-later-uploads-removed-count3.log`). Restored.
- [x] 4.3 After both, the restored file green again: the family run of 5.1 (after M1 and M2, on the restored tree) passes 21/21 with `TestSSEResumeReset` among them; `diff keep-it_live_test.fixed.go` identical after each restore.

## 5. The families and the gates

- [x] 5.1 `./internal/server`'s live family by name, `^(TestSSE|TestHeartbeat|TestLive)`, under `-race` once: 21 PASS, 0 FAIL (`gate-server-live-family-race.log`). `./internal/live` whole under `-race` once: 30 PASS, 0 FAIL (`gate-live-whole-race.log`).
- [x] 5.2 `openspec validate fix-micro-2026-12-15-d --strict`: "Change 'fix-micro-2026-12-15-d' is valid" (`--all --strict`: 30 passed, 0 failed) (`gate-validate.log`, `gate-validate-all.log`).
- [x] 5.3 `bash scripts/check-vocabulary.sh` with the change staged: "vocab: OK — 3169 files walked, no stray L-word outside the 41 allowlisted legitimate uses" (`gate-vocab.log`).
- [x] 5.4 `./devtool typos`: "typos: OK — 2 at or under the dictionary's recorded count 2" (2 findings over 4615 files, both pre-existing: `web/src/views/TestRunReportView.vue:7079`, `web/tests/navRailRound3.spec.ts:6`) (`gate-typos.log`).
- [x] 5.5 `./devtool lint` ONCE, at the end: rc 0 in 71 s — "lint-directives: green: 1258 Go file(s) walked, no void //nolint directive", "0 issues." (`gate-lint.log`).
- [x] 5.6 A18: `git diff --cached --stat -- web/src` empty; zero product code, zero migration; one Go test file and the change folder.

## 6. The delta ruling

- [x] 6.1 Read `openspec/specs/journey-battery/spec.md` and `openspec/specs/test-strategy/spec.md`. Ruling: `test-strategy`, `No oracle waits on a transient state` keeps its body's letter (the sentences read are in the proposal); this change brings one test under it as it stands (the precondition is a stable fact the test waits for, the clock bounding only the wait); ONE scenario added as the requirement's last, `A resume test's stale id is pruned by the window before the reconnect`, stating the acceptance. `journey-battery`'s three precondition/wait requirements bind journeys and the scale family, not a Go server integration test; `Every timing bound states its margin and what it proves` names the load class this red is not, and no bound is added or widened.
- [x] 6.2 The ONE `MODIFIED` delta `specs/test-strategy/spec.md` through the rooted assembler (`~/.tmp-ci/micro-1215d-logs/build-deltas.py`, not committed): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0` (227 words in, 358 out; `gate-deltas-check.log`). No other open change exists (`openspec/changes/` holds `archive/` alone).

## 7. The clone's commit

- [x] 7.1 One commit by strict pathspec on `fix-micro-2026-12-15-d` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`, parent `365cb980`; no other branch touched; the worktree untouched.
- [x] 7.2 Park for the one GLM review (A13) and the master's landing.
