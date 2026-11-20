# security-invariants Specification

## Purpose
TBD - created by archiving change add-security-invariants. Update Purpose after archive.
## Requirements

### Requirement: Foreign-project isolation is swept, not per-route

The repository SHALL carry a table-driven sweep that walks the ENTIRE
mounted route table (the drift tests' mux walk) and asserts, for every
route carrying a project path or derived ref, that a project-A-scoped
principal's probe against project-B resources is byte-identical —
modulo the request's own echoed tokens — to the same probe against
nonexistent ids, across the viewer/editor/project-admin principal cast
and unauthenticated; and that no foreign data markers surface.

#### Scenario: The sweep cannot silently shrink

- **WHEN** a new parameterized route is mounted without a seed in the
  sweep's param table
- **THEN** the sweep fails its completeness assertion (no silent skip)

#### Scenario: A distinguishable refusal is a finding

- **WHEN** a foreign-resource probe answers a different status or byte
  body than the storage-miss control (a classification- or
  validation-order oracle)
- **THEN** the sweep fails (or the shape is ledgered as an exact known
  finding that must be dropped when its fix lands)





### Requirement: Standing-filter visibility is swept on both planes
The repository SHALL carry a mux-driven sweep asserting that
out-of-boundary rows are byte-indistinguishable from nonexistent rows
on reads AND unreachable on writes for the bounded viewer, the bounded
editor, and the viewer's PAT (the StandingResolver kindkey lane), with
unbounded-admin control legs proving the seeds exist.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Standing-filter sweep runs in the suite
- **WHEN** the sweep suite runs
- **THEN** the mux-driven sweep asserts standing-filter visibility on both planes and fails on any regression


### Requirement: PAT scope monotonicity is a property, not cases
The repository SHALL carry a property test that, for every minter shape
(direct/group/project-admin/service roles, mixed seniority) × the full
scope grammar (the route-table vocabulary plus the wildcard families
and their case/space variants) × token-project selections, proves
through the real middleware that a successfully minted PAT never passes
an authorization decision the minter's own session fails. Refusals at
the ceiling are the safe direction; known violations ride an exact
ledger.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Scope monotonicity property holds for every minter shape
- **WHEN** the property test runs over every minter shape
- **THEN** a minted PAT's scope set stays monotone under the defined lattice and the property fails on any violation


### Requirement: Ref grammars hold under the standing attack table
The repository SHALL carry attack tables (files refs, tracker names,
project segments, stored widget options) covering %-encodings, path
normalization, traversal, suffix tricks, backslashes, unicode folds,
null bytes and overlong UTF-8 — each row declaring its honest answer
class, with byte-identity to the canonical miss where applicable and
over-blocking guards (legitimate refs still serve).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Attack table rejects every hostile ref
- **WHEN** the standing attack table runs against the ref grammars (files refs, tracker names, and friends)
- **THEN** every hostile entry is rejected by the grammar under test


### Requirement: A hostile snapshot corpus stands against the importer
The repository SHALL carry a corpus of malicious snapshot bundles run
under both authorization postures (fail-closed and allow-all) asserting
the standing invariant: refused imports leave victim and instance-global
state byte-identical; accepted imports never mutate the victim project.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Malicious snapshot bundles fail closed
- **WHEN** the hostile snapshot corpus runs through the importer
- **THEN** every malicious bundle fails closed without partial state or panic


### Requirement: Browser-driven security regressions run in CI
The repository SHALL run, in CI (chromium-only), real-browser
regressions against the real web/src tree: ingestor-controlled URLs
never bind javascript:/data: hrefs (and the payloads never execute,
under the shipped CSP variants AND without any CSP); stored widget
tooltip options render richText with no injected DOM; and the served
CSP is byte-equal to the shipped go and nginx policies (both carrying
`script-src 'self'`, with inline execution actually blocked).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Real-browser regressions gate CI
- **WHEN** CI runs the chromium-only security browser suite
- **THEN** the real-browser regressions execute and fail the build on regression


### Requirement: Rate-limiter load properties are pinned
The repository SHALL pin that the pre-auth limiter stays O(1)-amortized
per Allow past its cardinality threshold (bounded wall budget under
synthetic IP cardinality), retains its hard map bound under floods, and
stays correct under concurrent Allow calls (race-detector-backed).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Pre-auth limiter stays O(1)-amortized under load
- **WHEN** the pinned load properties run
- **THEN** the pre-auth limiter stays O(1)-amortized within its pinned bounds


### Requirement: The login rate limiter bounds every attempt

The login limiter SHALL count every password attempt (correct or not)
toward its bound, with a known-good (account, IP) exemption for
honest users, so password guessing is bounded.

#### Scenario: Repeated correct guesses

- **WHEN** an attacker submits correct passwords repeatedly from one
  IP
- **THEN** the attempts count toward the limiter bound and are
  eventually refused





### Requirement: Tracker egress is guarded by default

The tracker client SHALL dial through the netguard allowlist by
default (same-host redirects only; no query-string injection into the
base URL), with an operator allowlist for on-prem endpoints.

#### Scenario: A tracker base_url pointing at a private host

- **WHEN** a tracker definition targets a private address outside the
  allowlist
- **THEN** the egress is refused





### Requirement: Blob URLs check tenancy at serve time

A blob URL SHALL serve only while the blob is referenced by a result
visible to the caller's project; revoked or foreign-project references
answer 404.

#### Scenario: A revoked credential's known hash

- **WHEN** a caller whose credential lost files:read requests a blob
  URL they previously saw
- **THEN** the answer is 404





### Requirement: Auth mode none gates on Origin

The none-mode insecure-bind path SHALL reject requests whose Host or
Origin is not the loopback or an explicitly allowed host, so DNS
rebinding cannot drive a local instance.

#### Scenario: A foreign-origin request to a local instance

- **WHEN** a page on an external origin requests an admin endpoint of
  a loopback-bound none-mode instance
- **THEN** the request is refused
