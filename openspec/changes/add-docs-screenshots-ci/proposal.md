<change type="add" scope="docs, ci-release">The docs screenshots follow the web: a capture workflow of its own runs after every web-touching push to `main`, against a scratch demo the recipe builds and seeds completely; the freshness note is honest per kind and never fresh over an old pair; the workflow reds on a drifted selector or a missing entity and publishes its verdict as a check run; the three drifted selectors are re-pinned; the result lands as ONE pull request the master merges</change>

# Proposal: add-docs-screenshots-ci

## Why

The owner's words (Dec 19), verbatim:

> The guides page shows: "Screenshots: captured 2026-11-19 (1828cb1),
> older than the latest web changes — rerun just docs screenshots." And:
> "How do we make sure the docu is up to date?"

The screenshots ARE the docs' proof: every user-facing guide embeds a
light and a dark capture of the surface it describes. Today they age
silently, in three ways the master measured on the morning of 2026-12-19
(the log: `~/.tmp-ci/docs-shots-ci-logs/01-master-capture-1219.log`):

1. **The capture is by hand and shoots whatever demo runs.** 180
   commits landed under `web/src` since the committed capture
   (`1828cb1`, 2026-11-19); nobody reran the recipe. The rerun this
   morning rode the owner's grown demo (the seed's guard refused to
   wipe it): 26 of 36 pairs captured, THREE kinds (six shots) FAILED on
   selectors that no longer exist (`cases-table`, `board-menu`,
   `settings-nav-notifications` — the brief's "four" is this three),
   TWO kinds (four shots) SKIPPED for lack of the entity (`space`,
   `report-large`).
2. **A failed kind keeps its old pair under a re-stamped manifest.**
   The capture writes the manifest's date for the whole run; a kind
   whose selector timed out leaves its 2026-11-19 PNGs in place while
   the banner would say "fresh". The master reverted the partial
   capture; the dishonesty is structural, not accidental.
3. **The freshness compare itself is broken where the docs build.**
   `--ensure` compares the manifest's date with the last commit date
   under `web/src` (`git log -1 -- web/src`). The docs workflow checks
   out at depth 1, and on a shallow checkout that command answers the
   boundary commit's date for ANY path (`04-shallow-freshness-probe.txt`:
   a ledger commit that touches nothing under `web/src` reads as the
   last web change). A fresh capture would read STALE on the very next
   deploy. The banner is honest today only because the pairs ARE old.

And a fact the brief read otherwise: the skipped kinds are NOT a
consequence of the grown demo. The committed seed
(`web/scripts/demo-seed.sh`) creates no space, no dashboard, no report of
100+ results and no known defect (`02-seed-entity-gap.txt`): those
entities exist in the owner's demo because hands and imports put them
there. A fresh seed — in CI or anywhere — skips `space`, `report-large`,
`defect-detail`, `dashboard-board` and `board-edit` by construction, and
the 758-test report the `report-large` page shows is the team's IMPORTED
data, served in the public docs.

## What Changes

### 1. The capture in CI — a workflow of its own, `.github/workflows/docs-screenshots.yml` (R14; the shape ruled below)

`docs-screenshots` runs on every push to `main` that touches the
capture's inputs — the web's source (`web/src/`, `web/public/`,
`web/index.html`) and build inputs (`web/package.json`,
`web/pnpm-lock.yaml`, `web/pnpm-workspace.yaml`, `web/vite.config.ts`:
the vendored Allure report moves through the lockfile), the UI image
(`docker/Dockerfile.ui`, `docker/ui-init.sh`), the capture's own files
(`scripts/docs-screenshots.mjs`, `scripts/docs-shots.table.json`, the
two seeds, `examples/demo/tests/large/`, the justfile, the workflow,
the freshness note) — through GitHub's own `paths` filter, which fails
closed to run when it cannot diff; a dispatch always runs it. It shares
nothing with the docs deploy: no `needs`, and its own concurrency group
(`docs-screenshots`, never cancelled in progress), so a deploy never
queues behind a capture and the `docs.yml` collision with
`fix-docs-mobile-overflow` dissolves. The workflow builds the web and
the binary from the tree (`just _web-build`), installs chromium, runs
`just docs screenshots` (the recipe: a scratch demo of its own — a fresh
state directory, a FREE port; the owner's `.demo/` is never read — the
fresh and complete seed, the 36 shots, the manifest, `--ensure`, the
server stopped by its recorded pid), and exits non-zero when any shot
fails or is skipped, naming the kind, the selector or the entity. The
whole workflow file (actionlint and zizmor clean) is this proposal's
appendix; its head is the design's 7.1.

