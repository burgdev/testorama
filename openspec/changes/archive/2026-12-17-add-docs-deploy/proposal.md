# Proposal: add-docs-deploy

<change type="add_micro" scope="ci-release">The docs site tracks `main`: a push to `main` deploys the docs built from that commit through a new `docs` workflow that runs the SAME `just docs build` chain as release.yml's `docs` job (one recipe, two callers; no justfile change); a stable release's own deploy stays as it is and wins by ordering; a pre-release never deploys</change>

## Why

A MICRO CHANGE under A13 (spec-as-list, no design, one lane that also
implements, one review, one landing). One config file, one doc, one delta.

THE OWNER'S WORDS (Dec 17), carried as typed:

> "I changed pages settings to workflow, test it .."

THE FACTS (read on 2026-12-17 before any edit; `40-facts-gh.log`):

- GitHub Pages is enabled on `burgdev/testorama`: `build_type: workflow`,
  HTTPS enforced, the `github-pages` environment exists.
- `https://burgdev.github.io/testorama/` answers HTTP 404, GitHub's "Site
  not found": the repository has **0 deployments** — no deploy has ever run.
- The only deploy job in the repository is release.yml's `docs` job:
  permissions `contents: read`, `pages: write`, `id-token: write`; the
  `github-pages` environment; `actions/upload-pages-artifact` and
  `actions/deploy-pages` by commit hash; gated
  `if: needs.ci.outputs.shape == 'stable'` ("prerelease cuts do not churn
  the public site"). The alpha (`v0.1.0-alpha.1`, release run 49678293718,
  green) never deployed. It has NO `actions/configure-pages` step.
- The README's Documentation link points at that address.
- The build chain already lives in ONE recipe: `just docs build` →
  `_docs-build` — `_docs-install`, `_docs-changelogs`, `_docs-schemas`,
  `_docs-api`, `_docs-api-gen`, `_docs-cli`, `_docs-screenshots-ensure`,
  `scripts/docs-versions-check.mjs`, the strict `pnpm run build`,
  `check-explorer-assets.mjs` — the chain `devtool docs build`,
  `just check docs`, `_ci-checks`, `_ci` and the release battery run.

THE RULING (the owner's, carried by the words above — the instruction
implies it): the docs site tracks `main` (edge docs, as the images do): a
push to `main` deploys the docs built from that commit; a stable release's
own deploy stays as it is (the same site, built from its tag, winning by
ordering); pre-releases still do not deploy.

## Spec delta (the ruling)

