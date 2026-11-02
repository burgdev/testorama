# thin-client Specification

## Purpose
TBD - created by archiving change add-thin-client. Update Purpose after archive.
## Requirements
### Requirement: Thin client binary

The repo MUST ship a `testo-client` binary that registers only the
run/watch/upload/version/help commands with IDENTICAL flags, exit codes,
and `--` semantics to the fat binary, and MUST NOT compile in the
server, charm, mcp, or query/triage surfaces. Command implementations
MUST live in one importable package shared by both binaries (no
duplication); styled output MUST be a build-tag overlay so the thin
build contains no charm packages.

#### Scenario: CI uploads with the thin client

- **WHEN** `testo-client upload …` runs in CI
- **THEN** behavior and flags match `testorama upload` exactly and the
  binary contains none of the server/report/charm packages

#### Scenario: Fat binary unchanged

- **WHEN** `testorama --help` runs after the restructure
- **THEN** the command surface is identical to before

#### Scenario: Size budget

- **WHEN** the thin client is built with release flags
- **THEN** it is under 10 MB (target ~5 MB)

