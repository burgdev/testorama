# Design: fix-error-copy-by-kind-everywhere

Two items, one law (the copy of a failure is true to its kind), one zone
map (§6). Every fact below was read in the clone at `main` `9c0f69d3`; the
reads are under `/home/tobias/.tmp-ci/error-copy-logs/`.

## 1. The facts, as the tree holds them

- **THE LANDED LAW** (`web/src/lib/errorText.ts`): `failureKind(err)` by
  the status — `network` (0), `auth` (401, 403), `server` (500 and up),
  `client` (any other 4xx), `unknown` (no status); `correlationIdOf(err)`
  reads the three writers' sentence (`internal error; quote correlation id
  <id> when reporting this`) and returns the id as sent;
  `loadFailureCopy(err, what)` composes `TorErrorState`'s props by kind:
  network and auth keep `REACHABILITY_HINT` ("Check the server is reachable
  and your API key is valid (Settings)."); server reads `<what>: server
  error (<status>)` with the id line and `QUOTE_ID_HINT` (or the server's
  own guidance, else `RETRY_AND_REPORT_HINT`); client keeps the server's
  message and guidance; unknown keeps the message and wears no hint (the
  row R7 amends: a guidance the thrown value carries stays).
  `TorErrorState` takes `message`, `guidance?`, `correlationId?`. The
  projects store keeps the thrown value (`error: null as unknown`) and its
  `errorCopy` getter derives the copy — the landed shape.
- **THE ELEVEN HOSTS, TWELVE STATES**, as they feed the state today and as
  a 500 with the shared sentence reads today:

| # | the host | today's source | under a 500 today |
|---|---|---|---|
| 1 | `views/TestRunsView.vue` | `error = err as Error` (the throw kept); the guidance by a type test; the stale note reads `.message` | the opaque sentence as the title, no id line, no hint |
| 2 | `views/CasesView.vue` | `error = errorText(err)` (flattened) | the same, no hint |
| 3 | `views/DefectsView.vue` | `error = errorText(err)` (flattened); a filter 400 goes inline | the same, no hint |
| 4 | `views/MilestonesView.vue` | a string: a 404 → "The milestones API is not mounted on this server yet"; else `errorLine(err, …)` (the message alone when it carries one); a literal developer-note guidance | the opaque sentence as the title, the dev note as the hint |
| 5 | `views/StorageView.vue` | 401/403 → the admin-plane pair; else `errorText(e)` plus a local fallback hint | the opaque sentence, the local "retry is safe" hint |
| 6 | `components/defects/CustomPatternsSection.vue` (the list) | `error = (err as Error).message` (RAW) | the opaque sentence, the inverted literal as the hint |
| 7 | the same file (the plugin switches) | `optinsError = err.message` inside the read's `.catch` (RAW) | the same |
| 8 | `components/defects/ResultDefectLinks.vue` | `error = (err as Error).message` (RAW) | the same |
| 9 | `components/detectors/DetectorsSection.vue` | `loadError = errorText(err)` (flattened) | the opaque sentence, no hint |
| 10 | `components/settings/DetectionPolicyForm.vue` | `loadError = c.message`, `loadGuidance = c.guidance` (RAW) | the opaque sentence, no hint |
| 11 | `components/milestones/UnassignedRunsLane.vue` | `errorLine(err)`, the "what" prefixed in the template; a literal developer-note guidance | as #4 |
| 12 | `components/MetricHistoryPanel.vue` | `error = err as Error` (the throw kept); NO guidance passed | the opaque sentence, no hint |

  Only `stores/projects.ts` imports `errorText`; none of the eleven reads
  a store's error (the dashboards store flattens its own boards' error,
  which `MetricHistoryPanel` never reads). The milestones routes are
  mounted (`internal/server/it_milestones_api_test.go` reads them), so
  host 4's 404 claim is stale.
- **THE STALE NOTE**: `RefreshStaleNote` (`subject`, `reason`) renders
  "Could not refresh {subject}: {reason}. Showing the last loaded data."
  above rows that a failed refresh kept; hosts 1 and 2 reach it when rows
  exist and `TorErrorState` when none does.
- **THE LOGIN DOOR**: `LoginView.vue`'s `SSO_REASONS` maps five slugs —
  `state`, `exchange`, `no-account`, `email-unverified`, `idp` — and
  `handleOIDCCallback`'s `fail` closure sends exactly those five (the state
  store's failure and the limiter's 429 answer JSON, no slug). The order:
  the required-claim gate → `no-account`; the binding (a bound disabled
  account → `no-account`); the unverified-or-absent email →
  `email-unverified`, BEFORE any lookup, auto-creation on or off; then the
  email lookup — NOT FOUND with auto-creation off, a duplicate, a disabled
  match, a creation refusal (a login that cannot be derived or is taken,
  the empty install) → `no-account`. `web/tests/auth.spec.ts` pins the
  `no-account` test on "No Testorama account matches".

## 2. The shape: the composable

`useErrorCopy(what)` (`web/src/composables/useErrorCopy.ts`) is the landed
store's shape at a component's own lifetime: a holder for the THROWN value
(null = nothing failed), the copy derived from it through
`loadFailureCopy(holder, what)` (null while nothing failed), a way to
record a failure and a way to clear it at a reload's start. The host's
template branches on the copy (`v-else-if="copy"`) and passes `message`,
`guidance` and `correlation-id` from it. Two calls share nothing.

WHY NOT A STORE PER SURFACE: the landed store existed already and its
getter IS this shape; eleven surfaces have no store, and a Pinia store per
component is global state for a local failure — two states in one
component (`CustomPatternsSection`'s list and its plugin switches) and
one host mounted on two pages (`ResultDefectLinks`: the case view and the
report tab) would share one failure, and a failure would outlive its
component; each store would need a reset on unmount. The composable is
the same derivation at the component's life.

WHY NOT A `failure` PROP ON `TorErrorState`: the primitive's props are the
COPY (`message`, `guidance`, `correlationId`) — the landed API and the
styleguide's contract; a second way in would make the primitive compose
copy (lib's law moving into `ui/`) and still leave the two stale-note
hosts composing outside it (the note needs the server's message while the
rows stay). The composition belongs in the host, once, through one helper.

THE WIDENING: the three raw-message hosts stop reading `.message` at the
catch — the thrown value (an `ApiError` carries its status) reaches the
helper, so a 500 grows its id line there too; the opt-in read's `.catch`
keeps the thrown value the same way and still answers `[]` for the list.

THE `what`: the landed pair's grammar, noun plus "unavailable" ("Projects
unavailable"), sentence case, named once per host: Test runs, Test cases,
Defects, Milestones, Storage analytics, Custom patterns, Plugin switches,
Defect links, Detectors, Detection policy, Unassigned runs, Metrics.

## 3. The copy per host, and the rulings behind it

The table is the landed design's (§3): network and auth keep the
reachability hint; server reads `<what>: server error (<status>)`, the id
line whole as sent, the quote hint (the server's own guidance without an
id, else the retry-and-report sentence); client keeps the server's message
and guidance; unknown keeps a guidance the thrown value carries, verbatim,
and wears no invented hint otherwise (R7). The rulings:

- **R1 THE DEVELOPER NOTES YIELD** (hosts 4, 11). "The milestones service
  methods are committed; when the HTTP routes are mounted … this page
  lights up without changes." and "… a failure here is a query-plane
  issue." name no next step a reader can take — a developer's note in the
  hint slot (DESIGN.md's copy law: errors say what happened AND what to do
  next). The kind's hint stands in their place under every kind.
- **R2 THE MILESTONES 404's CLAIM RETIRES** (host 4). "The milestones API
  is not mounted on this server yet" was true before the routes landed; a
  404 today is the server's own answer and reads as the client kind. The
  degradation the standing pin guards (only the list tab; the tabs and the
  Unassigned lane stay live) is unchanged; its sentence is re-pinned. The
  same claim stands in three homes OUTSIDE the eleven (`MilestoneCombobox`,
  `ReDerivePanel`, `PropertyTypeRegistry`, one of them pinned by
  `milestones.spec.ts`'s `rederive-error` cell): the master's ruling on
  round 1 queues them as one micro-change (proposal), so P4's grep reads
  the zone's files alone and never reds on them.
- **R3 THE STORAGE VIEW's ADMIN-PLANE PAIR STANDS** (host 5, 401 and 403).
  The auth kind's hint is "today's hint", and today on this surface the
  credential sentence is the admin-plane one — the product truth the
  generic hint cannot state (the reader's key IS valid; it is not an admin
  key). The view tests the kind first, as it tests the status today, and
  keeps its two sentences verbatim; every other kind follows the table,
  and the local "retry is safe" fallback yields to the table's hints.
- **R4 THE INVERTED PAIR RIGHTS ITSELF** (hosts 6, 7, 8). The literal
  guidance carried the operation and the title carried the server's
  message; the table puts the operation in the title's `what` and the
  kind's hint under it.
- **R5 THE STALE NOTE KEEPS THE SERVER's MESSAGE** (hosts 1, 2). The strip
  is ux-overhaul blocker #2's one-line contract (S-L §8.5), not this
  rung; it never wore the key hint, and under a 5xx its echo of the
  sentence is what carries the id to a reader whose rows stay on screen.
  The composable's holder feeds it (`errorText(failure).message`, the
  server's message alone — exactly what `.message` gave).
- **R6 THE TABLE's TWO STANDING RULINGS STAY THE TABLE's** (the master's
  ruling on round 1, item 2: the landed law stands for this change): a 503
  with its own guidance and no correlation id reads "server error (503)" in the title and keeps
  the guidance as the hint (host 10: the server's unwired resolver answers
  503 `detection_policy_unavailable` with the guidance "the triage service
  is constructed at service construction (cmd/testorama-srv); a reload or
  restart re-wires it", which stays the hint verbatim; the unit stub's
  fixture is the implementer's, A4); the auth kind keeps the reachability
  hint over the server's own guidance (host 9's 403: the scope's name stays
  in the title, "ask an admin" yields). Both are the landed table's rulings
  ("server error", once, for every 5xx; a 403 keeps today's hint), pinned
  there (P6); this change carries them to every host and queues the
  second's refinement for the owner.
- **R7 THE UNKNOWN KIND KEEPS A CARRIED GUIDANCE** (the master's ruling
  on the fix round). The `unknown` arm had returned the message alone, and
  `main`'s full unit suite found the regression: the defects registry's
  standing pin (a dead feed rejecting with `Object.assign(new Error('server
  unreachable'), { guidance: 'Check the server is running and reload.' })` —
  no status, its OWN guidance) read "Defects unavailable: server
  unreachable" with the guidance DROPPED, where before this change
  `errorText(err)` had shown it. THE RULING: the unknown kind keeps a
  guidance the thrown value carries, in its own words, and wears no hint
  otherwise — never an invented hint (the `client` kind already keeps its
  own). A thrown value that brings guidance is the code's own voice (a
  feed's, a parser's); "no status wears no hint" outlaws the invented
  literal (the reachability, quote and retry sentences), not the carried
  sentence. The arm is the fix round's one widened line of code (§6).

