# config Specification

## Purpose

The testorama.toml world: discovery and precedence, the secrets lifecycle, the generated schema with editor wiring, and the testo init scaffolding UX.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `config-ux` — 3 requirements — testo init scaffolding, dotfile discovery, the [cli] section
- `config-ops` — 2 requirements — config precedence and the secrets lifecycle
- `config-file` — 1 requirement — the TOML config file
- `config-schema` — 1 requirement — the generated config schema with editor wiring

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
### Requirement: Config precedence
Effective config SHALL resolve defaults < config dir < env < DB overrides, with DB
overrides visibly marked; invalid files keep last-good with an alarm event.

#### Scenario: Invalid YAML pushed
- **WHEN** a config file fails validation on reload
- **THEN** the previous config stays active, an alarm event and audit entry are emitted
### Requirement: Secrets lifecycle
Secret-typed settings SHALL never appear in exports or snapshots and are re-provisioned
after restore; doctor lists missing secrets post-restore.

#### Scenario: Export contains no secrets
- **WHEN** `testorama config export` runs
- **THEN** no secret-typed value appears in the output
### Requirement: TOML config file
The server and CLI SHALL load a `testorama.toml` when given `--config` or when discovered at
`./testorama.toml`, `$XDG_CONFIG_HOME/testorama/config.toml`, or
`/etc/testorama/testorama.toml` (first hit wins), with environment variables always
overriding file values, and unknown keys failing startup with a suggested correction.

#### Scenario: File plus env override
- **WHEN** testorama.toml sets `server.addr = ":8080"` and `TESTORAMA_ADDR=127.0.0.1:9090` is set
- **THEN** the server binds 127.0.0.1:9090 (env wins) while all other file values apply

#### Scenario: Unknown key rejected
- **WHEN** the file contains `[sever]` (typo)
- **THEN** startup fails with `unknown key "sever" — did you mean "server"?`

#### Scenario: Secrets rejected
- **WHEN** the file contains any key/token/password field
- **THEN** startup fails naming the field and pointing to env/settings-DB instead
### Requirement: Generated config schema with editor wiring
A JSON Schema describing the testorama.toml surface SHALL be generated from
the loader's mirror struct and kept drift-free by a golden test, and editors
with Taplo SHALL validate testorama.toml against it via the export directive
and repository association.

#### Scenario: Typo caught in the editor
- **WHEN** a user with a Taplo-equipped editor types [sever] in testorama.toml
- **THEN** the editor flags it against the schema before the first server boot
