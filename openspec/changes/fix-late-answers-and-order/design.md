# Design: fix-late-answers-and-order

Basis: `web-ui-shell` "A page states nothing it has not read" (fix-loading-states R1) and
"A project switch shows only the new project" (fix-small-2026-12-28-late-answers-and-rows);
DESIGN.md "Page anatomy" (the state ladder: a wait, a failure, an empty state are three
things); hard rule 7; the start-time rule of `runAttempts` (`web/src/lib/lastRuns.ts`,
add-analytics-foundations 4 item 7).

Allure parity (hard rule 6): the vendored report is a finished file and orders what it
was given; nothing of it moves.

## The standing rule

**RULE. Every read is keyed to its ask.** A read carries, from the moment it is asked,
what it was asked for: its project, its run, its page, and a sequence that each new ask
of the same read raises. Its answer lands only while every one of these is still the
reader's. So a late answer from another project, run or page never lands, and where the
reader came back to the first place, only the LAST ask's answer lands: a key on the
project alone lets the first visit's answer through (item 2). A page states what its own
reads said: a number that sums two feeds waits for both (item 4), a failed read is the
error state's and never an empty one (item 5), and the address is the truth of the keys a
list reads under (item 6). An order the server never promised is no key at all (item 1).

The form is the one `DefectsView`'s `load` already has (`loadSeq`, `askedProject`): the
sequence taken at the ask, compared after the await, raised by every newer ask; the
writes and the `finally` behind it.

## Item 1. A run's latest attempt

### The mechanism

**The server.** `CaseHistory` (`internal/query/service.go`) builds the case's history.
Its `created` resolves through `resolveHistoryField` to `l.created_at`, the TESTRUN's
time: every attempt of one run ties on the first key. `parseOrder`
(`internal/query/compile.go`) then appends one tiebreaker, the id, in the last key's
direction, and `orderClause` renders it. The id is minted by `resultIDFor`
(`internal/ingest/helpers.go`) through `model.DeterministicID`: the batch's clock and a
hash of the run, the file and the occurrence, so among a run's attempts the id's order
is the hash's. `seq` is the run's ingest order (`currentSeq`, `testruns.result_seq`),
assigned in execution order; it is the number that says which attempt is later.

**The readers.** The web asks `order=created:desc` (`CaseDetailView`'s `loadAll`,
`ComposedResultDetail`'s `loadHistory`), so the tie falls to the hash. Three readers take
the wire's first row as the latest: `historyRunRows` in `ComposedResultDetail` (the
first attempt seen per run is `latest`; `attempts` keep the wire order), and in
`CaseDetailView` `latestFailure` (the first failed or broken row), the `statusKey`
fallback, `headTitle` and `identityItem` (`history[0]`). The case page's own rows already
go through `runAttempts` (`runRows`): the start-time rule, the greatest `startMs`, ties
by the greater `seq`. So the strip and the header can disagree about one run.

The server's default, when no `order` is named, is `created:desc, seq:asc`: the OLDEST
attempt first. No product reader omits `order` (the TUI, the CLI and the MCP name
`created:desc`), so nothing shows it; it is the same defect waiting for a reader. The
report synthesizer's own `caseHistory` (`internal/reports/store.go`) reads `is_latest`
rows alone, one per run: not of this class.

### The cure

**RULE (lot 1, the server).** A case's history lists a run's attempts newest first by
the attempt's own time. In `CaseHistory`, when the caller names no `seq`, the attempt's
start (`start`) and its sequence (`seq`) follow the named keys in the last named key's
direction; the id decides only a tie that remains. The default is `created:desc`. A
caller naming `seq` keeps its order. The keyset cursor is unchanged in law: the
fingerprint names every key (`parseOrder`), so a cursor minted before this change is
refused as built for another order (`decodeCursor`) and the reader restarts its walk.

`created:desc` therefore orders by the run's time, then the attempt's start, then its
sequence, all descending: the server's order and the start-time rule are one rule.

**RULE (lot 3, the readers).** ONE rule decides a run's latest attempt in every reader,
and the wire's order never does: the start-time rule, exported from
`web/src/lib/lastRuns.ts` beside `runAttempts`. `historyRunRows` picks `latest` by it and
orders `attempts` newest first by it. `latestFailure` is the newest failed or broken
attempt of the whole history by it (the newest run first, its attempts newest first);
`statusKey`, `headTitle` and `identityItem` fall back to the newest attempt by it. Both
lots are taken: the server cures the wire for every reader (the TUI, the CLI, the MCP,
the journey worlds), the readers stop depending on a promise no endpoint made.

