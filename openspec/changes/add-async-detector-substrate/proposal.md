# Detector slice 4a: the shared async substrate

## Why (the canonical design's order: S3 ∥ S4a → S5 → S4b)

The code defers five machines to "the plugin/JS slices" that no
slice owns: the park window (seed_job.go's header names the
missing-facts sweep "a named later slice"; matcher.go:93
`matchTypeForInput` falls back IMMEDIATELY on every async-primary
unavailability — no park exists), the fp_gen/detector_id re-key
(seed_job.go:33-36 + detector_config.go:26-28 defer "the per-fact
fp_gen re-key" to "the plugin/JS slices' machinery"), the breaker
(fingerprint_hook.go tracks health but has no circuit), the
detector cap (the canonical's truncate-with-log is unwired), and
host-side key hashing (fingerprint_hook.go's seam still lets the
example hook mint its own hash — the "p\n" tag). Slice 5 (the JS
runtime) needs all of them; this slice is the shared substrate
under both async families (plugin hooks today, scripts from S5).

Also folded here — the substrate's missing core the reviews
surfaced: an async primary NEVER attaches today. `ladderResolveTx`
(custom_matcher.go:388) computes `FingerprintOfType`, which answers
"" for every async-placement type (fingerprint_types.go:195-198),
so the alias/defect probes run with an empty hash and miss; the
stored fact (the async type's only hash source,
`storedFactOfTx` matcher.go:348) is read only by the SUGGEST tier.
The consumer "owns the attach" in name only. 4a wires the ladder's
async read and the park around it.

## (1) THE PARK (the S4a review's item 1)

### The state (a table, not a column)

`result_fp_parks` (migration 00058, §3): one row per
(result, wanted async primary) —

```
result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE
org_id     VARCHAR(30) NOT NULL DEFAULT 'org_…' REFERENCES orgs(id)
project_id TEXT NOT NULL
fp_type    TEXT NOT NULL              -- the wanted async primary (plugin:/js:)
detector_id TEXT NOT NULL DEFAULT ''  -- the producer waited on ('' when none resolved)
fp_gen     TEXT NOT NULL DEFAULT ''   -- the generation the park wants ('' = current)
cause      TEXT NOT NULL              -- producer_down | timeout | no_fact_yet
attempts   INTEGER NOT NULL DEFAULT 0
parked_at  BIGINT NOT NULL            -- the FIRST park (never refreshed)
next_attempt_at BIGINT NOT NULL
resolved_at BIGINT                    -- NULL = parked (the CAS guard)
outcome    TEXT NOT NULL DEFAULT ''   -- '' | attached | fallback | negative | expired
PRIMARY KEY (result_id, fp_type)
INDEX (resolved_at, next_attempt_at)  -- the sweep's scan
```

Retention rides results (ON DELETE CASCADE — the GC ladder; no
parks-specific GC beyond the reap below). INSERT-ONLY on conflict
(the seed-job discipline: `ON CONFLICT (result_id, fp_type) DO
NOTHING`) — a re-polled event while still parked writes nothing;
`parked_at` measures the window from FIRST sighting.

### The classification (who decides park vs fallback)

`matchTypeForInput` (matcher.go:93) grows the classifier — the ONE
place that resolves an async selection answers
`(cause, deterministic)`:

| cause | detection point | deterministic? |
|---|---|---|
| `kill_switch_off` | the JS runtime gate (`triage.js_detectors`, S5's boot key; until S5 wires it, js: names read `unregistered` — the canonical: a switched-off runtime's entries "resolve as unregistered") | yes |
| `breaker_disabled` | the breaker state for the producer (§4; the availability probe consults it) | yes |
| `unregistered` | the registry: no producer owns the name (`DetectorOfType`/owner miss; malformed names never reach here — they never validate) | yes |
| `gated_off` | the enabled-list miss (`cfg.PluginTypes` lacks the selection — matchTypeForInput's existing `!enabled` arm; the SPACE MOVE is this cause's canonical instance: the project's current space no longer carries the js:s.* entry, fpolicy.go's spaceFingerprintPolicyTx reads the NEW space; the move/ungroup itself is audited by the spaces machinery) | yes |
| `producer_down` | the hook health map says the owning producer's last batch errored (fingerprint_hook.go's `setHookHealth` — extended to record the failure KIND) | no (transient) |
| `timeout` | the health record's timeout kind (the `FingerprintHookTimeout` breach — distinct from an error answer) | no (transient) |
| `no_fact_yet` | the producer is healthy but the result's stored fact is absent (the ladder's gen-aware read answers "") | no (transient) |
| unknown | the classifier's default arm | yes (treated deterministic — immediate fallback, NEVER park: an unclassifiable unavailability must not earn an hour of park) |

