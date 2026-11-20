# examples Specification

## Purpose
TBD - created by archiving change add-example-suites. Update Purpose after archive.
## Requirements

### Requirement: The examples tree is the gallery
examples/ SHALL contain exactly: demo/ (THE demo app home — its test
suites at tests/python, tests/js, tests/c, tests/large, and its
reference config testorama.toml), config/ (the deploy wiring examples
ui-proxy/ and ui-split/ — server wiring, not the demo), plugins/ (the
example SERVER plugins — hello and ai-verdict; they document the
plugin protocol, not the ingest format, and predate the gallery), and
README.md (the index table). No test-run output or state may be
committed. (Mid-work update, task 1: the pre-existing examples/plugins/
stays — moving it is out of this lane's zone; the gallery index links
it as a pointer, not a runner.) (Mid-work update, task 8 — owner
ruling 'This should all be in the demo app / Examples/demo/tests/python':
the suites moved from examples/{python,js,c,large}/ into
examples/demo/tests/, the reference toml from examples/config/ into
examples/demo/testorama.toml, and examples/python/README.md folded
into the demo tree; the deploy wiring stays in examples/config/.)

#### Scenario: The tree stays layered
- **WHEN** the examples/ tree is listed
- **THEN** it contains exactly demo/, config/ (wiring only), plugins/ and
  README.md, with every runner suite under demo/tests/ and no committed
  test-run output or state anywhere in the tree


### Requirement: The demo app home owns the suites and the config
examples/demo/ SHALL be the demo app: its test suites under
examples/demo/tests/ (python, js, c, large — the gallery runners are
the demo's test suites, python first among equals as the demo tour's
engine) and the demo app's config at examples/demo/testorama.toml.

#### Scenario: One demo app home
- **WHEN** a runner suite or the demo config is looked for
- **THEN** it is found under examples/demo/ (tests/python, tests/js, tests/c,
  tests/large, testorama.toml) — never in a sibling of demo/ except the
  deploy wiring that belongs to examples/config/


### Requirement: The reference config is schema-complete
examples/demo/testorama.toml SHALL carry every knob the config schema
ships, commented, grouped by section, naming the env-var twin where one
exists.

#### Scenario: Doctor passes on the shipped file
- **WHEN** `testorama --config examples/demo/testorama.toml doctor` runs
- **THEN** the file validates as shipped (all defaults) and every schema knob
  is present, commented, with its env-var twin named


### Requirement: Runner suites are format-parity twins
The js and c suites SHALL emit the same status palette as the python
suite (stable pass, deterministic fail, broken, skip, flaky-with-retry,
a parameterized matrix with exactly one failing combo, attachments) so a
single Testorama project shows comparable reports across runners.

#### Scenario: Comparable reports across runners
- **WHEN** the python, js and c suites are uploaded into one Testorama project
- **THEN** each run shows the same palette and counters (9 passed, 2 failed,
  1 broken, 1 skipped, +1 flaky; total 13) with attachments of every flavor


### Requirement: The large suite scales the surfaces
examples/demo/tests/large/ SHALL provide hundreds of tests across many
hierarchy levels with seeded determinism (same seed = same report),
enough volume to exercise pagination, keyset cursors, lazy tree
loading, and the report under load; the generator is committed and
single-command.

#### Scenario: Same seed, same report
- **WHEN** the generator runs twice with the same seed
- **THEN** the regenerated result files are byte-identical and the report
  carries hundreds of cases across six hierarchy levels


### Requirement: The zitadel stack ships a one-shot SSO setup
`examples/compose/zitadel-postgres/` SHALL provide a one-shot helper
(`docker compose run --rm sso-setup`, host wrapper `sh sso-setup.sh`)
that registers the single sign-on client at Zitadel through its APIs
with FIXED DEFAULTS and no prompts: org `testorama`, project
`testorama`, OIDC app `testorama-web` (public client, PKCE,
development mode for the plain-http localhost redirect, redirect URI
`http://localhost:8081/api/v1/auth/oidc/callback` + post-logout), and
the human user `dev` with a generated password printed ONCE. The
helper SHALL authenticate as a service user whose personal access
token Zitadel provisions at first start into a shared volume (no
admin password on the wire, no Console interaction), it SHALL be
idempotent (existing org/project/app/user reused, an existing user's
password never changed), and the host wrapper SHALL write/update the
stack `.env` with issuer + client id together (the both-or-neither
law) and print the recreate-testorama step plus the matching
Testorama user creation call.

#### Scenario: One command replaces the Console walkthrough
- **WHEN** the stack is up (postgres + zitadel healthy) and
  `docker compose run --rm sso-setup` runs against a fresh Zitadel
- **THEN** org, project, OIDC application and the dev user exist at
  Zitadel, the client id and the generated password are printed, and
  re-running the helper reuses everything without changing the
  password

#### Scenario: A stack that predates the helper says so
- **WHEN** the helper runs against a Zitadel first started without
  the setup token provisioning (no /setup/pat in the shared volume)
- **THEN** it fails with an explanation naming the recreate step
  instead of a stack trace
