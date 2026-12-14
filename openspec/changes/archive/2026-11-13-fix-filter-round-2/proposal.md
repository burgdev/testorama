# Proposal: fix-filter-round-2 (the owner's findings after dogfooding)

## Why (owner rulings, verbatim — 2026-11-13)

> "Filter design is not good, it is down shifted."

> "When I click +1 it gets bigger, but as soon I click something in
> the fitler it gets small again, instead of showing me the option
> field."

> "In the dialog view do not show the text of the filter per default,
> keep expert mode switch. If possible syntax highlited."

> "In the dialog the PLUS input menu is clipped (2nd image)."

> "When I add a templte all other filters are removed, I want to be
> able to combine it. And show only the template name (See image 3),
> e.g. Elara900 SN... in this case, not the filter itself. On hover
> show proper tooltip what the filter includes."

> "I dont see the new filter menu for defect and tests (inside a test
> run)."

> "Make sure to visually and functionaly check the filter input (with
> ux designer or claude reviewer)."

## The six fixes

### 1. The down-shifted bar (image 1)
The bar hangs ~8-10px below the breadcrumb baseline in the topbar —
vertical centering/alignment in the mount (App.vue topbar row), both
at rest and while editing.

### 2. The +N / focus regression
Clicking +N grows the bar (correct), but interacting INSIDE (a token,
the input) collapses it back to one line instead of keeping the
editing overlay open and showing the picker/option field. The
focus-within logic must keep the overlay up through in-bar
interactions; only blur-outside (or Esc) collapses.

### 3. The dialog's RSQL lane
Hidden by default behind an EXPERT MODE switch (the old power-mode
law); when on: syntax-highlighted RSQL (key/op/value coloring), still
two-way synced.

### 4. The dialog picker clipping (image 2)
The plus-input picker overlaps the RSQL lane and the Cancel/Apply
footer and is bottom-truncated by the dialog edge. In the dialog
context the picker must fit inside the dialog body (scroll the pane,
constrain width/position, never cover the footer).

### 5. Templates combine + show as name only (image 3)
- Applying a template/favorite COMBINES with the current query (the
  connector rule), never replaces it
- The bar shows ONLY the named chip (bookmark + name + scope); its
  raw tokens must NOT render alongside (image 3 shows both — the
  duplication bug)
- Hover tooltip: the chip's title/tooltip shows the underlying RSQL

### 6. Missing surfaces: Defects + tests inside a testrun
The unified filter must appear on:
- Defects (text-mode shell at minimum: the name/text search in the
  32px shell; RSQL when the fields exist)
- The report's results filter inside a testrun (context run-results:
  the TestRunReportView search cluster adopts TorFilter — the recorded
  resume point; the words/tags/messages grammar maps to
  name/label.<kind>/message~=)

## Verification (the owner's law)

Visually AND functionally checked with the UX designer or the claude
reviewer: screenshots of every fixed state (the aligned bar, the
staying-open overlay, the dialog with expert switch, the contained
picker, the combined named templates, the defects + run-results
surfaces) before archive.
