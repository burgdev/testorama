# Proposal: fix-page-view-on-cancelled-navigation

## Why

THE FINDING (measured on `main` at `cb1906d0`, in vitest 4.1.12 on jsdom,
vue-router 4.6.5, Node 24.13.0, on the real route table and the real
resolver): the SPA's page-view subscription ignores whether a navigation
completed. `bootstrap()` in `web/src/main.ts` registers
`router.afterEach(pageViewRoute)`; `pageViewRoute` in
`web/src/lib/analytics.ts` takes `to` alone, so vue-router's third argument
— the failure — is dropped on the floor, and every settled navigation
sends the provider a page view, including the ones the reader never
reached: a navigation a later one supersedes, one a guard refuses, and
one to the page already shown.

THE CONTRACT (`vue-router` 4.6.5, read in the installed package):
`afterEach` takes a `NavigationHookAfter`, `(to, from,
failure?: NavigationFailure | void)`. The router calls it for EVERY settled
navigation, the failed ones included: `pushWithRedirect` ends in
`triggerAfterEach(to, from, failure)`. A failure is one of three kinds
(`NavigationFailureType`): `aborted` (a guard refused it), `cancelled` (a
later navigation superseded it) and `duplicated` (the page already shown).
A redirect issued by a guard is not a failure that reaches `afterEach`:
the router recurses into the new target, and `afterEach` runs once, for the
route that landed.

