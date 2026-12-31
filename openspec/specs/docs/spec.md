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

THE MINT EXAMPLES MIRROR THE WIRE: a guide that shows a key or a
personal token being minted shows the 201 answer as the server sends it
— the record under `data` with its plaintext token beside it as
`data.token`, the same value again at the top level while that field
stays — and names `data.token` as the field to read.
THE DEPRECATION'S DATE IS STATED FOR THE CUT AND FOR THE READER: the
credential paragraph of `docs-site/docs/developers/api.md` and the
release section of `DEVELOPMENT.md` SHALL each carry, in one sentence,
both halves — the top-level `token` is removed at the first release cut
on or after 2027-02-15, and that cut's notes restate the removal. The
announcement lives in the alpha.3 prerelease's notes alone, which the
fold into the stable section drops (entries survive, notes do not) while
the changelog is re-rendered whole at every cut; the removing change's
entry is the sentence that stays.

#### Scenario: New user quickstart
- **WHEN** a reader follows the quickstart verbatim
- **THEN** they get a running server, an uploaded result set, and a viewed test run

#### Scenario: The mint example mirrors the answer
- **WHEN** the mint answer's shape changes
- **THEN** the guide's mint example and its sentence change with it in
  the same change (the key-mint guide shows `data.token` and the
  deprecated top-level `token`; the API page's credential section says
  which to read); an example still on the old shape alone is a drift
  the review reads by grep

#### Scenario: The removal's date is findable from the cut and from the reader's page
- **WHEN** a maintainer reads `DEVELOPMENT.md`'s release section, or a
  developer reads the API page's credential paragraph, looking for when
  the top-level `token` goes
- **THEN** each page's one sentence names the date (the first release cut
  on or after 2027-02-15) and that that cut's notes restate the removal;
  a page naming the date without the restatement, the restatement without
  the date, or the date in two sentences, fails the grep over the page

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

