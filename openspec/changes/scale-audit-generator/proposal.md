# The scale audit: the generator against the real surfaces

## Why (the owner, 2026-11-21, verbatim)

"When the test generator is ready use it to really test performance
and issues in testorama. Test detail loading, defect stuff and so
on.."

The generator is landed (9d7de51e + 854f657a). This change runs it
against a REAL server and measures.

## What Changes

An audit lane (the db-schema-audit pattern): seed a scratch server
with generator output at three shapes — single 4000/1GB run; the
10000-result budget run; a 6+ run series (the recurring-defect
world) — then MEASURE the hot surfaces and file findings:

1. INGEST: wall time + memory per shape; the streaming live path
   (testo run wrapping) vs upload; the dedup behavior at the twin
   fraction; retry-chain assembly at 800+ chain files.
2. REPORT DETAIL LOADING (the owner's named surface): the run's
   report open (wire sizes, first paint inputs), the tree expand at
   depth, the flat list, ONE test detail open (attachments incl. the
   10-80MB videos), tab switches, the History tab at 6 runs.
3. DEFECT STUFF (the owner's named surface): the run's Defects tab
   at the series shape; defect detail with occurrences across 6
   runs; confirm-into a suggestion; the dismissed filter; the
   fingerprint census query times at 405+ failures.
4. THE LIST/DASHBOARD SURFACES: runs list at 10+ runs; dashboards
   (trend/stack) over the series; compare two 4000-result runs.
5. GC/RETENTION: a sweep over the 1GB run (blob reclamation timing).

Findings: measured numbers, each against a budget; FIXES for what is
safely in reach (a missing index, an N+1 the seam already has) in
the lane; the rest FILED with numbers (the follow-up ledger).
Evidence: the measurement harness committed under
examples/synthetic/audit/ (re-runnable: just the seed + the probes).

## Capabilities

performance: the generator-backed scale audit with published
numbers and filed findings.
