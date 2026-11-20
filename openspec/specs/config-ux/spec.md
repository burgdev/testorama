# config-ux Specification

## Purpose
TBD - created by archiving change add-config-ux. Update Purpose after archive.
## Requirements

### Requirement: Config scaffolding
`testo init` SHALL generate a starter `testorama.toml` from the loader's
default struct with every section commented (what it does, the default,
when to change it), active safe-by-construction first-run defaults
(loopback bind, SQLite, fs storage, auth=none) and commented alternatives
for Postgres/S3/auth=keys/TLS. It SHALL refuse to overwrite an existing
`testorama.toml`/`.testorama.toml` unless `--force` (the error names the
file), support `--print` (stdout only, no banner), and print the next
step (`serve` + the bound-URL banner behavior + the configuration docs)
after writing.

#### Scenario: First five minutes

- **WHEN** `testo init` runs in an empty directory
- **THEN** the written `testorama.toml` parses through the loader, boots
  the loader's own defaults, documents every section, and the output
  names `testorama serve` and `docs/how-to/configuration.md`

#### Scenario: No silent clobber

- **WHEN** a `testorama.toml` (or `.testorama.toml`) already exists
- **THEN** init fails naming that file, and only `--force` overwrites


### Requirement: Dotfile discovery
The config file search SHALL accept both `testorama.toml` and
`.testorama.toml` (and each location's dotfile twin) in every discovery
location. When both spellings exist in the SAME directory, the canonical
name SHALL win and the duplicate SHALL be reported as a loud validation
warning (boot log + doctor), never a silent pick. `--config` still pins
one file explicitly.

#### Scenario: Dotfile-only checkout

- **WHEN** only `.testorama.toml` exists in the working directory
- **THEN** it is discovered and loaded exactly like `testorama.toml`

#### Scenario: Both spellings, one directory

- **WHEN** `testorama.toml` and `.testorama.toml` both exist in the
  working directory
- **THEN** `testorama.toml` wins and a warning names both files


### Requirement: Client `[cli]` settings section
The file schema SHALL carry a `[cli]` section (project, api_url,
discovery_root, env_file) validated with the same strictness as the
server sections (no empty values, slug-shaped project, http(s) api_url).
The section SHALL be server-ignored and read client-side by
run/watch/upload as the baseline under flags and env.

#### Scenario: Strict validation

- **WHEN** `[cli] project = "Acme!"` is loaded
- **THEN** the load fails with file context naming the slug contract
