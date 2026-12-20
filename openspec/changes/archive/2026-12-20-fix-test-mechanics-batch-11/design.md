# Design: fix-test-mechanics-batch-11

Short by intent: two readings, one per landed item (item 2 is RETURNED
to the queue as its own change — §2 is a pointer to its seed) — each
carries its ruling's reason, its pin's observation and its edges. The
numbers are the proposal's; the logs are under
`/home/tobias/.tmp-ci/test-mech-b11-logs/`.

## 1. Item 1 — the marker, the bound, the held reader

### 1.1 Why the marker's arrival is a fact about the forbidden rows

The test's negative assertion ("`av-api` and `gv-1` never reach `dev.web`")
is sound only relative to a positive fact: everything the test seeded has
been judged. Today that fact is a 700 ms sleep. With the marker LAST and
time-ordered it is a theorem of the transport's own order:

- the seeded rows are committed in seed order (one autocommit write
  each, returned before the next; three on the virtual fan, two on the
  visibility boundary); the marker's commit implies the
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
is the greatest of the seeded rows before it waits. A seed order reversed is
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
marker's quiet time is inside one poll (the fix round's record lines on
the body: 21–104 ms warm and 250 ms cold on the virtual fan, 42–104 ms on
the visibility boundary, at the 200 ms cadence — `fixround/10-`,
`fixround/11-`; the reproduction's passing iterations agree: p50 1.29 s
held a fixed 0.7 s sleep and ≈0.5 s of setup).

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

### 1.4 The held-reader pole: the pins BEFORE the seed, and why it is deterministic

