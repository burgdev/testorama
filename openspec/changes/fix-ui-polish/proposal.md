# Proposal: fix-ui-polish (the tree's orphaned styles + the runs-surface shoulds)

## Why (owner ruling, verbatim)

> "Do all of them."

Two grouped findings: (a) ~65 lines of CSS after `</style>` in
TreeNodeRow.vue are silently dropped by the SFC parser (children reveal
animation, load-more, reduced-motion chevron, leaf markers — features
that are invisible today); (b) the opus review's "should" items on the
defect runs surface.

## What changes

### Tree styles revival
Move the orphaned CSS back inside the `<style>` block. The features
animate back: children reveal, load-more styling, the reduced-motion
chevron, leaf markers.

### The runs-surface shoulds (the opus review)
- Drop the redundant status word (the icon is already shape-coded);
  the word goes into title/aria.
- `res_` ids move into the expanded panel (noise at list level).
- "attached" gets its own accent class (not the amber diff mark).
- Branch shows as the first chip in Tests mode.
- Summary line: "12 test runs · 34 tests" with "loaded so far" when
  paginated.
- Expand all / Collapse all quiet buttons.
- The dead `vs` drops `opacity: .6` (AA).
- Roving keyboard focus (↑/↓ between rows, →/← expand/collapse,
  Enter opens).

## Impact

TreeNodeRow.vue (the style revival), the runs surface family
(RunsSurface/RunsRow/RunsGroupHeader). Copy laws hold.