### The attach path's new shape (consumer `processResult` →
### `matchResultTx`, and the ingest stamp unchanged)

- DETERMINISTIC cause ⇒ the declared builtin fallback resolves
  IMMEDIATELY (today's `cfg.Fallback`/derivation behavior — the
  branch matcher.go:111-114 keeps its semantics, now cause-labeled)
  and the mint under it writes the defect with
  `match_source='fallback'` (the enum work below). No park. NEVER
  an hour of park for a cause that cannot heal.
- TRANSIENT cause ⇒ the ladder reads the stored fact
  (`ladderResolveTx` gains: an async-placement type's hash comes
  from `storedFactOfTx` — gen-aware per §3 — never
  `FingerprintOfType`): fact present ⇒ attach as usual; fact
  absent ⇒ NO attach, the PARK row inserts (same tx), and the
  suggestion tiers mint under the DECLARED FALLBACK's identity
  when one is spelled (else the legacy derivation — exactly
  today's fallback identity, so the triage queue keeps showing the
  shape while parked). "The result parks (suggestions only)."
- The ingest stamp (`MatchFailureTx`, matcher.go:403) is UNTOUCHED:
  async primaries already stamp nothing (the early return at :427)
  — the consumer owns the attach, now for real.

### Who attaches on expiry (the race answer)

