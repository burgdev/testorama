# fix-plugin-restart-retry

## Why

A failure ingested while its plugin restarts waits for the park sweep —
15 min by default — for an answer that was available seconds later.

`pluginGroupBuilder.add` seats a result only through a DESCRIBED type, so
while the plugin is `restarting` (crash backoff, no process attached) the
result joins no group. `pluginRetryPrune` reads "joined no group" as dead
and drops it from the retry set. The classifier parks it `producer_down`
with `next_attempt_at` a park interval out, and only the sweep re-asks it.

The host's crash recovery is a backoff of 250 ms doubling to 2 s plus a
handshake of at most 10 s: a restart is a wait of seconds. Design 4.2 of
add-detector-plugin-protocol says a skipped group's results "are served by
the next batch"; the review of fix-micro-2026-12-27-plugin-detector-wait
named the gap and asked for a ruling on whether that sentence covers a
restart.

## What Changes

- Server only; no pixel moves (`web/` untouched). Code review alone (A18).
- THE RULING: design 4.2's sentence covers a restart. A result whose owner
  is loaded and describes again on its own WAITS for the batch: it stays
  in the retry set, bounded and paced (`design.md` R2–R4).
- THE LANDING: the batch that serves a re-joined member resolves its open
  plugin park at once, by the sweep's own engine, when the fact stored
  (`design.md` R5).
- The park stays the durable record; the sweep's Δ, attempts and reap are
  untouched.
- Zone: `internal/triage` (`plugindetector.go`, `consumer.go`, the set's
  field in `service.go`, tests) and this change's files.

## Acceptance

`TestPluginRestartWaitIsServedByTheNextBatchAndLands` reds at the base
`05ae312c` ("the returned plugin's fact must store for the re-joined
result under its own identity: got []") and greens at the tip. Its named
mutants, each red:

- **the retry removed** (`pluginRestartWaitable` answers false): red at
  the base's line.
- **the landing removed** (`typedPrePass` no longer calls
  `pluginRetryLand`): red at "the park resolves ATTACHED by the batch that
  served the re-joined result" (`outcome="" resolved=0`: the fact stored,
  the park stayed open).

`TestPluginRestartWaitLandingCoversASkippedMember` pins R5's wider half
(the scenario "A served re-joined member's park resolves at once": the
budget or lock skip's member): a result whose group the batch skipped at
the one-in-flight lock parks, re-joins the next batch, is served, and its
park reads ATTACHED after that one poll — no sweep tick, no park
interval. It reds at the base (no landing: the park stays open) and
under its mutant:

- **the landing narrowed to waiting seats** (`typedPrePass` appends to
  `rejoined` only for a waiting seat): red at "the park resolves ATTACHED
  by the batch that served the re-joined SKIPPED member".

`TestPluginRestartWaitBacksOffAndIsBounded` pins the rulings' numbers
(the ladder, the window, the share, the waitable states, the landing's
guard); its mutants, each red:

- the window removed: "past the window the wait ends";
- the backoff removed: "not this batch: a sighting is due only after its
  first rung";
- **the share asked of a seated skipped id** (`pluginRetryPrune` drops
  `!seated &&` from the cap check): "every seat under the share waits on
  its rung: the read answers none this batch" — a skipped seat held
  while the share is full must become a waiting one in place, or it
  re-joins every poll, unpaced and unbounded;
- **the conflict refusal dropped** (`pluginRestartWaitable` no longer
  refuses a type in conflict): the table's conflict row (an owned type
  whose config key is not).

The Go gate: `dev test PluginRestartWait ./internal/triage` (the
devtool's focused run carries `-race`); the touched family:
`dev test Plugin ./internal/triage` (`-race`). The whole package at
`-race` is the quiet-window committed-tree check (A17).
