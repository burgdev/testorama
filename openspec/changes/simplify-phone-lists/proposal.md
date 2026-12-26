# Proposal: simplify-phone-lists

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern."

The review's findings UX15 and UX29, and the advisor's finding on Group and Sort
below 1024. The owner ruled on that one on 2026-12-25 ("Use the opus defaults"),
and the default it names is decision 5: one shared row on Test runs, Test cases
and Defects only; the report stays as it is.

Seen on `main` `75526949` on a phone (390 by 844):

- The first test run starts at 337 px. The title, the buttons, the filter, Group
  by and Sort take a row each.
- Test cases gives Group by a row of its own under the quick filters: 284 px.
- Defects already has the shared row: 265 px.
- A large test run takes four lines (85 px), one of them mostly empty.
- Unassigned runs is a table 548 px wide on a page of 366. The control that
  assigns a milestone, the reason to open the list, is off the screen.
- "Load more" in Unassigned runs adds the same rows again: 32 rows, 16 distinct.

## What changes

- **THE PAGE HEAD** (R1): below 1024 the title and its buttons share one row when
  they fit, as they already do on Defects, Test cases and the report.
- **ONE SHARED ROW** (R2, R3): Sort, Group by, then the list's quick filters, on
  one line that scrolls. Test runs and Test cases take the form Defects has.
- **THE RUN ROW** (R4): the chips stand beside the title. Three lines at most.
- **UNASSIGNED RUNS** (R5): below 1024 they are the Test runs rows, each with its
  milestone control on the screen.
- **LOAD MORE** (R6) brings the next runs.

The first test run starts at 242 px instead of 337, the first test case at 254
instead of 284.

## What does not change

- The report, the boards, and every list from 1024 up.
- Defects: it is the model for the other two. No file of it is touched.
- What Sort and Group by offer, the address, the server and the API.

## Two things the reviewer should know first

- **The "View" button is not in this spec.** The brief asks for it; the owner's
  ruling chose the shared row over it. The design measures both (R2), and Q1 puts
  the choice back to the owner, because the shared row misses the review's target
  of 200 px by 42.
- **UX29's words** ("Ingest auto-materializes milestones", "no case data" twice)
  landed with `simplify-ui-words`. Only the Unassigned rows were left.

## Impact

- Spec: `design-system`, 1 requirement modified (carried whole from `75526949`);
  `web-ui-shell`, 4 requirements added.
- Code: eight product files (`design.md`, "Zone"), one of them new and holding a
  control that moves.
- Order: it shares no file with `fix-attachment-viewer-ux` or
  `improve-web-performance`. `DESIGN.md` is shared with `add-page-titles`, in
  another section.
- Size: NOT the small class (A20): about 17 files, tests counted. If the reviewer
  wants two changes, the cut is R5 and R6.
