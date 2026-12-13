# docs Specification

## Purpose

The documentation site and product content: guides-first docs, the generated API reference and screenshots, the examples gallery, and the one-command demo.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `documentation` — 14 requirements — the docs site structure, generated reference, versioning
- `examples` — 6 requirements — the examples gallery and reference configs
- `docs-screenshots` — 3 requirements — generated screenshot pairs on guide pages
- `demo` — 1 requirement — the one-command demo suite
## Requirements
### Requirement: Guides-first documentation
The site SHALL provide task-oriented how-to guides for the core flows (upload from CI,
live watching, filtering, deploy, rebuild/restore) with copy-pasteable, tested snippets.

#### Scenario: New user quickstart
- **WHEN** a reader follows the quickstart verbatim
- **THEN** they get a running server, an uploaded result set, and a viewed test run

### Requirement: Generated API reference

The HTTP API reference SHALL be the interactive explorer over the
committed OpenAPI artifact (`api/openapi-v1.json`, the single source of
truth); no per-tag generated pages SHALL exist. The binary SHALL serve
/docs unauthenticated for air-gapped installs.

#### Scenario: Endpoint change without docs

- **WHEN** an endpoint changes and the committed spec is regenerated
- **THEN** the explorer renders the new endpoints on the next docs
  build (the spec copy rides `just docs`); the spec drift gate keeps
  the artifact honest

### Requirement: The docs tree is the seven-tab, audience-ordered structure

The documentation SHALL ship as the seven-tab tree (Get started, Guides,
Send results, Self-hosting, Developers, Reference, Changelog) ordered by
audience (users, then senders, then self-hosters, then developers), with
every page reachable in the nav and the llms.txt index listing every page.

#### Scenario: A user lands on the docs

- **WHEN** a reader opens the docs root
- **THEN** the quick-start path reaches a working server without touching
  developer or maintainer content

### Requirement: Code samples embed from examples via the checked snippet seam

Documentation prose SHALL embed runnable code from `examples/` through the
snippet seam (quoted file:section references with `check_paths` enabled);
a broken reference fails the strict build, and no page carries an
openspec reference.

#### Scenario: An example file renames a section

- **WHEN** an embedded example section marker is renamed or removed
- **THEN** the strict docs build fails with the unresolved snippet path

### Requirement: Generated reference pages carry drift gates

The CLI, configuration, and plugin reference pages SHALL be generated
from their sources (pflag help, config schema, plugin registry) with
committed thin wrappers pinned by drift tests; the reference
regenerates at build time and hand edits fail.

#### Scenario: A wrapper is hand-edited

- **WHEN** a committed wrapper diverges from the generated template
- **THEN** the drift test fails naming the file

### Requirement: The HTTP API page is the full-bleed explorer

The HTTP API reference SHALL be a standalone full-screen page served
outside the docs shell (a raw static page the docs build copies
verbatim, linked from the docs nav as a URL item): no docs header,
side navigation, page TOC, tabs bar or footer — the explorer's own
sidebar is the only navigation, everything self-hosted (no CDN, no
telemetry), and the operation sidebar lists short names only.

#### Scenario: Opening the API reference from the docs

- **WHEN** a reader clicks the docs nav's HTTP API entry
- **THEN** the standalone page opens with the explorer owning the
  viewport under the brand bar, and no docs chrome is present

### Requirement: OpenAPI summaries are short imperative names

Every operation's summary SHALL be a short imperative verb phrase (at
most 40 characters); the removed detail SHALL move verbatim into the
operation's description so nothing is lost, and the drift tests keep
the committed artifact in sync.

#### Scenario: A long legacy summary

- **WHEN** an operation's summary exceeds 40 characters
- **THEN** the generator fails or the spec is regenerated with the
  short name and the sentence preserved in the description

### Requirement: The quick-start's first command works

The system SHALL provision or document the provisioning of the testo
alias such that the quick-start's first command succeeds on a fresh
install.

#### Scenario: A fresh checkout follows the quick-start

- **WHEN** a new user follows quick-start.md from a clean install
- **THEN** the first hands-on command runs without undefined-command
  errors

### Requirement: The query language reference exists

The documentation SHALL carry a complete RSQL reference covering the
operators, the field kinds, and the literal laws.

#### Scenario: Following a link to the reference

- **WHEN** any page links to the query-language reference
- **THEN** the reference renders with the operator table and the
  per-kind semantics, not a stub

### Requirement: The API explorer is branded Testorama

