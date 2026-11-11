# Fix: honest verdicts (the UX audit's lane A)

## Why (owner mandate 2026-11-11: "Start it parallel")

The full-product UX audit (evidence in redo-docs/evidence/) found the
product's core signal wrong: a run with 0 results shows PASSED in the
runs list, the projects overview and the TUI. A CI job that uploaded
nothing reads green.

## What changes

- The verdict rule gains a `no results` state: server-side derivation
  when counters.total == 0 (neutral/unknown hue, glyph and word) -
  shown identically in the web runs list, the run header, the project
  cards and the TUI run list.
- The runs-list "Lifecycle" column honestly shows lifecycle (rename
  or split into Lifecycle + New/known); the new/known derivation is
  VERIFIED server-side first (a repeated failure should become known
  once a defect matches it - confirm or fix).
- The TUI run rows gain the RUN-xxxxxxx short id (the DESIGN.md
  short-id law) so same-titled runs are distinguishable.
