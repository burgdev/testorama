# Proposal: fix-b3-musts (fable Block 3's four architecture musts)

## Why (fable's Block 3 verdict, round 1 — NOT HAPPY)

Read openspec/changes/add-fable-deep-review/block-3-fable.md (the
findings with the FABLE-DECIDED fixes) + block-3-evidence.md (the
digest). The four musts:

### B3-01 — numeric property filters are wrong on both dialects
The compiler casts stored text at query time: Postgres raises on junk
(opaque 500) and compares at float4; SQLite turns junk into 0 and
silently returns wrong rows. FABLE-DECIDED FIX: a write-time DOUBLE
PRECISION projection (a numeric column maintained at ingest), so no
cast remains in the compiler; untyped property equality stays string
comparison (build==42 no longer matches 42.0 — the ruling); only
ordering operators use the numeric projection.

### B3-02 — ~= and =isnull= on a property compile to broken SQL
branch~=main becomes p.value ? ? (two args, one placeholder) — a 500
on both dialects (or a 400; the test decides). FABLE-DECIDED FIX: an
operator whitelist per field kind + a compile conformance matrix
(every field × operator, executed on both dialects); =isnull= on a
property is implemented as "key absent" rather than refused (the
ruling).

### B3-03 — transform plugins run inside the single SQLite write
transaction
A slow plugin stalls every write on the instance; each busy restart
re-invokes it. FABLE-DECIDED FIX: run the transform chain BEFORE the
transaction (spec 02's order is an observable order, not a
lock-holding order; a fail-closed transform stores nothing).

### B3-04 — the blob ledger has no owner
Mutated from 11 sites in 5 packages. The sweep marks three referrer
tables but the reconcile counts two, so a blob referenced only by
run_artifacts has its ledger row zeroed and deleted on every pass —
a quota bypass. FABLE-DECIDED FIX: the ledger gets an owner (one
package owns the mutation seam) + the reconcile counts all three
referrer tables.

## Method

Each must: the red test first (the failing behavior on both dialects
where applicable), then the fix, then green. The conformance matrix
(B3-02) is a new durable test.

## Gates

- The four red-then-green + the conformance matrix green on both
  dialects (SQLite tests + the PG test env where present)
- just test + the touched packages' focused suites
