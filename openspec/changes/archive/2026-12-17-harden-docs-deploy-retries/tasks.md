# Tasks: harden-docs-deploy-retries

THE LAWS: private clone at `~/.tmp-ci/docs-retries` on branch
`harden-docs-deploy-retries` from `163d03b6f3f5f5a998c67e5b3b796b1e3cfbe8df`
(`main`'s tip at the dispatch, read back from `origin`); the worktree
READ-ONLY; logs under `~/.tmp-ci/docs-retries-logs/`; `TMPDIR=~/.tmp-ci`;
no design; zero product code; `dev lint` once, at the end. Workflows are
proven on `main` after the landing; locally: parse, zizmor, the two steps'
bodies under `bash -e`, the delta, validate, vocab, typos, lint.

## 1. The reads and the facts (before any edit)

- [x] 1.1 The action at the pinned sha read, not remembered: `action.yml`
  (`error_count` default `10` — "Maximum number of status report errors
  before cancelling a deployment"; `reporting_interval` default `5000`,
  milliseconds; `timeout` `600000`) and `dist/index.js` — `main` calls
  `deployment.create` once, which calls `getArtifactMetadata` once (a zero
  or double count throws at once); `error_count`/`reporting_interval` are
  read in `Deployment.check`, the status poll after a deployment exists.
- [x] 1.2 Every run of the `docs` workflow read through its logs and the
  jobs API (`05`–`14` logs): twelve runs, thirteen attempts, five runs
  failed (six attempts), seven deployed; one fetch per attempt, 0.25–0.53 s
  after the upload's finalize; the re-run's run lists both attempts'
  artifacts.
- [x] 1.3 The brief's correlation measured, not carried: the jobs API's
  upload-step times against each fetch moment (`10-upload-contention.py`,
  `12-contention.log`) — another run's shard upload within ±60 s beside all
  five listing failures AND four of the seven successes; every
  push-triggered run has its own same-sha `ci` run from the same second.
- [x] 1.4 The permissions read from GitHub's reference (the REST page's
  per-endpoint permission set: List workflow run artifacts → Actions read;
  Delete an artifact → Actions write; the workflow-syntax page's scope
  table: `write` includes `read`, unspecified scopes are `none`) and the
  repository's precedent (`build.yml` cleanup: `actions: write # artifact
  deletion`).
- [x] 1.5 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).

## 2. The items

- [x] 2.1 `.github/workflows/docs.yml`, item 1 (the fetch window): the step
  `Wait until this attempt's github-pages artifact is listed` between the
  upload (which gains `id: upload`) and the deploy — polls the run's
  listing until it is exactly this attempt's `artifact_id`, 61 polls five
  seconds apart (five minutes), one interval more, a clear `::error::`
  otherwise; the comment states the measured record and names load as the
  suspected cause. No `deploy-pages` input, no pin moved.
- [x] 2.2 `.github/workflows/docs.yml`, item 2 (the re-run): the step
  `Delete this run's stale github-pages artifact (a re-run's)` before the
  upload — lists the run's `github-pages` artifacts, DELETEs each by id
  through `gh api`, `GH_TOKEN: ${{ github.token }}`; fails closed.
- [x] 2.3 The permission ruling: `actions: write` added to the `docs` job
  with its reason (the DELETE needs write; the listing needs its read;
  `pages: write` includes neither).
- [x] 2.4 `DEVELOPMENT.md`, item 3: one paragraph after the `main`-push docs
  deploy paragraph — the wait's reason; the re-run note.
- [x] 2.5 The spec, item 4: `proposal.md` (this spec-as-list) and one
  `MODIFIED` delta, `ci-release` :: `Tag-triggered release automation`,
  carried whole with two declared insertions (the law; one scenario),
  through the rooted assembler (`build-deltas.py`, re-rooted at
  `163d03b6`, not committed): 555 → 726 words, 0 replaced, 0 lost.

## 3. The gates (the log under `~/.tmp-ci/docs-retries-logs/`)

- [x] 3.1 The two `run:` bodies, read from the parsed workflow and executed
  under the runner's `bash -e` against a stub `gh` and a stub `sleep`
  (`20-steps-harness.py`): 12 of 12 — the cleanup's five cases, the wait's
  seven (`21-steps-harness.log`, rc 0).
- [x] 3.2 The two listing expressions against the real API, GET only
  (`22-real-gh-listings.log`): both ids on the re-run's run, one on a lone
  run, the empty string on no match.
- [x] 3.3 The workflow parses; every step, pin and permission read back;
  `zizmor --pedantic --min-severity medium` (1.32.0) on the file and on the
  whole `.github/`: no findings (`31-check-workflow.log`); the whole-tree
  "50 ignored" is the base commit's own (`32-zizmor-baseline.log`). No
  `actionlint` in the repository or on this box.
- [x] 3.4 The assembler: `--check --root` rc 0; 0 replaced, 0 lost
  (`41-deltas-check.log`); the delta against the root's requirement: 0
  deletions, the two spans' 16 lines (`42-delta-vs-root.diff`).
- [x] 3.5 `openspec validate harden-docs-deploy-retries --strict`
  (`50-validate.log`); the vocabulary gate, `bash scripts/check-vocabulary.sh`
  (`51-vocabulary.log`); `./devtool typos` (`52-typos.log`).
- [x] 3.6 `./devtool lint`, once, at the end (`60-lint.log`): exit code 0 —
  the void-directive guard green over 1275 Go files, golangci-lint `0
  issues`, under compile slot 1 of 2.
- [ ] 3.7 On `main` after the landing: the landing's own push triggers the
  `docs` workflow — the wait step's line "artifact … is listed alone (poll
  N, plus one interval)" appears, the deploy reports success; the first
  re-run of a failed deploy (whenever one fails) finds one artifact.
