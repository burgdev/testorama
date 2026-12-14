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
buffer cache pattern; the winning custom (priority, then created_at)
routes to its target. **Target state rules (fix 7):** an INACTIVE
target is skipped (today's `activeDefectByIDTx` law, `matcher.go:347-353`);
a target MERGED away re-points the custom to the survivor at merge time;
a MUTED target still attaches (muting is per case). **Preview guard
(fix 7):** `POST /projects/{id}/custom-patterns/preview` runs mandatory
on create and edit (the defect-scoped `/defects/{id}/pattern/preview`
stays as a delegating alias); a pattern matching >10% of the project's failures in
preview needs an explicit confirm. Replace mode = today's override
semantics (the computed match suppressed); supplement = BOTH (the
computed `match` claim stays on the computed defect, a `custom`-KIND
link lands on the custom's target when auto_merge is ON — the partial
unique index covers `match` rows only, so a `custom` link coexists;
see §7). **The 2×2's off column applies to BOTH modes (fix 3's
ruling, review round 2): with auto_merge OFF a supplement sends the
computed match AND a SUGGESTION on the target — no `custom` link
until a human confirms, and the confirm writes that link (never a
match steal). For a STANDALONE custom
(no ref), mode is meaningless (there is no computed signature to
replace) — replace|supplement only apply WITH a ref.

**THE NO-STEAL LAW (the match-link gate, review fix 1):** every
match-kind write consults the result's CURRENT holder — live paths
(the ingest stamp, the consumer, the confirm verbs, the generic
backfill) KEEP an existing foreign primary (the tier-0 routing lands
as a `custom`-kind evidence link instead; everything else writes
nothing), and ONLY the re-triage pass and the custom backfill move
the primary (delete-then-attach, both sides recounted). A first-match
world is a human's merge question — over-split beats over-merge —
and the partial unique (`uq_occurrences_match`) must never become a
retry-forever poison pill on the consumer's transient path.

### 3. The 2×2 (fix 8, the off column applies to both modes — fix 3)

| ref | auto_merge | behavior |
|---|---|---|
| yes | on | matches ATTACH directly to the target (the owner's auto-merge) |
| yes (replace) | off | NOTHING attaches (computed suppressed); matches arrive as SUGGESTIONS on the target (the confirm gate) |
| yes (supplement) | off | the computed match lands on the computed defect AND a SUGGESTION opens on the target — no `custom` link until the confirm, and the confirm writes the `custom` link (never a match steal) |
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
the pattern's identity is the row, not the hash). **Delete +
re-create with the same regex REUSES the hash's defect (review fix
7's ruling): the survivor stays (the standalone-clear ruling) or a
voided one reactivates — never a second defect on the same registry
key.**
**The empty-fingerprint proof:** the computed tier requires a non-empty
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
  `overrides.go:265-303` behavior, kept) — and ONLY for replace
  customs (review fix 5's ruling: a supplement never touches the
  target's computed world; the computed match staying put IS the
  supplement contract, so a narrowing would detach occurrences the
  supplement never owned and reopen fixed defects). With auto_merge
  off, the narrowing's absorb RETARGETS suggestions at most — the
  covered open row's candidate becomes the target — never an attach
  (the confirm gate).
- **On clear:** the released occurrences re-resolve through the ladder
  (computed fingerprints first, then suggestions) — they detach from
  the cleared custom and find their natural home; both the occurrence
  links AND the fingerprint aliases release (fix 6's "which claims").
  **Mode-aware (review fix 4):** a SUPPLEMENT clear deletes exactly the
  `custom`-kind rows the pattern's regex routed (identified by the
  regex — occurrence rows carry no pattern id) and never touches the
  target's computed matches. **A standalone clear keeps its defect's
  occurrences** (they are the pattern-born defect's own history, not
  stolen claims; the defect lives on, closed to new matches).