THE DOCUMENT NEVER SCROLLS SIDEWAYS. Every page of the docs site — the landing, every handbook page, the API reference and the page a
missing route answers — SHALL fit a phone's screen: at every viewport from 320 pixels up, the document's width SHALL be the screen's
(`document.documentElement.scrollWidth` and `window.innerWidth` both equal to the viewport's width), and nothing a reader must reach
SHALL be clipped at either edge (the landing's hero, its buttons and every heading stay whole). A code block, a table or a figure wider
than its column SHALL scroll INSIDE its box (the box scrolls sideways within its column's width; a grid or flex child holding one gives
up its content minimum), never the page; a comment with no break SHALL wrap where it sits rather than run past the right edge; an
inline token in prose wraps where no line has room for it, and one inside a table cell stays in the scrolling table until the owner
rules whether it should break there. The built site SHALL prove it before it deploys: a check loads the built pages at the phone widths
412, 390, 360 and 320 (every page outside the API reference; the API reference per version — its entry, its tag pages and one
operation page per tag; every page by hand) in a phone's emulation, fails naming the page, the width and the element at the end of the
overflow chain when a document is wider than the screen, runs after the docs build in the docs workflow and by hand, and nothing it
names deploys.

EVERY COPY BUTTON'S HIT AREA STANDS AT 44 BY 44 PIXELS ON A COARSE POINTER. Every Copy button of the docs site — the quick-start band's
three on the landing, and every code block's on a handbook page and on an API operation page, of both theme families (the Docusaurus
code block's and the OpenAPI plugin's code blocks) — SHALL take a tap over a hit area at least 44 pixels wide and 44 pixels tall wherever
the pointer is coarse (`@media (pointer: coarse)`), at every viewport width; the button's visible box SHALL NOT grow (the hit area is an
invisible band around the box, reaching into the gaps the layout already has, so no page reflows); the floor SHALL stand on the pointer's
media, never on a width line, and a fine pointer SHALL get nothing (its floor is 24 pixels and the buttons already meet it). The band's
Copy button, a text control, keeps its own width; a code block's icon-only buttons stand 44 wide as well as 44 tall, and two neighbouring
ones SHALL NOT have overlapping hit areas (their centres at least 44 pixels apart under any root font size from 12 pixels up: the check
proves it at 14 pixels, a phone's text scaling at about 85 per cent). The built site SHALL prove it before it deploys: a check loads the
built landing, one handbook page with code blocks and one API operation page at 390 and 1440 pixels under a coarse pointer, measures every
rendered Copy button's hit area — and every icon-only button beside one's — from its centre outward (`document.elementFromPoint` swept
until the point no longer lands on the button) and taps each edge of a centred 44-pixel square on it, measures the code-block pages once
more at 390 pixels under a coarse pointer with the root font size at 14 pixels, fails naming the page, the width, the button and the
measured hit area when a sweep stops short of 22 pixels or a tap targets another element, proves under a fine pointer at the same widths
that the boxes are unchanged and no band exists, runs after the docs build in the docs workflow and by hand, and nothing it names
deploys.

#### Scenario: The capture opens large

- **WHEN** a reader clicks a screenshot pair
- **THEN** the full-size capture opens in a lightbox with keyboard and
  focus handling

#### Scenario: The handbook version is semver

- **WHEN** a handbook version is cut
- **THEN** its name is a semver, and dated names appear only in the
  API reference's version set

#### Scenario: A phone reads the landing without panning
- **WHEN** the built landing is loaded at a 390-pixel viewport, or at 412, 360 or 320
- **THEN** the document's width is the screen's (`scrollWidth` and `window.innerWidth` both 390 at the 390-pixel viewport), the hero's
  title and the buttons are whole at the left edge, and the quick-start band's comment line wraps inside its box while its commands
  scroll inside theirs

#### Scenario: A wide box scrolls inside itself
- **WHEN** a code block, a table or a figure on a handbook page is wider than its column at a phone width
- **THEN** the box scrolls sideways inside the column and the document does not: its width is the viewport's at every phone width

#### Scenario: A page that pans never deploys
- **WHEN** the built site carries a page whose document is wider than the screen at 412, 390, 360 or 320
- **THEN** the docs workflow fails after the build and before its upload, naming the page, the width and the element at the end of the
  overflow chain, and nothing deploys; the same check runs by hand over the built tree

#### Scenario: A phone taps the edge of a Copy button
- **WHEN** the built landing and a handbook page with code blocks are loaded at a 390-pixel viewport under a coarse pointer
- **THEN** each Copy button keeps its box (the band's 53 by 32, a code block's 32.8 by 32.8 or 34 tall beside its sibling) and its hit
  area measures at least 44 by 44 from its centre outward; a tap on any edge of a centred 44-pixel square on it targets that button; the
  document's height is the same with and without the floor

#### Scenario: The floor follows the pointer, not the width
- **WHEN** the same pages are loaded at 1440 pixels under a coarse pointer, and at 390 and 1440 pixels under a fine pointer
- **THEN** the touch plane reads the same 44-by-44 hit areas as the phone, and the fine pointer reads the buttons' boxes alone with no
  band: a floor written on a width line fails the check on one of the two

#### Scenario: A reader's smaller text keeps the pair apart
- **WHEN** the handbook page and the API operation page are loaded at 390 pixels under a coarse pointer with the root font size at 14 pixels
- **THEN** the earlier button of every pair still measures at least 44 by 44 from its centre outward and no two hit areas overlap

#### Scenario: A Copy button under the floor never deploys
- **WHEN** the built site carries a Copy button, or an icon-only button beside one, whose hit area stops short of 44 pixels on either axis
  under a coarse pointer, or a band under a fine pointer
- **THEN** the docs workflow fails after the build and before its upload, naming the page, the width, the button and the measured hit
  area, and nothing deploys; the same check runs by hand over the built tree

#### Scenario: The check's context gate asserts the root in every leg
- **WHEN** a leg of the docs hit-area check asks for a root font size —
  the default root as much as the small-root pass — and the context's
  computed root font size is not the root the leg asked for
- **THEN** the check faults before any button is judged (a harness fault
  naming the leg, every load judged, exit 2), the default-root legs
  compared against the browser default the manifest asks for, the
  small-root legs against the setting's own value as before; the
  comparison dropped back to the small-root legs alone reds the pin: a
  default-root leg on an engine whose default root is not the browser's
  passes unchecked today — the measures true, the label wrong
  (`fix-test-mechanics-batch-10`, `scripts/docs-hit-check.mjs`)

#### Scenario: The check's settle is the hydration signal, not a timing
- **WHEN** the docs hit-area check reads a page whose Copy buttons mount
  after hydration, group by group and possibly in more than one commit
- **THEN** the page's button list is read only once the built runtime's
  hydration signal has fired (`data-has-hydrated` on the html element),
  the list's completeness a fact rather than a timing, and a page that
  never signals is a harness fault (exit 2), never a partially-judged
  list; a stability loop over two reads may stay as the belt and is
  never the gate; the signal's wait removed reds against a page whose
  buttons mount in two commits — a list read between the commits misses
  the second commit's buttons, a list read too early shifting every
  index after it — while a per-page minimum count is refused as the
  cure (a minimum is either a ratchet on content or sits under the
  true count and is vacuous again)
  (`fix-test-mechanics-batch-10`, `scripts/docs-hit-check.mjs`)

#### Scenario: The check's settle pin requires the awaited signal
- **WHEN** the hit-area check's startup read of its own settle holds
  the hydration signal's wait before the first button read, and the
  wait is written without its `await` (a floating promise: the read
  passes and the gate is silently absent) or a comment inside the
  settle carries the call's text while the call itself is un-awaited
- **THEN** the read refuses (exit 2, naming the fault, before any
  server or load): the needle is the awaited statement at a line's
  start — `await`, then the call — so the call's text alone, a decoy
  comment, a wait moved after the read, or a reformat that splits the
  statement never pass silently (a rewrite updates the needle in the
  same change); the plainer pins are refused with their reasons: the
  check importable behind a main guard (a wrong guard would turn the
  deploy gate into a silent no-op), and the standing two-commit rig
  leg is its own change (`fix-test-mechanics-batch-11`,
  `scripts/docs-hit-check.mjs`)

#### Scenario: A page that never signals faults once per load
- **WHEN** the check loads a page that never sets the hydration signal
- **THEN** exactly one harness fault is logged per load (the settle's
  own line, naming the leg, the selector and the bound): the settle
  returns a sentinel and the judges return on it before the
  vacuous-pass fault, which stays for a page that signalled and holds
  no rendered button — a list that WAS read; the sentinel collapsed
  back to an empty list reds the pin (two faults per load again)
  (`fix-test-mechanics-batch-11`, `scripts/docs-hit-check.mjs`)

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
dark) of the described surface, generated from the demo the recipe
builds from the tree under review and following the docs site's
color-scheme toggle through the `<Shot/>` component's theme-paired
images.

#### Scenario: Reader switches the docs theme
- **WHEN** a reader toggles the docs site between light and dark
- **THEN** every embedded screenshot swaps to the matching theme's capture

#### Scenario: Fresh clone without captures
- **WHEN** the docs build runs on a machine that never captured
- **THEN** the build passes strict and every pair shows the committed placeholder

### Requirement: Honest placeholders and freshness
A surface the demo data cannot populate SHALL show the placeholder
pair (recorded as skipped in the manifest), and the freshness note
SHALL state when captures are older than the latest web changes.

THE MANIFEST IS PER KIND. It SHALL record, for every kind, its state —
`captured` (both themes written by this run), `failed` (this run's
attempt failed: the previous pair, if any, stays with ITS date),
`skipped` (the entity was absent), `old` (not attempted by this run:
carried from the previous manifest with its own date) or
`placeholder` (no pair exists) — and the web source's content address
(`webHash`: the tree listing of `web/src`, `web/public`,
`web/index.html`, `web/package.json`, `web/pnpm-lock.yaml`,
`web/pnpm-workspace.yaml` and `web/vite.config.ts` at the capture's
commit — the vendored Allure report moves through the lockfile, which
the key and the trigger name), which needs no history and reads the
same on a shallow checkout. `--ensure` (every docs build) SHALL read
the per-kind states and write the note's data: the count of kinds
captured at the manifest's date, the older kinds with their own
dates, the kinds without a pair, and the web verdict — fresh when
`webHash` equals the build's own listing, stale when it differs,
unknown when git is absent. THE NOTE IS HONEST PER KIND: it SHALL say
"N of T kinds captured <date> (<sha7>)", then the web verdict, then
"; K older — named, with their dates" and "; M without a capture —
named" — T the table's size — and SHALL never say fresh while one kind
is old or without a pair, and never say stale while the web source
equals the capture's; the comparison by commit DATE is retired (a
shallow checkout reports its boundary commit as the last change under
any path, so a fresh capture read stale on every deploy).

