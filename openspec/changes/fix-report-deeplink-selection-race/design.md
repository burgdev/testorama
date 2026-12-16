# Design: fix-report-deeplink-selection-race

## 1. The law

**A `#<result-hash>` that reaches the report's page by a same-document
navigation right after the page's first load selects exactly as a typed URL
does.** The selection applies once the report is the mounted view and its
loaded set has answered — the boot watcher's `resolveRid`, the local hit
through `watch(results)`, else the one-row fetch — and a later hash change
reapplies it through the `route.hash` watcher. Nothing between the page's
first load and the report's mount may swallow the hash: the flat URL's
resolver carries it onto the space-scoped report, however many navigations
land on the flat URL while the resolver is still the matched view.

The report view (`TestRunReportView.vue`: `parsedHash`, the `route.hash`
watcher → `onHashChange` → `resolveRid`, the boot watcher, `watch(results)`)
already keeps the second and third sentences: driven on the space-scoped URL
it selected 20 of 20 under Chromium 160, its 4 same-document runs included
(`10-repro-scoped-new.log`). The defect is the first and fourth sentences:
on the flat URL the report never mounted.

## 2. The defect, in one paragraph

`ProjectSpaceRedirect.vue`'s `onMounted` issues ONE `router.replace` onto
the space-scoped record, reading `route.hash` at that moment — typically
`''`, the page having loaded without a fragment. vue-router makes every
later navigation supersede an in-flight one (`pendingLocation`): a
same-document fragment navigation that lands while that replace is still
resolving (it awaits the entering record's lazy component — the report
view's JS and CSS chunks, cold; roughly 100 ms here) targets the SAME
resolver record,
becomes the pending navigation, finalizes, and cancels the replace. The
resolver has spent its one `onMounted`; it stays mounted on "Opening…" with
the hash in the URL and the route, and the report view never mounts. The
shell is `App.vue`'s own (outside `<router-view>`), so the page LOOKS ready
while the window is open.

## 3. The cure — one edit, in the resolver

The reversed redirect answers every navigation that lands on the flat URL
while an earlier redirect from it is still resolving.
`ProjectSpaceRedirect.vue` replaces its
`onMounted` with a `watch` on `route.fullPath` (`immediate: true` — the
mount's run is the first fire), whose body is the former `onMounted` body
with two guards:

- THE RECORD GUARD, first and after the await: `route.name` must still be
  the resolver's own record (`project-space-redirect`). The guard the
  sequences exercise is the one AFTER the await: a fire still awaiting the
  projects listing when a navigation away lands resumes after
  `<router-view>` has unmounted the resolver and would answer a route that
  is not its own (the bare branch — the dashboard; a stale capture — the
  old project's space URL). The guard before the await is belt-and-braces:
  under the watcher's default pre flush a navigation to another record
  never reaches it (RouterView's own update, the lower job id, unmounts the
  resolver first and the stopped watcher does not fire); it is kept because
  it costs nothing and would matter under a `sync` flush or a
  transition-wrapped view.
- READ AT FIRE TIME: `route.params`, `route.query` and `route.hash` are read
  inside the body, after the await, never captured at setup — a re-fire
  carries the hash and query of the route that caused it.

Why this shape and not a retry: the cancel resolves as a NavigationFailure
(the pattern `useOverlayRoute`'s seed retries), but a retry of the SAME
target would carry the mount's `''` hash and lose the selection again; the
navigation that cancelled the replace IS a route change, so the watcher
answers it with the CURRENT route. Two overlapping fires are safe by
vue-router's own law (the later navigation supersedes the earlier; the
later carries the newer route). "Once" is kept by unmounting: when a
replace lands, the route leaves the record, `<router-view>` unmounts the
resolver and the stopped watcher never fires for the leaving route (under
the default pre flush; a `sync` flush would fire, and the guard would
refuse).

The bare shape (`/projects` with no project segment → the overview record)
keeps its branch inside the same body.

## 4. What a test pins (A4: behaviour, never mechanics)

### P1 — the unit pin (`web/tests/spaceRouting.spec.ts`, the "the reversed
redirect" describe, on the real route table with a memory history)

- **WHEN** the resolver is mounted at a flat report URL and its first
  redirect is held pending (an async guard that awaits a deferred promise),
  a navigation onto the same flat URL with `#<rid>` lands, and the hold
  is released
- **THEN** the router sits on the space-scoped report record
  (`testrun-report`) with that hash in `currentRoute`, and the resolver is
  no longer the matched component
- **AND WHEN** a navigation AWAY from the flat URL (another record) lands
  while a fire is still awaiting the projects listing (the listing held by
  the probe), and the listing then answers
- **THEN** that record is the route and no replace was issued for it (the
  record guard after the await; a navigation away once the fire's await is
  complete needs no guard — the resolver unmounts and its watcher never
  fires)

### P2 — the journey pin (the cells that carry the shape, unchanged)

`attach-picker-popover-390` (both themes) and `report-attachments-sheet`
pin 4: the flat report URL loads, the shell shows, a same-document fragment
deep link lands right after, and the result is selected — the Defects tab
(the sheet's row and preview, for pin 4) visible — within the cell's 15 s.

- **ON THE TIP** (`main` at `7415864c`): the pin reds on EVERY run of its
  proof set — the implementer's mechanics make the window deterministic
  (holding the report view's chunk request until the fragment navigation
  has landed is one way; a timing lottery is not a proof)
- **ON THE CURE**: N of N under the new browser (Chromium 160), N ≥ 20
  across the proof set: the two batteries' own runs of the cells and the
  cells alone five times each — 0 unselected, 0 "Opening…" left standing
- The reproducer of the proposal (`repro.mjs`, the logs dir) stays the
  lane's A/B: on the tip the split, not the counts (every same-document
  run unselected, every unselected run same-document); on the cure 0 of 20
  under each harness, the space-scoped control 20 of 20.

### P3 — the view's own law, pinned as it stands

No new pin. The view is byte-identical; its hash selection is pinned by
the standing unit specs (`reportDetailSheet.spec.ts`,
`reportAttachmentsSheet.spec.ts`, `reportDefectsSheet.spec.ts`,
`attachmentBack.spec.ts`) and the scoped-URL probe of the proposal. The
master's mutants for the view — "selection applied before readiness",
"applied twice", "a later hash change ignored" — have no edit to act on:
the spec records them as NOT OWED here, with the evidence.

## 5. The mutants (each reds its named pin)

| # | the mutant | the pin it reds | how it reads |
|---|---|---|---|
| M1 | the redirect fired ONCE per mount (the tip's own shape) | P1, P2 | the router stays on the flat record with the hash; the resolver still mounted ("Opening…"); the Defects tab never shows |
| M2 | the re-fired redirect carries the query and hash captured at setup | P1, P2 | the space-scoped URL opens WITHOUT the hash; P1 reads `currentRoute.hash === ''`; P2 reads "report opens, nothing selected" |
| M3 | the record guard removed | P1's second half (the listing held) | the navigation away is answered by a replace: the router lands on the dashboard (or the old project's space URL), not the other record |
| M4 | the guard only before the await (not after) | P1's second half (the listing held) | as M3 |

A mutant that survives its pin is a finding against the pin, not the
mutant: the code review runs the four by mutation (A9).

## 6. The Playwright 1.66 move (behind the cure)

- `web/package.json`: `@playwright/test` ^1.64.1 → ^1.66.0; `web/pnpm-lock.yaml`
  regenerated by the pinned pnpm in a private install (never through a
  symlinked `web/node_modules` — the lane law); `pnpm install --frozen-lockfile`
  passes. The browser build: `pnpm exec playwright install chromium` (1259 =
  Chrome for Testing 160.0.8195.19); the shared cache's 1248 stays (the
  protective `.links` entry the deps lane wrote; the install's garbage
  collection is watched, the deps lane's first-round finding).
- THE PROOF: the whole journey battery (`dev web journey`, private port,
  clean before and after, pid recorded) TWICE in full under the new
  browser — 0 failed in both, the two cells above green in both; the two
  guard controls green in the sense "the guard reds" (`fetchGuard.e2e.ts`,
  the deps change's fold — see the order below); the two cells alone five
  times each (`--repeat-each 5`), 0 failed.
- THE ORDER with `fix-deps-npm-web-2026-12-16`: that change's fix round 2
  carries the fetch guard's law by failure kind (`collectFetchFailures`,
  the five cells' fold, the two controls). Landed first, its controls run as
  they stand. If THIS change lands first, the master carries that fold with
  this change's battery — a named zone hand-over, never a silent widening;
  the two batteries prove whichever tree the move lands on.
- The visual suites and the web unit gates run as every web landing's do
  (`token-lint.sh`, the LAW specs, `reportTypeFloor.spec.ts`). The move
  touches no source pixel — the CURE's A18 proof is the diff under
  `web/src` of tasks 1.3: the resolver, its `<template>` and `<style>`
  blocks byte-identical, and one comment line in `routes.ts`, nothing
  else — but the browser build changes the renderer: the 70 visual
  baselines were captured under Chromium 1248 (the
  0.001 pixel threshold) and may differ under 160 by rendering alone. The
  implementer runs the visual suites under 160 BEFORE re-baselining anything
  and records every differing baseline as a before (1248) / after (160) pair
  with its diff ratio. A pair that differs by rendering alone
  (anti-aliasing, text metrics, scrollbars — no layout, glyph or token
  change) is re-baselined in a NAMED commit of its own (`test(web):
  re-baseline the visual cells under Chromium 160`, the pairs linked in the
  handoff), never silently; a pair where a pixel moves beyond rendering is a
  finding against the move, returned to the master, never re-baselined. A UI
  review is owed on that commit wherever pixels differ (A18: it reads the
  pairs).

## 7. Alternatives considered and rejected

- **Apply-when-ready inside the report view** (the finding's option (a), the
  master's first shape): the view already applies when ready and never
  mounts in the sick case; an edit there cures nothing. Rejected on the
  evidence (the 20 of 20 on the scoped URL; "Opening…" on the flat one).
- **The cells click the tree leaf instead of a fragment navigation** (the
  lane's option (b)): hides the race from the battery; the shape — the
  battery's, and a person's only by re-entering the same flat URL with a
  fragment inside the window (the proposal, "What does NOT change") —
  stays broken. Rejected.
- **Hold `@playwright/test` at 1.64.1** (option (c)): the race predates the
  browser (9 of 20 red under 1248 in this spec's own matrix); the hold
  only lowers the odds. Rejected; the move rides behind the cure.
- **A retry of the cancelled replace** (the overlay seed's pattern): the
  retry would carry the mount's hash. Rejected (§3).
- **A sync route `redirect`** (vue-router redirects are synchronous; the
  target space is a fetch): the record's own comment says why it is a
  resolver component. Rejected as before.

## 8. The residual window, named for the record

vue-router installs its `popstate` listener at its first readiness
(`markAsReady` → `setupListeners`), and its first navigation replaces the
URL with the location read at install. A fragment navigation in the few
milliseconds between the shell's first paint and that readiness would be
dropped and its fragment overwritten — a window BEFORE the resolver's. In
this spec's 83 instrumented runs the popstate came after readiness every
time (0 before); it did not reproduce and is NOT this change's. It is
named here so a later finding of a hash ERASED from the URL (this change's
sick runs all KEEP it: `location.hash` carries the rid to the end) is read
as that other window, not this one.

## 9. Risks and their bounds

- A query-only change on the flat URL during the window re-fires the
  redirect with the new query: intended (the query rides the redirect
  verbatim — the standing law).
- Overlapping fires: bounded by vue-router's supersession; the last route
  wins; each fire issues at most one replace.
- No pixel moves: the resolver's template is untouched; A18's proof is the
  diff under `web/src` naming exactly two files (tasks 1.3) — the resolver,
  its `<template>` and `<style>` blocks byte-identical, and the record's
  one comment line in `routes.ts`.

## 10. The zone

`web/src/views/ProjectSpaceRedirect.vue` (the cure and its header
comment); `web/src/router/routes.ts` (the record's comment, a doc line);
`web/tests/journey/helpers.ts` (`appReady`'s doc comment, a doc line);
`web/tests/spaceRouting.spec.ts` (P1); `web/package.json`,
`web/pnpm-lock.yaml` (the move); the visual baselines
(`web/tests/visual/__screenshots__/*-snapshots/*.png`) only where a
before/after pair differs by rendering alone — the re-baseline's own named
commit, its UI review owed where pixels differ (§6); the journey cells
only if the implementer adds the deterministic mechanics the pin requires
— the two cells' assertions do not change. Out of the zone:
`TestRunReportView.vue` and every other `web/src` file.
