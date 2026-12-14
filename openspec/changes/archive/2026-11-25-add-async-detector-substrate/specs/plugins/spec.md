# plugins Specification

## ADDED Requirements

### Requirement: The async park window (transient vs deterministic)

The system SHALL park a failing result whose async primary is
transiently unavailable or has not yet produced a fact (no attach;
the suggestion tiers under the declared fallback's identity), and
SHALL attach the declared builtin fallback IMMEDIATELY for every
deterministic cause — never parking a cause that cannot heal.

#### Scenario: Transient unavailability parks and recovers

- **WHEN** a project's async primary is selected, the producer is
  down or timed out or the fact is not yet stored, and the park
  window is enabled (triage.async_park_max > 0)
- **THEN** no defect attaches at that moment, a park row records
  the (result, type, producer, cause, first-sighting time), the
  triage queue carries the shape under the fallback identity, and
  the missing-facts sweep re-drives the match when the cause
  clears — the attach lands under the async primary

#### Scenario: Deterministic causes fall back instantly

- **WHEN** the classification is kill-switch-off, breaker-disabled,
  unregistered, or gated-off (the space-move instance: the
  project's current space no longer carries the js:s.* entry)
- **THEN** the declared builtin fallback resolves immediately (the
  defect mint carries match_source='fallback'), no park row is
  written, and an unknown classification reads deterministic — an
  unclassifiable unavailability never earns a park

#### Scenario: A healthy producer's no-fact is negative, never fallback

- **WHEN** the producer is healthy and declines to claim the
  result and the retry budget is spent
- **THEN** the park resolves with the negative-fact outcome
  recorded (never retried forever, never attached under the
  fallback — the availability fallback is for unavailable
  producers, not for refusing ones)

#### Scenario: The expiry fallback and the race

- **WHEN** a park outlives async_park_max or exhausts its ≤3
  re-enqueue attempts under an availability cause
- **THEN** the sweep attaches under the declared fallback in one
  transaction whose resolved_at compare-and-set wins exactly once
  — a concurrent resolution or replayed event no-ops (one attach;
  an existing defect's match_source is never rewritten)

### Requirement: The missing-facts sweep

The consumer's sweep loop SHALL drive the park re-enqueue pass
below consumer priority: one park unit per tick, chunked and
resumable from the rows' own next_attempt_at, with the attempt
counter stored on the park row and the 24h zombie reap.

#### Scenario: The bounds hold

- **WHEN** a park ages with the cause persisting
- **THEN** re-enqueues run at Δ = max(async_park_max/4, 5min), at
  most 3 attempts, the fallback resolution lands at
  min(attempts-spent, async_park_max), and a still-unresolved row
  older than 24h force-resolves expired with a log

#### Scenario: Restart resumes

- **WHEN** the process restarts mid-sweep
- **THEN** the parks' own (resolved_at, next_attempt_at, attempts)
  state drives the next discovery scan — no cursor to lose, no
  re-ask of a negative outcome

### Requirement: The facts re-key (fp_gen + detector_id, versioned)

result_fingerprints SHALL carry detector_id and fp_gen (TEXT NOT
NULL DEFAULT '' — '' is gen-0/builtin), key rows by (result_id,
fp_type, detector_id, fp_gen) retaining old generations until the
recompute's completion marker reaps them, and probe identity
through the full key so a producer-name (slug) reuse can never
match old facts.

#### Scenario: A slug reuse never matches

- **WHEN** a new producer registers a type name whose old facts
  exist and computes the same key bytes
- **THEN** its host-side hash differs (the domain tag embeds the
  producer id and generation) and its probes carry the new
  identity — the old rows and old claims are inert

#### Scenario: The legacy backfill and the crash-resume

- **WHEN** the migration runs on either dialect
- **THEN** existing rows read ('', '') via the column defaults (no
  data rewrite), a killed mid-flight migration reapplies whole
  (SQLite's transactional DDL / Postgres's tx), and the down
  migration drops versioned rows and restores the old key on both
  dialects — migration 00051 is never edited

### Requirement: The detector breaker and the per-failure cap

The system SHALL circuit-break a failing async producer per (org,
producer) — consecutive-failure trip, open means not called and
the deterministic fallback path, auto reset after a cooldown plus
an audited manual reset — and SHALL cap stored async types per
failure beyond the builtins.

#### Scenario: The breaker trips and recovers

- **WHEN** a producer fails N consecutive batches (error, timeout,
  or a CPU-pool budget breach — the signal the JS slice wires)
- **THEN** it is not called while open, its types classify
  breaker-disabled (immediate fallback), the trip and every reset
  (auto after cooldown, manual via the audited settings row) write
  audit rows, and a success resets the streak

#### Scenario: The cap enforces on three surfaces

- **WHEN** a policy enables more async types than
  triage.detector_max_types, or a producer answers more types than
  the cap for one result
- **THEN** the policy write is the honest 400 naming the cap, and
  the store drops the per-result overflow with a rate-limited log
  (the stored count never exceeds the cap beyond the builtins)

### Requirement: Host-side key hashing (the sandbox boundary)

Producers SHALL return readable Keys (capped, valid UTF-8) and the
host SHALL compute every stored hash as
sha256(domainTag(type, detector_id, fp_gen) || Key) — gen-0
builtins byte-identical to their legacy streams — with no hash
input, domain tag, or stored identity ever crossing the seam in
either direction.

#### Scenario: The builtins stay byte-identical

- **WHEN** the frozen normalizer corpus runs before and after the
  host-hash machinery lands
- **THEN** the four windows' and the message identity's stored
  hashes are unchanged (the legacy tags ARE the gen-0 tags)

#### Scenario: The seam carries text in, Keys out, nothing back

- **WHEN** a producer's batch is built and its answer stored
- **THEN** the request carries raw text fields only (no hash
  bytes, no tags, no other results' identities), the answer is
  read as a Key and hashed host-side, and no read API, preview, or
  error hands hash inputs back across the seam
