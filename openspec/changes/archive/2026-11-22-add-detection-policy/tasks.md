# Tasks

- [x] 1. THE POLICY SHAPE + PARSE (the legacy spellings; the
      replace-not-union chains; the 400 on mixed) — incl. the
      mid-flight ACTIVE-SET ruling: enabled[] defaults to
      [top, bottom] (empty = the default, never "all"), the case
      windows are opt-in entries, the message identity is the
      always-on suggest backbone.
- [x] 2. THE VALIDATION + SETTINGS SURFACE (the ConfigSchema
      validation; the x-identity generation law; the CRUD planes
      incl. space/org reads + the org-plane write-path shape
      check flagged as a zone follow-up for internal/orgs).
- [x] 3. THE BEHAVIOR WIRING (the primary/fallback/suggest through
      the registry; proposed_by; the declared fallback under
      unavailability; the coherence law + the ungated-async
      fallback).
- [x] 4. THE SEED-FACTS JOB (the bounds: 30d/10k; resumable;
      below consumer priority — the sweep cadence; the window
      opt-in seeding without touching the active ones).
- [x] 5. Gates: the every-plane round-trip + the flip equivalence
      + the seed bound + the suites + the active-set gates.

## Fix round (the sonnet review — 4 must-fixes, 5 should-fixes)

- [x] MUST-FIX 1 — the x-identity PANIC: comparing walked knob values
      with `!=` on `any` panics on array/object knobs. FIXED:
      pathValuesEqual compares canonical JSON bytes (sorted map keys)
      with a reflect.DeepEqual fallback (detector_config.go). Gate:
      TestIdentityKnobCompositeValues (array [a]→[b], object knob,
      key-order stability, nil→array).
- [x] MUST-FIX 2 — the seed bound counted SEEDED not SCANNED (a null
      producer walked the whole 30d window). FIXED: the loop and the
      marker budget SCANNED rows (seed_job.go; marker records
      Scanned). Gate: TestSeedJobBoundCountsScannedNotSeeded (10,300
      in-window failures, null producer, exactly the 10k bound
      scanned, ≤ 10k/chunk producer calls, the re-run equally
      bounded).
- [x] MUST-FIX 3 — generation bumps were not idempotent (discovery
      re-deliveries re-bumped). FIXED: the marker records the config
      hash it bumped for; a re-delivery whose hash already matches is
      a no-op (detector_config.go BumpGenerationOnIdentityChange;
      seed_job.go bumpGenerationFromMarker). Gates:
      TestGenerationBumpIdempotent (triple re-delivery = one bump;
      a second real change bumps) + the discovery-twice coverage in
      TestSeedJobTriggersOnEnableAndIsIdempotent.
- [x] MUST-FIX 4 — detectors{} validated only on the instance plane.
      FIXED: fpCfgFor validates at READ — sanitizedDetectorConfigs
      drops unknown-detector / schema-failing entries with the
      fpPlaneWarn posture; a wholly-bad map reads as ABSENT and never
      clobbers the outer plane's good map (the cross-plane edge,
      completed this round). Gate: TestDetectorConfigSanitizedAtResolve
      (good+bad mix, wholly-bad, org-map inheritance, partial
      replace).
- [x] SHOULD-FIX 1 — the enabled-only-async comment/behavior
      mismatch: the Enabled field doc now states the ACTIVE-SET
      ruling (windows + async in ONE list, empty = the default).
- [x] SHOULD-FIX 2 — the legacy plugin_types cross-layer window
      leak: a legacy inner layer replaces the ASYNC half only; spelled
      windows inherit. Gate: TestLegacyPluginTypesReplacesAsyncOnly.
- [x] SHOULD-FIX 3 — fallback outside the active set (dead
      fallback): activeSyncTypes extends the seeding set with the
      DECLARED fallback's window. Gate:
      TestFallbackWindowJoinsActiveSet.
- [x] SHOULD-FIX 4 — projectScopeTx swallowing non-ErrNoRows: real
      read errors propagate; the resolver warns rate-limited and
      resolves without the tenant planes (never a 500).
- [x] SHOULD-FIX 5 — the LIKE 'project:%' underscore wildcard +
      marker GC: GenerationSnapshot and the GC scan use PREFIX
      BOUNDS (never LIKE); the hourly detectionMarkerGC deletes the
      gen/seed markers of deleted projects (conservative live-prefix
      rule). Gates: TestGenerationSnapshotUnderscoreProject +
      TestDetectionMarkerGC.
