# project-scaffolding Specification

## Purpose
TBD - created by archiving change bootstrap-project. Update Purpose after archive.
## Requirements

### Requirement: Single entry point
The repository SHALL provide a `justfile` exposing build, test, lint, run, docker, and docs
tasks as the canonical developer entry point.

#### Scenario: Fresh clone builds
- **WHEN** a fresh clone runs `just build`
- **THEN** `bin/testorama` exists and `just test` passes


### Requirement: Container image
The project SHALL ship a multi-stage Dockerfile producing a CGO-free static binary in a
minimal base (scratch or distroless), built by `just docker`.

#### Scenario: Image builds and runs
- **WHEN** `just docker` completes
- **THEN** `docker run <image> testorama --version` prints the version without a shell


### Requirement: CI pipeline
GitHub Actions SHALL run build, lint, and tests on every PR (integration tests included),
per docs/specs/09 tiers (single job is enough at this size).

#### Scenario: PR triggers CI
- **WHEN** a PR is opened
- **THEN** CI runs `just check` and blocks merge on failure


### Requirement: Docs skeleton
A Zensical site SHALL exist under `docs/` with Diátaxis top-level nav (tutorials, how-to,
reference, explanation) and a working local preview task (`just docs`).

#### Scenario: Docs preview
- **WHEN** `just docs` runs
- **THEN** the site builds and serves locally with the four Diátaxis sections reachable
