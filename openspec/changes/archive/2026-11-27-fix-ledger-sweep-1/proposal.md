# fix-ledger-sweep-1: four small ledgered debts, closed in one pass

Not product work. Four items the ledger (`openspec/FOLLOWUPS.md`) carries
with their diagnosis, small enough to close together in two disjoint
zones. The standing queue's larger items are blocked or need a spec
first; these need only the diagnosis they already have.

## The items

1. **A date bomb in `internal/ops` (test only).** `TestUsageHistoryAll`
   seeds usage snapshots on two fixed days (2026-11-09 and 2026-11-10)
   and asks `UsageHistoryAll(ctx, d, 14)` for the trailing fourteen days
   from now, so it has failed since 2026-11-24. Fix: seed relative to the
   clock, or freeze time.
2. **The detector-registry fallback message (server copy).**
   `routes_detectors.go` answers "the JS detector registry is not wired on
   this server": a lowercase start, no full stop, and the policy picker's
   editor splices it after "still work.". Fix: a full sentence that
   stands alone.
3. **The Pinia capture hardening (spec only).** The editor's specs had a
   load flake with a real cause: `setProfile` wrote into whichever Pinia
   was active. The fix captures the form's store; the re-check named the
   remaining window and its three-line closure: create a Pinia in
   `mountForm`, mount with it, capture with `useAuthStore(pinia)`.
4. **The suggestions' longest row (a visible gap).** At 1440,
   "confidence: not declared" touches the Move up button on
   `plugin:long-named-plugin-for-triage`. Fix: a column gap on
   `.dpc-row` in `DetectionPolicyChain.vue`.

## Zones

Go (items 1 and 2): `internal/ops/usage_rollup_test.go`,
`internal/server/routes_detectors.go` and any test asserting that
message. Web (items 3 and 4): `web/tests/detectionPolicyForm.spec.ts`,
`web/src/components/settings/DetectionPolicyChain.vue`. Disjoint.

## Out of scope

Everything else in the ledger, including the typed check mark (the
owner's call) and the sandbox pool tests' budgets.
