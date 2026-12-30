# Design

## The mechanism, as the code reads today (base `05ae312c`)

- `pluginGroupBuilder.add` seats a result in a group only through a type
  whose registration is `Described`; a `restarting` plugin keeps its types
  OWNED in the snapshot with the last describe's display fields, so the
  type reads owned and undescribed and `add` skips it: the result joins no
  group.
- `pluginRetryPrune`, called by `Consumer.typedPrePass` after the grouping,
  drops every retry id that joined no group under its own
  `(producer, org)` key — its liveness test. A result parked by a restart
  is indistinguishable there from a hidden or a policy-off one.
- `ladderResolveTx` finds no fact; `classifyAsyncSelection`'s arm (3c)
  answers `producer_down` (transient); `parkResultTx` writes the park with
  `next_attempt_at = now + parkRetryDeltaMs()` (15 min by default). Only
  `parkSweepTick` re-asks it, through `pluginReaskBatch`.

## R1 — The ruling: "served by the next batch" covers a restart

Design 4.2 (add-detector-plugin-protocol, archived): "A skipped group's
results PARK as transient ... and are served by the next batch." A result
whose owner is loaded and will describe again on its own was skipped by
circumstance, exactly as a budget-skipped group was: nothing was sent and
no outcome was recorded. The next batch after the plugin describes serves
it. The park stays the durable record — the wait is in memory (a server
restart falls back to the sweep, as the retry set always has).

## R2 — Which states wait

A type's owner waits when it is LOADED, owns the name, and describes
again without an operator (`pluginRestartWaitable`): the host's
`loaded`, `starting` and `restarting`, and a running process whose valid
describe has not landed (`unavailable`). Never `stopped` (no loop
restarts it; only an operator's reload, a new host generation), never the
stopping row (a running state reading down is a deliberate stop under
way), never `disabled` or `conflict` (deterministic: the fallback resolves
at once — there is nothing to wait for).

## R3 — The bound: 60 s from the first sighting

`pluginRestartWaitWindow`. The host's crash recovery is `DefaultBackoff`
(250 ms) doubling to `MaxBackoff` (2 s) and a handshake of at most
`DefaultHandshakeTO` (10 s) per attempt; `DefaultMaxConsecutive` (3)
consecutive failures disable the plugin, which is deterministic — the
fallback resolves at once and the wait ends at its next read (the owner no
longer reads self-healing). A restart that heals does so well inside 60 s.
Past the window the result is the sweep's, exactly as before.

## R4 — The backoff: 2 s, doubling, capped at 15 s

`pluginRestartWaitFirst` and `pluginRestartWaitMax`; the rung after n
re-joins is `min(2 s · 2ⁿ, 15 s)`: 2, 4, 8, 15, 15, 15 s — at most six
re-joins inside the window (at about 2, 6, 14, 29, 44 and 59 s).

- Why a backoff: a re-join is a text row in the batch's load and the seed
  heal's idempotent check for that result, and a member of the batch
  the in-process hooks and the js family see (`typedPrePass`; a js type
  runs again only for a result without its fact), and the poll
  runs every second (`defaultPoll`); a restart lasting 10 s must not cost
  ten re-joins.
- Why the first rung is 2 s: the poll's own cadence is 1 s; the host's
  shortest recovery is 250 ms of backoff plus the handshake.
- Why the cap is 15 s and not 30 s: the last re-join before the window
  closes then falls at 44–59 s rather than at the window's edge, so a
  describe landing late in the window is still caught inside it.

## R5 — The landing: the batch resolves the park it filled

`Consumer.typedPrePass` calls `pluginRetryLand` after the batch's facts
store: for every result the batch re-joined from the retry set, its open
plugin park whose fact is stored resolves NOW, through `resolveParkUnit`
— the sweep's own engine, under the same `resolved_at` compare-and-set (a
concurrent sweep tick wins exactly once). A park whose fact did not store
(the plugin declined the result, or the call failed) is not touched: the
sweep keeps its schedule and its attempts.

The rule covers every re-joined member, a budget skip's as much as a
restart wait's. Before this change a budget-skipped result's fact landed
next batch while its ATTACH waited a park interval: the same hollowness,
closed by the same rule. Named here, not slipped in.

## What stays

- A SENT call that crashed is served (F1's law): its member leaves the
  retry set in `pluginRetryNote` and its park is the sweep's.
- The seed job's served members keep the sweep's schedule (the seed is its
  own mechanism, design section 9).
- The park's Δ, `parkMaxAttempts`, the 24 h reap and the sweep's
  re-enqueue branch are untouched.
- `service.go` changes the retry set's value type
  (`map[string]bool` → `map[string]pluginRetryEntry`) and the comment
  that describes the set, nothing else.

## The shape in code

- `pluginRetryEntry` replaces the set's `bool`: a zero entry is a SKIPPED
  result (re-joins every batch, as before); `since > 0` marks a WAITING
  one with `due` and `joins`.
- `pluginRetryMembers` is the wait's clock: a waiting entry re-joins when
  its rung is due and leaves the set when its window closed.
- `pluginRetryPrune(joined, held, examined)` is the set's one writer per
  batch, in two steps. First the held ids: a waiting seat is seated on its
  first sighting or advanced one rung when a re-join found its owner
  still undescribed, and a SKIPPED seat among them becomes a waiting one
  in place. `pluginRetryOrgCap` bounds new seats as it bounds skipped
  ones — past it a result is the sweep's, as a park was — and is asked
  of the unseated only: a seated skipped id held while the share is full
  must not stay a skipped seat, or it would re-join every poll, unpaced
  and unbounded, for as long as the plugin was down. Then the verdicts:
  a joined id's seat resets to skipped (the group's outcome owns it from
  there); a waiting id the batch examined and neither joined nor held
  leaves (its owner is gone, its project stopped enabling the type, or
  it is hidden); one not examined this batch (its rung not due) waits
  on; every other seat leaves as before. `examined` is the batch's own
  `seenWant`.
- `pluginGroupBuilder` gains `held`; `add` records a waitable undescribed
  owner's result under its `(producer, org)` key.
