# run-autodiscovery Specification

## Purpose
TBD - created by archiving change add-run-autodiscovery. Update Purpose after archive.
## Requirements

### Requirement: Project autodiscovery

`testo run`/`watch` MUST resolve the project as `-p` > `TESTORAMA_PROJECT`
> `[cli]` settings > git repo name (slugified) > cwd basename (with a
notice). `upload` MUST refuse the git/cwd fallbacks unless explicitly
opted in.

#### Scenario: Repo fallback works zero-config

- **WHEN** `testo run -a URL -- pytest` runs inside the repo `Foo_Bar`
- **THEN** the run uploads to project `foo-bar` (slugified) and the
  output names the discovered project

#### Scenario: Upload refuses the guess

- **WHEN** `upload` has no `-p` and no settings and would fall back to
  the repo name
- **THEN** it exits non-zero asking for `--project`


### Requirement: Results-dir latching

Without `-d`, `run` MUST watch for a directory receiving fresh allure
files (`*-result.json`, `*-attachment.*`, mtime ≥ run start) at any depth
under the discovery root, latch the best candidate (most fresh files,
ties to the shallowest), and upload from it. Stale directories MUST NOT
win. When the child exits with nothing latched, the command MUST fail
naming the stale candidates found.

#### Scenario: Hidden dot-dir latches

- **WHEN** the adapter writes `.allure-results/` two levels below cwd
- **THEN** discovery latches it once fresh files land and uploads them

#### Scenario: Stale workspace

- **WHEN** an old `allure-results/` exists and a new run writes to
  `out/allure-results/`
- **THEN** the fresh dir wins; the stale one is ignored


### Requirement: Settings-sourced discovery root and env file

The `[cli]` settings section MUST support `discovery_root` (results dir
sought at any depth below it; default cwd) and `env_file` (KEY=VALUE
lines uploaded as testrun properties and usable as `{VAR}` refs in
ref/title). Flags MUST override settings.

#### Scenario: Configured root

- **WHEN** `discovery_root = "build"` and results land in
  `build/e2e/allure-results/`
- **THEN** discovery walks below `build/` and latches it

#### Scenario: Env-file properties

- **WHEN** `env_file` points at `VERSION=1.2.3` and the ref template is
  `ci-{VERSION}`
- **THEN** the testrun carries property `VERSION=1.2.3` and ref
  `ci-1.2.3`
