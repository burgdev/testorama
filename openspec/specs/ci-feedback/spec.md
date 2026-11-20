# ci-feedback Specification

## Purpose
TBD - created by archiving change add-ci-feedback. Update Purpose after archive.
## Requirements

### Requirement: CI feedback is a report-only plugin on the event hook

Check-run / commit-status posting SHALL be delivered as a
first-party plugin (testorama.ci-feedback) riding the notification
router's event deliveries and reading the run through the public API;
core run semantics, verdicts and gate outcomes SHALL NOT change. The
plugin SHALL authenticate with a dedicated API key carrying exactly
`testruns:read` (the structural report-only guarantee) delivered as a
named credential — never the manifest, never the environment. A CI
post SHALL NEVER mutate the run.

#### Scenario: Zero core footprint

- **WHEN** a finished run's verdict posts to GitHub and GitLab
- **THEN** the run's stored verdict, counters and gate outcome are byte-identical before and after, and the plugin made only read-scoped API calls

#### Scenario: Credential validation is loud

- **WHEN** the named credential carries an unknown key, a malformed value, or no CI token at all
- **THEN** the whole credential is rejected: health reports degraded with the reason, and event deliveries are refused (terminal) with that reason — a typo never reads as "poster off"


### Requirement: The verdict mapping is the proposal's table

The presented verdict SHALL map: passed → GitHub `success` / GitLab
`success`; failed → `failure` / `failed`; unstable → the per-project
configurable policy (`neutral` default, `success`, or `failure`),
with GitLab's neutral rendered as `success` + a description
disclosing the known-fail count. A downgraded run (core's opt-in
gate downgrade) presents `failed` and maps like any failed run. A
payload without a supported verdict SHALL be refused, never guessed
at.

#### Scenario: Unstable blocks only when configured

- **WHEN** an unstable run finishes for a project with `unstable: failure` and the default project side by side
- **THEN** the configured project's check run concludes `failure` (GitLab `failed`) while the default project's concludes `neutral` (GitLab `success`, disclosed)

#### Scenario: Verdict-less payloads refuse

- **WHEN** a testrun.finished delivery carries no verdict the mapping knows
- **THEN** the delivery is refused terminally with the unsupported verdict named — no post, no guess


### Requirement: Violated gates become check-run annotations

Every violated quality-gate rule SHALL map to one check-run
annotation anchored at `testorama/gate-policy` line = rule index + 1
— `failure` level when the check conclusion failed, `warning` when
the gate was report-only — with the violation reason and observed
value in the message. The check-run summary SHALL carry the counters,
the gate outcome and a deep link to the run view, disclosing every
truncation (the event's detail cap, the 50-annotation Checks API
cap). The check run SHALL carry `external_id = testorama:<runId>`.

#### Scenario: Report-only violation annotates without blocking

- **WHEN** a passing run finishes with a violated report-only gate
- **THEN** the check run concludes `success` with warning-level annotations (one per violated rule) and a summary that says the policy was report-only — the verdict itself is untouched

#### Scenario: Truncated violation lists disclose

- **WHEN** a violated gate's detail list exceeds the Checks API annotation cap or the event's detail cap
- **THEN** the first 50 rules annotate and the summary states how many rules were dropped by which cap


### Requirement: The commit association is conventional and pinned

The commit SHALL be resolved from the run's properties
(`git_sha`/`GIT_SHA`/`GITHUB_SHA`/`CI_COMMIT_SHA`, full 40/64-hex
only) and the target from per-project overrides
(`project.<pid>.github_repo` / `gitlab_project`) or the conventional
repo properties (`git_repo`/`GITHUB_REPOSITORY`;
`gitlab_project`/`CI_PROJECT_PATH`), the override always winning. A
run without a resolvable repo or sha SHALL be a recorded no-op settle
naming the missing piece — never an error state, never a post, never
a run mutation.

#### Scenario: Overrides win over properties

- **WHEN** a run carries `git_repo=attacker/evil` but the project pins `project.<pid>.github_repo: acme/payroll`
- **THEN** the check run posts to acme/payroll — run properties never steer the target past the operator's pin

#### Scenario: No commit is a no-op, not a failure

- **WHEN** a finished run carries no sha property
- **THEN** the delivery settles with a "no commit sha" detail the audit shows, no CI call is made, and later runs are unaffected


### Requirement: Delivery is idempotent and honestly bounded

Deliveries are at-least-once; the plugin SHALL be idempotent by
event id, by per-(run, target) evidence, AND by an existence probe
against the CI API (check runs by external_id, GitLab statuses by
name) — a replay across a crash between post and state save never
double-posts. A transport-class CI failure (network, 5xx, 429, a
rate-limited 403) SHALL answer as a protocol error (the router holds
its cursor; each redelivery is one attempt); after
`max_transport_attempts` the plugin SHALL give up honestly — a
terminal, audited refusal naming the last error, recorded so replays
stay no-ops. A terminal CI refusal (401/403, 404, 422) SHALL refuse
at once without retries.

#### Scenario: The crash window never double-posts

- **WHEN** a check-run create succeeds but the plugin crashes before saving evidence, and the event is redelivered
- **THEN** the existence probe matches the created check run by external_id and the replay settles without a second create

#### Scenario: A dead CI never blocks the lane

- **WHEN** a CI surface 500s for every attempt of a run up to the configured budget
- **THEN** the router's cursor held throughout (audited transport failures), and the next delivery after the budget is a terminal refusal naming the last error — no post was made, no run was mutated, and subsequent runs' deliveries are unaffected

#### Scenario: A bad token refuses at once

- **WHEN** the CI API answers 401
- **THEN** the delivery refuses terminally (audited once), no transport retries are attempted, and no post exists


### Requirement: Only the proposal's named CI systems ride

The posters SHALL be exactly GitHub Checks API and GitLab commit
status — no generic status-API abstraction, no additional VCS
integrations. Each SHALL arm independently by credential token; at
least one SHALL be configured (a token-less credential rejects).
Tokens SHALL travel only in request headers, never in URLs or logs.

#### Scenario: Independent arming

- **WHEN** the credential carries only `gitlab_token`
- **THEN** finished runs post GitLab statuses only, GitHub is not called, and health stays ok

#### Scenario: Secrets never leak

- **WHEN** any request, probe, error or log line is produced
- **THEN** the CI tokens appear in none of them (headers only; error bodies never echo Authorization)