## 4. The login sentence

The server's five slugs are the map's five; the view CAN tell the
unverified email apart (its own slug, its own sentence, refused before any
lookup under either auto-creation setting), so NO NEW SLUG is owed and the
brief's "auto-create on: the unverified e-mail or the duplicate" resolves
as: the unverified email never lands `no-account`; under auto-creation on
`no-account` is the duplicate (and the rest below). THE CAUSES, BY SETTING
(`handleOIDCCallback`): under EITHER setting, the required-claim gate (a
new or a bound subject), a duplicate email, a disabled account (found by
its verified email or already bound) and an email lookup or a creation that
failed closed; with auto-creation off, a verified email no account carries; with
it on, a login that cannot be derived or is taken and the empty install.
The one sentence covers every `no-account` cause, auto-creation on or
off: "No Testorama account is available for your single sign-on identity.
Ask an admin." — the jit change's approved text verbatim; the master's
ruling on round 1 (item 3) keeps "Ask an admin." for the empty install too
(the person who set the instance up IS the reader's admin; one shape, no
sixth slug). The absent-email nuance under `email-unverified` is queued
with a tightened sentence for the follower (proposal), not absorbed (the
master's ruling on round 1, item 4).

## 5. The pins and their mutants

The tables are the proposal's (P1 to P11, M1 to M9). The readings:
- P1 mounts nothing: the composable under `ApiError` values, as
  `errorText.spec.ts`'s standing cells do.
- P2 is table-driven per host: one helper reads the alert under each of
  the four thrown values (the 500 with the sentence, the 0, the 401, the
  404) against the host's `what`; the host's standing spec file mounts it
  with its api module stubbed to reject, as seven of those files already do
  for their own error cells (`milestones.spec.ts` reaches the lane through
  the view's tab; `resultDefectLinksHost.spec.ts` and `metricsPanel.spec.ts`
  gain their first reject cell). The opt-in switches' leg answers the list
  with a plugin-origin row (the block renders only over plugin rows).
- P3 rides `refreshStates.spec.ts`'s B4 cells (a failed refresh over
  loaded rows). P5 to P7 re-pin the three standing cells that read the old
  copy (P7 against the server's own `detection_policy_unavailable`
  answer: its slug and its guidance, never the stub's). P4 is a grep over
  the zone's files, logged (the claim's three out-of-zone homes are
  queued, R2). P9 extends the landed cell (§7).
