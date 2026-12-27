## 1. The cure (test only)

- [x] 1.1 The reference pin is a behaviour pin in `testRunReport.spec.ts`:
  green at the tip; the source pin it replaces is red at `1d5072dc`.
- [x] 1.2 J1 "the run's read held" states R10 below 1024: green at the tip at
  390 and 1440; red at `1d5072dc` at 390 light and dark.
- [x] 1.3 The whole files run once each: `auditFixCluster2.spec.ts` and
  `testRunReport.spec.ts` through the web gate, `loading-states.e2e.ts` on a
  fresh world.