The standalone explorer SHALL carry the Testorama identity through
Scalar's supported hooks: the `--scalar-*` custom properties re-bound
to the DESIGN.md semantic palette in both modes (light teal identity,
dark spring identity; method hues keep Scalar's dialect), the docs
site's font faces (IBM Plex Sans + JetBrains Mono), the mono logo mark
in a slim brand bar sized through `--scalar-custom-header-height`, and
a three-way theme toggle (system → light → dark) that persists the
visitor's choice, follows the OS in system mode, and never lets the
explorer's internal color store override an explicit choice.

#### Scenario: Brand check on the standalone page

- **WHEN** the explorer renders in either mode
- **THEN** surfaces, text, borders, links and buttons read from the
  Testorama palette (no default Scalar white/black or brand blue), the
  type is the docs pairing, and the logo mark sits in the brand bar

#### Scenario: An explicit theme choice survives an OS flip

- **WHEN** the visitor picks light or dark and the OS scheme changes
- **THEN** the page keeps the visitor's choice

### Requirement: The docs build on Docusaurus

The documentation SHALL build on Docusaurus with the trying-pan OpenAPI
plugin, carrying the brand theming, with the internal API reference as
the default and the external full-screen Scalar viewer linked.

#### Scenario: The API reference default

- **WHEN** a reader opens the API section of the docs
- **THEN** the internal plugin-rendered reference shows, with a
  prominent link opening the external full-screen Scalar explorer

### Requirement: Native docs versioning

The documentation SHALL support native versioning, with the API version
registry as the source of truth feeding the OpenAPI plugin's version
set.

#### Scenario: A dated API version

- **WHEN** the registry carries a dated version (2026-11-09)
- **THEN** the docs offer that version's pages and spec artifact

### Requirement: The handbook reads as a guide
The handbook SHALL lead each page with what it is for, keep the
everyday path simple, and move guarantees and edge cases under
Advanced headings, completing the host-it journey (auth to CI key)
with every shipped page carrying real content.

#### Scenario: The team-setup journey

- **WHEN** a reader finishes Install and wants CI uploading to their
  server
- **THEN** one page carries the whole chain: auth on, the admin
  token, the first user, a CI key with upload scope, a checked
  upload, the CI secret

### Requirement: The landing carries the product
The docs site root SHALL present the product landing (the main
Testorama page, designed under the impeccable skill), with the
documentation as a part of it; screenshot pairs SHALL open full-size
on click; handbook versions SHALL be semver while the API docs keep
their dated views.

#### Scenario: The capture opens large

- **WHEN** a reader clicks a screenshot pair
- **THEN** the full-size capture opens in a lightbox with keyboard and
  focus handling

#### Scenario: The handbook version is semver

- **WHEN** a handbook version is cut
- **THEN** its name is a semver, and dated names appear only in the
  API reference's version set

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

### Requirement: Generated screenshot pairs on guide pages
Every user-facing guide page SHALL embed screenshot pairs (light +
dark) of the described surface, generated from the live demo and
following the docs site's color-scheme toggle through the native
`#only-light`/`#only-dark` mechanism.

#### Scenario: Reader switches the docs theme
- **WHEN** a reader toggles the docs site between light and dark
- **THEN** every embedded screenshot swaps to the matching theme's capture

#### Scenario: Fresh clone without captures
- **WHEN** the docs build runs on a machine that never captured
- **THEN** the build passes strict and every pair shows the committed placeholder

### Requirement: The captures are generated, never committed
Screenshot PNGs SHALL live under gitignored `docs/assets/screenshots/`
with stable names, regenerated by `just docs screenshots` (demo server
+ seed + both-theme capture + fragment rewrite), idempotent across
runs; pages SHALL reference the shots only through the generated
fragments in `docs/_docs-shots/`.

#### Scenario: Regenerating after a UI change
- **WHEN** a maintainer runs `just docs screenshots` after the web UI changed
- **THEN** all pairs refresh in place, the freshness note states the
  new capture time, and no page source changes

### Requirement: Honest placeholders and freshness
A surface the demo data cannot populate SHALL show the placeholder
pair (recorded as skipped in the manifest), and the freshness note
SHALL state when captures are older than the latest web changes.

#### Scenario: Stale captures
- **WHEN** `web/src` has commits newer than the last capture
- **THEN** the freshness note on the guides index says the captures are stale and how to regenerate

### Requirement: Runnable example suite
The repo SHALL contain `examples/demo/tests/python` (uv + pytest +
allure-pytest) producing all result statuses
(passed/failed/broken/skipped/flaky-with-retries), parameterized tests,
and text, JSON, CSV, and PNG attachments, plus `just demo-*` targets
that start the server, run the suite with live upload, finish the test
run, and verify it is queryable — one command (`just demo all`) from
clean clone to finished testrun. (Owner ruling, 2026-11-09, verbatim:
'This should all be in the demo app / Examples/demo/tests/python' —
the suite lives in the demo app tree at examples/demo/tests/python,
moved from examples/python/; the sibling suites and the demo app's
reference config follow under examples/demo/ — see the examples
capability delta in this change.)

#### Scenario: One-command demo
- **WHEN** a user runs `just demo all` on a fresh clone with uv installed
- **THEN** a local server starts, the suite runs with live upload via the agent, the test run
  finishes, and the printed counters match the pytest summary (pass+fail+skip counts)

#### Scenario: Full palette visible
- **WHEN** the demo test run is opened in the report viewer
- **THEN** passed, failed, broken, skipped, and flaky-with-retry results are present, with
  attachments renderable on at least one result of each of text, JSON, CSV, and PNG

### Requirement: A generated reference shows its placeholders as text

The generator of the config reference SHALL backslash-escape the
characters `<`, `{` and `}` wherever they occur outside a code span in
a description, a type or its own prose, so that the published page
shows a placeholder such as `<key>` or `{KEY}` as the text it is and
the page compiles as MDX.

#### Scenario: A schema description names a placeholder
- **WHEN** a key's description in the committed config schema says
  `<key>` or `{KEY}`
- **THEN** the generated reference shows that placeholder as text, and
  the page compiles as MDX under the docs site's compiler

#### Scenario: A code span keeps its content
- **WHEN** a description carries a code span with a marker inside it
- **THEN** the code span is emitted unchanged

#### Scenario: The marker is left bare
- **WHEN** a scratch edit removes the escaping
- **THEN** the compile oracle fails naming the line, and the gate that
  runs it goes red

### Requirement: A generated reference page compiles as MDX

Every generated reference page SHALL carry, beside its generator, an
oracle that runs in Tier 1 and proves that the page compiles as MDX
under the docs site's own compiler with the loader's plugins: a
dependency-free scan for a bare `<` outside a code span, a fence or a
comment always, and the real compile when the toolchain is installed.
The oracle SHALL be shown red on a bare angle bracket before it is
trusted, and SHALL NOT pass as a compile proof when it could not
compile.

#### Scenario: A type shape is written bare
- **WHEN** a generated page carries `plugin:<slug>` outside a code span
- **THEN** the oracle fails naming the line with the parser's words

#### Scenario: The toolchain is absent
- **WHEN** the docs site's MDX compiler is not installed on the machine
  running Tier 1
- **THEN** the compile leg skips with a message naming the missing
  package, the scan leg still runs, and the strict docs build in
  Tier 2 remains the compile proof

#### Scenario: The oracle is proven
- **WHEN** a bare `<slug>` is planted in a scratch copy of the page
- **THEN** both legs fail naming it, and the red run is recorded in the
  change

### Requirement: Container image tags and user-facing quickstart examples match the release workflows and binary

User-facing container commands and compose examples SHALL reference an
image tag published by `.github/workflows/release.yml` or
`.github/workflows/docker.yml` across `README.md`, `docs-site/docs/`,
and embedded `examples/` files (never `:latest` or untagged Testorama
images while only prereleases exist, and never bare `X.Y.Z` without the
`v` prefix), SHALL state the tag policy beside the first pull command
(prereleases publish their exact tag only; `:edge` updates from `main`
after a `BUILD:docker`-labeled merge or manual `add_edge` workflow run;
`:latest` and `X.Y` publish from the first stable `vX.Y.Z` release), and
SHALL include the `serve` subcommand on every `testorama` container
invocation whose entrypoint is the bare binary (`Dockerfile`).
User-facing CLI flags, compose build contexts, config defaults, and
relative or site links in `README.md` and `docs-site/docs/` SHALL match
the live binary, config loader, and repository layout.

#### Scenario: Reader copies the README or quick-start Docker command on alpha day

- **WHEN** a reader runs the `docker volume create`, `chown`, and
  `docker run` commands from `README.md`, `docs-site/docs/quick-start.md`,
  or `docs-site/docs/self-hosting/install.md` against the prerelease image
- **THEN** the command references an explicit prerelease tag
  (`ghcr.io/burgdev/testorama:v0.1.0-alpha.1`) with `serve` appended,
  starts the server with `/healthz`, `/readyz`, `/api/v1/health`, and the
  embedded web UI answering HTTP 200, and states the tag policy beside the
  first pull command

#### Scenario: No user-facing pull command or embedded compose example names `:latest`

- **WHEN** `docs-site/`, `README.md`, and embedded `examples/` files are
  scanned for Testorama image references
- **THEN** zero pull commands or compose `image:` fields reference
  `:latest` or an untagged `ghcr.io/burgdev/testorama*` image, and
  illustrative release upgrade tags carry the `v` prefix matching
  `.github/workflows/release.yml`

