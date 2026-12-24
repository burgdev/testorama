# Proposal: fix-micro-2026-12-24-ledger-push-battery

<change type="fix_micro" scope=".github/workflows, openspec/specs/ci-release">A
CI-config micro of ONE item found at a board beat (A13's form: one
spec-as-list, one lane that also implements, one review, one landing;
A16's class: config). The five `main`-tracking workflows — `ci.yaml`
(the whole race battery, the e2e legs, the web gates, the tier-3 tail),
`docs.yml` (the docs site deploy), `security.yml`, `dogfood.yml` and
`docker.yml` (the image builds) — gain `paths-ignore` naming the
ledger on their `push` triggers, so the master's ledger-only push,
which rides most beats and often travels alone, starts none of them: a
push that changes only `openspec/FOLLOWUPS.md` no longer spends about
seventy-five minutes of battery and image builds on a commit that
changes no code, and no longer holds the next landing for that hour.
GitHub's skip reads the whole push — the workflow is skipped only when
EVERY changed file matches the ignore list — so a landing pushed
together with its ledger, as the landing law has it, still runs
everything. Zero `web/`, zero `web/src`, zero Go, zero justfile, zero
recipes, no pixel moves, no UI review owed (A18: an empty diff under
`web/src`).

## Why

THE OWNER's RULING of Dec 24 ("Do the speed improvements u suggested.
… a much faster development cycle, but still with good code quality")
and THE MASTER's MEASUREMENT (the dispatch's fact, carried): on Dec 24
the push `3dab6731` — `openspec/FOLLOWUPS.md`, four lines, nothing
else — started the full `ci` run with the tier-3 tail; the five
workflows together spend about seventy-five minutes of battery and
image builds on such a push, and the lane law (a landing waits for the
running battery) then holds the next landing for that hour. The
pipeline law (spec, review, apply, check — every change) and A13 (the
daily micro of the comment, doc, citation and config class) put the
cure here: a config micro of one item, the ledger named as the one
path every `main`-push workflow ignores. Hard rule 5: the master's
dispatch is spec content, carried by this proposal.

THE FACTS, read from the tree at `main` `3dab6731` (the dispatch's
base; every count by the lane's own commands, the logs under
`~/.tmp-ci/ledger-push-logs/`):