- **The optional job:** no default; `POST /projects/{id}/custom-
  patterns/{pid}/backfill` starts it (chunked, resumable, below
  consumer priority — the precedent is `internal/triage/backfill.go` /
  `runReTriage`, NOT S-N which is a design-system slice — fix 10), with
  status/cancel endpoints. **The job MOVES the results its own pattern
  reroutes (review fix 8 — the spec's scenario): an owned match the
  pattern claims is delete-then-attached to the target with both
  sides recounted; ladder answers keep the no-steal posture.**
  `match_count` bumps ONLY when a link is actually written — the
  create never bumps, a skipped attach never counts, a replay never
  double-counts.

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

## The recorded rulings (folded from the code comments — review fix 15)

The implementation carries rulings that lived only in code comments
through the first review round; they are spec content now, each with
its why:

1. **The small-world floor** (custom_patterns.go): the breadth gate
   arms only when the project carries at least 10 failures — below
   that a percentage is noise (1-of-1 is 100% and every targeted
   pattern would demand a confirm). The spec's letter is the 10%
   line; the floor is its honest denominator.
2. **The standalone clear keeps its defect's occurrences** — they are
   the pattern-born defect's own history, not stolen claims; the
   defect lives on, closed to new matches. Why: deleting them would
   erase history a computed defect of the same shape could not
   reconstruct, and the defect remains readable evidence.
3. **Delete + re-create with the same regex reuses (or reactivates)
   the pattern-born defect** — the hash already names one defect; a
   second would break the registry's one-key-one-defect law and make
   the matcher's probe nondeterministic.
4. **A supplement's `custom` link is written inside the resolution,
   idempotently** — the re-triage and backfill passes re-resolve
   speculatively, and an idempotent evidence row is exactly what
   convergence means for supplements (a replay writes nothing).
5. **The duplicate-pair migration law** (00057): two override defects
   carrying the identical regex pair keep the LOWEST defect id's
   custom row; the loser keeps its `match_source='override'` gate (no
   resurrection) but its regex no longer routes — honest for a
   degenerate configuration two tier-0 rules could never express
   (the unique index forbids it).
6. **The migration sets priority from the OLD state order**
   (known=3, new=2, fixed=1, verified=0; ties on created_at): the
   retired override tier ranked candidates by state then age
   (`overriddenDefectsTx`), and migrating every row at priority 0
   would have silently re-ordered overlapping regexes by created_at
   alone — a known defect's override could lose its tie to a newer
   fixed one.
7. **The no-steal law** (fix 1, §2 above): live paths keep an
   existing foreign primary; only re-triage and the custom backfill
   move it.
8. **match_count counts written links only** (fix 8, §6 above).
9. **The evidence-not-occurrence read ruling** (fix 12, §7 above):
   every occurrence surface — the counter, the evidence list, the
   timeline, the query filters, the snapshot tie, the claims seeding
   — counts `match` links only; manual/custom links surface through
   the result's defect-links list.
10. **The delegated PUT forces replace mode** (fix 9): the per-defect
    verb's contract is "the pair REPLACES the computed fingerprint";
    a supplement-only custom managed through it flips to replace
    rather than leaving the replace gate on a supplement-routed
    defect. **Retargeting a ref'd custom to standalone is a 400**
    (fix 10): no pattern-born defect exists for the hash on a
    retarget — delete and re-create instead. **A dedup collision on
    reactivation answers 409** (fix 11): the pair index's violation
    is the honest conflict, never a raw 500.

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

## The re-review's spot rulings (the fix round's tail)

- **Suggestion suppress skips foreign custom proposals** (spot 1): the
  suppress step never resolves a `proposed_by='custom'` suggestion
  onto a DIFFERENT defect (the churn: B's confirm gate falsely
  "confirmed" onto A by system) — `AND (proposed_by <> 'custom' OR
  defect_id IS NULL OR defect_id = ?)`. And no suggestion mints when
  the computed attach already landed on the target itself
  (`ro.attach.ID == ro.suggest.ID` — a gate for a result already
  matched is noise).
- **The occurrence surfaces count match links only — ALL of them**
  (spot 2): the issue's RunCount/FirstSeen, the issue env + the
  tracker's latest run, and the transition run stamp join the
  match-only ruling (a custom/manual link's created_at is the WRITE
  time — a backfill on an old result — never the occurrence's
  truth). INTENTIONAL all-kinds (ruled): the CI verdict paths
  (ingest/verdict.go — any attached defect suppresses) and
  db/analytics.go's "known" counts; the defects list filters.
- **The generic backfill owns no tier-0 evidence** (spot 3):
  resolveAttachTx drops ro.attachPattern, so the generic backfill and
  re-triage write no custom-kind evidence and no match_count bump
  where the live path does — the CUSTOM backfill owns both. Recorded
  here rather than threading the pattern through the engine.
- **Accepted limitation**: a supplement clear selects its custom rows
  by regex re-match — two overlapping supplement customs on one
  target can lose rows to the other's clear (occurrence rows carry
  no pattern id).

## The UX re-review round 3 (the customs UI's P0 + P1 fix lane)

- **THE PREFILL LAW (the P0)**: the Signature-tab editor edits THE
  RULE, not the generated pair. When the tier-0 row lands
  (`loadCustoms` resolves after the setup prefill), a PRISTINE draft
  pair re-syncs to the ROW's pair (an in-flight human edit keeps its
  text and reads dirty against the row); `dirty` compares against the
  row's pair (basePair), never the generated one — so a priority-only
  save PATCHes the ROW's regex, never silently replacing it. The
  editor NAMES the rule it edits (the CPT- display id, full id in the
  title). Pinned by defectsPattern.spec.ts's prefill-race test.
- **The display-form refusal stands as a ruling**: the attach picker
  refuses the DFC-XXXXXXX short form with an honest "no lookup by it"
  sentence. WHY not resolve: the entity-id law (DESIGN.md §3.1,
  lib/entityId.ts) is "display only — there is no lookup by short id
  (ids stay full server-side)", the defects filter registry has no id
  field, and a client-side list scan is limit-bounded (unhonest on
  big projects). Resolving it needs a deliberate server surface —
  its own change, never a quiet UI hack. The full dfc_… form already
  resolves through the defect endpoint.
- **The amber tone only when something is at risk**: ConsequenceStrip
  gains `tone="plain"` (neutral frame) for confirms that state a
  consequence without risk (the ordinary Create/Save confirm); the
  breadth confirm, the clear/delete strips and any save that moves
  failures (detach/absorb > 0) keep the amber attention body.
- **The result Defects tab's testcase section is labeled by reach**:
  "This testcase · every run, not only this one" — the list spans the
  case's whole project universe, not this run.
- **The vocabulary is product words**: "generated signatures" /
  "automatic matching", never "computed" (the byline, the empty
  state, the Replace/Supplement explainers, the Signature explainer).
- **The triage gate is ONE predicate**: `canTriageDefects`
  (lib/collab.ts, defects:write with the admin inherits) gates the
  registry section's verbs (Edit/Activate/Deactivate/Run backfill/
  New) and the result links' attach/detach — the same mirror, never
  a fork.
- **The breadth copy's small-world floor is named in the product**:
  when a percentage sits above the 10% line without the strong
  confirm (fewer than 10 failures), the copy says so (the server's
  minimum-sample rule), and the zero case gets its own sentence
  ("No past failure looks like this yet…").