`db.Open` gives SQLite's read pool `SetMaxOpenConns(8)`; the tail's query
(`m.db.Read.QueryContext` under the manager's base context — no deadline)
and the gate's reads park when every connection is pinned. THE ORDER (round
1's D1): the connect first (`openVisSSE` — its gate's reads and the topic
expansion need the pool), THEN the pins, THEN the seed, the stall timed
from the seed, then the wait. WHY NOT PINS AFTER THE SEED: a tail tick
whose query is issued between the marker's commit and the last pin's
queuing finds a connection free, reads the marker and delivers it before
any hold — the pin would be green without having stalled anything, and
M1-a green with it (the review measured it: a 150 ms late pin delivers the
marker in 8–45 µs and the mutant passed 3/3; in the first cut's order the
window was sub-millisecond — "reds on every run" was near-true). WITH THE
PINS FIRST every query issued before the seed has a snapshot that predates
it, and every query issued after queues behind the pins (`database/sql`
serves its waiters before the free list): no tick can read the marker
before the release, on any run. The pin pins `Stats().MaxOpenConnections`
connections (read at run time, never a typed 8) CONCURRENTLY — one
goroutine per pin, so every pin is queued before any later reader — and
waits for all of them (a bounded wait; measured 199–224 ms on the virtual
cast, 199–206 ms on the visibility cast: the server's in-flight reads
return first — OUTSIDE the wait's clock, which starts at the seed). THE
STALL: `time.AfterFunc(stall, release)` armed as the seed's last write
returns, the timer stopped and the release idempotent; a cleanup releases
on a red, so the env's `d.Close` never waits on a pin. THE POLES: during
the hold no poll can run — nothing is delivered, whatever the load; after
the release the next tick (≤ one cadence) delivers; so the marker lands in
(stall, stall + one cadence + the pipeline's work] on EVERY run: green
well inside the bound (measured 786–790 ms after the seed on both casts,
3/3 each), red under the 500 ms bound (measured 3/3 at exactly the limit,
the dump naming the tail's query queued behind the pins: `pool InUse=8
WaitCount=3`). No interleaving flips either pole.

THE BODY AND ITS CASTS: one function — connect, pin, seed, stall, wait —
whose parameter is the CAST (the env builder with its cadence, the token
and the topics, the marker run, the forbidden runs, the seed rows); the
virtual cast (`vtEnv` with `c.SSEPollInterval` stated, `dev.web` on
`project.<vp>`, `av-api`/`gv-1` forbidden, `av-web` the marker) and the
visibility cast (`itVisEnv`'s cast with the cadence stated through an
opts-bearing sibling, `bounded.token` on `project.alpha`, `run-elara`
forbidden, `run-im910` the marker). BOTH tests are the body's invocations with no stall
at the product's cadence under the 100-poll bound; the pin is
the body's stalled invocation over THE VIRTUAL CAST (the richer path — the
topic expansion and the per-frame gate — proves the construction once for
both; a second standing pin over the visibility cast would double the
pin's ≈1.3 s on every CI run for the same law: built in the fix round as
evidence — green 3/3 at 786–790 ms, red 3/3 under M1-a — and not ruled into
the tree). The standing tests' own 20 s bound is not stalled in the tree:
a 19.5 s hold per CI run would cost the heavy `internal/server` package
that time on every run for a fact the pin already proves at its scale —
the same helper, the same body, the same law, its own declared bound
(`Quiet: 100 ms × 20` — twenty polls, 2 s, since the code review's O1 of
2026-12-20: the post-release pipeline read 146 ms under a neighbour's
load, the marker at 896 ms of a 1 s bound, margin 1.1x; the comment
saying what it proves and that the record line's `margin<10x` marker is
EXPECTED there: the bound is the stall's own scale, ≈2.5×).

THE HELPER: `sseReader.waitFor` has no caller once both tests run the body.
It is REMOVED, and `r_lines` (the drains' adapter) with it — its shape, a
shared deadline that consumes the lines it does not match, IS the
swallowed-leak hole (shown at the helper's own level: the forbidden frame
first → `the post-marker drain read 0 line(s), leak caught: false`), and a
helper left in a test file is the next SSE test's reach; the law names ONE
wait helper. The `sseReader` type, its reader goroutine and `openVisSSE`
stay — the body reads `conn.lines` through the predicate. The analytics
stub's `waitFor` is another helper, untouched.

### 1.5 Edges

- `wait.For` is called on the test's goroutine (its `Fatalf` requires it);
  the predicate's `t.Log` of the dump is therefore lawful.
- Each test's env is its own (own database, own manager): `t.Parallel()` is
  safe for every invocation; a pinned pool is invisible to every other
  test's env.
- The visibility cast's env is `itVisEnv`'s (an API-role process: no
  maintenance jobs), reached through an opts-bearing sibling that states
  the cadence; the standing `itVisEnv` delegates to it, so its many other
  callers change nothing.
- The precondition (the marker sorts last) is checked before the wait and
  before any stall: M1-c and M1-d red it, never a frame.

## 2. Item 2 — RETURNED: the seed of `fix-job-lease-exclusive-test`

Item 2 outgrew this batch (A16: an item that outgrows the batch returns
to the queue, never swells it — three spec rounds and two fix rounds, two
NEW logic defects still at the third round, D2 and D3, and the edge R1).
Its design — the ledger's three laws and why L1 is exact, the two-phase
body, the steal through the injected clock and the handover by expiry,
the edges (this section's §2.1–2.4 as they stood at the tip) — is kept
WHOLE in the proposal under "Returned: the seed of
fix-job-lease-exclusive-test", with the body as built (`readWindow`), what
the rounds found (D1, D2, D3, R1), the two-handle stalled-heartbeat
construction and Q1 (a standing pin: for that change to rule) and the
product facts (a lease born expired on a cold pool; the release write on
the cancelled loop's context). `internal/ops/jobs_test.go` is main's
bytes; the standing test stays as it is on main.

## 3. Item 3 — the needle's anchor, and the sentinel

### 3.1 The needle

`settleBody.search(/^\s*await page\.waitForSelector\('html\[data-has-
hydrated="true"\]'/m)`: with the `m` flag `^` matches at every line start;
`\s*` cannot cross `//` or `/*` on a line, so a line comment or a one-line
block comment carrying the awaited text is not a match (a block comment
spanning lines, the call alone on its own line, matches — the returned
rig leg closes that class); `search` returns the match's index or −1, and the order comparison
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
| `internal/server/it_virtual_test.go` | 1 (the body, the pin) | this lane alone |
| `internal/server/it_visibility_test.go` | 1 (the second file: the sibling test on the body, the helper removed) | this lane alone |
| (returned) `internal/ops/jobs_test.go` | 2 | NO ONE in this batch — `fix-job-lease-exclusive-test`'s (main's bytes) |
| `scripts/docs-hit-check.mjs` | 3 | this lane alone |
| `openspec/changes/fix-test-mechanics-batch-11/**` | the change | this lane alone |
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
  deleted after (their sources kept under `probes/` and, for the fix
  round, `fixround/probes/`); item 2's mutants M2-a and M2-c were
  byte-restored edits of product files (`sha256sum -c` OK:
  `00-sha256-before.txt`, `fixround/00-sha256-before.txt`) — now the
  seed's.
- **The fix round's builds are the spec's evidence**: the reordered pin on
  both casts (the cure 3/3, M1-a 3/3, M1-b 3/3, M1-c on both casts, M1-d
  24 of 40 — `fixround/10-`–`14-`). The round-1 review's own builds
  (`test-mech-b11-rv1-logs/20-`–`22-`) agree. (Item 2's builds — the
  two-phase body and its mutants, `fixround/20-`–`24-` — are the seed's.)
- **The visibility cast's pin is evidence, not a ruling**: it stands or
  falls with the virtual cast's; a later reading may add it to the tree
  for its own reason (a cast-specific drift), never for the law's.
- **The 100-poll multiple is a ruling with its evidence named** (the
  standing 25 polls exceeded once in 300 and once on CI): the record line
  the helper logs on every green run is the evidence for the next
  reading; the lane may not lower it without one.
- **Every static pin is a record of a choice**: the needle names its shape
  so a settle rewrite updates it, never fights it; the precondition names
  the seed order so a reordered seed reds the precondition, never a frame.
- **Item 1's fix round (O1's twenty polls)**: the pin ×50 green at the
  2 s bound, the marker 781–869 ms after the seed
  (`fixround/impl-41-pin-x50-green.log`); M1-a 3/3 red at the 500 ms bound
  (`fixround/impl-40-m1a-bound-below-stall-x3.log`). Item 2's fix-round
  evidence is the seed's, under the proposal's heading.