- The five workflows' `push` triggers carry NO path filter: parsed as
  YAML (PyYAML, the same read the pin uses), `on.push` of each of the
  five answers `branches: [main]` and nothing beside it — no `paths`,
  no `paths-ignore`. Four of the five (`ci.yaml`, `security.yml`,
  `dogfood.yml`, `docker.yml`) carry the `pull_request` trigger's own
  `paths-ignore` (`'docs-site/static/screenshots/**'`, the screenshots
  refresh's ruling); `docs.yml` has no `pull_request` trigger at all
  (`push` and `workflow_dispatch`). `build.yml` is `pull_request`-only;
  `docs-screenshots.yml` is already path-filtered on `push` (the
  capture's inputs); `release.yml` is tag-triggered.
- The measured push, verified in the tree: `git diff-tree --no-renames
  --name-only -r 3dab6731` answers exactly one path —
  `openspec/FOLLOWUPS.md` — and `--stat` answers four insertions, no
  deletion. The master's run-list reading (the full `ci` run with the
  tier-3 tail) is the dispatch's fact; a lane cannot read GitHub's run
  list, and this proposal says so where it pins the behaviour (the
  semantics below).
- The same morning's landing-with-ledger push, the law's own shape:
  `b4d9ada2` (the alpha.8 train's first two landings) changes TWENTY
  paths — the ledger, the two archived change folders, the moved
  change folders and the two applied deltas (`openspec/specs/cli`,
  `openspec/specs/journey-battery`). Nineteen of its paths sit outside
  the ledger, so under this change it runs every workflow as before:
  the skip needs every changed file to match.
- The standing letter already states the law this change carves into:
  the `ci-release` requirement "Tag-triggered release automation"
  (add-docs-deploy's landing) says "A push to `main` SHALL deploy the
  docs built from that commit through the `docs` workflow — no path
  filter, since the docs embed the CLI help and the API spec generated
  from the code", and its scenario "A push to `main` deploys the docs"
  pins a commit that touches nothing under `docs-site/` as deploying.
  A push that changes only the ledger touches nothing under
  `docs-site/` and, under this change, deploys nothing: the letter is
  carried and carved, never contradicted (the delta's form below).

## Item 1: the five push triggers ignore the ledger (config)

### The rule

Each of the five workflows' `push` block gains, under `branches`, one
comment naming the change and the skip's semantics, and:

    paths-ignore:
      - 'openspec/FOLLOWUPS.md'

Nothing else in the workflows changes: no job, no step, no condition,
no trigger but the five `push` blocks. The `schedule` and
`workflow_dispatch` triggers are untouched (`security.yml`'s nightly
and weekly crons, `docs.yml`'s and `docker.yml`'s manual dispatch);
`docs-screenshots.yml` (already path-filtered) and `release.yml`
(tag-triggered) are untouched; the `pull_request` triggers' own
screenshots ignores are untouched.

Two header comments that state the old law move with it, or they would
read false after the change: `docs.yml`'s "No path filter: the docs
embed the CLI help and the API spec generated from the code, so any
commit can move them" becomes "No path filter but the ledger … so any
other commit can move them"; `security.yml`'s "The PR/push gates ride
every push and PR and are not dispatchable" gains the ledger carve.
Comments alone; the workflows' parsed documents change only in the five
`push` blocks (P1-whole pins it: the tip's parse minus the new key
equals the base's parse).

### The semantics (P3, GitHub's own words)

The workflow syntax for GitHub Actions, the
`on.<push|pull_request|pull_request_target>.<paths|paths-ignore>`
section: "When all the path names match patterns in `paths-ignore`,
the workflow will not run. If any path names do not match patterns in
`paths-ignore`, even if some path names match the patterns, the
workflow will run." And on the combination this change
keeps: "If you define both `branches`/`branches-ignore` and
`paths`/`paths-ignore`, the workflow will only run when both filters
are satisfied." — `branches: [main]` and the ledger's `paths-ignore`
both hold: the branch is `main`, and the paths filter skips only the
push whose every changed file is the ledger.

The dry reasoning on the two pushes of Dec 24 (the diff read with
`--no-renames`, the same read the fast-path law uses):

- `3dab6731`, the ledger-only push: one changed path,
  `openspec/FOLLOWUPS.md`, which matches the ignore list — the skip
  condition (all paths match) holds, and the five workflows start no
  run.
- `b4d9ada2`, the landing-with-ledger push: twenty changed paths, the
  ledger among them — the skip condition fails on the first
  non-ledger path, and every workflow runs as before.

THE HONEST LIMIT (A4): a cell cannot run GitHub. The pin is the YAML
key (P1: parse each workflow, read `on.push.paths-ignore`) plus this
proposal's statement of the documented semantics; the behaviour itself
— no run on the next ledger-only push to `main` — verifies at that
push, and the master reads the run list. One named caution from the
repo's own ledger: the #58 merge lesson (a push arriving while a
battery runs can cancel it through the workflow's concurrency group;
the beat's answer is timing — land when no battery runs). The
concurrency blocks are untouched by this change; it pins the START of
the battery, never the life of a running one, and the master's beat
law (a landing waits for the running battery) is unchanged.

## The zone

Tracked, five files: `.github/workflows/ci.yaml`,
`.github/workflows/docs.yml`, `.github/workflows/security.yml`,
`.github/workflows/dogfood.yml`, `.github/workflows/docker.yml`
(each: the `push` block's comment and `paths-ignore`; `docs.yml` and
`security.yml` also the one header comment that stated the old law).
Untracked: this change folder (the proposal, the tasks, one delta).
`openspec/specs/` is NOT edited (the delta carries the letter; the
archive applies it). Zero `web/`, zero `web/src`, zero `web/tests`,
zero Go, zero migrations, zero justfile, zero recipes, zero docs
pages.

## The pins and the mutants (`pins.sh` under the lane's logs; red at the base, then green)

- P1, a YAML read, never a grep: `python3` parses each of the five
  workflows (PyYAML; `on:` reads as the boolean key, so the reader
  takes `True` or `'on'`) and asserts `on.push.branches == ['main']`
  and `on.push.paths-ignore == ['openspec/FOLLOWUPS.md']`. RED at the
  base (the key absent in all five). M1: the key removed from one
  workflow in a copy: P1 red, naming the file.
- P1-whole: the tip's parse with the new key removed equals the base's
  parse (cut from `3dab6731` by `git show`): nothing else moved
  structurally — jobs, steps, the PR-side ignores, the crons, the
  dispatch inputs all frozen.
- P2: each of the five parses as YAML and
  `/home/tobias/go/bin/actionlint` reads each clean (rc 0). M2: a tab
  introduced in the `paths-ignore` block of a copy: the parse fails
  and P2 reds, naming the file.
- P5: the five workflows and the change's files carry no L-word and no
  `path:line` citation (the change's files are untracked, so the pin
  reads them directly beside the tracked-tree vocabulary gate
  `bash scripts/check-vocabulary.sh`).
- P6: the zone — `git status --porcelain` answers exactly the five
  modified workflows and the untracked change folder, nothing else.
- The mutants in COPIES of the touched files under the lane's logs
  `mut/`, never the tree; each red, and the tree is restored
  `sha256`-equal if a mutant ever touches it (it does not).

## The delta (the rooted assembler, `--check --root` rc 0, zero lost words)

- `ci-release`, MODIFIED "Tag-triggered release automation" — the
  nearest requirement, the one whose explicit letter ("no path filter")
  this change moves, and the same requirement add-docs-deploy modified
  to write that law — carried whole (1113 → 1310 words) with THREE
  declared spans: the docs no-path-filter sentence becomes the ledger
  exception and states the five workflows' push-trigger law (the skip
  semantics, the untouched triggers, the untouched screenshots and
  release workflows); the scenario "A push to `main` deploys the docs"
  gains the ledger carve in its WHEN and its THEN; ONE scenario
  appended after the last, "A ledger-only push starts nothing" (the
  five triggers, the untouched schedule and dispatch, the
  landing-with-ledger push running all five).

## Silent on the brief (the decisions, for the review)

1. The delta's form is the brief's fallback — "carry the nearest
   requirement whole with the one scenario when no delta form fits" —
   and the reason is the standing letter's own words: "Tag-triggered
   release automation" states "no path filter" explicitly and pins the
   docs-site-only push as deploying, so an ADDED requirement beside it
   would leave the assembled letter self-contradictory, and no single
   standing requirement covers the five push triggers; the law rides
   the carried letter's spans.
2. The security capability's own letter ("CI security workflow and
   cadence": the blocking tier rides "PR + push to main") and the
   ladder's "Tier 3 on pushes to `main`" keep their phrasing: their
   tier runs on every push that starts the workflow, and the skip is
   now stated in the carried requirement; named for the review, never
   widened (the brief's one delta under `ci-release`; the lane-worker
   law).
3. Two header comments move (`docs.yml`'s "No path filter",
   `security.yml`'s "ride every push and PR"): they state the old law
   and would read false after the change. "Nothing else in the
   workflows changes" is read as behaviour — no job, no step, no
   trigger but the five `push` blocks — and P1-whole pins the parsed
   documents equal outside the new key.
4. `ci.yaml`'s job-level comment ("it runs on every pull request and
   every push to main", the helm gate's) stays: it states a job's
   condition inside a run; the workflow-level skip stands at the
   trigger, where the new comment states it.
5. The test-strategy page
   (`docs-site/docs/developers/test-strategy.md`): grep `push` answers
   one line (the "Where it runs" cell naming CI's push gate) and grep
   `paths-ignore` answers none — the page states the gates' contents,
   never the trigger law, so no line is added and no cold docs build
   is owed (the brief's conditional).
6. `dev lint` is not owed (zero Go files; nothing for it to read —
   the ci-and-docs micro's precedent); the build gate runs through the
   devtool, the spelling gate through `dev typos`.
7. The pin P1 is a YAML read, not a grep, per the brief's own word:
   the reader names the command (`python3` over PyYAML, the boolean
   `on` key handled), and the pin's red at the base is the key's
   absence, not a pattern's.
