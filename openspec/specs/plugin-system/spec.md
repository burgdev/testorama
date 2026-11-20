# plugin-system Specification

## Purpose
TBD - created by archiving change add-plugin-system. Update Purpose after archive.
## Requirements

### Requirement: Registered sidecar plugins
Plugins SHALL register via manifest and receive events as at-least-once webhooks with
retries and a dead-letter queue with redelivery.

#### Scenario: Plugin down during event
- **WHEN** a registered plugin is unreachable when an event fires
- **THEN** delivery retries with backoff and lands in the DLQ; the test run flow is unaffected


### Requirement: Sync transforms with backpressure
Transform hooks SHALL run inline under a shared per-batch budget; exceeding it moves
the batch to the async worker; fail policy is per plugin.

#### Scenario: Slow transform
- **WHEN** transforms exceed the batch budget
- **THEN** ingest returns 202 and the batch completes via the worker without data loss


### Requirement: Bounded transform dispatch (per-plugin backpressure)
Plugin transform hooks SHALL run behind per-plugin bounded queues with a global
in-flight budget: admission is bounded in time, a failed admission is dead-lettered
with per-plugin accounting, the per-plugin fail policy decides the batch's fate, and
stop drains admitted work.

#### Scenario: Slow or hung plugin never blocks ingest
- **WHEN** a plugin's transform hook is slow, hung (per-call budget exceeded), or the
  plugin is disabled mid-flight
- **THEN** every ingest batch completes within bounded time: wire calls return on their
  budgets, excess submissions drop at admission, and post-breaker batches carry a
  shorter chain (a disabled plugin exposes no hooks)

#### Scenario: Drop honors the fail policy
- **WHEN** a transform job is dead-lettered at admission (queue full, global budget
  exhausted, dispatcher stopped)
- **THEN** a fail-open plugin's batch commits flagged transform_skipped, and a
  fail-closed plugin's batch is rejected whole (nothing indexed) — per the plugin's
  declared policy

#### Scenario: Dead-letter accounting is observable
- **WHEN** jobs are waiting in a lane or dropped at admission
- **THEN** the plugin's status surfaces pending and dropped counters, and stop drains
  admitted jobs before the workers exit


### Requirement: Plugin registration tokens
Plugin registration SHALL bind one live token per plugin id: minted tokens carry the
plugin's scopes, only peppered digests are retained, and re-registering rotates the
token with immediate effect.

#### Scenario: Re-register rotates
- **WHEN** a plugin id that already holds a token is registered again
- **THEN** the previous token stops verifying immediately and the new token binds the
  freshly granted scopes

#### Scenario: Verification is shape-gated and pepper-bound
- **WHEN** a token with the wrong shape, an unknown/revoked/rotated-away value, or a
token minted under a different pepper is presented
- **THEN** verification fails without revealing anything about other identities


### Requirement: Periodic plugin heartbeats
The host SHALL support an opt-in periodic health.check fan-out over running plugins,
feeding the health surface and the audit trail at the probe cadence.

#### Scenario: Heartbeat feeds status and audit
- **WHEN** a heartbeat tick probes a running plugin
- **THEN** the latest health view lands on the plugin's status and one audit row is
  written per probe, at no more than the configured cadence

#### Scenario: Hung plugin fails the probe toward the breaker
- **WHEN** a probed plugin never answers its health check
- **THEN** the probe is audited as failed and its timeouts count toward the existing
circuit breaker; non-running plugins are not probed


### Requirement: Plugin core (manifest, lifecycle, version negotiation)
The host SHALL discover plugins from the configured plugin dir via validated manifests,
negotiate plugin-API versions with both sides named on refusal, and manage each plugin
as an isolated subprocess with crash-restart backoff and an auto-disable circuit
breaker.

#### Scenario: Incompatible version refused, both sides named
- **WHEN** a manifest's `api` range excludes the host plugin API (or the handshake
  reports a version outside it)
- **THEN** the plugin is refused without a retry loop, and the error names the plugin
  id, its declared range/version, and the host's current API version and supported
  range

#### Scenario: Crash-looping plugin auto-disabled
- **WHEN** a plugin process exits, or its hook calls time out, on 3 consecutive
  failures without 30 s of stable uptime between them
- **THEN** it is restarted with exponential backoff (250 ms doubling, cap 2 s) until the
  breaker disables it; a disabled plugin exposes no hooks and never blocks the host

#### Scenario: Plugins never see host secrets
- **WHEN** a plugin process starts
- **THEN** its environment contains only injected identity variables and explicitly
  configured non-secret literals — never the host's environment — and hook payloads
  carry no server credentials
