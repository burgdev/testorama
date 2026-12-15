# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code and pins; by mutation, A9) runs on one commit; no
UI review is owed (design 5: no `web/src` file is in the zone, the A18
proof is the empty diff, A10); a
fix-first verdict gets one fix round to the same implementer (A7);
implementers never commit: the master lands by strict pathspec, then the
committed tree is re-checked. Commands go through the devtool (`./devtool`
after `just dev-build`), never raw `go test`, `npm` or `pnpm`; Go tests
only through `./devtool test <Focus> <pkg>`, never a nested compile-slot;
the web unit cell runs in the lane-worker law's by-hand form (vitest, a
file filter, `--maxWorkers`) and its gate is `./devtool web vitest`; a
clone that runs a web recipe carries a real, private install
(`_web-guard-modules`'s law) — under the worktree's symlink the lane builds
by the recipe's own steps with the install left out; `dev lint` ONCE, at
the end. Symbols, not line numbers (A4); the test mechanics are the
implementer's (design 4). Logs under `$TMPDIR/live-resume-logs/`.
THE CUT: the one MODIFIED block is the main spec's block at `47286b8e`
plus its insertion (diffed: pure additions, 0 lines lost).

## 1. The before: every pin written first and run RED on the tip

- [x] 1.1 S1 in `internal/server`'s live IT: a stream opened with a
      Last-Event-ID above `MAX(id)` (a random-id row's shape: `ffffffffffff`
      + a genuine id's suffix; the outbox non-empty first — an ingest before
      the stream opens, else the nothing-retained arm answers), an ingest
      after it subscribes.
      `./devtool test TestSSE ./internal/server`.
      ORACLE: RED — no `resume:reset` frame arrives within the observation
      floor (40 polls at the env's 30 ms), and the later event never rides.
- [x] 1.2 S2: `TestSSEResumeReset` re-pinned to the wire name
      (`resume:reset`) and to a later event on the same connection.
      ORACLE: RED — the frame arrives as `event: resume`.
- [x] 1.3 W1 in `web/tests/sse.spec.ts`: the store fed the server's exact
      frame bytes (captured in the lane, design 3 S1's shape).
      ORACLE: RED — refetch advisories beyond the connect one: 0.
- [x] 1.4 W2, one journey or e2e cell (`web/tests/journey/*.e2e.ts`): the
      tab's `/api/v1/events` served by a stub the cell drives — the connect
      comment first; the connect advisory's list request observed and
      finished; then one run created through the public API (never
      announced on the stubbed stream); then the reset frame alone. A list
      request made after the frame, and the run's row rendered. Control
      leg: a comment in place of the frame — no list request beyond the
      connect one within an observation floor, the row absent. The stream
      never ends. The cell alone through the journey harness (Playwright's
      file filter, one worker) against the lane's scratch server.
      ORACLE: RED — the frame arrives, no list request follows it, the row
      stays absent.
- [x] 1.5 T1: `TestSSEResumeResetClearsCursorAndSignalsRefetch` serves the
      server's exact frame bytes. `./devtool test TestSSEResumeReset ./internal/tui`.
      ORACLE: RED — no refetch signal; the reconnect carries the old cursor.

## 2. Part (c): one wire name on the server (`internal/live`, `internal/server`)

- [x] 2.1 `ResumeResetFrame` emits `Event: "resume:reset"`; the data keeps
      `action` and `reason`; no id line. The package and handler comments
      already say so — no doc hunk.
- [x] 2.2 S3, the cross-surface pin, in the shell-drift law's shape: a Go
      test under `internal/server` takes the name from
      `live.ResumeResetFrame` and reads the web store's and the TUI
      reader's literals from their sources (the shell-drift test's own
      road: `../../web/src/stores/live.ts`, `../tui/sse.go`) with comments
      stripped first (`//` and `/* */` go, strings stay whole — its lexer),
      EVERY compared literal collected and the server's name required
      AMONG them, nothing left to read a loud red; the reader proves its
      own reading on small inline fixtures as named self-checks (a comment
      carrying the right name above a renamed branch: RED; a comment with
      a wrong name above the right branch: GREEN; no compared literal
      left: loud RED). No constant is lifted — `web/src` and
      `internal/tui/sse.go` stay untouched.
      `./devtool test TestSSEResetFrameName ./internal/server`.
- [x] 2.3 `./devtool test TestSSE ./internal/server` and
      `./devtool test ResumeReset ./internal/live` — ORACLE: S2 and S3
      GREEN; S1 still RED at the reset frame (part (a) not yet); after 3.1
      alone, RED at the live frame (part (b) not yet).

## 3. Parts (a) and (b): the third arm and the position cleared

- [x] 3.1 `CheckResumeWindow` reads the oldest and newest retained ids
      (one statement or two seeks — the implementer's choice; measured: both
      aggregates in one statement scan the index, each alone is a seek);
      three arms (nothing retained, below the oldest, above the
      newest); the reason names the side. A unit pin per arm in
      `internal/live` (`./devtool test ResumeWindow ./internal/live`):
      equal-to-newest resumes, inside resumes, each arm resets.
- [x] 3.2 `handleEvents`: `sub.SetSince("")` right after the reset frame is
      written.
- [x] 3.3 `./devtool test TestSSE ./internal/server` — ORACLE: S1 GREEN
      (reset frame, nothing replayed, the later event live), S2 GREEN.
- [x] 3.4 `./devtool build`.

## 4. The clients' pins (their code untouched)

- [x] 4.1 Web: W1 GREEN (the lane-worker law's by-hand form, then
      `./devtool web vitest` as the gate at the landing's committed-tree
      check, the master's); W2 GREEN alone, then in
      `./devtool web journey` at the landing.
- [x] 4.2 TUI: T1 GREEN.
      `./devtool test TestSSEResumeReset ./internal/tui`.
- [x] 4.3 No diff under `web/src` and `internal/tui/sse.go` (the A18
      proof). Record `git diff --stat -- web/src internal/tui/sse.go` in
      the handoff; a non-empty diff is reported, never landed silently.

## 5. The mutants (design 3), each applied, run, logged red, reverted

- [x] 5.1 M-a drop (a): `./devtool test TestSSE ./internal/server` — S1 red.
- [x] 5.2 M-b drop (b): the same — S1 red at the live frame.
- [x] 5.3 M-c1 the server back to `resume`: S1, S2, S3 red.
- [x] 5.4 M-c2 the store's branch removed or renamed: W1, W2, S3 red.
- [x] 5.5 M-c3 the reader's name back to `resume`: T1, S3 red.
- [x] 5.5b M-c4 a comment carrying the right name above the renamed branch
      (the web store's or the TUI reader's): S3 red; its false-red twin, a
      comment with a wrong name above the right branch: S3 green; the
      renamed comparison: the loud red. Each applied to the real source,
      run, restored byte-exact (sha256 before == after).
- [x] 5.6 Every mutant reverted: `git diff` shows the fix only.

## 6. A18: the evidence that no pixel moves

- [x] 6.1 The empty diff under `web/src` is the proof (`git diff --stat
      -- web/src` in the handoff).
- [x] 6.2 (never triggered — no `web/src` hunk) If any `web/src` hunk appears: stop and report — a `.vue` hunk
      owes the UI review; any other hunk owes the master's ruling (a
      pixel-identical pair under A18's letter).

## 7. Docs that ship with the change

- [x] 7.1 In zone: one line in `docs-site/docs/developers/api.md` after
      the SSE bullet — a `Last-Event-ID` outside the retained window
      (older than the oldest retained event, newer than the newest, or
      nothing retained) gets `event: resume:reset` (data
      `{"action":"reset","reason":"…"}`, no id): refetch full state and keep
      streaming. `./devtool docs build`.
- [x] 7.2 Optional, in zone: the events endpoint's description in
      `internal/server/openapi.go` gains the reset event;
      `./devtool openapi` regenerates `api/openapi-v1.json`;
      `./devtool test OpenAPI ./internal/server`.

## 8. The gates, once, at the end

- [x] 8.1 `./devtool lint` (ONCE).
- [x] 8.2 `bash scripts/check-vocabulary.sh`, `bash scripts/check-org-scope.sh`,
      `./devtool typos`.
- [x] 8.3 `./devtool check` (the lane gate) — NOT run in the lane (the master's note: the whole Tier-2 battery is run by this change's pull-request CI on its merge with `main`, and read before the merge): it is the whole
      Tier-2 battery, the master's quiet-window job under THE BOX; the
      dispatch's GATES line ran the touched packages whole instead
      (`./internal/live`, `./internal/server`, `./internal/tui`, the web
      unit suite once).
- [x] 8.4 The handoff: files touched (complete), the pins' tails with
      numbers against 1.1–1.5's reds, the mutants' logs, the A18 proof,
      the spec's silences and the decisions taken.

## 9. Spec gates (this lane, before the review)

- [x] 9.1 The rooted assembler under
      `/home/tobias/.tmp-ci/live-resume-spec-logs/`:
      `python3 build-deltas.py --root <clone>` then
      `python3 build-deltas.py --check --root <clone>` — exit 0, zero
      `CHECK FAILED`, `TOTAL lost words: 0` (105 → 350 words, after the round-1 folds).
- [x] 9.2 `openspec validate fix-live-stream-resume-reset --strict`,
      `bash scripts/check-vocabulary.sh`, `bash scripts/check-org-scope.sh`,
      `./devtool typos` — all exit 0 (the `20-`–`23-` logs).

## 10. THE RE-DERIVATION AT THE ARCHIVE

- [x] 10.1 (done by the master at the archive: `main` `68ee9632` merged into the branch, the block re-derived from the main spec as it stands, 496 words in, zero lost words) `fix-outbox-random-id-strand` archives first and its delta adds
      to this same requirement (after "event outbox." and after the
      overflow THEN line). At THIS change's archive, on a clone of the
      then-`main`: `python3 build-deltas.py --root <clone>` re-derives the
      block from the main spec as it stands THEN (the anchor is the
      overflow THEN line, which that change leaves verbatim); re-run
      `--check` (exit 0, zero lost); fold the regenerated delta file;
      `openspec validate fix-live-stream-resume-reset --strict` again.
      Never hand-edit the delta.
