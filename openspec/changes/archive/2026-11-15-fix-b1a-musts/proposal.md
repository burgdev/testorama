# Fix the Block 1a journey musts

## Why

The Block 1a deep review (opus judging, the advisor fallback; block-1a-fable.md)
walked the core journey — upload → testrun → report → triage — and returned
NOT HAPPY with five musts. B1A-01 (the sweep's dark-capture key) is already
fixed and re-swept (d91b400). This change carries the remaining four:

- **B1A-02** Mobile links to a single test don't open it: opening a deep link
  to one test at 390px never shows that test (the plain report view renders,
  no detail). The History/Retries timeouts in the evidence were this symptom.
- **B1A-03** The 29px desktop overflow: the "LAST 10 RUNS" strip fits only 9
  of 10 cells; on the newest run the hidden cell is the CURRENT run. Its
  labels are also useless (eight cells read "#1 · Nov 9, …").
- **B1A-04** The defect numbers contradict the report: the defect page says
  "2 with this defect" of the last 12 runs while the History tab shows the
  test failing with the identical message in all 12; a 10x merge candidate
  with the same title sits in triage. ROOT CAUSE FIRST (matching engine or
  demo seed) with a test that tries to break it — no fix before the cause
  is named.
- **B1A-05** The empty and error states have no captures: order a capture
  round of six states (the FABLE-DECIDED copy stands as written).

## What Changes

Per-must fixes with the FABLE-DECIDED calls folded in (the advisor's five
product calls, logged for the owner): keep the last-runs strip only once it
fits the pane (B1A-03); keep the clickable status row and drop the duplicate
count row above it (should, folded into B1A-03's surface); rename the "new"
tag to "untriaged" (should, folded into B1A-04's surface); link the Defects
tab to the defect's own page (should, folded into B1A-04's surface).

## Capabilities

### ui-shell

- Deep-linked test selection opens the detail (mobile tiers included).
- The last-runs strip fits its pane (10 cells or a fitted count), every
  cell labeled usefully, the current run always visible.
