# Fix the usage view's instance plane: the org-scoped read answers blob_bytes 0 where the ledger holds 5009

## Why

The ledger's entry, carried VERBATIM as this change's WHY
(`openspec/FOLLOWUPS.md`, `## The verbose shard read (2026-11-30)`,
the paragraph `TWO REAL REDS`, the second red):

> `TestOrgsUsageViewOrgBound` (`it_orgs_tenancy_test.go:917`: "operator
> blob_bytes = 0, want the ledger union 5009"; 3 of 3 alone at 16 to 17 s,
> `$HOME/.tmp-ci/frb-usageview-alone.log`; in the 40 m run only in flight
> at the cut). The org-scoped usage view read by an instance-plane
> principal (`GET /api/v1/admin/usage?scope=org`) answers blob_bytes 0
> where the ledger's live union is 5009: the precomputed rollup (3cc630dc,
> 11-12; the usage-refresh job's Tick, `internal/ops/usage_refresh.go`)
> has no instance-plane row at read time, or the view reads the wrong
> one. Nothing touched the writers since 11-20; since when it was last
> green is the fix lane's bisect. A product red in the usage view's zone;
> BLOCKED on GLM's return (17:30) for the lane, its spec first.

The same section's envelope, also verbatim: the red reproduces alone,
under `-race`, on the quiet box, 3 of 3, at 16 to 17 s.

## What changes

- A READING FIRST (task 1): which commit turned the test red, and which
  of the candidate causes of design section 3 holds. The fix follows
  the reading; this proposal asserts no cause.
- The fix (task 2) lands in the zone the reading names: the server's
  usage read path, the rollup writer or the refresher, or, when the
  reading rules the test the stale party, the test alone.
- The test pin (task 3), red first: `TestOrgsUsageViewOrgBound`'s
  instance-plane leg reads a rollup state it has forced, never a state
  that depends on whether a boot pass has run.
- The spec delta states, for the storage capability, the test's
  obligation only; the instance-plane figures' law stays the archived
  requirement's (design section 4), restated nowhere.

## Impact

`internal/server` (the usage view and its test), possibly `internal/ops`
(the rollup writer, `usage.go`, `analytics.go`, `quota.go`), possibly
nothing in product code. No API shape change, no migration, no web
change. Docs ship with the change only if the reading changes a stated
behavior (`docs/self-hosting/database-storage.md` carries the delta
policy and is the file to check).