### The cells and the mutants

| Lot | Cell | Pins | Mutant that reds it |
|---|---|---|---|
| 1 | Go, `internal/query`: a run with two attempts whose ids sort against their sequences, direct-seeded as `seedHistRun` does | with no order and with `created:desc` the first row is the later attempt's; a one-row cursor walk visits both rows, none twice; `seq:asc` named keeps the older first | the two keys dropped (the base: the id's order) |
| 3 | U, `lastRunsStrip.spec.ts` (the rule) and `composedResultDetail.spec.ts`: the history answered with the older attempt first | the History row's representative is the newer attempt (its status, its chips), its earlier attempt the older; the client filter reads the newer | `historyRunRows` taking the first row again |
| 3 | U, `caseDefectLinks.spec.ts`: two failed attempts of one run, a defect on the newer, the wire older first; and the case's own read failed | the header's chip is the newer attempt's status; the defect line names the newer attempt's defect and its run, never "No defect linked yet"; the verb targets the newer attempt's result; the title falls back to the newer attempt's name | `latestFailure`, `statusKey` or the title taking the wire's first row again (one mutant per reader) |
| 3 | J, `attempt-order.e2e.ts` (new): the case page and the report's History tab, the history read held and answered with the older attempt first | the shot on arrival inside the wrong order, then the assertions above | the base's run: red on the defect line's sentence |

## Item 2. Milestones, away and back

