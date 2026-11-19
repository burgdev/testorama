# Configuration

Two spellings for every server knob: a `TESTORAMA_*` environment
variable and a key in `testorama.toml`. Same values, same loader; pick
one per knob, never both (env always wins over the file).

The full generated table of every key and env var is the
[Configuration reference](../reference/config.md). This page covers how
the layers fit together and the keys most deployments touch.

## Precedence

```text
defaults  <  testorama.toml  <  config dir (YAML)  <  env (TESTORAMA_*)  <  DB overrides
```

Env winning over the file is deliberate: CI injects env into a
container that also mounts a file, and the pipeline values must hold.

## Where the file is found

The first existing file wins; no file anywhere is fine (env-only).
Every location accepts the canonical name and its dotfile twin
(`.testorama.toml`), and both spellings in one directory is a loud
boot warning:

1. `--config PATH`, explicit; a missing path is a startup error
2. `./testorama.toml`, next to where you run the binary
3. `$XDG_CONFIG_HOME/testorama/config.toml` (`~/.config/…` by default)
4. `/etc/testorama/testorama.toml`, the system location

`testorama doctor` reports which file was loaded and from where; the
"edited the wrong file" check. Starting from scratch, `testo init`
writes a commented starter file.

The demo repository ships a fully commented reference file; its header
carries the layering and the loader's laws:

```toml
<!-- FROZEN-SNAPSHOT: inlined from examples/demo/testorama.toml" section layering as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
# ─────────────────────────────────────────────────────────────────────────────
# testorama.toml — the reference configuration (examples/demo/)
#
# Every knob the config schema ships, commented out and grouped by
# section. Uncomment what you need; the file is valid as shipped (all
# defaults) and boots as-is. Editor hovers/validation come from the
# #:schema directive above (VS Code "Even Better TOML", Zed, taplo).
#
# Layering (env ALWAYS wins over this file; restart to apply — the file
# is boot-time only, unlike the config dir which hot-reloads):
#
#   defaults  <  testorama.toml  <  config dir (YAML)  <  env (TESTORAMA_*)  <  DB overrides
#
# Laws the loader enforces on this file:
#   * unknown keys FAIL boot with a nearest-match suggestion
#   * secret-shaped keys (token/key/password/secret/credential) are
#     REFUSED outright — secrets live in env or the settings DB, never
#     in a file that gets committed; the env-only knobs are documented
#     in their sections below
#   * empty values (`addr = ""`) are rejected — remove the line to keep
#     the default
#
# Docs: docs/self-hosting/configuration.md (discovery, precedence, examples).
# The schema surface: internal/config/cfgfile/file.go (the mirror struct
# is the single source of truth this file mirrors).
# --8<-- 
```
```

## The keys that matter

| Key (TOML) | Env | Default | What it does |
| --- | --- | --- | --- |
| `server.addr` | `TESTORAMA_ADDR` | `127.0.0.1:0` | listen address (loopback, random port; the bound URL is logged) |
| `server.base_url` | `TESTORAMA_BASE_URL` | *(off)* | the externally visible URL (links, webhooks) |
| `db.url` | `TESTORAMA_DB` | `sqlite://data/testorama.db` | SQLite path or Postgres DSN |
| `storage.url` | `TESTORAMA_STORAGE` | `fs://data` | `fs://<dir>` or `s3://bucket/prefix` |
| `storage.disk_cap` | `TESTORAMA_DISK_CAP` | `0.9` | disk alarm ratio; at/over, ingest pauses with `507 disk-full` |
| `auth.mode` | `TESTORAMA_AUTH` | `none` | `none` \| `single-admin` \| `keys` (see [Authentication](auth.md)) |
| `auth.oidc_issuer_url` + `auth.oidc_client_id` | `TESTORAMA_OIDC_*` | *(off)* | single sign-on; both or neither |
| `server.trusted_proxies` | `TESTORAMA_TRUSTED_PROXIES` | *(off)* | CIDRs whose `X-Forwarded-For` is honored |
| `limits.max_body_mb` | `TESTORAMA_MAX_BODY` | `100` | cap on one upload body (MB) |
| `limits.max_file_mb` | `TESTORAMA_MAX_FILE` | `50` | cap on one file inside an upload (MB) |
| `ingest.auto_create_projects` | `TESTORAMA_AUTO_CREATE_PROJECTS` | `true` | `false`: unknown projects answer `404 project-not-found` |
| `server.migrate_on_boot` | `TESTORAMA_MIGRATE_ON_BOOT` | `true` | `false` for controlled migrations (see [Upgrade](upgrade.md)) |

## Laws the loader enforces

- **Secrets never live in the file.** There are no
  token/key/password fields; writing one fails startup pointing at its
  env var. Keep `TESTORAMA_ADMIN_TOKEN`, `TESTORAMA_KEY_PEPPER` and
  `TESTORAMA_METRICS_TOKEN` in the process env (`systemctl edit`, a
  k8s secret, an uncommitted `.env`).
- **Unknown keys fail startup** with a nearest-match suggestion
  (`unknown key "sever"` plus a
nearest-match suggestion), never a silent
  drop. Malformed numbers and out-of-range values fail loudly too.
- **Restart to apply.** The file is boot-time config; the config dir
  (config-as-code YAML: trackers, imports, retention) is the part that
  hot-reloads.

## Editor support

`testorama.toml` has a JSON Schema generated from the server's own
config code and published by this site at `/schemas/`. Editors give
hover docs, completions, and unknown-key squiggles before the server
boots. Exported files carry the directive automatically:

```toml
#:schema https://burgdev.github.io/testorama/schemas/config.v1.json
```

## Snapshot the running config

`config export` renders the effective config (all layers merged) as a
bootable file:

```console
$ testorama config export --format toml > testorama.toml
$ testorama config export --format env   > testorama.env
```

Secrets are never exported: the TOML carries commented env
placeholders, credentialed DSNs export as `REDACTED` (re-provision
from your secret store after a restore), and env output comments
redacted values out so sourcing cannot poison the real `TESTORAMA_DB`.

## Env-only knobs worth knowing

- Retention ladder (`TESTORAMA_RETENTION_*`, days per tier, see
  [Database and storage](database-storage.md))
- GC and job cadence (`TESTORAMA_GC_INTERVAL`, `TESTORAMA_GC_AT`,
  `TESTORAMA_QUOTA_INTERVAL`)
- `TESTORAMA_IP_RATE_PER_MIN`, the pre-auth per-IP cap (default 120;
  raise it when a CI fleet shares one IP, `0` keeps the default, a
  negative value disables the limiter with a loud boot warning)

The `[cli]` section of the file (default project, API URL, discovery
root for `testo run`) is client-side only: the server ignores it. See
[the CLI page](../send-results/cli.md).
