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
carries the layering and the loader's rules:

```toml
--8<-- "examples/demo/testorama.toml:layering"
```

## The keys that matter

| Key (TOML) | Env | Default | What it does |
| --- | --- | --- | --- |
| `server.addr` | `TESTORAMA_ADDR` | `127.0.0.1:0` | listen address (loopback, random port; the bound URL is logged) |
| `server.base_url` | `TESTORAMA_BASE_URL` | *(off)* | the externally visible URL (links, webhooks) |
| `db.url` | `TESTORAMA_DB` | `sqlite://data/testorama.db` | SQLite path or Postgres DSN |
| `storage.url` | `TESTORAMA_STORAGE` | `fs://data` | `fs://<dir>` or `s3://bucket/prefix` |
| `storage.cold_url` | `TESTORAMA_STORAGE_COLD` | *(off)* | a second root for objects nobody reads: `fs://<dir>` or `s3://bucket/prefix`. Boot-time; see [Cold storage](database-storage.md#cold-storage). In a config dir: `storage_cold` |
| `cold_after_days` (`retention.yaml`) | `TESTORAMA_RETENTION_COLD_AFTER_DAYS` | `14` | days without a read, write or move before an object goes to the cold root; a whole number, `0` = no new moves. Global only; no effect without `storage.cold_url` |
| `storage.disk_cap` | `TESTORAMA_DISK_CAP` | `0.9` | disk alarm ratio; at/over, ingest pauses with `507 disk-full` |
| `storage.max_inflight` | `TESTORAMA_STORAGE_MAX_INFLIGHT` | `8` | most storage writes (`PUT`/`POST`/`DELETE` at the wire) in flight per server; `0` = no bound. Boot-time; see [Slow storage](database-storage.md#slow-storage) |
| `storage.inflight_wait` | `TESTORAMA_STORAGE_INFLIGHT_WAIT` | `2s` | how long a write waits for a slot before it is refused — and the `Retry-After` of a `429 storage-slow`. Minimum `100ms`. Boot-time |
| `storage.slow_p95_ms` | `TESTORAMA_STORAGE_SLOW_P95_MS` | `1000` | S3 request p95 (ms) over one minute above which the server logs one WARN per method; `0` = off. Boot-time |
| `ingest.batch_timeout` | `TESTORAMA_INGEST_BATCH_TIMEOUT` | `10m` | bound on an accepted batch's life once its request is read (the ingest outlives the client's timeout); minimum `1s`, must stay under `ingest.heartbeat_timeout` — the default follows a shorter heartbeat at two thirds of it. Boot-time |
| `auth.mode` | `TESTORAMA_AUTH` | `none` | `none` \| `single-admin` \| `keys` (see [Authentication](auth.md)) |
| `auth.oidc_issuer_url` + `auth.oidc_client_id` | `TESTORAMA_OIDC_*` | *(off)* | single sign-on; both or neither |
| `auth.oidc_auto_create_users`, `oidc_roles_claim`, `oidc_org_role_map`, `oidc_default_role`, `oidc_require_claim`, `oidc_takeover_existing` | `TESTORAMA_OIDC_*` | `false`, *(off)*, *(off)*, `viewer`, *(off)*, `false` | accounts created at first sign-in and roles from claims; validated at boot ([Authentication](auth.md#accounts-created-at-first-sign-in-roles-from-claims)) |
| `server.trusted_proxies` | `TESTORAMA_TRUSTED_PROXIES` | *(off)* | CIDRs whose `X-Forwarded-For` is honored |
| `limits.max_body_mb` | `TESTORAMA_MAX_BODY` | `100` | cap on one upload body (MB) |
| `limits.max_file_mb` | `TESTORAMA_MAX_FILE` | `50` | cap on one file inside an upload (MB) |
| `limits.pack_ceiling_kb` | `TESTORAMA_PACK_CEILING_KB` | `64` | files below this many KiB are members of their batch's one pack object; at or above, their own object. `0` turns packing off (earlier packs stay readable). Live |
| `ingest.auto_create_projects` | `TESTORAMA_AUTO_CREATE_PROJECTS` | `true` | `false`: unknown projects answer `404 project-not-found` |
| `server.migrate_on_boot` | `TESTORAMA_MIGRATE_ON_BOOT` | `true` | `false` for controlled migrations (see [Upgrade](upgrade.md)) |

## Rules the loader enforces

- **Secrets never live in the file.** There are no
  token/key/password fields; writing one fails startup pointing at its
  env var. Keep `TESTORAMA_ADMIN_TOKEN`, `TESTORAMA_KEY_PEPPER` and
  `TESTORAMA_METRICS_TOKEN` in the process env (`systemctl edit`, a
  k8s secret, an uncommitted `.env`).
- **Unknown keys fail startup** with a nearest-match suggestion
  (`unknown key "sever"` names `server` in the error), never a silent
  drop. Malformed numbers and out-of-range values fail loudly too.
- **Restart to apply.** The file is boot-time config; the config dir
  (config-as-code YAML: trackers, imports, retention, and
  `projects.yaml` — the declared projects apply without a restart) is
  the part that hot-reloads.

## Projects as configuration

A config dir can declare the org's projects in `projects.yaml`, beside
`testorama.yaml`:

```yaml
projects:
  - id: checkout
    name: Checkout
    description: The checkout flows
    space: payments
    repo:
      url: https://git.example.com/team/checkout
      provider: gitlab
  - id: platform-cli
    name: Platform CLI
```

The declaration is whole and wins at each application: after the server
loads the file (at boot and at every hot reload), every declared
project carries exactly its declared name, description and space. A
project absent from the file is untouched — removal is not in the file;
a project is never deleted by editing it.

The law the loader and the application enforce:

- The id is lowercase letters, digits and dashes (the name's slug
  shape); a refusal names the file, the line and the entry, and nothing
  is applied — the application is all-or-nothing.
- A value written as YAML null (`null`, `~`, an empty value) reads as
  no value: an `id` or a `name` so written refuses the entry, while a
  `description`, a `space` or a `repo` reads as omitted; a key written twice —
  in one entry, or `projects` twice at the top — is refused naming
  both lines.
- A space must exist before the file names it (by slug or by id —
  `general` or an empty space means ungrouped): create it first, then
  declare it.
- A repository is the `repo` pair the Links form takes (`url` and
  `provider`, both required), judged by the same law at the load: a
  refused address names the line and the law's own message, and the
  address is stored normalized, as the form stores it. An entry without
  `repo` leaves the project's repository as it is — the file sets a
  repository, it never removes one (that is the form's `Remove
  repository` or the `DELETE` route); the declared pair wins at each
  application over a change made by hand.
- The file is written atomically (a temporary file renamed over it),
  so a half-written file is never read.
- With several replicas, every replica applies the same file to the
  same database and they converge — the application is idempotent. Add
  the `repo` key once every replica runs a version that reads it: an
  older replica refuses the file and keeps its last-good snapshot.
- When the application refuses an entry (say, the id collides with a
  project of another org), nothing is applied: at boot the process exits
  non-zero naming the file, the line and the entry; on a hot reload the
  server keeps running on the last applied declarations, the config
  status answer carries the refusal in `projects_error` and the reload
  route answers `409 projects-not-applied`, until the file (or the
  database) is mended and the application succeeds.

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
- `TESTORAMA_IP_RATE_PER_MIN`, the pre-auth per-IP cap (default 600;
  raise it when a CI fleet shares one IP, `0` keeps the default, a
  negative value disables the limiter with a loud boot warning)

The `[cli]` section of the file (default project, API URL, discovery
root for `testo run`) is client-side only: the server ignores it. See
[the CLI page](../send-results/cli.md).