**The two shapes, their cost, and the recommendation (the owner rules).**
Every push to `main` triggers `ci` (Tier 3, ~185–190 billed minutes per
the ci-release spec's minutes economy) AND `docker` (the edge image, a
multi-arch build), `dogfood`, `security` and `docs` — each its own cost,
none measured here beyond `ci`.

| | (a) the job commits to `main` | (b) the job opens ONE pull request — RECOMMENDED |
| --- | --- | --- |
| the capture job | 12–18 minutes cold, caches off by the rule (the toolchain, a cold pnpm install, the web build, chromium, the seeds incl. the large suite, 36 shots) | the same |
| per refresh, beyond the job | one more push to `main`: a full Tier-3 `ci` (~185–190 billed minutes), an edge image rebuild on a PNG-only commit, `security`, `dogfood`, a second deploy | nothing until the master merges; the merge pays the push cost every landing pays, and a landing train (A15) carries it for free |
| the law | a commit on `main` with no pull request, no review and no committed-tree check (A17); the repo's first CI-job commit to `main` (the ledger commits are the master's, an agent) | the pipeline law's shape: a pull request per change; the master lands it on the heartbeat |
| the evidence | a binary diff buried in `main`'s history | the pull request: the per-kind table, the manifest, the run link (ids and relative times render in most pairs, so a PNG diff alone is not a pixel verdict) |
| the honesty window | fresh about 15 minutes after the landing | honestly stale (the per-kind note) until the heartbeat merges it (A2: at most about an hour) |
| the token | the run's token pushes to `main` only if no protection requires a pull request (not readable by the integration: 403); else an App installation token — a new secret, none exists today | the run's own token (`contents`, `pull-requests`, `checks`: write); no secret. GitHub: a pull request a workflow opens with `GITHUB_TOKEN` creates `pull_request` runs that AWAIT APPROVAL — so the job publishes its own verdict as one check run on the head, and the five `pull_request` workflows gain `paths-ignore` for the refresh's paths: no run awaits approval |

(b) is recommended: lawful, reviewable, no costlier than a push per
refresh and a push saved whenever the merge rides a landing train (A15),
and secret-free. (a) buys a quarter of an hour of freshness at the price
of a law and a push's CI.

**R-D1, as the master ruled it (the owner confirms at round 2):** the
job publishes its own verdict as a check run on the refresh pull
request's head (`checks: write`; `docs screenshots capture`; the head is
the refresh commit's sha — on red, the open pull request's current head,
so its green turns red); the five `pull_request` workflows (`build`,
`ci`, `docker`, `dogfood`, `security`) gain `paths-ignore` for
`docs-site/static/screenshots/**` alone (the PNGs and the manifest;
never the shot table, which is code and must run CI; nothing else may
ride that pull request), so no run awaits approval; and the master's merge rule gains
its one documented exception: a workflow with NO run because its paths
are ignored reads as skipped (the master ledgered it). Shape (b) stands.

### 2. The red gate and the honest per-kind note

- **The gate**: the capture exits non-zero when any shot FAILS or is
  SKIPPED, naming the kind and the selector or the entity; the manifest
  is still written (the honest record), no pair moves, the pull request
  is not updated, a failure check run lands on the open pull request's
  head and its body carries the red run and the kinds. The verdict is a
  function of the manifest alone (`--gate <manifest.json>`), so the pin
  runs without a browser. The docs can never silently age again.
