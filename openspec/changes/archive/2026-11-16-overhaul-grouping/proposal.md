# The grouping overhaul: the filter-menu way, cards and tables, honest stats

## Why (the owner, 2026-11-16, verbatim)

"Improve grouping for test runs, it should be similar to the FILTER
menu, with easy access to env and labels .. With autocomplete search.
Grouped design is not good. (See 2nd image). Also give option for card
and table view. When I select latest per group the 'global' group
statistic should also show this .. Including when the last run was ..
Dashboard should also support grouping .."

The 2nd image's measured defects: the group summary floats mid-left
unaligned with the row columns; the inline badges (untriaged/flaky)
shift every row's numbers so no column aligns; the numbers are
unlabeled; the left half of each row is dead space; the subtitle says
"1 test run" for 4 runs; the group's gray pill (12) contradicts the
rows' sum (120) and its 92% mismatches its own counts. Plus two Block-0
round-2 musts in this zone: B0R2-02 (the scrolling tables show NO fade
at the right edge at scroll-0 — the fade-direction inversion) and
B0R2-03 (a ~40px empty band above the filter placeholder — the
one-height law broken).

## What Changes

1. THE GROUPING PICKER like the FILTER menu: the dimension picker
   follows the TorFilter patterns (the two-pane picker with the field
   kinds, easy access to the env/label properties, the typed
   autocomplete search) — grouping by any property/label/env, not just
   the fixed dimension dropdown.
2. THE GROUPED REDESIGN: a real grid (the group summary ALIGNED with
   the row columns; labeled columns; fixed positions — the badges stop
   shifting the numbers; the dead space filled with the run's
   identity/branch/message); the subtitle counts runs not groups; the
   group aggregates CORRECT (sums that reconcile, the rate that
   matches).
3. THE VIEW OPTIONS: card and table views (the card view: the run
   summary tiles; persisted per user; the table view: today's grid).
4. THE LATEST-PER-GROUP STATISTICS: when selected, the group AND the
   global statistics reflect it (the header total, the counts, AND when
   the last run was — the recency surfacing).
5. THE DASHBOARD GROUPING: the dashboards support the same grouping
   dimension (the widgets' data grouped; the same picker).
6. B0R2-02: the table fade on the correct edge (scroll-0 shows the
   right fade; the sweep check added). B0R2-03: the filter band at the
   one-height law (the 40px gap gone).

## Capabilities

### ui-shell

- Grouping picks any dimension with autocomplete; the grouped views
  align and reconcile; cards and tables; latest-per-group drives the
  visible statistics; dashboards group too.
