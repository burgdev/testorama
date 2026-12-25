# Make every fact on the screen true

## Why

The owner's order of Dec 25, verbatim: "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern." The review and the
advisor, read together (`_work/briefs/ux-synthesis-1225.md`), agree on what
comes first: the app must be true. This is the first change of that queue. It
absorbs UX1 to UX4, UX6, UX7, UX12 (its default filter) and UX25 of
`ux-review-1225-opus.md`, and the health wording of
`ux-advisor-1225-opus.md`.

Each claim was checked again: in the source, on the review's shots, and in a
browser against a private copy of the seeded world (`design.md`, section 1).
That check changed the change:

- **The report can show another run's facts.** Open a failed run, press a bar
  of the trend: the left pane shows the new run, the right pane keeps the old
  run's name, verdict and totals. Neither review names this.
- **"Unknown" in the report has another cause than in the cards.** The overview
  reads the run once, when it mounts, so a live run opened before its first
  result says "unknown" for as long as it stays open.
- **The cure proposed for Provenance would not work.** It waits on its own two
  reads, not on the timeline.
- **"No runs" stands beside "19 runs"** on the project card and the space's page
  while the newest run is being read.
- **The dashboards Retry lands on the false page and stays there.**

## What Changes

1. **Dashboards landing**: "No dashboards yet" only after the list was read and
   is empty; Retry opens the board it finds.
2. **Report**: both panes state one run from one read, one start time named
   "started" (a run without one: "created"), through a run switch and while a
   live run moves.
3. **Test run cards**: a live run shows the verdict the server answers.
4. **Compare**: the one-sided sentence names the run the values come from; the
   page opens on "All" when nothing changed.
5. **Defect Overview**: "No retained…" only after the occurrences answered.
6. **Pagers**: the report counts tests, not attempts; Defects counts the list,
   not the rows loaded so far.
7. **Health wording**, Projects and Space: "Latest run 100% (4 tests) · 18
   runs". The ring with the latest number stays (the owner's own request).
8. **PENDING THE OWNER'S WORD**: a project with runs and no board opens on the
   "Last test runs" template, read-only, with "Save as my dashboard". The
   master recommends yes. Items 1 to 7 are complete without it.

## Capabilities

Modified: `web-ui-shell`, `web-ui-compare`, `web-ui-dashboards` (the pass
curve); for item 8 only: `web-ui-dashboards` (the section IA), `design-system`, `journey-battery`. Added requirements:
`web-ui-dashboards`, `web-ui-shell`, `web-ui-reports`, `web-ui-compare`,
`web-ui-defects`.

## Impact

- `web/`: twelve source files, each a few lines, no new control, no new token;
  one sentence of the compare guide. No API, server, CLI or database change.
- Size: SMALL, one lane (`design.md`, section 5, has the zone).
- Item 8 is its own task group and can leave as its own change.

## Not in this change

- **UX5**, the zeros while a page loads: `fix-loading-states` owns them. The
  brief's "loading screens showing 0 (the default filter, UX12)" joins two
  findings; only UX12's default filter is here.
- **UX12's other parts**: hiding compare chips at 0 (a ruled layout at wide) and
  the empty matrix. For `simplify-phone-lists` or a compare change.
- Returned to the queue, found on the way: `design.md`, section 6.
