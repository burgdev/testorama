# Design: fix-false-claims-rest

Measured on `main` `5b66828c`, 2027-01-01, on a binary built from it through the web slot (sha256
`f0a57af0…b0e6ba`): one server without sign-in, seeded worlds of its own, Chromium. The probes, logs
and shots are git-ignored in the spec's clone: `_work/tools/`, `_work/logs/`, `_work/shots/`. No cure
was built, so there is no "after" figure; each item has a red cell instead.

**The standing rule of the class**: a page states nothing it has not read (`web-ui-shell`).

## Item 1. The Overview's lifecycle

**Mechanism.** `DefectsView` names the lifecycle "closed" under the Closed chip without Open, else
"open". `overviewDefectRows` follows the chips instead, and no chip passes every defect.
`latestDefects` sorts and cuts; it does not filter.

**Measured** (`probe.log`, `probe2.log`), at 1440 and 390.

| World | Chip or term | Under "Latest open defects" |
|---|---|---|
| 2 open, 1 fixed | none | the fixed one first, then the two; "across 3 open defects" |
| 2 open, 1 fixed | Open | the two; "across 2 open defects" |
| 2 open, 1 fixed | a term that matches the fixed one alone | the fixed one; "across 1 open defect" |
| 25 open, 35 fixed | none | eight of eight are fixed; "showing the 8 most recent of 25 open defects" |

- **R1. The rows are the lifecycle's own.** The Overview's list, its plot and its caption take the
  defects of the lifecycle the pane names, whatever the chips: open ones with no chip, with Open, and
  with Open and Closed together. One value decides the title and the rows.

Refused: a title that follows the rows ("Latest defects"). The pane's promise to the triager is what
fires now, and its note and its empty sentence already speak of one lifecycle.

Under a term that matches closed defects alone the pane then reads "No open defect matches.", the
standing sentence, while the registry beside it lists the match. Both are true.

## Item 2. The set the plot counted

**Mechanism.** The caption counts `rows`. The bars sum `timelines`, which the view asks for the first
50 defects of the REGISTRY's rows, after every chip, Category and Override. The two sets differ.

**Measured** (`probe4.log`, `probe2.log`).

| Address | Timelines asked | A bar says | The caption says |
|---|---|---|---|
| no filter, 3 defects | 3 | 3× | across 3 open defects |
| a term matching one | 1 | 1× | across 1 open defect |
| `?cat=` holding one | 1 | 1× | across 3 open defects |

The third line is new: the record knew the term, not the category. R1 would add a fourth. In the
world of 25 open and 35 fixed, 50 timelines are asked and 35 go to fixed defects, so the plot would
count 15 open ones under "across 25 open defects".

- **R2. The caption counts the defects the shown bars were read for**, among the Overview's rows: the ids
  of the timeline read that answered, kept with its answer. A filter that changes moves the caption with
  the bars, never before them. All of them: "across 3 open defects". Some: "across 15 of 25 open defects". The sentence for more than 50
  ("the first 50 defects in the current sort") becomes that form: "across 50 of 55 open defects".
- **R3. Over rows read under a term the word "matching" stands before the lifecycle**: "across 1 matching open
  defect", "across 50 of 55 matching open defects". It is not `narrowed`, which stands from the moment
  the bar holds the term: it arrives with that read's rows and holds until a read without the term has
  painted.
- **R4. The bars' label names the same set**: "Occurrences in each of the 3 most recent runs that
  fired, across 1 matching open defect". "Total" leaves: no total was read. One function builds the
  set's words for both.

Cost: none on the wire. Refused: a second timeline request for the Overview's own rows. It would make
the plot fuller, not truer (see "Returned").

## Item 3. The small read of an empty run

**Mechanism.** `readMountBehind` reads `statistic.json` once an arrival, to meet a mount that refuses
the session. The mount answers 404 for a run with no result, and `readMount` swallows it.

