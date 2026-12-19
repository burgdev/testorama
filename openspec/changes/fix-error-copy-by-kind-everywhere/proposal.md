# Proposal: fix-error-copy-by-kind-everywhere

## Why

THE USER'S REPORT on `v0.1.0-alpha.3`, item 7, verbatim — the words the
landed change `fix-alpha3-key-and-error-contract` answered on TWO states
and queued on the rest:

> **7. The UI error message is wrong for server errors**
> On a 500 the UI says "Check the server is reachable and your API key is
> valid (Settings)". That is only right for network errors and 401/403. For
> 5xx, show "server error" with the correlation id and no hint about the
> API key.

The landed change (PR #38,
`openspec/changes/archive/2026-12-19-fix-alpha3-key-and-error-contract/`)
moved the two projects-list states (`DashboardView`, `SpaceView`) and wrote
the debt into the shell spec: "every other list-level failure keeps the copy
it shows today and owes the kind in its own change". Its round-1 review
counted the other hosts — eleven files, twelve states — and the alpha.3
release note postponed the kind on them in so many words. Read on `main` at
`9c0f69d3` (design §1): under a 500 today every one of the twelve echoes
the opaque sentence ("internal error; quote correlation id 4895250ed57b
when reporting this") as the title with no id line; six show no hint at
all; two show a developer's note as the hint; three carry the operation in
the guidance slot and the server's message in the title; one claims the
server's routes are not mounted on any 404. None wears the API key hint —
the wrong the user named is the missing kind, the missing id line and the
missing next step, everywhere but the two.

And the single sign-on change's one deferred pixel (PR #40,
`add-oidc-jit-provisioning`, its tasks 5.1, the master's ruling on round
2): `LoginView.vue`'s `'no-account'` sentence — "No Testorama account
matches your single sign-on email. Ask an admin to create one." — is false
once an instance creates accounts itself, and misleading for a gated,
disabled or duplicate identity. The text as approved, for the follower: "No
Testorama account is available for your single sign-on identity. Ask an
admin." This change is that follower.

Two items on one law — the copy of a failure is true to its kind — batched
(A16). The facts were read in the clone `/home/tobias/.tmp-ci/error-copy-spec`
at `9c0f69d3`; the lane's logs are under `/home/tobias/.tmp-ci/error-copy-logs/`.

## What changes

### Item 1 — the eleven other error states read their failure by kind

- **ONE SHAPE, THE LANDED PATTERN'S**: `useErrorCopy(what)` — a composable
  (`web/src/composables/useErrorCopy.ts`) that IS the projects store's shape
  at a component's own lifetime: the host keeps the THROWN value of its
  failed load in the composable's holder and derives the copy from it
  (`loadFailureCopy(failure, what)`, the landed kind table), never a
  message flattened at the catch. The three raw-message hosts
  (`CustomPatternsSection`'s two states, `ResultDefectLinks`,
  `DetectionPolicyForm`) widen from a string to the thrown value, so the
  status reaches the helper; the three flattened hosts (`CasesView`,
  `DefectsView`, `DetectorsSection`) and the two string hosts
  (`MilestonesView`, `UnassignedRunsLane`) stop flattening; the two that
  already keep the throw (`TestRunsView`, `MetricHistoryPanel`) gain the
  `what` and the table (design §2).
