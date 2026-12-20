# Design: fix-test-mechanics-batch-11

Short by intent: three readings, one per item — each carries its ruling's
reason, its pin's observation and its edges. The numbers are the
proposal's; the logs are under `/home/tobias/.tmp-ci/test-mech-b11-logs/`.

## 1. Item 1 — the marker, the bound, the held reader

### 1.1 Why the marker's arrival is a fact about the forbidden rows

The test's negative assertion ("`av-api` and `gv-1` never reach `dev.web`")
is sound only relative to a positive fact: everything the test seeded has
been judged. Today that fact is a 700 ms sleep. With the marker LAST and
time-ordered it is a theorem of the transport's own order:

- the three rows are committed in seed order (three autocommit writes,
  each returned before the next); the marker's commit implies the
  forbidden rows are committed;
- `Manager.tail` reads, in ONE statement per poll, every visible row past
  the cursor `ORDER BY e.id`, and `broadcast`s the batch in that order
  (`internal/live/manager.go`): a snapshot that holds the marker holds
  the forbidden rows, and they precede it in the batch — or sat in an
  earlier batch; the cursor is `""` at boot here — `Start` runs inside
  `server.New`, before any request, on a database no migration seeds an
  outbox row into, and `vtEnv`'s setup writes none — so no seeded
  id can fall below it (the stranding the outbox id law guards against —
  the reason the seeds follow the law by choice);
- the handler's loop (`handleEvents`, routes_live.go) drains the
  subscriber's channel FIFO: for each frame `gate.allow` decides
  synchronously — `av-api` matches the topic `project.alpha`, is judged by
  `RunVisible` (outside `dev.web`'s alpha boundary: denied, the verdict
  cached per run id in `g.seen`); `gv-1` matches no expanded topic and is
  never enqueued; the marker is judged allowed and written;
- the `project.activity` summary of a forbidden run (run-keyed, broadcast
  after the batch, rate-capped to one per two seconds) rides the SAME
  cached verdict (`g.seen[testRunID]`) when the handler reaches it after
  the marker — a leak of the summary without a leak of the data frame is
  impossible by the gate's own cache. So the marker on the wire proves
  every seeded row was judged; nothing seeded can follow it.

THE PRECONDITION pins the order itself: the test asserts the marker's id
is the greatest of the three before it waits. A seed order reversed is
invisible to behaviour without a leak (M1-c, M1-d red the precondition,
not a frame).

### 1.2 The bound: derived by the type, stated by the declaration

`wait.Bound{What, Quiet, Multiple}` (`internal/testutil/wait`): the bound
is `Quiet × Multiple`, refused when `Quiet` is zero or `Multiple` below
one, and on success the helper logs the measured time against the bound
(`margin=…x`, a greppable `margin<10x` under ten) — law L3 moved from a
comment into the compiler, and the record the next bound reads. THE
DERIVATION HERE: `Quiet` is the SSE poll interval the test's env SETS
(`c.SSEPollInterval = 200 * time.Millisecond` — the product default, now
said; the standing `vtEnv` passes `nil` and inherits it unsaid); the
marker's quiet time is one to two polls (the passing iterations: p50
1.29 s holds a fixed 0.7 s sleep and ≈0.5 s of setup). `Multiple` is 100:
the standing budget (5 s = 25 polls unsaid) was exceeded once in 300 on a
loaded box and once on CI; a hundred polls is a hundredfold slowdown of
one pipeline and costs nothing on a green run. WHY NOT THE PACKAGE's 30 ms
convention: the stall is load-induced in ABSOLUTE time; the same multiple
over a 6.7× shorter cadence would give a 3 s bound — the flake back.

The predicate drains the reader's channel without blocking on each check
and inspects EVERY line it consumes: a forbidden run id on any line is the
leak (the predicate returns true and the test fails with today's line,
naming the run); the marker's DATA frame (`"testrun":"av-web"`) is the
fact. The 700 ms sleep and the post-marker drain are gone: by §1.1
nothing seeded can follow the marker, and the lines before it were each
judged as they were consumed.

