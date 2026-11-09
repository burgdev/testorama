# Defect fingerprint scope + anchor: case_scoped off by default, root-cause signatures, the registry bulk MERGE

## Why

Three fresh owner rulings on the triage fingerprint model (the
add-triage-signature-ux lineage, archived 2026-11-04; this change
extends that spec's capability):

1. verbatim: "Do not use test cases in the fingerprint, other better
   make it optional as global and project setting. In my case I dont
   want it." — the case stable key LEAVES the fingerprint hash by
   default; a `case_scoped` knob ships as a GLOBAL config key plus a
   per-project settings override, default OFF (the owner's stated
   posture).

2. verbatim: "I agree with the two different paths it should be two
   defects." — the conquest-vs-orthanc shape (different first message
   line + different fixture entry frames over the same raise chain)
   stays TWO defects; no merge-by-message-normalization default.

3. verbatim: "Yes, I agree TOP matching is what we usually want. But
   maybe we can do bottom as well and just show it as info, or we can
   chose top or bottom depending on fail type, e.g. broken are usally
   other issues (maybe better BOTTOM, fails are usually TOP). We could
   add a settings which could be set. Default TOP for both .." — a
   `signature_anchor` knob (`top` default for both statuses |
   `bottom` | `auto`: broken -> BOTTOM, failed -> TOP), and the
   BOTTOM-anchored "root-cause signature" is always computed and
   surfaced as info on the defect + suggestion signature card, never
   the matching key unless the knob says so.

4. verbatim (addendum 2): "when I view the bottom root cause (which
   gives me a list of test in it), it should allow fast merge" — the
   root-cause signature surface carries a FAST MERGE affordance: one
   verb merges every open defect sharing that root-cause signature
   into the survivor. Design call on the survivor rule: THE VIEWED
   DEFECT is the survivor (the human is looking at it; the context IS
   the pick — zero extra UI, and the strip states the counts so a
   mispick is visible before firing). The pattern-override law applies:
   the merged pattern must keep them attached going forward; open
   suggestions riding the chain absorb when the merged pattern covers
   them, the rest stay queued honestly.

Plus the registry consequence (this lane's third deliverable): the
defect registry's bulk bar gains a multi-select MERGE verb that runs
the EXISTING atomic merge flow (occurrences carried) into a picked
survivor, and kind-filtered queue rows where the tiers allow it (the
medium-confidence message-tier candidates) get the same one-verb merge.

## What Changes

### 0. Fix round (the fingerprint-scope review, 2026-11-09)

The review's open findings landed as an update to this change (the
MUST-1/repair-MUST-1 items were already fixed in-tree and stay):

- MUST-2: a twin merge lands the occurrences in the SURVIVOR. With
  recompute-collapsed twins sharing one fingerprint, an already-covered
  merge used to detach the source's occurrences back into matching,
  where the ordered-first twin claimed them. Now the survivor is
  PINNED: already-covered means the survivor's pattern covers the
  source's shape, so the detached occurrences attach to it outright.
- MUST-3: the upgrade flip is never silent. The
  `triage.fingerprint.formula=v2` settings row marks the generation
  the stored fingerprints speak: stamped at boot when the defects
  table is empty and after every recompute; a boot that finds defects
  and no row WARNs on every boot, naming
  `testorama admin fingerprint-recompute`. Boot-log surface only.
- Minors: the recompute writes nothing for unchanged identities and
  skips overridden defects' dormant columns (M-a/M-b); the suggestion
  fold targets the earliest row by first_seen with the survivor
  keeping its own defect pointer (M-c/M-d); open suggestions whose
  recomputed identity an active defect now owns absorb (M-f); the knob
  planes resolve once per failure/event with rate-limited corrupt-row
  warns (M-g); the plane-order comment corrected to project > global
  (M-i) with the global row's admin route noted as the generic
  PUT /settings (validated admin surface deferred, ledgered).

### 1. `case_scoped` (ruling 1)

- `FingerprintConfig.CaseScoped` (default false). The fingerprint
  becomes `hash(status + message lines + anchored trace lines)`
  (domain tag `v2`); `CaseScoped: true` restores the historical
  byte-compatible `hash(case stable key + signature)` (domain tag
  `v1` — the frozen goldens keep passing under the scoped config).
- Resolution planes (the resolution-policy house pattern, storage
  included): global = the `triage.fingerprint` settings row
  (`{"case_scoped": bool, "signature_anchor": "top|bottom|auto"}`,
  JSON, strict-unknown-key parse; a corrupt row logs loudly and falls
  back to the next plane, never 500s) — its admin write surface today
  is the GENERIC `PUT /api/v1/settings` (admin, audited); a dedicated
  validated editor route (the resolution-policy editor precedent) is
  DEFERRED and ledgered there — project =
  `project_settings.fingerprint_policy` (partial object, absent
  fields inherit). triage.yaml `fingerprint.case_scoped` /
  `TESTORAMA_TRIAGE_FP_CASE_SCOPED` seed the global row once at boot
  when explicitly configured (the `verify_window_days` ->
  `triage.resolution` mapping precedent; an admin-set row always
  wins). Matching resolves the planes per project at match time
  (project overrides global — the innermost plane wins, pinned by
  TestFingerprintPlanePrecedence).
- The message tier's `message_key` is unchanged (it never carried the
  stable key).

### 2. Flip semantics (ruling 1 + 3 hard part) — DECISION: recompute, never version-cut

Fingerprints are computed at ingest and stored on defects and
suggestions; the knob changes the formula. Two candidate designs:

- **Version-cut** (store a formula version per fingerprint; new
  results only match same-version defects): rejected — an upgrade
  that flips the default would leave every stored defect unmatched by
  new results, silently over-splitting existing defects (exactly what
  the ruling forbids).
