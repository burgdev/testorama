# Proposal: fix-test-mechanics-batch-10

<change type="fix-test-mechanics" scope="mcp, web unit, docs gate">Five test-mechanics items of one class in one change (A16): a detached write whose request-context threading every standing pin misses, a fixture's relative stamp that crosses local midnight once a day, a hit-area check whose default-root legs read the root but never assert it, the same check's settle rule waiting on a timing where the runtime's own signal exists, and a boot-order 401 the journey's login-door cells mute — the fifth read, ruled and RETURNED to the queue as its own change (its cure is product code); items 1–4 carry their pins and their named mutants; no product code moves</change>

## Why

THE STANDING WORDS, carried verbatim from the four records that queued
this batch:

- the train's confirmation (1219f, opus), D1's cure direction:
  **"Queue it to the next test-mechanics batch."**
- the error-copy round-2 record, §4 (the storageView bomb):
  **"a QUEUED fix (fixture an absolute timestamp, or the regex built
  from the same `toDateString` law) is the master's to schedule."**
- the docs-copy-button-floor prereview, the observations' header:
  **"Observations (no action owed by this change; the master's queue if
  any)"** — its O2 and its O3.
- the error-copy prereview, O5: **"the underlying boot-order race … is
  pre-existing in `App.vue`/the login-door guard and outside this zone —
  the lane named it for the queue; it belongs there."**

Their reading here: five items the reviews and the train's confirmation
left queued close together before anything new opens — one proposal, a
section per item, one lane, one review, one landing (A16). Items 1–4 are
test mechanics; no product code moves: `internal/mcp`,
`web/tests`, `web/src` and `scripts` keep their product bytes
(`internal/mcp/session_store.go`'s non-test bytes included — item 1's
construction is RULED in this change and lands when product code moves,
design §1.4; `web/src` keeps all of its bytes) — the change owes the code
review alone (A18, its proof the empty diff under the product paths).
Item 5 lands no file: the brief's own rule returns it to the queue as its
own change, and this spec says so (item 5 below).

THE PARENT: `83f04a99` (`main`). THE LOGS: the readings under
`/home/tobias/.tmp-ci/test-mech-b10-logs/` (every number below names its
file), the assembler beside them (`build-deltas.py`).

THE READINGS' BOX: the clone `/home/tobias/.tmp-ci/test-mech-b10-spec`;
Go tests only through `./devtool test '<Focus>' '<pkg>'` under
`scripts/compile-slot.sh` with `TMPDIR=~/.tmp-ci` and go-1.27 first on
`PATH` (the system `go` is 1.18.1 and cannot parse the module's
directive); the scratch probe an untracked file, deleted after, its
source kept under the logs (`probes/`); the shared worktree never
written (read once by accident of a bare `git status -C`, owned — a
stat-cache write at worst; every later read carries
`GIT_OPTIONAL_LOCKS=0`); `web/node_modules` never installed — the clone
has none, and the readings that needed the installed router's bytes read
the SHARED worktree's `web/node_modules/.pnpm/vue-router@4.6.5_*/dist/`
read-only.

## Item 1 — `internal/mcp`: the detached writes' request context

### The tree (symbols)

`MCPSessionStore.Validate` (session_store.go) schedules its two detached
writes — the expired row's delete and the past-a-sixth-of-the-TTL touch —
as `s.detach(func(dctx context.Context) { s.deleteRow(dctx, h, …) })` and
`s.detach(func(dctx context.Context) { s.touchRow(dctx, h) })`;
`detach` (same file) runs its function on a goroutine under
`context.WithTimeout(context.Background(), detachedWriteTimeout)` (5 s),
recovers its panics, and counts it into a wait group `flush` awaits (the
pins' seam; production never calls it). The standing pins:
`TestMCPSessionStoreExpiryDeleteIsDetached` (the refusal is not delayed
behind a held single writer, and the delete lands after the release),
`TestMCPSessionStoreDetachedWritesCarryNoRequestValues` (a source read:
`detach` names `context.Background()` and no `context.WithoutCancel`; a
detached closure handed by the TEST sees no caller; the real touch from a
`WithCaller` request context lands), `TestMCPSessionStoreTouchThrottle`,
and the hosted wire pins `TestMCPHostedDetachedWritesCarryNoBearer` /
`TestMCPHostedReplicaSweepEndsNoLiveSession` (`internal/server`,
it_mcp_session_test.go).

### The reading: the threading mutant passes every standing pin

The train's confirmation (1219f) ran M11c — `s.touchRow(dctx, h)` →
`s.touchRow(ctx, h)` inside `Validate`'s touch closure, the request's
context threaded into the detached write — through all four pins: every
one PASSED. Re-verified on today's tip (`01-item1-tip-pins.log`: the
three unit pins green under `-race`, `ok … 6.063s`; `04-item1-mutant-m11c-hosted.log`:
the two hosted pins green under the mutant, `ok … 14.084s`): the unit
leg calls `detach` directly with its own closure, so it never sees
`Validate`'s; the wire pin reds only if something also logs the caller,
and nothing does today. The cost the record names: a touch racing the
handler's return can be cancelled — the request's context dies with the
request — and the row's last-seen is left behind; the next validate
retries it, so the defect hides until a session goes idle mid-use.