**Measured** (`probe.log`, `probe4.log`). An empty run: one 404, one console error. A live run opened
empty, its first result posted: the page moves from Meta to Tests about 1.4 s later, the mount now
answers 200, and nobody asks it again.

- **R5. The read waits for a first result.** While `freshRunMeta` holds, no road reads the mount: not
  the arrival, not the switch, not the refused state's Retry. When the run's first result lands the
  read owed is made, once. The guard sits in `readMount`, the one place all three roads pass.
  `freshRunMeta` also falls when the reader switches to another run: that is no first result, and the
  other run's arrival makes its own one read.

The record proposed the skip alone and named its cost: a refused mount would go unseen on such a run.
Waiting removes that cost for one small read on a run that fills while it is open. A run whose own
read failed is not known to be empty, and is read as today.

## Item 4. A hidden run keeps its flag

**Mechanism.** The link of a run carries `?show=hidden` when the run is hidden. `TestRunsView` answers
the `open` event of its three hosts with a push that has no query.

**Measured** (`probe.log`, `probe2.log`, `probe3.log`), one hidden run under `?show=hidden`.

| Form | Link click | Enter, Space | A press on the row or card |
|---|---|---|---|
| flat, 1440 | kept | lost | lost |
| flat, 820 and 390 | kept (390) | lost (820 both, 390 Enter) | lost |
| grouped, 1440 | not run | kept | opens nothing: that row has no press of its own |
| grouped, 390 | not run | lost | lost |
| cards, 1440 | no link | lost (Enter) | lost |

"Lost" is always the same screen: "Test run not found. It may be deleted or hidden, or the link is
stale."

- **R6. Every press opens the address the run's link carries**: `?show=hidden` for a hidden run, no
  query for any other, one listed beside it under `?show=hidden` included. One function of
  `TestRunsView` answers all three hosts; it finds the run among the rows the view holds.

Refused: pushing the page's own `show`. It would put the flag on runs that are not hidden, and a row
would again open at two addresses. `RunListRow`'s other hosts list no hidden run and do not change.

## Items 5 and 6. The base the walk names

