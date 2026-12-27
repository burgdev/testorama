# Proposal: fix-report-tree-arrival

## Why

THE OWNER's standing order of Dec 26, verbatim: "During you development make also make sure web performance is good and feels snappy .."

The report's results tree decides how far it opens from the run's own
read, and only once. When the tree's reads answer before the run's read,
the tree stays at level 1 for good, whatever the run's failures. On a
600-result run with the run's read held, the tree came short 5 of 5 times;
with the tree's reads held, whole 5 of 5. The same fault reddens the
"the arrival" cell of the performance gate on about one load in six, on
`main` before any of this week's changes.

This is lot 0 of `fix-loading-states`, written by its spec lane and
reviewed with it (A20: the small class: one product file, one unit spec,
one journey file). It lands on its own because it removes a false red
from every landing train's check.

## What changes

The tree always opens at the first failure. `TestRunReportView.vue` passes
`initial-expansion="first-failure"` to the results tree unconditionally; the
tree decides from the counts its own levels carry, never from the run's
detail. A run without failures stays at level 1 as before.

## What does not change

Any server byte, the API, the result document, the windowed tree's
window, the keyboard walk, the report's pixels at rest.

## Capabilities

- `web-ui-reports`: one MODIFIED requirement ("Tree initial expansion").
