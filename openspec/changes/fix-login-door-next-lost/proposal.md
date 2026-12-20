# Proposal: fix-login-door-next-lost

## Why

THE FINDING, carried from the tenth test-mechanics batch's RETURNED item 5
(`openspec/changes/fix-test-mechanics-batch-10/proposal.md`, "the login
door's boot-order 401: read, ruled, RETURNED") and the error copy's code
review (O5,
`code-review-fix-error-copy-by-kind-everywhere.prereview-glm54.md`): the
shell's unauthorized handler reads the START location (`name: undefined`,
`fullPath: "/"`), not the address the browser was given, when a 401
arrives before the router's first navigation settles — so the bounce to
the login door LOSES its `?next`, and the journey cell that stages the
door mutes the handler with a capture-phase `stopImmediatePropagation`
to dodge what it read as its own loop. The batch ruled the cure product
code and returned the item as its own change; this is that change.

The owner's ask, as the batch recorded it, verbatim: **"THE LOGIN DOOR's
BOOT-ORDER 401 … Read `App.vue`'s `onUnauthorized` and the guard: is the
race real in the product …? Rule: a pin that reproduces the race and the
cure's shape (a test-only ordering, or a product guard awaiting the
router's readiness); say which and why; if the cure is product code, this
item RETURNS to the queue as its own change (A16) and the spec says
so."**