- **The manifest is per kind** (`schema: 2`): every kind carries
  `captured` (both themes written by this run), `failed` (the previous
  pair, if any, stays with ITS own date), `skipped` (the entity was
  absent), `old` (not attempted by this run; carried from the previous
  manifest with its own date) or `placeholder` (no pair exists), plus
  the last error; the flat per-file `shots` list stays for the log. A
  kind the table no longer names owns no pair: the capture deletes the
  orphaned pair before it writes.
- **The web verdict by content address, not by date**: the manifest
  records `webHash` — the sha256 of `git ls-tree -r HEAD -- web/src
  web/public web/index.html web/package.json web/pnpm-lock.yaml
  web/pnpm-workspace.yaml web/vite.config.ts` at the capture's commit —
  and `--ensure` compares it with the build's own listing: equal →
  fresh, different → stale, git absent → unknown. It needs no history
  and reads the same on a depth-1 checkout (the probe: the listing's
  hash is identical in a full and a shallow clone; the date compare is
  not). The build inputs are in the key AND the trigger (D2).
- **The note** (`FreshnessNote`) says "N of T kinds captured <date>
  (<sha7>)", then the web verdict, then "; K older — named, with their
  dates; M without a capture — named" (T the table's size, 18 today),
  and never fresh while one kind is old or without a pair, never stale
  while the web source equals the capture's. A v1 manifest (today's)
  reads as 18 kinds `old` at its date — the landing's banner equals
  today's, honestly.

### 3. The three drifted selectors (read under `web/src`; `03-selector-presence.txt`)

