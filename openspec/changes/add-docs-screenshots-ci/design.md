# Design: add-docs-screenshots-ci

The facts below were read on `main` at `ffdb38b2` (2026-12-19) before any
edit; the evidence is under `~/.tmp-ci/docs-shots-ci-logs/` (round 1's
cure under `fix1/`). Code is cited by symbol. The owner's question this
answers: "How do we make sure the docu is up to date?" Round 1 (GLM-5.4,
FIX-FIRST) is cured below; the master's rulings R-D1, R-D3 and R-D5 are
written as ruled, for the owner to confirm at round 2.

## 1. The facts

### 1.1 The mechanism today

`scripts/docs-screenshots.mjs` shoots the login-free demo at
`http://127.0.0.1:8670` (`DEMO_PORT`), 18 kinds × 2 themes, into
`docs-site/static/screenshots/` — COMMITTED since `ccb9f9b6` (36 PNGs,
about 4 MB) with a manifest (`capturedAt`, `commit`, `base`, the flat
`shots` list). `--ensure` (every docs build) writes the gitignored
registry (`src/generated/shots.json`) and the note's data
(`shots-meta.json`: `state: none | fresh | stale`) from a DATE compare:
the manifest's `capturedAt` against `git log -1 --format=%cI -- web/src`.
The recipe `_docs-screenshots: _demo-serve` reuses whatever server
answers at the demo port (no web build of its own), seeds through
`web/scripts/demo-seed.sh`, captures. The script's header and the docs
spec's requirement still say "never committed": false since `ccb9f9b6`.

### 1.2 The drift (the master's run, `01-master-capture-1219.log`)

26 of 36 captured; `cases-list`, `board-edit`, `settings-notifications`
FAILED (10 s selector timeouts); `space`, `report-large` SKIPPED; the
manifest re-stamped for the whole run over the five kinds' old PNGs —
"fresh" over stale pairs (the capture rode the owner's grown demo).

### 1.3 The seed's gap — the brief's reading, corrected (`02-seed-entity-gap.txt`)

`demo-seed.sh` creates test runs (two projects), one error lane,
milestones and one attachment — NO space (explicit rows; `general` is the
URL grammar's null segment), NO dashboard (`dashboardTemplates` is
"served verbatim, never stored"), NO run of 100+ results, NO known defect
(`ListDefects` reads the `defects` table; `CreateDefect` and the
`ConfirmSuggestion` family are its only minters). On any fresh seed FIVE kinds skip:
`space`, `report-large`, `defect-detail` (`/defects` lists the `defects`
table only), `dashboard-board`, `board-edit`. The 758-test avantgarde
report `report-large` shows is the team's imported data (`discover` names
the project), published in the docs.

### 1.4 The freshness compare is broken where the docs build (`04-shallow-freshness-probe.txt`)

`docs.yml` checks out at depth 1. On a shallow checkout `git log -1
--format=%cI -- web/src` answers the BOUNDARY commit's date for any path
(a ledger commit that touches nothing under `web/src` reads as the last
web change): a fresh capture would read STALE on the next deploy. `git
ls-tree -r HEAD -- …` is identical in the shallow and the full clone (460
lines, one sha256) — the content address is the honest key.

### 1.5 What a push costs, and what GitHub does (the workflows' `on:` blocks; GitHub's documentation as round 1 fetched it — `~/.tmp-ci/docs-shots-ci-review1-logs/md-*.md`)

- Every push to `main` runs `ci` (Tier 3, ~185–190 billed minutes per the
  ci-release spec), `docker`, `dogfood`, `security` and `docs`. No
  workflow commits to `main` or opens a pull request; no App token exists
  in Actions; the labels `type:docs` and `INTERNAL` exist; no rulesets;
  `main`'s protection is not readable by the integration (403).
- "When a pull request is created or updated by a workflow using
  `GITHUB_TOKEN`, `pull_request` events with the `opened`, `synchronize`,
  or `reopened` activity types create workflow runs that require
  approval … other `GITHUB_TOKEN`-triggered events do not create workflow
  runs at all." Five workflows fire on `pull_request` here (`build`,
  `ci`, `docker`, `dogfood`, `security`; none path-filtered): on a
  token-opened refresh pull request five runs would stand at
  `action_required`. "`checks: write` permits an action to create a check
  run": the default token can publish one.
