# Design: the sweep of the web red set

Design authority: the advice's Q13 step 2 (`openspec/advice/2026-11-29-open-questions.md`,
verbatim in the proposal), the quarantine's record (its proposal's
appendix, its design 4 and 5, its tasks' DONE notes), the ledger's
entry "The web red set is quarantined (244 tests under
fix-web-red-set); what the sweep owes, by cause", the anatomy's zone
map and order (`add-ui-page-anatomy`, design 6 and 7), and the test
strategy's laws (R3 and L7, "No oracle waits on a transient state",
the timing-bound law, the mutant law). This document decides; the
lanes follow it. Nothing in it was measured for this spec: the box was
under a measurement, so every number is read from the evidence logs
the record names, and every cause is read from the logs and the
source, never from a run.

## 0. The record, and its numbers

- THE SLICE: `just _web-vitest` (`cd web && pnpm run test`, vitest
  4.1.12 over `web/tests/**/*.spec.ts`, `tests/setup.ts` as its setup
  file; `testTimeout` and `hookTimeout` 20 s). Its verdict is the exit
  code: a failed test or an unhandled error makes it 1.
- THE OWNER'S SET at `eb03dff3`: 244 annotations under `Owner:
  fix-web-red-set` in 44 files (the grep), the appendix's 249 rows less
  five: four rows green at the HEAD run and never annotated (67, 105,
  106 and 221: absent from the sidecar), and row 107, annotated and
  lifted at the landing by the self-expiring law (`slice.log:243`,
  emptying `detectionPolicyForm.spec.ts`). The sidecar's 245 rows over
  45 files are the HEAD run's annotations, less row 107; the ledger's
  "45 files" is the HEAD run's failed-file count
  (`qwr-vitest-head.log:7326`: `Test Files 45 failed`, `Tests 245
  failed`), not the owner's 44 (task 12d corrects the line). By
  cluster (`qwr-sidecar.json`, the HEAD run's reading): A 107,
  S1 49, P 47, S2 15, M 11, F 8, T 7.
- THE SLICE'S LAST READING (`mvg-qwr-gates/slice.log`): `Test Files 266
  passed (266)`, `Tests 3560 passed | 244 expected fail | 1 skipped
  (3805)`, `Errors 9 errors`, `slice exit 1`. The checker
  (`checker.log`): `OK, 247 expected-failure annotation(s)`, 266 spec
  files walked; 247 is the owner's 244 plus the three journeys' own.
- THE EVIDENCE: `qwr-sidecar.json` (row, file, line, cluster, the first
  error line, for the 245 annotated at the HEAD run over 45 files),
  `qwr-vitest-head.log` (the HEAD run), `qwr-exp1` to `qwr-exp7` (the
  teardown experiments that showed the nine errors are thrown inside
  their tests, before any teardown can run), `rvq-toast-class.log` (the
  review's walk of the annotated bodies: two toast reads in annotated
  bodies, 25 bodies sleeping on real timers, none under fake timers),
  `rvq-mut-i` to `rvq-mut-v` (the review's mutants), `rvq-reasons-head.log`
  (every annotation bound to a FAIL block of the HEAD log).

## 1. The clusters and their causes (the evidence lines)

THE CLUSTER CODES are the quarantine's (its proposal's appendix): the
first error line, by cause.

| Cluster | Rows | The first error line (the sidecar) | The cause, read from the source |
|---|---|---|---|
| P | 47 | `Error: [🍍]: "getActivePinia()" was called but there was no active Pinia.` | The mount's setup: `attachmentCompareViews.spec.ts` (28, rows 7 to 34) and `echartsCore.spec.ts` (1, row 109) mount components (or call `useChartTheme`) that read a store, and `attachmentPairing.spec.ts` (18, rows 44 to 61) imports `compareModePrefs`, which reads the preferences store at call time, with no Pinia installed. One shape clears all 47 (design 2). |
| M | 11 | `Error: [vitest] No "useRouter" export is defined on the "vue-router" mock.` (9); `TypeError: Cannot read properties of null (reading 'emitsOptions')` (row 97), `(reading 'type')` (row 96) | A stub the component cannot use: `attachmentHtmlRender.spec.ts`'s own `vi.mock('vue-router', ...)` at `:43` exports no `useRouter`, and `AttachmentChip.vue`'s tree calls it (the overlay composable, `useOverlayRoute.ts:59`); `defectsRunsPolish.spec.ts:306` and `defectsRunsParity.spec.ts:193` hand Vue's emit path a null vnode (neither spec declares a stub: the lane reads which `findComponent` or child yields null). Spec-local, so the file's zone lane (E nine, B two). |
| S1 | 49 | `Error: Cannot call trigger on an empty DOMWrapper.` | A stale selector: the product moved the control (its testid, its place in the anatomy, the one-shell state) and the spec still reads the old one. Sixteen files; the heaviest `reportDefectsPicker` 8, `reportV3List` 7, `liveTreeMerge` 6, `reportDefectsTabLink` 5, `reportRunSuggestions` 5. Rewritten to the product's truth by view, the source line cited (the journey battery's shape, "A stale journey is brought to the product's truth"). |
| S2 | 15 | `Cannot call text / attributes / vm / setValue / element / classes on an empty DOMWrapper / VueWrapper` | The same family by another read: ten files; `projectCreate` 3, `reportDefectsUx` 3, `refreshStates` 2. |
| F | 8 | `Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing run` | `reportFilterGroups.spec.ts` (rows 201 to 208) reads the filter control while the view shows the one-shell resource state: the spec's fixture never loads the run the control sits under. The fixture is brought to the state the control needs (the run loaded), or the testid to its current place; the lane reads which. |
| T | 7 | `TypeError: Cannot read properties of undefined (reading 'query')` (5); `(reading 'find')` (row 124), `(reading 'trigger')` (row 126) | `defectsSuggestionLifecycle.spec.ts` (rows 100 to 104) mounts `SuggestionOverview`, which renders `ResultErrorBlock`, which mounts `TracebackView`, whose setup calls `useOverlayRoute()` (`TracebackView.vue:67`): the same cause as errors 7 and 8 (design 3), thrown synchronously here because the computed reads `route.query` at once and the mount has no router. `listsScrollTables.spec.ts:285` and `:393` read a menu the `RouterLink` stub at `:85` leaves unrendered. The mount installs a router (or the stub its shape). |
| A | 107 | `AssertionError: expected ...` | Row by row. The shapes (the sidecar): 26 `expected false to be true` (an `exists()` read on a selector that is not there: S1 by another spelling); 11 `to contain`; 9 a call count at 0; 6 `undefined to be truthy` and 2 `null to be truthy` (the same family); 5 `null to be '340'` and the like (the split divider's value read on an element that is not there); 10 a `vi.fn()` called with other arguments or not at all (the appLanding rows 1 to 6: the landing's route names moved; the groupingSettings rows 113 to 120: the pref's PUT); 4 `true to be false` (rows 192 to 195, the sheet's state); the rest one each, among them the source-scan rows (`defectsFloorsFx` 94 and 95, `intentTokenMigration` 122, `docsLinks` 108: a ledger or a registry that drifted, or a product line that broke a law) and the split widths (`caseShellParity` 68 to 70, `defectsShellRedesign` 99, `testRunReport` 246 and 247: a stored key or a default that moved to a preference). The flake sub-class is named in design 2. |

THE COST THE QUARANTINE RECORDED is answered here: `it.fails` also
passes on a new failure mode. Every Reason line carries the first error
line the quarantine was placed for, so a lane that lifts a row
compares the error it fixed with the recorded one; a different mode is
a new finding, routed with its evidence (a fix in the change that owns
the cause, or a quarantine under that owner), never a silent lift.

## 2. The stable-fact helper, and the flake cluster

THE LAW is the test strategy's ("No oracle waits on a transient
state": a test SHALL wait for a stable fact and SHALL NOT read a state
that a fixed delay was meant to reach; the clock bounds only how long
the fact is awaited) and, for journeys, the battery's ("A journey waits
on a stable fact"). What is new in vitest is the SHAPE: the specs roll
their own (`detectionPolicyForm.spec.ts`'s `settled`, a `vi.waitFor`
at 5000/20; `defectsWorkflows.spec.ts`'s `toastWith`, an instant read;
`caseCollab.spec.ts:485`, `toasts.at(-1)` after one `flushPromises()`;
`reportV3List.spec.ts` `:460`, `:482`, `:529`, `await new Promise((r)
=> setTimeout(r, 1700))` then a call count). The helper makes one
shape.

THE SITES (the ledger's list, the review's walk, and the source):

| Site | The read today | The fact the component publishes |
|---|---|---|
| `caseCollab.spec.ts:485` (row 67: green at the HEAD run, never annotated) | `useToastStore().toasts.at(-1)?.text` after `flushPromises()` | the toast store's text, after the PUT resolved: "You now own" |
| `defectsWorkflows.spec.ts:849` (row 105: green at the HEAD run, never annotated) | `toastWith(...)` after `flushPromises()` | "1 occurrence went to the Queue." in the toast store |
| `defectsWorkflows.spec.ts:892` (row 106: green at the HEAD run, never annotated) | `toastWith(...)` after `flushPromises()` | "Case Login flow unlinked. Its defect mute lifts." |
| `detectionPolicyForm.spec.ts:353`, `:371` (row 107: annotated, lifted at the landing) | `settled(() => expect(toasts()).toContain(...))`: already a wait | the fact was never published to the instance the spec read: the spec's own comment says that under load the write landed on another Pinia than the mounted form's. The contract's second clause (one store instance) answers it. |
| `defectsPattern.spec.ts:545` (never listed) | `useToastStore().toasts.some(...)` after the save | a success toast carrying "went to the Queue" |
| `reportV3List.spec.ts:460`, `:482`, `:529` (the site repeated three times: `:460` sits in the annotated body of row 220, `:482` in row 221 (green at the HEAD run, never annotated), `:529` in a passing test; H's edit the named line, each row its zone's, E's) | `setTimeout(r, 1700)`, then a call count | the settle's refetch count after the live debounce: the component's own timer, so the second shape (fake timers) |
| `dashboardsUxOverhaul.spec.ts`, row 84's body | `toasts.filter((t) => t.text === 'Dashboard saved')` after two `flushPromises()` | the one "Dashboard saved" toast; row 84's Reason is another assertion (the unsaved-confirm bar), so the conversion is hygiene here and the row stays C's |

THE CONTRACT of `web/tests/helpers/stableFact.ts` (new, lane H):

1. `waitForFact(what: string, probe: () => void | Promise<void>): Promise<void>`
   polls the probe through `vi.waitFor` with the suite's ONE stated
   bound, and on timeout fails naming `what` and the last value the
   probe read. The probe is an assertion on a fact the mounted
   component itself publishes (a toast's text in the store the mount
   installed, a mock's call count after the component's settle, an
   element's attribute). The clock bounds only how long the fact is
   awaited: the bound is declared once, and its comment names the
   quiet-host measurement it is a multiple of and the fact it proves
   (the timing-bound law). Lane H measures the quiet reading of the
   slowest converted fact (the PUT's resolve and the store's push,
   tens of milliseconds under vitest) and sets the bound as a multiple
   of it, recording the reading; a bound is never widened to make a
   red green.
2. `piniaOf(w)` returns the mount's own Pinia instance (the one the
   wrapper's app context installed), and `toastsOf(w)` reads the toast
   store through it. A store the mounted component reads SHALL be read
   back, and written, through that instance, never through
   `useStore()` resolved against whatever Pinia is active at the moment
   (the `detectionPolicyForm` lesson: under load it was another one,
   and no wait could ever see the fact).
3. A fact behind the component's OWN timer (a debounce, a cadence) is
   reached with fake timers: `vi.useFakeTimers()`, the action,
   `vi.advanceTimersByTimeAsync(<the timer's duration> + 1)`,
   `flushPromises()`, then ONE read. The duration is the product's
   constant, its source line cited in the spec. Never a real-timer
   sleep: the review's class C found no sleep under fake timers among
   the annotated bodies, and class B found 25 on real timers.
4. The helper is the house shape for every spec this change's lanes
   touch, and for new specs; the 25 real-timer sleeps inside annotated
   bodies go with their rows as the zone lanes fix them.

THE TWO MUTANTS per converted spec are deterministic, never a
repetition. THE FIRST proves the read: the product's publication is
removed in a scratch copy (the toast's push deleted from the component,
the refetch deleted from the settle), the converted spec runs, and it
fails naming the fact it awaited. THE SECOND proves the WAIT, and
without it the first proves nothing about the conversion: the first
reddens the OLD instant read just the same (the flake was red under
load because the fact was not published yet), so a lane may keep the
instant read and pass the first. In a scratch copy the publication is
held back (the push or the resolve moved behind one macrotask, or
behind the component's own timer); the converted spec passes on that
copy, and the same copy with the wait removed (the early read
restored) fails naming the fact. Both reds are recorded (file, line,
the red's message), the copies discarded. A green under load AFTER the
conversion is evidence that the flake is gone (the after-state
readings, recorded), never the oracle.

THE PINIA SHAPE for the P cluster is a mount helper beside it, or the
spec's own `beforeEach(() => { setActivePinia(createPinia()) })`: lane H
chooses per file and records it. The GLOBAL setup file (`tests/setup.ts`)
is NOT the place: a Pinia installed for every spec file would mask a
store read before the app installs one, the very class the P line
exists to report in the product (a store touched at module scope).
`tests/setup.ts` stays the jsdom gaps it is, unless H shows a mount
helper cannot serve one of the three files, and says why.

## 3. The nine errors, by cause

Each is thrown inside its own test, before any teardown can run
(`qwr-exp3` to `qwr-exp6`: the quarantine's teardown edits did not end
them), so `it.fails` hides none of them and only a fix ends each. The
oracle of the cluster is the slice's `Errors` line, read in the whole
slice's run (the errors are counted per run, not per file).

| # | The error | File, row | The cause | The fix | The mutant | Who |
|---|---|---|---|---|---|---|
| 1 to 3 | `TypeError: originalHandler is not a function` at naive-ui 2.45.3 `popover/src/Popover.js:49` (`appendEvents`) | `testRunReport.spec.ts`, rows 235, 241, 242 | The trigger element of the tags menu (`TestRunReportView.vue:3594` `v-bind="tp"`, `:3599` `@click="toggleTagMenu"`) and of the suggestion menu (the same shape) carries TWO click sources; Vue merges them into an array, and naive-ui's merged listener calls the array as a function. The product is suspected: where the popover is nested the click throws before either handler runs, so the menu may be dead on click in the product, not only in jsdom. | The lane settles it by a reading first: a scratch copy of the view with the `@click` removed (the open state driven through `v-model:open`), the three tests run. If they pass and the errors are gone, the product fix is that edit, a product edit in E's zone. If the errors stay, the nesting is the spec's mount's, and the mount is fixed. | The duplicate click source restored in a scratch copy: the three errors return and the rows red at their lines. | E (the report's zone). If E has dropped out, the sweep's report lane (design 6). |
| 4 | `Error: [vitest] No "ApiError" export is defined on the "@/api/client" mock` | `caseCollab.spec.ts`, row 67 (lifted; the test passes, the rejection stays) | `CaseDescriptionCard.vue:79`'s immediate watch runs `err instanceof ApiError`; the spec's `vi.mock('@/api/client')` factory returns no `ApiError`, so the catch throws and the watch's promise rejects. | The mock is built with `importOriginal` so `ApiError` is the real class (`vi.mock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<object>()), ... }))`), the mocked functions kept. | The spread removed in a scratch copy: the error returns (`Errors` +1). | H (the file's toast read at `:485` is H's too, so H carries both edits and the file has one owner in wave 1). A2 takes the file after. |
| 5, 6 | `Error: [vitest] No "storedKey" export is defined on the "@/api/client" mock` (twice) | `defectsRoute.spec.ts` (a file outside the list; the test "leaving the defects route sends the pending T1 action exactly once" passes) | `CasesView.vue:699` subscribes the live store with `{ apiKey: () => storedKey() }` and the store keeps that getter. Both errors are calls to it (`CasesView.vue:699:75`): one from the view's own subscribe, and one from `DefectsView.vue:1120`'s `liveStore.subscribe(...)`, which passes no key and reconnects through the kept getter (`live.ts:216`, `:359`; `slice.log:131`, `:165`). The spec's mock returns no `storedKey`. | The mock exports `storedKey` (the real one through `importOriginal`, or a stub returning the key the spec's world uses). | The export removed in a scratch copy: two errors return. | X. B takes the file after. |
| 7, 8 | `TypeError: Cannot read properties of undefined (reading 'query')` at `useOverlayRoute.ts:62` | `defectsRunsPolish.spec.ts` row 97; `defectsRunsParity.spec.ts` row 96 | `TracebackView.vue:67` calls `useOverlayRoute()` in setup; it reads `route.query.fs` in a computed evaluated at once, and `useRoute()` is undefined in a mount with no router. | The mount installs a memory router with the route the component reads (the spec's `mount` gains `global.plugins`), or mocks `vue-router`'s `useRoute` with `{ query: {} }`. The product is untouched: a composable that reads the route is lawful under a router the app always installs. | The router removed from the mount in a scratch copy: the two errors return. | B. |
| 9 | `Error: Missing required param "spaceId"` in `useLink`'s computed | `scrollLaw.spec.ts` row 230 | The spec's memory router (built at `:145` to `:147`) is pushed the legacy path at `:148` (`/projects/demo/testruns/l1/report`); the routes are space-scoped since the spaces work (`routes.ts:120` onward), and a child's `RouterLink` resolves a route that needs `spaceId`. | The spec's URL is brought to the product's truth: the space-scoped path (`/spaces/<spaceId>/projects/<project>/testruns/<id>`), the route line cited. | The legacy path restored in a scratch copy: the error returns. | E. |

THE ORDER: X lands `defectsRoute.spec.ts` and H lands
`caseCollab.spec.ts` before wave 2 opens (B takes
`defectsRoute.spec.ts` after; A2 takes `caseCollab.spec.ts` in
wave 3); E and B end the six inside their files as they lift their
rows (E: 235, 241, 242, 230; B: 97, 96). The closeout reads the whole
slice's `Errors` line: 0.

## 4. The three ends, and how each is recognised

Every row meets ONE end, recorded in the lane's report (file, row,
the end, the evidence):

- FIXED, a stale spec. The product's truth moved (a selector, an
  accessible name, a storage key, a route, a control's state, a URL
  grammar) and the spec still reads the old one. The spec is rewritten
  to the current truth, the source line that holds it cited in the
  spec (the journey battery's shape), the annotation deleted in the
  same commit. THE MUTANT: the product line reverted in a scratch copy
  turns the test red at its line; recorded, the copy discarded. The
  clusters P, M, F, T and most of S1, S2 and A end here.
- FIXED, a product fault in the zone. The spec is right and the
  product is wrong, and the zone's lane owns the product file: the
  lane fixes the product and lifts the spec together, in the anatomy's
  own task for the zone, by THIS change's requirement (the scenario
  "The sweep finds a product fault in a zone"; the brief's rule: a
  test whose fix needs a product edit in a zone goes to that zone's
  lane). The fix is in scope here because it restores a behaviour an
  existing spec already pins: it changes no requirement a `web-ui-*`
  spec states and needs no delta; the row's record is this change's
  and the zone lane's landing record names the edit. A fix that would
  change a stated requirement, or that no open lane can take, is not
  this end: it is a product red under its owner change, which owes its
  own spec. THE MUTANT: the product fix reverted turns the test red
  again, the edit named in the landing record.
- DELETED, a spec of a retired feature. The assertion pinned a
  behaviour a ruling retired (a tab, a fold, a lane, a control): the
  change and the ruling that retired it are cited (the archive's
  decision, the owner's words), and the test is deleted. A test is
  never deleted for being red (law L7); a delete without its ruling is
  a review finding. Expected few (design 9).
- RE-QUARANTINED, a product red. The spec is right, the product is
  wrong, and no open lane can fix the fault: it sits in a file outside
  every zone, needs a ruling, or the zone's lane has dropped out. The
  annotation STAYS with its Owner line re-pointed to the change that
  owns the fault, and its Reason line updated to the product fault's
  line. THE OWNER is an OPEN lane (the request routed to it under the
  anatomy's rule, the row lifted in its landing with its mutant: a
  re-quarantine under `add-ui-page-anatomy` is lawful only while one of
  its lanes is open to take it, P's for the shell) or an entry the
  ledger opens once that lane has landed (with the evidence: the row,
  the first error line, the product line at fault); never a lane that
  has landed. It counts as lifted here (the owner's grep falls) and as
  owed there, and it is visible to its owner: the owner change's
  closeout reads the count under its own owner, zero or ledgered (the
  anatomy's task 2 says so of itself; this change's closeout, task 12,
  reads its own count and names every re-quarantined row with its
  owner).

THE RECORD of each landing: the owner's grep before and after (the
whole tree, and per file); per row its end and its evidence (the
mutant's red at its line, the ruling cited, or the new owner line);
and the slice's `Tests` and `Errors` lines. The product-red count runs
across the landings (design 9): it counts every row whose end found
the product wrong, FIXED as a product fault in a zone and
RE-QUARANTINED together, never re-quarantines alone.

## 5. The zone alignment with the anatomy

THE RULE. The anatomy's design 6 gives each lane its product files
("their specs under `web/tests/`" for A1 and A1b; the vitest slice by
glob for the others: `defects*.spec.ts` for B, `case*.spec.ts` and
`caseShellParity.spec.ts` for A2, `dashboard*.spec.ts` and
`dashboards*.spec.ts` for C, `compare*.spec.ts` for D, the settings
family for F, `testRunReport*.spec.ts` for E), and its rule that a
spec naming two lanes' files has ONE owner, named. This change assigns
each of the 44 files by the product files it exercises (its imports
and mounts), names the owner of every straddler, and gives the
sweep's own lanes the rest. A file has one owner at a time; a sweep
lane that must touch a zone's file lands FIRST (beside P, before the
anatomy's wave 2) and releases the file to the zone lane.

THE SWEEP'S OWN LANES touch zone files only for: the P rows (H, in
D's two pair-view specs and the unowned `echartsCore.spec.ts`), the
flake sites (H: row 84's body in C's `dashboardsUxOverhaul.spec.ts`,
the three sleeps in E's `reportV3List.spec.ts`), and the mock exports
(H: A2's `caseCollab.spec.ts`; X: B's `defectsRoute.spec.ts`). Each edit
is the named lines only, by strict pathspec, and the zone lane reads
H's and X's record before it opens on the file.

THE TABLE (every annotated file once; the count is the grep at
`eb03dff3`; clusters in brackets):

| Owner | Spec files under `web/tests/` | Tests |
|---|---|---|
| U, the sweep's unassigned (P's zone; the anatomy's P lane carries no red specs by its task) | `appLanding.spec.ts` 6 [A 6]; `navRailRound3.spec.ts` 2 [A 2]; `shellNavOverhaul.spec.ts` 1 [A 1]; `sidebarChrome.spec.ts` 2 [A 1, S2 1]; `spaceMarkLetter.spec.ts` 1 [A 1]; `runTotals.spec.ts` 1 [A 1: the straddler over `ui/TorCounterBar`, which it mounts alone, so U's]; `docsLinks.spec.ts` 1 [A 1]; `echartsCore.spec.ts` after H; the journey `audit-cells.e2e.ts:238` (Q16, another owner's annotation) | 14 |
| H, the sweep's helpers (the P cluster; the flake sites) | the P rows: `attachmentCompareViews.spec.ts` 28 [P 28], `attachmentPairing.spec.ts` 18 [P 18], `echartsCore.spec.ts` 1 [P 1]; the flake sites of design 2 (row 84's body; `reportV3List.spec.ts`'s sleeps; the five outside the list); `caseCollab.spec.ts` error 4 (no annotation) | 47, lifted expected |
| X, the sweep's errors | `defectsRoute.spec.ts` (2 errors, no annotation) | 0 |
| A1 | `listsScrollTables.spec.ts` 4 [A 1, S2 1, T 2]; `intentTokenMigration.spec.ts` 1 [A 1]: the anatomy's two straddlers, A1's by its name | 5 |
| A1b | none | 0 |
| B | `defectCompareGroups.spec.ts` 2 [A 1, S1 1] (the base selector is B's `defects/compare`; `CompareModeView` is D's: D routes); `defectsFloorsFx.spec.ts` 2 [A 2] (a scan over B's files; row 94 names `report/compare/BaseTrigger.vue`, D's file: a product edit there is D's or a product red); `defectsRunsParity.spec.ts` 1 [M 1]; `defectsRunsPolish.spec.ts` 2 [A 1, M 1]; `defectsShellRedesign.spec.ts` 1 [A 1]; `defectsSuggestionLifecycle.spec.ts` 5 [T 5] | 13 |
| A2 | `caseShellParity.spec.ts` 3 [A 3] | 3 |
| C | `boardWidgetView.spec.ts` 5 [A 5]; `dashboardChartLabels.spec.ts` 1 [A 1] (`lib/dashboardCharts`, no zone's file: the subject is the dashboards', C's by subject); `dashboardShellRoutes.spec.ts` 6 [A 5, S1 1]; `dashboardTabs.spec.ts` 4 [A 4]; `dashboards.spec.ts` 2 [A 1, S1 1]; `dashboardsUxOverhaul.spec.ts` 8 [A 5, S1 2, S2 1] (after H's conversion of row 84's body); `primitives.spec.ts` 1 [A 1] (the quarantined row mounts `DashboardView`: C's; the file's other subjects are P's `ui/`); `projectCreate.spec.ts` 5 [A 1, S1 1, S2 3] (the New project dialog of `DashboardView`); `virtualProjectsSpaceBinding.spec.ts` 1 [S2 1] (DashboardView's list rows: C's; `settings/VirtualProjectsSection` is F's, F routes) | 33 |
| D | `attachmentCompareViews.spec.ts` and `attachmentPairing.spec.ts` after H: none expected to remain (every row is P's); a row that stays red by a NEW reason after the Pinia shape is D's | 0 expected |
| F | none | 0 |
| E | `attachmentHtmlRender.spec.ts` 9 [M 9] (`report/AttachmentChip.vue`, a kept file of E's); `groupingSettings.spec.ts` 12 [A 9, S1 3] (`report/ResultsTreeSidebar`; `settings/ReportDefaultsForm` is F's, F routes); `liveTreeMerge.spec.ts` 8 [A 2, S1 6]; `phantomSelection.spec.ts` 2 [A 1, S1 1]; `refreshStates.spec.ts` 10 [A 7, S1 1, S2 2] (the report's describes; `CasesView` and `TestRunsView` appear as the hosts: A1 and A2 route); `reportBackgroundLoading.spec.ts` 6 [A 6]; `reportDefectsPicker.spec.ts` 9 [A 1, S1 8]; `reportDefectsTabLink.spec.ts` 5 [S1 5]; `reportDefectsUx.spec.ts` 7 [A 1, S1 3, S2 3] (`components/filter` is P's: P routes); `reportDetailSheet.spec.ts` 19 [A 15, S1 3, S2 1]; `reportFilterGroups.spec.ts` 8 [F 8]; `reportRunSuggestions.spec.ts` 5 [S1 5]; `reportV3List.spec.ts` 10 [A 2, S1 7, S2 1]; `runViewAndMarkers.spec.ts` 3 [A 3]; `scrollLaw.spec.ts` 2 [A 2] (the report's grid and the full-size dialog; `App.vue` is the shell's, P routes); `testRunReport.spec.ts` 14 [A 12, S1 1, S2 1] | 129 |

The sum is 244 (14 + 47 + 5 + 13 + 3 + 33 + 129). Of the
quarantine's lane C (22 files, 69 tests at its reading) the anatomy's
zones own 12 by their product files (A1 two, A2 one, C three, E six);
no zone owns 10: the eight above under U (15 tests at the quarantine's
reading, 14 at HEAD: `echartsCore`'s one is H's by cause) and the two
whose rows lifted and whose flake sites are H's (`caseCollab.spec.ts`,
`detectionPolicyForm.spec.ts`).

THE QUARANTINE'S LANES A AND B are superseded by this table: its lane
A (the attachment* and dashboards* files) splits three ways (the
pair-view specs' cause is H's and their files D's; `attachmentHtmlRender`
is E's; the dashboards are C's), and its lane B (report*,
testRunReport*, defects*) splits between E and B. The advice's rule
that the shared helpers and `web/tests/setup*` belong to one owner
first, then released, is H's.

THE QUARANTINE'S TASK 7 (its "next change opened") is satisfied by
this directory: its proposal cites the appendix, its tasks name the
lanes and their files, and `openspec validate fix-web-red-set --strict`
passes. THE DONE NOTE the master writes on that task at the
quarantine's landing, this paragraph being the record to read for it:
the sweep superseded the appendix's lanes A and B by this design 5 (A
split three ways, B split between E and B; the 22 lane C files
assigned by zone in the table above, no zone's ten under U); the
shared helpers and `web/tests/setup*` have ONE owner while lane H is
open, H's, released at its landing; each test keeps its three ends
with a mutant per fix (a converted flake site: two); the 30 percent
trigger is a requirement of the MODIFIED block, counted over both
product-wrong ends; Q16 is U's (no anatomy zone owns the journey
file).

Q16 (`audit-cells.e2e.ts:238`, the report status pills at 390) is U's:
no anatomy zone owns the file. The test's title is rewritten to the
law, with no rung named and no em dash ("the report status pills at
390: every pill keeps a real rendered figure on the first rung that
fits"). Its assertion becomes the real law: at
390 the row does not overflow (every pill keeps a real rendered
figure, the figures match the API counters) and the chosen rung is the
FIRST that fits (the rung the row landed on fits, and the rung below
it overflows, or it is the ladder's first allowed rung); the unit pin
`statusCountsRung.spec.ts` stays for the ladder's logic; the
quarantine (its owner the frontend audit's follow-up) is lifted in the
same edit; the mutant: rung 0 forced (a scratch edit pinning
`data-rung` on the row) and the cell goes red. What would change the
lane's mind: the owner wants the rung-2 rendering pinned as a visual
decision; then the fixture is re-tuned with margin, and the lane asks.

## 6. The order

1. WAVE 1, beside the anatomy's P (which waits for nothing): H, X and
   U land. H writes the helper and the Pinia shape, lifts the 47 P
   rows (each a mutant: the shape's line removed in a scratch copy of
   the file, the rows red again with the Pinia line), converts the
   flake sites. X ends errors 5 and 6, and H ends error 4: the three
   errors outside the list. U dispositions its 14 rows and Q16, and lands after P whole
   (its map step, the anatomy's task 1.6) and after H (tasks 1, 9 and
   11): its six shell files re-run on a tree carrying P's D1, its
   `zones.md` entry made on P's landed map. Each landing: the owner's grep
   before and after, the slice's `Tests` and `Errors` lines.
2. THE ANATOMY'S WAVES, in its order: A1 beside A1b beside B; A2
   beside C; D beside F beside E. Each zone lane, in the landing that
   puts its views on the anatomy, also dispositions its zone's rows of
   the table (the anatomy's tasks say so: "the zone's red specs fixed
   (or re-quarantined under a PRODUCT owner with the reason), each
   with its mutant"); this change's task for the zone is ticked on
   that landing, by the sweep's master's reading (the owner's grep for
   the zone's files: zero, or the re-quarantined rows by their new
   owner). B ends errors 7 and 8, E ends 1 to 3 and 9, with their rows.
3. IF E DROPS OUT (its pixel gate unmet, recorded in the anatomy's
   archive notes), its 16 files have no anatomy owner: the sweep opens
   its own report lane for them (129 tests) with task 8's zone and
   oracle, and a product fault in the report's files becomes a product
   red under an entry the ledger opens (the report has no anatomy lane
   to fix it). The same rule for any zone lane the anatomy retires.
4. THE COUNT, at every landing: the owner's grep over `web/tests`
   before and after; it only falls. The product-red count runs with it
   (design 9): every row whose end found the product wrong, FIXED as a
   product fault in a zone and RE-QUARANTINED together; at 40 the
   master is warned, at 73 the change is blocked.
5. THE CLOSEOUT (the last task): the owner's grep reads 0; the
   checker reads only the three journeys' quarantines or fewer (P's
   fullscreen cell and Q16's rung cell lift beside this change: 1 at
   the earliest, 3 at the latest); the whole slice, in one run of a
   pristine copy (the evidence's mode), reads `Tests 0 failed`, `Errors
   0 errors`, exit 0; `just test` is green with the empty manifest on
   the committed tree; the ledger line discharges the OWED clause on
   the archived test strategy's tasks 2.3, 3.6 and 8.1 with the
   landing sha; the archive.

## 7. The review tiers

- THE SPEC REVIEW: the fallback first (the Claude weekly quota ran out
  at about 10:30 on 2026-11-29 and resets at 23:00 Europe/Zurich), the
  opus review owed on the record against the same brief.
- THE CODE REVIEW, per cluster and per landing: sonnet, fresh context,
  by mutation (each fix's mutant replanted by the reviewer, at least
  two per cluster); on the fallback while the quota is out, the sonnet
  and opus confirmations owed on the record and named at each landing.
  E's cluster (129 tests, the parity surface) and the merged-listener
  fix get the opus confirmation before the closeout, whatever the
  fallback approved.
- THE ANATOMY LANES' landings are reviewed by the anatomy change's own
  tiers (sonnet by mutation; opus for P and C3; the opus UI review);
  this change's master reads their red-spec record at each landing.
- FIX-FIRST verdicts get a fix round; implementers never commit; the
  master lands by strict pathspec and re-checks the committed tree
  (AGENTS.md rule 2).

## 8. The risks, and what would change the plan

- THE 30 PERCENT TRIGGER (the advice's). If more than about 30 percent
  of the rows turn out to be product reds rather than stale specs (73
  of 244), the fix lanes are routed to product zones instead, they
  collide with the UI lanes, and the order with the UI lanes is
  re-planned. THE COUNT is of every row whose end found the product
  wrong: FIXED as a product fault in a zone and RE-QUARANTINED together
  (design 4's two ends; the collision the trigger guards against is
  the zone lanes' product edits as much as the re-quarantines, so
  re-quarantines alone would read 24 or 12 where one count is owed),
  running across the landings. It is taken at every landing; the first
  landing whose running count passes 40 (about 16 percent, half the
  trigger) is reported to the master as a warning, so the re-plan is
  never a surprise; at 73 the change is BLOCKED with the advice's words
  until the re-plan lands.
- E DROPS OUT: a fifth of the sweep loses its carrier; design 6 opens
  the sweep's own report lane, and the product reds there have no zone
  lane to fix them. The closeout waits either way.
- THE QUOTA: every review runs on the fallback first; the record owes
  the confirmations by name, and the archive notes say which ran.
- THE GLOBAL-SETUP TEMPTATION: a Pinia installed for every spec file
  would clear the P cluster in one line and mask a store read before
  the app installs one (design 2 says why it is refused). The review
  checks `tests/setup.ts` is unchanged, or changed with its reason.
- THE ORDER DEPENDENCY: the anatomy's wave 2 (A1, A1b, B) must not open
  on a file H, X or U still holds: `defectsWorkflows.spec.ts`,
  `defectsPattern.spec.ts`, `defectsRoute.spec.ts` and
  `caseCollab.spec.ts`. The wait is written in the anatomy's task 2 at
  task 0's folding (written in one change only, it would have let wave
  2 open between P's landing and H, X and U's); a wave opened early is
  a review finding, never a merge.
- THE KNOWN COST OF `it.fails`: a quarantined test that begins failing
  for another reason still reads as expected. Answered by the dated
  list and the Reason line: the lane compares before it lifts (design
  4), and the HEAD reading of a row whose error differs is a new
  finding.
- THE DURATION: each quarantined test still runs, some to its 20 s
  timeout; the slice's time comes back as the clusters lift, never by
  widening a bound.
- WHAT WOULD CHANGE THE PLAN: the trigger; E's gate; a zone lane the
  anatomy retires; a ruling the owner gives on a row U would delete
  (then the row is fixed to the ruling, not deleted).

## 9. The expected dispositions, by cluster (and the trigger's watch)

Read from the causes, never from a run; the lanes correct the count
at each landing.

| Cluster | Rows | Fixed (a stale spec) | Fixed (a product fault in the zone) | Deleted (a retired feature) | Product red (re-quarantined) |
|---|---|---|---|---|---|
| P | 47 | 47 | 0 | 0 | 0 |
| M | 11 | 11 | 0 to 1 | 0 | 0 |
| F | 8 | 6 to 8 | 0 | 0 | 0 to 2 |
| T | 7 | 7 | 0 | 0 | 0 |
| S1, S2 | 64 | 56 to 60 | 0 | 0 to 2 | 4 to 6 |
| A | 107 | 80 to 88 | 12 to 20 (the three menu triggers among them) | 2 to 5 | 8 to 16 |
| The set | 244 | 207 to 221 | 12 to 21 | 2 to 7 | 12 to 24 (5 to 10 percent) |

The trigger (73, 30 percent) is NOT in sight by the clusters. It could
hide only in A and in S1 and S2 (171 rows): if more than 73 of those
turn out product, the lanes are re-routed (design 8). The count is
read at every landing, and it is of both product-wrong ends together,
"Fixed (a product fault in the zone)" and "Product red
(re-quarantined)": the two columns sum to 24 to 45 for the set, so even
on that count the trigger is not in sight. (The last column stays the
re-quarantines' own count, owed by owner.)