- P10 and P11 mount `LoginView` as `auth.spec.ts` does (`mockPlane`).
- P12 (the fix round, R7) is table-driven in `errorText.spec.ts`, the file
  that pins `loadFailureCopy`: a thrown value with no status and its own
  guidance reads the message with the guidance verbatim and no reachability
  hint; one with none reads the message alone, `guidance` undefined. The
  standing pin in `defectsWorkflows.spec.ts` (the four feeds failing) is
  its host's cell. M-A (the arm drops the carried guidance again) reds the
  standing pin and P12's first cell; M-B (the arm wears an invented hint
  when none is carried) reds P12's second cell.
- Every mutant is applied alone, its red lines recorded in the handoff.

## 6. The zone

ITEM 1: `web/src/composables/useErrorCopy.ts` (new); the eleven hosts
(`web/src/views/TestRunsView.vue`, `CasesView.vue`, `DefectsView.vue`,
`MilestonesView.vue`, `StorageView.vue`; `web/src/components/defects/CustomPatternsSection.vue`,
`ResultDefectLinks.vue`; `web/src/components/detectors/DetectorsSection.vue`;
`web/src/components/settings/DetectionPolicyForm.vue`;
`web/src/components/milestones/UnassignedRunsLane.vue`;
`web/src/components/MetricHistoryPanel.vue`); `web/styleguide/TorErrorState.md`
(the contract paragraph: every host derives it; no deferral sentence);
`web/tests/useErrorCopy.spec.ts` (new); the ten standing spec files P2
names; `web/tests/journey/error-copy-by-kind.e2e.ts`.

