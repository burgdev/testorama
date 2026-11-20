# issue-tracking Specification

## Purpose
TBD - created by archiving change add-tracker-integrations. Update Purpose after archive.
## Requirements

### Requirement: Defect triage workflow
Failures SHALL fingerprint-match existing defects (attach, stop re-triage) or create triage
suggestions; scope-based defects suggest links by label/RSQL-query match and never
silently mute.

#### Scenario: Recurring failure auto-attached
- **WHEN** the same failure signature arrives in a later test run
- **THEN** the result attaches to the existing defect and appears as a known failure


### Requirement: Tracker definition layering

Tracker definitions layer a SHALL deployment-owned file layer over per-org
API rows; by-name resolution MUST walk the CALLER's effective layer
(the file layer plus the caller org's API rows). A tracker name owned
by another org MUST be indistinguishable from a nonexistent one on
every org-scoped surface (no cross-org existence oracle). The
deployment's file layer remains visible to every org by design, and
the operator's instance scope ("") sees all rows.

#### Scenario: Foreign tracker name on the issue-create route

- **WHEN** a tenant names a tracker that exists only in another org's
  API layer
- **THEN** the response is the same no-leak 404 (tracker-not-found,
  name-normalized byte-identity with a nonexistent name) while a
  same-org def that exists but does not serve the project keeps the
  honest 409


### Requirement: Per-defect issue creation
Confirmed defects SHALL file issues on configured trackers with title/body rendered
through the shared template engine ({defect.*}/{testrun.*}/{var.*}) and the defect marker
embedded; the issue URL links back on the defect's API surface. Outbound calls run on an
async queue with per-call timeouts and per-tracker rate pacing — tracker failures are
visible job status and never fail or slow a triage action.

#### Scenario: Defect confirmed files the issue
- **WHEN** a defect reaches the tracker's create-on state (default known)
- **THEN** the tracker issue is created with the rendered body + marker and linked back

#### Scenario: Tracker outage is visible, not fatal
- **WHEN** the tracker returns errors while a triager works the queue
- **THEN** the job row shows the failure and retries with backoff while confirm,
  transition and mute keep succeeding

#### Scenario: Terminal tracker errors park instead of retrying
- **WHEN** a tracker call fails with a 4xx other than 408/429 (e.g. 401 bad credentials)
- **THEN** the job parks after the first attempt with the HTTP status in its last error
  and is not retried, while 5xx/408/429 keep retrying with backoff

#### Scenario: Queue history is bounded
- **WHEN** done jobs age past 7 days or webhook dedupe rows past 30 days
- **THEN** the periodic sweep removes them while pending/failed jobs and recent rows stay


### Requirement: Tracker adapter sync

The tracker plane reacts SHALL to defect events and inbound webhooks through
the applicable definitions; adoption of an unlinked issue is by the
body marker. Effect-bearing resolution MUST be org-bounded: the
webhook lane's name resolution stays instance-wide (the public mount
has no caller org; trackers.name is a global primary key and the HMAC
signature over the def's own secret is the auth), but MARKER ADOPTION
MUST be gated to the def's owning org — an API-layer tracker adopts
only defects in its own org; file-layer defs (the deployment-wide
operator layer) adopt across orgs. The job lane (create/comment/close)
MUST resolve the def inside the DEFECT's org (defect → project → org):
a foreign def — including a name freed by delete and re-created by
another org — MUST refuse as if the definition was removed, never act
with the foreign def's credentials.

#### Scenario: Forged marker cannot hijack adoption

- **WHEN** untrusted defect text (title, failure message) embeds a defect marker
- **THEN** the rendered issue body still carries this defect's exact appended marker
  and adoption resolves to the last marker in the body — never the forged one

#### Scenario: Foreign-org marker is not adopted

- **WHEN** a validly-signed webhook from an API-layer tracker carries a
  body marker naming a defect in another org
- **THEN** the event is acknowledged as not-ours (applied=false, no
  link row, no state drive); the same marker naming a defect in the
  tracker's own org is adopted

#### Scenario: Freed tracker name cannot pick up a queued job

- **WHEN** a queued tracker job's named definition is deleted and the
  name is re-created by another org before the job runs
- **THEN** the job fails closed with the removal refusal and the
  foreign tracker endpoint is never called
