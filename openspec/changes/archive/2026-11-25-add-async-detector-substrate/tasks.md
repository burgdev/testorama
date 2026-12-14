# Tasks

- [x] 1. THE MIGRATION (00058, both dialects, never editing 00051):
      result_fingerprints gains detector_id + fp_gen (TEXT NOT
      NULL DEFAULT '' — the legacy backfill IS the default), the
      PK rebuilds to (result_id, fp_type, detector_id, fp_gen)
      (VERSION ruling: old generations retained until the
      recompute's marker, reaped by the hourly GC family), the
      reverse index rebuilds as (project_id, fp_type,
      detector_id, fp_gen, hash); the result_fp_parks table (§1's
      shape, the sweep index); the defects.match_source CHECK
      relaxes to ('computed','override','fallback') (SQLite: the
      00055 rebuild recipe; PG: the constraint swap); the DOWN
      path (versioned rows deleted, old PK/index restored) tested
      on both dialects.
- [x] 2. THE CLASSIFIER + THE LADDER'S ASYNC READ:
      matchTypeForInput answers (type, cause, deterministic) with
      the eight-arm table (kill_switch_off/breaker_disabled/
      unregistered/gated_off deterministic; producer_down/timeout/
      no_fact_yet transient; unknown reads deterministic —
      immediate fallback, never park); ladderResolveTx reads the
      gen-aware stored fact for async-placement types (never
      FingerprintOfType's ""); the deterministic path resolves the
      declared fallback immediately and the mint writes
      match_source='fallback'.
- [x] 3. THE PARK + THE RACE: matchResultTx's transient-no-fact
      branch inserts the park row (insert-only conflict, parked_at
      = first sighting) and mints the suggestion tiers under the
      fallback's identity; the match_source read-side rules (the
      two identity predicates → IN ('computed','fallback');
      composerPatterns' generated path; the override rule
      untouched — fallback defects DO hold suggest claims); the
      RegistryRow/Overview fallback chip.
- [x] 4. THE SWEEP: parkSweepTick in sweepOnce (one unit per
      tick, the lazy queue under mutex, the resolved_at CAS as the
      cross-process belt); Δ = max(async_park_max/4, 5min), ≤3
      attempts, age ≥ async_park_max ⇒ the fallback resolution,
      the 24h zombie reap; the outcome rules (attached | fallback
      for availability causes | negative for no_fact_yet |
      expired); the chunked discovery (resolved_at IS NULL AND
      next_attempt_at <= now, LIMIT 500) + restart resume; the
      causes-cleared re-classification probes.
- [x] 5. THE CONFIG SURFACE: triage.yaml + env — async_park_max_ms
      (default 3_600_000, bounds 0…86_400_000, 0 = park off),
      detector_breaker_threshold (5, 2…100),
      detector_breaker_cooldown_ms (600_000, 60_000…86_400_000),
      detector_max_types (8, 1…16) — the settings.go house
      pattern (strict yaml, env overlay, validate()).
- [x] 6. THE BREAKER: the (org, producer) state in the consumer,
      the outcome enum (ok/error/timeout/budget — the 250ms
      CPU-pool signal accepted now, wired by S5), N-consecutive
      trip (a success resets), open ⇒ not called +
      breaker_disabled classification, auto-reset after cooldown,
      manual reset via the audited settings row
      triage.detector.breaker:<org>:<producer>, the audit rows on
      every transition.
- [x] 7. THE CAP: the policy-write 400 (enabled[]'s async entries
      beyond detector_max_types — fpolicy + the query mirror),
      StorePluginFacts' per-result truncate-with-log, the stored
      count riding the store gate.
- [x] 8. THE HOST-SIDE HASHING: the seam contract flips (the
      answer field is a Key — ≤512B, valid UTF-8); hostHash =
      hex(sha256(domainTag(type, detector_id, fp_gen) || key)),
      gen-0 builtins byte-identical (the legacy tags);
      ExampleFailingFileHook returns its raw key (the "p\n"
      self-hash dies; the old demo rows go inert under the
      versioned PK — stated, no backfill); every facts INSERT
      stamps the identity (sync ('',''), async the hook id + gen
      marker); every identity read passes it (storedFactOfTx,
      resultFactsTx's callers, the completeness probe's active
      count).
- [x] 9. GATES (the oracles): the park semantics (transient
      recovers; each deterministic cause instant; no-fact ⇒
      negative, never a fallback attach; expiry mint writes
      'fallback' and never rewrites; the race loses the CAS);
      the sweep bounds by clock injection + the restart resume +
      the negative outcome not re-asked; the migration's
      crash-resume + slug-reuse no-match + down round-trip on
      both dialects; the breaker trip/reset/audit + the cap's
      three surfaces; the host hash's builtin byte-identity +
      async namespacing + the seam boundary assertion; the async
      primary's green-path ATTACH (the ladder fix); focused
      `just testf` suites + `just build`; full suites once,
      post-review.
