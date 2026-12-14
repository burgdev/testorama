# Proposal: fix-docs-alpha-image-tags

<change type="fix-docs" scope="docs, examples, README">Alpha image tags, docker run subcommand, and user-facing docs audit</change>

## Why

The repository is public and preparing its first prerelease (`v0.1.0-alpha.1`).
Per `.github/workflows/release.yml`, a prerelease tag (`vX.Y.Z-alpha.N`,
`-beta.N`, `-rc.N`) publishes its exact container tag only (`ghcr.io/burgdev/testorama:v0.1.0-alpha.1`,
`testorama-srv`, `testorama-ui`) with no `X.Y` or `:latest` promotion and no
GitHub Release object; `.github/workflows/docker.yml` updates `:edge` from
`main` only when a merged PR carries `BUILD:docker` (or via manual
`workflow_dispatch` with `add_edge=true`).

Before this change:

- `docs-site/docs/quick-start.md`, `docs-site/docs/self-hosting/install.md`,
  and `examples/config/volume-watch/docker-compose.yml` (embedded into
  `docs-site/docs/send-results/volume.md`) instructed users to pull
  `ghcr.io/burgdev/testorama:latest`, which does not exist on alpha day, and
  `docs-site/docs/self-hosting/serverless.md` showed an untagged
  `ghcr.io/burgdev/testorama-srv` (implicit `:latest`).
- `README.md`'s Docker run command ended at the image name without `serve`;
  because `Dockerfile`'s entrypoint is `/usr/local/bin/testorama` with
  `Cmd=null`, copying it printed usage and exited 2.
- A full audit of every user-facing docs page and `README.md` against the
  tip's binary, config loader, workflows, and `justfile` surfaced additional
  broken commands, stale defaults, missing `v`-prefixed tags, broken compose
  build contexts, and broken relative/docs links.

One `ADDED` delta in `specs/docs/spec.md` codifies the image-tag and runnable
example honesty law for user-facing docs (disjoint from `fix-ci-gates-alpha`;
zero lost words on archive; passes `openspec validate --strict`).

## What Changes

Spec-as-list (doc-only lane; Go product code untouched).

### Item 1: Replace `:latest` (and untagged / missing-`v` Testorama image tags)

- `docs-site/docs/quick-start.md`: `ghcr.io/burgdev/testorama:latest serve` ->
  `ghcr.io/burgdev/testorama:v0.1.0-alpha.1 serve`.
- `docs-site/docs/self-hosting/install.md`: `ghcr.io/burgdev/testorama:latest serve` ->
  `ghcr.io/burgdev/testorama:v0.1.0-alpha.1 serve`.
- `examples/config/volume-watch/docker-compose.yml` (embedded into
  `docs-site/docs/send-results/volume.md`): `image: ghcr.io/burgdev/testorama:latest` ->
  `image: ghcr.io/burgdev/testorama:v0.1.0-alpha.1`.
- `docs-site/docs/self-hosting/serverless.md`: untagged `# or: ghcr.io/burgdev/testorama-srv` ->
  `# or: ghcr.io/burgdev/testorama-srv:v0.1.0-alpha.1`.
- `docs-site/docs/self-hosting/upgrade.md`: illustrative `:1.9.0` / `testorama:1.8.0`
  (missing the `v` prefix; `release.yml` publishes `vX.Y.Z` raw tags and `X.Y`
  promotions, never bare `X.Y.Z`) -> `:v1.9.0` and `ghcr.io/burgdev/testorama:v1.8.0`.

### Item 1b: Every `docker run` and compose service names the required subcommand

- `README.md`: appended `serve` to `docker run ... ghcr.io/burgdev/testorama:v0.1.0-alpha.1`
  and noted that the entrypoint is the bare binary so `serve` is required.