| kind | the old `ready` | what happened | the new pin |
| --- | --- | --- | --- |
| `cases-list` | `[data-testid="cases-table"]` | the table became a virtualized LIST on 2026-11-21 (`7d84184c`) | `ready: [data-testid="cases-list"]` — `CasesView.vue`'s list container (the populated list; the alt and the page's caption re-read against the captured surface) |
| `board-edit` | `[data-testid="board-menu"]` | the menu became the builder's sticky edit bar on 2026-12-03 (`324635b5`) | `ready: [data-testid="builder-editbar"]`, `clicks: ["builder-settings"]` — the bar, then the dashboard settings pane it opens (`DashboardBuilder.vue`) |
| `settings-notifications` | `[data-testid="settings-nav-notifications"]` | the surface MOVED: notifications left Settings for Preferences on 2026-11-22 (`01082288`; `SettingsView.vue`'s `PREFERENCES_REDIRECT` sends `?section=notifications` to `/preferences/notifications`); nothing is retired | RENAMED `preferences-notifications`: `route: /preferences/notifications`, `ready: [data-testid="notif-create-open"]`, `clicks: ["notif-create-open"]` (the Subscribe form: event, channel, scope, recipient, predicate, digest); `notifications.md`'s embed and its sentence "The settings page (Notifications)" follow; the orphaned `settings-notifications-{light,dark}.png` is deleted at the landing and by every capture |

Nothing is retired: every surface exists; one moved and is re-routed
under its product's name. **The pin that reds on drift**: (i) the
capture workflow itself (item 2); (ii) a cheap static check in the unit
tier — a devtool pin (`cmd/devtool`, Tier 1, no browser) reading the shot
table (now DATA: `scripts/docs-shots.table.json`, read by the capture,
the registry and the pin) and walking `web/src`: every id a `ready`
selector or a click names must exist literally, or through a dynamic
test id whose prefix matches and whose key that file lists (the rule
that reds `settings-nav-notifications`: its prefix is dynamic and its
key left the file). Green on today's table; red on the three above;
the named mutant drops the key rule and the notifications case greens.
The same pin reads the workflow's `paths` and reds when a glob of the
set is dropped.

### 4. The complete seed and the seed's refusal

- `web/scripts/docs-seed.sh <base>` (new, after `demo-seed.sh`): a
  space (`POST /api/v1/admin/spaces`, name Testing → slug `testing`)
  with the demo's projects assigned by id; the Trends board from the
  template; the deterministic large suite
  (`examples/demo/tests/large/generate.mjs --seed 42`, uploaded by the
  binary's own `watch --once` to `examples-large`); a known defect with
  occurrences (a suggestion confirmed when the queue holds one, polled
  and bounded; else `POST …/defects`). Every step asserts its own fact
  and the script is idempotent. `report-large` then discovers the
  biggest finished run of 100+ results across the projects — the
  generated 360+-test suite, reproducible and not the team's imported
  data; the page's "758 tests" sentence follows.
- The capture's `discover` keeps "nothing pinned": the space, the run,
  the case, the defect and the board are read from the live API; only
  the large suite's seed is fixed (42).
- **The refusal** (`demo-seed.sh`'s guard and `_demo-clean`'s) stays:
  it protects real data. In CI and under the recipe the directory is
  the run's own and fresh, so it cannot fire. The message gains ONE
  sentence naming the two lawful ways — `just docs screenshots`, which
  shoots a scratch demo of its own (a fresh state directory, a free
  port), or `DEMO_FORCE=1` once the operator has decided the data is
  disposable — and `DEVELOPMENT.md` carries the same sentence in its
  demo section. A devtool pin reads all three as text.

### 5. The first refresh — the lane's own local run (R-D5)

The implementation runs `just docs screenshots` ONCE locally before the
first CI run (a fresh `DOCS_SHOTS_HOME`, the lane's own
`DOCS_SHOTS_PORT`, the compile slot, the web build by the recipe's
steps): the seed, the recipe and the re-pinned selectors are exercised
end to end, the exit code, the manifest and the per-kind log go to the
record, and the 36 pairs and the manifest it captures are in the tree
at the landing (every kind re-captured;
`preferences-notifications-{light,dark}.png` in place of
`settings-notifications-*`). The notifications guide shows its new pair
from the landing — no placeholder window. The change's own push touches
the workflow, so the first CI run re-captures the same web source and
opens a pull request the master merges or closes; the note reads fresh
either way. The fallback covers runner reasons only.

### 6. The docs delta

- `openspec/specs/docs/spec.md`: RENAMED `The captures are generated,
  never committed` → `The captures are generated from the tree and
  committed as a refresh` (the captures ARE committed since `ccb9f9b6`;
  the letter's name was false) and MODIFIED under the new name: the
  path, the recipe's shape, the follow-the-web law (the workflow of its
  own), the complete seed, the table as data, the two pins, the orphaned
  pair, the refusal's two ways, the local first refresh; four scenarios.
  MODIFIED `Honest placeholders and freshness`: the per-kind manifest,
  the content address over source and build inputs, the note's law (the
  verdict before the lists), the date compare retired; the root's
  date-bound "Stale captures" scenario removed (F3, a declared span) and
  four scenarios written in its place. MODIFIED `Generated screenshot
  pairs on guide pages`: one span — the retired Zensical
  `#only-light`/`#only-dark` mechanism and "the live demo" replaced by
  the `<Shot/>` component and the recipe's demo.
- `openspec/specs/ci-release/spec.md`: MODIFIED `Tag-triggered release
  automation` (the docs deploy's letter): the `docs-screenshots`
  workflow — the path set, its own group, the scratch demo, the red
  gate, the one pull request, the check run, the five workflows'
  `paths-ignore` and the merge rule's exception — and six scenarios.
- `DEVELOPMENT.md`: a "The docs screenshots" subsection under
  Maintainer workflows — the recipe's scratch demo, the workflow, the
  pull request and its check run, the note, the two lawful ways of the
  refusal.

## Capabilities

- `docs` (delta, `specs/docs/spec.md`): one RENAMED requirement and
  three MODIFIED, cut from `main` at `ffdb38b2` with declared spans
  (`build-deltas.py` under the lane's logs dir: 101 → 109, 88 → 837 and
  71 → 552 words; 31 replaced words, all declared (17 truth
  corrections, 14 the removed date-bound scenario); 0 lost; `--check
  --root` rc 0).
- `ci-release` (delta, `specs/ci-release/spec.md`): one MODIFIED
  requirement, two pure insertions (726 → 1488 words; 0 replaced, 0
  lost).
- No file under `web/src/` changes (A18: the proof is the empty diff
  under `web/src`; the code review alone). The 36 pairs under
  `docs-site/static/screenshots/` come from the lane's local run (5)
  and move pixels on the docs site at the landing — the master rules on
  the UI review.

## What the owner rules (round 2 confirms; the master's rulings written as ruled)

1. **The shape**: (b), one standing pull request — agree.
2. **The refresh pull request's runs** (R-D1): the capture's check run
   is the green; the five `pull_request` workflows' `paths-ignore` for
   `docs-site/static/screenshots/**` alone — never the shot
   table, which is code and must run CI (a HAND edit of the table keeps every
   workflow, the static pin included; the job's commit stages the
   screenshots directory alone, so the ignore set needs only that
   directory); the merge rule's documented exception (an absent run by
   ignored paths reads as skipped). Named, not built: approving the
   runs (≈ the push cost of (a) per refresh) or an App token (the same
   runs plus a secret).
3. **The trigger's path set**: the web's source and build inputs, the
   two exact capture files (D2, F4); keep or drop the two docker files
   and `FreshnessNote.tsx` (no-op triggers).
4. **`report-large` shows the generated suite** (seed 42, 360+ tests)
   in place of the imported 758-test report — agree.
5. **The freshness key**: the three web source paths plus the four
   build inputs (D2); `internal/` outside — the trade-off named.
6. **Where the capture lives**: its own workflow (R-D3, as ruled).
7. **One local run of the recipe in the implementation pass** (R-D5,
   as ruled): the first refresh's pairs come from it.
8. **A18**: the note's copy and all 36 pairs move pixels on the docs
   site at the landing; the notifications guide shows its new pair from
   the landing (no placeholder window under R-D5 — F7's window arises
   only if the owner returns R-D5).

## Returned to the queue (named, never dropped)

- Promoting the space, the board and the known defect into
  `demo-seed.sh` for the human reader (and the large suite into its own
  project there): a second seed is the right shape for THIS change — the
  human seed is the fixture the journeys and the sweeps read, the
  guard's standard footprint is 8 MB, and inside `demo` the large run
  would win `report-summary`'s palette score (12 against 9.5) — not a
  ruling for ever.
- A byte-stable capture (fixed ids and times in the seed) so a refresh
  pull request's PNG diff is a pixel verdict (D4).
- An App token for pull-request checks (D1): the same five runs
  unapproved — the push cost of (a) per refresh — plus an App key secret
  and a pinned `create-github-app-token` action.
- The per-figure capture date (a small "captured <date>" chip on an old
  pair's figure) — a pixel on the docs site; its own change.
- `DEMO_HOME` threaded through every demo recipe (`_demo-stop`,
  `_demo-clean`, `_demo-live`, the examples): the capture's scratch is
  self-contained instead (the journey precedent); the knob stays the
  capture's own (`DOCS_SHOTS_HOME`, kept when set, else the run's temp).

## Appendix: the workflow (the validated sketch, verbatim)

The whole file passes `actionlint -shellcheck='' -pyflakes=''` and
`zizmor --pedantic --min-severity medium` (`fix1/40-fix-round1.md`); the
five `pull_request` workflows with their `paths-ignore` blocks
(`fix1/pr-ignore/`) pass both as well.

```yaml
# Docs screenshots (openspec add-docs-screenshots-ci) — the capture follows
# the web. Its OWN workflow, beside the docs deploy (`docs.yml`): nothing in
# the capture reads the deploy, and the deploy must never queue behind a
# capture (a workflow-level concurrency group holds the whole run — `docs.yml`
# is one member of `pages`; this file is one member of `docs-screenshots`).
#
# On a push to `main` it runs only when the push touched the capture's
# inputs (the `paths` set below — ONE place; GitHub's own filter, which
# fails closed to run when it cannot diff); a manual dispatch always runs it
# — the by-hand refresh. The job builds the web and the binary from the tree,
# serves a scratch demo of its own (a fresh state directory, a free port; the
# owner's `.demo/` is never read), seeds it fresh and complete, captures both
# themes, and FAILS when any shot fails or is skipped, naming the kind, the
# selector or the entity — the docs can never silently age again. On green it
# commits the pairs and the manifest on ONE branch and opens or updates ONE
# pull request the master lands on the heartbeat; it publishes its own
# verdict as a check run on that pull request's head (the five
# `pull_request` workflows ignore the refresh's paths, so none of them runs
# there: no run awaits approval).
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

# One capture at a time, never cancelled in progress: a second push waits
# (queued) and then captures its own commit over the same branch.
concurrency:
  group: docs-screenshots
  cancel-in-progress: false

permissions:
  contents: read

jobs:
  screenshots:
    name: docs screenshots
    runs-on: ubuntu-latest
    # Caches are off (the deploy workflow's rule for a job that writes to the
    # repository): the Go modules compile and the web installs cold, and the
    # capture is 36 shots over two themes after the web build — 12–18 minutes
    # cold on a 2-vCPU runner. 45m bounds the cold install, the build, the
    # seeds, the capture and the publish.
    timeout-minutes: 45
    permissions:
      contents: write # the branch docs/screenshots-refresh (never main)
      pull-requests: write # the one refresh pull request
      checks: write # the capture's own verdict as a check run on the head
    defaults:
      run:
        shell: bash
    env:
      # The web build's vue-tsc peak (~3.15 GiB RSS) and two vitest workers,
      # as ci.yaml's web job gives them.
      NODE_OPTIONS: '--max-old-space-size=4096'
      TESTORAMA_WEB_WORKERS: '2'
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: '1.27.5'
          # as the deploy job: no cache a PR run could touch
          cache: false
      - uses: pnpm/action-setup@73e46992e05b19abd31f2f3c20e0e7370d762115 # v6.1.1
        with:
          version: 10.28.2
          run_install: false
      - uses: actions/setup-node@8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce # v7.2.0
        with:
          node-version: '24'
          package-manager-cache: false
      - name: Install just
        run: >-
          curl -fsSL
          https://github.com/casey/just/releases/download/1.59.0/just-1.59.0-x86_64-unknown-linux-musl.tar.gz
          | sudo tar xz -C /usr/local/bin just
      - name: Install the web's dependencies and chromium
        run: |
          just web install
          cd web && pnpm exec playwright install --with-deps chromium
      # THE RED GATE: the recipe builds the web and the binary from the tree,
      # serves a scratch demo of its own, seeds it fresh and complete,
      # captures both themes and writes the manifest and the registry; it
      # exits non-zero when any shot fails or is skipped, naming the kind, the
      # selector or the entity (the manifest is written on every path).
      - name: Capture (the scratch demo, the complete seed, 36 shots)
        id: capture
        timeout-minutes: 30
        run: just docs screenshots
      # Every green capture pushes: the manifest's capturedAt, commit and
      # webHash move by construction, so a web change that moves no pixel
      # still publishes its webHash (the note reads fresh again).
      - name: Commit the pairs on docs/screenshots-refresh
        id: commit
        if: steps.capture.outcome == 'success'
        env:
          GH_TOKEN: ${{ github.token }}
          WEB_SHA: ${{ github.sha }}
        run: |
          git config credential.helper '!gh auth git-credential'
          git config user.name 'github-actions[bot]'
          git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
          git checkout -B docs/screenshots-refresh
          git add docs-site/static/screenshots
          git commit -m "Refresh the docs screenshots (web ${WEB_SHA:0:7})"
          # THE LEASE IS BOUND TO THE LIVE REMOTE VALUE: the single-ref checkout
          # maps no refspec for the refresh branch, so a bare --force-with-lease
          # compares the remote against an empty expectation and is REJECTED from
          # the second capture on (stale info). The expected sha is read with
          # ls-remote (the credential helper covers it); empty means the branch
          # must not exist. A branch moved meanwhile (a human's force-push) is
          # still refused.
          expected=$(git ls-remote origin refs/heads/docs/screenshots-refresh | cut -f1)
          git push "--force-with-lease=refs/heads/docs/screenshots-refresh:${expected}" origin docs/screenshots-refresh
          echo "refresh_sha=$(git rev-parse HEAD)" >> "$GITHUB_OUTPUT"
      - name: Open or update the one refresh pull request
        id: pr
        if: steps.capture.outcome == 'success'
        env:
          GH_TOKEN: ${{ github.token }}
          RUN_URL: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
          WEB_SHA: ${{ github.sha }}
        run: |
          body="${RUNNER_TEMP}/pr-body.md"
          {
            echo "The docs screenshots refreshed from \`main\` at \`${WEB_SHA:0:7}\` — the web source the demo was built from."
            echo
            node scripts/docs-screenshots.mjs --pr-body
            echo
            echo "Last capture run: green — ${RUN_URL}"
            echo
            echo 'The verdict is the `docs screenshots capture` check run on this head; the pull-request workflows ignore the refresh paths by design and run nowhere here. Only `docs-site/static/screenshots/` rides this pull request. Merge on the heartbeat; the landing runs the strict docs build on the merged tree.'
          } > "${body}"
          title="Refresh the docs screenshots (web ${WEB_SHA:0:7})"
          if pr=$(gh pr view docs/screenshots-refresh --json number --jq .number 2>/dev/null) && [ -n "${pr}" ]; then
            gh pr edit "${pr}" --title "${title}" --body-file "${body}"
          else
            gh pr create --base main --head docs/screenshots-refresh --title "${title}" --body-file "${body}" --label type:docs --label INTERNAL
          fi
      # THE VERDICT: one check run on the head the master reads — the refresh
      # commit's sha when the push landed (never github.sha, which is main's
      # pushed commit); else the open pull request's current head (its green
      # turns red: the merge is blocked over a newer red), else main's pushed
      # commit. THE CONCLUSION FOLLOWS THE JOB'S TRUE OUTCOME: success only
      # when the capture, the push and the pull-request step all succeeded —
      # never a success on a stale pull-request head while the job is red (a
      # rejected push, a failed edit). The token never rides a URL; the body
      # is a file.
      - name: Publish the verdict as a check run
        if: always() && steps.capture.outcome != 'skipped'
        env:
          GH_TOKEN: ${{ github.token }}
          RUN_URL: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
          CAPTURE: ${{ steps.capture.outcome }}
          COMMIT: ${{ steps.commit.outcome }}
          PR: ${{ steps.pr.outcome }}
          REFRESH_SHA: ${{ steps.commit.outputs.refresh_sha }}
          MAIN_SHA: ${{ github.sha }}
        run: |
          sha="${REFRESH_SHA}"
          if [ -z "${sha}" ]; then
            sha=$(gh pr view docs/screenshots-refresh --json headRefOid --jq .headRefOid 2>/dev/null || true)
          fi
          if [ -z "${sha}" ]; then sha="${MAIN_SHA}"; fi
          if [ "${CAPTURE}" = success ] && [ "${COMMIT}" = success ] && [ "${PR}" = success ]; then conclusion=success; else conclusion=failure; fi
          body="${RUNNER_TEMP}/check-run.json"
          jq -n --arg sha "${sha}" --arg conclusion "${conclusion}" --arg url "${RUN_URL}" \
            '{name: "docs screenshots capture", head_sha: $sha, status: "completed", conclusion: $conclusion, details_url: $url}' > "${body}"
          gh api --method POST "repos/${GITHUB_REPOSITORY}/check-runs" --input "${body}"
      # A red capture names its kinds in the OPEN pull request's body, where
      # the merge would happen; no pair moves (the commit step never ran).
      - name: A red capture names the kinds on the open pull request
        if: failure() && steps.capture.outcome == 'failure'
        env:
          GH_TOKEN: ${{ github.token }}
          RUN_URL: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
        run: |
          pr=$(gh pr view docs/screenshots-refresh --json number --jq .number 2>/dev/null || true)
          if [ -z "${pr}" ]; then echo "no open refresh pull request to annotate"; exit 0; fi
          red=$(node scripts/docs-screenshots.mjs --red-lines || echo 'the capture wrote no manifest')
          gh pr edit "${pr}" --body "$(printf 'Last capture run: RED — %s\n%s\n\n(the pairs on this branch are the last green capture; do not merge over a newer red)' "${RUN_URL}" "${red}")"
```
