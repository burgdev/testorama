# Appendix: the parity table

ALLURE = the vendored Awesome report 3.34.1, read in its bundle and on screen.
OURS = the build of this change's base, `cd7ff0ad`. Both showed the same seeded
result: a failed test with a fixture on each side, steps nested three deep, 5
attachments, 20 labels, 3 parameters, 3 links, two retries and a prior run.
"CRD" is `ComposedResultDetail.vue`. "Rn" is a ruling in `design.md`.

Ruling words: SAME (as Allure), OURS (a deliberate difference, with its why),
OWED HERE (missing, this change builds it), OWED (missing, returned to the
queue with its owner).

## Status and timing

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Status | header, under the name | header, CRD | SAME |
| Previous statuses | header, up to 6 | header, 6 dots, CRD | SAME |
| Status change across retries | header mark | flaky mark; the Retries tab | OURS: the Retries tab shows each attempt's status |
| Severity | header, "normal" when absent | header, only when present, CRD | OURS: an absent severity is not invented |
| Flaky | header | header | SAME |
| Category | header | Defects tab, linked | OURS: our defects are the richer category; `categories` is always empty in our document |
| Total duration | header; the stop date in a tooltip | header, split into set up, body, tear down | OURS: the split answers where the time went |

## Message and trace

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Error on top | Overview, first | Summary, first, `ResultErrorBlock.vue` | SAME, now with the steps directly under it (R2) |
| Error in the body | last body item, or inside the step whose error it is | last row of Test body | SAME for the last row; OWED for the placement: the document carries no error on body steps (server) |
| Expected and actual diff | "Show diff" on the error | none | OWED: the document carries neither value (server) |
| A step's own error | inside the step | fixtures carry it, a leaf never renders it | OWED HERE (R7) |
| Playwright traces | a section under the error | the attachment's row, download | OURS: one place per attachment (R3) |

## Steps

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Nesting | a tree | a tree, `StepRows.vue` | SAME |
| Fixture groups | Set up, Test body, Tear down | the same three | SAME |
| Groups on arrival | all open | body open, the others closed unless the first failure is there | OURS: the owner's standing ruling |
| Group duration | none | on the header | OURS: standing |
| Shared fixtures | not marked | faded, can be hidden | OURS: standing |
| Passed step on arrival | closed at every level | roots open, nested closed | SAME after this change (R7) |
| Path to a failure | open | open | SAME |
| Collapse memory | in memory, per result | in memory, per result | SAME |
| What makes a step open | child, attachment, parameters, error | child, parameters, message | SAME for child, attachment, error; OURS: parameters alone stay inline on the row (R7) |
| Subtree control | on each step and each group | on each group | OURS: one per group is enough at our depth; a per-step one would be a second icon on every row |
| Step count, attachment count, duration | on the row | on the row | SAME |
| Counts of what did not pass below | on the row, per status | none | OWED HERE (R7) |
| Group counter | the group's own rows | every nested row and attachment | SAME after this change (R7) |
| Row numbers | steps and attachments | steps only | SAME after this change (R7) |
| Link to a step | none | none | OURS: OWED HERE, the brief asks for it (R8) |

## Parameters

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Place | above the steps | above the steps, under the tags | OURS: under the steps on Results (R2) |
| Step parameters | inside the step | inline on the row, or inside | SAME, inline for a leaf |
| Environments tab | the test in other environments | the Matrix tab: parameter combinations | OURS: our document has one environment |

## Attachments

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| In the step | yes | yes, and again at the end of the body | SAME after this change (R3) |
| The result's own | body items after the steps | the same, mixed with the repeats | SAME after this change (R3) |
| A tab of all | document order, no fixtures | by the document's list, with fixtures, no headings | OURS: run order, fixtures in, headed by origin (R3) |
| Closed until opened | yes | yes | SAME |
| Image, video, text, code, HTML, Markdown, table | preview | preview, `AttachmentChip.vue` | SAME |
| Charts (ECharts) | download | preview | OURS: standing |
| Two-way image diff | preview | download only | OWED HERE (R10) |
| HTTP exchange, Mermaid | preview | source text or download | OWED: queued, see `design.md` section 9 |
| Playwright trace | opens an outside viewer | download | OURS: standing; the embedded report refuses that opener too, a trace never leaves the server by a click |
| Source and preview, syntax colours | per row | per row | SAME |
| Fullscreen | a modal, in place | a modal; it moves the reader to the Attachments tab | SAME after this change (R9) |
| Download | per row | per row | SAME |
| Open in a new tab | not for a test's attachments | a page exists, linked nowhere, and it answers 404 | OURS: OWED HERE (R11) |
| Missing bytes | "missed", download disabled | a "pruned" flag and the server's words | OURS: standing registry law |
| Failed read | an error, or a saved answer | an error that never asks again | OURS: OWED HERE, Retry (R10) |
| Thumbnail, partial read | none | none | SAME: neither side has one |

The refused and failed notices of the embedded report's own download are the
business of `fix-notice-state-keyboard-shield` and of the fetch guard before
it. This change touches neither.

## History

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| History | a tab | a tab, one entry per run, filterable | SAME place; OURS in depth, standing |
| Strip of the last runs | none | above the header | OURS: moves to the top of History (R4) |
| Retry siblings | a tab | a tab | SAME |
| Metrics, Defects | none | tabs | OURS: standing |

## Metadata

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Full name | header, with a copy menu | header, with a copy control | OURS: Metadata (R5, the owner's sentence) |
| Test case ID, retry hash | in the copy menu | not on the detail | OURS: our own IDs under Identity (R6) |
| Tags | Overview, among the labels | Summary, second block | OURS: Metadata, first (R6) |
| Severity, owner, layer | among the labels, in arrival order | among the labels, severity only in the header | OURS: first among the labels, in this order (R6) |
| Other labels | Overview, 8 then more | Summary, 8 then more | OURS: Metadata, whole (R6) |
| Links | Overview, a glyph per type, 8 then more | Summary, one glyph | OURS in place, SAME in glyphs (R6) |
| Description | Overview, above the steps | never on the detail: the document carries none | OURS: Metadata, from the test case until the server sends the result's own (R6) |
| Precondition, expected result | Overview | none | OWED: the document carries neither (server) |
| Environment | a picker and a tab | Summary | OURS: Metadata, last (R6) |

## Navigation

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Previous and next test | header, with the position | the report's pane header; arrow keys | SAME function |
| Back to the parent | the tree beside it | the tree beside it; the back verb on a phone | SAME |
| Keys inside the tab strip | none (digits 1 to 6 pick a tab) | none | OURS: OWED HERE, the ARIA tab pattern (R12) |
| Address of a tab | `/#<id>/<tab>` | `?tab=` | SAME function |
