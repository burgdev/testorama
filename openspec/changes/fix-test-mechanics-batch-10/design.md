# Design: fix-test-mechanics-batch-10

Short by intent: five readings, one per item — items 1–4 carry a ruling
with its reason, its pin's observation and its edges; item 5 is read,
ruled and returned (no work lands). The numbers are the proposal's; the
logs are under `/home/tobias/.tmp-ci/test-mech-b10-logs/`.

## 1. Item 1 — the held-writer pole, the source read, the construction

### 1.1 Why the pole is deterministic at both ends

The pin's shape is the existing `TestMCPSessionStoreExpiryDeleteIsDetached`'s
hold, turned into an oracle. SQLite's write pool has ONE connection; a
transaction held open on it parks every later write statement until the
release (the existing pin proves the shape: the refusal answers while
the delete waits, and the delete lands after the release — "a reader
never waits on the lock"). That hold converts the mutant's race into a
fact:

- the TOUCH is scheduled inside `Validate` and its UPDATE cannot
  complete while the writer is held;
- the pin cancels the request's context BEFORE the release, so when the
  write's statement resumes the context it carries is already done;
- on the cure's tree the statement carries the store's own background
  context (`detach` builds
  `context.WithTimeout(context.Background(), detachedWriteTimeout)`) and
  lands — the row's last-seen advances (measured: `02-item1-probe-cure-pole.log`,
  PASS);
- under the threading (`s.touchRow(ctx, h)`) the statement resumes on a
  cancelled context and fails — the last-seen stays (measured:
  `03-item1-mutant-m11c.log`, the exact message naming both values).

No timing can flip either pole: the write's completion order relative to
the cancel is fixed by the hold. The expiry delete gets the same pole
(the row survives the release under the delete-side threading), one
helper, both writes.

### 1.2 The request's context carries a caller — the pole uses the real shape