ITEM 2: `web/src/views/LoginView.vue` (the one string); `web/tests/auth.spec.ts`.

WIDENED BY THE MASTER FOR THE FIX ROUND (R7): `loadFailureCopy`'s
`unknown`/`default` arm in `web/src/lib/errorText.ts` — nothing else in
that file — and `web/tests/errorText.spec.ts` (P12, beside its standing
cells, unedited).

OUT OF THE ZONE, named: the rest of `web/src/lib/errorText.ts` and
`web/src/components/ui/TorErrorState.vue` (the floor; unedited);
`web/tests/ui/torErrorState.spec.ts`;
`web/src/views/styleguide/sections/TorErrorState.vue` (the id state is
shown already); `web/src/stores/projects.ts`, `DashboardView.vue`,
`SpaceView.vue` (landed); `web/src/components/RefreshStaleNote.vue`;
`TorResourceState.vue`; `web/src/api/client.ts`;
`internal/server/routes_oidc.go` (no slug, no sentence);
`web/src/components/milestones/MilestoneCombobox.vue` and `ReDerivePanel.vue`,
`web/src/components/settings/PropertyTypeRegistry.vue` (the mounting
claim's three other homes: queued as one micro-change, never this
change's).

## 7. The evidence pairs (A18)

No rig exists (`openspec/changes/` carries no `add-ui-evidence-rig`); the
manifest is the lane's own, under the logs dir — the landed change's
recipe (`capture-evidence.cjs`: both builds served, the 500 staged, the
theme by `localStorage.testorama.theme`, reduced motion, axe scoped to
the alert). The journey cell is extended to ONE CELL PER VIEW FAMILY
(the landed two routes — the projects list, already landed — stay as
they are); a family's cell reads every state the family hosts:

| family | the page (project `demo`) | the states read, by `what` | the request staged to the 500 |
|---|---|---|---|
| F1 Test runs | `/projects/demo/testruns` | Test runs unavailable | `GET …/testruns` |
| F2 Test cases | `/projects/demo/testcases` | Test cases unavailable | `GET …/testcases` |
| F3 Defects | `/projects/demo/defects` | (a) Defects unavailable; (b) Custom patterns unavailable, the disclosure opened; (c) Plugin switches unavailable, the list answered with one plugin-origin row | (a) `GET …/triage/queue`; (b) `GET …/custom-patterns`; (c) `GET …/custom-patterns/plugin-opt-ins` |
| F4 Milestones | `/projects/demo/milestones` | (a) Milestones unavailable; (b) Unassigned runs unavailable, the Unassigned tab | (a) `GET …/milestones`; (b) `GET …/testruns` with `filter=milestone=isnull=true` |
| F5 Storage | `/storage` | Storage analytics unavailable | `GET /api/v1/admin/usage` |
| F6 Settings | `/settings?scope=project&project=demo&section=detection-policy`, then `…&section=detectors` | (a) Detection policy unavailable; (b) Detectors unavailable | (a) `GET …/detection-policy`; (b) `GET …/detectors` |
| F7 The report's Defects tab | `/projects/demo/testruns/{id}/report`, a failed test's Defects tab | Defect links unavailable | `GET …/results/{resultId}/defects` |
| F8 The metric history panel | `/projects/demo/testcases/{id}/metrics` | Metrics unavailable | `GET …/metrics` |

Each cell runs at 390 and 1440, light and dark (the landed `CELLS`):
thirty-two new tests, forty-eight state reads and shots (the legs of a
family share a viewport cell; each leg retires its staged entries after
the read, the landed pattern). THE PAIR IS THE CAPTURE SCRIPT's ON BOTH
BUILDS (ONE recipe — the landed `capture-evidence.cjs`, assertion-free:
the same forty-eight cells and the login door's four on `main` `9c0f69d3`
and on this change's build); the journey's own shots are the pin's
by-product, not the review's evidence. THE LOGIN DOOR: `/login?local=1&sso=err&reason=no-account` with the three
auth probes staged by `page.route` (`/api/v1/me` → 401,
`/api/v1/auth/sessions` → 401, `/api/v1/auth/oidc/status` → configured
with an issuer — `auth.spec.ts`'s `mockPlane` in a browser; the journey
server is auth=none), at 390 and 1440, light and dark: four cells, one
pair (both auto-creation settings land the one sentence, so one state),
with the `email-unverified` sentence captured beside it as the unchanged
control. THE MANIFEST (`evidence-manifest.md`): every pair by file, each
with its axe read of the alert, the id line's computed sizes and the copy
as rendered before and after. Both builds' servers are the lane's to stop
(the exe-checked stop).
