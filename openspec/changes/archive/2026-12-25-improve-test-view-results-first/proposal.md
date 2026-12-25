# Proposal: improve-test-view-results-first

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Also compare report with allure
report, especially steps and attachments. Move meta data (tags, descriptions,
..) into its own tab. First test results, then meta .."

Today a failed test opens with its metadata. Between the error and the steps
stand tags, parameters, labels, links and the environment; above the verdict
stands the strip of the last runs. Measured on one seeded
failed test, the step that failed starts 1487px down a 1000px window, and 1599px
down a phone's 844px. With the metadata gone it is on the first screen of both
(689 and 634, simulated, with the passed root step closed as B closes it).

The comparison with Allure (`parity.md`, and B's) found eight defects in our
steps, attachments and tabs. Two are cured here (`design.md` section 0): the tab
strip answers no arrow key, and the open tab follows the reader to the next
test. The other six are B's.

## What changes

- **TWO LEADING TABS**: Results (first, the default) holds the error, the steps
  and the parameters. Metadata (second) holds tags, description, labels, links,
  identity (full name, suite path, IDs) and the environment, whole.
- **THE STRIP OF THE LAST RUNS** moves to the top of History.
- **THE KEYBOARD**: the tab strip follows the tab pattern (arrows, Home, End).
- **THE TEST CASE PAGE** gets the same order: runs first, a Metadata tab second.

THE FOLLOW-UP, landing second: `improve-test-view-steps-attachments` (B), the steps and
the attachments as the owner named them.

## What does NOT change

- Any server byte, the result document, the API, the database.
- The vendored viewer, its mounts, its notices and their requirements
  (`fix-notice-state-keyboard-shield` owns the keyboard there).
- What Defects, History, Matrix, Retries and Metrics show, the strip aside.
- The report's tree, its hash grammar, the arrow keys that step tests.
- The steps and the attachments: they are B's (`improve-test-view-steps-attachments`).
- The owner's standing rulings: Set up and Tear down closed on arrival, stage
  durations, the shared-fixture fade, the step memory per result.

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | reds under |
|---|---|---|
| P1 | the tab order and names; Defects enabled at zero, its link held; Results by default with no `tab` in the URL; an unknown key and `summary` read as Results | M1, M34 |
| P2 | Results holds error, stages, parameters in this order and no metadata | M2, M3 |
| P3 | Metadata holds the six parts in order, whole: 5 tags, 14 labels, 3 links all present without a further activation; hidden kinds absent | M4, M5 |
| P4 | a result without metadata: the tab is enabled and shows the IDs | M6 |
| P5 | the description: the document's own wins; the test case's is read on the first visit only, marked; 404 renders nothing; 503 renders Retry | M7, M8 |
| P6 | selecting, stepping to and dismissing a test drop `tab` and keep `nav` and `show`; Back after a pick from the tree restores the first test's tab; a History row keeps it | M9 |
| P7 | the strip: arrows skip a disabled tab and wrap, Home and End, one tab stop, the selected test unmoved | M10, M11 |
| P8 | two details on one page: no duplicate id; a click and a key change their own detail alone; the URL's `tab` as it came | M12, M35 |
| P9 | the last-runs strip is in History and not above the header | M13 |
| P10 | at 390 a 120-character full name wraps, the page has no sideways scroll, a linked last tab is in view | M14 |
| P11 | the test case page: runs first, the description card on Metadata, editing works there | M15 |

THE MUTANTS:

| # | the mutant |
|---|---|
| M1 | Metadata placed last, or the default written into the URL |
| M2 | the labels left on Results |
| M3 | the parameters above the stages |
| M4 | the show-more cap kept on Metadata |
| M5 | the hidden-kinds filter lost in the move |
| M6 | the tab disabled when there are no labels |
| M7 | the test case's description read on arrival |
| M8 | a 404 of the description shown as an error |
| M9 | the selection writer keeps the whole query |
| M10 | the keys land on a disabled tab |
| M11 | an arrow in the strip also steps the test |
| M12 | the ids built without the instance |
| M13 | the strip mounted in both places |
| M14 | the wrap rule removed from the identity value |
| M15 | the card left on Test runs |
| M34 | Defects disabled at zero |
| M35 | the comparison's details read and write `?tab=` |

## Rulings (numbered; the whys in full in `design.md`)

- **R1 Eight tabs, Results first, Metadata second**; the tab belongs to its
  test. Why: the owner's sentence; second keeps it in sight at 390.
- **R2 Error, then stages, then parameters.** Why: verdict, why, where, with
  what. Differs from Allure.
- **R4 The last-runs strip moves to History.** Why: earlier verdicts do not
  stand above this one.
- **R5 The full name stays in the header and also stands in Metadata.** Why: the
  owner's earlier ruling keeps it in the header; the brief lists it as metadata.
- **R6 Metadata is whole and ordered**; severity, owner, layer lead the labels.
  Why: nothing stands below it that a cap would protect.
- **R12 The shared tab strip.** Why: one law for tabs, already written.
- **R13 The test case page follows.** Why: the owner wrote "descriptions", and
  two test pages with opposite orders would confuse.

RULED by the master (2026-12-25; the owner's word reverses any): Defects third
(R1), parameters under the steps with the why in `design.md` (R2), the full name
stays in the header (R5), the test case page in A (R13), the split below.

## The split

46 files outside `openspec/`, over the thirty the brief allows. Two
changes that land alone, A before B (`design.md` section 8):

- **A, this change**: the tabs, Metadata, the order, the strip, the keyboard,
  the test case page. 30 files.
- **B, `improve-test-view-steps-attachments`**: the steps, the step link,
  the attachments, the bare page. 22 files, 6 of them also in A.

No requirement belongs to both. B has its own folder and lands second; this
folder keeps A's delta alone, so that A's archive writes no requirement the
tree does not meet.

## Queued

The server's document gaps (`design.md` section 9).

## Impact

- Specs: `web-ui-reports`, 3 requirements MODIFIED, 3 ADDED. The test case page
  has no capability of its own; its requirement sits here, the nearest.
- Code: `web/src/components/report/`, two views, no server file.
- Tests: the detail's component specs, the report journeys, one
  new journey file with its seed.
- Docs: the guides on test runs and test cases.
- Readers: old `?tab=summary` links open Results.