### The determinism, measured at both poles (`02-`, `03-item1-probe…m11c.log`)

The pin's pole is the held writer: SQLite's write pool has one
connection (the existing expiry pin's own hold), so a detached write's
statement BLOCKS until the hold is released — the write cannot complete
inside the request's lifetime. The pin: insert a row past the touch
threshold; hold the writer; `Validate` on a cancellable request context
carrying a caller (what the transport hands); cancel the request's
context; release the writer; `flush`; read the row. On today's tree the
touch LANDS (`02-…cure-pole.log`: PASS — the row's last-seen advanced;
the write ran on the background context the request cannot cancel).
Under M11c the touch resumes only after the release, fails on the
cancelled context and the row is left unadvanced (`03-…m11c.log`: FAIL
— `the touch did not survive the request's cancellation: last_seen_at =
1699999399999, want 1700000000000`), deterministically: no race window
remains. The same pole drives the expiry delete (the row survives the
release under the delete-side threading). The probe was an untracked
file, deleted after; its source is kept (`probes/zz_b10_probe_test.go`).

### The ruling

1. **THE LAW: a detached write runs on a context the request cannot
   cancel.** The pin proves it by behaviour (the held-writer pole above,
   both writes), not by reading a comment.
2. **THE SOURCE READ HOLDS THE SHAPE BESIDE IT** (the record's
   alternative): a read of `session_store.go` by Go's parser holds that
   no function literal a validate hands to `detach` names the request's
   context variable — the threading restored reds it, naming the
   literal. The read is a record of a choice, never a ban (the
   re-anchor note travels with it: the construction of ruling 3 updates
   the read in the same change).
3. **THE CONSTRUCTION IS RULED, AND IT EXISTS**: `detach` accepts a
   function that takes NO context parameter (`func ()`), the two writes
   built by methods of the digest alone — the record's
   `s.detach(s.touchJob(h))` / `s.detach(s.expireJob(h))` — so the
   request's context is unreachable from the detached closure by type.
   It is PRODUCT code (`session_store.go`), and this batch's class is
   test mechanics: it does NOT land here (the lane-worker law: a product
   refactor is never absorbed into a batch of another class). The pin
   does not depend on it; the master queues it if the owner wants it
   (A16: named, not absorbed).
4. **THE STANDING PINS STAND**: the source read's Background/
   WithoutCancel legs and the hosted wire pins stay; the new pin is the
   one the threading cannot pass.

### The acceptance (the pin and its named mutants)

- **P1-a, behavioural**: the held-writer pole on both detached writes —
  the touch (the row's last-seen advances past a cancelled request) and
  the expiry delete (the row removed past a cancelled request). THE
  MUTANTS: M1-a the touch's closure threaded (`s.touchRow(ctx, h)`) —
  reds deterministically (measured: `03-`); M1-b the delete's closure
  threaded (`s.deleteRow(ctx, …)`) — reds at its write (the row
  survives the release).
- **P1-b, static**: no function literal passed to `detach` inside
  `Validate` references the request's context variable. THE MUTANT:
  M1-a (and M1-b) red it too, naming the literal; the lawful rewrite (a
  closure naming only `dctx` and `h`, or a method value) passes.
- The standing pins green under both mutants is the pin's REASON, not a
  fault: recorded (the train's four-pin table; `03-`, `04-`).

### The zone

`internal/mcp/session_store_test.go` (or a new
`internal/mcp/session_detached_pin_test.go` — the lane's default). NO
product file.

### The delta

`mcp` :: **"The hosted MCP endpoint's sessions live in the database"** —
one scenario appended ("A detached write survives the request's
cancellation").

## Item 2 — `web/tests/storageView.spec.ts`: the midnight time bomb

### The tree (symbols)

The fixture `view()` (storageView.spec.ts) stamps its envelope
`as_of: Date.now() - 5 * 60_000` — a RELATIVE timestamp off the real
clock. The cell "renders the as-of stamp and states the rollup delta
policy" pins the fresh stamp with `/^as of \d{1,2}:\d{2}/` — the
time-only form. `asOfLabel` (`StorageView.vue`) renders the time-only
form when `new Date(v.as_of).toDateString() === new Date().toDateString()`,
else the date form; the neighbouring cell ("renders a stale stamp with
its date …") pins the date form for genuinely old stamps and builds its
expectation with the same formatter the view runs ("never a hard-coded
24h string"). The house's clock control exists:
`vi.useFakeTimers()` + `vi.setSystemTime(...)` (dashboardChartForms,
prefsStore, uploadingState specs).

### The reading: the first whole-suite run after 23:55 reds

The round-2 record (§4) and the lane's own log
(`~/.tmp-ci/error-copy-logs/fixround/cont-flake-storageView.run2.log`):
the suite's one failure, `expected '/^as of \d{1,2}:\d{2}/', received
"as of Dec 19, 11:59 PM"`, **Start at 00:04:28** — the run crossed local
midnight; the fixture's stamp (23:59:28) landed on the PREVIOUS calendar
day, the component answered the date form, the time-only regex failed.
Green again at 00:05:01 (the stamp 00:00:01, same day). The reviewer's
attribution stands: the bomb is the TEST's (its relative fixture
crossing the day boundary against the component's same-day comparison),
not the change's — neither `StorageView.vue` nor the spec was in that
change's files. The window is the fixture's offset: five minutes a day.

### The ruling

**THE CELL FIXES THE CLOCK AND DRIVES BOTH SIDES OF A SIMULATED
MIDNIGHT.** The brief's two cure shapes: a fixed clock, or an `as_of`
built from the same day's start. RULED: the fixed (simulated) clock.
WHY NOT THE SAME-DAY-START ANCHOR: an `as_of` anchored into today (noon,
say) is green at a real 00:01 only because noon is always "today" — the
stamp it renders at 00:01 is IN THE FUTURE, a lie the freshness law's
spirit refuses ("the stamp names the data's age"), it pins the date form
nowhere, and the fixture's real-clock read stays (the cell remains
time-dependent, only its window widened from five minutes to none). The
simulated clock closes the dependence by construction: the cell reads
the real clock NEVER (the fake covers the fixture's `Date.now()` and the
component's `new Date()` alike — vitest fakes `Date`; the house
precedent stands), and it pins BOTH forms of the component's law:

- at a simulated 23:59 the fresh fixture (the simulated now minus five
  minutes) lands the same day — the time-only form, the standing
  expectation;
- the simulated clock advanced to 00:01, the fresh fixture REBUILT from
  the same simulated now lands the previous day — the date form, its
  expectation built with the same comparison and the same formatter the
  view runs (the sibling cell's precedent: never a hard-coded string).

### The acceptance (the pin and its named mutants)

- **P2-a**: the cell green at 23:59 and at 00:01 of the simulated clock,
  the two forms pinned as above. THE MUTANTS: **M2-a the comparison
  removed** (the component always answers the time-only form) — reds at
  the 00:01 leg, deterministically; **M2-b the comparison inverted**
  (always dated) — reds at the 23:59 leg, deterministically. **M2-c the
  clock control removed** IS the standing defect back — the cell's red
  rate is the five-minute window itself (the recorded real-world red:
  `cont-flake-storageView.run2.log`), a red under repetition being
  evidence, never the oracle; under the simulation the defect cannot
  hide, which is the cure's point: the cell's verdict no longer depends
  on when the runner runs.

### The zone

`web/tests/storageView.spec.ts` (the one cell and its fixture use). No
product file; `StorageView.vue` keeps its bytes — the component's law is
right, the relative fixture was the bomb.

### The delta

`test-strategy` :: **"No oracle waits on a transient state"** — one
scenario appended ("A fixture's relative stamp is driven on a simulated
clock, both sides of midnight").

## Item 3 — `scripts/docs-hit-check.mjs`: the hit-area pin's default root

### The tree (symbols)

The check's plan builds the default-root legs with `root: 0` and the
small-root pass with `root: SMALL_ROOT` (14). Each context is read into
`env` (`ENV`: `matchMedia('(pointer: coarse)')`, the computed
`rootFontSize`) — the tier and the root are READ in every context. The
context gate `judgeCoarse` faults on the tier always
(`if (!env.coarse) fault(…)`), on the root only for the small-root legs
(`if (load.root && Number.parseFloat(env.rootFontSize) !== load.root) fault(…)`);
`judgeFine` gates the tier and never the root. `where(load)` labels a
leg `root <n>px` only when `load.root` is set — a default-root leg's
label claims the default root unasserted.

### The reading: the default-root legs read the root but do not assert it

The prereview's O2: only the 14 px pass faults on a wrong root; the
default-root legs record the root (16 px in every row of the review's
manifest) but assert nothing — on an engine whose default is not the
browser's 16 px, a default-root leg judges with the measures true and
the label wrong. The judge is unaffected (the floors are px
throughout); the assertion is the gap. The record's direction:
**"compare against `load.root || 16`"**.

### The ruling

**THE CONTEXT GATE ASSERTS THE ROOT IN EVERY LEG**: the comparison
becomes the root the leg asks for — `load.root || 16` (the manifest's
default), the small-root legs against the setting's own value as before —
and a context whose computed root font size is not the root the leg
asked for is the harness fault it already is for the small-root pass
(exit 2, naming the leg, every load judged, before any button is
judged). The fine pass's legs are all default-root: the same comparison
covers them.

### The acceptance (the pin and its named mutants)

- **P3-a**: a default-root leg whose context reads a root other than the
  browser default faults (exit 2, a harness fault naming the leg) — the
  gate is the pin. THE MUTANT **M3-a: the comparison dropped back to the
  small-root legs alone** (`load.root && …`) — reds the pin: demonstrated
  by a default-root leg run in a context whose root is not 16 (a second
  browser started at another default — the small-root pass's own
  `--blink-settings` mechanics at a different value): before the cure the
  leg judges under a false label, after it faults. The lane records both
  runs; the demonstration's shape (a stubbed context or the doctored
  browser) is the implementer's (A4).

### The zone

`scripts/docs-hit-check.mjs`.

### The delta

`docs` :: **"The landing carries the product"** — one scenario appended
("The check's context gate asserts the root in every leg").

## Item 4 — `scripts/docs-hit-check.mjs`: the hit-area pin's settle rule

### The tree (symbols)

`settle(page, sel)` reads the page's button list (`BUTTONS`:
`querySelectorAll` mapped to `{index, rendered}`) and returns it when
two reads 250 ms apart agree and at least one button exists (24 tries, ~6 s
at most) — a TEMPORAL rule. The script's own header names the hazard:
the theme's code-block buttons are client-only and mount after hydration
group by group, so "a list read too early shifts every index after it".
The built runtime sets `data-has-hydrated` on the html element
(`~/.tmp-ci/docs-copy-cr-logs/51-hydration-signal.log`: one bundle
carries it, set as an attribute with its value).

### The reading: the rule holds today by luck of one-commit pages

The record's O3: the lane's timeline shows the handbook's 14 buttons
mounting in ONE commit (none at 152 ms, all at 257 ms), so the
two-read rule holds today; a page whose buttons mount in TWO commits can
settle between them — the check answers a short list, the second
commit's buttons unjudged, no vacuous-pass guard the wiser (the
no-rendered-button fault fires only when the list is empty). The record's
direction: **"`page.waitForSelector('html[data-has-hydrated=\"true\"]')`
before `settle` would make the list's completeness a fact rather than a
timing. A per-page minimum count would be the other cure."**

### The ruling

**THE EXACT SIGNAL IS THE GATE**: the page's button list is read only
once the built runtime's hydration signal has fired — the settle's first
act is `page.waitForSelector('html[data-has-hydrated="true"]')` under a
bounded timeout, and a page that never signals is a harness fault (exit
2), never a partially-judged list. The two-read stability loop MAY stay
as the belt (a cheap second guard against a late DOM settle) and is
never the gate. **WHY NOT THE PER-PAGE MINIMUM COUNT** (the record's
other cure): a minimum is either a ratchet on content (the ratchet lists
are empty and stay empty — the design system's law) or sits under the
true count and is vacuous again; it guesses what a page will hold, the
signal is the runtime's own fact (measured: `51-hydration-signal.log`).

### The acceptance (the pin and its named mutants)

- **P4-a, behavioural**: the settle refuses to read before the signal —
  a page that never sets `data-has-hydrated` ends in the harness fault,
  and a page whose buttons mount in TWO commits has both commits'
  buttons judged (the list complete when read). THE MUTANT **M4-a: the
  signal's wait removed** — reds against the two-commit page (a list
  read between the commits misses the second commit's buttons; a list
  read too early shifts every index after it). The demonstration's rig
  (a static page whose buttons mount in two timed commits, or a stubbed
  page object) is the implementer's (A4); **P4-b, static**: the settle's
  body waits the signal before its first `BUTTONS` read — the wait
  deleted reds the read naming it.

### The zone

`scripts/docs-hit-check.mjs`.

### The delta

`docs` :: **"The landing carries the product"** — one scenario appended
("The check's settle is the hydration signal, not a timing").

## Item 5 — the login door's boot-order 401: read, ruled, RETURNED

### The tree (symbols)

`App.vue` registers `window.addEventListener('tor:unauthorized',
onUnauthorized)` in `onMounted`, alongside `Promise.all([projects.load(),
auth.load()])`; `onUnauthorized` reads `route.name !== 'login'` and
`router.push({ name: 'login', query: next ? { next } : {} })` with
`next = safeNext(route.fullPath)` (dropped when `fullPath` is `/`).
`auth.load()` probes `/api/v1/me`; the api client
(`web/src/api/client.ts`) dispatches `tor:unauthorized` synchronously on
every 401 answer. The router is installed with
`installLoginDoorGuard` (router/loginDoor.ts): its `beforeEach` awaits
`ssoStatus()` — a fetch — for every navigation to `login`, and returns
`window.location.replace(loginDoorUrl(…))` when single sign-on is
configured. The journey's `stageTheLoginDoor`
(web/tests/journey/error-copy-by-kind.e2e.ts) mutes the shell's 401
handler with a capture-phase `stopImmediatePropagation` on
`tor:unauthorized`, and stages the 401s on `/api/v1/me` and
`/api/v1/auth/sessions` with `ssoStatus` answered `configured: true`.

### The reading: the race is real in the product — a lost `?next`, not a loop

The router's own bytes (the installed vue-router 4.6.5, read in the
shared worktree's `web/node_modules/.pnpm/vue-router@4.6.5_*/dist/`):
`currentRoute` starts at `START_LOCATION_NORMALIZED` — `name: undefined`,
`fullPath: "/"` — and the initial navigation starts at `install`
(`app.use(router)`, before `app.mount`); `isReady()` resolves only when
that navigation has settled. Between install and settle stands real
work: the route components' dynamic imports, and — for a landing on
`login` — the door guard's `await ssoStatus()`, a fetch. `auth.load()`'s
`/api/v1/me` probe runs in parallel from `onMounted`. A 401 that answers
first reaches `onUnauthorized` while `route` is still the start
location: `route.name !== 'login'` is TRUE (undefined), `route.fullPath`
is `/`, so `next` is dropped BY THE HANDLER'S OWN GUARD and the push
lands on bare login — the reader's deep link is lost, and the push
supersedes the initial navigation mid-flight. The journey's comment
names the same window ("the staged 401 reaches it before the shell's
first navigation settles") — its LOOP, though, is the staged world's,
never the product's: it needs `ssoStatus` answering `configured: true`
(the staged value) against an auth=none server, so the door guard's
full-page `/login` loads `/login` again without an issuer to 302 into.
In the product, single-sign-on-configured servers door out through the
server's redirect chain and auth=none servers pass through to the SPA
form — the redirect fires, the deep link does not survive it. So: the
race is real, its harm is the lost `?next` (and a superseded first
navigation), exactly the case the handler exists for (a revoked
credential on a deep link).

### The ruling: the cure is product code — the item RETURNS to the queue

A test-only ordering in the journey (staging the 401 after the first
navigation settles) would change what the cells exercise, never give the
PRODUCT's handler the destination — the handler cannot know the intended
route until the router is ready, and nothing in the test world repairs
that. The cure's shape is a product guard: `onUnauthorized` awaits the
router's readiness (`router.isReady()`) before it reads the route and
pushes, or derives the destination from the router's own history
location. Per the brief's own rule, **item 5 RETURNS to the queue as its
own change (A16)** and this spec says so: it lands no file in this
batch, and the batch names it returned, never absorbed. The journey's
mute STANDS until the cure lands (the cells' staged world needs it; the
returned change re-reads it with the product pin in place).

WHAT THE RETURNED CHANGE OWES (recorded here so the queue carries it):
a journey pin reproducing the race — the product handler LIVE (no
mute), a staged 401 on `/api/v1/me` answering before the first
navigation settles onto a deep link, the landing pinned to the login
surface WITH `?next=` carrying the deep link; the cure reverted reds it
(the landing without `next`). Its nearest standing capability:
`auth-tenancy` :: **"The login door redirects to SSO when configured"**
(its client-side scenario already carries "the auth-guard bounce after
a 401").

### The zone

NONE in this batch. The item returns.

### The delta

NONE. The returned change carries it.

## What does NOT change

- Product code: `internal/mcp/session_store.go`'s non-test bytes (the
  detach law's comment, the closures' shape and the `nolint:contextcheck`
  lines stand; the construction of item 1's ruling 3 is recorded, not
  landed); `web/src` keeps all of its bytes (`StorageView.vue`'s
  `asOfLabel` included — the component's law is right, the fixture was
  the bomb); `web/tests/journey/error-copy-by-kind.e2e.ts` keeps its
  mute (item 5 returned). `git diff --quiet` on those paths: empty.
- No pixel, no interaction: no UI review is owed (A18); the web gates a
  landing under `web/` owes still apply (the token lint and the LAW
  specs by file).
- No wait's budget added or widened; no skip, no retry, no quarantine,
  no deleted test; no migration.
- The docs-hit-check's judges, sweeps and taps stand (O1's step and O6's
  build order are the record's recorded facts, not this change's work);
  the settle's two-read loop survives as the belt, never the gate.

## Owner Requirements Table

| # | The brief's ask (verbatim) | Absorption |
|---|---|---|
| 1 | "THE DETACHED WRITES' REQUEST CONTEXT (`internal/mcp`, `MCPSessionStore.Validate`'s last-active touch and the expiry delete) … The law to state: a detached write runs on a context the request cannot cancel; the pin proves it BY BEHAVIOUR (the request's context cancelled right after the call: the write still lands); the mutant (the request's context passed through) reds it. Rule the construction if one exists that makes the request's context unreachable (a function type taking no context)." | The law stated; the held-writer pole measured at both poles (the cure lands, the threading reds, deterministically — `02-`, `03-`); the standing pins green under the threading re-verified on today's tip (`01-`, `03-`, `04-`); the source read beside it; the construction RULED (the record's job-method shape) and NOT landed — product code, queued by name (item 1) |
| 2 | "THE MIDNIGHT TIME BOMB: `web/tests/storageView.spec.ts`, 'renders the as-of stamp': the fixture's `as_of` five minutes in the past crosses local midnight … Rule the cure (a fixed clock, or an `as_of` built from the same day's start) and its pin: the test green at 23:59 and 00:01 of a simulated clock." | The cure RULED: the simulated clock (the same-day-start anchor rejected: a future stamp at 00:01, the date form pinned nowhere, the cell still time-dependent — design §2); the pin the two simulated legs (P2-a); the comparison's mutants deterministic; the clock control's removal IS the standing defect, its rate recorded (item 2) |
| 3 | "THE HIT-AREA PIN's DEFAULT ROOT: `scripts/docs-hit-check.mjs`: the default-root legs read the root but do not assert it (only the 14 px pass faults) … compare against `load.root || 16`; its mutant." | The gate ruled (`load.root \|\| 16`, every leg, exit 2); the mutant M3-a (the small-root-only comparison) reds it; the demonstration's shape the implementer's (item 3) |
| 4 | "THE HIT-AREA PIN's SETTLE RULE: … the built runtime sets `data-has-hydrated` on `<html>`: rule the exact signal (`page.waitForSelector('html[data-has-hydrated=\"true\"]')` before the settle, or a per-page minimum count), its pin and its mutant (a page whose buttons mount in two commits)." | The signal RULED (the minimum count refused: a ratchet on content or vacuous again); the signal the settle's gate, the two-read loop the belt; a never-signalling page a harness fault; the mutant M4-a reds against the two-commit page; P4-b the static read (item 4) |
| 5 | "THE LOGIN DOOR's BOOT-ORDER 401 … Read `App.vue`'s `onUnauthorized` and the guard: is the race real in the product …? Rule: a pin that reproduces the race and the cure's shape (a test-only ordering, or a product guard awaiting the router's readiness); say which and why; if the cure is product code, this item RETURNS to the queue as its own change (A16) and the spec says so." | The race read REAL — a lost `?next` (the start location's `name: undefined`, `fullPath: "/"`, grounded in the installed router's bytes), never the journey's loop (that is the staged world's); the cure is PRODUCT code (a guard awaiting the router's readiness — a test-only ordering never gives the handler the destination); the item RETURNED to the queue as its own change, the pin shape and the nearest capability recorded (`auth-tenancy` :: "The login door redirects to SSO when configured"); no file, no delta (item 5) |

## Spec deltas (the ruling)

Three requirements, each MODIFIED by scenarios only, its SHALL unmoved,
its letter carried whole from the main spec's own bytes (the rooted
assembler `test-mech-b10-logs/build-deltas.py`: `--check --root` rc 0,
`TOTAL lost words: 0`):

- `mcp` :: "The hosted MCP endpoint's sessions live in the database" —
  one scenario appended (item 1: a detached write survives the request's
  cancellation).
- `test-strategy` :: "No oracle waits on a transient state" — one
  scenario appended (item 2: a fixture's relative stamp is driven on a
  simulated clock, both sides of midnight).
- `docs` :: "The landing carries the product" — two scenarios appended
  (item 3: the check's context gate asserts the root in every leg;
  item 4: the check's settle is the hydration signal, not a timing).

No requirement's letter changes; no requirement is added. Item 5
carries no delta — it returns to the queue (A16: a batch names every
item it absorbs and every item it returns).

## Impact

- **Zone (2 test/script files edited, up to 3 new files, and the
  change's own files)**:
  `internal/mcp/session_store_test.go` (or a new
  `internal/mcp/session_detached_pin_test.go` — the lane's default);
  `web/tests/storageView.spec.ts`;
  `scripts/docs-hit-check.mjs` (items 3 and 4; the settle's rig, if it
  needs one, lives beside the script or under the lane's logs — the
  implementer's);
  `openspec/changes/fix-test-mechanics-batch-10/{proposal.md,design.md,tasks.md,specs/mcp/spec.md,specs/test-strategy/spec.md,specs/docs/spec.md}`.
  A file's name is the lane's default, never a ruling: the pins and the
  mutants are.
- **Production behaviour**: none changes.
- **Notes for the master, not this change's**:
  - Item 1's construction (the detach taking a function that takes no
    context, the two writes as methods of the digest) is product code,
    ruled and queued by name; the day it lands, P1-b's source read is
    updated in the same change.
  - Item 5 is returned: its change opens against `auth-tenancy`'s login
    door requirement, journey-first, with the product guard's shape the
    brief itself names. The journey's mute is read again there.
  - The bomb's window (five minutes a day) made the storageView flake
    once-in-many CI runs; the simulated clock makes its mutant red on
    every run — the same fact that makes the cure green everywhere.

## The gates this change owes (evidence under the lane's logs)

The focused cells under `-race`: `internal/mcp` (the new pin, both
writes' poles, and the standing detached-write pins), the web unit cell
by the recipe's own line (`storageView.spec.ts`, green at the simulated
23:59 and 00:01); every mutant red at its pin, recorded (M1-a, M1-b,
M2-a, M2-b, M3-a, M4-a, M4-b; M2-c's rate recorded as the standing
defect's); the docs-hit-check's own demonstration runs (the 15 px
default-root context; the never-signalling page; the two-commit page)
recorded; `dev lint` once at the end; `./devtool typos`; the vocabulary
gate; `openspec validate fix-test-mechanics-batch-10 --strict` — each
recorded in `tasks.md`.
