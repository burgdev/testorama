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

#### Scenario: A malformed projects.yaml
- **WHEN** `projects.yaml` fails its validation at boot, or fails on a later reload
- **THEN** the boot fails naming the file, the line and the entry and no server starts; on a reload the last-good snapshot is kept (the declarations last applied stand in the database), with the alarm event and the audit entry of the rejected reload

#### Scenario: The access-grace key resolves and refuses
- **WHEN** retention.yaml sets `access_grace_days: 30`, the environment carries
  `TESTORAMA_RETENTION_ACCESS_GRACE_DAYS=0`, and a later reload reads the file's
  key as `-1`
- **THEN** the env wins (the grace off, the age-only ladder), and the reload with
  `-1` keeps the last-good view with the alarm event and the audit entry — the
  key is validated non-negative (0 is legal; a negative or non-integer value is
  not), like every retention knob, at the load that reads it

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

### Requirement: OIDC just-in-time provisioning keys
The loader SHALL carry six `auth` keys, each with a file spelling, an environment spelling and a default, validated on the merged (file + env) view at boot so that a malformed value fails the boot naming its key — never a sign-in:

| file key (under `[auth]`) | environment | default | shape |
| --- | --- | --- | --- |
| `oidc_auto_create_users` | `TESTORAMA_OIDC_AUTO_CREATE_USERS` | `false` | a boolean |
| `oidc_roles_claim` | `TESTORAMA_OIDC_ROLES_CLAIM` | *(off)* | 1–128 characters of letters, digits, `_ - . : /` |
| `oidc_org_role_map` | `TESTORAMA_OIDC_ORG_ROLE_MAP` | *(off)* | comma-separated `pattern=role` entries |
| `oidc_default_role` | `TESTORAMA_OIDC_DEFAULT_ROLE` | `viewer` | one of the five org roles |
| `oidc_require_claim` | `TESTORAMA_OIDC_REQUIRE_CLAIM` | *(off)* | one claim value, 1–256 characters, no glob |
| `oidc_takeover_existing` | `TESTORAMA_OIDC_TAKEOVER_EXISTING` | `false` | a boolean |

Every one of the six SHALL require the single sign-on pair (`auth.oidc_issuer_url` + `auth.oidc_client_id`): a provisioning key with the door off refuses the boot. The map SHALL require its claim, the required-claim value SHALL require it too, and the take-over flag SHALL require the map. A map entry SHALL be `pattern=role` with the role one of `owner`, `admin`, `maintainer`, `developer` or `viewer`; the pattern 1–256 characters without `,` or `=` (the whitespace around an entry and around its `=` trimmed; `*` and `?` are globs); an entry without `=`, an unknown role, an empty entry (a trailing comma is one) or a pattern written twice SHALL fail the boot naming the key and the offending entry. The generated schema SHALL advertise every key with its default and its enum where one exists, and the schema minor SHALL move from 7 to 8. `config export` SHALL name the keys per surface: the TOML and JSON exports print the two flags and the default role with their defaults under a configured pair (as `oidc_allow_missing_email_verified` does) and the claim, the map and the required value only when set, and a commented block naming the keys when the pair is off; the env export prints every key always, unset included; the import preview (`DiffSummary`) carries one comparison line per key, so an import that turns the map on shows its line. The environment SHALL overlay the file as for every key.

THE BOOT IS THE FIRST LINE; THE POLICY IS THE SECOND. The server builds its sign-on policy from the six keys with the map's parser and the two shape validators the boot reads (`auth.ParseOIDCRoleMap`, `cfgfile.ValidateOIDCRolesClaim`, `cfgfile.ValidateOIDCRequireClaim`). A configuration that reaches that build without the boot's validation — one built in code; neither product path can — is read by the auth-tenancy delta's letter: a map that does not parse turns provisioning off and leaves the gate to its own two keys, and a required value or claim name that fails its shape closes the gate — never a glob read as a pattern, never a gate switched off by another key's fault. The two keys are judged as the environment reader hands them to the boot, trimmed at their edges. No check leaves the boot: the environment and the file refuse a malformed map, a malformed required value and a malformed claim name at the boot, naming the key, exactly as before.

#### Scenario: A malformed map fails at boot
- **WHEN** the map holds an entry without `=` (`platform-admin,team-dev=developer`), an unknown role (`team-dev=superuser`), an empty entry or a trailing comma (`a=viewer,b=viewer,`) or one pattern twice (`team-*=viewer,team-*=developer`)
- **THEN** the boot fails naming `TESTORAMA_OIDC_ORG_ROLE_MAP` (or `auth.oidc_org_role_map`) and the offending entry, and no server starts

