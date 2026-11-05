# Configure with testorama.toml

Run the server from one file instead of a wall of `TESTORAMA_*` env vars:
the demo's eight exports and the systemd unit's `Environment=` block
collapse into a single `testorama.toml`. Secrets never live in the file —
keys and tokens stay in env (or the settings DB), where CI and secret
managers can inject them.

**Prerequisites:** Testorama built (`just build`). The file applies to
every subcommand (`serve`, `doctor`, `migrate`, `job`, …). Restart to
apply edits — the file is boot-time config, unlike the [config
dir](../explanation/specs/09-config-ops.md), which hot-reloads.

## Precedence: defaults < file < env

```text
defaults  <  testorama.toml  <  config dir (YAML)  <  env (TESTORAMA_*)  <  DB overrides
```

Env **always** wins over the file. That is deliberate: CI injects env
into a container that also mounts a file, and the pipeline values must
hold. A key in both places never mixes — env takes the whole knob.

## Where the file is found

The first existing file wins; no file anywhere is fine (env-only, like
before). Every location accepts **both spellings** — the canonical name
and its dotfile twin (`.testorama.toml` next to `testorama.toml`):

1. `--config PATH` — explicit; a missing path is a **startup error**,
   not a silent skip
2. `./testorama.toml` or `./.testorama.toml` — next to where you run
   the binary
3. `$XDG_CONFIG_HOME/testorama/config.toml` (or `.config.toml`)
   (`~/.config/…` by default)
4. `/etc/testorama/testorama.toml` (or `.testorama.toml`) — the
   self-hoster's system location

When **both spellings exist in the same directory**, the canonical name
wins and the duplicate is reported as a loud warning at boot (and by
`testo doctor`) — delete one instead of editing the ignored twin for a
week. Starting from scratch? `testo init` (see *Start from scratch*
below) writes a commented starter file.

On macOS the third lookup usually resolves outside `~/.config`:
`XDG_CONFIG_HOME` is typically unset, so Go's `os.UserConfigDir` falls
back to `~/Library/Application Support` — the candidate there is
`~/Library/Application Support/testorama/config.toml`.

`--config` works anywhere on the command line:

```console
$ testorama --config /etc/testorama/testorama.toml serve
$ testorama serve --config=./prod.toml        # same thing
```

`testorama doctor` reports which file was loaded and from where
(`explicit`, `cwd`, `xdg`, `system`) — the "I edited the wrong file"
check.

## The file, section by section

```toml
[server]
addr = "127.0.0.1:8080"       # TESTORAMA_ADDR (default 127.0.0.1:0 — loopback,
                               # random free port; the bound URL is logged at boot)
base_url = "https://testorama.example"   # links, webhooks (TESTORAMA_BASE_URL)
api_version = "latest"         # TESTORAMA_API_VERSION
roles = "all"                  # api | worker | all (TESTORAMA_ROLES)
config_dir = "/srv/testorama/config"     # config-as-code dir (TESTORAMA_CONFIG_DIR)
sse_poll_interval = "200ms"    # TESTORAMA_SSE_POLL
event_window = 4096            # TESTORAMA_EVENT_WINDOW
rate_read_per_min = 600        # TESTORAMA_RATE_READ
public_attachments = false    # TESTORAMA_PUBLIC_ATTACHMENTS — mark ONLY the
                               # attachment class CDN-public (Cache-Control: public,
                               # immutable) for operator-fronted private CDNs;
                               # default false keeps every response private
migrate_on_boot = true        # TESTORAMA_MIGRATE_ON_BOOT / `serve --no-migrate` —
                               # run the embedded DB migrations at boot (the
                               # zero-ops default). false = controlled migrations:
                               # `testorama migrate` runs out-of-band (migrate Job /
                               # InitContainer) and replicas boot without migrating;
                               # a behind DB still boots — queries on missing columns
                               # fail at runtime. See how-to/configure-server.md
trusted_proxies = ["10.0.0.0/8"]  # TESTORAMA_TRUSTED_PROXIES — CIDRs whose
                               # X-Forwarded-For is honored for client IPs
                               # (rate limits + audit); default [] = never
                               # trusted. See TLS and reverse proxies.

[server.tls]
cert_file = "/etc/testorama/cert.pem"   # TESTORAMA_TLS_CERT_FILE — static certs,
key_file = "/etc/testorama/key.pem"     # TESTORAMA_TLS_KEY_FILE — both required.
redirect_http = false           # TESTORAMA_TLS_REDIRECT_HTTP — extra :80
                               # listener 308-ing to https (proxy-less only)
```

