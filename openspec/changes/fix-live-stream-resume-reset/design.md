# Design: fix-live-stream-resume-reset

## 0. The ruling

THE SPEC'S SENTENCE (api-query, Multiplexed SSE stream, Outbox overflow):
"THEN the server emits `resume: reset` and the client refetches full
state". The token carries a space: it is prose, not a wire name. Read as
one token it is `resume:reset` — the name the server's own package and
handler comments write, the name the web live store acts on
(`_dispatch`'s `resume:reset` branch) and the name the TUI reader acts on
(`resumeReset`). The wire disagrees: `ResumeResetFrame` writes
`event: resume` with data `{"action":"reset",...}`, and `TestSSEResumeReset`
pins `"resume"` + `"reset"`. THE RULING: the server and its pin change;
the clients and the TUI test keep `resume:reset`. Allure parity does not
reach the frame (the vendored report has no live stream: zero `EventSource`
/ `WebSocket` / `event-stream` matches in its bundle). The delta names the
wire name as an AND clause after the scenario's THEN — the assembler's
zero-lost-words law forbids rewriting the line — and its two new scenarios
carry parts (a)–(c).

## 1. The resume path today, by symbol

`CheckResumeWindow` resets only when the id is below `MIN(id)` (or the
outbox is empty). `Replay` returns the rows above the id. `handleEvents`
writes the reset frame and never touches `sub.Since()`; its live loop
drops every frame with `f.ID <= sub.Since()`. Below the window the stale
id is the smallest thing on the stream, so later frames still pass (the
gap is lost, live resumes). Above the newest retained id — an id the
server never issued — every live frame has `f.ID < Since()` and is
dropped: comments until the client reloads. MEASURED: reset=false,
replayed=0, 0 frames in 2 s against a control's 3 (proposal, the table).

## 2. The change

**(a) Three arms.** `CheckResumeWindow` reads `MIN(id)` and `MAX(id)` in
one statement and resets on: nothing retained, id below the oldest, id
above the newest. The third is safe because retention removes from the
bottom (the prune keeps the newest rows by id — measured: MAX unchanged),
so only a removed row (the outbox repair) or a restored database puts a
client there. An id equal to the newest resumes normally (nothing to
replay, every live frame passes). An id inside the window that names no
row is out of scope: no writer removes a middle row today.

**(b) The position cleared.** On the reset path the handler calls
`sub.SetSince("")` right after writing the frame. Empty, not the tail's
high-water mark: nothing was replayed to this client, so no frame can
repeat; a mark read after the reset could sit at or above a frame queued
between `Subscribe` and the reset write and silently drop it (the tail
broadcasts a batch before it advances its cursor). View-only frames (no
id) were never gated and stay ungated.

**(c) One name.** `ResumeResetFrame` emits `Event: "resume:reset"`; the
data keeps `action` and `reason` (the reason names the side: below the
oldest, above the newest, nothing retained); no id line. The web store and
the TUI reader already act on that name: their code changes only if the
implementer lifts the literal to a named constant for S3 (or exports the
TUI's); their tests change to serve the server's exact bytes.

## 3. Pins and the single-site mutants that red them

| Pin | Surface | What it pins | Red by |
|---|---|---|---|
| S1 | server IT | resume above the newest retained id: the reset frame first (`event: resume:reset`, data `action: reset`, no id line), nothing replayed, then a later event carried live on the same connection | M-a, M-b, M-c1 |
| S2 | server IT | the below-window reset (the existing test, re-pinned): the name `resume:reset`, and a later event riding the same connection | M-c1 |
| S3 | server, cross-surface | the frame name the handler writes equals the web store's name and the TUI reader's name (the shell-drift law's shape: a Go test reads the two client sources under the repo; or the vitest cell reads the server's source — one direction suffices) | M-c1, M-c2, M-c3 |
| W1 | web unit | the store, fed the server's exact frame bytes, fires the refetch advisory beyond the connect one and applies the live frame after it | M-c2 |
| W2 | web journey | an open tab served the reset frame alone refetches its list — a list request counted after the frame, beyond the connect one; a control served a comment only fetches nothing more | M-c2 |
| T1 | TUI unit | the reader, served the server's exact frame bytes, signals refetch, clears its cursor and carries an empty Last-Event-ID on reconnect | M-c3 |

Mutants, each single-site, applied, run, logged red, reverted:

- **M-a — drop (a):** the above-newest arm removed from the window check.
  S1 red: no reset frame, and the live frame is still dropped.
- **M-b — drop (b):** the position is not cleared on the reset path.
  S1 red at the live frame (the reset arrives, the frame does not).
- **M-c1 — revert (c) on the server:** `Event: "resume"`. S1, S2, S3 red.
- **M-c2 — revert (c) on the web store:** the `resume:reset` branch
  removed or renamed. W1, W2, S3 red.
- **M-c3 — revert (c) on the TUI:** `resumeReset = "resume"`. T1, S3 red.

## 4. Hazards and limits

- THE CONNECT TRUE-UP: the web store fires every consumer's `onResume`
  at EVERY successful (re)connect (the probe's baseline of 1). W1 and W2
  count beyond that one; a pin counting from zero is green on `main`.
- The views debounce their refetch (about 400 ms): W2 waits for the
  request, never a fixed sleep.
- The journey's zero-failed-fetch guard: a routed `/api/v1/events` is
  fulfilled with a complete body every time (EOF → the store's reconnect
  ladder), never left hanging or aborted.
- The wall-clock law (`it_live_test.go`'s header): bounded polls until a
  state, an observation floor of polls — never a window a test must beat.
  No skip, sleep, retry or widened deadline.
- The web's `lastEventId` is not cleared on reset (the TUI's is): the
  reset is idempotent, so a reconnect before the first live frame costs
  one refetch and nothing else. Not changed.

## 5. Zones, A18, the landing order

Zones: `internal/live` (`replay.go` and its tests); `internal/server`
(`routes_live.go`, `it_live_test.go`, S3's file, `openapi.go`'s stream
description if touched); `web/src/stores/live.ts` (a constant at most),
`web/tests/sse.spec.ts` (W1) and one journey or e2e cell (W2);
`internal/tui/sse.go` (the constant's export at most) and `sse_test.go`
(T1). FLAGGED, outside the brief's list: one line in the developers' API
doc naming the reset event — the master's call. `fix-outbox-random-id-strand`
archives first and adds to this requirement; the delta is RE-DERIVED
against the main spec at the archive (the anchor is the overflow THEN
line, which that change leaves verbatim). A18: the store's diff is a
constant at most — no template, style or token; the proof is a
pixel-identical before/after pair through the journey harness
(`capture-pairs.mjs before|after` on the same seed, the trees diffed) or
the empty diff under `web/src`; any `.vue` hunk owes the UI review.
Order: the pins written first and red on the tip, then (c), then
(a) with (b), then the mutants, then the gates.