- Concurrency: "at most one running job or workflow in a concurrency
  group at any time"; a whole run is one member — `docs.yml`'s
  workflow-level `group: pages` would hold the next deploy behind a
  capture placed in that run.
- The `paths` filter: "If a push contains more than 1,000 commits, the
  workflow will always run"; "If generating the diff times out, the
  workflow will always run" (fail-closed to run); "If the generated diff
  contains more than 3,000 files and the files the workflow filter
  matches are not in the first 3,000 returned by the filter, the workflow
  will not run" — a push of 3,000+ files could miss a late web file (R14
  names the fallback).

### 1.6 The three selectors (`03-selector-presence.txt`)

| id | last carried under `web/src` | today |
| --- | --- | --- |
| `cases-table` | `7d84184c`, 2026-11-21 | `CasesView.vue`: the list container `cases-list` (the scroller under `v-else` of the empty state) |
| `board-menu` | `324635b5`, 2026-12-03 | `DashboardBuilder.vue`: the sticky bar `builder-editbar`; `builder-settings` sets `selectedId = null` → the dashboard settings pane |
| `settings-nav-notifications` | `01082288`, 2026-11-22 | `SettingsView.vue`: `:data-testid="`settings-nav-${s.key}`"` over `TOPICS` (12 keys, no `notifications`); `PREFERENCES_REDIRECT` sends `?section=notifications` to `/preferences/notifications`; `NotificationsSection.vue` carries `notif-create-open` |

Every other `ready` id is a literal; the live `settings-nav-*` exist only through the dynamic prefix.

## 2. The rulings (the review rules on each)