**Mechanism.** `case-runs` answers `base: {rid, resolved}`. Everything else about the base is looked
up among the rows read (`rowOf`, `caseNameAt`, `readRun`). When no row carries it, `statusOf` answers
"failed", `defectTransition` answers "still-failing", the name is left out, `dualRow` answers nothing
and `runOf` no run; `askBaseRun` then asks the occurrences for the default base alone. A base is on no
row read while its page is out, and for good when its test ran in 30 newer runs (the route's window)
or when it is an attempt the rail does not show.

**Measured** (`probe.log`, `probe3.log`), the same at 1440 and 390.

| Base | Trigger | Header | Diff | Side by side |
|---|---|---|---|---|
| default, page 2 held | "oldest default" | failed, "Still failing", the target's name alone | stands | "Select a test" |
| the same, page 2 in | its run, **no "default"** | failed, "Content changed", both names | stands | stands |
| default, broken, on no page | "oldest default" | **failed** → broken, "Still failing" | stands | "Select a test" |
| named, on no page | a bare "Base" | failed, "Still failing", the target's name alone | "a side could not be loaded" | "Select a test" |

The selected rail row says "changed" throughout, beside "Still failing".

- **R7. The field.** `base` keeps `rid` and `resolved` and gains `testrunId`, `runTitle`, `at`,
  `status`, `caseId` and `caseName`:

  ```json
  "base": { "rid": "res_…", "resolved": "oldest", "testrunId": "run_…", "runTitle": "nightly #21",
            "at": 1797724800000, "status": "broken", "caseId": "c…", "caseName": "shop.pay" }
  ```

  Each has the name and the meaning it has in `data`: `at` is the test run's creation, not the
  occurrence's; `status` is the named result's own; `caseName` falls back to the id as a group's does.
  They describe the RESOLVED base, on every page of the walk. A defect with no visible occurrence
  keeps `rid` "", and the six are empty ("" and 0).
- **R8. Nobody gains sight of anything.** The route keeps its gate and scope (`defects:read`), and the
  base is still an occurrence that is not hidden, in a run that is not hidden. Each value already
  stands in a row of the same route or in `occurrences`, under the same scope.
- **R9. The view reads the base from the answer.** For the base a loaded row wins, then the
  field: it is newer than any row an earlier walk read. So the status, the transition, both names, the test run of the trigger and of the
  document, and the Side by side column stand as soon as the walk answers. The duration still comes
  from the document. `askBaseRun`, its memory and the second read when a row lands retire.
- **R10. No status is invented.** `statusOf` answers "unknown" for a row nobody has read, not "failed".
- **R11. The base is page 1's.** A later page is asked with the base pinned, so it answers "explicit";
  the view takes neither the base nor its policy from it. The trigger keeps "default" and the menu's
  "Oldest occurrence" stays marked.
- **R12. The menu lists the base it names**, marked, in its place by date. If the run and test of the
  base already have an entry (another attempt), that entry is the marked one and no second is added.
  Without this, R9 would bring back the trigger that names a base its own menu lacks.

**This differs from the record on item 5**, which took the name and status from the base's document.
With the field the document is not needed: it comes one request later, so the header would still guess
in between, and in Side by side no column stands until the row does. If the owner refuses the field,
item 5 falls back to the document and item 6 returns to the queue.

It also cures the review's Q2: a named base on a later page no longer shows an error until that page
lands.

**The gates that move.**

| Gate | Moves? |
|---|---|
| OpenAPI golden (`TestOpenAPIGolden`): the `CaseRuns` schema and the route's words | yes: `api/openapi-v1.json` regenerated by `dev openapi`, and its docs copy `docs-site/static/openapi-specs/2026-11-09.json` recut, which the docs-match test pins |
| The API fixture gate (`TestAPIVersionFixtureGate`), the goldens under `testdata/apiversion/` | no: its scenario never asks `case-runs`. It runs as a guard, and a moved golden stops the lot |
| A dated version | none: in alpha a change lands in every version, no field gated (`api-platform`, "Fixture gate") |

- **R13. The route's `runs` parameter says 30**, the default it answers (measured: 30 rows a test);
  the text says 20. The document is regenerated in this lot anyway.

Cost: one base an answer, so nothing is read per row or per group, whatever the page holds. The status
is a column of the occurrence walk's own result row; the test run's title and creation join that walk,
where its hidden check already reads the run; the name is in the case list. No statement is added. No
migration. About 200 bytes an answer, one request fewer on a default base.

## Cells and mutants

Red at the lot's base, green at its tip; a guard is green on both. Homes are proposals (A4).

| Cell | Pins | Mutants that red it |
|---|---|---|
| C1 (unit, the view) | one open and one closed defect: no chip, Open, and both chips list the open one; Closed alone the closed one; the caption counts the same | M1: the rows follow the chips again |
| C2 (journey, 1440 and 390's sheet) | a fixed defect, seen last, no chip: not in the list; a term matching it alone: "No open defect matches." | M2: the list filtered, the plot's rows not (the caption counts 1 too many) |
| C3 (unit) | 55 open: "across 50 of 55 open defects"; a category holding 1 of 3: "across 1 of 3 open defects"; the category taken off with the new timeline read held: the same words until it answers | M3: the caption counts the rows; M23: the set taken when the read is asked |
| C4 (unit) | `matching`: "matching" in the caption and in the bars' label, one and many; without it the standing sentence, byte for byte | M4: the caption ignores `matching`; M5: the label ignores it |
| C4, in the view (unit) | a term committed, its read held: the caption and the bars' label keep the set without "matching", over the same bars; answered: "across 1 matching open defect" | M25: the view passes `narrowed` as `matching` |
| C5 (journey) | the empty run of `filter-and-tree-addresses.e2e.ts` with its exemption gone: no failed request | M6: the skip dropped |
| C6 (journey) | the same run's first result lands while it is open: one read of the mount, answered 200; a switch from an empty run to one with results: one read, of the second run's mount | M7: the read skipped for good; M8: one read a result; M24: a read at every fall of `freshRunMeta` |
| C7 (unit) | the refused state's Retry on an empty run reads no mount; on a run with results it does (guard) | M9: the guard in `readMountBehind` alone |
| C8 (journey, 1440, 820, 390) | a hidden run, flat: Enter, Space and the row's press end at the link's `href`, the run's name in the header | M10: the table's push bare |
| C9 (journey) | the same from the grouped narrow rows and from a card | M11: the grouped push bare; M12: the card's bare |
| C10 (journey) | a run that is not hidden, listed under `?show=hidden`: no query | M13: the page's `show` pushed |
| C11 (Go) | the base's six fields equal its row's; a base outside the window; an explicit base; a broken one; a default base that is an earlier attempt, its status unlike the last one's; a defect with no visible occurrence | M14: `at` from the occurrence; M15: the status of the pair's latest row |
| C12 (journey, J5 grown) | page 2 held: the header names both tests and says "Content changed", the trigger its run and "default"; no read of `occurrences` | M16: the field ignored |
| C13 (journey) | a named base older than its test's 30 runs: the diff stands, Side by side shows the base, no failed request | M17: the run read from the rows alone; M18: `dualRow` from the rows alone |
| C14 (unit) | the same base broken: the header says broken | M19: the "failed" fallback kept over the field |
| C15 (unit) | page 2 lands, answering "explicit": "default" stays, "Oldest occurrence" stays marked | M20: the policy taken from every page |
| C16 (unit) | the menu lists a base on no page, marked, by date; an attempt of a listed run adds no entry | M21: the menu of rows alone; M22: the entry always added |

**Pins that move.** `defectsPolish.spec.ts` ("across 3 open defects" over two open and one invalid: it
pins the false claim) by R1, to "across 2 open defects"; `defectsShellRedesign.spec.ts` ("the first 50
defects in the current sort") by R2;
`compare-base.e2e.ts` J5 (the occurrences read), J3's last leg (the pair of a named base now stands
before its page lands) and the head's words, by R9; in
`defectCompareGroups.spec.ts` the cell "a named base whose row the walk has not loaded": with the field
the trigger names the run, and still never "oldest". The set is the ids the
answered read asked for, not the keys of its answer: a stub that answers fewer ids stays as it is. A pin that moves for another reason goes to the
master.

**C8 and C9 do not use `clean`**: a hidden run's tree and mount answer 404 at the right address today
(see "Returned"). They assert the address and the header, and name that reason in a comment.

## Evidence (A18)

One committed recipe a lot, each side's log naming its commit and every shot's sha256, axe read.

| Lot | Form | Shots |
|---|---|---|
| 1 | cheap: the data moves the screen and two sentences; no markup, style or control moves | the Overview at 1440 and 390, light and dark: no chip with a fixed defect seen last; a term matching it alone; a term matching an open one |
| 2, item 4 | cheap: another screen is reached | on arrival at 1440 and 390, light: a hidden run opened by Enter flat, by the row's press, by a card |
| 2, item 3 | the code review alone: no pixel moves | the empty run's shot, identical by its sum |
| 3 | cheap: a state replaces a state; no style or control moves | at 1440 light and dark and 390 light, INSIDE the condition: the default base with page 2 held, the named base on no page, the broken base; each as Diff and as Side by side; the menu open |

No lot owes the full form. A lot that finds it must move markup or a style stops and owes it.

## The lots

| Lot | Items | Files | Count |
|---|---|---|---|
| 1 | 1, 2 | `DefectsView.vue`, `DefectsOverview.vue`; `defectsFactsFx.spec.ts`, `defectsShellRedesign.spec.ts`, `defectsRoute.spec.ts`, `defectsPolish.spec.ts`; `false-facts.e2e.ts` | 7 |
| 2 | 3, 4 | `TestRunReportView.vue`, `TestRunsView.vue`; `refusedSession.spec.ts` (C7); `filter-and-tree-addresses.e2e.ts`, `list-keys.e2e.ts` | 5 |
| 3 | 5, 6 | `internal/triage/case_runs.go`, `internal/server/routes_triage_views.go`, `internal/server/openapi.go`; `api/openapi-v1.json`, `docs-site/static/openapi-specs/2026-11-09.json`; `web/src/api/types.ts`, `CompareModeView.vue`; `it_defectview_d0_test.go`, `defectCompareGroups.spec.ts`, `compare-base.e2e.ts` | 10; an eleventh is allowed, `internal/triage/pattern_preview_test.go`, if C11's retried base is staged there |

**Order.** The zones are disjoint, so any two or all three may run at once; no other change is open
in `openspec/changes/` at the base. Lot 3 waits for the owner's answer; lots 1 and 2 do not. Inside
lot 3 the server comes first. R1 and R2 land together: R1 alone makes the caption falser.

**Costs.** One build a lot (A9). Lot 3 alone owes `dev build`, `dev openapi` and a focused Go run.
Reviews: a code review a lot; the cheap UI form for lot 1, item 4 and lot 3.

## Returned

| To | What | Measured |
|---|---|---|
| the queue, P2, this class | A hidden run at its RIGHT address reads "no such test run: run_…" in its own tree, under its own header. `handleResultsTree` does not read `show`, which the client sends; the report's document and its mount answer 404 too | `probe2.log`, `i4-hidden-right-address.png`. A parameter on a route: the owner's |
| the queue, P2 | Page 2 of a walk answers 400 `bad-cursor` when the default base's test run was retried: the default is the oldest ATTEMPT, the next link pins it by name, and by name it resolves to the pair's last one, so the cursor's fingerprint differs | `wire.log`, `wire2.log`, at `limit=1`; the page's own limit needs more than 50 tests |
| the queue, P3 | The Overview's plot shares the registry's 50 timelines, so closed defects sorted first take places from open ones. True after R2, thinner than it could be | `probe2.log` |
| the queue, P2, this class | Swap with a base on no page: the old base becomes the target, no rail row holds it, and the view compares the default target instead, without a word | by reading (`swap`, `targetRid`); older than this change, which makes such a base stand |
| the queue, P3, this class | The tag menu of a run with no result says "The tags did not load": its index has the mount's same 404 | by reading (`stOK`, `fetchSearchIndex`) |

## The owner's question

Q-O1 is asked in `proposal.md`. What each answer does to lot 3:

- **Yes**: as written here.
- **Yes, without `runTitle`**: the field is struck from R7, the `api-query` delta and Q-O1's list, and
  "six" reads "five" wherever the fields are counted.
- **No**: item 6 returns to the queue, and lot 3 comes back for a short spec round as the web half of
  item 5: the base from its document, with R10 and R11, and no status, name or transition of the base
  in the header until that document lands.

## Unsure of

- **U1. No cure was built**, so the after side of every item rests on reading.
- **U2. The refused mount on a run that fills** (R5) was not staged: the run filling and the mount then
  answering 200 were.
- **U3. The `grouped` forms' link click** was not pressed; the `href` carries the flag in the code and
  Enter on it does in the browser.
- **U4. An attempt the rail does not show** as base (R12's second half) was seen on the wire, not on a
  page: in the seeded world the default attempt happened to be the row shown.
- **U5. Postgres** was not run. R7 needs plain columns and one join by primary key.
- **U6. `RUN-…` in the trigger at 390** is as wide as the base on page 1 makes it today. The older
  overflow of the base menu at 390 is not touched.
