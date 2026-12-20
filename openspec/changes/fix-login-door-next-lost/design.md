# Design: fix-login-door-next-lost

## 1. The law

A 401 sends the reader to the login door carrying THE ADDRESS THE BROWSER
WAS GIVEN — in `?next=`, through `safeNext` — whether or not the router's
first navigation has settled; the bounce never waits for that navigation.
The login door's own address is never bounced: the 401 there is the
door's own probe. `/` and an address the open-redirect law refuses open
the bare door.

## 2. The window, in one paragraph

vue-router 4.6.5 (the installed bytes): `currentRoute` is
`START_LOCATION_NORMALIZED` (`name: undefined`, `fullPath: "/"`) until
the FIRST navigation's `finalizeNavigation`; `install` (run by
`app.use(router)` in `main.ts`'s `bootstrap`, before `app.mount`) issues
it as `push(routerHistory.location)`; its pipeline (`navigate`) runs the
guards, THEN the entering records' lazy component imports, then
`beforeResolve`, then finalizes. `App.vue`'s `onMounted` registers the
handler and fires `auth.load()` (`GET /api/v1/me`) and `projects.load()`
(`GET /api/v1/projects`) inside that window. A 401 answering before the
finalization — on a dead credential, both probes answer it — reached
`onUnauthorized` while `useRoute()` was still the start location: the
login check passed (`undefined !== 'login'`), `fullPath` was `/`, and the
push landed bare. The window exists only for a page load's first
navigation; every in-app 401 reads a real route.

## 3. The cure — one edit, in the handler

`web/src/App.vue`, `onUnauthorized`, the `<script setup>` block alone
(the scratch patch of this spec's record, `02-scratch-cure-shape-B.diff`;
the comment is the law the code keeps — the implementer's words may
differ, the read may not):

```ts
function onUnauthorized() {
  // …?next= returns THE ADDRESS, never the current route
  // (fix-login-door-next-lost): on a hard load `route` is the router's
  // START location until the first navigation settles — after the route
  // chunk's import — and the shell's own probes answer inside that
  // window; the router's history holds the address the browser was
  // given before the router has a route. Resolved synchronously (resolve
  // loads no component): the bounce never waits for a chunk the reader
  // will not see, and the door's own address is never bounced
  const where = router.resolve(router.options.history.location)
  if (where.name !== 'login') {
    const next = where.fullPath !== '/' ? safeNext(where.fullPath) : undefined
    router.push({ name: 'login', query: next ? { next } : {} })
  }
}
```

What moves and what does not:

- THE SOURCE, and nothing else: `route` (the current route ref) becomes
  the resolved address. The two fields read are the same two (`name` for
  the login check, `fullPath` for `next`), the login check is the same
  check, `safeNext` is the same call, the `/` default is dropped the same
  way, the push is the same push.
- `router.options.history.location` is public (`Router.options:
  RouterOptions`, `history: RouterHistory`, `location: string`): the
  address the history holds — base-stripped, the one `install` navigates
  to. `router.resolve(string)` is synchronous and loads no component (it
  matches the path against the records; the lazy imports run only in
  `navigate`'s component stage) — the bytes were read for both.
- The read is NOT cached: the handler resolves the address at every 401
  (the in-app bounce reads where the reader IS then — M7).
- No await, no timeout, no latch, no new state.

## 4. What a test pins (A4: behaviour, never mechanics)

### P1 — the unit pin (`web/tests/loginDoorNext.spec.ts`; the seed is
this spec's, proven on both trees)

The real shell over a real router on the real route table (every
component's import held on one gate — the login route's alone free, so
the door can open), the history holding the address before the router
installs, the real api client over a stubbed wire (401 on `/api/v1/me`,
the SSO probe off, empty lists elsewhere). Six legs:

1. **The deep link.** WHEN a hard load of
   `/spaces/general/projects/demo/testruns/<id>/report?show=hidden#result-7`
   meets the 401 while the chunk is still held — THEN the landing is the
   login route with `query.next` equal to that address and the history
   holding the door with it, ONE push; AND WHEN the chunk then lands —
   THEN the landing is unchanged (the superseded first navigation
   changes nothing).
2. **The callback landing.** WHEN the address is
   `/login?sso=err&reason=no-account` — THEN no push, before and after
   the chunk lands; the route and the history keep the address.
3. **The hatch and a `?next=` of the door's own** (`/login?local=1`,
   `/login?next=%2F…`): as leg 2.
