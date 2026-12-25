# Proposal: improve-test-view-results-first

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Also compare report with allure
report, especially steps and attachments. Move meta data (tags, descriptions,
..) into its own tab. First test results, then meta .."

Today a failed test opens with its metadata. Between the error and the steps
stand tags, parameters, labels, links and the environment; above the verdict
stand the strip of the last runs and the full name. Measured on one seeded
failed test, the step that failed starts 1487px down a 1000px window, and 1599px
down a phone's 844px. With the metadata gone it is on the first screen of both
(689 and 634, simulated).

The comparison with Allure (`parity.md`, every element, with a ruling for each)
found eight defects in our steps, attachments and tabs. `design.md` section 0
lists them. Three examples: the first click on an open passed step does nothing;
opening a step's screenshot throws the reader onto another tab; the page for a
single attachment answers 404 for every attachment.

## What changes

- **TWO LEADING TABS**: Results (first, the default) holds the error, the steps
  and the parameters. Metadata (second) holds tags, description, labels, links,
  identity (full name, suite path, IDs) and the environment, whole.
- **THE STRIP OF THE LAST RUNS** moves to the top of History.
- **STEPS AS IN ALLURE**: passed steps start closed, the path to a failure is
  open; counts of what did not pass; honest counters; a step's own error
  readable at the step. Beyond Allure: a link to a step.
- **ATTACHMENTS IN ONE PLACE**: in their step, once. Fullscreen returns the
  reader to where they were. The image comparison, Retry after a failed read,
  and "Open in a new tab" on a repaired page.
- **THE KEYBOARD**: the tab strip follows the tab pattern (arrows, Home, End).
- **THE TEST CASE PAGE** gets the same order: runs first, a Metadata tab second.

## What does NOT change

- Any server byte, the result document, the API, the database.
- The vendored viewer, its mounts, its notices and their requirements
  (`fix-notice-state-keyboard-shield` owns the keyboard there).
- What Defects, History, Matrix, Retries and Metrics show, the strip aside.
- The report's tree, its hash grammar, the arrow keys that step tests.
- The owner's standing rulings: Set up and Tear down closed on arrival, stage
  durations, the shared-fixture fade, the step memory per result.

## The acceptance (A4: behaviour, never mechanics)

Part A:

| # | the pin | reds under |
|---|---|---|
| P1 | the tab order and names; Results by default with no `tab` in the URL; an unknown key and `summary` read as Results | M1 |
| P2 | Results holds error, stages, parameters in this order and no metadata | M2, M3 |
| P3 | Metadata holds the six parts in order, whole: 5 tags, 14 labels, 3 links all present without a further activation; hidden kinds absent | M4, M5 |
| P4 | a result without metadata: the tab is enabled and shows the IDs | M6 |
| P5 | the description: the document's own wins; the test case's is read on the first visit only, marked; 404 renders nothing; 503 renders Retry | M7, M8 |
| P6 | selecting another test drops `tab`; Back restores the first test's tab | M9 |
| P7 | the strip: arrows skip a disabled tab and wrap, Home and End, one tab stop, the selected test unmoved | M10, M11 |
| P8 | two details on one page: no duplicate id; keys act on their own strip | M12 |
| P9 | the last-runs strip is in History and not above the header | M13 |
| P10 | at 390 a 120-character full name wraps, the page has no sideways scroll, a linked last tab is in view | M14 |
| P11 | the test case page: runs first, the description card on Metadata, editing works there | M15 |

Part B:

