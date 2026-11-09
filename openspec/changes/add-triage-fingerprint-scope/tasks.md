# Tasks

## 1. Fingerprint engine (rulings 1 + 3)

- [x] `FingerprintConfig.CaseScoped` (default false): unscoped hash
      domain `v2` = status + message lines + anchored trace lines;
      scoped keeps the byte-compatible `v1` (stable key + signature)
      — the frozen v1 goldens keep passing under the scoped config
- [x] `FingerprintConfig.SignatureAnchor`: `top` (default, both
      statuses) | `bottom` | `auto` (broken -> bottom, failed ->
      top); the anchor moves only the trace window; deduped surviving
      sequence, head/tail N slice
- [x] `SignatureInfo.RootCause`: the bottom-anchored window, always
      computed and stored on defects + suggestions (info, never the
      matching key unless the knob selects bottom)
- [x] Fixtures: the conquest-vs-orthanc split pair (ruling 2: same
      raise chain, different first message line + different entry
      frames = different fingerprints under every anchor) and the
      11-failure namespace shape (top = 11, bottom = 2, auto =
      broken collapse / failed per-test)

## 2. The knob planes

- [x] Global settings row `triage.fingerprint` (strict JSON parse:
      `case_scoped` bool, `signature_anchor` top|bottom|auto; corrupt
      row logs loudly, falls back, never 500s)
- [x] Project override `project_settings.fingerprint_policy`
      (partial object, absent fields inherit; shape-validated on
      write by the query plane, the resolution_policy precedent)
- [x] triage.yaml `fingerprint.case_scoped` +
      `fingerprint.signature_anchor` / env
      `TESTORAMA_TRIAGE_FP_CASE_SCOPED` +
      `TESTORAMA_TRIAGE_FP_SIGNATURE_ANCHOR` seed the global row once
      at boot when explicitly configured (an admin-set row wins)
- [x] The matcher + the confirm path resolve the planes per project
      at match time (global cfg + case_scoped/anchor override)

## 3. Flip semantics (the recompute decision)

- [x] `BackfillFingerprints`: per-project keyset scan over defects,
      recompute fingerprint + signature + message_key from the seed
      result (earliest occurrence) under the current effective
      config; seedless defects skipped and counted; open fingerprint
      suggestions re-keyed the same way, colliding rows folded into
      the earliest (occurrences summed); idempotent; portable SQL
- [x] `testorama admin fingerprint-recompute` CLI (the
      defect-backfill precedent: --project, --chunk, --json)
- [x] Never auto-merge colliding defects (non-unique index; matching
      prefers the ordered first; humans merge via the bulk verb)
- [x] Parity: the recompute gates run on SQLite (always) and Postgres
      (testcontainers, docker-skip noted)

## 4. The registry bulk MERGE verb

- [x] Defects (>= 2, open/fixed): one Merge verb, the survivor picker
      strip over every selected defect, the existing atomic merge
      endpoint per non-survivor, consequence-first copy, em-dash
      banned, vocabulary law
- [x] The old exactly-two merge path joins the same verb (same strip,
      same endpoint)
- [x] Queue rows where the tiers allow it (medium-confidence
      message-tier candidates): Merge -> T2 strip -> one-click merge
      per row (attach + case link, no fingerprint rewrite); plain
      misses and verify rows keep Confirm/Verify; mixed selections
      still refuse
- [x] The root-cause signature info line on the signature card
      (defect + suggestion variants)

## 5. Specs + docs

- [x] triage-defects spec deltas: the matching formula (unscoped
      default + anchor), the knob planes + flip law, the bulk merge
      scenario; the three rulings recorded verbatim in the proposal
- [x] how-to/triage-signatures.md: the knobs, the planes, the
      recompute runbook (flip story)

## 6. Fix round (the fingerprint-scope review's open findings)

- [x] MUST-2 — a twin merge lands the occurrences in the survivor:
      when the merge answers already-covered (the survivor's pattern
      already covers the source's shape), the detached occurrences PIN
      to the survivor instead of re-entering matching (the ordered-first
      recompute twin would otherwise claim them by shared fingerprint);
      pinned by the reviewer's probe (3 case-scoped twins, flip +
      recompute, merge middle into newest — occurrences on C)
- [x] MUST-3 — the upgrade flip is never silent: the
      `triage.fingerprint.formula=v2` settings row is stamped at boot
      when the defects table is empty and after every recompute; boots
      with defects and no row WARN on every boot naming
      `testorama admin fingerprint-recompute` (boot-log surface, no UI)
- [x] M-a — the recompute skips the defect UPDATE when the identity is
      unchanged (a free re-run bumps no updated_at; only the counters
      were idempotent before)
- [x] M-b — overridden defects keep their dormant stored identity in the
      recompute (the earliest occurrence post-merge can be the source's;
      ClearPatternOverride would restore the wrong shape); counted as
      defectsSkippedOverridden in the report
- [x] M-c/M-d — the suggestion fold targets the EARLIEST row by
      first_seen (id tiebreak), not whichever row owns the new
      fingerprint first by scan order; first_seen is used, never read
      and discarded; the survivor keeps its own defect pointer
      (inheriting the folded row's only when it has none)
- [x] M-f — the recompute ABSORBS open suggestions whose recomputed
      identity an active computed defect now owns (resolved confirmed,
      result attached, case linked — the absorb-attach shape; counted
      as suggestionsAbsorbed)
- [x] M-g — the knob planes resolve ONCE per failure/event and thread
      through the matching tiers (matchResultTx/resolveAttachTx share
      the caller's answer; the historical backfill resolves per project
      per chunk); corrupt-row warns are rate-limited to one line per
      plane per minute
- [x] M-i — the fpolicy.go header's inverted "global > project" plane
      order corrected to project > global (the code/tests' law; the
      fingerprint.go comment likewise); the proposal notes the global
      row's admin route is the generic PUT /settings (validated admin
      surface deferred, ledgered there)
