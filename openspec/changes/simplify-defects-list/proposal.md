# Proposal: simplify-defects-list

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern."

The review's findings UX10 and UX18, and one item the spec review of
`simplify-filter-field` (its Q2) sent here. The advisor's verdict on triage:
"good detail, noisy list". Seen on `49e7000e` and on that change's tip:

- A suggestion says it is one twice ("fingerprint suggestion", "Suggested"), and
  the second chip pushes the facts to a third line: 66px a row where a defect
  takes 52.
- Select all on a normal list is a dead end: "defects and suggestions mix: bulk
  verbs need one kind", and Clear.
- A filter the server cannot read is answered: "No defects match this filter"
  over "0 defects" when it stands in the address, one old defect standing as its
  match when it is typed.
- "Custom patterns, 0 patterns" stands above the first row of every project that
  has none.

## What changes

- **THE ROW** (R1): the "fingerprint suggestion" chip goes; suggestion rows are two
  lines. A suggestion that does something else on confirm still says so.
- **A MIXED SELECTION** (R2): one group per kind; Confirm and Dismiss for the
  suggestions, "Keep only defects" for the rest.
- **A SELECTION HOLDS WHAT CAN BE ACTED ON** (R3): select all leaves mutes and
  dismissed suggestions out.
- **A REFUSED FILTER** (R4, R5): "No list for this filter", no old rows, and the
  true whole-set counts.
- **CUSTOM PATTERNS** (R6) leaves the list at zero; the menu opens it.
- **A DEFECT WITHOUT FAILURES** (R7) says so once, not three times.

No server change, no new address, no new token or primitive.

## Impact

- Spec: `web-ui-defects`, 2 requirements added, 7 modified (each carried whole
  from `49e7000e`).
- Code: seven product files, all of the Defects surface (`design.md`, "Zone").
- **Order: it lands after `simplify-filter-field`** (in review), whose refusal
  line and verbs it stands on. The two share no product file.
- Size: SMALL. If the reviewer wants two changes, the cut is R6 and R7.