- **Recompute backfill** (chosen): `testorama admin
  fingerprint-recompute` (the `admin defect-backfill` precedent:
  one-shot ops command, chunked, idempotent, --json) recomputes every
  stored fingerprint (and signature + message_key) from each defect's
  SEED result (its earliest occurrence's result row; the signature
  JSON alone cannot answer the scoped formula, which needs the stable
  key) under the CURRENT effective per-project config, and re-keys
  open fingerprint suggestions the same way, folding any two open
  rows that collide onto one fingerprint into the earliest row
  (occurrences summed — the queue is an aggregate, folding two
  same-identity rows is not a defect merge).

Over-merge guard (the conservative law survives the flip): two
DEFECTS that collapse onto the same recomputed fingerprint are NEVER
auto-merged (the defects table's fingerprint index is
non-unique by design). Matching prefers the ordered first (known >
new > fixed, oldest first) and the twin stays as history a human
merges by hand — with this round's bulk MERGE verb, exactly. The
recompute report states recomputed/skipped/folded counts so the
operator sees what moved. Seedless defects (no occurrence to re-derive
from, pre-signature-era orphans) are skipped and counted loudly,
never guessed.

The same pass covers `signature_anchor` flips (ruling 3): a stored
defect matched under top never silently re-matches under bottom; the
admin flips the knob, runs the recompute, and the report shows the
move. Both SQLite and Postgres run the identical portable SQL (no
dialect branches); the parity test runs the recompute gates on both
dialects (Postgres via testcontainers, docker-skip noted).

### 3. `signature_anchor` + the root-cause signature (ruling 3)

- `FingerprintConfig.SignatureAnchor`: `top` (default, both
  statuses — the historical window), `bottom` (the last N distinct
  surviving frames: the raise chain, not the fixture entry), `auto`
  (broken -> bottom, failed -> top). The anchor moves ONLY the trace
  window; the message lines stay top-anchored always (the first line
  of a failure message is its name).
- The bottom-anchored window is ALWAYS computed and stored as
  `signature.rootCause` on defects and suggestions (cheap: same
  normalized lines, one extra tail slice). The signature card
  (SignaturePopover, defect + suggestion variants) renders it as an
  INFO line: "Root-cause signature (the raise chain, bottom-anchored)
  — informational, not the matching key" with its lines. It feeds the
  planned why-didnt-these-merge diff view; it is never the matching
  key unless the knob selects bottom.
- The root-cause identity is hashed into `root_cause_key` on defects
  and suggestions (migration 00036; indexed, non-unique — twins are
  the human merge the fast merge exists for), so the shared-by-
  root-cause group is one indexed equality per project, never a JSON
  probe (portable SQL only). The group rides the defect detail as
  `rootCauseGroup` (members capped at 25 with honest totals) and the
  signature card lists the twins + the open suggestions riding the
  same chain, with FAST MERGE into the viewed defect (one verb, the
  two-step confirm, the atomic merge endpoint per twin).
- Fixture pins (the owner's real-world shape, conquest vs orthanc):
  eleven per-test failures, same raise chain, per-test fixture entry
  frames, message line carries the namespace. Top anchor = 11
  fingerprints (per-test defects, current behavior preserved); bottom
  anchor = 2 fingerprints (the namespace split via the message line);
  auto = the broken variants collapse to the namespace defects while
  the failed variants stay per-test.

### 4. The conquest-vs-orthanc split stays (ruling 2)

No merge-by-message-normalization default: two failures with the same
raise chain but a different first message line AND different entry
frames remain different fingerprints under EVERY anchor (top: the
entry frames differ; bottom/auto: the message line differs). Pinned
by a fixture pair in testdata/fingerprints.json + a dedicated test.

### 5. The registry bulk MERGE verb

- Multi-select defects (>= 2, open/fixed states) -> one Merge verb ->
  the survivor picker strip (radio over every selected defect) -> the
  EXisting atomic merge endpoint (`POST /defects/{id}/merge {into}`,
  occurrences carried) runs once per non-survivor, sequentially ->
  everything lands in the survivor. Consequence-first copy per the
  house pattern; em-dash banned; vocabulary law (testrun/testcase).
  The old exactly-two path joins the same verb (same strip, same
  endpoint): one Merge verb, no second composition.
- Kind-filtered queue rows where the tiers allow it: a selection of
  medium-confidence message-tier suggestions (merge candidates with a
  linked defect) gains Merge -> the T2 strip (merges are always T2) ->
  each suggestion confirms as the one-click merge (attach + case
  link, no fingerprint rewrite). Plain misses and verify rows keep
  Confirm/Verify only; a mixed defects+suggestions selection still
  refuses honestly (different merge targets: a picked survivor vs
  each row's own candidate).

## Impact

- internal/triage: fingerprint.go (anchor windows, scoped/unscoped
  hash, rootCause), signature.go (SignatureInfo.rootCause),
  settings.go (yaml/env seed knobs), the per-project knob resolver
  (policy.go pattern), matcher.go + service.go confirm path resolve
  per project, fingerprint backfill pass.
- internal/commands: `admin fingerprint-recompute`.
- internal/query/settings.go: the `fingerprint_policy` project-key
  shape validation (the resolution_policy precedent, stated twice by
  design — the packages cannot import each other).
- web: RegistryLane bulk bar (Merge verb, survivor strip, queue
  merge), DefectsView (the merge loops), signature.ts types,
  SignaturePopover (the root-cause info line).
- Specs: openspec/specs/triage-defects (matching formula, knob
  planes, flip law, bulk merge scenario).
- Docs: how-to/triage-signatures.md (the knobs + the recompute runbook).