- Audited every `docker run` and compose command across `README.md`,
  `docs-site/docs/`, and `examples/` against the three Dockerfiles' entrypoints:
  - `Dockerfile` (`testorama`): `Entrypoint=["/usr/local/bin/testorama"]`, `Cmd=null` -> `serve` required; present on every remaining `docker run` (`quick-start.md`, `install.md`, `upgrade.md`) and compose file (`zitadel-postgres`, `ui-proxy`, `ui-split`, `volume-watch`).
  - `Dockerfile.srv` (`testorama-srv`): `Entrypoint=["/usr/local/bin/testo-server"]`, `Cmd=null`; `cmd/testorama-srv` defaults no-arg invocation to `serve` and accepts `jobs` for maintenance.
  - `docker/Dockerfile.ui` (`testorama-ui`): stock nginx entrypoint (`Cmd=["nginx","-g","daemon off;"]`); no subcommand needed.
- Verified live against `local/testorama-check:check` on loopback port 8998
  with the one-time `alpine:3 chown -R 65532:65532 /data` step: `/healthz` 200,
  `/readyz` 200, `/api/v1/health` 200, `/api/v1/projects` 200, `/` 200 with
  `<title>Testorama</title>`, embedded SPA bundle, and `Content-Security-Policy`.

### Item 1c: Ruling on capitalized `testorama Serve`

- **Ruling**: Accidental refactor drift from commit `04fc927b` (when `serve`
  was exported as `internal/commands/full.Serve`), NOT house style and NOT a
  hidden alias. `cmd/testorama.main` dispatches lowercase `serve` only
  (`testorama Serve` exits 2 with `unknown subcommand "Serve"`, verified
  against `local/testorama-check:check`). Every other `SubUsage` call across
  `internal/commands/` (36 of 37) plus `cmd/testorama-srv.serve`,
  `cmd/testorama.usageText`, `openspec/specs/cli/spec.md`, and
  `DEVELOPMENT.md` uses lowercase; zero tests assert `"Serve"`.
- **Docs action**: All hand-written docs and `README.md` stay consistently
  lowercase (`testorama serve`) so copy-pasted commands execute cleanly.
- **Returned Go follow-up (outside this doc-only zone)**: Two Go files carry
  stale capitalized string/comment literals that also feed the auto-generated
  CLI reference (`docs-site/.generated/docs-cli/cli.md` via `testorama serve -h`):
  `internal/commands/full.Serve` (`NewFlagSet("Serve", ...)` and both
  `SubUsage` strings) and `internal/commands/full.Init` (`restart \`Serve\``,
  `Serve prints`, `ui.Bold("testorama Serve")`). Returned to the master as a
  trivial Go message-string follow-up.

### Item 2: Tag policy sentence beside the first pull command

Added one workflow-true sentence beside the first pull command in
`docs-site/docs/quick-start.md`, `docs-site/docs/self-hosting/install.md`,
`README.md`, and aligned `docs-site/docs/self-hosting/serverless.md`:

> **Tag policy:** prereleases (`vX.Y.Z-alpha.N`, `-beta.N`, `-rc.N`) publish
> their exact tag only; `:edge` updates from `main` after a
> `BUILD:docker`-labeled merge (or a manual `add_edge` workflow run);
> `:latest` and `X.Y` are published from the first stable `vX.Y.Z` release.

### Item 3: Full user-facing docs audit fixes

- `docs-site/docs/quick-start.md`: noted prerelease binary delivery beside the
  releases-page link; updated example pytest suite counts from stale 16-item
  output to actual tip output (21 items: `4 failed, 15 passed, 1 skipped, 1 error`,
  Testorama `passed=15 failed=3 broken=2 skipped=1 total=21`, `63 files`,
  `artifacts=2`), verified live with `testorama run` against `local/testorama-check:check`.
- `docs-site/docs/self-hosting/install.md`: noted prerelease artifact delivery
  beside releases-page link; updated stripped binary size `~56 MB` -> `~67 MB`.
- `docs-site/docs/self-hosting/configuration.md`,
  `docs-site/docs/self-hosting/troubleshooting.md`,
  `docs-site/docs/developers/mcp.md`: updated stale pre-auth per-IP rate cap
  default from `120/min` (`60` MCP calls) to `600/min` (`300` MCP calls) per
  `internal/auth.DefaultIPPerMin`.