The reading here goes one step past the batch's. The lost `?next` is
real and is the COMMON case on a hard load, not a rare interleaving (30
of 30 measured at both cache poles against a real server's own 401). And
the same blind read drops a second thing the batch did not name: the
login door's OWN address on a hard load — a failed single-sign-on
callback's `?sso=err&reason=…`, the `?local=1` hatch, a `?next=` of the
door's own — is bounced to the bare door, so the failure's sentence never
renders. That second loss is exactly what the journey's mute hides; the
loop the mute dodges is its staged world's, but the bounce it causes is
the product's.

## The race as the code reads it (symbols, no line numbers)

### The window (the installed router's bytes, vue-router 4.6.5)

`createRouter`'s `currentRoute` starts at `START_LOCATION_NORMALIZED`
(`name: undefined`, `fullPath: "/"`). `install` — that is `app.use(router)`
in `main.ts`'s `bootstrap`, BEFORE `app.mount` — issues the first
navigation, `push(routerHistory.location)`: the address the browser was
given. That navigation's pipeline (`navigate`) runs the leaving guards,
the global `beforeEach` (`installLoginDoorGuard`, synchronous for a
non-login target; the layers guard), `beforeRouteUpdate`, `beforeEnter`,
THEN the entering records' lazy component imports
(`extractComponentsGuards(…, 'beforeRouteEnter')`), `beforeRouteEnter`,
`beforeResolve`, and only in `finalizeNavigation` does `currentRoute`
become the route. So from the shell's mount to that finalization,
`useRoute()` IS the start location. `isReady()` resolves only at
`markAsReady`, and REJECTS when the first navigation is cancelled,
aborted or errored (`markAsReady(error)` rejects every queued handler).

The shell mounts inside the window: `App.vue`'s `onMounted` registers
`onUnauthorized` on `tor:unauthorized` and fires
`Promise.all([projects.load(), auth.load()])` at once.

### Which request, which order

The api client (`api` in `web/src/api/client.ts`) dispatches
`tor:unauthorized` synchronously on EVERY 401 answer. Inside the window
exactly two requests are in flight, the shell's own: `auth.load()`'s
`GET /api/v1/me` and `projects.load()`'s `GET /api/v1/projects`. Both
answer 401 on a dead credential (measured on a keys-mode server with no
bearer: 401, 401; `GET /api/v1/me/nav-badges` also 401, but the badges
poll waits for the auth probe — `refreshBadges` returns while
`auth.status === 'loading'` — so it sits outside the window). The routed
view's own requests sit outside it too: the view mounts after the first
navigation settles. The race fires when either probe's 401 answers before
`finalizeNavigation` of the first navigation; each 401 fires the handler
again (the first push lands bare; the repeats re-push bare).

### The matrix

- **A hard load of a deep link** (a reload, a bookmark, a link from a
  chat or a mail): the window is open, the shell's probes run inside it,
  and the handler reads the start location — `route.name !== 'login'` is
  TRUE (`undefined`), `route.fullPath` is `/`, so `next` is dropped BY THE
  HANDLER'S OWN GUARDS, and `router.push({ name: 'login', query: {} })`
  lands on the bare door, superseding the first navigation mid-flight.
  THE RACE FIRES.
- **An in-app 401** (the router ready): `route` is the current route and
  the bounce carries it. The race does not fire. During a PENDING in-app
  navigation the handler reads where the reader IS, not where they were
  going — an honest place to return to, ruled NOT a loss (design §7).
- **With a valid session**: `/api/v1/me` answers 200, no event, no
  bounce. The race does not fire.
- **With an expired or revoked credential**: it fires on every hard load
  whose 401 answers first. In cookie-session mode that is the next-day
  bookmark (the cookie is still sent; the session behind it has
  expired). In keys mode it is EVERY hard load: the bearer slot is
  memory-only (add-security-gates 8.12), so a reload has no credential
  and both probes answer 401. On auth=none servers it never fires (200,
  anonymous).
- **Single sign-on OFF**: the handler's push runs the login door guard,
  `ssoStatus()` answers not configured, and the SPA's login route renders
  at the bare `/login`.
- **Single sign-on ON**: the guard's pass-through is
  `window.location.replace(loginDoorUrl(to.query.next))` — with `next`
  already dropped, the door URL is the bare `/login`; the server's door
  (`handleLoginDoor`) starts the flow with no `next`; the callback lands
  on `/login?sso=ok`; `LoginView`'s `finish()` reads an empty `next` and
  lands on `{ name: 'dashboard' }`.

### What the reader loses

THE FIRST LOSS — the deep link. After sign-in the reader lands on the
projects overview, not the testrun, defect or dashboard they were sent
to, on either door. No loop.

THE SECOND LOSS — the door's own address. A hard load of
`/login?sso=err&reason=no-account` (where the server sends a failed
single-sign-on callback), of `/login?local=1`, or of `/login?next=…`:
`route.name` is `undefined` inside the window, so the handler bounces the
door to its own bare address, and the address's query is gone — the
no-account sentence, the hatch, the `next`. On a single-sign-on server
that bounce goes on through the server's door into a FRESH flow; if the
identity still has no account the callback fails again, the landing
loads again, and the shape repeats until the login limiter's per-attempt
budget answers 429 — the flow start and the callback each spend one of
the per-IP bucket's ten a minute (`oidcLimiterAllow` on every OIDC hop,
no refund on the OIDC paths) — a loop bounded by the limiter, where the honest
sentence was owed. It needs the 401 to beat the LOGIN view's chunk,
which is small: measured on loopback against the server's own 401 it
does not (0 of 30), where the journey's STAGED 401 takes it 4 of 4 —
most likely because Playwright's interception answers from the browser
process, faster than the wire (an inference, not measured). So it is
reachable, rarer than the first loss, and it is the one the journey's
mute exists to hide.

### The natural rate, measured (`natural-rate-*.mjs`, logs 16, 17, 23)

Nothing held, nothing staged, against a keys-mode server's own 401
(`16-natural-rate-REAL-401-cold.json`, `17-…-warm.json`): a hard load of
the report deep link loses its `?next=` 30 of 30 with a cold browser
context and 30 of 30 with a warm one (the report view's chunk is 85 KB
before its dependencies; the 401 is a few hundred bytes from the same
process). The callback landing's address, same server
(`23-…-callback-landing-REAL-401-cold.json`): kept 30 of 30. The
journey's held chunk does not create the race; it makes the first
loss's order certain instead of probable, and the second loss's possible
instead of rare.

## The reproduction (this spec's own; the logs under `~/.tmp-ci/login-next-logs/`)

THE UNIT PIN (`web/tests/loginDoorNext.spec.ts`, written and proven
here; the seed saved as `seed-loginDoorNext.spec.ts`): the REAL shell
(`App.vue`) over a REAL router on the REAL route table with every
component's import held on one gate, the history holding the address
before the router installs (what `install` navigates to), the REAL api
client over a stubbed wire answering 401 on `/api/v1/me`.

