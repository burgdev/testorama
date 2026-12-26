# Proposal: simplify-testcase-page

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern."

The review's finding UX17, "Test case detail tells its history three times", and
its cure, "one history, one count". The advisor's rule for the same strip: "Hide
when empty". Seen on `4dda5125`:

- **Three histories.** A strip, a line of dots and a list draw the same runs. At
  390 the first row of the list starts at 843 px of an 844 px screen, under the
  bottom bar: a phone shows no run.
- **Two counts.** A case with 14 runs reads "16 runs", "16" on the tab, "16" and
  "16" on two headings, and "10 of 14 runs" on the strip. The 16 are attempts,
  called runs.
- **Labels that are always cut.** The strip's first cell of each day needs 85 px
  and has 72: "Dec 17, 0…", ten times in a row.
- **The case is named late.** The page asks for the case last, after the history
  and the comments. With 300 ms a read it shows the raw id as its title for 0.6 s.
- **Nothing, said three times.** A case without runs reads "Last 0 runs", "No
  history yet.", "No retained results yet.", "No history", and "p50 0ms".

## What changes

- **ONE HISTORY** (R1): a section "Runs", the strip at its head, the list under it.
  The dot card goes.
- **ONE COUNT** (R2): the number of runs, on the tab and on the heading.
- **ONE ROW PER RUN** (R3): earlier attempts open in place, as the report's History
  does by the owner's ruling of 2026-11-13.
- **THE STRIP** (R4) starts at two runs, and its labels are whole: the day, then
  the times. The result view's strip gets the same labels.
- **THE DEFECT LINE** (R5): "Attach a defect" where there is none, and one short
  sentence.
- **NO RUNS** (R6): one empty state.
- **THE NAME FIRST** (R7): three reads at once, and never a raw id as the title.
- **THE ROW** (R8): 44 px under a finger, the run's name whole, in the text face.
- **THE FILE INPUT** (R9): the page's one critical axe finding, queued by
  `fix-result-a11y`.

No server change, no new address, no new token or primitive.

## Impact

- Specs: `web-ui-reports` (5 requirements added, 2 modified), `web-ui-shell` (2
  modified), `design-system` (1 modified, a scenario's heading names).
- Code: five product files (`design.md`, "Zone"), one guide, four test files.
- **Order**: `fix-attachment-viewer-ux` has landed, and no file here is held by a
  change in flight. `fix-touch-floors` comes after this one.
- Size: SMALL under A20 by the law's own count, with no file to spare
  (`design.md`, "Size").
