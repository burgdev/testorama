# Appendix: the parity table

ALLURE = the vendored Awesome report 3.34.1, read in its bundle and on screen.
OURS = the build of this change's base, `cd7ff0ad`. Both showed the same seeded
result: a failed test with a fixture on each side, steps nested three deep, 5
attachments, 20 labels, 3 parameters, 3 links, two retries and a prior run.
"CRD" is `ComposedResultDetail.vue`. "Rn" is a ruling in `design.md`.

Ruling words: SAME (as Allure), OURS (a deliberate difference, with its why),
OWED HERE (missing, this change builds it), OWED (missing, returned to the
queue with its owner).

The rows on steps and attachments are in the `parity.md` of
`improve-test-view-steps-attachments`.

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
| Expected and actual diff | "Show diff" on the error | none | OWED: the document carries neither value (server) |

## Parameters

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Place | above the steps | above the steps, under the tags | OURS: under the steps on Results (R2) |
| Environments tab | the test in other environments | the Matrix tab: parameter combinations | OURS: our document has one environment |

## History

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| History | a tab | a tab, one entry per run, filterable | SAME place; OURS in depth (standing): one entry per run, its retries folded in |
| Strip of the last runs | none | above the header | OURS: moves to the top of History (R4) |
| Retry siblings | a tab | a tab | SAME |
| Metrics, Defects | none | tabs | OURS (standing): the platform's own data, which Allure does not hold |

## Metadata

| Element | Allure | Testorama today | Ruling |
|---|---|---|---|
| Full name | header, with a copy menu | header, with a copy control | SAME in the header; OURS: also in Metadata, so that the tab is whole (R5) |
| Suite path | a breadcrumb above the name | the tree beside it, not on the detail | OURS: Metadata, Identity (R6): it says where the test lives, not how it went |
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
| Keys for the page | digits pick a tab, j and k scroll, l, p and i fold labels, parameters, links | the arrows step the test | OURS: single letters clash with the report's own keys; the strip's arrows reach every tab (R12) |
| Address of a tab | `/#<id>/<tab>` | `?tab=` | SAME function |