### 1.3 The failure tells liveness from the gate

Two failure lines, never one: `wait: the marker frame av-web reaches
project.<vp> on the virtual fan: not met within the 20s bound (quiet 200ms
x 100), N checks` — the transport did not deliver the awaited fact (the
helper's line names the fact and its derivation); `frame leaked through
the virtual fan: <line>` — the gate let a forbidden run through (the
product's law). THE DUMP: the helper calls the predicate once more
exactly on the limit; the predicate sees the limit reached and first logs
the transport's state: the outbox rows by id and run (read on the WRITE
pool, which the hold does not touch — the marker's presence proves the
test's own write landed), the stream's state (`conn.closed` not closed:
open, its reader alive; closed: the stream ended), the lines seen since
the connect, the read pool's stats. Measured on the mutant (`03-`): `the
stream is open (reader alive); outbox=[…:av-api …:gv-1 …:av-web]
(err=<nil>); lines seen=1`. Three signatures are thereby told apart: the
marker never written (absent from the dump), the stream dead (`closed`),
the pipeline stalled (both well, nothing delivered) — the batch-9 shape (a
timeout dumps the host's state before failing).

### 1.4 The held-reader pole, and why it is deterministic

`db.Open` gives SQLite's read pool `SetMaxOpenConns(8)`; the tail's query
(`m.db.Read.QueryContext` under the manager's base context — no deadline)
and the gate's reads park when every connection is pinned. The pin pins
`Stats().MaxOpenConnections` connections (read at run time, never a typed
8) CONCURRENTLY — one goroutine per pin, so every pin is queued in
`database/sql`'s waiter queue before any later reader — and waits for all
pins (a bounded wait; measured 194–365 ms: the server's in-flight reads
return first). THE STALL: the pins close at 750 ms (`time.AfterFunc`, the
timer stopped and the release idempotent; a cleanup releases on a red, so
the env's `d.Close` never waits on a pin). THE POLES: during the hold no
poll can run — nothing is delivered, whatever the load; after the release
the next tick (≤ one cadence) delivers; so the marker lands in
(stall, stall + one cadence + the pipeline's work] on EVERY run: green
under the 1 s bound (measured 783, 791, 783 ms), red under the 500 ms
bound (measured 3/3 at exactly the limit). No interleaving flips either
pole — the batch-10 held-writer pole's sibling, on the read side.

The standing test's 20 s bound is not stalled in the tree: a 19.5 s hold
per CI run would cost the heavy `internal/server` package that time on
every run for a fact the pin already proves at its scale — the same
helper, the same body, the same law, its own declared bound (`Quiet:
100 ms × 10`, the comment saying what it proves).

### 1.5 Edges

- `wait.For` is called on the test's goroutine (its `Fatalf` requires it);
  the predicate's `t.Log` of the dump is therefore lawful.
- The pin's env is its own (own database, own manager): `t.Parallel()` is
  safe for both invocations; a pinned pool is invisible to every other
  test's env.
- `TestVisibilitySSEIT` keeps its bytes (returned, a like item): the
  `sseReader.waitFor` helper stays for it.

## 2. Item 2 — what a steal preserves, and the ledger that states it

### 2.1 The invariant, exactly

A steal has an abort LAG: the challenger's claim succeeds and its run
function enters at once, while the dispossessed holder's run function is
still in flight until its NEXT heartbeat finds the row's owner changed
(one beat, 133 ms here, plus whatever the box stalls) — the product's own
comment says it ("another worker may already be executing"). So "two run
functions never in flight at once" is not what a lease preserves, and an
assertion of zero overlaps would red on every lawful steal exactly as the
standing one does. What the claim's single statement DOES guarantee: a
claim succeeds only when the row's `lease_until <= now − margin` or the
owner is the claimant — no run BEGINS while another's lease is live; and
the heartbeat aborts the run that lost it. The ledger states those two
facts and reads the row for the third.

### 2.2 The ledger's three laws, and why L1 is exact

Each run records: its worker; `enteredReal` (one timeline, for interval
intersection); `enteredClock` (its registry's `Now` — the clock the claim
used); the jobs row as the run's OWN entry read it (`ListJobs` on the read
pool: `owner`, `lease_until`); and, under the ledger's lock, `exitedReal`.
THE LAWS:

- **L1** — for every pair whose intervals overlap (the earlier not exited
  when the later entered), unless the earlier's entry read already named
  ANOTHER owner (dispossessed at entry: recorded, unchecked here — its own
  claim time is gone), `later.enteredClock − earlier.entryRow.lease_until
  ≥ margin`. This is the claim's own predicate restated: the claim
  succeeded only if `lease_until ≤ later.claimNow − margin`, `later.enteredClock
  ≥ later.claimNow`, and renewals only move `lease_until` FORWARD (a
  renewal between the earlier run's claim and its entry read makes the
  anchor LATER, and the steal's check used the latest value) — so every
  lawful steal satisfies L1 with no slack for the claim-to-entry delay
  that an entry-anchored law would need on a stalled box. The comparison
  mixes the two registries' clocks exactly as the product does: under the
  forced drift the later run's clock is AHEAD, and the law reads the
  larger lapse (measured 355–365 ms against the 100 ms margin).
- **L2** — every run that lost its lease has exited: a fact waited for
  through the one helper (`What: "the dispossessed run exits"`, `Quiet`
  one beat measured, `Multiple` a stated number of beats).
- **L3** — after L2 exactly one run is in flight and the row's owner is
  that run's worker; the handover removes the CURRENT holder.

THE WINDOW (200 ms, five challenger ticks) is the defect's opportunity:
a handed-to-both claim enters inside it (the loser's first tick, ~40 ms
after the winner's). L1 is evaluated at the window's end (fail fast) and
again at the close, over the whole ledger; the window's wall-clock length
under load (CI's ran ~3× long — which is how a LAWFUL steal landed inside
it) no longer decides anything.

### 2.3 The forced steal, and the handover's non-overlap

The drift: the challenger's `Now` returns `time.Now().Add(TTL + margin +
100 ms)` — beyond the drift the margin bounds, so its FIRST tick
(`Interval` after `EnsureJob`) finds `lease_until ≤ now − margin` and
steals; the holder's next heartbeat returns false → the WARN → `cancel()`
→ its run exits. Deterministic on every run: no stall, no luck (measured
5/5: one lawful overlap, the dispossessed run exits, the row names the
challenger). The handover after it never overlaps: `RemoveJob` cancels the
holder's run (it returns, stamping its exit, BEFORE `RunOnce` reaches
`ReleaseJob` on the same goroutine), the released lease (`lease_until = 0`)
is claimable at once, the other registry's next tick claims — its entry
follows the exit. M2-b (the standing assertion) reds here with CI's lines;
M2-c (the abort removed) reds at L2 — the dispossessed run never exits.

### 2.4 Edges

- The exit stamp is written under the ledger's lock: the probe's first cut
  wrote it bare and the detector reported the read in `inFlight`
  (`04-`, iteration 1) — the lane's ledger locks both.
- The "dispossessed at entry" arm is reachable only by a stall longer than
  TTL + margin between a claim and its run's entry (the heartbeat renews
  meanwhile): recorded when met, never asserted on.
- The teardown's `database is closed` ERROR lines and a late `lease lost`
  WARN (the heartbeat meeting a closed pool) are the harness's noise, as
  the record attributed them; the ledger reads none of them.

## 3. Item 3 — the needle's anchor, and the sentinel

### 3.1 The needle

`settleBody.search(/^\s*await page\.waitForSelector\('html\[data-has-
hydrated="true"\]'/m)`: with the `m` flag `^` matches at every line start;
`\s*` cannot cross `//`, so a comment carrying the awaited text is not a
match; `search` returns the match's index or −1, and the order comparison
against the first `BUTTONS` read is unchanged. WHAT REFUSES: the `await`
dropped (no line begins with it — `10-item3-d`, exit 2 before any server
or load); the call un-awaited with a decoy comment (`-f`); the wait moved
after the first read (the standing order comparison); a reformat that
splits `await page` from `.waitForSelector` — LOUDLY, with the P4-b line,
and the needle is updated in the same change (the re-anchor note). WHAT
PASSES: only a statement that begins `await page.waitForSelector(
'html[data-has-hydrated="true"]'` — an awaited, unbounded-by-race wait on
the exact selector.

### 3.2 Why not the plainer pins

- THE STANDING RIG LEG (the review's O3(ii)): the two-commit rig served by
  the check's own server, its count asserted at startup or on a
  `--self-test` flag — the behavioural pin that closes the whole class by
  a count on a fixture. It is a fixture page plus a leg on the DEPLOY gate
  (~15 s a run), a harness feature: outside this batch's class and size
  (A16), returned by name. It would also carry P3-b into the tree.
- THE READ UNDER `web/tests/`, OR A UNIT PIN WITH A FAKE PAGE (O3(i) and
  its behavioural cousin): both need the gate script importable behind a
  main guard. A guard that fails to recognise "I am the entry point" turns
  the deploy gate into a silent no-op — exit 0, nothing judged, the site
  deploys unjudged. REFUSED: "nothing it names deploys" must never rest on
  a guard's correctness. (The top-level build check before `main()` is
  the same reason the copies must pass it to reach the read at all.)
- The one-token needle (`indexOf("await page.waitForSelector(…")`) is the
  review's direction and closes O1's shape alone; a comment stands in for
  the call (`10-item3-e`): the anchor costs nothing more and closes it.

### 3.3 The sentinel

`settle` returns `null` when the page never signalled; both judges return
on it before the vacuous-pass fault. Two fault classes stay distinct by
construction: "the list was NOT read" (the settle's line: the leg, the
selector, the bound) and "the list was read and holds no rendered button"
(today's vacuous-pass line). A collapsed sentinel (`[]` again) is M3-c:
two faults per load, red at the pin (the count: 6 against 3 on the rig).

## 4. The zone map

| the file | the item | the owner |
|---|---|---|
| `internal/server/it_virtual_test.go` | 1 | this lane alone |
| `internal/ops/jobs_test.go` | 2 | this lane alone |
| `scripts/docs-hit-check.mjs` | 3 | this lane alone |
| `openspec/changes/fix-test-mechanics-batch-11/**` | the change | this lane alone |
| (returned) `internal/server/it_visibility_test.go` | the sibling | NO ONE in this batch — the next batch's |
| (returned) `scripts/` rig + leg (O3) | 3's standing leg | NO ONE in this batch — its own change's |

No product file in this batch; no file another open change names (the
master's roster decides at the dispatch). File names are defaults: the
pins, the mutants and the zones' disjointness are the rulings.

## 5. Risks and limits, bounded

- **The reproduction's rate is the box's, not the test's**: 2 in 300 under
  a neighbour's load against the probe's 1 in 850 quiet; iteration 1's
  cold profile (10.67 s: the template built in the test binary) and
  iteration 105's warm one (5.78 s) are both recorded; the cure is judged
  by the pin, never by a count.
- **The clone's `web/node_modules` is a symlink** to another lane's
  install: read and executed (Playwright's import), never written; the
  docs build the real-run sanity needs belongs to the implementation
  lane's clone (the recipe's private install under `docs-site/`).
- **The rigs are copies** of the tenth batch's (under that lane's logs),
  copied into this pass's logs with their mtimes refreshed so the
  top-level stale-build check passes; the original rig directories were
  never written.
- **The probes were untracked files** in the clone for their runs and
  deleted after (their sources kept under `probes/`); the mutants M2-a and
  M2-c were byte-restored edits of product files (`sha256sum -c` OK:
  `00-sha256-before.txt`).
- **The 100-poll multiple is a ruling with its evidence named** (the
  standing 25 polls exceeded once in 300 and once on CI): the record line
  the helper logs on every green run is the evidence for the next
  reading; the lane may not lower it without one.
- **Every static pin is a record of a choice**: the needle names its shape
  so a settle rewrite updates it, never fights it; the precondition names
  the seed order so a reordered seed reds the precondition, never a frame.
