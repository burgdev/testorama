# Tasks

- [ ] 1. The ops usage test's fixtures seeded relative to the clock (or time frozen): red on today's date before, green after, and green with the clock advanced past a month. ZONE: `internal/ops/usage_rollup_test.go`.
- [ ] 2. The fallback message a full sentence: "The JS detector registry is not wired on this server." (or better wording that stands alone); every test asserting the old text updated. ZONE: `internal/server/routes_detectors.go` and its tests.
- [ ] 3. The Pinia capture hardened: `mountForm` creates a Pinia, activates it, mounts with it and captures the store from it; `setProfile` before `mountForm` still throws. ORACLE: the two specs three times each under load, no failure. ZONE: `web/tests/detectionPolicyForm.spec.ts` (and `jsDetectorsEditor.spec.ts` if it mounts the same way).
- [ ] 4. The suggestions' column gap: at 1440 on the longest row the confidence text no longer touches Move up, both themes; the 390 tier unchanged. ORACLE: a screenshot pair and a measurement. ZONE: `DetectionPolicyChain.vue`.
- [ ] 5. Gates (Go: build, vet, the two packages' tests; web: build, eslint, the specs, the law gate), one fresh-context review per zone, landing by pathspec, archive.
