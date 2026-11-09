# Analytics foundations: milestones, rollups, typed dimensions, failure projection

Status: Delivered (user go-ahead 2026-11-08: "Perfect, add this spec. Make
sure ui changes are in as well"); archive prepared 2026-11-09 (spec
deltas + this delivery summary; the move rides the orchestrator's
commit). Designs: the five scout reports + PROPOSAL-SYNTHESIS.md +
OPINION.md (Opus, the milestone design + the re-ranked adopt-list) in
openspec/changes/archive/add-competitive-scan/. This spec absorbs those
designs; implementation lanes built from it.

## Scope law (user)

Report management, learnings, reporting, AI — never running/building
tests. The UI surfaces ship WITH the foundations, not as an afterthought.

## The six foundations

### 1. Milestones + the daily rollup (one decision, designed together)

The Opus design (OPINION.md Part 2) is law:
- **Source rules**: a project setting declaring an ordered list of rules
  (property_key + key_pattern + name_template); the requirement_sources
  pattern applied to run properties. Global (`project_id=''`) + project
  planes with hides. Default: one rule, key `milestone`, whole value.
- **Auto-materialize** on first sight (origin=ingest, status=open);
  guard rails: milestone_aliases (merge keeps the old name resolving),
  a 100-cap on auto-created open milestones per project, the
  auto/tracker_only/off setting; ReDoS-bounded patterns.
- **Membership**: `testruns.milestone_id` (nullable FK) +
  `milestone_source` ('source' | 'manual'); manual always wins; derivation
  idempotent on every property write; Re-derive with dry-run preview
  (audited, manual rows never touched).
- **Unassigned runs are first-class**: dev runs on main/feature branches
  never forced; `milestone=isnull=true` in RSQL; the "Unassigned runs"
  bucket on the milestones page.
- **Versions vs milestones**: version = a typed property (semver);
  milestone = the entity; a source rule maps version -> milestone.
  Iterations/sprints = kind='iteration' date windows (no assignment).
- **Daily rollup** (`analytics_daily`): project x UTC day x
  [optional promoted property] x milestone_id x status/verdict counts,
  duration sums, new/known fails, gate outcomes. Milestone_id is a
  grouping key from day one (Opus: designed together, or the rollup's
  most important key is missing).
- **Defect milestone stamps**: introduced_milestone_id +
  fixed_milestone_id on defects (stamped at first occurrence + the fixed
  transition) — "regressed in 1.4 after being fixed in 1.3."
- **Milestone verdict**: ordered rule over milestone_cases (new failed >
  broken > known-fail > unknown/not-run > passed), frozen at released.
