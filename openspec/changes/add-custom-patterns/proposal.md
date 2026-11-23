# Custom patterns: user-authored triage rules (the owner's model, the advisor's shape)

## Why (the owner, 2026-11-23, verbatim)

"I was thinking about the 'custom' defects where we change pattern. I
think there should be a custom pattern defect model. If i change a
signatures pattern it is added there with ref to signature (optional).
User can decide for auto merge, then the signature ref is needed. If any
custom patter matches on incoming thes this is used and has higher prio
than the signature(s) ref. Usually no backfill on pattern change (maybe
optional as long running backgroun job). A new custom pattern had its
own signature. This would also allow any custom pattern."

Plus the multi-defect ruling (same day, verbatim): "It should ne
possible to have two defects for one test, or not? I thinking a bit
more generic, more like categories. But multiple defects seem
realistic?" — RULED by the advisor: yes, a SECOND defect on a result
by HAND (automatic matching keeps choosing one); the DB already allows
it (defect_occurrences is many-to-many; the CI check reads any attached
defect); the fix is the write rule + the UI verb + re-triage preserving
manual secondaries.

## The owner's asks → where they land

| The owner's words | The section |
|---|---|
| "change pattern → added with ref to signature (optional)" | §2 the table (`target_defect_id` nullable = the optional ref) |
| "User can decide for auto merge, then the signature ref is needed" | §4 the 2×2 (auto_merge=on requires the ref — verbatim law) |
| "custom pattern matches → higher prio than the signature(s)" | §3 tier-0 before the computed ladder |
| "usually no backfill (maybe optional as long running background job)" | §6 the backfill (no default; the optional job) |
| "a new custom pattern had its own signature" | §5 the pattern-born defect (one tx) |
| "any custom pattern" (arbitrary regexes) | §2 `message_re`/`trace_re` free regexes |
| "two defects for one test … multiple defects seem realistic" | §7 the manual secondary (survives re-triage) |

## The advisor's rulings (folded; the spec review's fixes applied)

1. A custom pattern is a FIRST-CLASS ROUTING RULE that always points
   at a defect — never an identity itself (the one-fingerprint→one-
   defect registry intact; "a new pattern has its own signature" = the
   pattern + a pattern-born defect in ONE tx).
