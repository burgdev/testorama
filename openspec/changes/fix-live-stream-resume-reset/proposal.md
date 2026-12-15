# Proposal: fix-live-stream-resume-reset

<change type="fix-product" scope="live, server, web, tui, tests">A client that resumes the live event stream from an event the outbox no longer holds above its newest retained row stays silent until it reloads; and the reset frame the server sends on window overflow is named so that no client acts on it</change>

## Why

**The defect (Claude Opus, D3 of the train confirmation
`_work/briefs/train-confirmation-strand-opus-1215-r2.md`, found confirming
`fix-outbox-random-id-strand`).** A client that reconnects with a
Last-Event-ID ABOVE the newest event the outbox retains gets nothing but
comments until it reloads. `CheckResumeWindow` (`internal/live/replay.go`)
sends no reset because the id is not below `MIN(id)`; `Replay` returns
nothing; and the live loop of the events handler
(`internal/server/routes_live.go`, `handleEvents`) then drops every frame
with `f.ID <= sub.Since()` — and every retained id is below the client's.
The web store keeps `lastEventId` in memory and reconnects with it; the
TUI's `internal/tui/sse.go` reconnects with `lastID`. Neither can heal.

**The older defect the cure depends on (D3c).** On window overflow the
server DOES send a reset — but as `event: resume` with data
`{"action":"reset",...}`, pinned so in `TestSSEResumeReset` — while both
clients listen for the event NAME `resume:reset` (`web/src/stores/live.ts`
and the TUI's `resumeReset`, whose test serves `event: resume:reset`). On
`main` the spec's overflow scenario ("the client refetches full state") is
true on the web only by another road (every successful (re)connect fires
the consumers' `onResume`) and in the TUI only by its 30 s ticker — never
because of the frame. For the above-window case no road exists at all.

## The measure (scratch probes under `-race` through `./devtool test`, vitest by hand; never committed)

Logs: `/home/tobias/.tmp-ci/live-resume-spec-logs/` (`01`–`04b`; the
probe sources copied under `probes/`). Base `47286b8e` (`main`).

**(i) Above `MAX(id)`: no reset, no replay, live frames dropped.**

| Where | What was measured | Result |
|---|---|---|
| manager door (`01b-probe-live-window.log`) | `CheckResumeWindow` + `Replay`, id `ffffffffffff…0004` vs genuine `…0004` | `reset=false`, `replayed=0` |
| end to end (`02-probe-server-resume.log`) | one server, two streams; 11 new outbox rows minted after both subscribed | control (Last-Event-ID = old MAX): **3 data frames** (`testrun.started`, `batch.ingested`, `testrun.finished`); victim (id above MAX): **0 frames in 2 s** (reset 0, replayed 0, live 0) |

**(ii) Below `MIN(id)`: the reset frame is sent, verbatim, and ignored.**
The frame exactly as the server writes it (raw lines, `02-…log`):
`event: resume\ndata: {"action":"reset","reason":"Last-Event-ID predates the retained event window; refetch state"}\n\n`
— no id line, nothing replayed (19 rows minted, 8 retained, 11 pruned,
none re-sent), and the later event rode the same connection live.

| Client | Fed the server's exact bytes | Fed `event: resume:reset` (control) |
|---|---|---|
| web store (`04b-probe-web-store-reset.txt`) | topic-scoped tab: refetch advisories beyond the connect one **0**, no fan-out; all-topics tab: **0**, fans out as an unknown `resume` event; `lastEventId` unchanged | advisories **1** |
| TUI reader (`03-probe-tui-reset.log`) | the frame reaches the model as an ordinary frame (`event="resume" id=""`); refetch signalled **false**; reconnect Last-Event-ID **`out-2`** (the cursor survives) | signalled **true**; cursor **`""`** |

**(iii) How a client gets such an id, with numbers.**

- *The outbox repair* (`fix-outbox-random-id-strand`, in flight): its
  migration deletes the random-id rows at or above the clock bound. A
  client that received one of those frames holds its id. Measured: after
  `DELETE … id >= bound` removed the `fe07…` row, MAX fell from `fe07…` to
  the genuine `…0004` and the removed row's id read `reset=false,
  replayed=0`. The odds: a random 48-bit prefix sorts above today's genuine
  prefix with P = **99.36 %** (above every time-ordered id until 2039:
  **99.22 %**, the repair header's figure) — on a poisoned install nearly
  every random-id frame a client received is above MAX after the repair.
- *A database restored from a backup*: measured by file copy — the client
  held `…0005`, the restored MAX was `…0003` (2 rows minted after the
  backup = the gap): `reset=false, replayed=0`.
- *A tab left open across a retention prune*: measured (`pruneOutbox`,
  Window 2) — the prune keeps the newest rows by id, MAX is unchanged, and
  an older id of the old window falls BELOW MIN (`reset=true`), the old MAX
  id stays inside. **The prune alone never lifts a client above MAX; it
  produces the below-window id — case (ii).** Only a removed top row (the
  repair) or a restored database produces case (i). For scale: Window is
  4,096 (the prune rides the 30 s sweep and runs past 5,120 rows); one
  upload of the IT's fixture mints 11–14 outbox rows, so the window rolls
  after about 290–370 such uploads.

## The ruling: one wire name — the server changes

**The spec's sentence** (`openspec/specs/api-query/spec.md`, api-query ::
Multiplexed SSE stream, Outbox overflow): "**WHEN** the reconnect point is
older than the outbox window **THEN** the server emits `resume: reset` and
the client refetches full state". The token carries a space: it is prose,
not a wire name. Read as one token it is `resume:reset` — the name the
server's own package and handler comments write (`internal/live`: "resume
with resume:reset on window overflow"; `handleEvents`: "Last-Event-ID
resume with resume:reset past the window"), the name the web store acts on
and the name the TUI reader acts on. Only the frame's writer and its pin
disagree. No client-facing doc names the frame (`docs-site/…/api.md`:
"`Last-Event-ID` resumes"; the OpenAPI description: "Last-Event-ID
resume"). Allure parity does not reach it: the vendored report has no live
stream (zero `EventSource` / `WebSocket` / `event-stream` matches in its
bundle). **Ruling: `ResumeResetFrame` emits `event: resume:reset`; its pin
changes with it; the clients and the TUI test keep `resume:reset`.** The
delta states the wire name as an AND clause after the scenario's THEN (the
assembler's zero-lost-words law forbids rewriting that line).

## What changes

- **(a) `CheckResumeWindow` also resets above the newest retained id.**
  It reads the oldest and newest retained ids (one statement or two
  seeks — the implementer's choice); reset on three arms —
  nothing retained, below the oldest, above the newest. The third arm is
  safe because retention removes from the bottom: the server never issued
  an id above its newest retained row; only a removed row or a restored
  database puts a client there. An id equal to the newest resumes normally.
- **(b) On the reset path the handler clears the subscriber's position**
  (`SetSince("")`) right after writing the frame, so the live loop's
  `f.ID <= Since()` no longer drops everything. Empty, not the tail's
  high-water mark: nothing was replayed to this client (no frame can
  repeat), while a mark read after the reset could sit at or above a frame
  queued between the subscribe and the reset and silently drop it.
  Race-free by construction: `since` is read only on the handler
  goroutine, in the live loop after the clear; `broadcast` only enqueues.
- **(c) One wire name.** The server writes `resume:reset` (data keeps
  `action` and a reason naming the side; no id line) — one line plus its
  pin; the mismatch is original (the server has written `resume` since its
  first commit, both clients have listened for `resume:reset` since
  theirs), so no shipped client breaks. The web store and the TUI reader
  already act on that name: their code does not change: S3 reads their literals from the sources (the shell-drift law's road), so no constant is lifted; their tests change to serve the server's exact bytes.

## Pins and mutants (design 3)

| Pin | Surface | Pins |
|---|---|---|
| S1 | server IT | resume above the newest retained id → the reset frame (`resume:reset`), nothing replayed, then a later event carried live |
| S2 | server IT | the below-window reset pins the name and a later event on the same connection |
| S3 | server, cross-surface | the name `ResumeResetFrame` writes = the web store's literal = the TUI reader's literal, both read from their sources (no constant lifted) |
| W1 | web unit | the store, fed the server's exact frame bytes, fires the refetch advisory beyond the connect one |
| W2 | web journey | an open tab refetches BECAUSE of the frame: the connect advisory's request finished first, then the frame alone; a list request after it and an unannounced run's row rendered; control: a comment alone — no request, the row absent (design 3) |
| T1 | TUI unit | the reader, served the server's exact frame bytes, signals refetch and clears its cursor |

Mutants, single-site: M-a drop (a) → S1; M-b drop (b) → S1 at the live
frame; M-c1 revert (c) on the server → S1, S2, S3; M-c2 revert (c) on the
web store → W1, W2, S3; M-c3 revert (c) on the TUI → T1, S3; M-c4 a
comment carrying the right name above a renamed branch → S3 (its
false-red twin, a wrong-name comment over the right branch, stays green;
S3 reads comment-stripped sources and collects every compared literal).
Each red by its pin. No skip, sleep, retry or widened deadline.

## A18 (the review's ruling)

No UI review is owed, and no `web/src` file is in the zone: S3 reads the
three event names from the sources (the shell-drift law's own road), so
`web/src/stores/live.ts` and `internal/tui/sse.go` stay untouched and no
constant is lifted. The proof is the EMPTY diff under `web/src`
(`git diff --stat -- web/src` in the handoff). The interaction that
changes — a refetch after a reset — is the connect's existing true-up: no
pixel or interaction moves. If the implementation ever needs to change
`web/src`, it stops and reports; then a before/after pair is owed (a
`.vue` hunk, the UI review).

## Zones and the landing order

| Zone | Files |
|---|---|
| `internal/live` | `replay.go` (`CheckResumeWindow`, `ResumeResetFrame`) + its tests |
| `internal/server` | `routes_live.go` (`handleEvents`), `it_live_test.go`, S3's file; `openapi.go`'s stream description if touched |
| web — no `web/src` file | `web/tests/sse.spec.ts` (W1), one journey or e2e cell (W2), `docs-site/docs/developers/api.md` (the doc line, hard rule 5) |
| TUI | `sse_test.go` (T1); `internal/tui/sse.go` untouched |

In zone and required (hard rule 5, the review's F4): one line in
`docs-site/docs/developers/api.md` naming the reset event.
`fix-outbox-random-id-strand`
archives first and adds to the same requirement: **the delta is
re-derived against the main spec at the archive** (tasks 10).

## Owner Requirements Table

| # | Dispatch ask | Absorption |
|---|---|---|
| 1 | Measure (i), (ii), (iii) on `main`, probes logged, never committed | The measure table above; logs `01`–`04b` |
| 2 | Read the law; rule which side changes for the wire name | The ruling above, the spec's sentence quoted, Allure parity shown not to apply |
| 3 | Author proposal, a design of 120 lines or fewer with zero `file:line`, devtool-only tasks, the MODIFIED delta through the rooted assembler | These three files; `build-deltas.py` under the logs dir: `--check` exit 0, 0 `CHECK FAILED`, `TOTAL lost words: 0` (105 → 350 after the round-1 folds) |
| 4 | A18: name the visual evidence or the interaction that moves | Above: no UI review is owed; the proof is the empty diff under `web/src` |
| 5 | Zones; the re-derivation named in the tasks | Above; tasks 10 |

## Not this change (for the queue)

- The TUI's reconnect refetch reads as dead: `applySSEStatus`'s `regained`
  requires the previous status not to be `connecting`, and `run` sends
  `connecting` at the top of every iteration, so every `live` arrives with
  `sseStat == "connecting"` (`internal/tui/view.go`, read not measured;
  outside this zone).
- An id INSIDE the window that names no row resumes from it (the rows
  above are replayed; the gap below is the client's): no writer removes a
  middle row today.
- A dashboard board under live SSE ignores the refetch advisory (`boardRefresh.ts` refreshes on `onResume` only in run mode while polling): a `resume:reset`, like any reconnect, never true-ups a board; a `testrun.finished` missed in a gap leaves the widget stale until the next finish or a mode flip.