The SWEEP (§2), never the live attach path: the attach path only
ever parks or attaches under a fact it can see. The sweep resolves
a park inside ONE transaction: re-classify → re-drive
`matchResultTx` (asyncTypes=true — the ONE resolution engine; the
result's texts re-read from the data plane) → the park's
UPDATE (attempts/outcome/resolved_at) in the SAME tx. THE RACE
ANSWER: `resolved_at` is a compare-and-set (`UPDATE … WHERE
resolved_at IS NULL` inside the tx that attaches) — a concurrent
resolution (a second sweep tick, a re-polled event, the retriage
pass) either finds the row resolved and no-ops, or loses the row
lock and no-ops; the attach itself is idempotent by the occurrences
unique constraint + the match-link gate (attachMatchTx consults
the current holder — a foreign holder keeps its primary), the
existing replay laws. A park whose result was pruned/hidden
resolves `expired` on the next sweep (the CASCADE may already have
taken the row — the reap tolerates both).

### async_park_max (the window knob)

`triage.async_park_max_ms` (triage.yaml + env
TESTORAMA_TRIAGE_ASYNC_PARK_MAX_MS; the settings.go house pattern —
`*int`, default 3_600_000 = 1h; bounds 0…86_400_000). 0 DISABLES
the park: every transient unavailability resolves as the
deterministic path does (immediate fallback) — the knob is the
operator's dial between "wait for the async truth" and "never
wait". The bound ties to the reap horizon (24h) — the validation
refuses beyond it.

### match_source='fallback' (the enum, tied to its consumers)

`defects.match_source` carries a CHECK today
(00002: `IN ('computed','override')`, reaffirmed by 00055's
rebuild) — migration 00058 relaxes it to
`IN ('computed','override','fallback')` (Postgres: constraint
swap; SQLite: the 00055 table-rebuild recipe). The write rule: a
defect MINTED by the fallback tier (deterministic cause, or a
park's expiry resolution under an availability cause) is BORN
`match_source='fallback'`; attaching to an EXISTING defect never
rewrites its match_source (the survivor's never-flips law). The
read-side rules, each pinned to its consumer:

- models.go:182 (`Defect.MatchSource`): shape unchanged (TEXT); the
  vocabulary gains the word.
- The identity predicates — `activeDefectByFingerprintTx`
  (matcher.go:430, `match_source = 'computed'`) and
  `activeDefectByMessageKeyTx` (matcher.go:566) — become
  `match_source IN ('computed','fallback')`: a fallback-born
  defect is formula-computed (it must receive recurrences and serve
  as a message-tier candidate); only 'override' abandons the
  computed shape.
- The no-resurrection gate (00057's override law) is untouched —
  'fallback' never enters it.
- `composerPatterns` (defect_issues.go:296-306): 'fallback' takes
  the GENERATED-pattern path (like 'computed'); only 'override'
  reads PatternOverride.
- THE OVERRIDE-HOLDS-NO-SUGGESTIONS RULE (fingerprint_aliases.go:
  144-160): unchanged and explicitly NOT extended — 'override'
  defects hold no suggest-role claims; 'fallback' defects DO
  (they are formula defects; the message hint is theirs to give).
- The UI: the defect registry row and overview render the fallback
  chip beside the override chip ("matched via the declared fallback
  while the primary was down") — the minimal web delta, the
  canonical's "shown on the defect".

## (2) THE SWEEP (the missing-facts pass)

A new step in the consumer's sweep loop (`sweepOnce`, consumer.go:
530 — the seedSweepTick precedent): `parkSweepTick`.

- **THE BOUNDS** (the canonical's 5min/24h/≤3, reconciled): the
  per-park retry interval Δ = max(async_park_max/4, 5min) (default
  1h ⇒ Δ=15min; a 0 park window never ticks — parks are off). A
  park resolves when EITHER its attempts are exhausted (≤3
  re-enqueues) OR its age ≥ async_park_max — whichever comes first
  (defaults: 3×15m = 45m < 1h ⇒ attempts bind; a longer window
  stretches Δ, a shorter one lets the age bound bind first). The
  24H REAP: a still-unresolved park older than 24h force-resolves
  `expired` + logs (the zombie horizon — the fallback should have
  landed at async_park_max; stuck rows are evidence, not state).
- **THE RESOLUTION RULES** (per re-enqueue, one tx per park):
  re-classify; if the fact now exists (gen-aware read) → re-drive
  the ladder (`matchResultTx`, asyncTypes=true) → outcome=
  `attached` (or, on a genuine miss, the suggestion tiers mint and
  the park resolves `attached`-shaped: `negative` with the queue's
  row standing — a miss is an answer); if still no fact and the
  cause is an AVAILABILITY cause (producer_down/timeout) and the
  budget/age is spent → the FALLBACK attach, outcome=`fallback`;
  if the cause is `no_fact_yet` and the budget is spent → outcome=
  `negative` — THE NEGATIVE-FACT OUTCOME, recorded so no-fact is
  never retried forever: the primary is AVAILABLE and declining to
  claim this result; attaching under the fallback would over-attach
  a shape the primary deliberately does not own (the availability
  fallback is for unavailable producers, not for refusing ones).
  Attempts bump (attempts+1, next_attempt_at=now+Δ) only in the tx
  of a completed re-enqueue that did not resolve.
- **THE ATTEMPT COUNTER'S STORAGE**: the park row's `attempts`
  column (above) — not a marker row, not memory: the counter must
  survive restarts with the park it counts.
- **IDEMPOTENCE**: the (result_id, fp_type) PK + insert-only
  conflicts (the seed-job law); the resolved_at CAS; the attach's
  own replay gates. A crash mid-unit leaves either the untouched
  park (the tx rolled back) or the resolved one — never a half.
- **BELOW-CONSUMER PRIORITY + THE SINGLE-RUNNER GUARD**: one park
  unit per sweep tick (the seed discipline — the poll path is
  never blocked); the lazy queue under an in-process mutex; the
  outbox consumer is the deployment's single async driver (the
  seed job's stated posture), and the resolved_at CAS is the
  cross-process belt for any future multi-driver world.
- **CHUNKED/RESUMABLE**: discovery scans
  `resolved_at IS NULL AND next_attempt_at <= now ORDER BY
  next_attempt_at LIMIT 500` (a chunk per tick; the index carries
  the scan); a restart resumes from the rows' own next_attempt_at
  (no cursor to lose).
- **CAUSES-CLEARED DETECTION**: the re-classification IS the probe
  — the registry (unregistered cleared?), the breaker state
  (breaker_disabled cleared?), the enabled list (gated_off
  cleared?), the health record (producer_down/timeout cleared?),
  and the gen-aware fact read (no_fact_yet cleared?). Cheap point
  probes, no producer calls.

## (3) THE MIGRATION (00058 — the re-key; never edit 00051)

### The ruling: VERSION, not replace

The PK becomes `(result_id, fp_type, detector_id, fp_gen)` with old
generations RETAINED until the recompute completes. JUSTIFICATION:
(a) the freeze law — stored facts are never rewritten, and a
generation change must INSERT, not UPDATE; (b) the crash window —
a replace (DELETE+INSERT per chunk) leaves a half-migrated project
whose (project, fp_type, hash) probes read a MIX of old and new
rows (the silent over-split the flip law exists to prevent);
version+gen-filtered reads never mix generations; (c) the slug-reuse
law needs old rows INERT, not merely deleted — a reused producer
name must never match old facts even before any recompute runs;
(d) both dialects pay one table rebuild either way — replace buys
no portability. The RETENTION: old-generation rows are reaped by
the hourly marker-GC family (detectionMarkerGC's pattern) once the
owning project's recompute marker completes — S5/S4b's activation
flows write those markers; until then nothing reaps (the safe
default is retention).

### The schema (both dialects)

- `result_fingerprints` gains `detector_id TEXT NOT NULL DEFAULT
  ''` and `fp_gen TEXT NOT NULL DEFAULT ''` — the LEGACY BACKFILL
  is the DEFAULT itself: existing rows read ('', '') = gen-0 /
  builtin (the canonical: "'' is gen-0/builtin"; no UPDATE pass,
  no data rewrite). The PK rebuilds to the four-column key; the
  reverse index REBUILDS as `(project_id, fp_type, detector_id,
  fp_gen, hash)` — every shape probe spells the FULL identity
  (builtin probes pass the ('','') constants; the alternate-anchor
  and related surfaces are builtin-only and ride the same
  constants). What `ix_result_fp` READS therefore changes
  semantically: a probe for a producer-namespaced hash can never
  land on another producer's or generation's row — a slug reuse
  cannot match old facts BY KEY, and (belt to the suspenders) the
  host-side domain tag (§5) makes the HASHES themselves
  producer-namespaced, so even the claim surfaces keyed
  (project, fp_type, fingerprint) — which stay unchanged — never
  cross producers.
- Postgres: ADD COLUMN ×2, drop the PK constraint, add the new one,
  drop/create the index — one migration, one tx.
- SQLite: the PK change is a TABLE REBUILD (the 00055 recipe:
  create `_new`, copy, drop, rename — inside the goose tx; SQLite
  DDL is transactional, so the crash-resume story is the tx's own
  atomicity: a crashed migration reapplies whole).
- DOWN: delete rows where `detector_id <> '' OR fp_gen <> ''`
  (versioned rows cannot survive the old PK), rebuild back to
  `(result_id, fp_type)` + the old three-column index. Stated,
  tested on both dialects (the house rule: every migration ships
  its down).
- `result_fp_parks` (§1) and the `defects.match_source` CHECK
  relaxation (§1) ride the SAME migration number — three schema
  concerns, one slice, one ordering point (00058; 00051 is closed
  history).

### The write/read sweep of the re-key (the code sites)

Every facts INSERT stamps the identity: `SeedResultFingerprintsTx`
+ `syncDetectorFacts` (facts.go) write ('', '') — the sync
builtins are gen-0 formula-owned; `StorePluginFacts` (facts.go:
276) + the seed job's async path (seed_job.go:417-445) write the
PRODUCING hook's id + its current generation marker ('' until a
bump exists). Every identity READ passes it:
`storedFactOfTx` (matcher.go:348 — now (result, type,
detector_id, fp_gen)), `resultFactsTx`/`resultFactsIncompleteTx`
(facts.go — the completeness probe stays the ACTIVE-set count),
the alternate-anchor join (related.go — builtin constants), the
claims-for-every-type reads (fingerprint_aliases.go — the stored
hashes are already namespaced, the shapes ride them verbatim).
THE SEED-JOB BOUNDARY: 4a owns the RE-KEY (schema, writes, reads,
reap); the js/plugin ACTIVATION flows that mint non-empty
generations are S5's and S4b's (4a's async writes use the hook id
as detector_id — e.g. "example:failing-file" — until the
detectors table lands; the boundary is stated so they extend, not
re-key).

## (4) THE BREAKER + THE DETECTOR CAP

### The breaker (per producer)

- **SCOPE + STORAGE**: per (org_id, producer id) in the CONSUMER'S
  memory (the single async driver) — `map[breakKey]breakerState`
  under the hook mutex's sibling; transitions write audit_log rows
  (action `detector.breaker.trip` / `detector.breaker.reset`,
  target the producer id, org-scoped; the audit is the persistent
  record — the breaker itself is machinery state, not a settings
  row).
- **THE FAILURE SIGNALS**: the per-batch outcome the consumer
  already observes (fingerprint_hook.go's `runFingerprintHooks`):
  `ok | error | timeout`, PLUS `budget` — the 250ms breach
  measured FROM THE CPU-POOL SLOT (S5's pool; 4a's enum and
  counting accept it now, the pool wires it later — the stated
  boundary; a budget breach is a failure like any other: no facts
  stored + the breaker counts).
- **TRIP**: N CONSECUTIVE non-ok outcomes (N =
  `detector_breaker_threshold`, default 5, bounds 2…100 — a
  success resets the streak; the consecutiveness is the window).
  While open the producer is NOT CALLED and its types classify
  `breaker_disabled` (deterministic → immediate fallback, §1).
- **RESET/RE-ENABLE**: AUTO after the cooldown
  (`detector_breaker_cooldown_ms`, default 600_000 = 10min,
  bounds 60_000…86_400_000) — one probe batch re-enters, a failure
  re-trips at once; MANUAL via the admin settings row
  `triage.detector.breaker:<org>:<producer>` = `{"resetAt": ms}`
  (an audited settings write through the existing admin surface;
  resetAt > lastTripAt reads as closed). Both paths audit.
- **THE KILL-SWITCH RELATIONSHIP**: the switch (S5's
  `triage.js_detectors`) keeps the runtime from EVER instantiating
  — its types read unregistered (immediate fallback, no breaker
  exists to trip); the breaker is for a RUNNING engine that fails.
  Auto-recovery is the difference; one never substitutes for the
  other, and there is exactly one switch (the canonical's law).

### The detector cap

- **THE LIMIT**: stored async types per failure beyond the builtins
  ≤ `detector_max_types` (triage.yaml + env; default 8, bounds
  1…16 — the enabled-list's own 16-entry cap stays the outer
  bound).
- **ENFORCEMENT (three surfaces)**: (a) the policy WRITE — a layer
  whose enabled[] lists more async-family entries than the cap is
  the honest 400 (fpolicy.go's validateDetectionFields + the
  query/settings.go mirror, message naming the cap); (b) the STORE
  — `StorePluginFacts` drops a result's async facts beyond the cap
  with a rate-limited log (the truncate-with-log: a producer
  registering more types than the cap never grows rows past it);
  (c) the per-failure stored count rides (b) — the millions bar's
  async ceiling is enforced where rows would appear.

## (5) THE HOST-SIDE KEY HASHING (the exact boundary)

- **THE LAW**: producers return READABLE KEYS — the seam's answer
  field is READ AS A KEY from this slice on (≤512B, valid UTF-8,
  the Key-cap law); the HOST computes and stores
  `hex(sha256(domainTag || key))` where `domainTag(type,
  detector_id, fp_gen)` is the producer-namespaced tag: gen-0
  builtins keep the LEGACY tags byte-for-byte (v1\n / v2\n / m1\n
  — the equivalence oracle holds; their "producer" is the formula
  itself, ''), and every async family's tag embeds the producer id
  + generation, so a slug reuse or a generation bump yields
  different hashes FROM THE SAME KEY by construction. No producer
  ever mints a stored hash again.
- **THE SEAM MIGRATION**: `FingerprintHook`'s contract comment
  flips (the Hash field is a Key); `ExampleFailingFileHook`
  migrates to return its raw file-identity key (the self-hashed
  "p\n" form dies). Pre-4a example facts ('', '') never match the
  new namespaced hashes — the versioned PK absorbs the break (the
  demo-scale rows go inert, the hourly reap collects them; stated
  in the migration notes, no backfill owed).
- **WHAT THE SANDBOX NEVER SEES (the boundary, exhaustively)**:
  IN — request batches carry raw text fields ONLY (status, message,
  trace, stable_key — the FingerprintRequest shape, the 16KB caps
  riding S5): no hash bytes, no domain tags, no stored identity of
  this or any other result; the batch array is never shown to user
  code (the existing purity law). OUT — Keys: readable, capped,
  validated strings. NEVER BACK — the host's hash function, its
  tags, and any stored hash cross to no producer: no read API, no
  preview, no error message hands hash INPUTS across the seam (the
  hash is opaque; equality is the only observable). The preview's
  shuffled double-run (S5) enforces the Key's purity; this slice
  builds the wall it assumes.

## The oracles (the gates)

1. **The park semantics**: transient parks + recovers (a
   producer_down park attaches when the producer answers within
   the budget); deterministic falls back INSTANTLY (each of the
   four causes, the classification asserted — including the
   unknown arm); the no-fact park resolves `negative` (never a
   fallback attach); the expiry fallback writes
   match_source='fallback' (the mint) and never rewrites an
   existing defect's source; the race (a concurrent resolution
   loses the CAS, one attach, replay idempotent); the parked
   result's queue row carries the fallback identity.
2. **The sweep**: the bounds (Δ, ≤3, async_park_max, the 24h
   reap) pinned by clock-injected tests; the attempt counter
   survives a restart; the chunked discovery resumes; the
   negative-fact outcome recorded (a second sweep tick does not
   re-ask).
3. **The migration**: crash-resume on both dialects (a killed
   mid-flight migration reapplies whole); the legacy rows read
   ('',''); the gen-aware probe never crosses producers or
   generations (the slug-reuse pair: same key bytes, different
   producer ⇒ different stored hash ⇒ no claim match); the down
   migration round-trips on both dialects; 00051 untouched
   (history read-only).
4. **The breaker + cap**: trip at N consecutive (a success
   resets), open ⇒ not called + immediate fallback, auto-reset
   after cooldown, the manual settings row, the audit rows written
   (trip + both reset paths); the cap's three surfaces (the 400,
   the truncate-with-log, the stored count).
5. **The host hash**: the builtins byte-identical (the frozen
   corpus — v1/v2/m1 streams unchanged); the async hash
   namespaced (same key, different producer/gen ⇒ different
   stored hash); the example hook's migration (raw key out, host
   hash stored); the boundary (no hash input crosses the seam —
   the request-shape assertion over the test double).
6. **The ladder**: an async primary with a stored fact ATTACHES
   (the substrate's core fix — the green path that never existed);
   the suggest tier's async read unchanged; the ingest stamp still
   stamps nothing for async primaries.
7. The suites: `just testf Park`/`Sweep`/`Breaker`/`Facts`/
   `Consumer`/`Matcher` (internal/triage) + the migration tests
   both dialects + `just build`; full suites once, post-review,
   per the lane law.

## What does NOT change

- The sync builtins' formulas and stored bytes (oracle 5).
- The policy planes' shape/dialects/chain (the cap adds a bound,
  not a field).
- The suggestion lifecycle, the claims surfaces' keys (the hashes
  nameSpace beneath them), the seed job's bounds and marker
  discipline.
- The JS runtime, the detectors table, the org-isolation model —
  S5's; the plugin wire — S4b's; 4a only builds the substrate they
  stand on (the detector_id values they will write are the stated
  boundary).

## The re-approval's one spot (folded): the match_source read-side sweep COMPLETE

- THE CITE FIXED: `activeDefectByFingerprintTx` lives at
  defects.go:435 (the `'computed'` predicate's real home), not
  matcher.go:430 (which is MatchFailureTx).
- THE FOUR UNNAMED PREDICATE SITES, ruled:
  - defects.go:435 — the real home; the identity predicate widens to
    `IN ('computed','fallback')` per the fold.
  - fingerprint_backfill.go:226 — the message-key backfill scan
    widens the same way (a fallback-born defect participates).
  - custom_patterns.go:490 — the override UPDATE's
    `WHERE match_source='computed'`: **THE RULING — fallback-born
    defects NEVER take a pattern override** (the override path
    requires a computed defect; a fallback birth is the engine's
    honest "I could not compute" — a human pattern on top would
    claim a precision the birth never had; supersede via a new
    computed defect or resolve manually).
  - custom_patterns.go:520 — the revert therefore always writes
    `'computed'` (only computed defects ever held `'override'`).
- THE PARTIAL INDEX: `ix_defects_message_key`
  (`WHERE message_key <> '' AND match_source = 'computed'`) cannot
  serve the widened `IN` predicate — **00058 rebuilds it in both
  dialects** with the widened predicate.
- THE REBUILD BASE: the SQLite CHECK relaxation copies **00057's
  shape** (the current defects table — 00055's is two migrations
  stale); the Postgres constraint name pinned in 00058.
