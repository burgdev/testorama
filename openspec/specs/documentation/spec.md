# documentation Specification

## Purpose
TBD - created by archiving change add-documentation-site. Update Purpose after archive.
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
