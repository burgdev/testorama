# Detector slice 4a: the shared async substrate

## Why (the canonical design's order: S3 ∥ S4a → S5 → S4b)

The code defers five machines to "the plugin/JS slices" that no slice
owns (seed_job.go:33-36, detector_config.go:28, fingerprint.go:84-86)
— slice 5 (the JS runtime) needs all of them.

## What changes

- THE PARK WINDOW: triage.async_park_max — park only TRANSIENT causes
  (a timeout, the producer temporarily down); the four deterministic
  causes (kill switch off, breaker-disabled, type unregistered, a
  space move) attach the fallback IMMEDIATELY with
  match_source='fallback'.
- THE MISSING-FACTS SWEEP: the re-enqueue pass for parked results
  whose causes cleared.
- THE MIGRATION: fp_gen + detector_id on the facts table (TEXT NOT
  DEFAULT '', per the dedup rule) + the re-key story under the
  current primary key.
- THE BREAKER: the per-detector failure circuit (the engine
  failures' guard).
- THE DETECTOR CAP: the per-org/per-plane limit.
- HOST-SIDE KEY HASHING: the Keys hashed by the host only (the
  sandbox never sees a hash input).

## The oracle

The park semantics' tests (transient parks + recovers; deterministic
falls back instantly); the sweep's re-enqueue; the migration's
crash-resume; the breaker's trip/reset; the cap's enforcement.
