# docs Specification (delta)

## RENAMED Requirements

### Requirement: The captures are generated, never committed

- FROM: ### Requirement: The captures are generated, never committed
- TO: ### Requirement: The captures are generated from the tree and committed as a refresh

## MODIFIED Requirements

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

THE CAPTURE FOLLOWS THE WEB. A second workflow, `docs-screenshots`,
SHALL run the capture on every push to `main` that touches the web's
source or the capture's own inputs (the trigger's path set, stated in
the `ci-release` delta) and on a manual dispatch, and SHALL publish
its result as ONE pull request `docs/screenshots-refresh` (labelled
`type:docs` and `INTERNAL`) that the master lands on the heartbeat —
never as a commit on `main`: a generated artifact lands through the
pipeline law's shape like every other change, and the pull request is
the evidence (the per-kind table, the manifest, the run). THE SCRATCH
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

#### Scenario: A selector drifts under the web
- **WHEN** a change under `web/src` renames or removes a test id a
  kind's ready selector or click names
- **THEN** the static pin reds in the unit tier naming the kind and the
  selector, before the change can land; a drift the pin cannot see reds
  the capture workflow on `main`, which names the kind, the selector or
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

