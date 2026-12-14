# Tasks

- [x] 1. The ops usage test's fixtures seeded relative to the clock (or time frozen): red on today's date before, green after, and green with the clock advanced past a month. ZONE: `internal/ops/usage_rollup_test.go`.
- [x] 2. The fallback message a full sentence: "The JS detector registry is not wired on this server." (or better wording that stands alone); every test asserting the old text updated. ZONE: `internal/server/routes_detectors.go` and its tests.
- [x] 3. The Pinia capture hardened: `mountForm` creates a Pinia, activates it, mounts with it and captures the store from it; `setProfile` before `mountForm` still throws. ORACLE: the two specs three times each under load, no failure. ZONE: `web/tests/detectionPolicyForm.spec.ts` (and `jsDetectorsEditor.spec.ts` if it mounts the same way).
- [x] 4. The suggestions' column gap: at 1440 on the longest row the confidence text no longer touches Move up, both themes; the 390 tier unchanged. ORACLE: a screenshot pair and a measurement. ZONE: `DetectionPolicyChain.vue`.
- [x] 5. Gates (Go: build, vet, the two packages' tests; web: build, eslint, the specs, the law gate), one fresh-context review per zone, landing by pathspec, archive.

Landed at `b9c6d00e`. Reviewed approving (two non-blocking notes: the fallback message is now the only full sentence in its file, justified by its being spliced into the editor's sentence; an optional title attribute on the ellipsised confidence text, not done). Gates green on an isolated copy: Go build, vet, gofmt, the ops and server tests; the web build, eslint, 299 tests; zones and vocabulary. The deltas stay unsynced like the earlier archives.
