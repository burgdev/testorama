# Appendix: the parity table

ALLURE = the vendored Awesome report 3.34.1, read in its bundle and on screen.
OURS = the build of this change's base, `cd7ff0ad`. Both showed the same seeded
result: a failed test with a fixture on each side, steps nested three deep, 5
attachments, 20 labels, 3 parameters, 3 links, two retries and a prior run.
"CRD" is `ComposedResultDetail.vue`. "Rn" is a ruling in `design.md`.

Ruling words: SAME (as Allure), OURS (a deliberate difference, with its why),
OWED HERE (missing, this change builds it), OWED (missing, returned to the
queue with its owner).

This table holds the rows on steps and attachments; the rest is in the
`parity.md` of `improve-test-view-results-first`.

## Message and trace

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Error in the body | last body item, or inside the step whose error it is | last row of Test body | SAME for the last row; OWED for the placement: the document carries no error on body steps (server) |
| A step's own error | inside the step | fixtures carry it, a leaf never renders it | OWED HERE (R7) |
| Playwright traces | a section under the error | the attachment's row, download | OURS: one place per attachment (R3) |

## Steps

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Nesting | a tree | a tree, `StepRows.vue` | SAME |
| Fixture groups | Set up, Test body, Tear down | the same three | SAME |
| Groups on arrival | all open | body open, the others closed unless the first failure is there | OURS: the owner's standing ruling |
| Group duration | none | on the header | OURS (standing): it says which stage took the time |
| Shared fixtures | not marked | faded, can be hidden | OURS (standing): a shared fixture did not run again for this test |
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
| Step parameters | inside the step | inline on the row, or inside | SAME, inline for a leaf |

## Attachments

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| In the step | yes | yes, and again at the end of the body | SAME after this change (R3) |
| The result's own | body items after the steps | the same, mixed with the repeats | SAME after this change (R3) |
| A tab of all | document order, no fixtures | by the document's list, with fixtures, no headings | OURS: run order, fixtures in, headed by origin (R3) |
| Closed until opened | yes | yes | SAME |
| Image, video, text, code, HTML, Markdown, table | preview | preview, `AttachmentChip.vue` | SAME |
| Charts (ECharts) | download | preview | OURS (standing): a chart is read as a chart, its option checked first |
| Two-way image diff | preview | download only | OWED HERE (R10) |
| HTTP exchange, Mermaid | preview | source text or download | OWED: queued, see `design.md` section 9 |
| Playwright trace | opens an outside viewer | download | OURS: standing; the embedded report refuses that opener too, a trace never leaves the server by a click |
| Source and preview, syntax colours | per row | per row | SAME |
| Fullscreen | a modal, in place | a modal; it moves the reader to the Attachments tab | SAME after this change (R9) |
| Download | per row | per row | SAME |
| Open in a new tab | not for a test's attachments | a page exists, linked nowhere, and it answers 404 | OURS: OWED HERE (R11) |
| Missing bytes | "missed", download disabled | a "pruned" flag and the server's words | OURS (standing): retention removes bytes, and the server's words say why |
| Failed read | an error, or a saved answer | an error that never asks again | OURS: OWED HERE, Retry (R10) |
| Thumbnail, partial read | none | none | SAME: neither side has one |

The refused and failed notices of the embedded report's own download are the
business of `fix-notice-state-keyboard-shield` and of the fetch guard before
it. This change touches neither.
