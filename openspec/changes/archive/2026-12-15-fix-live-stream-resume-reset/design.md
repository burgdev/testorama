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

**(a) Three arms.** `CheckResumeWindow` reads the oldest and newest
retained ids (one statement or two seeks — the implementer's choice;
measured: both aggregates in one statement scan the index, each alone is
a seek) and resets on: nothing retained, id below the oldest, id above
the newest. The third is safe because retention removes from the bottom
(the prune keeps the newest rows by id — measured: MAX unchanged), so
only a removed row (the outbox repair) or a restored database puts a
client there. An id equal to the newest resumes normally (nothing to
replay, every live frame passes). An id inside the window that names no
row is out of scope: no writer removes a middle row today.

**(b) The position cleared.** On the reset path the handler calls
`sub.SetSince("")` right after writing the frame. Race-free by
construction: `since` is read only on the handler goroutine, only in the
live loop after the clear, and `broadcast` only enqueues. Empty, not the
tail's high-water mark: nothing was replayed to this client, so no frame
can repeat; a mark read after the reset could sit at or above a frame
queued between `Subscribe` and the reset write and silently drop it (the
tail broadcasts a batch before it advances its cursor). View-only frames
(no id) were never gated and stay ungated.

**(c) One name.** `ResumeResetFrame` emits `Event: "resume:reset"`; the
data keeps `action` and `reason` (the reason names the side: below the
oldest, above the newest, nothing retained); no id line. The web store and
the TUI reader already act on that name: their code does not change: S3 reads their literals from the sources (the shell-drift law's road), so no constant is lifted; their tests change to serve the server's exact bytes.

## 3. Pins and the single-site mutants that red them

| Pin | Surface | What it pins | Red by |
|---|---|---|---|
| S1 | server IT | resume above the newest retained id (the outbox non-empty first): the reset frame first (`event: resume:reset`, data `action: reset`, no id line), nothing replayed, then a later event carried live on the same connection | M-a, M-b, M-c1 |
| S2 | server IT | the below-window reset (the existing test, re-pinned): the name `resume:reset`, and a later event riding the same connection | M-c1 |
| S3 | server, cross-surface | the name `ResumeResetFrame` writes is AMONG the literals the web store's frame dispatch compares `frame.event` against and among the TUI reader's `resumeReset` constants, both read from their sources with comments stripped first (the shell-drift law's own road and its lexer: `//` and `/* */` go, strings stay whole — a comment is recognised only outside a string), EVERY compared literal collected so an earlier comparison or a comment can neither fake a pass nor fake a red, and nothing left to read a loud red; the reader proves its own reading on inline fixtures (a comment carrying the right name above a renamed branch: red; a comment with a wrong name above the right branch: green; no compared literal left: loud red); a Go test under `internal/server`, one direction, no vitest ↔ Go coupling, no constant lifted | M-c1, M-c2, M-c3, M-c4 |
| W1 | web unit | the store, fed the server's exact frame bytes, fires the refetch advisory beyond the connect one and applies the live frame after it | M-c2 |
| W2 | web journey | an open tab refetches BECAUSE of the frame: its stream is served by a stub the cell drives — the connect comment first; the connect advisory's list request observed and finished; THEN one run created through the public API (never announced on the stubbed stream); THEN the reset frame alone. A list request made after the frame, and that run's row rendered. Control: a comment in place of the frame — no list request beyond the connect one within an observation floor, the row absent. The stream never ends | M-c2 |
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
- **M-c4 — a comment carrying the right name above a renamed branch** (the
  web store's or the TUI reader's): S3 red — a comment is not a comparison.
  Its false-red twin, a comment with a WRONG name above the right branch:
  S3 green.

## 4. Hazards and limits

- THE CONNECT TRUE-UP: the web store fires every consumer's `onResume`
  at EVERY successful (re)connect (the probe's baseline of 1). W1 and W2
  count beyond that one; a pin counting from zero is green on `main`.
- THE COALESCING TRUE-UP: the runs and cases lists drop an advisory that lands inside a pending 1.5 s timer (a frame delivered with the connect comment produces NO second request); the defects list re-arms one 400 ms timer; only the defect detail refetches at once. W2 therefore delivers the frame only after the connect advisory's request is observed and finished (a stub the cell drives — never one body carrying connect comment and frame together), or rides a consumer whose true-up is immediate; it waits for the request, never a fixed sleep.
- The journey's zero-failed-fetch guard: the stub holds its ONE stream
  open for the whole cell (the connect comment, then the frame on the
  cell's signal) — nothing is left hanging or aborted mid-cell.
- The wall-clock law (`it_live_test.go`'s header): bounded polls until a
  state, an observation floor of polls — never a window a test must beat.
  No skip, sleep, retry or widened deadline.
- The web's `lastEventId` is not cleared on reset (the TUI's is): the
  reset is idempotent, so a reconnect before the first live frame costs
  one refetch and nothing else. Not changed.
  - S3's reader is a regex over the comment-stripped source, not a parser.
    Limits (measured, neither shape in either source): a string carrying
    the comparison's text reads as a comparison and can fake a pass beside
    a renamed branch; a `//` in a regex literal ends its line as a comment (a red, never a pass).

## 5. Zones, A18, the landing order

Zones: `internal/live` (`replay.go` and its tests); `internal/server`
(`routes_live.go`, `it_live_test.go`, S3's file, `openapi.go`'s stream
description if touched); web — NO `web/src` file: `web/tests/sse.spec.ts`
(W1), one journey or e2e cell (W2) and `docs-site/docs/developers/api.md`
(the doc line, hard rule 5); `internal/tui/sse_test.go` (T1), while
`internal/tui/sse.go` stays untouched. `fix-outbox-random-id-strand`
archives first and adds to this requirement; the delta is RE-DERIVED
against the main spec at the archive (the anchor is the overflow THEN
line, which that change leaves verbatim). A18: `web/src` stays untouched — S3 reads the literals — so the proof is the empty diff; any `web/src` hunk stops the lane for the master's ruling (a `.vue` hunk owes the UI review).
Order: the pins written first and red on the tip, then (c), then
(a) with (b), then the mutants, then the gates.
