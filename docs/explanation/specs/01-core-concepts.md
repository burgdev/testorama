# Spec 01 — Core concepts & data model

Status: draft v1 · Depends on: 00 (architecture) · Feeds: all other specs

## Scope

The entity model everything else builds on: projects, launches, test results, test cases,
properties, labels, attachments, defects. Creation rules, identity rules, lifecycles, grouping.
No storage layout (→ 03), no HTTP details (→ 04), no ingest mechanics (→ 02).

## Entities

```text
Project     top namespace (repo/product). Explicit or opt-in auto-create on first ingest.
Launch      one test-run occurrence. Lifecycle: live → finished → closed (`lifecycle`).
            Identity: (project, external_ref); external_ref defaults to CI job + build order
            (PoC-proven), overridable (pipeline id, matrix shard id + parent_launch_id).
TestResult  one occurrence of one test in one launch. Status: passed|failed|broken|skipped|unknown.
            Flaky flag when retries of the same case in one launch differ.
TestCase    stable entity across launches. Stable key chain (first hit wins):
              1. ALLURE_ID / testCaseId label (adapters)
              2. historyId
              3. hash(fullName)
            Rename-tolerant while adapters send IDs; documented guidance to set IDs.
Label       name/value pairs on a result (severity, suite, feature, story, epic, host, …).
Property    key/value on a launch (branch, env, platform, device, pr, stage, runner, …).
Attachment  content-addressed blob (screenshot, trace, video, log). → 03
Defect      triage entity. → 01.defects, full design in spec 12.
```

## Status & retry semantics (Allure-compatible) — naming is normative

Vocabulary (suite-wide): **`lifecycle`** = launch phase (`live|finished|closed`); **`verdict`** =
derived outcome of a launch; **`status`** = a result's own outcome; **`state`** = defect/tracker
phase. The API never exposes a bare `status` field on launches.

* Retry = same case, same launch, multiple results → last result wins for the launch view;
  earlier ones kept as `retry_of`; statuses differ → case flagged flaky for that launch.
* Launch counters (passed/failed/broken/skipped/**unknown**/total) count **de-duplicated** results.
* Launch `verdict` (derived, for filters): failed>0 → failed; else broken>0 → broken; else
  unknown>0 → unknown; else passed>0 → passed; else skipped. (`unknown` arrives from allure2
  adapters; the JUnit parser never emits it — 02.)
* Case flaky rollup (specified now, computed by aggregates in M1): `flaky%` = launches with the
  flaky flag / launches with ≥ 1 result, trailing window (default 30 launches or 90 d, per
  project config). **The window is anchored to the case's `last_seen`, not wall-clock now** —
  recomputes are pure functions of stored rows (rebuild parity, no time-slide pseudo-drift);
  a stale case keeps its last window instead of decaying. Rebuild recomputes identically
  (03 golden test).

## Grouping (two metadata axes, no hardcoded dimensions)

* **Launches group by properties** — discovered from `environment.properties`, `executor.json`,
  CI env, agent flags. Curated via `property_config` (enabled, display_name, description,
  show_column, metric). "Branch" is a property + a per-project **baseline-branches list**
  for trend comparison; everything else is plain filtering.
* **Test cases group by labels** — dynamic trees (suite/feature/story/epic/severity/custom),
  exactly like TestOps "project trees": metadata navigation, not folders.

## Defects (summary — full spec in 12)

State machine `new → known → fixed → verified` (+ `invalid`), categories
`product|test|env|known` (suite-wide; 12 inherits). Links: N:M to cases, per-result occurrences, scopes
(label / RSQL query / project). Tracker issues are a projection (tracker stays authoritative).

## Events emitted (consumed by 05 live, 07 plugins, 12 integrations)

**This registry is canonical** — 05 (SSE framing) and 07 (webhook framing) add framing only,
plus two non-hook view events (`launch.progress`, `project.activity`) that are never
webhook-delivered, and one ops-internal alarm (`storage.disk_alarm`) that carries no
project scope (unrestricted streams only).

```text
project.created                       launch.started
launch.finished (reason: explicit|implicit-batch|heartbeat|timeout)
launch.closed   (explicit close of a finished launch)
result.ingested (result summary)       case.first_seen
case.status_changed (kind: regression|new_failure|recovered|flaky)
defect.created|updated|state_changed   attachment.stored
ingest.quarantine (unparsable upload quarantined — 02 failure table)
storage.disk_alarm (ops-internal: ingest paused on disk pressure, no
project scope — 02/03)
```

Event payloads are versioned (spec 10) and carry: entity ids, stable keys, launch properties
(bounded: configured + promoted keys only), actor (`system|plugin:<name>|user:<id>`).
**Field-level payload schemas are defined exactly once** — as Go types, generated into the
plugin SDK as JSON Schema (07); this registry lists names + required fields and is the
naming authority (kind order here is canonical: `regression|new_failure|recovered|flaky`).

## API surface owned by this spec (details in 04)

CRUD-ish reads on projects/launches/results/cases; writes are ingest (02), triage/defect
actions (12), config (09). Case merge/split is an explicit admin action (audit-logged).

## Failure modes

| Failure | Behavior |
|---|---|
| Adapter sends no IDs and test is renamed | New case created (history splits) — documented; merge action exists |
| Results arrive after launch `closed` | **Rejected (409) + file quarantined + `ingest.quarantine` event** (normative — 02) |
| `external_ref` NULL (no executor.json, no flag) | PoC lesson: NULLs break UNIQUE idempotency → explicit select-then-upsert; a NULL-ref launch is idempotent per API key but we *warn* and recommend always passing one |
| Stable-key collision (two projects same IDs) | Scoped per project by definition |
| Duplicate concurrent first-sighting of a case | Serialized writer (SQLite) / unique index + retry (Postgres) |

## Security notes

Case merge/split and defect actions are audit-logged (actor, before/after). No PII is assumed in
any entity; properties may carry hostnames — flagged in docs.

## Open questions

1. Project deletion semantics: soft-delete + retention window vs. explicit purge command?
2. Case versioning (TestOps-style: case has versions per rename)? Deferred — merge covers v1.