4. **The root.** WHEN the address is `/` — THEN the bare door: the login
   route, no `next`, the history at `/login`.
5. **A hostile address.** WHEN the address is `//evil.example/x`,
   `/\evil.example` or `/\t/evil.example` — THEN the bare door: no
   `next` rides, the history at `/login`.
6. **The in-app bounce.** WHEN the first navigation settled, the reader
   pushed on to `/spaces/general/projects/demo/testruns?filter=failed`,
   and a 401 answers — THEN the landing is the door with THAT route in
   `next` (where the reader is, not where they booted); and a second 401
   on the login route pushes nothing.

ON THE TIP: legs 1–3 red (`01-pin-today-tree.log`), legs 4–6 green.
ON THE CURE: six of six (`03-pin-scratch-cure-B.log`). The pin
typechecks under the recipe's `vue-tsc -b` (the builds' logs).

### P2 — the journey cells (`web/tests/journey/loginDoorNext.e2e.ts`;
the seed is this spec's, proven on both trees)

The product's handler LIVE, in a browser, on the built product; the
whoami probe staged 401 (the journey server is auth=none); the read is
the PARSED address (the pathname and `searchParams.get('next')` — the
query's spelling is the writer's: the SPA route's and the full-page
door's differ, the pin's never).

1. **Single sign-on off.** WHEN the report view's chunk is held and the
   401 answers — THEN the landing is `/login` with `next` the deep link
   while the chunk is STILL held (the bounce never waited); the SPA's
   door renders under the address; the chunk released, nothing changes.
2. **Single sign-on on (staged configured).** The door's document
   request is answered blank (the staged world's own loop — configured
   against an auth=none server — never starts). THEN that request's
   address is `/login` with `next` the deep link.
3. **The door's own address.** WHEN the LOGIN view's chunk is held, the
   callback landing's world is staged as the error-copy journey stages
   it (the sessions probe refused, single sign-on configured, the door's
   document answered blank once the document has committed — the
   document IS a `/login` address here) and the 401 answers — THEN the
   chunk released, the no-account sentence renders UNDER the callback
   landing's address and nothing ever reached the door. On the defect
   the page is navigated to the door and the sentence never renders.

