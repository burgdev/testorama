# Spec 12 — Integrations (tracker adapters & notifiers)

Status: draft v1 · Depends on: 07 (plugin contract), 01 (defect model) · Reference plugins of the platform

## Scope

The tracker-adapter specialization of the plugin contract, the defect data-ownership model,
matching & sync, link granularity, plus the notifier/rerun/flaky-annotator plugins.

## Data ownership (architecture §8.9.1, normative)

| Data | Authority |
|---|---|
| Issue content (title, description, discussion, lifecycle) | **Tracker** |
| Defect entity (fingerprint, category, triage state) | **Testorama** |
| Links (defect↔case N:M, result occurrences, scopes) | **Testorama** |
| `verified` state (next green run) | **Testorama only** — no tracker can say it |

Local projection fields on `defects`: `tracker, tracker_key, tracker_state, tracker_synced_at`
(stale flag in UI). Never fetch-per-render; lists/analytics read local only.

## Adapter contract (specializes 07)

Capabilities: `search(query) → [issueRef]`, `create(defectDraft) → issueRef`,
`read(issueRef) → {state, title, updated_at, url}`, `updateState` (optional).

Settings schema (rendered from manifest in admin UI; secrets write-only):

```yaml
base_url: https://gitlab.example
token: <secret, server-side only>          # never in templates/JS/events/logs
project_map: {acme: "group/acme", …}       # testorama project → tracker project
issue_templates:                           # same engine as link templates (PoC)
  title: "[{defect.category}] {case.full_name} failed on {props.branch}"
  body: |
    {test.message|first_line}
    Fingerprint: {defect.fingerprint}
    Test run: {testrun.url}   Report: {report.test_url}
    <!-- testorama-defect:{defect.id} -->
labels: [testorama, auto]
state_map: {opened: known, closed: fixed, reopened: known}
policy: {create: suggest|auto, comment_on_new_occurrence: false}   # poll cadence: manifest schedules (07)
```

The **marker** `<!-- testorama-defect:{id} -->` is mandatory in created-issue templates — it
is the idempotent matching primitive (survives renames; catches hand-created issues from
prefill links).

## Matching order (on `result.ingested` with failed/broken status)

1. **Fingerprint** (case stable key + normalized failure signature) → local defect hit?
   → attach occurrence; no tracker round-trip.
2. **Scopes**: open defects' scopes (label / RSQL query over test run props / project, optional
   signature filter) match? → **suggest** link (auto-attach only with explicit policy).
3. **Tracker search** (background, debounced): open issues with marker/label/title-match →
   suggestion in triage UI, human confirms (or auto per policy).
4. Manual: paste issue URL → adapter parses (project, iid) → link.

Failure-signature normalization (fingerprint input) — **language-agnostic by design**:
`status` + first line of `message` + the first **N distinct normalized trace lines** (default
3); normalization = lowercase, collapse whitespace, strip hex/uuids/numbers/quotes/timestamps;
frames belonging to the project's own code are dropped via **configurable exclusion regexes**
(repo paths, `node_modules`, `site-packages`, vendor/stdlib heuristics per language family —
defaults shipped, tuned per project). No JVM-specific notion. Conservative by default
(over-split beats over-merge: two defects can be merged by hand, a false-merge cannot be
auto-split). **This is the knob that decides auto-match quality** — it owns a config surface
and its own test fixtures.

## Sync

Webhook-first (tracker webhook → adapter → **host API** `POST …/defects/{id}` with a
`defects:write` plugin token — a plugin→host call, not an event; endpoint registered per
project where the tracker supports it), **poll-open-only** fallback via the adapter's
manifest `schedules` (07; default every 5 m); closed defect gets one final read then stops. State mapping → defect state machine →
`testcase.status_changed` effects: `known` → affected
cases flagged/muted per policy; `fixed` → unmute. **`fixed → verified`
(normative, POLICY-LAYERED — openspec add-resolution-policies):** the
resolution policy resolves at global > space (future) > project >
per-defect override (absent fields inherit; the effective answer states
its source, and the verify transition's triage row carries the policy
snapshot). Modes: `manual` (never auto-verify); `occurrence` (the
default: N consecutive non-occurrences after `fixed_at` verify — linked
defects: N runs whose latest attempt of every linked case is green;
scope defects: N scope-matching runs with no fingerprint/override match;
optionally bounded by `withinDays`, whose passing without N surfaces the
defect in the triage queue for a human decision, never silently flips;
an occurrence resets the streak and a HUMAN re-open exempts the defect
from auto-verify for its lifetime); `quietWindow` (the legacy rule,
kept for compatibility — every linked case green after `fixed_at` /
no scope-matching failure for the window; `verify_window_days` in
triage.yaml maps here at boot). Manual verify/void always allowed.
(Testorama-only transition.)

