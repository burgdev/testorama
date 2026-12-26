# Proposal: improve-test-view-steps-attachments

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Also compare report with allure
report, especially steps and attachments. Move meta data (tags, descriptions,
..) into its own tab. First test results, then meta .."

The comparison with Allure (`parity.md`, every element on steps and attachments,
with a ruling for each) and the running page showed six defects (`design.md`
section 0). Three examples: the first click on an open passed step does nothing;
opening a step's screenshot throws the reader onto another tab; the page for a
single attachment answers 404 for every attachment.

This is the second of two changes. `improve-test-view-results-first` (A) holds
the tabs, Metadata and the test case page, and lands first; both touch
`ComposedResultDetail.vue`, so they do not run side by side.

## What changes

- **STEPS AS IN ALLURE**: passed steps start closed, the path to a failure is
  open; counts of what did not pass; honest counters; a step's own error
  readable at the step. Beyond Allure: a link to a step.
- **ATTACHMENTS IN ONE PLACE**: in their step, once. Fullscreen returns the
  reader to where they were. The image comparison, Retry after a failed read,
  and "Open in a new tab" on a repaired page.

## What does NOT change

- Any server byte, the result document, the API, the database.
- The vendored viewer, its mounts, its notices and their requirements
  (`fix-notice-state-keyboard-shield` owns the keyboard there).
- The tabs, Metadata and the test case page: they are A's.
- The report's tree, its hash grammar, the arrow keys that step tests.
- The owner's standing rulings: Set up and Tear down closed on arrival, stage
  durations, the shared-fixture fade, the step memory per result.

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | reds under |
|---|---|---|
| P12 | the first activation of an untouched passed root step opens it, the next closes it | M16 |
| P13 | the failure's path is open, its passed siblings closed, on arrival | M17 |
| P14 | a step with one attachment alone is expandable; one with parameters alone is a leaf | M18 |
| P15 | a childless step's own error opens its row and is readable; the row counts what did not pass, with glyphs | M19 |
| P16 | the counter and the row numbers count the section's own rows | M20 |
| P17 | the subtree control's cycle with a passed first root and a failed second one | M21 |
| P18 | a step link opens the stage and the parents, marks the row, is dropped when stale and when another test or tab is selected | M22, M23 |
| P19 | a repeated step attachment shows once; two names over one content show twice; the tab's order and headings | M24, M25 |
| P20 | fullscreen from a step: the tab, the open rows and the place are the same after Escape, the control and Back; a cold link opens over Attachments | M26, M27 |
| P21 | no attachment request before a row is opened | M28 |
| P22 | the image comparison renders; a malformed one offers the download | M29 |
| P23 | after a 503, Retry and a reopening each ask again; the 404 placeholder has no Retry | M30, M31 |
| P24 | the bare page shows an image and a text from a live server; HTML scripts do not run; a run-level file offers no such verb | M32, M33 |

THE MUTANTS:

| # | the mutant |
|---|---|
| M16 | the toggle reads a different default from the row |
| M17 | roots open by default |
| M18 | the content test ignores attachments, or counts parameters |
| M19 | the content test ignores the step's own error (`statusDetails`) |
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

- **R3 One place per attachment**, repeats dropped by id and name; the tab in
  run order by origin. Why: the document repeats every step attachment.
- **R7 Steps start closed unless they lead to a failure**; attachments and
  errors open a row, parameters alone do not. Why: Allure's default at the
  vendored version, and the cure of the dead first click.
- **R8 A step has a link.** Why: "look at this step" is what readers send.
- **R9 Opening an attachment never moves the reader.** Why: they lose their
  place today.
- **R10 The image comparison and Retry; nothing fetched before a row opens.**
  Why: parity through the package's component; an error must be able to heal.
- **R11 "Open in a new tab" on the repaired bare page.** Why: the raw URL is
  inert by policy.

RULED by the master (2026-12-25; the owner's word reverses any): the split.

## Queued

The server's document gaps, thumbnails and ranged reads, and the HTTP exchange
and Mermaid previews (`design.md` section 9).

## Impact

- Specs: `web-ui-reports`, 2 requirements MODIFIED, 5 ADDED.
- Code: `web/src/components/report/`, three views, no server file.
- Tests: the detail's component specs, the attachment and container journeys,
  the journey file A made and its seed.
- Docs: the guide on test runs.
- Readers: Allure users find the steps as they know them.