THE SEQUENCE THAT SHOWS IT is the deep-link cure's own
(`fix-report-deeplink-selection-race`, PR #15): the flat report URL lands
on the resolver; the resolver's first `router.replace` is still awaiting
the report record's lazy chunk when a fragment navigation onto the same
flat URL (`#rid=…`) supersedes it — the first replace resolves as
`cancelled` — and the resolver's second redirect lands on the space-scoped
report URL with the fragment. MEASURED, the race cell's own mechanics
(`spaceRouting.spec.ts`'s `bootPending`: the memory history, the listing
answered with one grouped project, the chunk hold on the report record's
navigation), the subscription installed before the first landing as the
app installs it, `window.umami.track` recording (`17-measure-…jsonl`):

| | today | with the failure check |
|---|---|---|
| the chunk hold (the race cell's) | `project-space-redirect`, `project-space-redirect`, `testrun-report`, `testrun-report` | `project-space-redirect`, `project-space-redirect`, `testrun-report` |
| the listing hold (the code review's "two replaces to the same target") | the same four | the same three |

The report's page view is counted TWICE: one for the cancelled redirect's
target — a page the reader never saw — and one for the landing. The
subscription installed after the first landing (a unit test's usual order)
reads three against two: the report is still twice against once
(`11-measure.jsonl`). The phantom also arrives LATE: the cancelled
navigation's `afterEach` fires when its hold releases, after the
superseding navigation's own view, so in the provider's timeline it reads
as a return to a page the reader left.

THE SAME LAW on a minimal real router (six routes; each shape on a fresh
router; `sent` = the views, in order; `17-measure-…jsonl`):

| the shape | today | with the failure check |
|---|---|---|
| a plain navigation (`a`, then `b`) | `a`, `b` | `a`, `b` |
| `b` held in a guard, `c` supersedes it | `c`, `b` | `c` |
| `x` refused by a guard | `a`, `x` | `a` |
| `a` pushed while on `a` | `a`, `a` | `a` |
| `y` redirected by a guard to `z` | `a`, `z` | `a`, `z` |

THE SUBSCRIBERS, as read (every `afterEach` and `beforeEach` under
`web/src`): the page-view subscription in `bootstrap()` is the ONE with
the defect; `installLayers`'s own `afterEach` in
`web/src/composables/useLayerRouter.ts` already reads the failure
(`if (failure !== undefined) return` — a cancelled navigation closes no
layer and moves no stable position); the two `beforeEach` guards
(`installLoginDoorGuard` in `web/src/router/loginDoor.ts`, the deferred
action's in `web/src/composables/useDeferredAction.ts`) decide a
navigation and receive no failure to read; Sentry's vue-router
integration, the one third-party subscriber the app could carry, is
filtered out in `initErrors` and pinned so by `tests/errors.spec.ts`. No
test under `web/tests` subscribes an `afterEach` of its own.

On Dec 17 the owner's standing word, carried verbatim: "Do next what Opus
recommends .."

What Opus recommends, from its records: the first Dec 16 confirmation
(`_work/briefs/train-confirmation-1216-opus.md`, §4, risk 4) — "Phantom
page views and duplicate listing GETs on the cured sequence (review
§8.1/§8.2; `router.afterEach((to, f, failure) => !failure &&
pageViewRoute(to))`). Analytics skew only." — owned to "the A13 micro";
and the deep-link cure's code review
(`_work/briefs/code-review-fix-report-deeplink-selection-race.prereview-glm54.md`,
§8 item 1): "the cured sequence now counts `testrun-report` twice (one
phantom for the cancelled replace …). Pre-existing failure-blindness in
`src/lib/analytics.ts` / `src/main.ts`". The ledger carries it twice
(`openspec/FOLLOWUPS.md`, the Dec 16 beats: the review's queued list and
the micro's item 3). The later confirmations `-1216b` and `-1217c` were
searched: neither carries a page-view line.

THE STORED-DATA READING: no correction is owed. A page view never reaches
Testorama's storage. The shim's only egress is the injected provider's
own global (`window.umami.track` / `window.plausible`) — the operator's
external service. The SPA posts no telemetry to its own server
(`/api/v1/events` is the live SSE stream; `/api/v1/analytics/event` is
the TUI proxy's closed grammar, which the SPA never calls). The usage
rollups are pure functions of other things: the server-side job
`RecomputeUsageRollup` (`internal/ops`) sums blob bytes into
`usage_snapshots` (migration 00030) and `db.RollupProjectDay` counts
testruns into `analytics_daily` (migration 00034: per project, UTC day,
milestone and status); neither carries a page view. The over-count lives only in the
operator's provider, approximate by nature and not this product's to
rewrite: a one-off would edit a third party's data for a count no letter
of ours stores. The provider's history keeps its phantoms — bounded: at
most one per cured deep-link sequence and one per refused or duplicated
navigation since the analytics change shipped, on deployments that
configured a provider at all.

## What changes

- **THE SUBSCRIPTION READS THE FAILURE.** The page view is sent only for a
  navigation that completed: when `afterEach` hands the subscription a
  failure, nothing is sent (design §1). The check lives in the
  subscription, not in `pageViewRoute`: `pageViewRoute` stays "a route →
  its page view", its signature, its cells and its callers' shape
  unchanged.
- **THE SUBSCRIPTION BECOMES INSTALLABLE.** It moves out of `bootstrap()`
  into an exported installer in `web/src/lib/analytics.ts` that takes the
  router — the `initErrors(app, router, dsn)` pattern — and `bootstrap()`
  calls it (design §2). Not a taste: a mutant of the production file must
  red the pin (A9), and `main.ts` bootstraps the app at import, so a test
  cannot import it. The installer's slot in `bootstrap()` moves up, beside
  `installLayers(router)`, ahead of the awaited errors chunk (design §2,
  the queued observation).
- **THE LAW'S EDGE, NAMED:** a navigation to the page already shown
  (vue-router's `duplicated`) counts none too. It is the same rule read
  whole — the router reports it as a failure and writes no history entry —
  and the native providers' own auto-pageview, which hooks the history,
  would not count it either. Keeping it would take a special case for a
  navigation the router itself calls failed; a reader who re-opens the
  page they are on did not open a page.
- **THE DELTA:** `analytics` :: `Auto-pageview disabled, route names only
  (data-content ban)` MODIFIED — one law added after the data-content
  ban's last sentence, one scenario appended; every previous word kept in
  its order (the rooted assembler: 0 replaced, 0 lost).
- **THE PINS:** one unit pin on a real router for the deep-link sequence,
  beside the race cell in `web/tests/spaceRouting.spec.ts` (its
  `bootPending` fixture is the sequence's), and one for the five shapes on
  a minimal real router in `web/tests/analytics.spec.ts`; the existing
  analytics cells green and unchanged.

## What does NOT change

- **THE DATA-CONTENT BAN.** The page view still carries the ROUTE NAME,
  never the resolved path; `pageViewRoute` is untouched and its cells
  stand.
- **A COMPLETED NAVIGATION STILL COUNTS ONCE.** The plain navigation, and
  a navigation a guard redirects (once, for the route it landed on), read
  the same before and after (measured above). The resolver's own
  `router.replace` is a second navigation, not a guard's redirect: the
  flat landing and the fragment navigation onto it each completed and
  each count, before and after — whether a transient resolver record
  should count at all is a product question, not this change's (queued).
- **`installLayers`'s `afterEach`, the two `beforeEach` guards, the
  provider adapters, the injected tags, the server's CSP and injection
  point.**
- **NO PIXEL MOVES, NO INTERACTION MOVES.** The edit is the bootstrap's
  subscription logic alone: no template, no style, no render path. The
  diff under `web/src` is not empty, so A18's proof is owed as a
  pixel-identical pair of one surface (tasks 2.5).

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the deep-link sequence on the real route table and the real resolver (`bootPending`, the chunk hold, the subscription installed before the first landing): the page views sent, in order, are the flat landing's, the fragment navigation's and the report's — exactly ONE for `testrun-report`, the cancelled redirect's target never, its landing counted | `web/tests/spaceRouting.spec.ts`, a third cell in the reversed-redirect describe, beside the race's pin | a second `testrun-report` view (the cancelled target counted); the landing's view missing. A bare count of one would pass the inverted mutant — the cancelled target and the landing share the route name — so the pin reads WHICH navigation was counted (the ordered list, or a view recorded against the navigation that produced it) |
| P2 | the five shapes, each on a fresh real router: a plain navigation counts one per landing (`a`, `b`); a navigation a later one supersedes counts none, the later one its own (`c`); a navigation a guard refuses counts none (`a` alone); a navigation to the page already shown counts none (`a` alone); a navigation a guard redirects counts one, for the route it landed on (`a`, `z`) | `web/tests/analytics.spec.ts`, a new describe on a real router (a memory history, a six-route table), the shim loaded fresh per the file's idiom with `window.umami` recording, the installer taken from the same fresh module | any failed navigation's target counted; any completed navigation's view missing |
| P3 | the existing analytics cells green and unchanged; `tests/errors.spec.ts` green (the Sentry router integration still filtered) | `web/tests/analytics.spec.ts`, `web/tests/errors.spec.ts` | as before |

A mutant that survives its pin is a finding against the pin (A9). Each was
measured on the real router (`17-measure-…jsonl`, `18-measure-inverted.jsonl`,
`21-inverted-rerun{1,2}.jsonl`), applied to the subscription's shape:

| # | the mutant | reds |
|---|---|---|
| M1 | the failure check removed (every settled navigation handed to the shim — today's shape) | P1: `testrun-report` twice, the list four long; P2: the superseded, refused and duplicated navigations each count their target |
| M2 | the check inverted (only a FAILED navigation handed to the shim) | P1: the list is the cancelled redirect's `testrun-report` alone — the landing uncounted; P2: the plain navigation counts none, the superseded one counts `b` and not `c`, the refused one counts `x`, the duplicated one counts its target, the redirected one counts none |

## Queued (returned to the master, not absorbed)

- **THE FIRST VIEW OF A SESSION IS A RACE** (read, not measured):
  `bootstrap()` registers the page-view subscription after an `await` (the
  errors chunk, when a DSN is configured) and after the mount, while the
  router's initial navigation — started at `app.use(router)` — resolves
  its lazy route component in parallel; a route whose chunk lands first is
  never counted. The installer's slot this change recommends (design §2)
  closes it by placement, unpinned — the bootstrap cannot be imported — and
  whether the letter owes "the first view of a session counts" with a pin
  of its own is the master's call (A16: the same surface).
- **THE RESOLVER'S OWN VIEW** (measured): the flat URL's landing and the
  fragment navigation onto it count under the resolver record's name,
  `project-space-redirect` — a transient "Opening…" page — on both sides
  of this change. By the law they completed and count; whether a transient
  resolver record should count at all is a product question.
- **THE PROJECTS STORE's `load()` DEDUPE** and **A SHARED HOME FOR THE HOLD
  HELPER** — the code review's §8 items 2 and 3, unchanged.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/pageview-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-page-view-on-cancelled-navigation --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's `HANDOFF-spec.txt`.