- **R1 — The shape is (b), ONE standing pull request.** The workflow
  commits the pairs and the manifest on `docs/screenshots-refresh`,
  recreated from the push's commit at every run (`git checkout -B`; the
  lease bound to `git ls-remote`'s value — a bare lease is rejected from
  the second capture on, the single-ref checkout mapping no refspec for
  the branch; the code review's D1), and opens or updates ONE pull
  request (`type:docs`, `INTERNAL`) the master lands on the heartbeat, alone or in a train
  (A15). Never a commit on `main` (the pipeline law; the repo's first
  CI-job commit to `main`; a push's cost per refresh). Only
  `docs-site/static/screenshots/` rides that pull request.
- **R2 — The trigger's path set** (ONE place, the workflow's `paths`,
  7.1): the web's source (`web/src/**`, `web/public/**`, `web/index.html`)
  and build inputs (`web/package.json`, `web/pnpm-lock.yaml`,
  `web/pnpm-workspace.yaml`, `web/vite.config.ts` — the vendored Allure
  report, ECharts and Vue are npm dependencies; the lockfile is how the
  report's pixels move), `docker/Dockerfile.ui`, `docker/ui-init.sh`, the
  exact capture files (`scripts/docs-screenshots.mjs`,
  `scripts/docs-shots.table.json` — `scripts/docs-` over-matched
  `docs-versions-check.mjs` and the mobile lane's check), the two seeds,
  `examples/demo/tests/large/**`, `justfile`, the workflow file,
  `docs-site/src/components/FreshnessNote.tsx`. A dispatch always runs.
- **R3 — The capture shoots a scratch demo of its own** (the
  `_journey-serve` precedent, not a `DEMO_HOME` threaded through the demo
  recipes): `_docs-screenshots` builds the web and the binary from the
  tree (`_web-build`, the compile slot), starts a server under a fresh
  state directory on a FREE port, seeds, captures, `--ensure`s, and stops
  the server by its recorded pid (`stop-recorded-pid.sh`, the exe check)
  from an EXIT trap. `DOCS_SHOTS_HOME` names a directory to keep (absent
  or empty — fresh by construction); unset, the run's temp. The owner's
  `.demo/` and `DEMO_PORT` are never read; the seed's guard cannot fire.
- **R4 — The seed is COMPLETE and the large report is generated.**
  `web/scripts/docs-seed.sh` creates the space (Testing) with the demo's
  projects assigned, the Trends board from the template, the large suite
  (seed 42, `examples/demo/tests/large`) through the binary's `watch
  --once`, and a known defect with occurrences; every step asserts its
  fact. `report-large` discovers the biggest finished run of ≥100 results
  across the projects — the generated 360+-test suite; the imported
  758-test report leaves the docs. The space, the run, the case, the
  defect and the board stay DISCOVERED; only the large suite's seed is
  fixed.
- **R5 — The shot table is DATA**: `scripts/docs-shots.table.json`
  (`kinds[]`: `name`, `alt`, `needs`, `path` (a `{var}` template over the
  discovery), `ready`, `clicks`; compare-diff presses `cmp-att-toggle`,
  which opens the attachments disclosure so the diff shows that pane),
  read by the capture (both modes) and by the devtool pin.
- **R6 — The web verdict is a content address over the web's source AND
  build inputs.** The manifest records `webHash` = sha256 over
  `git ls-tree -r HEAD -- web/src web/public web/index.html web/package.json
  web/pnpm-lock.yaml web/pnpm-workspace.yaml web/vite.config.ts`;
  `--ensure` compares it with the build's own listing: equal → `fresh`,
  different → `stale`, git absent → `unknown`. The date compare is
  retired (1.4). The vendored Allure report moves through the lockfile,
  which the key and the trigger name; `internal/` and the large suite's
  generator (`examples/demo/tests/large/`) are outside it — not web source but the demo's data (the owner's ruling); the trigger refreshes them, the key claims the web source alone.
- **R7 — The manifest is per kind** (`schema: 2`): `capturedAt`,
  `commit`, `webHash`, `base`, `kinds{}` — each `{ state, capturedAt,
  commit, error?, previous? }`, `state ∈ captured | failed | skipped |
  old | placeholder` — and the flat `shots[]` as today. A failed or
  skipped kind keeps the previous pair's own date or has none; a v1
  manifest reads as every kind `old` at its date.
- **R8 — The note never lies in either direction** (its copy in 6).
- **R9 — The static pin lives in `cmd/devtool`** (Tier 1, no browser; 8).
- **R10 — The job runs under the run's own token; no secret, and it
  publishes its own verdict** (R-D1, as ruled). The job creates ONE check
  run on the refresh pull request's head (`checks: write`; `docs
  screenshots capture`; conclusion = the job's true outcome (the capture, the push, the pull-request step); `details_url` = the
  run; the head is the REFRESH commit's sha, never `github.sha`; on red
  the open pull request's current head — its green turns red — or the
  pushed commit when none is open). The five `pull_request` workflows
  (`build`, `ci`, `docker`, `dogfood`, `security`) gain `paths-ignore`
  for `docs-site/static/screenshots/**` alone (the pairs and the
  manifest; never the shot table — code, which must run CI) — so the
  refresh creates no `pull_request` run that would await approval. The master's
  merge rule gains its one documented exception: a workflow with NO run
  because its paths are ignored reads as skipped (the master ledgered
  it). The master merges on the check run and the landing's
  committed-tree check. An App token is returned (the same five runs
  unapproved — the push cost of shape (a) per refresh — plus a secret).
  Precondition, unverifiable by the integration: "Allow GitHub Actions to
  create and approve pull requests" stays on; a 403 at `gh pr create` is
  the first run's fallback.
- **R11 — The first refresh is the lane's own local run** (R-D5, as
  ruled). The implementation exercises the seed, the recipe and the
  re-pinned selectors locally BEFORE the first CI run: one `just docs
  screenshots` under the box's rules (a fresh `DOCS_SHOTS_HOME`, the
  lane's own `DOCS_SHOTS_PORT`, the compile slot, the web build by the
  recipe's steps — never an install through the symlinked
  `web/node_modules`), end to end; its exit code, manifest and per-kind
  log go to the record, and the 36 pairs and the manifest it captures
  are in the tree at the landing (the notifications guide shows its new
  pair from the landing — no placeholder window). The first CI run then
  re-captures the same web source (ids and relative times render in most
  pairs) and opens a pull request the master merges or closes; the note
  reads fresh either way. The fallback covers runner reasons only.
- **R12 — The refusal keeps its guard and gains one sentence** (in
  `demo-seed.sh`, in `_demo-clean`, in `DEVELOPMENT.md`): "To seed fresh
  without wiping this demo, `just docs screenshots` shoots a scratch demo
  of its own; to wipe this one once its data is disposable,
  `DEMO_FORCE=1`." A devtool pin reads the three as text.
- **R13 — The capture exits non-zero on any failed or skipped shot** AND
  still writes the manifest and runs `--ensure`: the record is honest,
  the gate is red; the verdict is a function of the manifest alone
  (`--gate`, 4) — M5's browserless seam.
- **R14 — The capture lives in ITS OWN workflow** (R-D3, as ruled):
  `.github/workflows/docs-screenshots.yml` — `on: push: branches: [main],
  paths: <R2>` + `workflow_dispatch`; `concurrency: docs-screenshots`,
  `cancel-in-progress: false`; no `needs` (the capture reads nothing from
  the deploy), no plan step, no `fetch-depth: 0`; the `pages` group never
  holds a capture, and the `docs.yml` collision with
  `fix-docs-mobile-overflow` dissolves. The filter's 3,000-file corner
  (1.5) is covered by the note: a skipped refresh leaves the deployed
  note honestly stale; a dispatch is the remedy.
- **R15 — A kind the table no longer names owns no pair** (D7): the
  capture removes every `<kind>-{light,dark}.png` outside the table before
  it writes; the lane deletes the orphaned `settings-notifications-*` at
  the landing.
- **R16 — Every green capture pushes** (D4): the manifest's
  `capturedAt`, `commit` and `webHash` move by construction, so a web
  change that moves no pixel still publishes its `webHash`; there is no
  "byte-identical" branch (ULID ids and `NOW`-relative times render in
  the pairs). The pull request's evidence is the per-kind table and the
  manifest; a byte-stable seed is returned.

## 3. The recipe (`_docs-screenshots`, the justfile)

`_docs-screenshots: _web-build` — ONE bash body, `set -euo pipefail`:

1. `home=${DOCS_SHOTS_HOME:-$(mktemp -d "${TMPDIR:-$HOME/.tmp-ci}/docs-shots.XXXXXX")}`;
   a given directory must be absent or empty (else refuse, naming it);
   `trap` removes it when the recipe made it.
2. The port: `DOCS_SHOTS_PORT` when set, else a FREE one from the OS
   (`node -e` on `net.createServer().listen(0)`, the `_docs-serve`
   pattern) — never `DEMO_PORT`; `DEMO_BASE` for the seeds, the
   capture's argument.
3. The server: `go build` of `./cmd/testorama` into `$home` (the dist
   `web/distembed_gen.go` from `_web-build-steps` is embedded), started in
   the background with its pid recorded and its streams closed (`setsid
   nohup … < /dev/null &`), the `/healthz` wait ending on the fact.
4. `DEMO_BASE DEMO_DB=$home/testorama.db DEMO_DIR=$home bash
   web/scripts/demo-seed.sh` (fresh: the guard passes), then
   `DOCS_SEED_BIN=$home/testorama bash web/scripts/docs-seed.sh "$DEMO_BASE"`.
5. `node scripts/docs-screenshots.mjs "$DEMO_BASE"` — the capture, the
   manifest, `--ensure`, the gate; its exit code is the recipe's.
6. The trap: `stop-recorded-pid.sh "$home/serve.pid" "$(pwd)/$home/testorama"
   serve`, then the directory's removal when the recipe made it.

`_docs-screenshots-ensure` is unchanged. A lane with a symlinked
`web/node_modules` builds by the recipe's steps by hand (`_web-build`
installs through `_web-guard-modules`; the lane law).

## 4. The capture (`scripts/docs-screenshots.mjs`)

- Imports the table (R5); `discover(base)` as today plus the largest
  finished run of ≥100 results over `/api/v1/projects` (R4); before it
  writes, it removes every pair whose kind is not in the table (R15).
- `capture(base)`: per kind, per theme, as today; a kind whose `needs` is
  unmet is `skipped` (the entity named); a failure is `failed` (the
  error, the selector). The manifest (R7) is written on EVERY path, then
  `ensure()`, then the gate: `gate(manifest)` exits non-zero iff any kind
  is not `captured`; `--gate <manifest.json>` runs the same function on a
  file (M5's seam).
- `--ensure`: the registry from the per-kind states (`captured`, `old`,
  `failed`/`skipped` with a previous pair → real; else placeholder) and
  the note's data (R8): `{ state, when, sha, total, captured, older:
  [{name, when}], missing: [name], web: fresh | stale | unknown }` —
  `fresh` only when every kind is `captured` AND `web` is fresh.
- `--pr-body`: the per-kind table (Markdown); `--red-lines`: the failed
  and skipped kinds with their errors.

## 5. The complete seed (`web/scripts/docs-seed.sh`)

`set -euo pipefail`; `BASE` from the argument; the uploader binary from
`DOCS_SEED_BIN`; the private scratch of the other seeds. In order, each
idempotent, each asserting a 2xx and reading its fact back: the space
(`POST /api/v1/admin/spaces {name: "Testing"}` — `CreateSpace` slugs it
`testing`; the `spc_` id from the answer) and the assignments of `demo`
and `mobile` (their `prj_` ids from the projects API; `POST
…/spaces/{id}/projects/{id}` — `AssignProject` updates by id); the Trends
board (`GET …/dashboards/templates` → the `trends` doc → `POST
…/dashboards`); the large suite (`node examples/demo/tests/large/generate.mjs
--seed 42 --out $scratch/large`, then `testorama watch --once --api-url
$BASE --project examples-large --testrun-ref large-42 --results-dir
$scratch/large --format json`; the testrun id from the upload's last
line, its results counted ≥100); the defect (`GET …/defects` non-empty,
else the triage queue polled and bounded and one suggestion confirmed,
else `POST …/defects {title, category: test, note}` — the first fresh run
records which).

## 6. The note (`FreshnessNote.tsx`)

From `shots-meta.json`: `none` — as today. Otherwise one `<small>`: "N of
T kinds captured {when} ({sha7})", then the web verdict: fresh — ",
matching the web source of this build"; stale — " — older than the web
source of this build; the refresh pull request follows, or run `just docs
screenshots`"; unknown — "; the web source of this build could not be
compared"; then "; K older — {name when}, …" and "; M without a capture —
{name}, …". `shot-freshness--stale` when `web` is stale OR a kind is old
or missing. Never "fresh" with an old or missing kind; never "stale" over
an equal `webHash`.

## 7. The workflow (`.github/workflows/docs-screenshots.yml`; the sketch `fix1/docs-screenshots.yml`, actionlint and zizmor clean)

`timeout-minutes: 45`; the job's permissions `contents: write`,
`pull-requests: write`, `checks: write`; the toolchain steps as the
deploy job's (caches off); `just web install` and chromium; `just docs
screenshots` (a 30 m step bound); the commit step (`!gh auth
git-credential` under `GH_TOKEN`; every green capture pushes, R16, the lease bound to `git ls-remote`'s value — D1; its output `refresh_sha`);
the pull request step (`gh pr edit`/`create`, the two labels, the body from `--pr-body`, the run link through `env:`); the
check-run step (`if: always() && steps.capture.outcome != 'skipped'` —
no check run on a red before the capture; the conclusion follows the
job's true outcome, never a success on a stale head while the job is
red; `jq` → `POST repos/$GITHUB_REPOSITORY/check-runs`, R10); the red
step (`--red-lines` into the open pull request's body). No `${{ }}` inside a `run:` body. The five `paths-ignore` blocks: `fix1/pr-ignore/*.yml`, each linted.

### 7.1 The workflow's head (a verbatim excerpt of the validated sketch)

```yaml
name: docs-screenshots

on:
  push:
    branches:
      - main
    paths:
      - 'web/src/**'
      - 'web/public/**'
      - 'web/index.html'
      - 'web/package.json'
      - 'web/pnpm-lock.yaml'
      - 'web/pnpm-workspace.yaml'
      - 'web/vite.config.ts'
      - 'docker/Dockerfile.ui'
      - 'docker/ui-init.sh'
      - 'scripts/docs-screenshots.mjs'
      - 'scripts/docs-shots.table.json'
      - 'web/scripts/demo-seed.sh'
      - 'web/scripts/docs-seed.sh'
      - 'examples/demo/tests/large/**'
      - 'justfile'
      - '.github/workflows/docs-screenshots.yml'
      - 'docs-site/src/components/FreshnessNote.tsx'
  workflow_dispatch:
```

## 8. The pins (`cmd/devtool/docs_shots_test.go`) and the message pin

The static pin reads the table, collects every `data-testid="<id>"`
token of each kind's `ready` and `clicks`, and walks `web/src` (`.vue`,
`.ts`, `.tsx`): an id is PRESENT when a file carries it literally, or
carries a dynamic id `:data-testid="`<prefix>-${…}`"` whose `<prefix>-`
is the id's prefix up to its last hyphen AND lists the id's key (`key:
'<key>'`). Red names the kind and the selector. Acceptance: green on the
landed table; red on `cases-table`, `board-menu` (no literal, no dynamic
prefix) and `settings-nav-notifications` (the prefix is dynamic, the key
left the file); the three live `settings-nav-*` green by the key rule.
The same file reads the workflow as text: every glob of R2's set is in
its `paths:` (M9). THE NAMED MUTANTS: M1 the key rule dropped →
`settings-nav-notifications` greens (red expected); M2 the dynamic rule
dropped → the three live `settings-nav-*` red (green expected); M3 the
walk skipping `.vue` → every kind red; M9 `web/vite.config.ts` dropped
from `paths:` → red; M5 `--gate` over a fixture manifest with a `failed` kind
exiting 0 → red (no browser); M8 retired with the plan step (R14); the fix round's M10 the bare lease → the second push rejected (`stale info`), M11 the `hasPair &&` dropped → a captured kind without its pair reads captured, M12 `examples/demo/tests/large/**` dropped from `paths` → red.
The message pin (the `seed_scratch_test.go` L4 style) reads `demo-seed.sh`, the `_demo-clean` guard and `DEVELOPMENT.md`: each names both lawful ways.

## 9. The cost

The workflow: 12–18 minutes cold on a 2-vCPU runner, caches off by the
rule (the Go modules compiled every run, a cold pnpm install of
mermaid/elkjs/allure/echarts, the web build, chromium, the seeds, 36
shots at ~2–4 s); about 15 billed minutes per web-touching push, zero
per other push. The pull request: zero CI minutes (no `pull_request` run,
R10). The merge: the push cost every landing pays, free inside a train.
The deploy never waits behind a capture (R14). Locally: `_web-build`
under the slot (~3–6 minutes on this box) plus the capture (~3), once
in the lane (R11).

## 10. The zone and A18

The lane's files: `.github/workflows/docs-screenshots.yml` (new), the
`paths-ignore` blocks of `build.yml`, `ci.yaml`, `docker.yml`,
`dogfood.yml`, `security.yml`, `justfile` (the two recipes),
`scripts/docs-screenshots.mjs`, `scripts/docs-shots.table.json` (new),
`web/scripts/demo-seed.sh` (the message), `web/scripts/docs-seed.sh`
(new), `docs-site/src/components/FreshnessNote.tsx`,
`docs-site/docs/guides/notifications.md` and `testruns.md`,
`cmd/devtool/docs_shots_test.go` (new), `DEVELOPMENT.md`, `.gitignore`
(`/.docs-shots/`), and — from R11's local run — `docs-site/static/screenshots/**`
(the 36 pairs, the manifest; the orphaned `settings-notifications-*`
deleted). No file under `web/src/` changes: the empty diff is A18's
proof. On the docs site the note's copy AND all 36 pairs move pixels at
the landing (a before/after pair of the guides index goes to the record);
a UI review is the master's call.

## 11. What the brief was silent on, and this spec's decision

- The brief's "the seed step refused to wipe it" explains the grown demo,
  not the skips (1.3): the complete seed (R4) is the cure. Decided here:
  `report-large`'s subject (R4); the content address over source and
  build inputs (R6); the check run under the merge rule's exception
  (R10); the capture's own workflow (R14); the lane's local first refresh
  (R11).
- The brief's `DEMO_HOME` is `DOCS_SHOTS_HOME` (R3): `DEMO_*` names the
  owner's demo; the capture's scratch is another demo. The brief's
  "after the deploy" became "beside the deploy" (R14).
- The rounds' records (the shared worktree's `_work/briefs/`): `spec-review-add-docs-screenshots-ci.round{1-prereview-glm54,2-prereview-glm53}.md`; the greps: `fix1/40-fix-round1.md`, `fix1/50-folds-r2.md`.
