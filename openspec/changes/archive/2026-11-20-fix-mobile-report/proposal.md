# The report (and defects) on mobile

## Why (the owner, 2026-11-20, verbatim; the four screenshots in
## _work/mobile-report/)

1. SPACE: "Not many tests visible, when scrolling down remove header
   info (2nd image)."
2. THE SECOND HEADER ROW: "Remove the 2nd top header row with theme
   toggle and user, probably move it into more (bottom) or add a 3
   dots menu."
3. QUICK FILTERS: "The quick filters are cut off, make them
   scrollable with touch. Some can hide when too small, like Failures
   and retry, or remove text when too small (only icon)"
4. DENSITY: "Same for other views. Maybe on mobile try to have the
   test list into small in height. Maybe even remove top navbar
   completely in test detail view."
5. STATUS: "For the status use just the first letter (T, P, B, F, S)."
6. LONG NAMES: "When test names are too long show the end and clip the
   beginning: ...long_name" (end-truncation).
7. HISTORY + PADDING: "History does not work, use 3 lines even? (3rd
   image). Also in general too much padding for the test detail view
   on mobile."
8. THE TREE (4th image): "Decrease indentation (also on desktop, more
   on mobile). Make sure the line is below the arrow and entries
   without arrow have the status icon at the same location. The
   screenshot open (fullscreen) doesn't work on mobile."
9. "Similar issues for defect view."

## What Changes

The mobile pass over the report view and the defects surfaces: the
vertical space recovery (scroll-collapsing header info, the second
header row into the More menu or a 3-dots, the navbar gone in the
test detail), the touch-scrollable quick-filter row with icon-only
collapse, the denser test rows (small heights, the T/P/B/F/S status
letters, end-truncated names), the History fix (3-line rows), the
mobile padding diet, the tree indentation cut (desktop too, more on
mobile) with the guide-line/arrow/status-icon alignment law, the
mobile screenshot fullscreen fix, and the same treatment for the
defect view.