ON THE TIP: three red, three runs of three (`15-journey-TODAY-…`).
ON THE CURE: three green, three runs of three (`12-journey-CURED-…`).
The staged 401s are retired by name (the whoami probe's and, in cell 3,
the sessions probe's); nothing else may fail.

### P3 — the login-door cells without the mute (`error-copy-by-kind.e2e.ts`)

`stageTheLoginDoor` drops its capture-phase listener and its comment
tells the new truth. The four cells (`the login door's no-account
sentence`, four viewports) then run with the handler live: ON THE TIP 4
red of 4 (the bounce, then the staged world's loop — the call log reads
`navigated to "…/login"` twice); ON THE CURE 4 green of 4, three runs of
four. NO OTHER CURE is needed. THEIR ORDER-DEPENDENCE, named: nothing is
held, and the staged 401 (answered from the browser's interception)
must beat the login view's small chunk — it did on every run here, and
on a loaded box it may not, which would let them pass on the tip of that
run. They are the mute's KEEPERS (the handler stays live and the sentence
renders), not the race's pin: P2's third cell holds the chunk and is
certain.

## 5. The mutants (each reds its named pin; run on the cure, `05-mutants-summary.log`)

| # | the mutant | the pin it reds | how it reads (as run) |
|---|---|---|---|
| M1 | the current route read again (`route` for the resolved address): the standing defect restored | P1 legs 1–3; P2 all; P3 | the landing is the login route with no `next`; the door's own addresses pushed to the bare door |
| M2 | the login check dropped | P1 legs 2, 3; P1 leg 6's second half; P2 cell 3; P3 | the callback landing and the hatch are pushed to `/login?next=%2Flogin…`; on the login route a 401 pushes again (a login-to-login bounce) |
| M3 | the login check on the current route (`route.name`), the `next` from the address | P1 legs 2, 3; P2 cell 3; P3 | the start location's name is `undefined` inside the window: the door's own address is bounced |
| M4 | the handler awaits `router.isReady()` before the read (the refused shape) | P1 legs 1, 4, 5; P2 cells 1, 2 | the bounce has not landed while the chunk is in flight: the reader waits (as measured, `04-pin-refused-shape-A.log`) |
| M5 | `safeNext` bypassed (`next = where.fullPath`) | P1 leg 5 | `//evil.example/x` rides in `?next` |
| M6 | the `/` default rides (`next = safeNext(…)` with no root check) | P1 leg 4 | the door opens as `/login?next=/` |
| M7 | the address cached at mount (`const BOOT_ADDRESS = router.options.history.location` in setup) | P1 leg 6 | the in-app bounce carries the boot address, not where the reader navigated |

A mutant that survives its pin is a finding against the pin, not the
mutant: the code review runs the seven by mutation (A9). P2 and P3 red
under M1–M4 by the same reads (the journey was run under M1's world —
the tip — and the cure; M2–M4 were run on P1 alone: the review owes the
journey under M4 once, the one mutant whose wait the browser makes
visible).

## 6. Alternatives considered and refused

- **THE TEST-ONLY ORDERING** (stage the 401 after the first navigation
  settles): the batch's own ruling, kept verbatim in spirit — it changes
  what the cells exercise and never gives the product's handler the
  destination.
- **THE BOOTSTRAP WAITS** (`App.vue` awaits `router.isReady()` before the
  two probes): the identity chip and the projects listing would render
  after the route chunk on EVERY load for EVERY reader (a pixel-timing
  change for all, to fix a dead-credential ordering); it cures only the
  shell's own two requests (any later boot-time request reopens the
  race); the handler's blind read stays.
