# Tasks: fix-docs-alpha-image-tags

Clone: `~/.tmp-ci/docs-alpha` (branch `docs-alpha`, base `c101c041`); worktree
READ-ONLY; logs under `~/.tmp-ci/docs-alpha-logs/`; private non-symlink
`docs-site/node_modules`; nothing under bare `/tmp`.

## 1. Image tags, docker run subcommands, and `Serve` ruling

- [x] 1.1 Item 1: grep `docs-site/`, `README.md`, and `examples/` for `:latest`
      and Testorama image references; replace `:latest` in
      `docs-site/docs/quick-start.md`, `docs-site/docs/self-hosting/install.md`,
      and `examples/config/volume-watch/docker-compose.yml` with
      `:v0.1.0-alpha.1`; pin untagged `ghcr.io/burgdev/testorama-srv` in
      `docs-site/docs/self-hosting/serverless.md` to `:v0.1.0-alpha.1`; add
      required `v` prefix to illustrative release tags in
      `docs-site/docs/self-hosting/upgrade.md`.
- [x] 1.2 Item 1b: append `serve` to `README.md`'s `docker run` command; verify
      every `docker run` and compose command across `README.md`,
      `docs-site/docs/`, and `examples/` against `Dockerfile`,
      `Dockerfile.srv`, and `docker/Dockerfile.ui` entrypoints; prove the
      corrected `README.md` run line live against `local/testorama-check:check`
      with the `chown` step on port 8998.
- [x] 1.3 Item 1c: inspect `openspec/specs/cli/spec.md`, `DEVELOPMENT.md`,
      `cmd/testorama`, `internal/commands/full.Serve`, and
      `internal/commands/full.Init`; rule that capitalized `testorama Serve` is
      accidental refactor drift from commit `04fc927b` (dispatches lowercase
      only; `testorama Serve` exits 2); keep all hand-written docs lowercase
      `testorama serve` and return the two Go string sites to the master as a
      non-doc follow-up.
- [x] 1.4 Item 2: add the one-sentence tag policy (true to
      `.github/workflows/release.yml` and `.github/workflows/docker.yml`)
      beside the first pull command in `quick-start.md`, `install.md`,
      `README.md`, and align `serverless.md`.

## 2. User-facing docs and README audit

- [x] 2.1 Item 3: read every user-facing page (`quick-start`, `install`,
      `self-hosting/*`, `send-results/*`, `developers/*`, `guides/*`,
      `reference/*`) against code, `just --list`, and workflows; fix stale
      suite counts (`quick-start.md`), prerelease binary notes
      (`quick-start.md`, `install.md`, `send-results/ci.md`), binary size
      (`install.md`, `send-results/cli.md`), pre-auth per-IP rate default
      (`configuration.md`, `troubleshooting.md`, `developers/mcp.md`),
      `TESTORAMA_CONFIG_DIR` default (`plugins.md`), `testo upload` git/version
      flags (`send-results/ci.md`), `examples/ci/gitlab-ci.yml` URL variable,
      `examples/config/volume-watch/docker-compose.yml` invalid `--config-dir`
      / bind / volume, and `examples/config/ui-{proxy,split}/docker-compose.yml`
      build contexts.
- [x] 2.2 Item 4: audit `README.md` end-to-end and fix broken logo path
      (`assets/brand/logo.svg`), `testo-client` command list, Go version and
      source build recipe (`Go 1.27.5+`, `just web build`), `upload` flags
      (`--api-url`, `--results-dir`), `docker run` subcommand (`serve`),
      install guide URL (`/self-hosting/install/`), and demo suite path
      (`examples/demo/tests/python`); verify every relative and docs link
      resolves.

## 3. Gates and clone commit

- [x] 3.1 Private install of `docs-site/node_modules` and `just _docs-build`
      green (including `docs-versions-check.mjs`, `check-explorer-assets.mjs`,
      and strict link checking).
- [x] 3.2 `bash scripts/check-vocabulary.sh`, `bash scripts/check-skill-links.sh`,
      `bash scripts/check-layout.sh`, `./devtool typos`, and
      `openspec validate fix-docs-alpha-image-tags --strict` all green.
- [x] 3.3 Commit by pathspec in `~/.tmp-ci/docs-alpha` as `tbxy-agent[bot]`
      and park for GLM review.
