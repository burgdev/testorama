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
Tracker definitions SHALL layer a deployment-owned locked file (trackers.yaml, which may
carry secrets) over API-managed rows; file entries win by name and refuse API
overwrites/deletes with 409, secret-shaped fields refuse at the API with 400, and
secrets never leave the server (listings carry has-value flags only).

#### Scenario: Locked name refuses API writes
- **WHEN** an API PUT or DELETE names a tracker owned by trackers.yaml
- **THEN** the write refuses with 409 and the file layer keeps serving

#### Scenario: Secret never accepted via API
- **WHEN** an API body carries a token or webhook secret
- **THEN** the write refuses with 400 naming the deployment-held channels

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
Two-way sync SHALL map defect transitions to issue operations (create on the create-on
state; close via close_map; comment otherwise) and verified tracker webhooks back onto
the defect (comment → note, issue state → defect state via state_map, respecting the
defect state machine). Webhooks are HMAC-SHA256 signature-verified (X-Hub-Signature-256),
replay-deduped per (tracker, event id), and match unmapped issues to defects through the
marker — never by guesswork.

#### Scenario: Issue closed in tracker
- **WHEN** a linked tracker issue closes and the state map says closed→fixed
- **THEN** the defect transitions to fixed and affected case mutes lift

#### Scenario: Replayed webhook applies nothing
- **WHEN** the same tracker delivery arrives twice
- **THEN** the second delivery answers 200 duplicate and changes no state

#### Scenario: Unsigned webhook refused
- **WHEN** a webhook arrives without a valid signature or the tracker has no secret
- **THEN** the mount refuses with 401 and applies nothing

#### Scenario: Webhook flood rate-limited
- **WHEN** one source IP exceeds the webhook admission budget (default 60/min)
- **THEN** further deliveries answer 429 with Retry-After before the body is read,
  and retried deliveries are accepted again once capacity refills

#### Scenario: Failed apply is retried, not swallowed
- **WHEN** an accepted webhook fails to apply (transient 5xx)
- **THEN** the delivery is not marked seen and the tracker's retry re-processes it
  (the dedupe row lands only after a successful apply)

#### Scenario: Forged marker cannot hijack adoption
- **WHEN** untrusted defect text (title, failure message) embeds a defect marker
  naming a different defect
- **THEN** the rendered issue body still carries this defect's exact appended marker
  and adoption resolves to the last marker in the body — never the forged one