#### Scenario: The keys need each other and the door
- **WHEN** the map is set without `oidc_roles_claim`, the required claim without it, the take-over flag without the map, a claim name holding a space, a default role outside the five, or any of the six keys while issuer and client id are unset
- **THEN** the boot fails naming the key and what it needs — never a sign-in

#### Scenario: The defaults keep today's law
- **WHEN** the server boots with none of the six keys set
- **THEN** the single sign-on callback behaves as before this change, the schema's golden files carry the six keys with their defaults under `schema_version` `1.8.0`, and `config export` prints none of the three optional keys (the claim, the map, the required value) and the three defaults (the two flags and the default role) only under a configured issuer

#### Scenario: The import preview names the keys
- **WHEN** a config import turns the role map on
- **THEN** the preview's diff carries the `auth.oidc_org_role_map` line naming the map

#### Scenario: The environment overlays the file
- **WHEN** `testorama.toml` sets `oidc_default_role = "developer"` and the environment carries `TESTORAMA_OIDC_DEFAULT_ROLE=viewer`
- **THEN** the merged value is `viewer`, validated once on the merged view

#### Scenario: One shape law, read at the boot and at the policy
- **WHEN** the six keys reach the server's policy build without the boot's validation (a configuration built in code)
- **THEN** the required value and the claim name are judged by the boot's own validators, both trimmed at their edges as the environment reader hands them over: a well-formed pair gates as a boot-validated configuration does; a value carrying a glob or a control character, or a claim name that is unset or not a claim name, closes the gate (the auth-tenancy delta's letter); and the boot's refusals above are unchanged — the environment path and the file path still refuse a malformed key at the boot, naming the key

### Requirement: The projects file

