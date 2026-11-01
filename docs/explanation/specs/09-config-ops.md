# Spec 09 — Config & operations

Status: draft v1 · Depends on: all (it's the ops envelope) · Feeds: deployment, rebuild, backups

## Scope

Config-as-code precedence & file layout, hot reload, env mapping, DB overrides, the rebuild
command, state snapshots schedule, deployment tiers, upgrade & backup runbooks, limits.

## Config precedence (strict, documented on every setting)

```text
defaults  <  config dir (git, YAML)  <  env (TESTORAMA_*)  <  DB runtime overrides
```

DB overrides are **explicitly marked** in the admin UI (`overridden: db`) and excluded from
`config export` unless `--effective`. Goal: a deployment is reproducible from
**git (config) + S3 (raw + state snapshots)** — the DB is a cache (03 invariant).

## Config dir layout (all YAML, hot-reloaded, validated on load)

```text
config/
  testorama.yaml          base_url, storage, db, auth mode, limits, telemetry
  projects/*.yaml         per-project: report.mode, history policy, retention, baseline branches
  properties.yaml         property_config (enabled, display, description, show_column, metric)
  filters.yaml            saved filters
  links.yaml              link templates (PoC format carried over)
  actions/*.js            JS Actions (front-matter: name, hook, condition, enabled)   (07)
  plugins.yaml            registered sidecars (url, digest), wasm/js plugin files, per-project enables
  retention.yaml          global retention defaults
  watchers/*.yaml         shared-volume dir → (project, external_ref template) maps   (02/05)
```

Hot reload: fsnotify + polling fallback (05 hazards apply); a file that fails validation is
rejected with **last-good kept + alarm event** (never a half-applied config). Every reload is
audit-logged with a diff summary. **Boot-critical keys** (`db`, `storage`, `auth` mode,
`base_url`, listeners) are validated but apply **only after restart** — marked `# boot` in
`testorama.yaml`.

## Env mapping

`TESTORAMA_DB`, `TESTORAMA_STORAGE`, `TESTORAMA_AUTH`, `TESTORAMA_ADMIN_TOKEN`,
`TESTORAMA_MAX_BODY`, `TESTORAMA_HEARTBEAT_TIMEOUT`, `TESTORAMA_CONFIG_DIR`,
`TESTORAMA_TEMPLATE_ENV` (template env allowlist, PoC rule: secret-shaped names refused),
`TESTORAMA_VARS_FILE` / `TESTORAMA_VAR_<NAME>` (locked template vars). One env var never
overrides only *part* of a config file's domain — env switches are coarse (whole settings).

## Settings service (runtime, DB)

Editable key/value settings (locked env vars always win — PoC rule kept), incl. plugin tokens
(secret-typed: write-only, never rendered back). API `GET/PUT /api/v1/settings`,
`DELETE /api/v1/settings/{name}` (admin scope).

**Secrets lifecycle (normative, suite-wide):** secret-typed settings (plugin tokens, scrape
token) live in the **DB at runtime**, are **never** in snapshots/exports, and are
**re-provisioned after restore** (admin re-entry or `TESTORAMA_PLUGIN_TOKEN_<NAME>` env
fallback). The secret store / env is the recommended re-provisioning source; the DB holds
only the runtime value. Never silent: post-restore doctor lists every secret awaiting
re-provision.

## Export / import

`testorama config export > config/testorama.yaml` (or per-file) writes the **effective**
config in the same git-friendly schema (PoC export/import semantics carried over: merge,
unknown keys ignored, YAML/JSON auto-detect). Import validates + reports a diff; both
audit-logged.

## Rebuild & snapshots (commands; semantics in 03)

`testorama rebuild --storage s3://… [--project] [--from]` → emits `rebuild.report`.
`testorama snapshot` (manual trigger of nightly job), `testorama restore --snapshot s3://…`.
**`restore` = `rebuild` + explicit snapshot selection** (default: newest) through the *same*
importer — there is exactly one snapshot-import path (03 step 4); they cannot disagree.

## Deployment tiers

| Tier | Recipe |
|---|---|
| T0 | one binary/container + SQLite + `data/` volume; compose file shipped in-repo; `docker run` quickstart |
| T1 | compose: core + Postgres + MinIO/S3 (+ optional renderer sidecar); same image, env switches |
| T2 | K8s: stateless replicas, managed PG, S3, Redis pub/sub SSE fanout (05), render queue; Helm chart |

Upgrades: replace binary/image → migrations run on boot (goose, forward-only, guarded);
config dir gets schema-migration notes per release (breaking config = release-notes MAJOR).

## Backup / restore runbook

DB: file copy at rest (SQLite checkpoint) or `pg_dump`. Storage: bucket versioning/rsync.
State snapshots: nightly (03). Restore = fresh install + config from git + rebuild + latest
snapshot. RPO: snapshots nightly + WAL-ish event log? — events are derivable, so RPO is
"last snapshot + raw" (acceptable: aggregates rebuild, triage loses ≤24 h — document it).

## Background jobs (unified model)

All recurring maintenance runs through ONE **job registry** inside `testorama serve` — no
external cron needed, no separate worker binary in the default deployment:

| Job | Default cadence | One-shot CLI |
|---|---|---|
| heartbeat-finisher sweep | 60 s | — (part of live loop, not registry-leased) |
| outbox prune (window) | 5 min | — (part of live loop, not registry-leased) |
| reconcile (case aggregates) | CLI/inline at ingest | `testorama reconcile` (+ `--repair`) |
| audit prune (180 d) | 1 h (RunOnStart, staggered) | `testorama job run audit-prune` |
| GC + retention ladder purge | maintenance window, default daily 02:00 (`TESTORAMA_GC_AT`) | `testorama job run gc [--dry-run]` |
| quota (ledger reconcile + byte-ceiling enforcement) | 1 h (RunOnStart, staggered; `TESTORAMA_QUOTA_INTERVAL`) | `testorama job run quota [--dry-run]` |
| state snapshots | nightly | `testorama project export` (add-state-snapshots; registry job planned) |
| link dead-check | OFF (add-tracker-integrations) | `testorama job run link-check` (planned) |

Rules:
* Each job: name, interval (config/env), **DB lease** — a row in `jobs` (or PG advisory
  lock) claimed with a heartbeat; a second `serve` against the same DB simply doesn't run
  jobs. Accidental double-scheduling is impossible by construction.
* `interval: 0` disables the in-process schedule; the CLI one-shot remains — ops teams that
  prefer central scheduling (system cron, Kubernetes CronJob) run
  `testorama job run <name>` on their own cadence. Both models are first-class.
* Every run writes an audit row + emits a job-finished outbox event (operators can alert on
  `job.gc.finished{deleted=...}`).

**Growth path (no re-architecture):**
* T0/T1: one `serve` does everything (jobs included, lease-guarded).
* T2 multi-replica: same binary, **roles** — `TESTORAMA_ROLES=api` (no jobs) /
  `=worker` (jobs only) / `=all` (default). Workers compete for the same DB leases; exactly
  one runs each job. Heavy one-shots (rebuild, mass purge) stay CLI ops commands.
* Later: if job volume ever outgrows leases (it won't for this workload), the outbox +
  async-worker lane (already used for transforms/exports) is the natural queue — reserved,
  not built.

## Limits (M0 defaults)

Body 100 MB; multipart 20 000 parts; per-file 50 MB; SSE ring 1024; heartbeat timeout 15 min;
per-key rate 100 req/min ingest, 600/min read; disk cap 90% → ingest pause + alarm; audit
retention 180 d.

Phasing: M0 ships precedence + config dir + env + export/import basics; DB-override marking,
`--effective`, doctor, and import diffs land M1+ — none of them block M0.

## Failure modes

| Failure | Behavior |
|---|---|
| Bad YAML pushed | Last-good + alarm + audit; UI banner "config drift: file rejected" |
| Config/DB divergence after manual DB edits | `config export --effective` shows truth; doctor command flags drift |
| Migration failure on upgrade | Abort boot, keep old schema (forward-only + pre-checks); rollback = old binary. After a **successful** migration there is no binary rollback (schema is ahead) — escape is restore-from-backup; one-way door, documented |
| Clock skew (single-box) | NTP assumed; all timestamps stored UTC ms; rebuild sorts by raw-internal timestamps (03) |

## Security notes

Config dir may contain tokens (plugin registration) → `0600`, and the repo pattern is: real
values in env/secret store, git holds structure + non-secrets. `testorama doctor` checks:
loopback+auth-mode, secret file perms, storage reachability, migration state, config drift.

## Open questions

1. Multi-node config reconciliation (T2): config dir via git-sync sidecar? Defer to T2 spec.
2. Webhook out of `config export` for GitOps PRs (export → PR bot)? Nice v1.x.
3. Per-project config namespaces for large orgs (hundreds of projects) — file-per-project
   already scales; UI search later.

## TLS and proxying (decision)

TLS termination belongs to a reverse proxy (Caddy/nginx/traefik — documented
with ready snippets incl. SSE settings); the server is proxy-friendly today
(X-Accel-Buffering: no on streams, TESTORAMA_BASE_URL for external links).
Built-in TLS is a small optional follow-up (static cert/key via
server.tls.cert_file/key_file — stdlib, for proxy-less/airgapped deployments);
ACME is explicitly out (Caddy does it better). Trusted proxies:
server.trusted_proxies CIDR list (default empty — X-Forwarded-For stays
untrusted); when the peer is trusted, client IPs resolve from the forwarded
chain (first untrusted hop) so per-IP rate limiting works behind proxies.
