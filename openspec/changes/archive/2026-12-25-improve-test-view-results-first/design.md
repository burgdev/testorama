# Design: results first, then metadata

THE OWNER'S ORDER (2026-12-25, verbatim): "Also compare report with allure
report, especially steps and attachments. Move meta data (tags, descriptions,
..) into its own tab. First test results, then meta .."

The judge of every ruling below is its last sentence: "First test results, then
meta". The comparison is the table in `parity.md`; its rows on steps and
attachments are in B's. Code is cited by symbol.

## 0. The surface, and what was measured

One component shows a test's result everywhere: `ComposedResultDetail.vue`. The
report's right pane, the full-size dialog, the external page, the report's
compare view and the side-by-side comparison all mount it, so they all change.
`CaseDetailView.vue` is another page: the test case across runs (R13).

Measured on the seeded failed test (`parity.md` says what it holds), the
distance in pixels from the top of the window to the top of the element:

| | today, 1440x1000 | after, simulated | today, 390x844 | after, simulated |
|---|---|---|---|---|
| Test body | 1128 | 474 | 1262 | 433 |
| the failing step | 1487 | 689 | 1599 | 634 |

"After, simulated" is the live page with the moved blocks hidden and the passed
root closed; it is an estimate, and the evidence pair replaces it. Today both
rows are below the first screen at both widths. After, both are on it.
That closed root is B's change, not this one's.

Eight defects were found on the way, each reproduced on the running page.
These two are cured here; the other six are in the steps and the attachments,
and B's `design.md` lists them:

| # | defect | cured by |
|---|---|---|
| F3 | the tab strip claims the tab role and answers no arrow key; every tab is a tab stop | R12 |
| F6 | `?tab=` follows the reader to the next test, against the ruling recorded in the code | R1 |

## 1. The tabs

**R1. Eight tabs, results first.** Results, Metadata, Defects, History, Matrix,
Retries, Metrics, Attachments. Keys: `results`, `metadata`, the others as today.

- Why "Results" and not "Summary" or "Overview": the owner's own word, and the
  tab now holds the outcome alone.
- Why "Metadata" and not "Meta": the report's left pane already has a tab named
  Meta, about the run. Two tabs of one name on one screen would be a riddle.
- Why Metadata is second: "First test results, then meta". At 390 the strip is
  wider than the pane (790 in 358, measured), and a tab at the end would be out
  of sight. The cost: Defects moves from second to third (confirmed by the
  master).
- `?tab=summary` in an old link reads as the default, because an unknown key
  does. No alias is needed.
- `?tab=` belongs to its test (F6). The writers that select another test drop
  it; a URL that carries both is honoured, so shared links and Back work.
- In the side-by-side comparison two details share one URL, and today a tab
  opened in one opens in the other. There the tab is each detail's own; the
  host (`DualReport.vue`) says so by one prop, which part B reads for the step
  link too. The URL's `tab` stays the way back's.

**R12. The strip is the shared one.** `PaneTabStrip.vue` replaces the hand-made
strip. It already has the arrow keys, Home, End and the scroll fades. It gains
four things: a disabled tab that the keys skip, with its reason in the title ("No
parameter variants", kept), ids per instance (two details stand on the compare
page), the link between a tab and its panel, and the open tab scrolled into view. The test
ids `detail-tab-<key>` and `detail-panel-<key>` stay.

- Selection follows focus, as in the strip's two other hosts. The cost is a
  read when the focus crosses a tab that loads on its first visit.
- The 44px coarse floor and the scroll to the open tab live in the shared
  strip, so the report's run tabs and the test case page's tabs get them
  too: ruled, one law for tabs.
- The report steps tests with the same arrows. Its handler already ignores keys
  pressed inside a tab list, so nothing changes there.

THE INVENTORY. Nothing is lost:

| Today | After |
|---|---|
| "Last N runs" strip, above the header | History, top |
| full name row with its copy control, header | stays; also in Metadata, Identity |
| name, status, previous statuses, severity, flaky, duration, header | stay |
| pager of the compare host, in the full name row | stays |
| error block | Results, first |
| tags (5, then more) | Metadata, first, whole |
| Parameters | Results, after the stages |
| Labels (8, then more) | Metadata, whole |
| Links (8, then more) | Metadata, whole |
| Environment | Metadata, last |
| Set up, Test body, Tear down | Results, after the error |
| description, where the document has one | Metadata, second |
| Defects, History, Matrix, Retries, Metrics | their tabs, unchanged inside |
| Attachments | its tab, unchanged here; B gives it its order and headings |

## 2. The Results tab

**R2. Error, stages, parameters.** The header gives the verdict; then why (the
message and the trace); then where (the steps); then with which inputs.

- Why parameters come after the steps, although Allure has them first: they are
  inputs, not outcome, and three rows of them would push the first step down.
  They are still results, not metadata: they say which variant this result
  is. The brief lists them in this order, after the steps.
