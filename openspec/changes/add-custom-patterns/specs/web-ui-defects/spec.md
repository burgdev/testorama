# web-ui-defects Specification (delta)

## MODIFIED Requirements

### Requirement: Fingerprint matching on ingest

Failures SHALL fingerprint-match existing defects (attach the occurrence, suppress
re-triage) or produce triage suggestions; matching is conservative by default.
The signature SHALL be `status + first M message lines + the anchored window of
trace frames` per fingerprint type; an incoming result tries the detection
policy's active types in order (message, trace, both, assertion). BEFORE the
computed ladder, user-authored custom patterns (tier-0) SHALL run: the winning
pattern (priority, then created_at) routes the result to its target — a
referenced defect (auto_merge=on attaches directly; off arrives as a suggestion
on the target) or a pattern-born defect (always attaches). An inactive target is
skipped; a merged target re-points to the survivor; a muted target still
attaches. Custom matching requires a mandatory preview on authoring and a
breadth confirm above 10% of the project's failures.

#### Scenario: A custom pattern outranks the computed signature

- **WHEN** an incoming result matches a tier-0 custom (replace mode) whose
  target differs from the defect its computed fingerprint would name
- **THEN** the result attaches to the custom's target and the computed match is
  suppressed

#### Scenario: A supplement-mode custom keeps both

- **WHEN** a supplement-mode custom matches a result that also matches the
  target's computed fingerprint
- **THEN** both the computed claim and the custom link exist, and clearing the
  custom releases only the custom link

### Requirement: Signature transparency and editable patterns

Defects and triage suggestions SHALL store the normalized signature lines
(status, message lines, ordered trace frames) alongside the hash, and the API
SHALL expose them plus the generated concrete regex pair (message regex; ordered
trace regex) round-tripped from the stored lines: `<n>` numbers, `<uuid>`,
`<ts>` epoch|ISO, `<hex>`, `<dur>` duration tokens each expand to a concrete
value pattern matching raw failure text. Each defect SHALL carry a recorded
`match_source` (`computed` | `override`); a pattern override SHALL replace (never
supplement) the computed fingerprint, be editable per defect via the triage API
(`PUT`/`DELETE /defects/{id}/pattern`), trigger a re-match of the defect's own
occurrences (bounded, synchronous), and record who edited when. The editable
pattern surface SHALL migrate to custom patterns (tier-0 routing rules): the
per-defect `PUT/DELETE /defects/{id}/pattern` endpoints delegate to
custom-pattern upserts (deprecated in OpenAPI after the migration); project-level
custom patterns live at `/projects/{id}/custom-patterns` (CRUD, dedup 409 on an
identical active pattern, mandatory preview, the breadth confirm); a standalone
custom creates its pattern-born defect in the same transaction (fp_type per the
pattern's column, fingerprint = the normalized pattern hash, signature = the
pattern's normalized lines; `match_source='computed'`).

#### Scenario: A standalone custom pattern

- **WHEN** a user creates a custom pattern without a signature reference
- **THEN** a pattern-born defect is created in the same transaction, and the
  next matching incoming result attaches to it

### Requirement: Pattern edits re-triage existing results

Saving a defect pattern edit SHALL narrow synchronously: the defect's own
non-matching occurrences detach (bounded — never a project-wide scan by
default), and released occurrences re-resolve through the ladder (computed
fingerprints first, then suggestions), releasing both occurrence links and
fingerprint aliases. A project-wide backfill SHALL be opt-in: the long-running
chunked job (`/projects/{id}/custom-patterns/{pid}/backfill` with status and
cancel) runs below consumer priority. Patterns carry `match_count` and
`last_matched_at`; the preview reports the historical match count; a pattern
with zero matches shows the backfill call to action. first-match stamps stay
frozen (the snapshot law); unaffected results are no-ops.

#### Scenario: The no-backfill default

- **WHEN** a custom pattern is created and results that would match it already
  exist
- **THEN** those existing results are untouched until the optional backfill
  runs; only new incoming results attach

## ADDED Requirements

### Requirement: Manual secondary defect links

A user SHALL attach a second defect to a result by hand (`POST
/results/{id}/defects`, detach via DELETE; triage role, audited) while automatic
matching keeps choosing one `match` link (at most one per result, enforced).
Re-triage SHALL move only the `match` link; manual links survive. The frozen
first-match stamp (`test_results.defect_id`) is never rewritten; the primary is
read from the link kind. Tree grouping picks the primary; occurrence recounts
and auto-verify/reopen evidence count `match` links only.

#### Scenario: The manual secondary survives re-triage

- **WHEN** a result carries a manual secondary link and re-triage moves its
  primary to another defect
- **THEN** the manual link survives the move and the occurrence recount stays
  keyed to the primary