- ON TODAY'S TREE (`183ff157`; `01-pin-today-tree.log`): 3 failed, 3
  passed. RED: the deep link (the landing is the login route with
  `query.next` undefined while the chunk is held); the callback landing
  and the hatch and a bare `?next=` (`push` called with `{ name: 'login',
  query: {} }` — the door bounced to its own bare address). GREEN, the
  keepers: `/` opens the bare door; a hostile address never rides; the
  in-app bounce carries where the reader is.
- UNDER THE CURE (`03-pin-scratch-cure-B.log`): 6 passed.
- THE REFUSED SHAPE, awaiting the router's readiness
  (`04-pin-refused-shape-A.log`, `04-scratch-refused-shape-A.diff`): 3
  failed — every "the bounce has landed while the chunk is still in
  flight" leg (the deep link, `/`, the hostile address) reds: the reader
  waits for a chunk they will never see.

THE JOURNEY, LIVE, on a server of this spec's own (port band 9030–9039,
the product built from the clone by the recipe's steps with the install
left out; every server stopped by its recorded pid, cwd and exe read):

- `web/tests/journey/loginDoorNext.e2e.ts` (written and proven here; the
  seed saved as `seed-loginDoorNext.e2e.ts`), three cells, the handler
  LIVE: the report view's chunk held by `page.route`, the whoami probe
  staged 401. (1) single sign-on off: the landing is the SPA's door; (2)
  single sign-on on (staged configured): the guard's full-page
  pass-through, read at the door's document request; (3) the door's own
  address — the LOGIN view's chunk held, the callback landing's world as
  the error-copy journey stages it: the reason must render under the
  address and nothing may reach the door.
  - ON TODAY'S TREE (`15-journey-TODAY-mute-removed.log`, three runs):
    7 failed of 7 on every run — cells 1 and 2 land on `/login` with
    `next: null`; cell 3's page is navigated to `/login`, the sentence
    never renders.
  - UNDER THE CURE (`12-journey-CURED-mute-removed.log`, three runs): 7
    passed of 7 on every run.
- THE MUTE REMOVED from `error-copy-by-kind.e2e.ts`'s `stageTheLoginDoor`
  (`08-mute-removed.diff`): the four login-door cells run with the
  product's handler live.
  - ON TODAY'S TREE (`08-…-MUTE-REMOVED.log`, `15-…`): 4 failed of 4 —
    the call log shows the bounce and the staged world's loop verbatim:
    `navigated to "http://127.0.0.1:9031/login"` then `navigated to
    "http://127.0.0.1:9031/login"` again.
  - UNDER THE CURE (`12-journey-login-door-CURED-MUTE-REMOVED.log`,
    `12-journey-CURED-mute-removed.log`, three runs): 4 passed of 4, on
    every run. NO OTHER CURE is needed: the handler reads the door's own
    address and stays put; the cells need nothing but the mute's
    removal. Their order-dependence is named in design §4 (a staged 401
    against a small chunk): they are the mute's keepers, not the race's
    pin — the three held-chunk cells and the unit pin are.
- THE A18 PAIR (`19-…`, `21-…`, `22-a18-pair.log`, `a18-before/`,
  `a18-after/`): the login-door cells' own four screenshots
  (`login-no-account-{light,dark}-{1440,390}.png`) on today's tree with
  the mute and on the cured tree without it — byte-identical, all four.
  The cure moves no pixel.

## The ruling: the cure's shape, and what is refused

THE CURE IS PRODUCT CODE, ONE EDIT, IN THE HANDLER: `onUnauthorized` reads
the reader's ADDRESS — `router.options.history.location`, the one place
it is known before the router has a route — resolved through
`router.resolve` (synchronous; it loads no component), and reads from the
resolved address the two fields it reads today, `name` (the login check)
and `fullPath` (through `safeNext`, the `/` default dropped). The bounce
fires at the 401 as it always has and carries the address in `?next=`.
`design.md` §3 carries the scratch patch verbatim
(`02-scratch-cure-shape-B.diff`, 28 lines, applies cleanly to today's
`App.vue`).