2. A custom match is checked BEFORE the computed fingerprint ladder
   (where overrides run today — `matcher.go:328-345`). Naming (review
   fix 7): **tier-0 = customs** (priority, then created_at), tier-1 =
   the computed ladder via the detection policy (the old override
   columns are subsumed: the migration turns them into tier-0 customs
   and the columns retire — fix 5's plan below).
3. NO BACKFILL by default (reverses today's every-save re-triage —
   `retriage.go:389-398`); the optional long-running background job.
4. The two bug-fixes ride along: clearing a pattern RELEASES its stolen
   claims (today they linger — `overrides.go:419-456`); re-triage
   PRESERVES manual secondary defect links (today it deletes them —
   `retriage.go:604-620`).

## What Changes

### 1. The table

`custom_patterns` (org_id, project_id, message_re, trace_re — either
nullable but not both, target_defect_id nullable, priority int,
mode replace|supplement, auto_merge bool, match_count int default 0,
last_matched_at nullable, created_by, created_at, active). One
pattern = one row (the OR rule: message OR trace — the two-column pair
today can't express it). **Dedup (fix 8):** the unused column stores
`''` (never NULL — NULLs are distinct in both dialects' unique
indexes, which would gut the 409); a unique ACTIVE
`(project, message_re, trace_re)` on the `''`-filled columns — a
duplicate create returns 409 pointing at the existing pattern.

### 2. Tier-0 matching (the customs pass)

The batch evaluates customs first: O(patterns) RE2, the per-batch
cache pattern; the winning custom (priority, then created_at) routes
to its target. **Target state rules (fix 7):** an INACTIVE target is
skipped (today's `activeDefectByIDTx` law, `matcher.go:347-353`); a
target MERGED away re-points the custom to the survivor at merge time;
a MUTED target still attaches (muting is per case). **Preview guard
(fix 7):** `POST /projects/{id}/custom-patterns/preview` runs mandatory
on create and edit (the defect-scoped `/defects/{id}/pattern/preview`
stays as a delegating alias); a pattern matching >10% of the project's failures in
preview needs an explicit confirm. Replace mode = today's override
semantics (the computed match suppressed); supplement = BOTH (the
computed `match` claim stays on the computed defect, a `custom`-KIND
link lands on the custom's target — the partial unique index covers
`match` rows only, so a `custom` link coexists; see §7). For a
STANDALONE custom
(no ref), mode is meaningless (there is no computed signature to
replace) — replace|supplement only apply WITH a ref.

### 3. The 2×2 (fix 8)

| ref | auto_merge | behavior |
|---|---|---|
| yes | on | matches ATTACH directly to the target (the owner's auto-merge) |
| yes | off | matches arrive as SUGGESTIONS on the target (the confirm gate) |
| no (standalone) | — | auto_merge=on is a 400 (the owner: the ref is needed); matches attach directly to the pattern-born defect (it IS the signature) |

### 4. Pattern-born defects (fix 9)

Creating a standalone custom creates its defect in the same tx (state
new, category from the project default). The `fingerprint`/`fp_type`/
`signature` columns hold: fp_type = `message` if message_re else
`trace`; fingerprint = the stable hash of the normalized pattern text;
signature = the pattern's normalized lines (the round-trip law: the
editor treats a pattern-born defect's signature as the regex itself).
**`message_key` = '' (the message-only tier's partial index keys on
`message_key <> '' AND match_source='computed'` — a pattern hash can
never equal a normalized message line, so the tier is excluded by
construction). **Editing a standalone custom's regex rehashes the
defect's fingerprint/signature in the same tx** (a registry rewrite;
occurrences keep their links — they were routed by the pattern, and
the pattern's identity is the row, not the hash). **The
empty-fingerprint proof:** the computed tier requires a non-empty
fingerprint (`fingerprint == ""` short-circuits —
`fingerprint_aliases.go:96,351`); a pattern-born defect always has the
pattern hash, and an empty one can never enter the computed tier.

### 5. The match_source ruling (fix 5)

`match_source` is NOT extended (the CHECK constraint `00002:154-155`
stays; no SQLite table rebuild). A defect's ORIGIN is recorded on
`custom_patterns` (the pattern row IS the provenance). **The
no-resurrection gate survives (r3 spot 1):** `override` marks a defect
whose own computed shape a replace custom abandoned — set on the
ORIGINAL target at create time (and on a supplement-to-replace edit),
cleared when no active replace custom originally targeted it (or on a
replace-to-supplement edit); a merge re-point does NOT flip the
survivor; supplement targets stay `'computed'` — the computed tier (`defects.go:420`), the
message-only tier (`matcher.go:619` + the partial index) and the alias
gate (`fingerprint_aliases.go:160,249`) all key on the value; the
migration must NOT reset it or every migrated defect's abandoned shape
matches again. Pattern-born
defects get `match_source='computed'` (they carry a real fingerprint
hash) with `message_key=''` (excluded from the message-only tier by
its own WHERE clause — `00002:174-175`). **The override
retirement:** a later migration (the 00055 split-dialect pattern:
per-block BEGIN IMMEDIATE, resume-safe) copies every override defect's
pattern columns into custom_patterns rows (replace mode, auto_merge=on,
priority 0) and drops `override_message`/`override_trace` from defects
in the SAME rebuild; the readers (`defects.go`, `service.go`,
`overrides.go`) migrate in the same commit.

### 6. The backfill ruling (fix 6)

- **Narrowing** a custom (a stricter regex) still detaches its own
  non-matching occurrences SYNCHRONOUSLY (bounded — today's
  `overrides.go:265-303` behavior, kept).
- **On clear:** the released occurrences re-resolve through the ladder
  (computed fingerprints first, then suggestions) — they detach from
  the cleared custom and find their natural home; both the occurrence
  links AND the fingerprint aliases release (fix 6's "which claims").
- **The optional job:** no default; `POST /projects/{id}/custom-
  patterns/{pid}/backfill` starts it (chunked, resumable, below
  consumer priority — the precedent is `internal/triage/backfill.go` /
  `runReTriage`, NOT S-N which is a design-system slice — fix 10), with
  status/cancel endpoints.

### 7. The multi-defect write rule (fixes 3-4)

`defect_occurrences` grows `link_kind` (`match` | `manual` | `custom`)
via a new migration; a PARTIAL UNIQUE INDEX enforces at most one
`match` row per result. **The existing-rows rule (fix 4):** the row
whose defect equals `test_results.defect_id` becomes `match` (failing
that, the earliest `created_at`); every other pre-existing row becomes
`manual` (today's legacy multi-owner rows are rare — re-triage deletes
them on sight — but the migration must be total). The manual verb:
`POST /results/{id}/defects` + `DELETE /results/{id}/defects/{defect}`
(triage role, audited). **The frozen stamp (fix 3):**
`test_results.defect_id` stays the FROZEN FIRST MATCH (the snapshot
law, `retriage.go:607-609` — never updated on move); the PRIMARY is
read from the link kind (the `match` row). **Read paths (fix 4):**
`query/tree.go:578-580`'s lowest-id grouping picks the PRIMARY (the
`match` row), not the lowest id; occurrence recounts
(`retriage.go:656`, `overrides.go:329`, `fingerprint_aliases.go:491`)
count `match` rows only (manual links are evidence, not occurrences);
auto-verify/reopen evidence counts `match` rows only. Verdict paths
unchanged (they test >0 — no double-count).

### 8. Contracts (fix 11)

- **API:** CRUD `/projects/{id}/custom-patterns` (+409 dedup, preview,
  the confirm gate); the attach/detach verbs above; the backfill
  start/status/cancel.
- **Old endpoints:** `PUT/DELETE /defects/{id}/pattern`
  (`routes_triage.go:87-88`) DELEGATE — they translate to a
  custom-pattern upsert with the ref (the migration makes the two
  stores identical); deprecated in OpenAPI, removed the release after.
- **Permissions:** the triage role authors patterns; every verb
  audited (the existing audit events table).
- **MCP:** the defect tools gain pattern list/create (the
  `openspec/specs/mcp/spec.md` surface).
- **UI:** the patterns surface = the defect Signature tab's editor
  (per-defect, parity with today) + the project-level list joins the
  defects registry lane; the second-defect verb sits in the result
  detail's defect section + the case view's defect links.
- **Observability (fix 11):** `match_count` + `last_matched_at` per
  pattern; the preview shows the historical match count; a "Run
  backfill" CTA on patterns with 0 matches.
- **Cache:** the per-batch override cache invalidates on any pattern
  change (the existing invalidation hook).

### 9. Zone ruling (fix 13)

While add-detector-platform slices 3-5 are owner-gated (not running),
THIS change owns `matcher.go`, `resolveAttachTx`, `overrides.go`,
`retriage.go`. The relationship ruling: custom PATTERNS are routing
rules (this change); the detector platform's custom DETECTORS (the
plugin wire) COMPOSE them — the customs table becomes one detector
kind in slice 4. **Recorded in both proposals (landed with this
commit, not deferred to task 11).**

## Not changing

The fingerprint registry (one-fingerprint-one-defect); the detection
policy ladder; categories (a defect field, not the tag system);
labels.

## The oracle (fix 12)

- A standalone custom + its pattern-born defect in ONE tx
- Customs outrank signatures (tier-0 before the ladder)
- The claim release on clear (occurrences + aliases re-resolve)
- The manual secondary SURVIVES re-triage
- The no-backfill default (a new pattern attaches only NEW results)
- Priority and ties (priority, then created_at)
- An inactive target skipped; a merged target re-pointed
- A migrated override defect is NOT matched by its old fingerprint shape
  (the match_source='override' gate survives the migration)
- The zero-behavior-change for non-custom flows: the generator corpus
  (`internal/triage/*_test.go`'s corpus suites) equivalence — byte-
  identical attachments with zero custom_patterns rows