| # | the pin | reds under |
|---|---|---|
| P12 | the first activation of an untouched passed root step opens it, the next closes it | M16 |
| P13 | the failure's path is open, its passed siblings closed, on arrival | M17 |
| P14 | a step with one attachment alone is expandable; one with parameters alone is a leaf | M18 |
| P15 | a leaf's own error is readable; the row counts what did not pass, with glyphs | M19 |
| P16 | the counter and the row numbers count the section's own rows | M20 |
| P17 | the subtree control's cycle with a passed first root and a failed second one | M21 |
| P18 | a step link opens the stage and the parents, marks the row, is dropped when stale and when another test or tab is selected | M22, M23 |
| P19 | a repeated step attachment shows once; two names over one content show twice; the tab's order and headings | M24, M25 |
| P20 | fullscreen from a step: the tab, the open rows and the place are the same after Escape, the control and Back; a cold link opens over Attachments | M26, M27 |
| P21 | no attachment request before a row is opened | M28 |
| P22 | the image comparison renders; a malformed one offers the download | M29 |
| P23 | after a 503, Retry and a reopening each ask again; the 404 placeholder has no Retry | M30, M31 |
| P24 | the bare page shows an image and a text from a live server; HTML scripts do not run | M32, M33 |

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
| M16 | the toggle reads a different default from the row |
| M17 | roots open by default |
| M18 | the content test ignores attachments, or counts parameters |
| M19 | the error rendered only in an expandable row |
| M20 | nested rows counted |
| M21 | the stage judged by its first root alone |
| M22 | the parents not opened |
| M23 | the step kept in the URL on a selection |
| M24 | the repeats kept |
| M25 | the match by id alone |
| M26 | the rung's watcher switches the tab on every opening |
| M27 | the watcher removed altogether |
| M28 | an open step fetches its attachments |
| M29 | the comparison's type left as a download |
| M30 | the error kept as a reason not to ask |
| M31 | Retry shown for every error |
| M32 | the page's address set back to the style that does not exist |
| M33 | the frame's sandbox allows scripts |

P24 runs against a live server: a component test with a stubbed answer passes
today, which is how F4 stayed hidden.

## Rulings (numbered; the whys in full in `design.md`)

1. **R1 Eight tabs, Results first, Metadata second**; the tab belongs to its
   test. Why: the owner's sentence; second keeps it in sight at 390.
2. **R2 Error, then stages, then parameters.** Why: verdict, why, where, with
   what. Differs from Allure.
3. **R3 One place per attachment**, repeats dropped by id and name; the tab in
   run order by origin. Why: the document repeats every step attachment.
4. **R4 The last-runs strip moves to History.** Why: earlier verdicts do not
   stand above this one.
5. **R5 The full name moves to Metadata.** Why: the brief lists it there.
   Reverses an earlier placement.
6. **R6 Metadata is whole and ordered**; severity, owner, layer lead the labels.
   Why: nothing stands below it that a cap would protect.
7. **R7 Steps start closed unless they lead to a failure**; attachments and
   errors open a row, parameters alone do not. Why: Allure's default at the
   vendored version, and the cure of the dead first click.
8. **R8 A step has a link.** Why: "look at this step" is what readers send.
9. **R9 Opening an attachment never moves the reader.** Why: they lose their
   place today.
10. **R10 The image comparison and Retry; nothing fetched before a row opens.**
    Why: parity through the package's component; an error must be able to heal.
11. **R11 "Open in a new tab" on the repaired bare page.** Why: the raw URL is
    inert by policy.
12. **R12 The shared tab strip.** Why: one law for tabs, already written.
13. **R13 The test case page follows.** Why: the owner wrote "descriptions", and
    two test pages with opposite orders would confuse.

TO CONFIRM (the master, with the owner where the ruling reverses one of theirs):
Defects moving to third place (R1), parameters under the steps (R2), the full
name out of the header (R5), and the split below.

## The split

43 files outside `openspec/`, over the thirty the brief allows. Two
changes that land alone, A before B (`design.md` section 8):

- **A, this change**: the tabs, Metadata, the order, the strip, the keyboard,
  the test case page. 27 files.
- **B, `improve-test-view-steps-and-attachments`**: the steps, the step link,
  the attachments, the bare page. 22 files, 6 of them also in A.

No requirement belongs to both. Until the master splits them, this folder holds
the two parts under one name, and `tasks.md` marks where A lands.

## Queued

The server's document gaps, thumbnails and ranged reads, and the HTTP exchange
and Mermaid previews (`design.md` section 9).

## Impact

- Specs: `web-ui-reports`, 4 requirements MODIFIED, 8 ADDED. The test case page
  has no capability of its own; its requirement sits here, the nearest.
- Code: `web/src/components/report/`, three views, no server file.
- Tests: the detail's component specs, the report and attachment journeys, one
  new journey file with its seed.
- Docs: the guides on test runs and test cases.
- Readers: old `?tab=summary` links open Results. Allure users find the steps
  as they know them.