**The mechanism.** `MilestonesView`'s `load` captures `asked = project.value` and checks
it after the await; `refreshUnassignedTotal` does the same for the badge. The key is the
project, not the ask (the standing rule: only the LAST ask's answer lands). Demo, other, demo again: the
first demo read passes its check whenever it answers, over the second's rows; its failure
covers a loaded list; its `finally` ends the second's loading state while the second is
still out. On `main` since the Dec 28 cure keyed by project.

**The cure.** **RULE.** The ask is the key: `load` and `refreshUnassignedTotal` each take
a sequence at the ask (`loadSeq`, `unassignedSeq`) and land, fail or finish only while it
is the latest. Every switch asks again, so a read in flight at the switch dies even when
the reader returns to its project.

**The cell.** U, `milestones.spec.ts`: demo's first list and badge held; other answers;
back to demo, its second list and badge held; the first list let in, then failed: no row,
no number, no error state, the placeholder stands; the second answers: its rows and its
badge. J, `switch-answers.e2e.ts` (new): the same walk at 1440, the shot on arrival after
the first answer is let in. **Mutant:** the sequence check dropped (the base).

## Item 3. The report's head on a run switch

**The mechanism.** `TestRunReportView`'s boot watcher (over `project` and `testrunId`)
resets the run-scoped state but keeps `run`, the former run's detail, until `fetchRun`
answers. Whatever names the run reads `run`: the pane head's title (`TorPaneHeader`), its
verdict chip (`run.verdict`), its lifecycle word, the live state (`run.value?.lifecycle`
in the head's dot and cadence), the actions menu's Hide or Unhide verb and its dialog
(`run.value?.hidden`), the Meta tab (`ReportDetailBody`'s `testrun` and `metaRow`'s
properties), the bare mount's switcher inputs (`current-detail`, `ref-scope`). Only
`fetchRun`'s catch and `RunSwitcher`'s own guard know the law (`run.value.id ===
testrunId.value`).

**The cure.** **RULE.** Whatever names the run, its state or its verbs reads the run of
the address: a `currentRun` computed (the loaded detail when its id is the address's
run, else null) feeds every reader named above; from a switch until the answer they
show the first load's state (the short id, no chip, no lifecycle word, no live dot, the
actions menu's verb waiting, the Meta tab's placeholder). `run` itself stays for the
no-flicker law (`sameRun`), `runContext` and the watchers. *Not taken*: clearing `run`
at the switch. It re-fires the tab-data watcher under a run with no counters.

**The cell.** U, `testRunReport.spec.ts`'s switch cell: run A answered; switch to B, B's
read held: the title is `RUN-` and B's last 7, no verdict chip, no lifecycle word, no
live dot, the Meta tab names no property of A, the actions menu hides its Hide or
Unhide verb; B fails: the error state, never A. J, `report-switch.e2e.ts` (new): A to B
by the switcher, B's read held, the arrival shot. **Mutant:** a reader taking `run`
again (the base).

## Item 4. The defect pager before both feeds

**The mechanism.** `defectPagerText` and `defectPagerIndex` read `defectListRows`, the
rows of the two feeds (`defectsRows`, `runSuggestions`). `settlePick` auto-picks on the
wide pane once the defects feed has landed, so the pane shows a defect while the queue is
still out, the pager reads "1 / 1", then "1 / N" when the queue lands, and Next turns
from disabled to enabled. The auto-pick was ruled no defect (the lot 2 re-check).

**The cure.** **RULE.** The pager is a number that sums two reads: while `defectsUnread`
its text is empty with its place held, and Previous and Next take no action; after both
feeds it reads as today. The auto-pick stays.

**The cell.** U, `testRunReport.spec.ts`: the queue held, the defects answered with one
row: the pager text is empty and Next is disabled; the queue lands four rows: "1 / 5",
Next enabled. J, `report-switch.e2e.ts`: the Defects tab at 1440, the queue held, the
shot. **Mutant:** the pager reading the half-read list (the base).

## Item 5. A failed defects feed shows "none"

**The mechanism.** `fetchDefects`' catch (a non-400) sets `defectsReadFor` and clears
the rows and the total; `fetchRunSuggestions`' catch does the same. Both feeds then count
as read and empty, and the lane draws `defectsEmptyCopy`: "No defects in this test run",
"None of its failures is linked to a defect."

**The cure.** **RULE.** A failed feed is never an empty one. Each feed keeps its failure,
thrown, through `useErrorCopy` (as `resultsFailure` does). With no row landed the tab
shows the error state with Retry (`defectsLoadError`'s form, widened to the feeds);
Retry asks the feeds again. With rows landed they stay, and one note under the list
names the failure with Retry, as the registry's failed walk does. The empty copy stands
only when both feeds ANSWERED empty.

**The cell.** U, `testRunReport.spec.ts`: the defects feed answers 500 and the queue
empty: the error state with Retry and no "No defects in this test run"; Retry re-asks,
the rows land. The defects feed lands one row and the queue fails: the row stands, the
note with Retry, no "none". J, `report-switch.e2e.ts`: the Defects tab, `/defects`
answered 500, the shot. **Mutant:** the catch clearing to the empty state (the base).

## Item 6. Defects carries the search, filter and chips across a switch

**The mechanism.** `useDefectsRoute` seeds `chips`, `q`, `filter`, `cat`, `match`, the
sort and `groupBy` from the address once, at setup. `switchProject` (`App.vue`) pushes
the section route with an empty query; the view keeps its instance and reads the new
project (`watch(project)` to `load()`), so the refs stand and the new project is read
under a filter its address does not show. Every other list reads the address live and
loses its keys with the query.

**The cure.** **RULE.** The address is the truth of the list's keys at a switch as at a
load: when the project changes, `useDefectsRoute` re-seeds every list key from the
address (chips, search, filter, category, override, sort, grouping), before the new
project is read. The selection keys (`s`, `m`, `occ`, `sec`, the detail tab, `full`)
follow the route as today: the switch lands on the list. *Not taken*: the switcher
carrying the query. It would keep one list's keys against every other list's law, and a
detail route maps to its section first (`sectionRouteOf`).

**The cell.** U, `defectsRoute.spec.ts`: the registry at `?status=open&q=pay` answered;
the project switches: no chip pressed, the search empty, and the new project's read
carries neither key. J, `switch-answers.e2e.ts`: Defects at `?status=open&q=login` at
1440, the switch, the arrival shot. **Mutant:** the re-seed dropped (the base: the chip
stays pressed).

## Item 7. "Set as base" in defect mode

**The mechanism.** `CompareModeView`'s walk is asked by the watcher over `mode`, `caseId`,
the anchor document's id and `defectParam`; `setBase` writes `?base=` into the address,
which nothing watches. The rows read under the former base stay, `resolvedBase` names
the former base beside the new address, and a page still out (`loadMore`) lands through
`landWalk(env, true)`: no `resetWalk` raised `moreSeq`. `walkKey` already carries the
base.

**The cure.** **RULE.** The walk is keyed by its base: in defect mode the base of the
address is one of the watcher's keys. A new base resets the walk (`resetWalk`: the rows
go, the late page dies) and asks the new one; until it answers the rail shows its
loading state and the base trigger claims no base it has not read (today it would say
"oldest" over an explicit `?base=`, from an empty rail). After the answer
the envelope stays authoritative (M4).

**The cell.** U, `defectCompareGroups.spec.ts`: defect mode, page 1 with a next link,
`loadMore` held; `setBase` to another row: the new walk held, no former row, the
placeholder; the held page released: nothing lands; the new walk released: its rows and
its resolved base. J, `compare-base.e2e.ts` (new): the defect compare at 1440, the new
walk held, the arrival shot. **Mutant:** the base out of the watcher's keys (the base).

## Item 8. The registry's letter keys in the grace window

**The mechanism.** `TorFilter`'s `editing` is the input's focus, an open panel or an
open dialog; `onRootFocusout` calls `scheduleCollapse`, which clears the focus 160 ms
later (400 under a pointerdown in the bar: the pointer gap Safari needs); `watch(editing)`
copies it into the `filterEdit` store (`useFilterEditStore`, one flag, `editing`).
`RegistryLane`'s `overlayOpen` reads that flag, `DefectsView`'s passes it on, and
`installDefectsKeys` (`keymap.ts`) gates `j`, `k`, `x` and `X` on `!overlayOpen()`: a
letter in the window is dropped, not queued. Escape in the input blurs it
(`onInputKeydown`), so Escape then `j` at once loses the `j`.

**The cure.** **RULE.** The keys yield to the focus, never to the grace. The bar
publishes two facts: `editing`, with the grace, as today (`TestRunsView`'s `liveActive`
keeps it), and `held`: the focus within the bar, a panel or a dialog open, cleared the
moment the focus leaves. The store carries `held` beside `editing`; `overlayOpen` reads
`held`. The 160 ms collapse and the pointer guard stay as they are.

**The cells.** U, `torFilter.spec.ts`: the input focused, the focus leaves: `held` is
false at once while `editing` stands through the grace; U, the registry's keymap cell
(`defectsFrameV3.spec.ts`): Escape in the input, `j` at once moves the cursor.
J, `list-keys.e2e.ts`: `filterAtRest` and its two call sites go; the two cells press the
letter straight after the Tab walk and it acts (the J7 cure measured the base: 20 of 20
and 8 of 10 red, untraced); a third cell presses `j` at once after Escape (the J7
probe: dropped 10 of 10 at the base). **Mutant:** `overlayOpen` reading `editing` again.
`ds-defects-look.e2e.ts`'s refused-filter cell presses `j` then `x` after a blur and
asserts nothing is selected: after the cure it passes by its own truth (the refusal took
the rows), not by the drop; if it reds at the tip, the lane adds the wait the J7 review
named (Q2) and says so. The `journey-battery` requirement "A letter after a Tab walk
waits for the letters to be live" is REMOVED: its law is false after the cure.

## The lots

Six lots, each ten files or fewer outside `openspec/`, each whole without the next.
Lots 1 to 6 may all run at once: no two share a file, and each owns its own journey file
(A17 reads each landing's focused cells). Lot 3 is right without lot 1 (its cells stage
the wire) and lot 1 without lot 3 (the wire is right; the readers keep their pins).

| Lot | Items | Files |
|---|---|---|
| 1 | 1, the server | `internal/query/service.go` (`CaseHistory`); `internal/query/history_order_test.go` (new); `internal/server/openapi.go` and `api/openapi-v1.json` (the history endpoint's `order` parameter, undocumented today, gains its text) |
| 2 | 3, 4, 5 | `web/src/views/TestRunReportView.vue`; `web/src/components/defects/DefectView.vue` only if the pager's held form wants a prop; `web/tests/testRunReport.spec.ts`; `web/tests/journey/report-switch.e2e.ts` (new) |
| 3 | 1, the readers | `web/src/lib/lastRuns.ts`; `web/src/views/CaseDetailView.vue`; `web/src/components/report/ComposedResultDetail.vue`; `web/tests/lastRunsStrip.spec.ts`; `web/tests/caseDefectLinks.spec.ts`; `web/tests/composedResultDetail.spec.ts`; `web/tests/journey/attempt-order.e2e.ts` (new) |
| 4 | 2, 6 | `web/src/views/MilestonesView.vue`; `web/src/composables/useDefectsRoute.ts`; `web/src/views/DefectsView.vue` only if the re-seed is wired there; `web/tests/milestones.spec.ts`; `web/tests/defectsRoute.spec.ts`; `web/tests/journey/switch-answers.e2e.ts` (new) |
| 5 | 8 | `web/src/components/filter/TorFilter.vue`; `web/src/stores/filterEdit.ts`; `web/src/components/defects/RegistryLane.vue`; `web/tests/torFilter.spec.ts`; `web/tests/defectsFrameV3.spec.ts`; `web/tests/journey/list-keys.e2e.ts`; `web/tests/journey/ds-defects-look.e2e.ts` only if its refused-filter cell reds |
| 6 | 7 | `web/src/views/CompareModeView.vue`; `web/tests/defectCompareGroups.spec.ts`; `web/tests/journey/compare-base.e2e.ts` (new) |

Docs: lot 2 writes the report head's waiting state into `web/STYLEGUIDE.md`'s page
state ladder; lot 5 writes the filter bar's two facts into `web/styleguide/TorFilterBar.md`.

## The zone

| File | Lot | Shared with |
|---|---|---|
| `internal/query/service.go` | 1 | none in flight |
| `web/src/views/TestRunReportView.vue` | 2 | `improve-web-performance` lot 2, `fix-touch-floors` lot 2 (landed) |
| `web/src/components/report/ComposedResultDetail.vue`, `web/src/lib/lastRuns.ts` | 3 | the same two (landed) |
| `web/src/views/CaseDetailView.vue` | 3 | `improve-web-performance` lot 2, `fix-touch-floors` lot 3 (landed) |
| `web/src/views/MilestonesView.vue` | 4 | none known in flight; the master's zone map decides |
| `web/src/composables/useDefectsRoute.ts`, `web/src/views/DefectsView.vue` | 4 | the queued touch-floors follow-ups (`fix-touch-floors-defect-runs`): the master's zone map decides |
| `web/src/components/filter/TorFilter.vue` | 5 | `fix-filter-chip-touch` (queued): one lane holds it at a time |
| `web/src/components/defects/RegistryLane.vue` | 5 | `fix-touch-floors-defect-runs` (queued): the master's zone map decides |
| `web/src/views/CompareModeView.vue` | 6 | `fix-touch-floors` lot 2 (landed) |

A lot that finds its file held by a live lane stops and hands the conflict to the
master; it never edits past the zone.

## The acceptance

Per item: its cells red at the base on their own assertions and green at the lot's tip;
its mutants red, each restored to the tip's sum; the type check once before the handoff;
`dev lint` once at the end. Lot 1: `dev test CaseHistory internal/query` (focused) and
`dev build`. Every lot names the journey cells it added so the lander's committed-tree
check reads them under CI's sharding (the J7 lesson: a cell that depends on a world's
counts runs once in shards before the landing).

## Evidence (A18)

Every lot moves a cell through the server's data or inside a condition, so every lot
owes the cheap form: the arrival shot INSIDE the condition, taken by the lot's journey
cell before it asserts, the before at the change's base on `main` (`05ae312c`) and the
after at the lot's tip, by ONE committed recipe (the lot's own journey file), each
side's log naming its commit and every shot's sha256; the base's cell reds, so the shot
comes first. Lot 1 owes no shot of its own: lot 3's pair is the screen its data moves,
and the reviewer may build a server only for a side they doubt. The settled screens
(the case page, the report, the History tab, Milestones, Defects before any switch, the
defect compare) are shot settled on both sides and must be equal by sum, except lot 4's
Defects after a switch (item 6 moves that settled screen by design: the before shows a
pressed chip over an address without it, the after an unpressed one). Axe on every after
shot.