#### Scenario: A kind failed this capture
- **WHEN** the capture writes its manifest with a kind whose selector
  timed out
- **THEN** the kind is `failed` with the previous pair's own date (or
  no pair), the note counts it among the older kinds by name, and the
  capture exits non-zero — the gate is red, never a fresh banner over
  an old pair

#### Scenario: A kind never captured
- **WHEN** a kind has no pair on disk
- **THEN** it is `placeholder`, its page shows the committed
  placeholder pair, and the note names it among the kinds without a
  capture; the state is never reported as fresh

#### Scenario: The web moved since the capture
- **WHEN** the docs build runs on a commit whose web source listing
  differs from the manifest's `webHash` — a change under any of the
  keyed paths, on `main` or on a lane's branch
- **THEN** the note says the captures are older than the web source of
  this build and how they refresh, on a full or a shallow checkout
  alike

#### Scenario: The web is unchanged
- **WHEN** the docs build runs on a commit whose web source listing
  equals the manifest's `webHash` and every kind is `captured` — a
  ledger commit after the capture, or newer commits that touched none
  of the keyed paths
- **THEN** the note says the pairs match the web source of this build,
  on a full or a shallow checkout alike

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

THE CLIENT'S INSTALL PATHS ARE PINNED BY TAG, NEVER `latest`
(`add-prerelease-client-assets`): the CI page carries, per system, its
`scripts/testo.sh` recipe (the docs micro's, fetched by tag) and a
download recipe for the client, both reading one tag variable per system
under the name the micro gave it — `TESTORAMA_TAG` in GitLab and
Jenkins, `TESTORAMA_TAG` in the GitHub Actions workflow's `env` — at one
value across the page (today `v0.1.0-alpha.5`; `v0.1.0-alpha.3` was
the first tag that carries both the archives and the script); GitHub
Actions passes it to
`gh release download`, GitLab and Jenkins build
`releases/download/<tag>/testo-client_<version>_<Os>_<arch>.tar.gz` from
it (`<version>` the tag without its `v`; `<Os>` `Linux`, `Darwin` or
`Windows` as the release workflow names them); no recipe resolves
`releases/latest` or calls `gh release download` without a tag (both
answer the latest stable release, which does not exist while only
prereleases do), and the page's one sentence naming `releases/latest` —
a prerelease is never it, so the recipe pins a tag (the micro's wording)
— stays; the client-image recipe names
`ghcr.io/burgdev/testorama-client:<tag>` with `entrypoint: [""]` (the
runner passes the job's script to a shell; the image's entrypoint is the
client); the CLI page's download section names the five `testo-client`
archives, `checksums.txt` and the image; and the quick-start's and the
install guide's release-binary notes say that a prerelease's archives
sit on its GitHub prerelease, never on `latest`.
Every quick start (`README.md` and `docs-site/docs/quick-start.md`)
SHALL publish the server on container port 8080, the port the handbook
uses throughout (`TESTORAMA_ADDR=0.0.0.0:8080`); `8670` SHALL appear in
`README.md` and `docs-site/docs/` only as the developer demo recipe's
port (`just demo`, `DEMO_PORT` — the justfile's `demo_port`), with the
sentence that says so. A recipe that fetches the uploader from the
repository — `scripts/testo.sh`, or the composite action that runs it —
SHALL fetch it by a pinned tag (raw by tag,
`raw.githubusercontent.com/burgdev/testorama/<tag>/scripts/testo.sh`, or
the action at `@<tag>`), never through `releases/latest`: a prerelease
is never `releases/latest` (that redirect resolves to the latest full
release only), so the recipe pins a tag.
The upgrade page SHALL show as commands only tags that exist, or are
imminent — the release the pages ship with, cut after the pages are
committed — and SHALL
state the version law (`DEVELOPMENT.md`, Bump rules: on the `0.x` line a
breaking release bumps the minor, everything else is a patch or a minor
for features) rather than a `v1.x` tag.
ONE TAG VALUE FOR THE SERVER IMAGES AND THE CLIENT RECIPES
(`fix-micro-2026-12-19-release-pins`): every server image reference under
`README.md`, `docs-site/docs/` and `examples/` SHALL name the release the
pages ship with (today `v0.1.0-alpha.5`), the value the client recipes
pin (`examples/ci/`, the CI and CLI pages), and the pages SHALL be
committed ahead of that release's cut, as the recipes already are; the
upgrade page's illustration SHALL move from the previous release's tag to
it — its illustrated "from" is the one line that may name the previous
tag — and no other page, command or `image:` SHALL name an older tag.

#### Scenario: Reader copies the README or quick-start Docker command on alpha day

- **WHEN** a reader runs the `docker volume create`, `chown`, and
  `docker run` commands from `README.md`, `docs-site/docs/quick-start.md`,
  or `docs-site/docs/self-hosting/install.md` against the prerelease image
- **THEN** the command references an explicit prerelease tag
  (`ghcr.io/burgdev/testorama:v0.1.0-alpha.5`) with `serve` appended,
  starts the server with `/healthz`, `/readyz`, `/api/v1/health`, and the
  embedded web UI answering HTTP 200, and states the tag policy beside the
  first pull command

#### Scenario: A reader sends results from GitLab with the client image
- **WHEN** a reader copies the image recipe from the CI page
- **THEN** its `image:` names `ghcr.io/burgdev/testorama-client:<tag>`
  with `entrypoint: [""]`, its script runs `testo-client upload` (or
  `testo.sh upload`) on results an earlier job published, the snippet is
  the example file's section through the snippet seam, and nothing in it
  resolves `latest`

#### Scenario: The recipes pin the tag
- **WHEN** `examples/` and `README.md` are scanned for `releases/latest`,
  `docs-site/docs/` for every line naming it, every recipe for `gh release
  download` without a tag, and the CI page for a second tag value
- **THEN** the first two scans find no recipe and exactly one docs line,
  the micro's why-sentence ("a prerelease is never `releases/latest` …
  so the recipe pins a tag", reading "latest full release"); no recipe
  calls `gh release download` without a tag; every recipe that downloads
  names its tag variable and the archive by the release workflow's names
  (`testo-client_0.1.0-alpha.5_Linux_x86_64.tar.gz` at the pinned tag),
  and the page's tag variables carry one value; a recipe back on the
  `latest` redirect, or a second value, fails the scan

#### Scenario: No user-facing pull command or embedded compose example names `:latest`

- **WHEN** `docs-site/`, `README.md`, and embedded `examples/` files are
  scanned for Testorama image references
- **THEN** zero pull commands or compose `image:` fields reference
  `:latest` or an untagged `ghcr.io/burgdev/testorama*` image, and
  illustrative release upgrade tags carry the `v` prefix matching
  `.github/workflows/release.yml`

#### Scenario: The README and the handbook agree on the port and the fetch

- **WHEN** a reader compares `README.md`'s Docker quick start with
  `docs-site/docs/quick-start.md`, and reads the recipes
  `docs-site/docs/send-results/ci.md` embeds from `examples/ci/`
- **THEN** both quick starts publish `127.0.0.1:8080:8080` with
  `TESTORAMA_ADDR=0.0.0.0:8080` and pin the same prerelease tag, the
  only `8670` in `README.md` is the sentence naming the developer demo
  recipe's port, and every embedded recipe that fetches from the
  repository names a pinned tag and no `releases/latest` URL

#### Scenario: The server images and the client recipes name one release

- **WHEN** `README.md`, `docs-site/docs/` and `examples/` are scanned for
  Testorama image references and for every `v0.1.0-alpha.N` the pages and
  the client recipes name
- **THEN** every server image reference names `v0.1.0-alpha.5` — the
  README's, the quick-start's, the install's, the serverless's, the
  Kubernetes Deployment's, the volume-watch compose example's and the
  upgrade page's — the client recipes name the same value, and the only
  older tags left are the upgrade illustration's "from" (`v0.1.0-alpha.4`)
  and the UI image's port note (`v0.1.0-alpha.1` or earlier, history); the
  upgrade page's migrate Job names the release in its name and its image
  alike; an image line back on `v0.1.0-alpha.4`, the "to" back, the Job's
  name back, the "from" left behind, the port note moved, or a recipe on
  another value fails the scan

### Requirement: The Kubernetes page matches the images and states the replica truth
The handbook SHALL carry a Kubernetes page
(`docs-site/docs/self-hosting/kubernetes.md`) in the handbook's
Self-hosting sidebar and in the documentation index, written from the
shipped artifacts and never from one deployment: no hostname, project
name or secret layout of a real deployment appears on it. Its
Deployment SHALL match the images and the binary: the server image as
uid 65532 with a read-only root filesystem and writable mounts for the
OS temp directory (with S3 storage every object put is spooled through
it first — `(*S3).Put` calls `spoolHash`, `internal/storage/s3.go`) and
for the tus staging directory (`TESTORAMA_TUS_STAGING_DIR`);
`TESTORAMA_ADDR=0.0.0.0:8080`, since the binary's default is a
loopback address with a kernel-picked port (`Config.Addr`,
`internal/config`); the `Recreate` strategy while `serve` migrates at
boot; `httpGet` probes on `/healthz` (liveness) and `/readyz`
(readiness) on port 8080; a Postgres database created in the `C`
collation (the `CREATE DATABASE … TEMPLATE template0` statement of the
database page, the `postgres` image's `POSTGRES_INITDB_ARGS`, or
CloudNativePG's `bootstrap.initdb` `localeCollate` and `localeCType`);
an S3 store addressed with `pathstyle=1`; single sign-on as a public
PKCE client with the redirect URI `/api/v1/auth/oidc/callback` and no
client secret (at Zitadel: the application type User Agent, the
authentication method None); and the web UI as the single binary's own
on 8080 or as the `testorama-ui` image (uid 101, port 8080, `/tmp` and
`/etc/nginx/conf.d` writable at start) behind the server.

THE PAGE SHALL ALSO CARRY A `With Helm` SECTION (the anchor
`#with-helm`, after "The Deployment"), the documentation of the
repository's Helm chart (`deploy/helm/testorama/`; the `ci-release`
letters on the chart): what the chart is and is not — one chart
installed from a checkout of the repository at the release tag, no
chart repository, Postgres, the S3 store and the identity provider
the operator's; the install and the upgrade (the migrate Job's hook
runs at the new image BEFORE the rollout and the pods boot with
`--no-migrate`, the old pods serving the new schema for the seconds
between; a failed migration stops the release before the pods move, the database keeping the migrations already applied (re-run after the fix); `helm rollback`
cannot undo a schema); the values that matter in one block; the
Secrets table (the four default names and their keys, and the two optional Secrets without a default); replicas,
the tus claim and the PodDisruptionBudget; the Ingress stub and the
trusted proxies; the chart version against
`appVersion` — written under the page's own law (no hostname of a
real deployment) with the page's one tag value.

The page SHALL state the replica truth as the code stands, each clause
cited by symbol:

- **Migrations take no cross-instance lock.** `serve` migrates before
  it binds (`migrateAtBoot`, `internal/commands/full`) and
  `(*db.DB).Migrate` builds goose's provider with no locker
  (`internal/db`): pods that boot together on a new schema race one
  migration, and a rolling update serves the old image on the new
  schema while the new pod migrates.
- **Background jobs run on exactly one replica at a time**: each pass
  claims a database lease under a heartbeat (`(*Registry).RunOnce`,
  `internal/ops`), whichever replica wins it. A remote import's live
  status is read in full only from the replica that runs it; any other
  replica answers from its database row (`handleRemoteImportStatus`
  falling back to `writeImportJobDurable`, `internal/server`).
- **An abandoned live test run is finished by a claim-shaped update**
  (`(*Manager).finishTimedOut`, `internal/live`): the replica that
  loses the claim changes nothing.
- **Live events reach every replica**: each tails the event outbox,
  and on Postgres `TESTORAMA_SSE_NOTIFY=auto` (the default) adds
  LISTEN/NOTIFY (`internal/live/bridge.go`).
- **Sessions and API keys are database rows** hashed with
  `TESTORAMA_KEY_PEPPER` (`internal/auth/sessions.go`): every replica
  runs the same pepper and, when set, the same admin token; per-IP
  rate limits count per replica (`IPRateLimiter`, `internal/auth`).
- **The tus staging directory is one replica's local disk**
  (`(*Server).tusStagingDir`, `internal/server/tus.go`; with S3
  storage the default is the OS temp directory, with a boot warning).
  A creation answers a relative URL, so behind a load balancer a
  resume may reach another replica: with per-replica staging that
  replica answers 404 and the client starts the upload again; with
  `TESTORAMA_TUS_STAGING_DIR` on a volume every replica mounts, any
  replica continues any upload (tusd's file locker takes advisory file
  locks beside the staged files). Batch uploads never touch it.
- **Single sign-on keeps its state in the database**: a sign-in
  round-trip's state — the PKCE verifier, the redirect URI, the next
  path, the issuer — is a row of `oidc_flow_states`, written when the
  flow starts — its verifier sealed with a key derived from
  `TESTORAMA_KEY_PEPPER`, the pepper every replica shares for sessions
  — and deleted at its callback (`(*OIDCStateStore).Put` and `.Take`,
  `internal/auth/oidc_state.go`), single-use by deletion; any
  replica finishes a sign-in another replica started, and single
  sign-on needs no session affinity.
- **The hosted MCP endpoint keeps its sessions in the database**: an
  MCP session — the SHA-256 digest of its session id, its created and
  last-seen times — is a row of `mcp_sessions`, written when a client
  initializes and deleted when it terminates or idles out (thirty
  minutes; `(*MCPSessionStore).Generate` and `.Validate`,
  `internal/mcp/session_store.go`); any replica serves a session
  another replica started, and the hosted MCP endpoint needs no
  session affinity (each replica still sweeps its own transport
  memory on the same TTL).

The page SHALL then state the count as what the code does today, with
its conditions and never as a promise: on Postgres and S3, two or more
replicas run against one database and one bucket — with migrations run
once — at two or more replicas through the migrate Job and
`--no-migrate` ([Upgrade](upgrade.md#controlled-migrations-fleets));
`Recreate` alone only keeps the old binary off the new schema, because
the new pods boot together and each migrates — with
`TESTORAMA_TUS_STAGING_DIR` on a volume every replica can mount at once
(ReadWriteMany — an `emptyDir` is one pod's, a ReadWriteOnce PVC one
node's) when an interrupted resumable upload must survive a replica
change (per-replica staging otherwise, accepting a restart from byte
zero); and with no session affinity — single sign-on's state and the
hosted MCP endpoint's sessions are database rows. On SQLite, one
replica (a code fact: one writer on a local file); on `fs://` storage,
one replica as a deployment fact — the database file and the blobs are
the pod's own (`fs://` on a shared volume is not a tested setup).
Postgres and S3 are the path to more.

#### Scenario: A reader applies the page's Deployment
- **WHEN** a reader applies the page's Deployment, environment and
  probes with the image tag it names
- **THEN** the pod runs as uid 65532 with a read-only root filesystem
  and writable temp and staging mounts, `/readyz` answers 200 on port
  8080, and every variable, port and path the page shows is one the
  binary reads

#### Scenario: A reader asks whether a second replica is supported
- **WHEN** a reader reads the page's replica section against the code
- **THEN** it names the per-replica facts (unlocked migrations, local
  tus staging, a remote import's live status) and the two session
  states that live in the database (the sign-in state, the MCP
  sessions),
  the secrets every replica shares, and what the code supports today
  per storage backend with its conditions, each clause citing the
  symbol it was read from

#### Scenario: A reader installs the chart from the page
- **WHEN** a reader clones the repository at the tag the page names and
  runs the page's `helm upgrade --install` with a values file shaped by
  the page's block and the page's Secrets created
- **THEN** the migrate Job runs at the tag's image before the Deployment
  rolls out, the pods boot with `--no-migrate`, `/readyz` answers on the
  Service's port named `http`, and the section names every value and
  Secret it used; the section removed, a Secret's name gone, a pasted
  hostname of the reported deployment, a Copy button under 44 px at 390,
  or a page that pans at a phone width fails the pin

### Requirement: The monitoring page documents the scrape and the alerts the metrics support
The monitoring page SHALL document the Prometheus scrape of `/metrics`
with the global scrape token: `TESTORAMA_METRICS_TOKEN` set on the
server and read by the scraper from a Secret — one Prometheus scrape
configuration and one ServiceMonitor whose endpoint carries an
`authorization` of type `Bearer` naming the Secret — and SHALL say
that the admin token also answers the scrape but never belongs in a
scrape configuration, and that a project-scoped key never does
(`(*Server).scrapeAuth`, `internal/server/routes_obs.go`). It SHALL
keep `/healthz` as liveness and `/readyz` as readiness. Its alerts — a
short list — SHALL each be written on a metric name the binary
registers (`NewMetrics`, `internal/obs/metrics.go`, and the scrape-time
collectors of `internal/obs/collector.go`) with the label values the
binary writes, and SHALL read a missing instance as
`absent(testorama_up)`, never `testorama_up == 0` (the gauge is set to
1 once and never to 0).

#### Scenario: An operator writes the scrape from the page
- **WHEN** an operator applies the page's scrape configuration or
  ServiceMonitor with the token of a Secret holding the server's
  `TESTORAMA_METRICS_TOKEN`
- **THEN** Prometheus scrapes `/metrics` with a 200, and the page has
  named the admin token as the credential that never goes into the
  configuration

#### Scenario: An alert names a registered metric
- **WHEN** the metric names of the page's alerts are compared with the
  names `NewMetrics` registers and the collectors add
- **THEN** every name is registered (a name planted in an alert that
  the binary does not register fails the comparison), and the
  liveness alert reads `absent(testorama_up)`

### Requirement: The handbook states which code it tracks and which address the banner prints
The documentation index SHALL state, in one line, that the handbook
tracks `main`, not a shipped image: the pages are built from the
development branch, on a push that changes a docs page or on a
maintainer's dispatch, a tagged release may lack what a
page describes, and the `:edge` image is the one that follows `main`.
The team-setup page's bind example SHALL keep its line
(`http://0.0.0.0:8080`) and gain one note: the banner prints the
address the listener reports, so a dual-stack host prints
`http://[::]:8080` for the same bind (`listenerURL`,
`internal/commands/full/serve.go`;
`TestServingBannerStatesTheRealBindAddress`).

#### Scenario: A reader on a release meets a page ahead of it
- **WHEN** a reader on a tagged release opens the documentation index
- **THEN** the index says the pages track `main`, so the reader knows
  to run `:edge` for what a page describes or to read the pages at
  the release's tag in the repository

#### Scenario: A reader's banner differs from the page's line
- **WHEN** a reader starts `./testorama serve --addr 0.0.0.0:8080` on
  a dual-stack host and compares the banner with the team-setup
  example
- **THEN** the page's note explains `http://[::]:8080` as the same
  bind, and the example line itself is unchanged

### Requirement: The serverless page states where each session state lives
The serverless page's "Multi-instance correctness" section SHALL state where the two per-client session states live, each clause cited by symbol:
single sign-on's state is a database row (`(*OIDCStateStore).Put` and
`.Take`, `internal/auth/oidc_state.go`) that any instance can redeem,
and the hosted MCP endpoint's sessions are database rows
(`mcp_sessions`, `(*MCPSessionStore).Generate` and `.Validate`,
`internal/mcp/session_store.go`) that any instance serves, so neither
needs session affinity.

#### Scenario: A reader asks whether a second instance finishes a sign-in or serves an MCP session
- **WHEN** a reader reads the serverless page's multi-instance section against the code
- **THEN** it names the database-backed sign-in state and the database-backed MCP sessions (no session affinity needed for either), each clause citing the symbol it was read from

### Requirement: The captures are generated from the tree and committed as a refresh
Screenshot PNGs SHALL live under `docs-site/static/screenshots/` (the
committed pairs the deployed site shows) with stable names, regenerated
by `just docs screenshots` — the web and the binary built from the tree
under review, a scratch demo of the recipe's own (a fresh state
directory and a free port; the owner's `.demo/` is never read), the
complete seed, the both-theme capture, the manifest and the registry
rewrite — idempotent across runs; pages SHALL reference the shots only
through the `<Shot/>` component and its generated registry
(`docs-site/src/generated/shots.json`).

THE CAPTURE RUNS WITH THE DOCS. A second workflow, `docs-screenshots`,
SHALL run the capture on a push to `main` that changes a file under
`docs-site/`, the refresh's own `docs-site/static/screenshots/` excepted
(a landed refresh would otherwise start the next capture), and on a
manual dispatch; a change to the web alone SHALL start none. It SHALL publish
its result as ONE pull request `docs/screenshots-refresh` (labelled
`type:docs` and `INTERNAL`) that the master lands on the heartbeat —
never as a commit on `main`: a generated artifact lands through the
pipeline law's shape like every other change, and the pull request is
the evidence (the per-kind table, the manifest, the run). THE STANDING PULL REQUEST IS FOUND OPEN
ONLY: the step that opens or updates it SHALL look for an OPEN pull
request for the branch, never a merged or closed one (a merged
refresh is found by its branch too, and editing it leaves the next
capture's commit on no open pull request); with one open it edits
it, with none it creates it. When the repository forbids Actions to
create pull requests, the create is refused with that setting's
message: the step SHALL then print one line naming the fact (`docs-shots:
refresh pushed; the pull request is the master's to open (the setting
forbids Actions to create it)`) and succeed, so the job's verdict
follows the capture's outcome (success on the pushed head) and the
master's heartbeat opens the pull request; any OTHER create failure
still fails the step. The verdict's and the red annotation's lookups
of the pull request read open ones only, too. THE SCRATCH
DEMO'S SEED SHALL BE COMPLETE: after it, every kind's entity exists —
a space with member projects, a dashboard with widgets, a report at
scale from the deterministic large suite (`examples/demo/tests/large`,
one seed), a known defect carrying occurrences — each step asserting
its own fact; a kind the seed cannot populate is a defect of the seed
or of the shot table, never a state of nature, and the capture reports
it as skipped and reds. THE SHOT TABLE IS DATA: the kinds, their
routes, the entity each needs and their ready selectors and clicks
live in ONE table (`scripts/docs-shots.table.json`) read by the
capture, by the registry and by the static pin, so the three never
disagree. THE SELECTORS ARE PINNED TWICE: a cheap static check in the
unit tier (a devtool pin, no browser) SHALL red when an id the table
names in a ready selector or a click is absent under `web/src` —
literally, or through a dynamic test id whose prefix matches and whose
key that file lists — naming the kind and the selector; and the
capture workflow SHALL red at run time on what the static check cannot
see. A KIND THE TABLE NO LONGER NAMES OWNS NO PAIR: the capture SHALL
remove every `<kind>-{light,dark}.png` outside the table before it
writes, and the lane removes the orphaned pair at a rename's landing.
THE SEED'S REFUSAL on a grown demo (the guard that protects real
data) SHALL name the two lawful ways in its message and in
`DEVELOPMENT.md`: the capture's own scratch demo (`just docs
screenshots`, a fresh state directory of its own), or `DEMO_FORCE=1`
once the operator has decided the data is disposable. THE FIRST
REFRESH IS THE LANE'S OWN LOCAL RUN: the implementation SHALL run the
recipe once end to end before the first CI run (its own scratch demo
and port; the owner's `.demo/` and the demo port untouched by
construction), and the 36 pairs and the manifest it captures SHALL be
in the tree at the landing; the first CI run then re-captures the same
web source (ids and relative times render in most pairs), and the
master merges or closes that pull request — the note reads fresh
either way.

#### Scenario: Regenerating after a UI change
- **WHEN** a maintainer runs `just docs screenshots` after the web UI changed
- **THEN** all pairs refresh in place, the freshness note states the
  new capture time, and no page source changes

#### Scenario: A web change or a landed refresh starts no capture
- **WHEN** a push to `main` changes only files outside `docs-site/`, or
  only files under `docs-site/static/screenshots/`
- **THEN** no capture runs, and a manual dispatch runs one

#### Scenario: A selector drifts under the web
- **WHEN** a change under `web/src` renames or removes a test id a
  kind's ready selector or click names
- **THEN** the static pin reds in the unit tier naming the kind and the
  selector, before the change can land; a drift the pin cannot see reds
  the next capture workflow run on
  `main`, which names the kind, the selector or
  the entity and updates no pair

#### Scenario: The scratch seed is incomplete
- **WHEN** the seed leaves a kind without its entity
- **THEN** the capture records the kind as skipped with the entity
  named, exits non-zero, and the pull request is not updated; the seed
  or the shot table is mended, never the gate

#### Scenario: The owner's demo is grown or running
- **WHEN** `just docs screenshots` runs while the owner's `.demo/`
  carries real data or a server holds the demo port
- **THEN** the recipe reads neither: its scratch demo starts on a free
  port under a fresh state directory, the guard's refusal cannot fire,
  and the owner's demo is untouched

#### Scenario: A kind leaves the table
- **WHEN** a kind is renamed or removed from the shot table
- **THEN** the capture deletes its orphaned pair before it writes, the
  lane deletes it at the landing, and no page embeds a kind the table
  no longer names

### Requirement: The configuration page documents projects.yaml

The self-hosting Configuration page SHALL carry a "Projects as
configuration" section: the file's example (two declarations, one
with a space and a repository, one without),
the law in prose — the declaration is whole and wins at each
application; a project absent from the file is untouched; removal is
not in the file; a refusal names the file, the line and the entry; a
space is created first and named by slug or id; a repository is the
`repo` pair the Links form takes, judged by the same law at the load,
and an entry without `repo` leaves the project's repository as it is
(the file sets a repository, it never removes one); the file is written
atomically (a temporary file renamed over it); several replicas
converge — the boot and reload behaviour with the status route's
`projects_error`, the mixed-version note (add the `repo` key once
every replica runs a version that reads it: an older replica refuses
the file and keeps its last-good snapshot), and no hostname, project
name or repository address of a real deployment. The page's "Restart to apply" rule SHALL name
`projects.yaml` among the hot-reloaded files, and the Projects and
settings guide SHALL point at the section in one sentence and, in its
repository section, name the file's `repo` key in one sentence. The
example block SHALL be a pin: a loader test extracts it from the page and
loads it.

#### Scenario: A reader declares two projects from the page
- **WHEN** a reader copies the section's example into the config dir and restarts the server
- **THEN** the boot creates the declared projects with their space, and a reader who then edits a name sees it applied without a restart

#### Scenario: The example never drifts from the loader
- **WHEN** the loader's grammar changes and the page's example is not updated
- **THEN** the pin that loads the page's example fails

#### Scenario: A reader declares a project's repository from the page
- **WHEN** a reader copies the section's example into the config dir and restarts the server
- **THEN** the declared project carries the example's repository (`https://git.example.com/team/checkout`, `gitlab`) on the project read and the Links form, and a reader who changes the address in the file sees the new pair applied without a restart

### Requirement: A docs build tells the truth of the files its pages include

The strict docs build (`just docs build`, `_docs-build`) SHALL embed
every snippet include as the tree has it when the build starts: when
only a file a page embeds through the snippet seam changed since the
previous docs build in the same tree, the next build's page and its
search index entry SHALL carry the changed content. The recipe SHALL
make the site's bundler reuse no earlier build's cache: it SHALL run
the site's production build with the docs framework's persistent-cache
switch (`DOCUSAURUS_NO_PERSISTENT_CACHE`) set, whatever directory an
earlier build left under `docs-site/node_modules/.cache`, and SHALL
remove no cache directory itself. The preview server (`just docs
serve`) keeps its own configuration and its own cache. The cold
compile is the price of every run, and nothing else is taken from the
lanes: the result line of `./devtool docs build --quiet --json` keeps
its shape, the docs lock keeps its law, and CI's build, cold by
construction on a fresh runner, is unchanged. No opt-in warm build
SHALL be offered: a build that may reuse a cache may lie, and a gate
that reads a lie is the defect this requirement closes.

#### Scenario: Only an included file changed
- **WHEN** a lane changes a file a handbook page embeds through the
  snippet seam (an example's image tag, for instance) and runs
  `just docs build` in a tree whose previous docs build left its
  bundler cache on disk
- **THEN** the built page and `search-index.json` carry the changed
  content, and the build's result line reads `ok` as before

#### Scenario: An earlier build's cache is on disk
- **WHEN** `docs-site/node_modules/.cache` holds a bundler cache an
  earlier build wrote
- **THEN** the recipe's build neither reads it nor rewrites it, the
  recipe removes no directory, and a developer frees the disk by hand

#### Scenario: The switch is removed from the recipe
- **WHEN** the build line of `_docs-build` loses the persistent-cache
  switch
- **THEN** the unit-tier pin of the recipe reds naming the recipe and
  the line, and the docs leg of the committed-tree battery reds naming
  the page and the included file (this requirement's mutant)

#### Scenario: The docs framework stops honouring the switch
- **WHEN** an upgrade of the docs framework no longer turns the
  persistent cache off for a build that carries the switch
- **THEN** the docs leg of the committed-tree battery reds naming the
  page and the included file, so the upgrade cannot land green on a
  build that lies

### Requirement: `DEVELOPMENT.md` writes the law's words
`DEVELOPMENT.md` SHALL write the law's vocabulary in its prose:
`testrun` and `testcase` as one word (AGENTS.md law 1), never the noun
split in two. The vocabulary gate reads the other word alone, so the
pin is a grep over the file: the two-word noun answers nothing. A verb
is not the noun: a sentence whose subject is a test and whose verb is
"runs" stays. The reader-facing docs site, which writes the noun both
ways today, is outside this requirement.

#### Scenario: The demo suite's sentence names a finished run
- **WHEN** a reader opens `DEVELOPMENT.md`'s "Run the demo suite"
  section
- **THEN** `just demo all` is described as taking a clean clone to a
  finished, queryable testrun, and the two-word noun is found nowhere
  in the file

### Requirement: The CLI page documents a wrapped command's terminal
`docs-site/docs/send-results/cli.md` SHALL carry a section on wrapping
a command that prints its own progress, and SHALL state: that the wrapped
command keeps the terminal it is given (its colour stays; a piped stream
stays a pipe and that stream's colour is the command's own call); that
the upload status is a fixed footer row on an interactive terminal and
that nothing prints elsewhere while the command runs; the `--progress`
flag and `TESTORAMA_PROGRESS`, and that on `run` `on` forces past the CI
check alone and never onto a pipe (unlike `watch` and `upload`, whose
`on` forces past the terminal checks); every environment where the
footer falls back to nothing; that `-q` drops the start lines and `-v`
interleaves its per-batch lines; that on a terminal the failed run's
capture is the exit-code error alone while pipes and CI keep the output
tails; that a command with a screen of its own runs with
`--progress off`; and the one-line reset for a terminal whose wrapper
was killed.
The generated CLI reference SHALL carry the flag from the binary's own
help (the drift gate of "Generated reference pages carry drift gates").

#### Scenario: A reader wraps a command that prints progress
- **WHEN** a reader opens the page to wrap pytest or another runner
  that prints its own progress
- **THEN** the section tells them the command keeps its colour, what
  draws where on a terminal, how to silence the status, what CI prints,
  and what a failed run's capture holds under each wiring

#### Scenario: The reference carries the flag
- **WHEN** `--progress` is registered on `run`
- **THEN** the CLI reference generated from the binary's help (`just
  docs cli`) carries it under `testo run`, and the drift gate stays
  green with the wrapper unedited

### Requirement: The handbook documents slow storage

The self-hosting handbook SHALL document a slow object storage for
operators and CI authors: the storage page's slow-storage subsection
(the write bound, the timeouts and retries, the 429 `storage-slow`
answer, the three `[storage]` keys, the series to watch, and the
batch's slot arithmetic: a batch reserves `min(5, max_inflight)`
write slots, so one batch is admitted at a time under the default
bound of `8` and a second uploader's batch waits and is refused with
the 429 the client honours; raise `max_inflight` for a store that can
take more — the arithmetic alone, no measurement stated until one is
shown); the
troubleshooting page's Ingest table row for `429 storage-slow`; the
monitoring page's new series and one alert on a registered storage
metric (its expression names a registered storage metric); the
configuration page's
keys table carrying the four new keys; and the CLI page's slow-storage
paragraph (`--batch-files` the ceiling, the adaptive sizes,
`--batch-wait` and `--debounce` as the levers for a slow storage, the
once line).

#### Scenario: An operator reads what to do on a slow NAS
- **WHEN** a self-hoster's HDD-backed S3 makes uploads answer 429
  `storage-slow`
- **THEN** the troubleshooting row names the envelope and links the
  storage page's subsection, which names the three settings and the
  metric to watch

#### Scenario: A CI author tunes the live batches
- **WHEN** a CI author reads the CLI page for a slow storage
- **THEN** it names `--batch-files` as the ceiling, `--batch-wait` and
  `--debounce` as the levers, the adaptive sizes and the once line

#### Scenario: A second uploader reads why its batch waited
- **WHEN** a self-hoster's second uploader has its batch refused with
  `429 storage-slow` while the first batch's writes are in flight
  under the default `max_inflight`
- **THEN** the storage page's slow-storage subsection states the
  arithmetic: a batch reserves `min(5, max_inflight)` write slots, one
  batch at a time under the default `8`, and names `max_inflight` as
  the key to raise for a store that can take more

### Requirement: The docs mobile check's shots cover a code block's scrolled width

With `--shots`, the docs mobile check SHALL, for every code block (`pre`)
that scrolls horizontally at the load's width, take clips of the block
across its whole scrolled width: one per visible width from the left edge,
the last one at the scrolled end, so that every column of every line is in
some clip. Each clip SHALL show the block unobstructed, SHALL be named by
route, theme, width, block and position, and SHALL be listed with its
sha256 in the `--json` manifest beside the page's shots. A block below the
full shot's height cap is clipped like any other. The clips SHALL change
neither the page's two shots, nor the fit judgement, nor the exit code;
without `--shots` nothing is added.

#### Scenario: A change past a block's visible window reaches the pair
- **WHEN** two builds differ only in text beyond the unscrolled window of
  a code block, and both are shot by the check
- **THEN** at least one clip of that block differs between the sides, and
  the clips of the page's unchanged blocks are byte-identical; no clips,
  or clips of the unscrolled position alone, red it with two identical
  sides

### Requirement: The handbook documents cold storage
The self-hosting storage page SHALL carry a cold storage section that states: what moves
and what never does; the setting and the age; the hot, cold and delete ages per kind of
data; the order of a move; what a cold read costs on a second disk or bucket and on S3
storage classes, and that a class needing a restore cannot be used; that both roots share
credentials and both need a backup; that a fresh upgrade has no access history yet; how to
leave the tier; and the provider's own lifecycle rules as the alternative for S3 providers
with storage classes, with its limits (by age, not by access, and not on Garage). The
configuration page SHALL list both keys. The troubleshooting page SHALL carry a row for a
cold root that is unset, unmounted or wrong, and the row SHALL name the answer a reader gets,
503 `storage-cold-unavailable`.

#### Scenario: An operator adds a cold disk
- **WHEN** a self-hoster reads the section to add a second disk
- **THEN** it names the one setting to add, says when objects start to move, and says that
  both disks belong in the backup

#### Scenario: The cold disk is not mounted
- **WHEN** old attachments answer errors after a reboot
- **THEN** the troubleshooting row names the answer and the server's log line, says that nothing was lost
  or flagged, and says to mount the disk or restore the setting

#### Scenario: An operator leaves the tier
- **WHEN** a self-hoster wants to retire the cold root
- **THEN** the section gives the steps in order: stop, copy the objects back, unset the
  key, start

