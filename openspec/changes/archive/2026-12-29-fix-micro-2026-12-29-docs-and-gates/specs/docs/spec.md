## MODIFIED Requirements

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