- **milestone_cases**: survives retention pruning (the "what was in
  1.2.3" answer after raw results are gone).

### 2. The result failure projection

`test_results.message_key` (normalized + indexed — the unconfirmed
failure grouping, Zebrunner's MESSAGE_HASH_CODE lesson) +
`test_results.defect_id` (the match-time defect snapshot; known =
non-null). Frozen at match time like cnt_known_fails; re-stamped only on
explicit re-match. Powers: failures-by-reason, the five-bucket pass rate,
the unconfirmed-grouping report, the AI triage context.

### 3. The typed dimension registry (the user's design)

**Types on BOTH run properties AND labels** (user: "Should have types for
labels as well"). The `property_keys` registry (the label_kinds draft
pattern extended) + `label_kinds` gains the same type column. One type
system:

- **Type enum**: text | int | float | semver | date | enum | commit
  (user additions: float + commit; date inferred — see below)
- **Auto-infer on first seen, changeable in settings** (user:
  "Preferable auto inferred on first seen, changable in the settings"):
  - int: `-?\d+` within int64
  - float: any other parseable decimal (incl. scientific)
  - semver: the semver grammar (prerelease/build ok)
  - date: ISO 8601 / RFC 3339 / yyyy-MM-dd / epoch seconds (10-digit) /
    epoch millis (13-digit) — stored as ms
  - commit: all-hex, length 6-64 (git short 7, sha1 40, sha256 64);
    equality/filter only, never numeric sort; ULID bodies stay text
  - enum: <=20 distinct values in the first N runs (a suggestion, not
    auto-committed)
  - text: fallback
  - The settings UI shows the inferred type with confidence ("seen 47
    values, all match") and allows override; the confirmed type drives
    RSQL comparison (version.major > 1, git.commit == abc1234,
    build.date > 2026-11-01)
- **Named-group regex derivation** (user: "Regex, can be used to group
  them and filter by one group (named group) ... Give each group a name
  and type"): a typed key declares an optional regex with named groups;
  each group becomes a queryable derived field with its own name and
  type. `version` = 1.2.3-rc.4 with `(?P<major>\d+)\.(?P<minor>\d+)` ->
  `version.major` (int) + `version.minor` (int) in RSQL. Semver = a
  preset regex + int groups (the user's major.minor example falls out
  free). The derived fields register in the same registry (parent key,
  group name, group type), materialized as indexed projection columns
  or rows on first parse.

### 4. CLI git capture (no git runtime dependency — user law)

User: "Do not depend on git runtime, read it directly (only file access)
if .git exists ... git branch or tag is also needed."

- **Primary: CI env detection** (GitHub GITHUB_REF_NAME/GITHUB_REF_TYPE/
  GITHUB_SHA; GitLab CI_COMMIT_BRANCH/CI_COMMIT_TAG/CI_COMMIT_SHA;
  Jenkins GIT_BRANCH/TAG_NAME/GIT_COMMIT) — zero process spawns.
- **Fallback: direct .git file reads** (pure file access, NO subprocess
  to the git binary, no go-git dependency): read `.git/HEAD` ->
  `ref: refs/heads/<branch>` gives the branch (or the detached sha);
  walk `.git/refs/tags/` + `.git/packed-refs` to resolve whether HEAD's
  sha carries a tag. This covers the local-run case (testo run from a
  checkout) without requiring git on PATH. Opt-out: --no-git-props.
- Writes `git.branch`, `git.tag`, `git.commit` as source=ci properties.
  Branch AND tag AND commit (user: all three).
- `--milestone` / `TESTORAMA_MILESTONE` writes property `milestone`;
  `--version` / `TESTORAMA_VERSION` writes `version`; both expand
  `{KEY}` env templates.

### 5. The AI-verdict ingest contract

An optional free-text verdict + next-action on results, supplied by
external AI runners (the learnings contract, one column + the format doc
— a plugin example, never a runner).

### 6. The UI surfaces (user: "Make sure ui changes are in as well")

Ship WITH the foundations:
- **The milestones page**: the list (name, status, dates, verdict,
  run count, defect stamps), the readiness summary, the Unassigned
  bucket, the Re-derive action with its dry-run preview
- **The settings UI**: property_keys + label_kinds type management
  (inferred types with confidence + override), the source-rules editor
  (the requirement-sources UI pattern), the auto-create setting
- **The run detail**: the Milestone combobox (pick/create/clear + the
  source chip rule <key> / manual); bulk-assign in the runs list
- **The dashboard milestone filter**: a first-class filter var with
  @current/@previous relative tokens; the readiness dashboard template
  (Ready/At-Risk gates + contributing widgets — the Katalon pattern)
- **Failures-by-reason** (over the projection): representative message,
  occurrence count, since, drill-down
- **Stability badges + smart tags** in the run grid (flaky/slow/new-
  failure marks; the execution-time deviation chip) — [UI] over
  case_aggregates (Opus: the signals recomputed from the window; extend
  case_aggregates when the Case Health view needs it)
- **The last-10 history strip** on the result/case view (the most-
  copied per-test surface across the rivals)

## Section 2 fix-round ratifications (review FIX-FIRST, 2026-11)

Mid-work spec updates (rule 7) — the delivered semantics of section 2,
as ratified in the fix round:

- **The freeze covers the census**: FillMilestoneCases no-ops for
  released/archived milestones (force=true is the release transition's
  own write). Runs assigned/merged after a release therefore never make
  milestone_cases disagree with the frozen verdict; a manual unrelease
  re-enables the live fill + verdict. A retirement (released →
  archived) never re-stamps — only ENTERING the frozen set force-stamps.
- **Known (aligned, not divergent)**: milestone_cases.known mirrors the
  run verdict's fail-knowledge law (internal/ingest/verdict.go) — a
  failing result is known when an OPEN defect (new|known) links through
  defect_occurrences OR defect_links at fill time. The bare match-time
  defect_id snapshot alone is not "known" (a closed defect reads
  resolved), and non-failing statuses are never known.
- **Late signals name their days**: both ops walks (run finishes, result
  writes) return the affected (project, run-created-day) slices and the
  rollup recomputes them even outside the trailing window — a late
  batch on an 8-day-old run re-rolls its day. Hide/unhide/purge write
  no created_at anywhere and stay the reconcile job's territory.
- **Promoted-key switch re-rolls history**: SetAnalyticsPromotedKey
  kicks a bounded backfill — every day from the project's first run to
  today, oldest first, capped at ~10 years (analyticsDaysCap); history
  past the cap waits for `job run analytics-reconcile`.
- **promoted_value caps at 256 chars** in the rollup PK (the Postgres
  btree entry limit); longer values truncate, sharing a prefix bucket.
- **Watermarks only advance**: SetAnalyticsWatermark refuses to rewind
  (keyset-ordered guard) — an overlapping job + CLI pass can never drag
  a cursor back. Concurrent same-slice rollups on Postgres can still
  deadlock; the loser errors and the next idempotent pass heals.

## Schema law

The fresh-schema ruling (user): edit the owning CREATEs in place, no
delta migrations. Placement per OPINION.md: milestones +
milestone_aliases in 00001 before testruns (the FK resolves);
milestone_cases after test_cases; milestone_sources +
milestone_source_hides in 00025 beside the pattern they mirror;
property_keys beside label_kinds; the defect stamps in 00002's defects
CREATE; the projection columns on test_results in 00001; analytics_daily
new.

## Sequencing (each lane its own openspec change per rule 7)

1. **Schema + derivation** (milestones, source rules, auto-materialize,
   manual precedence, RSQL fields, re-derive, the projection columns,
   property_keys + label type, the adversarial battery)
2. **Rollup + verdict** (analytics_daily, milestone_cases, the frozen
   verdict, the gates counter)
3. **CLI** (git capture via env + direct .git reads, --milestone/
   --version, bulk-assign API)
4. **UI** (all the surfaces above; impeccable + DESIGN.md law)
5. **Tracker Phase B** (ListMilestones for Jira/GitHub, the pull loop)

User instructions land verbatim in the tasks; the follow-ups ledgered in
OPINION.md (retention-tombstone ledger interplay, the hash='' over-hold)
carry forward.

## Delivery summary (the lane-report law)

Every carried requirement with its delivered state; commit hashes are
the lanes' landing commits.

### The six foundations

1. **Milestones + the daily rollup** — DELIVERED (§1 a866d9d, §2
   833e321, UI 1f4a93d/0a6601c/de63db9, tracker 13ac468):
   - Source rules (global + project planes, hides, ordered walk,
     label-as-source refusal, ReDoS-bounded patterns, the absent-rows
     default `milestone` whole-value) — DELIVERED; the settings editor
     landed de63db9 with the derivation preview built on hard probes of
     Go's regex engine.
   - Auto-materialize (origin=ingest open, the 100-cap with the ingest
     warning, auto/tracker_only/off, merge-keeps-alias) — DELIVERED.
   - Membership (milestone_id + milestone_source, manual always wins,
     idempotent derivation on every property write, re-derive with
     dry-run preview, bounded audited job, manual rows never touched) —
     DELIVERED.
   - Unassigned first-class (milestone=isnull=true RSQL, the
     Unassigned bucket, @current/@previous dashboard tokens) — DELIVERED.
   - analytics_daily (milestone_id a key from day one, the NULL bucket,
     promoted property with the precedence law, gates counters, the
     256-char cap) — DELIVERED; the fix-round ratifications below are
     the delivered semantics.
   - Defect stamps (introduced/fixed milestone ids, stamped at
     first-occurrence/fixed-transition, merge repoints) — DELIVERED.
   - The milestone verdict (ordered rule, frozen at released, the
     freeze covering the census) + milestone_cases (no FK, survives
     retention) — DELIVERED.
   - Bulk-assign API `POST milestones/{id}/testruns` — BLOCKED with the
     lane's wording: "needs internal/server shared wiring owned by the
     nav lane"; the runs-list bulk-assign UI landed anyway (1f4a93d) —
     the REST endpoint itself is the deferred remainder, carried
     forward, never silently dropped.
2. **The result failure projection** — DELIVERED (a866d9d): message_key
   frozen at insert with byte-parity to the triage tier pinned;
   defect_id the match-time snapshot (never overwritten, re-stamped
   only on re-match); the failures-by-reason surface over it (the
   Failures tab, 0a6601c — lazy first-activation fetch, the '' guard,
   one honest "(no message)" group).
3. **The typed dimension registry** — DELIVERED (a866d9d + the settings
   surface de63db9): types on BOTH properties and labels (the user's
   "Should have types for labels as well"), auto-infer on first seen
   with the confirmed-never-reinferred law, settings override with
   inferred-confidence display, the float/commit/date additions (ULID
   stays text, short-hash-is-commit), named-group regex derivation with
   the semver preset (the user's version.major example falls out free).
4. **CLI git capture, no git runtime** — DELIVERED (ca8f170 + fbf2eb2):
   CI env primary (GH/GL/Jenkins + the MR/HEAD_REF fallbacks), direct
   .git file reads fallback (HEAD, refs/tags, the CRLF/NUL/truncated/
   orphan-^ tolerant packed-refs walk — native fuzz target), env-over-
   .git per field, branch AND tag AND commit, --no-git-props,
   --milestone/--version with {KEY} templates (flag > env > env-file).
   URL-source uploads capture env-only.
5. **The AI-verdict ingest contract** — DELIVERED (a866d9d): the one
   column (both wire forms, 4KiB bounds), the format doc, the plugin
   example (a transform, never a runner).
6. **The UI surfaces ship WITH the foundations** — DELIVERED (the user's
   "Make sure ui changes are in as well"): the milestones page (list,
   readiness summary, Unassigned bucket, Re-derive with dry-run —
   1f4a93d), the settings surfaces (type management + the source-rules
   editor + auto-create — de63db9), the run-detail Milestone combobox
   with the source chip (1f4a93d), the dashboard milestone filter + the
   readiness template (0a6601c), failures-by-reason (0a6601c), stability
   badges + smart tags + the duration-deviation chip (0a6601c), the
   last-10 history strip with honest degradation (purged ≠ never-run,
   partial rows "time unknown" — de63db9).

### The ledgered follow-ups (section 6)

- **retention-tombstone ledger interplay** — DELIVERED (833e321):
  milestone_cases keep purged-run stamps as post-retention memory
  (the fill's tombstone guard, internal/db/analytics.go:151-170;
  pinned end-to-end by TestFillRetentionTombstoneInterplay); the rollup
  reflects live truth on every named day; hide/unhide/purge carry no
  incremental signal and stay the reconcile job's territory (pinned by
  internal/ops TestAnalyticsReconcileCoversOldDays). The full delivered
  law — including the sealed-prefix semantic (days before the earliest
  surviving run keep their last-rolled rows: that IS the post-retention
  history the rollup exists to preserve) — is restated in
  specs/analytics-rollup/spec.md.
- **the hash='' over-hold** — BLOCKED in this change, carried forward
  with evidence: the blobs-ledger refcount over-holds when a
  run_artifacts attachment row is rewritten with hash='' (the
  real-hash → PENDING transition skips the superseded ref handback —
  internal/ingest/globals.go:358-367, the guard
  `hash != "" && prevHash != hash`; reachable via a globals-file
  replace whose attachment bytes are not in the same batch; the
  existing ledger exactness test covers only identical and changed
  bytes, not this transition). One guard restructure fixes it — in
  internal/ingest, outside this change's zone. It rides the next
  ingest/storage lane with this wording, never silently dropped.

### Zone notes for the record

- §4b review-round notes (the TV-mode CSS scaling fix, the lazy
  failures-tab fetch) are carried in tasks.md verbatim — they are
  behavior the commit messages must state, not silent.
- The vocabulary gate (the banned L-word grep = 0) held across every
  lane — including this archive record (the earlier slip class from
  f53abe5 avoided).
