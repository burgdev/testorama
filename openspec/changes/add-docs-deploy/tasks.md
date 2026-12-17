# Tasks: add-docs-deploy

THE LAWS: private clone at `~/.tmp-ci/docs-deploy` on branch `add-docs-deploy`
from `56cd3024ce3b092c304eeff0e8b88896fedbf688` (that commit is `main`'s tip
at the dispatch); the worktree READ-ONLY; logs under
`~/.tmp-ci/docs-deploy-logs/`; `TMPDIR=~/.tmp-ci`; no design; zero product
code; one heavy gate at a time (the box thermally throttling). The owner's
words are spec content, carried verbatim in the proposal.

## 1. The reads and the facts (before any edit)

- [x] 1.1 `release.yml`'s `docs` job read step by step, and the recipe it
  calls: `just docs build` → `_docs-build` (`_docs-install`,
  `_docs-changelogs`, `_docs-schemas`, `_docs-api`, `_docs-api-gen`,
  `_docs-cli`, `_docs-screenshots-ensure`, `scripts/docs-versions-check.mjs`,
  the strict `pnpm run build`, `check-explorer-assets.mjs`). The steps do
  NOT live only inline: the chain is one recipe already.
- [x] 1.2 The repository's workflow conventions read: pins by full commit
  hash, `persist-credentials: false`, top-level `permissions: contents:
  read` with the job's own block, caches off in publishing workflows
  (zizmor cache-poisoning), the pinned `actions/setup-go` in every job that
  runs Go, `workflow_dispatch` on the main-push workflows. No `GOTOOLCHAIN`
  setting anywhere in the tree; no `actionlint` in the repository or on the
  box — the workflow gate is `zizmor --pedantic` (`just _sec-zizmor`).
- [x] 1.3 The facts read from GitHub, not assumed (`40-facts-gh.log`):
  Pages `build_type: workflow`, HTTPS enforced, the `github-pages`
  environment, **0 deployments**, the site HTTP 404 "Site not found"; the
  alpha's release run green with its docs job gated off.
- [x] 1.4 The governing requirement found: `ci-release` ::
  `Tag-triggered release automation` ("… and a docs deploy; pushes to main
  SHALL update the edge image …").
- [x] 1.5 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).

## 2. The items

- [x] 2.1 `.github/workflows/docs.yml` (new): `push` to `main` (no path
  filter) + `workflow_dispatch`; `concurrency: group: pages,
  cancel-in-progress: false`; the job `docs` with the release job's three
  permissions, the `github-pages` environment and its `page_url`,
  `timeout-minutes: 30`, `NODE_OPTIONS: --max-old-space-size=4096`;
  checkout → setup-go → pnpm → node → install just → `just docs build` →
  `upload-pages-artifact` (`docs-site/build`) → `deploy-pages` (`id:
  deployment`); every action at the hash the repository already pins.
- [x] 2.2 The reuse: no justfile change, no `release.yml` change — both
  workflows call `just docs build`; the new job carries no inline install
  step (`_docs-install` is the chain's first step). `git diff 56cd3024 --
  .github/workflows/release.yml` is empty.
- [x] 2.3 `DEVELOPMENT.md`: the `main`-push docs deploy recorded beside the
  edge image paragraph; the Pages setup item marked done (2026-12-17).
- [x] 2.4 The delta through the rooted assembler
  (`docs-deploy-logs/build-deltas.py`, re-rooted at `56cd3024`): two pure
  insertions (the law; five scenarios), 178 → 558 words, 0 replaced,
  0 lost.

## 3. The gates (the log under `~/.tmp-ci/docs-deploy-logs/`)

- [x] 3.1 The workflow parses; zizmor 1.32.0 `--pedantic --min-severity
  medium`: no findings on the file, none on the whole `.github/`
  (`20-check-workflow.log`).
- [x] 3.2 The recipe the job calls, on the fresh clone: `./devtool docs
  build` green — `ok: true`, the tail's `docs-versions-check: OK`,
  `[SUCCESS] Generated static files in "build"`, `check-explorer-assets:
  OK` (`11-devtool-docs-build-json.log`); plain run exit code 0
  (`13-devtool-docs-build-exit.log`).
- [x] 3.3 M1, each red then restored: a stray dated artifact →
  `docs-versions-check: FAILED … no registry entry (stale artifact)`,
  devtool exit code 1, `build/index.html` untouched
  (`50-m1-versions-drift.log`, `51-m1-exit-code.log`).
- [x] 3.4 The assembler: `--check --root` rc 0; 0 replaced, 0 lost
  (`31-deltas-check.log`).
- [x] 3.5 `openspec validate add-docs-deploy --strict`
  (`60-validate.log`); the vocabulary gate (`61-vocabulary.log`);
  `./devtool typos` (`62-typos.log`).
- [ ] 3.6 On `main` after the landing: the first deploy — the landing's own
  push to `main` triggers the `docs` workflow (or the master dispatches it
  on `main`); the site answers 200 at `https://burgdev.github.io/testorama/`
  and the repository shows its first deployment.