- **THE HANDLER AWAITS THE READINESS, BOUNDED** (`await router.isReady()`
  then read `route`; the brief's first example): it cures the loss once
  the first navigation settles — and (a) the reader waits for a chunk
  they will never see (seconds, cold, on a slow link; with single sign-on
  on the wait precedes a full-page replace that discards the chunk);
  (b) `isReady()` REJECTS when the first navigation is cancelled, aborted
  or errored (`markAsReady(error)`), so a chunk that fails to load falls
  back to `route.fullPath === '/'` — the bare door, the loss again —
  unless the handler catches and reads… the history's address, which is
  this change's read; (c) a chunk that never answers never resolves it:
  a timeout law would be a new magic number to pin; (d) N concurrent
  401s would each park an awaiting handler and push N times at readiness.
  Measured: every no-wait leg reds (`04-pin-refused-shape-A.log`).
- **`window.location` read raw** (`pathname + search + hash`): the same
  bytes as the router's history for `createWebHistory` with no base; the
  router's own history is base-stripped, router-owned, and the one a
  memory-history pin can prime.
- **A once-latch** (one bounce per page load): N 401s push N times today
  and after — the pushes share one target, the last wins, the guard's
  cached probe answers each; no defect is named. Not owed (§8).
- **A resolved-route `next` from the pending navigation**: vue-router
  exposes no `pendingLocation`; and a redirect record's or a resolver's
  target (the project home's default dashboard, the space redirect) is
  better resolved AFTER sign-in, under the new principal — the address
  is the more faithful `next`.

## 7. The in-app bounce, and the pending-pop case

Unchanged. After the first navigation settled, `history.location` is the
resolved route's `fullPath` (vue-router writes it at `finalizeNavigation`),
so `router.resolve` of it yields the route the reader is on: P1's sixth
leg. During a PENDING in-app push the history still holds the current
address (it changes at finalize): the bounce carries where the reader
IS — honest, ruled not a loss (they never reached the destination; the
page they were on is an honest place to return to). During a pending POP
(back/forward) the history holds the target from the popstate on, before
`navigate` runs: the bounce carries where the reader was GOING — equal or
better; not pinned, not a change.

## 8. The residual, named

- N concurrent 401s inside the window (both probes) push N times: the
  first push cancels the first navigation, the next cancel each other,
  the last finalizes; with single sign-on on, the guard's
  `location.replace` runs once per push that reaches it, one URL.
  Pre-existing; harmless; no latch is added and none is owed.
- A hard load whose chunk FAILS to import: today the reader is bounced
  bare at once; after, bounced with the address at once. Better, and not
  this change's subject.
- A server that answers 401 to a VALID session (a clock skew, a revoked
  claim), single sign-on on: after sign-in the deep link's own 401
  bounces again, through the door into a fresh flow that succeeds again —
  the same loop on the tip and after (the in-app bounce never was this
  change's), bounded the same way: the start, the callback and the claim
  each spend one of the per-IP bucket's ten a minute (`oidcLimiterAllow`
  on all three, no refund on the OIDC paths), so from a full bucket the
  loop meets a 429 JSON within four iterations while each round trip is
  faster than the refill; an issuer round trip slower than the refill
  (six seconds) would outrun the bucket — named, not owed (a broken
  server's loop, outside this zone).
- The consumers' drift (`LoginView.vue`'s `nextPath()` and `finish()`):
  queued (the proposal).

## 9. Risks and their bounds

- **`router.options.history.location`** is a public, documented field of
  the installed router; a vue-router upgrade keeps it (it is the
  history's own state). P1's real router reads it on every run.
- **`router.resolve` of a `//host` address** logs a dev-only warning ("A
  resolved location cannot start with multiple slashes") — console noise
  in development for a hostile address; production builds do not warn.
- **The specs that mock `vue-router`** (`identityChip.spec.ts` and its
  class hand `useRouter()` an object with `replace`, `push`, `resolve`
  and no `options`): none fires `tor:unauthorized` into the shell (the
  client is mocked whole; `grep -rn tor:unauthorized web/tests` at the
  tip finds the mute and one listener spec that mounts no shell). The
  implementer re-runs that grep after the edit.
- **The memory-history pin primes the history** with `replace(address)`
  before `createRouter`: what `install` reads. A web history reads the
  address bar; the journey cells are that proof.

## 10. The zone (files; A18's proof; the seeds)

| file | what |
|---|---|
| `web/src/App.vue` | `onUnauthorized` (the script block alone) |
| `web/tests/loginDoorNext.spec.ts` | NEW — P1 |
| `web/tests/journey/loginDoorNext.e2e.ts` | NEW — P2 |
| `web/tests/journey/error-copy-by-kind.e2e.ts` | `stageTheLoginDoor`: the mute removed, the comment rewritten |
| `openspec/changes/fix-login-door-next-lost/**` | this change |

`git diff --stat` under `web/src` names `App.vue` alone; its `<template>`
and `<style>` blocks are byte-identical. The A18 pair
(`22-a18-pair.log`): the login-door cells' four screenshots, today's
tree with the mute against the cured tree without it — byte-identical.

THE SEEDS (this spec's own, proven on both trees, under
`~/.tmp-ci/login-next-logs/`): `seed-loginDoorNext.spec.ts` (P1),
`seed-loginDoorNext.e2e.ts` (P2), `08-mute-removed.diff` (P3's edit and
comment), `02-scratch-cure-shape-B.diff` (§3), `mutants.sh` (M1–M7 on
the cure), `build-web-by-hand.sh` (the recipe's steps with the install
left out), `natural-rate*.mjs` (the rates). The mechanics are the
implementer's (A4); the seeds are offered as the shortest road.