The config dir SHALL carry at most one `projects.yaml`: a mapping
whose single key `projects` is a list of declarations, each a mapping
of `id` and `name` (both required) with `description`, `space` and
`repo` optional, every other key refused. `id` SHALL be a fixed point of
the project-id derivation (`slugifyProjectID`: lowercase letters,
digits and dashes, no dash at either end, at least one letter or a
digit, at most 128 bytes) and unique in the file; `name` SHALL be
unique in the file too; `name` and `description` SHALL follow the
explicit create's bounds (128 and 1024 bytes; trimmed; a name without
NUL, CR or LF — the route's own law — and a description without NUL);
`space` SHALL be a space slug (the
`orgs.Slugify` grammar, at most 64 bytes), a `spc_` id, or the
reserved `general` (ungrouped; an absent `space` is the same); `repo`
SHALL be a mapping of exactly `url` and `provider`, both required,
the pair the repository law takes (`ParseRepoAddress`, the
auth-tenancy capability's "A project's repository"): the loader
SHALL judge it at the load and carry the parser's normalized pair on
the declaration, never the raw text, so that a half pair (one key
absent or empty), an unknown key, a key written twice, a `repo` that
is not a mapping, and every form that law refuses refuse the entry naming the
file, the line of the faulting key (`repo` for a half pair, `url`
for a refused address, `provider` for a refused provider), the entry
and its id — the half pair answering the file's own tail (the two
keys named, and the truth that the file never removes a link; to
remove one, the project's General settings or the API), every other
refused form carrying the law's message, and its guidance where it
has one, verbatim; the API route keeps the law's one wording for
the route. An absent `repo` SHALL carry no pair and SHALL make no
claim on the project's repository. A scalar written as YAML null
(`null`, `~`, `Null`, `NULL`, an empty value) SHALL read as no value,
never its literal text — on `id` or `name` the entry refuses, on
`description`, `space` or `repo` it reads as omitted, and inside
`repo` a null `url` or `provider` reads as absent, so the half-pair
law answers (a quoted null keeps its text as a string) — and a key
written twice within an entry or within its `repo` mapping, or a
second `projects` at the top, SHALL be refused naming both lines
(`key "<k>" is written twice (first at line <N>)`). The loader SHALL read the file
bounded at
one mebibyte, decode it through the document node first and refuse
every anchor, alias and merge key by its line, and refuse every fault
naming the file and the line — `config: projects.yaml: line <N>: …`,
and for an entry `… projects[<i>] (id "<id>"): …` with the 1-based
ordinal and the id (omitted when the id is the fault). An absent
file, an empty file and a `null` document SHALL declare nothing.
`projects/<id>.yaml` SHALL remain the per-project SETTINGS file and
never a declaration. The loaded declarations SHALL ride the snapshot
(`DirConfig.Declared`, each with its line) and follow the dir's own
reload law.

#### Scenario: The example loads
- **WHEN** the documented example (design §2) is loaded
- **THEN** two declarations answer with their lines; the first carries its description, its space and its repository (the normalized pair `https://git.example.com/team/checkout`, `gitlab`), the second an empty description, no space and no pair

#### Scenario: Each malformed line refuses by name
- **WHEN** the file carries a document that is not a mapping, a top-level key other than `projects`, a `projects` that is not a list, an entry that is not a mapping, an entry without `id`, an id outside the grammar (`Checkout`, `_checkout`, `-checkout`, `checkout/x`), an id written twice, a name written twice, a name over 128 bytes or with a newline, a description over 1024 bytes or with a NUL, an unknown entry key (`state`), a `space` outside its grammar, a `repo` that is not a mapping (`""`, a list), a `repo` with an unknown key or a key written twice, a half pair (`url` alone, `provider` alone, an empty mapping, a null `url`), and each form the address law refuses (the git remote form `git@host:team/tool.git`, a `javascript:` address, an address with a password, one with a `?` query or a bare `?`, one with a `#` fragment, `https://gitlab.com` with no path, a `..` segment, provider `gitea`, `https://github.com/a/b` with provider `gitlab`, an address over 2048 characters), an anchor, an alias, a merge key, more than one mebibyte, a present file that cannot be read, an `id` or a `name` written as YAML null, a key written twice within one entry, or a second `projects` at the top
- **THEN** each load fails naming `projects.yaml` and the line, the entry's id where it has one and, for a refused pair, the file's own tail at a half pair, the law's own message at every other fault; dropping the line, the id or the cap, decoding an alias, accepting an unknown key, letting a refused address load, carrying the pair unnormalized or answering a half pair with the route's wording reds the pin

#### Scenario: Nothing declared
- **WHEN** the dir has no `projects.yaml`, an empty one, or `projects: []`
- **THEN** the snapshot declares nothing and the application touches no row

#### Scenario: The settings file is not a declaration
- **WHEN** the dir carries `projects/checkout.yaml` with a retention override and no `projects.yaml`
- **THEN** no project is declared or created, and the override applies to the project `checkout` when it exists

#### Scenario: The repository pair loads normalized
- **WHEN** an entry carries `repo: {url: "https://Git.Example.com/team/tool.git/", provider: "gitlab"}`
- **THEN** the declaration carries the pair exactly as the repository route would store it (`https://git.example.com/team/tool`, `gitlab`), and an entry without `repo` carries no pair

### Requirement: The cold storage settings
The configuration SHALL carry `[storage] cold_url` (`TESTORAMA_STORAGE_COLD`; `storage_cold`
in the config dir) with the two forms of the storage URL and no default: unset means no
cold tier. It SHALL be boot-time like the storage URL: a reload never re-points a running
process, a changed value is listed as pending a restart, and exports redact it the same
way. A malformed value, or a cold root equal to, inside or around the hot root, SHALL fail
the boot naming the key and the env. A runtime settings write that changes it SHALL be
refused while any object is cold.

The retention settings SHALL carry `cold_after_days`
(`TESTORAMA_RETENTION_COLD_AFTER_DAYS`), a non-negative integer, default 14, where 0 stops
new moves. A negative or non-integer value SHALL be refused at the load that reads it. The
key is global: a project's retention block SHALL refuse it.

#### Scenario: No cold root
- **WHEN** neither key is set
- **THEN** the server boots and behaves as before this change

#### Scenario: One store named twice
- **WHEN** `cold_url` names the hot root, a directory inside it or a prefix around it
- **THEN** the boot fails naming `storage.cold_url` and `TESTORAMA_STORAGE_COLD`

#### Scenario: Zero stops the moves
- **WHEN** `cold_after_days` is 0 and some objects are already cold
- **THEN** no object moves, and the cold ones are still served and still deleted at their
  retention age

#### Scenario: A project cannot set the age
- **WHEN** `projects/checkout.yaml` carries `cold_after_days` in its retention block
- **THEN** the load is refused naming the file and the key

