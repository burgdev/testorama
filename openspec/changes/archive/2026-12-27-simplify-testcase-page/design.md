# Design: simplify-testcase-page

Basis: DESIGN.md "Detail" (sections, a card only where the section is a unit),
STYLEGUIDE "A11y floors", hard rule 7 (the id display law), the landed test view
(results first, metadata second), and the requirement "Per-run history collapse"
of `web-ui-reports`.

Allure parity (hard rule 6): this page has no vendored counterpart. The vendored
report knows one run, and its History tab stands inside a test; a page of one case
across runs is Testorama's own. No parity surface moves.

The owner's rulings that stand: the case's attach acts on the latest failure and
names its run (`fix-caseview-verb`); the full name stays in the header; the retries
stay reachable in place ("it should be possible to collapse out the retries, they
might be sometimes from interest", 2026-11-13).

## The measured state

Base `4dda5125`, the seeded journey world plus three cases made for this look: 14
runs with 16 attempts, a linked defect and two comments; one failing run; a case
whose run was removed. Uploads land in one minute, so the shots answer the history
with each run's start as its date. "After" is the base's page edited in the
browser, not an implementation; it keeps the mono run names and the 40 % message.

### Where the first run stands (the top of the first row, px)

| Case | 1440 before | 1440 after | 390 before | 390 after |
|---|---|---|---|---|
| 14 runs, a defect linked | 680 | 492 | 843 | 655 |
| 3 runs, an old failure | 669 | 464 | 723 | 478 |
| 1 failing run | 669 | 373 | 746 | 410 |
| 1 passing run | 563 | 285 | 600 | 299 |

Whole rows on the first screen for the 14 runs: 6 to 11 at 1440, 0 to 3 at 390 (the
bottom bar starts at 791).

### What the page repeats

| Fact | Where it stands today |
|---|---|
| The runs themselves | the strip, the dots, the list |
| Their number | the header's facts, the tab, "Runs over time", "History": 16; the strip: 14 |
| "oldest to newest" | the strip, the dots' aside |
| The failure's run, with no defect | the heading, and again in the sentence under it |
| "nothing here" | five times on a case without runs |

The server's own count for that case, `runs`, is 14, and the Test cases list beside
the page says 14. The page counts the attempts it has read, at most 100, so a case
with more reads "100 runs".

### How late the case is named

`loadAll` asks in three steps: the history with the mutes, then the comment count,
then the case. With each read held back 300 ms at 390, the raw id stands as the h1
from 1056 to 1673 ms. Locally it stands for 41 ms.

### Under axe

Read in light on every tab, in dark on Test runs. No serious finding on Test runs,
Metadata, Activity, Links, Requirements or Metrics. Comments has one critical: `label` on the editor's file input. One moderate stays,
`heading-order`: h1, then `TorSection`'s h3 (see "Left").

## Rulings

**R1. One history.** The section is `TorSection` "Runs", plain. The strip is its
first child, the list its second. The "Runs over time" card and its styles go.

- *Why the dots go and not the strip*: a strip cell links to its run, shows its
  status as a shape and carries a date; a dot is a colour with a tooltip that a
  finger cannot open.
- *Lost*: the spacing by time, and the picture of up to 100 attempts in one line.
  Nothing replaces them: the Metrics tab has such a line, but only for a case with
  metrics.
- *Why "Runs" and not "History"*: it stands under the tab "Test runs"; the review's
  word.
- *Why plain*: the list is the tab's subject, not a unit beside others. Two frames
  leave the page.

`runStripPoints` stays: `MetricHistoryPanel` reads it.

**R2. One count, of runs.** One computed number. Where the page has read every attempt
the history has (its `page.total` is not over the rows read), it is the runs grouped
from those rows. Where it has not, it is the case's `runs` from the server, or the
grouped number where that is larger or the case's read failed. The tab's badge and
the heading's badge read it.

- *Why the rows decide when they are all there*: `runs` is the maintained aggregate.
  It trails a live run, and it outlives its rows: retention removes runs without
  recounting. Taken first, it would badge an emptied case "14" over "No runs to
  show", and say "The newest 3 of 14 runs" where only 3 are left.

- *The header's fact goes*: the badge stands under it on every tab.
- *Why both badges stay*: the tab's is the strip grammar of every detail; the
  heading's is the review's cure.
- *A case with more than the page reads*: the page asks for 100 attempts. A line
  under the list says "The newest 80 of 240 runs." *Not added*: a way to load more.
  Today the cut is silent; saying it is this change, lifting it is another.

**R3. One row per run.** The owner ruled this for the report's History tab, and the
case page was never brought along. The row shows the run's latest attempt; "×2"
opens the earlier ones in place, closed by default. "superseded" and "retry" go: the
opened attempts stand under their run, and that says both.

- *The same pick as the strip*: `lastRunCells` takes the latest by start time, then
  by sequence. The list groups through the same function in `lib/lastRuns`, so the
  strip and the list cannot disagree about a run.
- *The failure of a flake stays findable*: the block above names the run of the
  latest failure even where that run passed on retry; its row carries "×2".
- *The toggle's words*: its name starts with "×2" (label in name, the landed law),
  then "Show 1 earlier attempt" or "Hide 1 earlier attempt", with a right plural.

**R4. The strip starts at two runs and its labels are whole.**

- From two runs up on this page; with one, the row says everything the cell does.
  The host decides, so the result view keeps its own behaviour (see "Left").
- "Last 10 runs" stays as the strip's label: it says the cells are a window. Its
  count line shrinks to "oldest to newest" here, by a prop of `LastRunsStrip`: the
  heading above has the count. The result view keeps its count line.
- The first cell of a day reads the day, "Dec 17"; the next ones of that day read
  the time, "21:37". Today the first reads "Dec 17, 00:44", which needs 85 px in a
  72 px label and is cut every time, in both hosts. *Lost*: the first run's time is
  no longer (half) visible; the tooltip, the accessible name and the list have it.
- *Why not a wider cell*: 85 px drops a cell at 390 (four to three).
- Two runs in one minute keep the landed tail ("#9 · 21:04"). That one may still be
  cut; the law is for the day and the time.

**R5. The defect line.** At zero: the heading "Latest failure in err-lane#1", the
line "No defect linked yet.", the verb "Attach a defect". The sentence no longer
repeats the run, and "Automatic matching picks one primary; attach evidence by hand
beside it." leaves this page: it explains the machine, and the verb's tooltip
says what a hand-made link does (its "another" follows the verb's word).

- *It stays above the runs*: "is this failure known?" is the triager's first
  question here, and below up to 100 rows nobody would find it. At zero it takes
  72 px where it took 90 at 1440 and 129 at 390.
- Until the links have answered, and where their read failed, the verb reads "Attach a
  defect": it claims no link the page has not read.
- The verb changes on the result's Defects tab too: it is one button. That tab's
  sentence and its second line stay.

**R6. No runs, once.** `TorEmptyState`: "No runs to show", "Its runs were removed or
are hidden. A new result brings the history back." A case row is made only when a
result arrives (`ingest`), so "none yet" would be false. The header drops p50 and
p95: "0ms" is not a measurement. "first seen" and the name stay.

**R7. The name first.** The case joins the history and the mutes in one
`Promise.allSettled`; the comment count is asked beside them and waited for by
nobody. The header is drawn when the three have answered: at 300 ms a read, about
0.6 s sooner than today, and it does not change under the reader. The title falls
back to the newest result's name, then to the short id. The id among the facts
(`identityItem` before the detail) goes: the id chip has it. Where the case's read
failed, the identity is the newest result's full name: the last fact is set as code,
and a mute's reason must not be it.

While they are asked the skeleton stands: no h1, and the tab's title reads the short
id (`cited` in `lib/pageTitle`). A move to another case in place (a case link in a
comment: the route's component stays) is a first paint too. Today it draws the last
case's name beside the next case's id until the history answers. A second read of
the same case (after a mute, a hide) keeps the page drawn.

The id chip, the page title (`add-page-titles`) and the 404 state are unchanged: a
history that fails is still the page's error.

**R8. The row under a finger, and what gives way.** On a coarse pointer a row is
44 px or more, an opened attempt's too, and its link and toggle wear `.tor-hit`;
today a link is 21 px high in a 36 px row. The cut of a long name stands on a span
inside the link: a link that clips itself (`.ttestrun` today) clips its hit area too. The attach verb wears it too (24 px today). The strip's cells are 76 by
48 already.

- *What gives way*: the message takes the room that is left and is cut first; the
  name is cut only when it alone is too long. Today at 390 a retried run reads "nig…"
  beside a badge, and a message stops at 40 % with room beside it.
- *The face*: a run's name is a name, not code. It reads `--tor-font-ui`
  (`'IBM Plex Sans', ui-sans-serif, system-ui, sans-serif`), as the review's "Type"
  line asks. The full name in the header stays `--tor-font-mono` (`'JetBrains Mono',
  ui-monospace, SFMono-Regular, Menlo, monospace`).

**R9. The file input.** Named "Attach files" and out of the Tab order, the form the
settings import input landed with ("The import file input is named and leaves the Tab
order"). It stands only where Attach does: today the description editor, which takes
no files, draws the input too, and a name there would offer a screen reader a picker
the page does not have. It moves no pixel and cures every mount of
`TorMarkdownEditor`.

## Contrast

The strip leaves its card, so its text now stands on the page (`--color-bg-canvas`)
or, in the split's pane, on `--color-bg-primary`. Read from the rendered page:

| Ink | Canvas, light | Canvas, dark | Pane, light | Pane, dark |
|---|---|---|---|---|
| `--color-text-primary` (names) | 14.13 | 15.84 | 15.66 | 14.87 |
| `--color-text-secondary` (labels, times) | 6.97 | 10.21 | 7.72 | 9.59 |
| `--color-text-muted` (messages, "Last 10 runs") | 5.19 | 8.22 | 5.75 | 7.72 |
| `--color-status-passed-text` | 5.37 | 13.61 | 5.95 | 12.77 |
| `--color-status-failed-text` | 5.82 | 10.36 | 6.45 | 9.73 |
| `--color-status-broken-text` | 5.52 | 7.36 | 6.12 | 6.91 |
| `--color-status-skipped-text` | 5.09 | 11.35 | 5.64 | 10.66 |
| `--color-status-unknown-text` | 5.91 | 11.79 | 6.55 | 11.07 |

All above 4.5. No status stands by colour alone: the row has the word, the cell the
shape.

## Zone

| File | Change |
|---|---|
| `web/src/views/CaseDetailView.vue` | R1, R2, R3, R4 (from two runs), R6, R7, R8 |
| `web/src/components/analytics/LastRunsStrip.vue` | R4, the count line's prop |
| `web/src/lib/lastRuns.ts` | R3's grouping, R4's labels |
| `web/src/components/defects/ResultDefectLinks.vue` | R5, R8's verb |
| `web/src/components/markdown/TorMarkdownEditor.vue` | R9 |
| `docs-site/docs/guides/testcases.md` | "History" (it promises status chips this page does not have) |
| `web/tests/journey/testcase-page.e2e.ts` | new: the cells and the pair |
| `web/tests/caseDefectLinks.spec.ts` | the view's unit pins; R5's sentence re-pinned |
| `web/tests/lastRunsStrip.spec.ts` | R3's and R4's pins; the day and time labels re-pinned |
| `web/tests/defectsCustomPatterns.spec.ts` | R5's scoped sentence re-pinned |
| `web/tests/intentTokenMigration.spec.ts` | R1: the three `.run-dot` entries leave `STATUS_TRUE` (its dead-entry cell reds while they stand) |
| `web/styleguide/TorSection.md` | R1: its example names this page's sections |

Not touched: `TorSection`, `TorDetailHeader`, `ComposedResultDetail`, `CasesView`,
`CaseCommentsPanel`, `CaseMembersPanel`, `styles/`. The testids `case-history` and
`case-lastruns` keep their names: a journey, a unit spec and the docs shot read the
first.

**In flight**: `simplify-phone-lists` holds `CasesView` and the lists;
`improve-web-performance` the report's tree; `refine-control-look` the shared control
styles. None shares a file with this one, so it can start now. The buttons' look in
this change's shots moves when `refine-control-look` lands; whichever is second
shoots again. `fix-touch-floors` comes after: it finds the attach verb done here, and
keeps the comment, member, edit and detach controls.

## Size

A20 asks for at most ten files outside `openspec/`, no migration, route, response
field, permission or storage format, no security surface, no new screen or control,
and an acceptance of one page. **It does not fit, by its count alone**: twelve files
(five product, two guides, five tests). None of the exclusions applies: the "×2"
toggle is History's. The change takes the full road: this spec has its own review,
then come one implementation, one code review and one UI review. Twelve is under
thirty, so it lands whole.

## Acceptance

| Pin | Reds when |
|---|---|
| P1. 14 runs, 16 attempts, 1440 and 390, both themes: one "Runs" heading, the strip before the first row, no "Runs over time", no "History" heading, no dot | the dot card returns; the list leaves the section |
| P2. The first row's top is at most 500 at 1440 and 670 at 390 on that case | the strip keeps its frame; the count line returns above it |
| P3. The tab's badge and the heading's read 14; the facts hold no "runs"; 1 of 1 reads 1 | the attempts are counted; the badge reads the rows' length |
| P4. `page.total` over the rows read, the case's `runs` 240, 80 grouped: 240 twice, and the line; the case's read failed: the grouped number, no line; every attempt read, 3 grouped and `runs` 14: 3 twice, no line | the read rows always decide; the aggregate always decides; the line stands at equal numbers |
| P5. One row per run, 14; the row's status equals its strip cell's for a run whose wire order and start order differ | the first row of the wire is taken |
| P6. No earlier attempt is drawn at first; "×2" opens the failed attempt under its row with its message, its link names that attempt's id, `aria-expanded` follows, the name starts with "×2"; again closes | the attempts stand open at first; the earlier attempts are dropped; the sentence alone is the name |
| P7. One run: a row and no strip; two runs: the strip | the strip stands always |
| P8. The strip here: "Last 10 runs", "oldest to newest", no "of 14"; on the result's History tab the count line stands | the prop is ignored; it is the default |
| P9. Ten runs on ten days, and three on one day after another: every label is whole (its scroll width is not over its client width) in both hosts; each accessible name starts with the label and holds the time | the day and time return in one label |
| P10. At zero defects: R5's three texts, on the page and the verb on the result's Defects tab; with one: "Attach another defect"; the links' read held or failed: "Attach a defect" and no "No defect linked yet."; the confirm still names the run | the verb is one string; the sentence stands before the answer; the run leaves the confirm |
| P11. A case without runs whose `runs` still reads 14: one empty state, no strip, no count on the tab or the heading, no p50 or p95 | the strip's "No history yet." returns; the aggregate feeds a badge |
| P12. Each read held back 300 ms: no h1 while they are held, and `document.title` holds no full id; the first h1 drawn is the name; the full id is never in the header's text. The address moved to a second case, its reads held: no header, and not the first case's name; the same case read again: the header stays | the case is asked after the history; the header is drawn on a kept history; every read blanks the page |
| P13. The case's read fails: the newest result's name; the mutes' read fails: the landed note; the comments' read held for ever: the page stands | one failure blanks the page; the comment count is awaited |
| P14. 390, coarse, one "×2" open: each run link, attempt link, toggle and attach verb 44 px or more by `elementFromPoint`, none over another; "nightly#209" whole beside "×2" and a long message | `.tor-hit` goes; the link clips its own hit area; the row stays 36 px; the message keeps its width |
| P15. axe on Comments and on the open description editor: no `label`; Tab from Attach passes the input by; Attach opens the picker; the description editor holds no file input | the name goes; the `tabindex` goes; the input ignores `canAttach` |
| P16. `?show=hidden` rides every row's link and every opened attempt's (the query-keep law) | an attempt's link drops the query |
| P17. A row's and an opened attempt's age: the title is the attempt's absolute date and time, and its text holds it | either title goes; either hidden text goes |
| P18. The case's read fails on a muted case: the last fact is the newest result's full name | the fallback goes; the mute's reason is last |

P1, P2, P9, P12, P14 and P15 are journey cells: they need a layout, a line or axe.
P3 to P8, P10, P11, P13 and P16 to P18 are unit cells. The seed has no such history: the
journey file makes its cases in a project of its own, and answers the history with
the runs' start as their date, or all labels fall on one day.

`web-performance.e2e.ts` opens this page and allows two data requests before the
first paint: it is run once, unchanged. R7's third read leaves at the moment the
history and the mutes leave today, so it must not count there.

## The evidence pair

The full form of A18: controls and layout move. `testcase-page.e2e.ts` runs unchanged
on a build of the base and of the tip, each shot BEFORE its assertion; each side's
manifest names its commit and every shot's sha256.

| State | Widths | Theme |
|---|---|---|
| 14 runs, a defect linked; and with one "×2" open | 1440, 390 | light, dark |
| 3 runs | 1440, 390 | light |
| 1 failing run, no defect | 1440, 390 | light; dark at 390 |
| No runs | 1440, 390 | light |
| The 14 runs in the split's right pane | 1440 | light, dark |
| The first paint with the reads held back | 390 | light |
| The result's History tab (labels) and Defects tab (verb) | 1440, 390 | light |

The base has no "×2": its picture is the page as it stands. The look this spec stands
on is not that evidence; it is under `~/.tmp-ci/testcasepage-spec-logs/shots/`
(`before/`, `mock/`, `manifest.sha256`).

## The findings, item by item

| Finding | Ruling |
|---|---|
| UX17: three histories, two counts | R1, R2, R3 |
| UX17: "Last N runs" from two runs up | R4 |
| UX17: "Attach a defect" at zero | R5 |
| UX17: an empty Description card first | landed (`improve-test-view-results-first`) |
| The advisor: hide the strip at one run | R4, on this page |
| UX32: Attach 24 | R8. Edit 28, comment and Add member 28: `fix-touch-floors` |
| UX33: the file input | R9 |
| The people picker for members | queued, not here |

## Left

- **"Last 1 runs" on the result's History tab**: the strip there marks the viewed run,
  so hiding it is that view's ruling.
- **`heading-order` (moderate)**: `TorSection` is an h3 under this page's h1. The cure
  is a level on the primitive, for every Detail.
- **"Show this testrun's 1 earlier attempts"** on the result's History: its plural.
- **Loading past 100 attempts** (R2).
- **The status chip's own line at 390**, set in by 8 px after a wrapped title:
  `TorDetailHeader`'s.

## The questions, ruled (the master, in the spec's review)

- **Q1.** "×2" is History's control under the owner's ruling of 2026-11-13, not a new
  one. P6 is of the family of History's own cells ("fix-history-matrix" in
  `composedResultDetail.spec.ts`, C2 in `resultViewA11y.spec.ts`) and pins what they
  pin.
- **Q2.** The defect block stays above the runs, for a passing latest run too: what
  needs the reader comes first.
- **Q3.** The new labels hold on the result view too: one component,
  `LastRunsStrip`, draws both. Green there and unchanged: `resultViewA11y.spec.ts`,
  `backContract.spec.ts`, the journeys `history` and `test-view-results-first`. No
  committed visual baseline draws the strip: the `report` and `report-live` pairs of
  `keyViews.vis.ts` stand on a report with no test open, so all four stay green and
  none is shot again.
- **Q4.** The header waits for the three reads: facts that do not move the page. The
  raw id is never the title while it waits (P12).