- The error stands twice, on top and as the body's last row, as in Allure and
  as the landed requirement says. The top answers "why", the row "after what".

**R4. The strip of the last runs moves into History.** Why: it says how earlier
runs went, and it stood above this run's verdict. The header keeps its six
status dots, so the short form of the same fact stays on every tab. History and
Retries stay tabs of their own: they are other results, not this one's.

## 3 and 4. The steps and the attachments

In `improve-test-view-steps-attachments`, which lands after this change.

## 5. The Metadata tab

**R6. Everything that describes the test, whole, in a fixed order.** Tags,
Description, Labels, Links, Identity, Environment.

- Why no show-more: the caps protected the steps below them. Nothing is below.
- Why severity, owner and layer lead the labels: who cares, how much, and at
  which level; then what it covers (epic, feature, story); then where it lives
  (suites). Allure keeps the arrival order, which differs per adapter.
- Severity stays in the header too: it weighs the verdict.
- Why Identity is late although the full name is what one copies: it has a copy
  control and is short to find; tags and description are what one reads.
- Hidden label kinds stay hidden, and the tag and label popups keep their law.

**R5. The full name stays in the header, and Metadata shows it too.** The brief
lists it as metadata; an earlier ruling of the owner put the copyable full name
in the header, as in Allure, and it stands until the owner says otherwise (the
master's ruling). Identity repeats it, so that the tab is whole. The simulated
distances of section 0 hid this row; the evidence pair measures with it.

THE DESCRIPTION. The document carries none today, so the detail has never shown
one. The test case has one, synced from its latest result. The tab reads it on
its first visit and marks it "From the test case", since it may come from a
newer run than the one on screen. When the server sends the result's own, that
wins and the read is not made.

## 6. The test case page

**R13. The same law, one page further.** The description card (with its promoted
labels) moves from the top of Test runs into a Metadata tab, second. Why it is
in this change: the owner wrote "descriptions", the brief names this view, and
two test pages with opposite orders would be worse than one. Links and
Requirements stay tabs: they are lists one works in, not description. If the
master wants the change smaller, this is the part that can leave alone.

## 7. The phone (390)

- The strip scrolls inside itself with its fades, and the open tab is scrolled
  into view on arrival. Two tabs, Results and Metadata, are visible without a
  scroll.
- Long messages wrap in the error block. Full names wrap at any character, and
  key and value stack in one column (`MetadataSection.vue` does this already).
- Only the two house breakpoints are used.
- Targets are 44px on coarse pointers, measured where a tap lands. The paint
  keeps its mouse size; a section header, a stacked row that is a control,
  takes the box floor. The floor lives in `MetadataSection.vue`, so the run
  view's Meta pane gets it too: ruled, one floor wherever the component stands.
- The floor of a section's header and of its values lives in
  `MetadataSection.vue`, which the run view's Meta pane mounts too, so that
  pane takes it as well: ruled, one law for the component.

## 8. Size, and the split

By the file lists in the two changes' `tasks.md`, 46 files outside `openspec/`, over the brief's
thirty. TWO CHANGES, each landing alone, A first:

| | A: `improve-test-view-results-first` | B: `improve-test-view-steps-attachments` |
|---|---|---|
| holds | R1, R2, R4, R5, R6, R12, R13 | R3, R7, R8, R9, R10, R11 |
| cures | F3, F6 | F1, F2, F4, F5, F7, F8 |
| files | 30 | 22 (6 of them also in A) |
| requirements | 3 MODIFIED, 3 ADDED | 2 MODIFIED, 5 ADDED |

A is the owner's sentence on its own. No requirement belongs to both, so the
split moves whole blocks. After A alone the app is truthful: the steps behave
as they do today, and their old requirements still describe them. Both touch
`ComposedResultDetail.vue`, so they cannot run side by side.

## 9. Returned to the queue

Not in this change; named so that nobody finds it missing by surprise.

1. SERVER, the document (`synthesize.go`): the error of a body step; the
   result's own description, precondition and expected result; expected and
   actual values of an error; which attachments are the result's own, in their
   order; the real environment.

## 10. The evidence (A18, the full form)

One journey file shoots both sides: `web/tests/journey/test-view-results-first.e2e.ts`,
on a new seeded fixture, `journey-testview`, of the kind measured in section 0.
The before is built at the change's base on `main`, the after at the tip. The
shots are taken before the assertions, each named with the commit and its
sha256 in a manifest; each cell asserts the tab it reached.

| Cell | Shows | Sizes and themes |
|---|---|---|
| `results-first` | the failed test on arrival | 1440 and 390, light and dark |
| `metadata-tab` | Metadata; on the before side, the top of Summary | 1440 and 390, light and dark |
| `tab-keys` | the strip after Right, over a disabled tab | 1440, light |
| `history-strip` | History with the strip | 1440 and 390, light |
| `case-metadata` | the test case page, both tabs | 1440 and 390, light and dark |

A pair with Allure on the same run goes beside `results-first`, through
`parity-capture.mjs`.