- `docs-site/docs/self-hosting/plugins.md`: corrected `TESTORAMA_CONFIG_DIR`
  default from `/etc/testorama` to unset by default (per `internal/config.Config.ConfigDir`).
- `docs-site/docs/send-results/cli.md`: updated fat binary size `~56 MB` -> `~67 MB`.
- `docs-site/docs/send-results/ci.md`: scoped git-context capture,
  `--no-git-props`, `--milestone`, and `--version` to `testo upload` (proven:
  `testorama run --milestone`, `run --no-git-props`, and `watch --milestone`
  all exit 2 `unknown flag`); updated example command to `testo upload`; noted
  prerelease workflow-run binary download beside releases-page link.
- `examples/ci/gitlab-ci.yml` (embedded in `send-results/ci.md`): replaced
  undefined `$TESTORAMA_URL` in the fallback job with
  `"https://testorama.example.com"` matching the `run` job above it.
- `examples/config/volume-watch/docker-compose.yml` (embedded in
  `send-results/volume.md`): replaced `:latest` with `:v0.1.0-alpha.1`;
  replaced nonexistent `serve --config-dir /etc/testorama` (exits 2) with
  `command: serve` + `TESTORAMA_CONFIG_DIR: /etc/testorama`; added
  `TESTORAMA_ADDR: 0.0.0.0:8080`, `TESTORAMA_AUTH_INSECURE_BIND: "1"`,
  loopback port bind `127.0.0.1:8080:8080`, and `testorama-data:/data` with
  one-shot `volume-perms` chown matching the sibling compose stacks.
- `examples/config/ui-proxy/docker-compose.yml` (embedded in
  `self-hosting/reverse-proxy.md`) and
  `examples/config/ui-split/docker-compose.yml`: fixed broken build context
  `../..` (points to `examples/`) -> `../../..` (repo root).
- Verified untouched items (reason recorded): generated reference wrappers
  (`docs-site/docs/reference/{cli,config,plugins}.md`) are pinned by drift
  gates and must not be hand-edited; all `just` recipe names cited across the
  handbook (`just build`, `just web build`, `just audit-frontend`,
  `just demo serve`, and all recipes in `developers/test-strategy.md`) exist in
  `just --list` / `justfile`; `docs-site/src/pages/index.tsx` hero screenshot
  alt text describes the committed capture and stays untouched (zero UI pixels
  moved).

### Item 4: `README.md` audit fixes

- Logo `src`: broken `docs/assets/logo.svg` (`docs/` removed in layout pin) ->
  `assets/brand/logo.svg`.
- `testo-client` description: removed `+ login` (`cmd/testo-client` ships
  `run`/`watch`/`upload` only).
- Source quickstart: updated Go requirement `Go 1.24+` -> `Go 1.27.5+` (per
  `go.mod`) and switched primary source build to `just web build` (with
  `just build` noted for API/CLI without embedded UI) so "Open the printed URL"
  serves the real SPA.
- Upload quickstart: fixed nonexistent `--url` and rejected positional dir ->
  `--api-url` and `--results-dir path/to/allure-results/` (verified live).
- Docker quickstart: appended `serve` (Item 1b) and added the tag policy
  sentence (Item 2).
- Install guide link: fixed broken `https://burgdev.github.io/testorama/docs/self-hosting/install` ->
  `https://burgdev.github.io/testorama/self-hosting/install/` (matching
  `docs-site/docusaurus.config.ts` `routeBasePath: '/'`).
- Bundled demo suite quickstart: fixed nonexistent `cd examples/python` ->
  `./bin/testorama run ... -d examples/demo/tests/python/.allure-results -- uv run --directory examples/demo/tests/python pytest`.
- Verified all remaining relative links (`.github/actions/upload/`,
  `DEVELOPMENT.md`) and docs URLs resolve.

## Gates

`just _docs-build` (private real `docs-site/node_modules`),
`bash scripts/check-vocabulary.sh`, `./devtool typos`,
`openspec validate fix-docs-alpha-image-tags --strict`,
`bash scripts/check-skill-links.sh`, `bash scripts/check-layout.sh`, and live
Docker verification of the corrected run line against `local/testorama-check:check`
on port 8998.