```toml
[db]
url = "sqlite:///var/lib/testorama/testorama.db"  # or postgres://… (TESTORAMA_DB)

[storage]
url = "fs:///var/lib/testorama/objects"           # or s3://bucket/prefix (TESTORAMA_STORAGE)
disk_cap = 0.9                 # disk alarm ratio, (0,1] (TESTORAMA_DISK_CAP)

[ingest]
auto_create_projects = true    # TESTORAMA_AUTO_CREATE_PROJECTS
heartbeat_timeout = "15m"      # TESTORAMA_HEARTBEAT_TIMEOUT
rate_per_min = 100             # TESTORAMA_RATE_INGEST

[auth]
mode = "none"                  # none | single-admin | keys (TESTORAMA_AUTH; default none —
                               # loopback-safe; non-loopback binds need keys/single-admin
                               # or the insecure_bind opt-in below)
anonymous_read = false         # single-admin's anonymous viewer
insecure_bind = false         # TESTORAMA_AUTH_INSECURE_BIND / `serve --insecure`:
                               # explicit opt-in for auth=none on a non-loopback bind
                               # (trusted intranet / reverse-proxy-fronted only; a WARN
                               # is logged at boot — /metrics keeps its scrape token)
# OIDC single sign-on for the login plane (OFF unless issuer AND client
# are both set — see how-to/mcp.md §Single sign-on). Public client: PKCE,
# no client secret exists. Needs mode keys/single-admin.
# oidc_issuer_url = "https://sso.example.com"   # env TESTORAMA_OIDC_ISSUER_URL
# oidc_client_id = "testorama"                  # env TESTORAMA_OIDC_CLIENT_ID
# oidc_scopes = ["openid", "profile", "email"] # env TESTORAMA_OIDC_SCOPES (comma-separated)
# oidc_allow_missing_email_verified = false  # env TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED
#                                             # (accept issuers omitting email_verified; explicit false always refuses)

[observability]
otel_endpoint = "off"          # or otel://collector:4317 (TESTORAMA_OTEL)
metrics_max_series = 20000     # TESTORAMA_METRICS_MAX_SERIES

[jobs]
sweep_interval = "30s"         # TESTORAMA_SWEEP_INTERVAL
export_cap_rows = 100000       # TESTORAMA_EXPORT_CAP
export_job_ttl = "15m"         # TESTORAMA_EXPORT_TTL
max_export_jobs = 2            # TESTORAMA_MAX_EXPORT_JOBS

[limits]
max_body_mb = 100              # TESTORAMA_MAX_BODY
max_file_mb = 50               # TESTORAMA_MAX_FILE
max_multipart_parts = 20000    # TESTORAMA_MAX_PARTS
zip_bomb_factor = 10           # TESTORAMA_ZIP_FACTOR

[gates]
max_rules = 100                # TESTORAMA_GATE_MAX_RULES — per-project gate-policy
                               # rule cap (1..10000); see how-to/quality-gates.md

[cli]
# Client-side defaults for `testo run` / `watch` / `upload` — the
# team-shared baseline a repository can COMMIT next to its tests. The
# server ignores this section; the CLI commands read it (flags and
# TESTORAMA_* env always win). See docs/how-to/cli.md.
project = "acme"               # default project id when -p is absent
api_url = "http://testorama:8080"  # default server URL when -a is absent
discovery_root = "."            # where `testo run` (no -d) hunts for the results dir
env_file = ".testo.env"         # KEY=VALUE lines → testrun properties + {KEY} refs in ref/title
```

Durations are Go duration strings (`"15m"`, `"300ms"`). Everything is
optional — a five-line file with just `[db]` and `[auth]` is a valid
configuration; the rest keeps defaults.

### The `[cli]` section (client-side baseline)

The `[cli]` keys never touch the server — they pre-fill the connection
and discovery knobs of the CLI family, so a repository can commit its
baseline and CI collapses to `testo run -- <cmd>`:

- **`project`** — the project id used when `-p` / `TESTORAMA_PROJECT`
  are absent (must be a slug: lowercase letters, digits, dashes).
  Without it, `run`/`watch` fall back to the git repo name
  (slugified), then the directory name; `upload` refuses the guess.
- **`api_url`** — the server URL when `-a` / `TESTORAMA_API_URL` are
  absent (must be http(s)).
- **`discovery_root`** — where `testo run` without `-d` walks for the
  results directory (any depth below it; default `.` — the working
  directory). The root may not exist yet when the run starts: the
  wrapped command may create it (the canonical case IS
  `discovery_root = "build"` on a fresh checkout).
- **`env_file`** — a `KEY=VALUE` file (one pair per line, `#` comments)
  whose entries ride the testrun as properties and expand `{KEY}`
  placeholders in `--testrun-ref` / `--title` (e.g. `ci-{VERSION}`).
  Same semantics as the volume watcher's env file: a present-but-empty
  value counts as missing, missing keys stay literal (with a warning).

## Start from scratch: `testo init`

`testo init` writes a commented `testorama.toml` into the working
directory — generated from the loader's own defaults (the same source
the JSON Schema is built from), with the safe first-run defaults active
(loopback bind, SQLite, `fs://` storage, `auth = "none"`) and the
alternatives (Postgres, S3, keys auth, TLS) as commented examples:

```console
$ testo init
$ testo init --print > /etc/testorama/testorama.toml   # pipe instead of write
```