- **THE COPY PER KIND IS THE LANDED PAIR'S**, from the ONE source
  (`errorText.ts`: its P5 to P8 are this change's floor; the fix round
  widened its `unknown` arm alone — R7): a
  network failure and a 401/403 keep the reachability hint; a 5xx reads
  "server error (<status>)" in the title, shows the correlation id whole as
  sent between the title and the hint, and never names the API key; a 4xx
  keeps its own message and guidance; no status keeps its message and a
  guidance the thrown value carries, verbatim, and wears no invented hint
  otherwise (design R7, the master's ruling on the fix round: "no status
  wears no hint" outlaws the invented literal, not the carried sentence).
  Each host names its operation once, as the `what`: "Test runs
  unavailable", "Test cases unavailable", "Defects unavailable",
  "Milestones unavailable", "Storage analytics unavailable", "Custom
  patterns unavailable", "Plugin switches unavailable", "Defect links
  unavailable", "Detectors unavailable", "Detection policy unavailable",
  "Unassigned runs unavailable", "Metrics unavailable" (design §3).
- **WHAT YIELDS TO THE TABLE**: two developer notes worn as the hint (the
  milestones list's "The milestones service methods are committed; when the
  HTTP routes are mounted (the server lane's follow-up) this page lights up
  without changes." and the unassigned lane's "The runs list API serves this
  view (milestone=isnull=true); a failure here is a query-plane issue."),
  which named no next step a reader can take; the milestones list's 404
  title "The milestones API is not mounted on this server yet" (the routes
  ARE mounted — `it_milestones_api_test.go` reads them — so a 404 is the
  server's own answer and reads as the client kind; the claim's three other
  homes, outside the eleven, are queued below); the storage view's
  local fallback hint ("the usage read touches the ledger and the snapshots
  table only; retry is safe"); and the three sections' inverted pair (the
  operation in the guidance slot: "The pattern list could not be loaded.",
  "The plugin switches could not be loaded.", "The defect links for this
  failure could not be loaded.").
- **WHAT STANDS**: the storage view's admin-plane pair on a 401 and a 403
  ("Storage analytics are on the admin plane" / "use an admin key, or ask
  for a key with the usage:read grant") — the surface's own credential
  sentence, truer than the reachability hint (the reader's key IS valid; it
  is not an admin key); every other kind on that page follows the table.
- **THE STALE NOTE IS NOT THIS RUNG**: the two hosts whose failed refresh
  keeps rows on screen (`CasesView`, `TestRunsView`) keep feeding
  `RefreshStaleNote` the server's message alone, as today (ux-overhaul
  blocker #2's one-line strip, S-L §8.5; it never wore the key hint, and
  under a 5xx its echo of the sentence is what carries the id to a reader
  whose rows stay).
- **THE TABLE'S TWO STANDING RULINGS STAY THE TABLE'S** (the master's
  ruling on round 1, item 2: the landed law stands for this change): a 503
  with its own guidance and no correlation id keeps the guidance as the hint and reads "server
  error (503)" in the title ("server error", once, for every 5xx); the auth
  kind keeps the reachability hint over the server's own guidance (the
  landed P6) — a scope-denied 403's "ask an admin" yields at every host
  but the storage view's standing pair. Both are re-pinned where a host's
  standing spec read the old copy; the second's refinement is queued below.

### Item 2 — the login door's `no-account` sentence

- **THE REPLACEMENT**, the jit change's approved text verbatim:
  `SSO_REASONS['no-account']` = "No Testorama account is available for your
  single sign-on identity. Ask an admin."
- **THE CASES UNDER THE ONE SLUG** (`handleOIDCCallback`'s `fail`), by
  setting: under EITHER auto-creation setting `no-account` covers a
  sign-in refused by the required-claim gate (a new or a bound subject),
  a duplicate email, a disabled account (found by its verified email or
  already bound) and an email lookup or a creation that failed closed; with
  auto-creation OFF, a verified email no account carries; with it ON, a
  login that cannot be derived or is taken and the empty install. The
  sentence is true under every one: no account is available to this
  identity, and an administrator is the next step in each — for the empty
  install too, where the person who set the instance up IS the reader's
  admin (the master's ruling on round 1, item 3: one sentence for every
  cause, no sixth slug; the no-oracle law keeps one shape).
- **THE UNVERIFIED EMAIL IS ITS OWN SLUG** (`email-unverified`, refused
  before any lookup, auto-creation on or off) with its own sentence already
  in the map — the view CAN tell it apart; NO NEW SLUG is owed. The
  server's `fail` slugs are five — `state`, `exchange`, `idp`,
  `email-unverified`, `no-account` — and the map holds exactly the five
  (design §4).

## What does NOT change

- **THE HELPER AND THE PRIMITIVE, BUT FOR THE FIX ROUND's ONE ARM**:
  `errorText.ts` (`failureKind`, `correlationIdOf`, `loadFailureCopy`, the
  three hint constants) and `TorErrorState.vue` are untouched but for
  `loadFailureCopy`'s `unknown` arm (design R7, widened by the master on the
  fix round); `errorText.spec.ts`'s standing cells (P5 to P7 of the landed
  change) and `torErrorState.spec.ts` (P8) are this change's floor and stay
  green unedited — `errorText.spec.ts` gains the fix round's P12 beside them.
- **THE TWO LANDED STATES** (`DashboardView`, `SpaceView`,
  `stores/projects.ts`): the store's getter IS the shape; it is not
  rewritten onto the composable (no pixel moves, no need).
- **THE OTHER ERROR SURFACES**: `TorResourceState` (it never wore the
  hint), the toast lines (`failText`), the inline one-liners (`errorLine`:
  the detection policy's candidates line, the milestones' re-derive line),
  the registry's filter-parse 400 (inline in the filter bar, the filter's
  own verdict), the opt-in flip errors, `RefreshStaleNote`'s contract.
- **THE SERVER**: no writer, no slug, no envelope (the correlation id as a
  wire field stays the queued contract).

## The acceptance (A4: behaviour, never mechanics)

### Item 1

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the shape: `useErrorCopy(what)` — no failure, no copy; a recorded 500 (the shared sentence) derives `{ message: "<what>: server error (500)", guidance: "Quote the correlation id when reporting this.", correlationId: "4895250ed57b" }`; a network failure and a 401 derive the reachability hint; a 404 derives the server's message and guidance; cleared, no copy again; two instances share nothing | vitest: a new `web/tests/useErrorCopy.spec.ts` | the value flattened to a message before the helper (the id lost); the `what` dropped or swapped; the instances sharing one holder |
| P2 | PER HOST, the twelve states (each in the host's standing spec file: `refreshStates.spec.ts` for TestRunsView and CasesView, `defectsListUx.spec.ts`, `milestones.spec.ts` for the view and the lane, `storageView.spec.ts`, `defectsCustomPatterns.spec.ts` and `pluginRuleOptIn.spec.ts`, `resultDefectLinksHost.spec.ts`, `jsDetectorsSection.spec.ts`, `detectionPolicyForm.spec.ts`, `metricsPanel.spec.ts`): under a 500 with the shared sentence the alert reads `<what>: server error (500)`, shows `4895250ed57b` whole in the id line with the same `title`, the hint "Quote the correlation id when reporting this.", no "API key", and the opaque sentence nowhere; under a network failure (status 0, "Testorama is unreachable") `<what>: Testorama is unreachable` with the reachability hint; under a 401 `<what>: <the server's message>` with the reachability hint (the storage view's 401 and 403 excepted: P6); under a 404 `<what>: <the server's message>` with the server's own guidance and no reachability hint | the ten spec files | the kind test inverted at any host (the 500 reads the client kind: the opaque sentence as the title, no id line); the hint restored on a 5xx at any host; a host still flattening its message (the 500's id line missing); a literal hint left in a host (the storage view's standing pair excepted) |
| P3 | the stale note's reason (TestRunsView and CasesView with rows loaded): a 500 keeps the note reading "Could not refresh <subject>: internal error; quote correlation id 4895250ed57b when reporting this." | `refreshStates.spec.ts` | the note fed the copy's title ("Test runs unavailable: server error (500)" inside the note) |
| P4 | the retirements, by grep over the change's own files (the eleven hosts and `LoginView.vue`): zero hits for "lights up without changes", "query-plane issue", "not mounted on this server yet" (`MilestonesView.vue` alone — the claim's three other homes are queued, never this change's), "retry is safe", and the three FULL sentences "The pattern list could not be loaded.", "The plugin switches could not be loaded.", "The defect links for this failure could not be loaded."; and "Ask an admin to create one" in no file under `web/src`; "API key is valid" under `web/src` in `lib/errorText.ts` alone | the lane's log | any of the literals left in the zone's files |
| P5 | MilestonesView's 404: "Milestones unavailable: <the server's message>" with the server's guidance, and the degradation as today (only the list tab; the tabs and the Unassigned lane stay live) | `milestones.spec.ts` (its "not mounted" pin re-pinned) | the claim back; the whole body degrading |
| P6 | StorageView: a 403 and a 401 keep "Storage analytics are on the admin plane" and "use an admin key, or ask for a key with the usage:read grant" verbatim; a 500 reads "Storage analytics unavailable: server error (500)" with the id line and the quote hint, and no "retry is safe" | `storageView.spec.ts` | the generic hint replacing the admin-plane pair; the local fallback left; the 500 wearing either |
| P7 | a 503 with its own guidance (the server's unwired resolver: `detection_policy_unavailable`, its guidance "the triage service is constructed at service construction (cmd/testorama-srv); a reload or restart re-wires it"): the title "Detection policy unavailable: server error (503)", the hint the server's guidance verbatim (the unit stub's own fixture may name its 503 as it pleases: A4) | `detectionPolicyForm.spec.ts` (re-pinned) | the server's message kept in the title; the guidance dropped |
| P8 | the floor: `errorText.spec.ts`, `torErrorState.spec.ts` (unedited), `designSystemLaw.spec.ts`, `glyphLaw.spec.ts` and `bash scripts/token-lint.sh` green | the landing's web gates | any red |
| P9 | the journey cell `error-copy-by-kind.e2e.ts` extended to one cell per view family (eight families, twelve state reads; design §7): the 500 staged on the family's own request, the state read by the same law as the landed cell under the family's `what`, at 390 and 1440, light and dark; the screenshots are the pin's by-product, not the review's evidence (design §7) | Playwright: `web/tests/journey/` | as P2, in a real browser, on any family |
| P12 | the fix round (R7): `loadFailureCopy` on a thrown value with no status — its own guidance: `<what>: <message>` with the guidance verbatim and no reachability hint; none: the message alone, `guidance` undefined | vitest: `web/tests/errorText.spec.ts` (table-driven, beside the standing cells); its host's cell is the standing pin in `defectsWorkflows.spec.ts` | the carried guidance dropped; an invented hint worn |

| # | the mutant | reds |
|---|---|---|
| M1 | the kind test inverted (`failureKind`'s `>= 500` read as `< 500`) | P2's every 500 leg, P9's every family |
| M2 | the hint restored on 5xx (the server kind answering the reachability hint) | P2, P6, P9 |
| M3 | a host flattening again (`fail(errorText(err))`, or `fail((err as Error).message)` at a raw-message host) | that host's P2 500 leg (the id line lost) and P9's family |
| M4 | the composable sharing one holder between instances (a module-level ref) | P1's independence leg |
| M5 | the stale note fed `copy.message` | P3 |
| M6 | the storage view routed through the table on a 401/403 | P6 |
| M7 | a retired literal put back in any of the zone's files | P4 |
| M-A | the `unknown` arm drops a carried guidance again (the regression `main`'s full unit suite found on the fix round) | the standing pin in `defectsWorkflows.spec.ts` and P12's carried cell |
| M-B | the `unknown` arm wears an invented hint when none is carried | P12's no-guidance cell |

### Item 2

| # | the pin | where | reds when |
|---|---|---|---|
| P10 | the login door: `/login?sso=err&reason=no-account` renders "No Testorama account is available for your single sign-on identity. Ask an admin." and no "Ask an admin to create one"; the other four slugs' sentences (`state`, `exchange`, `email-unverified`, `idp`) and the unknown-slug fallback unchanged, each pinned | `web/tests/auth.spec.ts` (re-pinned; the four neighbours gain a leg each) | the old text back; a neighbour's sentence moved |
| P11 | the map holds the server's five slugs and no other: `SSO_REASONS`'s keys are exactly `state`, `exchange`, `no-account`, `email-unverified`, `idp` | the same spec (a leg over the keys: they are read from the SFC's own literal — a `<script setup>` const exports nothing, and a render-only leg cannot red a sixth key) | a sixth key (a slug the server never sends) or one dropped |

| # | the mutant | reds |
|---|---|---|
| M8 | the login sentence's old text back | P10 |
| M9 | the `email-unverified` sentence swapped for the `no-account` one (the cases conflated) | P10's neighbour leg |

## Queued (returned to the master, not absorbed)

- **THE MOUNTING CLAIM's THREE OTHER HOMES** (the master's ruling on round
  1, item 1: out of this zone): `components/milestones/MilestoneCombobox.vue`
  and `ReDerivePanel.vue` ("The milestones API is not mounted on this server
  yet (route gap flagged for the server lane).") and
  `components/settings/PropertyTypeRegistry.vue` ("The property-keys API is
  not mounted on this server yet …") — the same stale sentence R2 retires
  (the routes are mounted), inline one-liners outside the eleven, one pinned
  (`milestones.spec.ts`'s `rederive-error` cell); one micro-change (A13).
- **THE STALE NOTE'S REASON BY KIND**: the strip keeps the server's
  message as today; a kind-aware reason (the status and the id, never the
  opaque sentence verbatim) is the note's own contract and its own change.
- **THE AUTH KIND AND A SERVER GUIDANCE**: a 403 that sends its own
  guidance ("ask an admin") loses it to the reachability hint, as the
  landed table rules and the master's ruling on round 1 keeps it for this
  change; whether the server's sentence should win when present
  (`c.guidance ?? REACHABILITY_HINT`, one line, every host at once) is one
  table's change.
- **THE ABSENT EMAIL CLAIM under `email-unverified`** (the master's ruling
  on round 1, item 4: the wording tightened for the follower): the
  sentence says "The issuer reports your email as unverified"; an ABSENT
  claim is not a report (`handleOIDCCallback` refuses `ident.Email == ""`
  under the same slug), and its cure is usually the operator's (the
  `email` scope, the `oidc_allow_missing_email_verified` opt-in). A truer
  sentence, for the owner: "The issuer does not report your email as
  verified. Verify it there, then sign in again; if it already is, ask an
  admin to check this Testorama's single sign-on email settings."
- **THE CORRELATION ID AS A WIRE FIELD** (the landed change's queued item,
  unchanged).
- **THE OTHER INLINE ONE-LINERS BY KIND** (the opt-in flip errors, the
  candidates line, the re-derive line): they never wore the hint and owe
  nothing today.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/error-copy-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-error-copy-by-kind-everywhere --strict`;
`bash scripts/check-vocabulary.sh` (and the same grep over the change's own
untracked files); `./devtool typos`; the design 400 lines or fewer; the
design system laws respected (no new prop, no raw value, no new icon: no
law's corpus moves). THE WHOLE WEB UNIT SUITE, ONCE, at the fix round's end
(`scripts/compile-slot.sh ./devtool web test`: 5,517 tests; the lane and the
reviewers had run only the focused 385, and that is how the regression
slipped past them). The UI review is owed (A18): the pair is the capture
script's on both builds (design §7) — fifty-two cells on a build of `main`
`9c0f69d3` and the same fifty-two on this change's build, assertion-free,
with their axe reads in the lane's manifest; the journey cell's own shots
are the pin's by-product.