The pin's request context is `WithCaller(context.Background(), bearer,
addr)` — what the transport hands (`Validate`'s callers build it). Under
the threading the detached closure would carry the caller into the
statement's context — the values the store's law keeps off a detached
write (`nolint:contextcheck`'s own comment, session_store.go). The pole
does not read the caller; it needs only the cancellation, but the shape
is the real one so the mutant cannot argue a test-only context.

### 1.3 The source read's rules (the house's parse shape)

Go's parser, `internal/mcp/session_store.go`, parsed whole (mode 0). It
finds `Validate` and its request-context parameter by position (the
`ctx context.Context` parameter of the method whose receiver is
`*MCPSessionStore` and whose name is `Validate`), then walks the body
for every call whose function is the selector `s.detach` (the receiver
identifier bound to the method's receiver) and whose sole argument is a
function literal: each literal's body must contain NO identifier equal
to the request-context parameter's name, at any depth. THE REFUSALS ARE
BY NAME: the method gone; a detach call whose argument is not a literal
(a method value is lawful — the read passes it and says so); a literal
naming the request's context variable (M1-a, M1-b red here). THE
RE-ANCHOR NOTE: the construction (§1.4) removes the literals and the
read updates in the same change — a record of a choice, never a ban.

### 1.4 The construction, ruled and not landed

It exists, and the train's record names it: `detach` accepts a function
that takes no context (`func ()`); the two writes become methods of the
digest alone (`s.touchJob(h)`, `s.expireJob(h)` — the `what` string of
the delete rides as a constant or a second argument of the digest's
kind); `detach` builds the background context and the jobs reach the
statements through the store, so the request's context is unreachable
from the detached closure BY TYPE — no read needed, no discipline to
keep. It is product code (`session_store.go`): a six-line shape change
on the write path of a security-adjacent store, which earns its own
spec's pipeline (the code review at its tier, the pins re-run). This
batch's class is test mechanics; the brief orders the construction
RULED, and the ruling stands here. P1-a and P1-b hold today's tree and
hold the construction's tree unchanged in their law.

## 2. Item 2 — why the simulated clock and not the same-day anchor

THE COMPONENT'S LAW IS RIGHT: `asOfLabel` renders time-only for a stamp
sharing the mount's calendar day and dated otherwise; the sibling cell
pins the dated form for old stamps with the view's own formatter. The
bomb is the fixture's relative stamp (`Date.now() - 5 * 60_000`)
meeting that comparison at the day's edge: inside the first five
minutes after local midnight the stamp is yesterday's, the date form
answers, the time-only expectation reds (the recorded run: Start at
00:04:28, received `as of Dec 19, 11:59 PM`, `cont-flake-storageView.run2.log`).

THE TWO CURES THE BRIEF OFFERS:

- **the same-day-start anchor** (`as_of` = today at noon, say): green at
  23:59 and 00:01 — but at 00:01 the stamp it renders is IN THE FUTURE
  (noon of today has not happened), which the freshness law's own words
  refuse ("the stamp names the data's age"); it pins the date form
  NOWHERE on the fresh leg; and the fixture still reads the real clock —
  the cell stays time-dependent, its window narrowed from five minutes
  to none by the accident of the anchor's hour. Rejected.
- **the simulated clock** (RULED): `vi.useFakeTimers()` +
  `vi.setSystemTime(...)` — the house's standing shape
  (dashboardChartForms, prefsStore, uploadingState specs; vitest fakes
  `Date` itself, so the fixture's `Date.now()` and the component's
  `new Date()` follow the same simulated clock). The cell drives both
  sides of a midnight it owns:

| the simulated now | the fresh fixture's stamp (now − 5 min) | the day verdict | the form pinned |
|---|---|---|---|
| 23:59 | 23:54, the same day | same | time-only (the standing expectation) |
| 00:01 (advanced) | 23:56, the previous day | other | dated — the expectation built with the view's own comparison and formatter |

THE CELL READS THE REAL CLOCK NEVER — green at every real wall-clock
time BY CONSTRUCTION, which is the cure, not a side effect.

THE MUTANTS' DETERMINISM, stated honestly (A4/A9):

- M2-a (the comparison removed → always time-only) reds at the 00:01
  leg on every run; M2-b (inverted → always dated) reds at the 23:59
  leg on every run. These pin the component's boundary law — the law
  the standing cells pin for old stamps but never at a fresh stamp past
  midnight.
- M2-c (the clock control removed) IS the standing defect back: its red
  rate is the five-minute window itself, once a day. The recorded
  real-world red is its evidence; "a red under repetition is evidence,
  never the oracle" applies, and the pin's determinism lives in the two
  legs, not in waiting for midnight.

MECHANICS, THE IMPLEMENTER'S: which leg sets the clock (a fresh
`vi.useFakeTimers()` per leg or one `setSystemTime` advance), where the
fixture is rebuilt, the unfake in `finally` — the sibling cells' shape
(`vi.unstubAllGlobals()`).

## 3. Item 3 — the root gate

The check's context gate already asserts the tier in every leg and the
root in the small-root pass; the cure is one comparison widened to the
root the leg asks for (`load.root || 16` — the manifest's default), in
`judgeCoarse` and in `judgeFine` (whose legs are all default-root).
Fault shape: the existing harness fault (exit 2, `where(load)` names the
leg, every load judged, before any button is judged) — no new exit path,
no new message class. THE MUTANT M3-a's demonstration: a default-root
leg run in a context whose computed root is not 16 — the small-root
pass's own mechanics (`--blink-settings=defaultFontSize=<n>`) at a
value that is not 16, or a stubbed context answering another root;
before the cure the leg judges under a false label, after it faults.
Both runs recorded. THE 16 IS THE BROWSER DEFAULT the default legs ask
for, stated in the scenario as "the browser default the manifest asks
for" — never a hard-coded number in the check's law (the value rides
the constant the manifest names).

## 4. Item 4 — the signal, the belt, and why not a minimum count

THE SIGNAL IS THE RUNTIME'S OWN FACT: the built docs bundle sets
`data-has-hydrated` on the html element when hydration completes
(`51-hydration-signal.log`: one bundle, the attribute set with its
value). The settle's first act becomes the bounded
`waitForSelector('html[data-has-hydrated="true"]')`; the two-read
stability loop survives as the belt (a late DOM settle inside the
hydrated page — a font, a lazy group — still wants the second read) and
is never the gate. A page that never signals: the selector wait times
out and the check faults — the harness-fault exit, naming the page, the
same exit a page with no rendered button already takes. NEVER a
partially-judged list: the fault precedes the first `BUTTONS` read.

WHY NOT THE PER-PAGE MINIMUM COUNT (the record's other cure): a minimum
that pins a page's true count is a ratchet on content (a copy edit that
adds a button reds the check — the ratchet lists are empty and stay
empty); a minimum set under the true count is vacuous against the very
case it is meant to catch (a two-commit page whose first commit clears
the minimum settles early again). The signal is completeness by fact;
the minimum is completeness by guess.

THE MUTANT M4-a's demonstration: a page whose buttons mount in TWO
commits — a static rig page served beside the check's own server (the
script already serves `docs-site/build` on a free loopback port; a rig
directory under the lane's logs or a testdata page served the same way
is the implementer's shape). Without the signal the settle can return
between the commits (the second commit's buttons unjudged); with it the
read waits for hydration and sees both. P4-b holds the order by a read
of the script (the signal's wait precedes the first `BUTTONS` read) —
the wait deleted reds naming it.

## 5. Item 5 — the return: what was read, what the returned change owes

THE RACE'S MECHANICS, read in the installed router's own bytes (vue-router
4.6.5, the shared worktree's `web/node_modules/.pnpm`, read-only):

- `createRouter`'s `currentRoute` starts at `START_LOCATION_NORMALIZED`
  (`name: undefined`, `path: "/"`, `fullPath: "/"`);
- the initial navigation starts in `install(app)` — `app.use(router)`
  in `main.ts`, BEFORE `app.mount('#app')` — and `isReady()` resolves
  only once it settles;
- the window between install and settle holds real work: the route
  components' dynamic imports, and for a landing on `login` the door
  guard's `await ssoStatus()` — a fetch;
- `auth.load()`'s `/api/v1/me` probe starts in `App.vue`'s `onMounted`
  and its 401 dispatches `tor:unauthorized` synchronously
  (`web/src/api/client.ts`), reaching `onUnauthorized` while `route` is
  still the start location;
- then: `route.name !== 'login'` is TRUE (undefined),
  `route.fullPath` is `/`, `next` is dropped by the handler's own
  `route.fullPath !== '/'` guard, and the push lands on bare login,
  superseding the initial navigation. The deep link is lost.

THE LOOP IS THE STAGED WORLD'S, NOT THE PRODUCT'S: it needs
`ssoStatus` answering `configured: true` (the journey's staged value)
against an auth=none server, so the door guard's full-page `/login`
reloads `/login` with no issuer to 302 into. In the product the door's
two shapes both end — the configured server 302s into the issuer's
chain, the auth=none server passes through to the SPA form — and the
harm is the lost `?next`, the exact case the handler exists for (a
revoked credential on a deep link).

WHY THE CURE IS PRODUCT CODE (and the item returns): a test-only
ordering in the journey re-stages the cells' world and never gives the
product's handler the destination — the handler cannot know the
intended route until the router is ready, and no arrangement of the
staged 401 repairs that. The cure's shape is the brief's second option:
`onUnauthorized` awaits the router's readiness (`router.isReady()`)
before it reads the route and pushes (the deep link then reads from the
settled route), or derives the destination from the router's own
history location. THE PIN the returned change owes: the journey cell
with the product handler LIVE (the mute removed), the staged 401
answering before the first navigation settles onto a deep link, the
landing pinned to the login surface with `?next=` carrying the deep
link; the cure reverted reds it. THE MUTE STANDS in this batch's tree
(the cells' staged world needs it) and is re-read by the returned
change.

## 6. The zone map

| the file | the item | the owner |
|---|---|---|
| `internal/mcp/session_store_test.go` (or a new `session_detached_pin_test.go`) | 1 | this lane alone |
| `web/tests/storageView.spec.ts` | 2 | this lane alone |
| `scripts/docs-hit-check.mjs` | 3, 4 | this lane alone |
| `openspec/changes/fix-test-mechanics-batch-10/**` | the change | this lane alone |
| (returned) `internal/mcp/session_store.go`, `web/src/App.vue`, `web/tests/journey/error-copy-by-kind.e2e.ts` | 5 | NO ONE in this batch — the returned change's |

No product file in this batch; no file another open change names (the
master's roster decides at the dispatch). File names are defaults: the
pins, the mutants and the zones' disjointness are the rulings.

## 7. Risks and limits, bounded

- **The clone has no `web/node_modules`** (never installed here, by the
  brief): the web unit cell's run belongs to the implementation lane's
  clone, whose `web/node_modules` is the worktree's symlink (the
  lane-worker skill's install law). The spec pass read the installed
  router from the shared worktree read-only and ran no web gate.
- **The system `go` is 1.18.1** and cannot parse the module's `go
  1.27.5` directive: the devtool was built with go-1.27 first on PATH
  and the focused runs carried `PATH=/usr/lib/go-1.27/bin:$PATH`
  through the compile slot (every run's log names its line). The
  implementation lane needs the same PATH prefix or the box's default
  toolchain.
- **The scratch probe touched the package untracked** for two runs and
  was deleted after; its source is kept (`probes/zz_b10_probe_test.go`);
  the mutant's edit was byte-restored (`cmp` equal, sha256 recorded in
  the logs' run lines).
- **A read of the shared worktree took no lock guard once**: a bare
  `git -C <worktree> status --porcelain` ran without
  `GIT_OPTIONAL_LOCKS=0` (owned in the proposal; every later read
  guarded; the worktree's own status was never written beyond the
  stat-cache refresh such a read may do).
- **The hydration signal is the BUILT runtime's**: the rig and the
  demonstrations belong to a lane that has a docs build (the check's
  own server shape); the spec pass verified the bundle grep log the
  review recorded, never a build of its own.
- **Every static pin is a record of a choice**: P1-b carries the
  re-anchor note (the construction updates it in the same change), P4-b
  names its shape so a settle rewrite updates the read, never fights it.