- Refuses to overwrite an existing `testorama.toml` / `.testorama.toml`
  (the error names the file); `--force` overwrites.
- `--print` writes the file bytes to stdout only — script-friendly,
  pipeable into an editor, no banner.
- After writing, prints the next step: `testorama serve` (which prints
  its bound URL at boot) and where the docs live.

### TLS and proxies

The `[server.tls]` table and `server.trusted_proxies` are the proxy
story's knobs — when to serve TLS directly, when to trust a proxy's
forwarded client IPs, and the Caddy/nginx snippets that make the pair
work: see [TLS and reverse proxies](tls-reverse-proxy.md).

### Secrets are rejected, loudly

The file has **no** key/token/password fields. Writing one fails startup
with a pointer to where it belongs:

```console
$ testorama --config testorama.toml serve
testorama: config: testorama.toml: auth.admin_token is a secret — secrets
never live in the config file; set it via env (TESTORAMA_ADMIN_TOKEN) or
the settings DB
```

Keep `TESTORAMA_ADMIN_TOKEN`, `TESTORAMA_KEY_PEPPER` and
`TESTORAMA_METRICS_TOKEN` in the process env (`systemctl edit`, k8s
secret, `.env` you don't commit).

### Typos are rejected, with a suggestion

Unknown keys fail startup — never a silent drop:

```console
$ testorama --config testorama.toml serve
testorama: config: testorama.toml: unknown key "sever" — did you mean "server"?
```

## Editor support: schema-backed editing

testorama.toml has a machine-readable [JSON
Schema](https://json-schema.org/) generated from the server's own
config code and versioned in the repo. Editors that speak the schema
give you: hover documentation for every key (what it does, the env var
it mirrors, its default), completions for every section and enum, and
unknown-key squiggles **before** the server ever boots.

The schema is served by this site at
`https://burgdev.github.io/testorama/schemas/` (GitHub Pages — a real
CDN with correct JSON content types). Two files are published — the
major float and the dev pointer:

| URL | Resolves to |
| --- | --- |
| `…/schemas/config.v1.json` | **Major float** — the current schema of config format v1. This is what exported files pin. |
| `…/schemas/config.latest.json` | **Dev pointer** — current `main`; for exploration and pre-release testing, not for exported files. |

alpha: the schema may break at any time; only the major float and
latest are published (no minor floats, no release-tag snapshots — git
history keeps every schema state that ever shipped).

### Taplo (VS Code, Zed, CLI)

[Taplo](https://taplo.tamasfe.dev/) powers the “Even Better TOML” VS
Code extension, Zed's `even-better-toml` extension and the `taplo`
CLI. Either of these associates the schema — both is fine:

- **In the file** — a directive comment on the first line. This is
  what `config export --format toml` writes automatically, so exported
  files are schema-backed out of the box:

  ```toml
  #:schema https://burgdev.github.io/testorama/schemas/config.v1.json
  ```

- **In the repo** — Testorama's source repository carries a
  `.taplo.toml` associating `testorama.toml` with the committed schema
  (`schemas/config.v1.json`), so a checkout of the source gets offline
  validation with zero setup.

Secrets appear in the schema too — as `readOnly` keys whose hover says
“REFUSED in testorama.toml; set `TESTORAMA_ADMIN_TOKEN` instead”. The
editor documents them; the file still rejects them at boot.

Fallbacks serving the same committed files (no third party is in the
critical path, but mirrors are handy offline/behind firewalls):
`raw.githubusercontent.com/burgdev/testorama/main/schemas/config.v1.json`
and
`cdn.jsdelivr.net/gh/burgdev/testorama@main/schemas/config.v1.json`.

## Export the running configuration

`config export` renders the effective config (all layers merged) in the
file schema, so a running deployment can be snapshotted into a bootable
file:

```console
$ testorama config export --format toml > testorama.toml   # bootable file
$ testorama config export --format env > testorama.env     # . ./testorama.env
$ testorama config export --format json                     # tooling
```

Secrets are never exported — the TOML carries commented env
placeholders instead, and opens with a `#:schema` directive so the
exported file is editor-validated out of the box (see [Editor
support](#editor-support-schema-backed-editing)). Credentialed DSNs
(`postgres://u:pass@…/db`)
export as `REDACTED`: re-provision credentials from your secret store
after a restore. In `--format env` output, redacted values are emitted
commented out, so sourcing the file cannot poison the real
`TESTORAMA_DB` with a `REDACTED` DSN. The default `--format yaml`
(unchanged) writes the config-dir schema for `config import`.

## What stays env-only

- The three secret vars above (by design).
- Retention ladder (`TESTORAMA_RETENTION_*`), zstd (`TESTORAMA_ZSTD*`),
  GC/reconcile cadence — owned by the config dir and env; see
  [Configure the server](configure-server.md) for the full list.
- The config dir's per-project rules — those live in
  `projects/*.yaml`, not here; `server.config_dir` just points at the
  directory.