## Returned to the queue

- `fetchDefects` and `fetchRunSuggestions` raise no sequence on a run switch: a former
  run's late answer can land in the new run's first 250 ms, before the tab data asks
  again (the lot 2 review's line). Of this class and not in the brief's eight: the
  master rules whether lot 2 takes it (one line in the boot watcher: `dseq++`,
  `rsgseq++`, as the unmount already does).
- A live run's first failure shows "None of its failures is linked to a defect." for the
  moment before the feeds are asked (`defectsReadFor` set by the clean counters, the lot
  2 re-check's line): the same sentence as item 5, another trigger.

## Questions for the review

- **Q1.** The no-order default turns from the oldest attempt first to the newest (RULED:
  one law for every reader). Nothing in the repo reads the default. Keep, or leave the
  default and cure the named orders alone?
- **Q2.** Both halves of item 1 (the server's keys and the readers' rule), or the server
  alone? RULED: both; the readers' cells stage the wire and red without the rule.
- **Q3.** The case page's law opens the capability `web-ui-cases` (the brief's name);
  Milestones' law MODIFIES the shell requirement it extends rather than opening
  `web-ui-milestones` for one requirement. The reviewer may rule the other way; both are
  one fold.
- **Q4.** Item 7's capability is `web-ui-compare` (the brief listed none for it).
