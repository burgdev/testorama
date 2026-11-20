# defect-automation Specification

## Purpose
TBD - created by archiving change add-defect-automation. Update Purpose after archive.

## Requirements

### Requirement: Defect automation is a plugin on the event hook
Defect auto-resolution SHALL be delivered as a first-party plugin
(testorama.defect-automation) riding the notification router's event
deliveries and acting through the public API; core defect semantics,
the state machine, and the tracker plane SHALL NOT change. The plugin
SHALL authenticate with a dedicated API key delivered as a named
credential (never the manifest, never the environment), and every
auto-action's resolution note SHALL name the plugin, the rule, and its
evidence.

#### Scenario: Zero core footprint

- **WHEN** the plugin resolves a defect
- **THEN** it does so through the public transition API under its key's audit identity, and the resolution note names the plugin, the rule (N or issue-closed), and the evidence runs (or tracker issue and actor)

#### Scenario: Credential validation is loud

- **WHEN** the named credential carries an unknown key or a malformed value
- **THEN** the whole credential is rejected: health reports degraded with the reason, and event deliveries are refused (terminal) with that reason — a typo never reads as "rule off"


### Requirement: N consecutive green runs resolve a defect
The plugin SHALL resolve a defect to `fixed` when its linked cases
(explicit links ∪ attached occurrence cases) are green in N consecutive
finished runs of the defect's project (N per project via
`auto_resolve_after_runs`, 0 = off). The counter SHALL reset to zero on
any failed, broken, or unknown result of a linked case (consecutive,
never cumulative). A run SHALL count only when every linked case is
green in it; partial coverage, skipped cases, and (by default) flaky
passes SHALL be neither increment nor reset (`flaky_counts_as_pass`
opt-in, disclosed in the note). A run that finished before the defect's
creation SHALL never count. A defect in state `new` SHALL resolve via
the acknowledging hop (new→known→fixed).

#### Scenario: Reset on failure

- **WHEN** a defect's streak is N−1 and a finished run carries a failed result for a linked case
- **THEN** the streak resets to zero and the defect does not resolve; N further consecutive green runs are required

#### Scenario: Pre-creation runs are not evidence

- **WHEN** a defect is created after a green run finished but before the router delivers that run's event
- **THEN** the delivery does not count toward the defect's streak

#### Scenario: Project scope is structural

- **WHEN** N green runs finish in a different project than the one holding the defect (same stable test key or not)
- **THEN** the defect is untouched — the plugin only ever consults the event's own project, and per-project settings (N, flags, enabled) resolve per the event's project


### Requirement: Human re-open exempts from auto-resolve
A defect re-opened (fixed/verified → known) by a human-in-origin actor (any actor other than `system` and `plugin:*`) SHALL be
exempt from auto-resolve for its current lifetime: greens keep being evaluated but never
fire. The exemption SHALL end when the defect next reaches any closed state
(fixed/verified/invalid). The system's recurrence re-open SHALL NOT exempt.

#### Scenario: Human re-open wins

- **WHEN** a defect resolved by the plugin is re-opened by a user, an admin key, or a tracker state map, and further runs go green
- **THEN** the defect stays open until a human acts, and the audit trail shows no further plugin transitions on it

#### Scenario: Recurrence re-open does not exempt

- **WHEN** a defect re-opens via the system's recurrence rule (or another plugin) and then passes N consecutive green runs
- **THEN** the plugin resolves it again

### Requirement: Issue-closed resolution rides the tracker plane
With `resolve_on_issue_closed` enabled for the project, the plugin SHALL
resolve an open, non-exempt defect when a linked tracker issue's last known state is in the
configured closed set (default `closed,done,resolved`), with the note naming the tracker,
issue, and the actor of the triggering event. Detection SHALL ride the tracker plane's
existing inbound webhook artifacts (issue-link state updates and the defect.updated note
events it writes for unmapped states); the plugin SHALL NOT poll trackers. When the
tracker's own state map already resolves the defect, the plugin SHALL observe a closed
defect and do nothing.

#### Scenario: Unmapped closed state

- **WHEN** a tracker webhook delivers an issue state the tracker's state_map does not map and that state is in the plugin's closed set
- **THEN** the plugin resolves the defect with evidence naming tracker, issue and actor

#### Scenario: Core resolves first

- **WHEN** the tracker's state_map maps the closed state to a defect transition
- **THEN** core applies it and the plugin takes no action

### Requirement: Delivery idempotency and failure posture
The plugin SHALL be idempotent under at-least-once delivery: by event
id AND by per-defect run evidence (a replayed run never counts twice,
including across a crash between acting and persisting). Transport-class
API failures (unreachable, 5xx, throttle) SHALL answer the delivery as
a protocol error so the router holds its cursor and retries; terminal
states (bad key, raced transition, gone defect) SHALL answer as
audited refusals. Rule state SHALL persist in one atomically-written
file whose loss only forgets in-flight streaks, never correctness.

#### Scenario: Crash window redelivery

- **WHEN** the plugin resolves a defect but crashes before persisting its state, and the router redelivers the event
- **THEN** the redelivery neither double-counts the run nor re-transitions the defect

#### Scenario: Terminal refusal is visible

- **WHEN** the plugin's key loses its scopes
- **THEN** deliveries are refused terminally with the API error in the detail, the router audits the refusals, and no event is silently dropped