WHY THIS SHAPE (design §6 has the whole comparison):

- It is the only source that knows the address inside the window. The
  current route does not (it is the start location); the pending
  navigation is not exposed; the router's history holds it from the
  first tick — `install` itself navigates to it.
- It never waits. Awaiting `router.isReady()` cures the loss only once
  the first navigation settles: the reader stares at a blank shell until
  a chunk they will never see loads (seconds on a slow link, the report
  view's chunk cold), and `isReady()` REJECTS when that navigation is
  cancelled, aborted or errored — a failed chunk would fall back to the
  bare door, the loss again, so the await needs a catch, a fallback
  (to the history's address anyway) and a timeout law for a chunk that
  never answers. Measured (`04-pin-refused-shape-A.log`): every
  no-wait leg reds.
- It cures both losses with the same read: the door's own address
  resolves to the `login` route, and the handler stays put.

REFUSED, each for its reason (design §6):

- **A test-only ordering** — the batch's own ruling, kept: staging the
  401 after the first navigation settles changes what the cells exercise
  and never gives the PRODUCT's handler the destination.
- **The bootstrap waits** (`App.vue` awaiting `router.isReady()` before
  the two probes): it serializes the shell's identity and projects behind
  the chunk loads on EVERY load for EVERY reader, cures only the shell's
  own two requests (any future boot-time request reopens the race), and
  leaves the handler's blind read in place.
- **Awaits the readiness, bounded** — the shape above: the wait, the
  rejection, the timeout law; its one merit (reading the router's
  resolved route) buys nothing an address does not — a redirect record's
  or a resolver's target is better resolved AFTER sign-in, under the new
  principal.
- **`window.location` read raw**: the router's own history is base-stripped
  and router-owned; the window is the same bytes for `createWebHistory`
  with no base, and the memory history of a pin otherwise.
- **A once-latch on the handler**: N concurrent 401s still push N times
  (pre-existing; the pushes share one target and the last wins); no
  defect is named by it, and it is not owed here (design §8).

## What changes

- THE CURE, in `App.vue`'s `onUnauthorized` alone (the `<script setup>`
  block): the address read from the router's history and resolved
  synchronously, in place of the current route; the login check and the
  `safeNext` ride read from the resolved address; the comment states the
  law. The template and the style blocks are byte-identical.
- THE UNIT PIN: `web/tests/loginDoorNext.spec.ts` — the real shell, a
  real router on the real table with every chunk held, the real client
  over a stubbed wire; six legs (design §4).
- THE JOURNEY PIN: `web/tests/journey/loginDoorNext.e2e.ts` — three cells
  with the handler live (design §4).
- THE MUTE REMOVED: `stageTheLoginDoor` in
  `web/tests/journey/error-copy-by-kind.e2e.ts` drops its capture-phase
  listener; its comment tells the new truth (the handler is live; the
  address is the door's own; nothing bounces).
- THE DOCS: the handler's comment (above) is the law where the code keeps
  it; `CHANGELOG.md` gains the line at the landing (the master's).
- THE DELTA: `auth-tenancy` :: "The login door redirects to SSO when
  configured", its letter carried whole, two scenarios appended.

## What does NOT change

- `router/loginDoor.ts` (`installLoginDoorGuard`), `lib/ssoDoor.ts`
  (`ssoStatus`, `loginDoorUrl`), `views/LoginView.vue`, `lib/safeUrl.ts`
  (`safeNext`), `api/client.ts` (the event), the server's door and flow
  (`handleLoginDoor`, `oidcNext`): byte-identical. The guard's
  pass-through, the door URL builder and the server's re-sanitization
  stay the three layers they are.
- The in-app bounce: a 401 after the first navigation settled carries the
  route the reader is on, as today (P1's sixth leg pins it; M7 reds a
  handler that caches the boot address).
- `/` opens the bare door (no `next=/`); a hostile address never rides
  (P1's fourth and fifth legs).
- No pixel, no interaction: the A18 pair above is byte-identical; the
  diff under `web/src` is `App.vue`'s script block alone. No UI review is
  owed (A18); the web gates every web landing owes still apply.
- No wait's budget added or widened; no skip, no retry, no quarantine, no
  deleted test; no migration; no new dependency.
- The journey's other cells: `nav.e2e.ts`'s door cell stages no 401,
  so no bounce fires today or after (read; its one run on this spec's
  unseeded server failed for the missing `demo` seed alone — two 404s,
  no 401); `product-follow-ups-batch-3.e2e.ts`'s 4h cell loads a BARE
  `/login` under staged 401s — today's bounce lands on that same bare
  address, so the cell reads the same before and after (read, not run:
  the file is outside this change's zone).

## Security: the open-redirect law, read at the new read point

THE LAW (`security` :: "No open redirects"): the post-login `next` and
every other redirect target are accepted only as a same-origin relative
path — a single leading `/`, never `//` or `/\` — and anything else falls
back to the landing page. `safeNext` (`lib/safeUrl.ts`) is its client
code: the browser-parity normalization (tab, CR, LF stripped anywhere,
the ends trimmed) and then the single-slash, no-backslash path class.

HOW `next` IS VALIDATED TODAY, hop by hop:

1. The bounce's SOURCE — `onUnauthorized`: `safeNext(route.fullPath)`
   (after this change: `safeNext` of the resolved address's `fullPath`).
   NEVER PINNED before this change at the handler itself (no unit spec
   fired `tor:unauthorized` into the shell: `grep -rn tor:unauthorized
   web/tests` finds one listener spec, `jsDetectorsApi.spec.ts`, which
   mounts no shell); P1's fifth leg is that pin.
2. The guard's door address — `loginDoorUrl`: `safeNext(firstScalar(next))`;
   pinned (`loginDoor.spec.ts`: the open-redirect table, "an open-redirect
   ?next= never rides").
3. The server's door and flow start — `oidcNext`: prefix, `//`, `/\`,
   `/*`, the byte bound, control characters; pinned (`it_oidc_test.go`'s
   folded control-char table, `TestOIDCNextBoundAtTheServer`, the
   `next_path='//host'` row at the callback's read).
4. The flow state's read — sanitized again (`auth-tenancy` :: "The
   sign-in state lives in the database": "a row is data, not a verdict").
5. The CONSUMERS in `LoginView.vue` — `nextPath()` (`startsWith('/')`
   and not `startsWith('//')`: a backslash after the slash is admitted)
   and `finish()` (`next.startsWith('/')` alone: `//host` and `/\host`
   are admitted): a DRIFT from the one law, not a hole — every hop that
   leaves the page re-sanitizes (`oidcNext` at the flow start; the
   guard's `loginDoorUrl` at the pass-through), and `router.replace` of
   a `//host` string is a same-origin path (vue-router prefixes
   `createBaseLocation()` — the origin — before `replaceState`), landing
   on the catch-all, never off-origin. UNPINNED at the consumers; queued
   by name below, outside this change's zone (`LoginView.vue` is not
   touched).

THE LAW THE CURE KEEPS: the bounce's `next` still passes through
`safeNext` — now judged on the RAW address, which is exactly where a
`//host` can appear (the path of `https://host//evil.example/x`), where
the resolved route's `fullPath` was judged before. The delta's second
scenario states it at the new read point; P1's fifth leg pins it
(`//evil.example/x`, `/\evil.example`, a tab fold: the bare door); M5
(safeNext bypassed) reds it (`//evil.example/x` rides in `?next`).

## Owner/Master Requirements Table

| # | The ask (verbatim) | Absorption |
|---|---|---|
| 1 | "THE READING, made yours: read `App.vue`'s `onUnauthorized`, the router guard, the session bootstrap (`/api/v1/me`) and the login route's `next` handling; state exactly when the race fires (which request, which order, on a hard reload of a deep link vs an in-app navigation; with single sign-on on and off; with a valid session and with an expired one) and what the reader loses (the `?next`, a loop, both). PROVE it: a unit pin (or a journey cell on a server of your own on port band 9030 to 9039, stopped by its pid) that reproduces the loss on today's tree: the spec cites its log." | The reading (above): the two probes, the order, the matrix, the two losses, the limiter-bounded loop's shape; PROVEN by the unit pin (3 red on today, log 01) AND live in a browser on the built product (7 red × 3 runs, log 15; the server stopped by its pid) |
| 2 | "THE RULING: the cure's shape, with the why: e.g. the unauthorized handler awaits the router's readiness (the first navigation settled, or a timeout) before it reads the location; or it takes the intended route from the pending navigation; or the bootstrap waits. Name what you refuse and why (a test-only ordering never cures the product: the batch's own ruling)." | RULED: the address from the router's history, resolved synchronously (design §3, §6); the await measured and refused (log 04), the bootstrap wait refused, the test-only ordering refused (the batch's ruling kept), each with its why |
| 3 | "THE ACCEPTANCE: the pin (by behaviour: after the cure, a 401 before the first navigation settles still carries the deep link in `?next`), the named mutants (each red), and the journey cell's MUTE REMOVED when the race is cured (the cell then runs without the capture-phase mute: say whether it passes without it; if it needs another cure, name it)." | P1 (six legs) and P2 (three cells) by behaviour (design §4); M1–M7 each red at its pin, run and recorded (design §5, logs 05); the mute removed: the four cells PASS without it, 4 of 4 × 3 runs under the cure, no other cure needed |
| 4 | "THE ZONE (files) and THE DELTA (the standing capability: find it under `openspec/specs/`: the shell's or auth's requirement on the redirect to the login door; a delta with scenarios only, or the nearest requirement carried whole with one scenario)." | The zone (design §10); the nearest capability `auth-tenancy` :: "The login door redirects to SSO when configured" (its client-side scenario is the only place the bounce is named), carried whole (61 lines, byte-identical: `18-gate-deltas-check.log`), two scenarios appended |
| 5 | "SECURITY, read as such: an open redirect through `next` is the next question: read how `next` is validated today (same-origin only? path-only?) and state the law the cure keeps; a pin if none exists." | Hop by hop (above); the law kept at the new read point; the handler's own pin (P1's fifth leg — none existed); the consumers' drift read as not-a-hole and queued by name |

## Queued (returned to the master, not absorbed — A16)

- THE CONSUMERS' DRIFT: `LoginView.vue`'s `nextPath()` and `finish()`
  judge `next` with `startsWith('/')` alone (the first also refuses a
  leading `//`); route both through `safeNext` and pin them (the table
  `loginDoor.spec.ts` already holds). A micro-change's class (one call
  site each, a test), no hole (every page-leaving hop re-sanitizes
  server-side or in the guard). Outside this change's zone.
- THE HANDLER'S REPEATS: N concurrent 401s push N times (pre-existing,
  today and after). Not a defect; named so nobody reads the new comment
  as promising once.

## The delta

One requirement, MODIFIED by scenarios only, its SHALL unmoved, its
letter carried whole from the main spec's own bytes (the rooted assembler
`build-deltas.py --check --root`: `TOTAL lost words: 0`, `CHECK OK`;
and an independent `cmp` of the 61 carried lines against the main spec's
block: byte-identical):

- `auth-tenancy` :: "The login door redirects to SSO when configured" —
  two scenarios appended: "The bounce before the first navigation
  settles keeps the address" (the deep link on both doors, without
  waiting; the door's own address never bounced); "The address the
  bounce reads passes the open-redirect law".

## The gates this change owes (evidence under the lane's logs)

The unit pin by the recipe's workers (`loginDoorNext.spec.ts`, green on
the cure) and its seven mutants red at their pins, recorded (M1–M7);
the three journey cells and the four unmuted login-door cells on the
seeded journey recipe (`dev web journey`), green; the A18 pair
byte-identical; the web gates every web landing owes (`bash
scripts/token-lint.sh`, `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
`reportTypeFloor.spec.ts`); `dev lint` once, at the end;
`./devtool typos`; the vocabulary gate; `openspec validate
fix-login-door-next-lost --strict` — each recorded in `tasks.md`.
