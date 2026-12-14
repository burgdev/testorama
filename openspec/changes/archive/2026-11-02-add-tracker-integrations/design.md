# Context

Specs: 12 (tracker sync semantics, marker primitive, state mapping into
the defect machine), 09 (config layering + secret posture), 08 (scopes,
webhook auth), 10 (OpenAPI drift gates), 01 (defect events). Builds on
the LANDED core: add-triage-defects (defect machine, events, triage
action log) and add-link-templates (the shared template engine in
internal/template — consumed, not modified).

## Goals / Non-Goals

**Goals:** defect → GitHub Issues / Jira issue creation with templated
bodies and the defect marker; create/comment/close driven by defect
transitions; webhook IN (signature-verified, replay-safe) landing defect
notes and state-map transitions; locked-vs-editable definition layering
exactly like links.yaml; secrets held by the deployment only; failures as
visible async job status; e2e coverage against httptest stub trackers.

**Non-Goals:** sidecar adapter plugins (superseded — adapters are
server-side), GitLab/YouTrack adapters (follow-up change; the client
contract generalizes), bi-directional comment mirroring beyond webhook
notes, dedup automation across trackers.

## Decisions

- **Server-side adapters over plugin sidecars.** The original plan
  (plugins/tracker-*) predated the shared-engine + config-dir patterns;
  GitHub Issues + Jira REST via net/http inside internal/tracker keeps
  the surface testable end-to-end (httptest stubs) with zero new deps.
- **Layered definitions mirror links.yaml**: trackers.yaml is the locked
  layer (deployment-owned, may carry secrets), API rows editable, file
  wins by name, 409 on PUT/DELETE of locked names, secret fields refuse
  400 at the API.
- **Outbound runs on an async queue fed by an event_outbox tailer** (its
  own cursor, the triage consumer's lane): enqueueing happens after the
  triage transaction commits, so tracker outages can never fail or slow
  a defect mutation. Creates are idempotent through the mapping;
  comment/close dedupe on the outbox event id.
- **Webhook auth is the HMAC signature** (GitHub's X-Hub-Signature-256
  scheme; Jira fronted by a proxy/automation rule adding the same
  header). No secret → 401; replays dedupe on (tracker, event id) and
  answer 200 {duplicate:true} to avoid retry storms.
- **Webhook admission is rate-limited per source IP on the mount itself**
  (token bucket, default 60/min, 429 + Retry-After before the body
  read): the route is public, and the shared pre-auth IP limiter never
  sees public routes — the flood guard must live in-lane.
- **The dedupe row lands only after a successful apply** (at-least-once
  IN): marking seen before apply swallowed events whenever a transient
  failure raced the tracker's retry into duplicate:true. The residual —
  a racing duplicate doubling one note — mirrors the outbound lane.
- **The defect marker is the human-filed-issue match**: bodies embed
  `<!-- testorama-defect:{id} -->` (appended when a template omits it);
  webhooks for unmapped issues adopt via the marker, never guess. The
  append check is exact (this defect's marker) and adoption resolves on
  the LAST match — a forged marker quoted from untrusted defect text
  (titles/failure messages render into bodies) can neither suppress the
  authoritative append nor redirect adoption.
- **One outbound client lane per tracker, cached on the plane** (rebuilt
  when a client-shaping field changes — token, base URL, pacing knobs):
  rate_per_min pacing state must survive across jobs; a fresh client per
  job reset the min-interval clock every call.
  *Hardening follow-up (catch-up review #4 F2):* the lane's base_url now
  passes an always-on http(s)-only scheme gate at `Def.validate()` — the
  one choke point both definition layers (trackers.yaml and API bodies)
  parse through — and `trackers.netguard = true` in testorama.toml opts
  the whole lane into the remote-import SSRF netguard (private
  destinations refused at dial time; deliberately off by default because
  on-prem Jira Data Center targets private addresses).
- **Terminal 4xx parks, transient errors retry**: 4xx except 408/429 is
  deterministic — retrying burns the backoff schedule for the same
  answer. Parking pins attempts at the cap so the claim query never
  returns the job; the status stays visible in last_error.
- **State maps respect the defect machine**: webhook-driven transitions
  reuse triage.Transition; an illegal hop (e.g. issue reopened while the
  defect is new) lands as a note, not a failure.
- **Snapshot sections append** (trackers, tracker_issues) — no schema
  bump; absent sections import as no-ops (documented v1 rule).

## Risks / Trade-offs

- Tracker API drift: contract pinned by httptest stubs exercising the
  exact wire shapes (create/comment/close/transitions); per-call timeouts
  + per-tracker rate pacing bound blast radius.
- Jira webhooks unsigned at the source: documented proxy/automation-rule
  requirement; the mount refuses unsigned traffic outright.
- At-least-once outbound delivery: a worker crash between the tracker
  call and the done-write can re-post one comment; dedupe keys absorb
  everything event-driven. The one window without a dedupe key is
  create: a crash between CreateIssue and the mapping write leaves the
  stale job to requeue (10 min stale-running guard) and file a duplicate
  issue — documented as at-least-once in trackers.md; a future change
  could search-by-marker before filing to close it.
- Unbounded queue history: done tracker_jobs (7 d) and webhook dedupe
  rows (30 d) are pruned by a gated sweep riding the worker tick; both
  DELETEs ride indexes (the webhook-events time index ships in the
  migration for exactly that).
