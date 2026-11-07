# Advisor opinion: the adopt-list ranking + the milestone/version design

Status: advisory (read-only). Inputs: the five scout reports +
PROPOSAL-SYNTHESIS.md + the live schema (internal/db/migrations,
internal/ingest, internal/query, internal/tracker, internal/commands).
Implementation lanes build from Part 2.

## Part 1 — the adopt-list, re-ranked

The scouts converged through a **TCM lens** (Squash, TestLink, the collab
SaaS tools). Testorama is a results platform: cases are *inferred*,
requirements are *external stubs*, and the scope is report management,
learnings, reporting and AI. Three of the nine DB-EARLY items only make
sense for a system that owns authored text. My test for DB-EARLY is
whether history becomes unrecoverable once retention prunes raw rows.
Being a table is not enough.

**My order (one change, `add-analytics-foundations`):**

1. **Milestone dimension (#1) + daily rollup (#2), designed together in
   one lane.** The synthesis lists these separately, but they are one
   decision. `analytics_daily` must carry `milestone_id` as a grouping key
   from day one; otherwise release trends are lost for the same reason the
   rollup is needed at all. The rollup is the highest-regret item and the
   milestone is its most important key. Design: Part 2.
2. **Result failure projection (#3 + #4 merged).** Two columns on
   `test_results`, written at match time:
   - `message_key`: normalized and indexed; this is the unconfirmed
     grouping.
   - `defect_id` as of the match: nullable; known = non-null.

   It is a snapshot, like `cnt_known_fails`: frozen at match time and
   re-stamped only on an explicit re-match. This is the core of
   **learnings** and the AI context no rival has. It powers
   failures-by-reason, the five-bucket pass rate and the MCP insight
   tools.
3. **Typed property-key registry (#8, reshaped).** Not a custom-field
   EAV. The values already exist (labels on results, properties on runs).
   What is missing is a **type** on property keys: text, int, semver,
   date or enum. The registry is `property_keys`, built like `label_kinds`
   with draft auto-discovery. It makes RSQL `>` and sorting correct on
   `version`. Most rival "custom fields" requests come down to this.
4. **Defect ↔ milestone stamps (missing from the list).** `defects` gains
   `introduced_milestone_id` and `fixed_milestone_id`, stamped at first
   occurrence and at the fixed transition. "Regressed in 1.4 after being
   fixed in 1.3" is a learning only a results platform can produce, and it
   cannot be recovered later. Cheap.
5. **Computed quality signals (#5): overrated as DB-EARLY.** PFS and the
   smart tags can be recomputed from the retained window and from
   `case_status_history`. Extend `case_aggregates` when the Case Health
   view needs it.
6. **Failure category (#6): overrated and the wrong shape.** Katalon's 8
   values are automation-tool vocabulary. Fix our own problem first
   (`known` is a state, not a category), then make category a small
   registry like the label kinds. It can be added any time.
7. **Requirement version pinning (#7): wrong for us as written.** We
   don't own requirement text; it lives in Jira or GitHub, and ours are
   extracted stubs, so there is nothing to pin. The real question, "was
   REQ-12 verified *for this release*", is answered by joining milestones,
   `requirement_links` and `milestone_cases` (Part 2). Drop pinning and
   deliver per-milestone verification instead.
8. **Case versioning + review (#9): out of scope.** Inferred cases have no
   authored body to version. This is the collab scout's bias, and manual
   TCM is already outside the scope law. Keep it as a non-goal, not a
   lane.

**Missing from the list:**
- **Retention × milestone:** "what was in 1.2.3" must still be answerable
  after pruning. `milestone_cases` covers this.
- **Ingest-side AI learnings contract:** an optional free-text verdict and
  next action on results, supplied by external AI runners. AI is in scope,
  and the seam is one column.
- **MCP computed insight tools:** no schema and high leverage. Promote them
  from Tier 3 so they ship right after the projection.
- **CI git capture in the CLI:** `git.branch`, `git.tag` and `git.commit`
  are not captured today (Part 2 depends on them).

**UI tier order:**
1. Stability badges, flaky and duration-deviation marks, and the last-10
   history strip. No schema dependency; ship now.
2. Failures-by-reason, built on the projection.
3. The milestone readiness board and milestone-scoped dashboards
   (`milestone==@current`).
4. Case Health and duration analysis.
5. AI Insight and Briefing, via MCP.
6. Per-milestone coverage drill-down.

**Overrated:**
- **Status matrix:** compare and `milestone_cases` already cover it.
- **Public share links:** security-critical; they need their own
  adversarial spec, not a dashboard-template add-on.

## Part 2 — milestones and versions: the design

### The recommendation in one paragraph

**Hybrid (option 3): a project setting declares the milestone *source*.**
A source is an ordered list of rules. Each rule names a run property
(the dedicated `milestone` key, `git.tag`, `git.branch`, `version`, or
any other key) plus a pattern and a name template. For each run, the first
matching rule gives the milestone name, and the milestone **entity
materializes on first sight**. A run that matches no rule is **unassigned**.
Dev runs on main or feature branches are never forced into a release.
The entity carries what a bare property cannot: dates, status
(open/released), a frozen verdict, a tracker link, rename/merge, a
retention story and a stable key for the rollup. Out of the box there is
exactly one source rule, `milestone` → whole value, so a team that wants
the dedicated property just sets `TESTORAMA_MILESTONE`, and a team that
releases from tags points the setting at `git.tag`. Both are the same
mechanism.

Why not the pure alternatives:
- **(1) Derived source only.** Branches are multi-valued and messy, so
  without a pattern step every feature branch becomes a "milestone".
  Changing the setting would silently reinterpret history. The "works on
  historical data instantly" advantage is also weaker than it looks:
  branch and tag aren't captured today, so most existing runs don't carry
  them.
- **(2) Dedicated property only.** One more env var that every pipeline
  must set. It ignores the tag/branch data teams already have. Teams that
  release from `release/*` branches would duplicate data.

The hybrid takes (2)'s clean default and (1)'s zero friction, and the
pattern step handles the mess.

### Source rules

Each rule has these fields:
- `property_key`: a **run property** only. Labels are result-level and can
  hold many values per run, so they are rejected as a source. Executor
  keys such as `build.name` are allowed.
- `key_pattern`: a regex. The name comes from group 1 if the regex has
  groups, otherwise the whole match. The semantics are identical to
  `requirement_sources.key_pattern`.
- `name_template`: optional, e.g. `{g1}`. If unset, the extracted name is
  used.
- `kind`, `enabled`, `position`.

Examples:
- `git.tag` with pattern `^v?(\d+\.\d+\.\d+)$` gives milestone `1.2.3` for
  tag `v1.2.3`.
- `git.branch` with pattern `^release/(.+)$` puts `release/1.2` into `1.2`
  and leaves `main` and `feat/x` unassigned.
- `version` with pattern `^(\d+\.\d+)` puts `1.2.3-rc.4` into milestone
  `1.2`. This is how a build version maps into a release.

Value precedence when a key has several property rows:
api > ci > executor > file.

The rule planes reuse `requirement_sources` exactly: `project_id=''` is
the global (org-wide convention) plane, project rows add to it, and a
project may hide a global rule. Same code shape, same settings UI.

### Membership: one column, two sources

`testruns.milestone_id` is a nullable FK. `testruns.milestone_source` is
either `'source'` (derived from a rule) or `'manual'`. **Manual always
wins**; ingest never overwrites it, and clearing a manual assignment
re-derives. Derivation runs on every property write, because properties
arrive late (env file, executor, finish body), and it is idempotent. Each
run belongs to at most one release milestone.

**Iterations/sprints** are `kind='iteration'` milestones with
`starts_at`/`ends_at`. Membership is `created_at ∈ window`: computed,
never assigned, and no column needed. ADO iterations and Jira sprints map
here.

**Changing the rules never rewrites history implicitly.** New rules apply
going forward. A **"Re-derive"** action first shows a dry-run count
("412 runs would move, 38 become unassigned"), then runs a bounded,
audited job over `milestone_source='source'` runs only. Manual
assignments are never touched.

### Unassigned runs are first-class, not an error

`milestone=isnull=true` in RSQL. Readiness views and milestone dashboards
include only assigned runs by construction. The milestones page shows an
"Unassigned runs (n)" bucket that links to the filtered runs list, so
anyone can promote a dev run by manual assignment or bulk-assign.

### Auto-materialize: yes, with guard rails

When a rule yields an unknown name, the milestone is created with
`origin='ingest'` and `status='open'`. There is no draft state: a milestone
is data, not schema, and a draft that hid its runs would surprise CI users.

Guard rails:
- **Typos and `v1.2` vs `1.2`.** Use `milestone_aliases`. A merge repoints
  the runs and keeps the old name as an alias, so a later ingest of the
  typo resolves to the target. Patterns normalize at the source, e.g. by
  stripping `v`.
- **Cardinality abuse** (pattern `.*` on `git.branch`, or
  `milestone=$GIT_SHA`). Cap open milestones with `origin='ingest'` per
  project (default 100). Beyond the cap the run stays unassigned and the
  ingest response and run detail carry a warning. This is the adversarial
  test, together with ReDoS-bounded patterns (reuse the
  requirement-sources pattern guards).
- **Tracker-governed projects.** The project setting
  `milestones.auto_create` takes `auto`, `tracker_only` or `off`.
  `tracker_only` links only to names pulled from the tracker.

### Versions vs milestones: two concepts

| | **version** (what was built) | **milestone** (what we ship toward) |
|---|---|---|
| examples | `1.2.3-rc.4`, `2026.11.08+a1b2c3` | `1.2`, `1.2.3`, `2026-Q4` |
| cardinality | one per build (high) | a handful per quarter (low) |
| shape | **property only**, typed `semver` in `property_keys` | **entity**, derived via source rules |
| needs | sort, compare, filter, "first seen in" | dates, status, verdict, tracker link |

TestLink's lesson that builds are not plans still holds: never make every
build an entity. A version *maps into* a milestone through a source rule.
In Jira terms our milestone is the fixVersion.

### CLI ergonomics (making the sources exist)

- **Auto-capture git context** in `testo upload`/`run`/`watch` as `ci`
  properties: `git.branch`, `git.tag`, `git.commit`.
  - GitHub: `GITHUB_REF_NAME` + `GITHUB_REF_TYPE`, `GITHUB_SHA`.
  - GitLab: `CI_COMMIT_BRANCH`, `CI_COMMIT_TAG`, `CI_COMMIT_SHA`.
  - Jenkins: `GIT_BRANCH`, `TAG_NAME`, `GIT_COMMIT`.
  - Fallback: local `git` if present.
  - Opt-out: `--no-git-props`.

  This is what makes "point the setting at the tag" work with zero
  pipeline edits, and it fixes a gap that exists today.
- `--milestone 1.2.3` / `TESTORAMA_MILESTONE` writes property `milestone`.
  `--version` / `TESTORAMA_VERSION` writes property `version`. Both expand
  `{KEY}` like `--testrun-ref` does. The raw API needs no new header: these
  are ordinary properties.
- **Manual assignment:** a Milestone combobox on the run detail (pick,
  create or clear, with a source chip `rule <key>` / `manual`).
- **Bulk assignment:** multi-select in the runs list → Assign; API
  `POST /api/v1/projects/{p}/milestones/{id}/testruns` with `{ids:[…]}` or
  `{rsql:"…"}`. Bounded and audited.

### External PM systems: one-way pull, link, don't own

- **CI carries a name, never an external id.** No
  `jira:fixVersion:10423`: CI knows the version string, not Jira's numeric
  id. The tracker binding lives on the milestone row.
- **Phase A (ships with the entity).** Milestone columns
  `external_tracker` (tracker def name), `external_key` and `external_url`
  (safeHref). Linking is manual, or a tracker def's
  `milestone_url_template` renders the URL from the name.
- **Phase B (tracker plane extension).** A read-only `ListMilestones` op:
  - Jira: `GET /project/{key}/versions` (name, startDate, releaseDate,
    released).
  - GitHub: `GET /repos/{repo}/milestones` (title, due_on, state).
  - ADO: only once ADO becomes an adapter (it isn't one today). Its
    iterations map to `kind='iteration'`.

  A periodic pull on the existing plane loop upserts `origin='tracker'`
  milestones, matched by name or alias. It never deletes, and Jira's
  `released` maps to our `released`.
- **Bidirectional? No.** We never create, rename or release versions in
  the PM tool; that is its authority. The only outbound coupling is a
  `{milestone.*}` template namespace in issue bodies, plus an optional
  per-def `set_fix_version` when an issue is created. Readiness comments
  back to the PM tool would be a later, separate spec.

### Is it generic?

The generic primitive is **"source rules over run properties → a
materialized entity"**: the `requirement_sources` pattern applied to runs.
It is not a "run collection" table, because ad-hoc grouping is already
covered by saved RSQL filters. Milestone is the first entity built this
way. An environment registry (Tier 3) would reuse the same rule-table
shape. Nothing new to learn: the same planes, patterns, settings UI and
manual-override posture as defect `match_source`.

### Query implications

- **RSQL (testruns):**
  - `milestone==1.2.3` resolves the name or an alias.
  - `milestone.status==open`.
  - `milestone.kind==iteration` resolves through the window join.
  - `milestone=isnull=true` selects unassigned runs.

  Results and cases inherit through the testrun join. `version` gets
  semver comparison from its registry type.
- **Dashboards filter bar.** Milestone becomes a first-class filter with
  relative tokens `@current` (latest open by `due_at`, then `sort_key`)
  and `@previous`. A readiness dashboard then follows the release without
  editing.
- **Daily rollup.** The `analytics_daily` key includes
  `milestone_id NULL`, so unassigned runs aggregate to a NULL bucket.
  Iterations need no key because they are date ranges.
- **Milestone verdict.** An ordered rule over `milestone_cases`: new
  failed > broken > known-fail > unknown/not-run > passed. Recomputed on
  run finish and **frozen** at `released` (same snapshot posture as the
  run verdict).
- **Gates.** The per-run gate outcome feeds a "gates passed / runs"
  counter. Milestone readiness criteria (coverage %, pass %, blocking
  defects) are a later gate-policy extension.

### Schema (fresh-schema law: edits to the owning CREATEs, no deltas)

```sql
-- 00015 (beside label_kinds): typed property keys
CREATE TABLE property_keys (
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  org_id VARCHAR(30) NOT NULL DEFAULT 'org_…01' REFERENCES orgs(id),
  key TEXT NOT NULL,
  type TEXT NOT NULL DEFAULT 'text'
       CHECK (type IN ('text','int','semver','date','enum')),
  status TEXT NOT NULL DEFAULT 'confirmed'
       CHECK (status IN ('default','draft','confirmed')),
  first_seen_at BIGINT NOT NULL DEFAULT 0,
  updated_at BIGINT NOT NULL, updated_by TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (project_id, key)
);  -- code defaults: version→semver, build.order→int

-- 00025 (beside requirement_sources): the source-rule planes
CREATE TABLE milestone_sources (           -- mirrors requirement_sources
  id TEXT PRIMARY KEY,
  org_id VARCHAR(30) NOT NULL DEFAULT 'org_…01' REFERENCES orgs(id),
  project_id TEXT NOT NULL DEFAULT '',     -- '' = global plane
  name TEXT NOT NULL,
  property_key TEXT NOT NULL,              -- run property only
  key_pattern TEXT NOT NULL DEFAULT '',    -- '' = whole value
  name_template TEXT NOT NULL DEFAULT '',  -- '' = extracted value
  kind TEXT NOT NULL DEFAULT 'release' CHECK (kind IN ('release')),
  enabled INTEGER NOT NULL DEFAULT 1,
  position INTEGER NOT NULL DEFAULT 0,
  created_at BIGINT NOT NULL DEFAULT 0, updated_at BIGINT NOT NULL DEFAULT 0,
  updated_by TEXT NOT NULL DEFAULT '',
  UNIQUE (project_id, name)
);  -- absent rows = code default: one rule, key 'milestone', whole value
CREATE TABLE milestone_source_hides (      -- same shape as requirement_source_hides
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  source_id TEXT NOT NULL REFERENCES milestone_sources(id) ON DELETE CASCADE,
  org_id VARCHAR(30) NOT NULL DEFAULT 'org_…01' REFERENCES orgs(id),
  hidden_at BIGINT NOT NULL DEFAULT 0, hidden_by TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (project_id, source_id)
);

-- 00001 (next to testruns, so the testruns FK resolves)
CREATE TABLE milestones (
  id VARCHAR(30) PRIMARY KEY,              -- ms_ + ULID
  org_id VARCHAR(30) NOT NULL DEFAULT 'org_…01' REFERENCES orgs(id),
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  kind TEXT NOT NULL DEFAULT 'release' CHECK (kind IN ('release','iteration')),
  name TEXT NOT NULL,
  sort_key TEXT NOT NULL DEFAULT '',       -- semver-normalized ordering
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'open'
       CHECK (status IN ('planned','open','released','archived')),
  starts_at BIGINT, due_at BIGINT, released_at BIGINT,
  origin TEXT NOT NULL DEFAULT 'manual'
       CHECK (origin IN ('manual','ingest','tracker','api')),
  external_tracker TEXT NOT NULL DEFAULT '',
  external_key TEXT NOT NULL DEFAULT '',
  external_url TEXT NOT NULL DEFAULT '',
  verdict TEXT CHECK (verdict IS NULL OR verdict IN
       ('failed','broken','known','unknown','passed')),
  verdict_at BIGINT,
  created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL,
  updated_by TEXT NOT NULL DEFAULT '',
  UNIQUE (project_id, kind, name)
);
CREATE INDEX ix_milestones_project_status ON milestones(project_id, status, due_at);

CREATE TABLE milestone_aliases (
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  org_id VARCHAR(30) NOT NULL DEFAULT 'org_…01' REFERENCES orgs(id),
  alias TEXT NOT NULL,
  milestone_id VARCHAR(30) NOT NULL REFERENCES milestones(id) ON DELETE CASCADE,
  PRIMARY KEY (project_id, alias)
);

CREATE TABLE milestone_cases (             -- survives result retention
  milestone_id VARCHAR(30) NOT NULL REFERENCES milestones(id) ON DELETE CASCADE,
  org_id VARCHAR(30) NOT NULL DEFAULT 'org_…01' REFERENCES orgs(id),
  case_id TEXT NOT NULL,
  status TEXT NOT NULL,                    -- final-attempt status
  known INTEGER NOT NULL DEFAULT 0,
  testrun_id VARCHAR(30),                  -- may outlive the run: no FK
  result_at BIGINT NOT NULL,
  PRIMARY KEY (milestone_id, case_id)
);

-- testruns (00001 CREATE): two columns + index
  milestone_id VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
  milestone_source TEXT CHECK (milestone_source IS NULL
       OR milestone_source IN ('source','manual')),
CREATE INDEX ix_testruns_milestone ON testruns(milestone_id, created_at);

-- defects (00002 CREATE): two columns
  introduced_milestone_id VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
  fixed_milestone_id      VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,

-- project_settings key (no table): milestones.auto_create = auto|tracker_only|off
```

Placement: `milestones` and `milestone_aliases` go in 00001 before
`testruns` (the FK must resolve). `milestone_cases` goes after `test_cases`.
`milestone_sources` and `milestone_source_hides` go in 00025, beside the
pattern they mirror.

**Project-scoped, not space-scoped.** RBAC stays at project level, and
Jira versions are per project too. A cross-project release ("web + api
ship 2026.11") is a **space view that groups milestones by name**, with no
cross-project FK. Global source rules let an org standardize on
`release/*` once.

### Lane split (proposal)

1. **Schema + derivation:**
   - tables, source-rule evaluation, manual precedence, auto-create cap,
     aliases/merge, RSQL fields, re-derive dry-run + job;
   - adversarial tests: cardinality cap, ReDoS patterns, alias loops,
     late-property re-derivation, manual never overwritten,
     cross-project id refusal, label-as-source refusal.
2. **Rollup + `milestone_cases` + verdict** (rides on `analytics_daily`).
3. **CLI:** git auto-capture, `--milestone`, `--version`, bulk-assign API.
4. **UI:** source-rules settings (reuses the requirement-sources UI),
   milestone page, run picker, unassigned bucket, dashboard
   `@current`/`@previous`. Uses impeccable + DESIGN.md.
5. **Tracker Phase B:** `ListMilestones` for Jira/GitHub, pull loop.

Each lane needs its openspec change first (rule 7). The user's two
questions land verbatim in that proposal: the original milestone question
and the "project setting to select a property … dev runs" refinement.