## Prefill-link tier (no plugin, no token — core)

Link templates with `test`/`defect`-scope placeholders open the tracker's new-issue URL with
title/body prefilled (works for GitHub/GitLab/Jira/YouTrack); marker included via template.
One-way, human submits — the zero-integration path (PoC link-template engine extended with
the missing test/defect scope).

## `tracker-gitlab` (bundled, maintained)

```text
create:  POST {base}/api/v4/projects/{id|path}  body {title, description, labels}
read:    GET  {base}/api/v4/projects/{id}/issues/{iid}        → state: opened|closed
search:  GET  {base}/api/v4/projects/{id}/issues?labels=…&search=…
webhook: issues events → state_map
auth:    PRIVATE-TOKEN or Bearer (PAT, `api` scope; read-only: `read_api`)
```

## `tracker-github` (bundled, maintained)

Issues via REST (`POST /repos/{owner}/{repo}/issues`, state open/closed, search via
`/search/issues`), webhook `issues` events; same settings shape, `project_map → owner/repo`.

Other trackers (Jira, YouTrack, Azure Boards, Linear) = same contract, different
URL/auth/field names — community or commercial adapters.

## Other reference plugins

* **notifier** (Slack/Teams): subscribes `testrun.finished` + `testcase.status_changed`
  (regression), message templates (same engine), per-project channels; "saved query as
  alert" rides on this (04 open question).
* **rerun-failed**: reads a test run → emits a rerun selection list (for `--rerunfailed`-style
  runs) — allure test-plan format lands with test plans (M3).
* **flaky-annotator**: PR comments / commit statuses on flaky cases.

## Failure modes

| Failure | Behavior |
|---|---|
| Tracker down at create-time | Suggestion stays in triage queue (creation retried on confirm) |
| Token expired | Adapter health → degraded; sync pauses; triage keeps working locally |
| Human deletes tracker issue | Projection keeps last state + stale flag; defect can be closed locally as `invalid` |
| Marker stripped by user edit | Next occurrence won't auto-match → falls through to search/manual (by design) |
| Scope query too broad (matches everything) | Suggest-only default bounds damage; audit shows suggestion volume; config lint warns on scope-only defects with no signature filter |

## Security notes

Tokens server-side only (09 settings, write-only); never interpolated into templates (PoC
secret-filter rule), never in events/logs/traces (11 lint). Outbound calls from adapters are
plugin-side (their own egress); core itself makes **no** tracker calls — the tracker-adapter
contract keeps core egress-free.

## Open questions

1. Multi-tracker per project (GitLab + Jira both linked)? Model allows (defects.tracker is
   per-defect) — UI affordance later.
2. Bi-directional status (comment on issue when case goes green)? Policy-gated, v1.x.
3. Dedup across trackers (same root cause filed twice)? Merge action exists; automation later.

## Integration secret storage (decision, post-1.0)

GUI-entered secrets (tracker tokens: GitLab/Jira/GitHub) seal via an
internal/secrets Keeper — envelope encryption, the Grafana/Gitea pattern:
AES-256-GCM (stdlib), master key from TESTORAMA_SECRET_KEY (_FILE variant for
docker secrets), AAD binds name+version, key_id column enables rotation (lazy
re-encrypt walker on the jobs registry). Default keeper: env-key; optional
vault-transit/KMS keepers later behind the same interface. Ciphertext-only at
rest, write-only over the API (masked last4), never in logs, never in state
snapshots (excluded by design in add-state-snapshots).