ONE `MODIFIED` delta, `ci-release` :: `Tag-triggered release automation`
(the requirement whose sentence "… and a docs deploy; pushes to main SHALL
update the edge image …" governs the docs deploy), through the rooted
assembler (`docs-deploy-logs/build-deltas.py`, not committed; a copy of the
hc-names lane's, re-rooted at `56cd3024`). Two spans, each on an anchor
asserted to occur exactly once, both pure additions — the previous sentence
stays whole because it is still true under the new law (a stable tag still
deploys; `main` still updates the edge image):

1. **ADD** the law after the requirement's paragraph: `main` deploys the
   docs (no path filter — the docs embed the CLI help and the API spec
   generated from the code); a manual dispatch re-deploys its ref; the one
   `just docs build` chain, so a red build never deploys; no deploy in
   flight is cancelled; a pre-release deploys no docs; a stable release's
   deploy stays as it is and wins by ordering.
2. **ADD** five scenarios: a push to `main` deploys; a red build never
   deploys; a deploy in flight is never cancelled; a pre-release deploys
   no docs; a stable release's deploy wins by ordering.

Previous letter 178 words → delta 558 words; replaced 0, lost 0 (the
assembler's rc is 0 only for a pure insertion). No other requirement
changes; the main spec is re-derived at the archive.

## What Changes

### 1. `.github/workflows/docs.yml` (new) — the job `docs`

- **Triggers**: `push` to `main` (no path filter) and `workflow_dispatch`.
- **Concurrency**: `group: pages`, `cancel-in-progress: false` — a deploy in
  flight is never cancelled; a new run waits.
- **Permissions**: exactly the release job's — `contents: read`,
  `pages: write`, `id-token: write` (job-scoped; the workflow's default is
  `contents: read`); `environment: github-pages` with
  `url: ${{ steps.deployment.outputs.page_url }}`; `timeout-minutes: 30`.
- **Steps**: checkout → setup-go → pnpm → node → install just → `just docs
  build` → `upload-pages-artifact` (`docs-site/build`) → `deploy-pages`.
  Every action by the full commit hash the repository already pins
  (checkout v7.0.1, setup-go v7.1.0, pnpm/action-setup v6.1.1, setup-node
  v7.2.0, upload-pages-artifact v5.0.0, deploy-pages v5.0.1 — each hash
  read back from the GitHub API); `persist-credentials: false`; caches off
  (the publishing workflows' zizmor cache-poisoning rule).

### 2. The reuse as built — no justfile change, no release.yml change

The brief's condition — "if the steps live only inline in `release.yml`,
move them into ONE just recipe" — does not hold: the chain is `_docs-build`
already, and `just docs build` is the release job's own build step. Both
workflows call that one recipe. The docs site's private install is the
chain's first step (`_docs-install`: on a fresh runner it runs the same
`pnpm install --frozen-lockfile` the release job's explicit step runs), so
the new job carries no inline install step: nothing is duplicated.
`release.yml` is untouched (its `docs` job diff is empty); its explicit
install step is a no-op ahead of the recipe's own check, left as it is.

### 3. `DEVELOPMENT.md`

The release section gains the `main`-push docs deploy beside the edge image
paragraph; the Pages setup item is marked done (2026-12-17). The README's
link already points at the site: unchanged.

## The proof (what can be proved locally) and the mutants

| Proof | Result |
| --- | --- |
| the workflow parses (`python yaml`); every step, pin and permission read back | `20-check-workflow.log` |
| the repository's workflow gate: `zizmor --pedantic --min-severity medium` (the pinned 1.32.0 of `just _sec-zizmor`) on the file and on the whole `.github/` | No findings (`20-check-workflow.log`). No `actionlint` in the repository or on this box; `dev lint` is the void-directive guard + golangci-lint and does not read workflows |
| the recipe the job calls, on a fresh clone (no `docs-site/node_modules`): `./devtool docs build` | cold run green by its artifacts (`10-…log`); `--json` re-run `ok: true`, `exit_code: 0`, 38.8 s warm, the tail carrying `docs-versions-check: OK`, `[SUCCESS] Generated static files in "build"`, `check-explorer-assets: OK` (`11-…log`); a plain `--quiet` run exits 0 (`13-…log`) — under `--json` the devtool's own process exits 0 by design, `ok` being the signal, so the exit code is read from the plain run |
| the release job still calls the same chain | `git diff 56cd3024 -- .github/workflows/release.yml` is empty |
| the delta through the rooted assembler | `--check --root` rc 0; 0 replaced, 0 lost (`31-deltas-check.log`) |
| M1 — a red build never deploys: the versions check drifted by hand (a stray dated artifact no registry code names) | `just docs build` reds at `docs-versions-check` (`FAILED … no registry entry (stale artifact)`), devtool exit code 1, and `build/index.html` keeps its mtime (`50-…log`, `51-…log`); the file removed, green again (`13-…log` is its re-run) |
| the memory the build needs | `docusaurus build` peaks at 3,155,766 KB RSS (~3.0 GiB), `gen:api` at 361,080 KB (`12-docs-node-peak-rss.log`) — hence `NODE_OPTIONS: --max-old-space-size=4096`, as ci.yaml's `ci-checks` sets where this chain runs on CI |

The gate inside the job is the existing docs gate, pinned already by the
three-tier ladder's "The docs cannot build" scenario; this change adds no
test of its own (a workflow has no unit pin in this repository — its pins
are the file's bytes, read by the code review).

## What the brief was silent on, and this lane's decision (for the review)

- **No `actions/configure-pages`**: the brief's facts name it, but
  release.yml's `docs` job has no such step and pins no hash for it. The
  new job mirrors the release job (upload + deploy); adding the step would
  invent a pin the repository does not carry, for an action Pages does not
  require once it is enabled.
- **`actions/setup-go` added** (the release job has none): `just docs build`
  runs `go build` (`_docs-cli` captures the CLI help from a freshly built
  binary). The repository's convention is the pinned setup-go in every job
  that runs Go; there is no `GOTOOLCHAIN` setting anywhere in the tree.
- **`NODE_OPTIONS: --max-old-space-size=4096`** (the release job has none):
  measured above; the proven CI home of the chain sets it.
- **The delta is an insertion, not a replacement**: the governing sentence
  stays whole (0 replaced, 0 lost); the law is the sentences after it.
- **The stable deploy's "wins by ordering"** is recorded as mechanics, not
  as a guarantee of a timing: the release's `docs` job runs after its CI,
  which cannot start before the push that carried the release commit.

## Returned to the queue (named, never dropped)

- release.yml's `docs` job sets up no Go and sets no `NODE_OPTIONS`, though
  it runs the same chain: it would lean on the runner's preinstalled Go and
  Node's default heap. A job that has never run; the two steps are the
  master's to fold (the new workflow's lines, verbatim) or to queue.
