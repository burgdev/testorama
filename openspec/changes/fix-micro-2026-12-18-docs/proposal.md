# Proposal: fix-micro-2026-12-18-docs

<change type="fix_micro" scope="docs, examples, README">The docs micro of Dec 18: nine documentation items from a user's report on `v0.1.0-alpha.2` — the CI recipes fetch the uploader by a pinned tag (never `releases/latest`), the quick start pins `v0.1.0-alpha.2` and says `:edge` tracks `main`, the README's Docker quick start moves to port 8080 with the sentence that names 8670 as the developer demo recipe's port alone, the upgrade page shows real tags and the version law, the monitoring page gains the Prometheus scrape (the scrape token from a Secret, a ServiceMonitor) and five alerts on registered metrics, the docs index says the pages track `main`, a new Kubernetes page carries the replica statement true to the code, the team-setup page notes the dual-stack banner, and the auth page carries the mint sentence the key-and-error review owed. No pixel moves: docs, the embedded examples and the README alone.</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day. A16: like
items batch into one change, a section per item. A4: this spec states what
each page must say (true to the code, cited by symbol) and which grep holds
it; the mechanics are the implementer's.

THE SOURCES, read first by this lane:

- The user's report on `v0.1.0-alpha.2` (kept verbatim, git-ignored, in the
  worktree's `_work/briefs/user-report-alpha3-1218.md`; items 5, 11 and 12),
  the owner's word: "Make sure to implement all this. Run multiple lanes if
  possible ..". The report's own words this change answers, verbatim (round 1,
  F8: the dispatch had paraphrased the first two):
  - item 5: "The GitLab CI recipe does not work. The documented recipe resolves
    `https://github.com/burgdev/testorama/releases/latest`. There are no
    GitHub releases, only the tags `v0.1.0-alpha.1/2`, so the client download
    fails." and "Change the docs to use a pinned tag, not `latest`."
  - item 11: "The README uses port 8670 and the docs use 8080." "The upgrade
    page uses tags like `v1.9.0` that don't exist." "Add a Kubernetes page
    ... State clearly whether more than one replica is supported, and with
    which tus staging setup."
  - item 12: "Metrics: document a Prometheus scrape (ServiceMonitor with a
    bearer token from a Secret) and alerts worth having."
  (The dispatch's relay — "My recipe uses `scripts/testo.sh` pinned to
  `v0.1.0-alpha.2` instead" — is the master's wording from another channel,
  not the report's; it is kept here as the dispatch's.)
- The master's dispatch (Dec 18): the nine items, the gates, and one boundary
  — "Say NOTHING about a client image or release assets: a sibling change
  (`add-prerelease-client-assets`) brings them and edits this page after
  you."
- THE MASTER's WORDING RULING on item 1 (Dec 18, during this pass): the why
  sentence beside the by-tag fetch must stay true after the sibling change
  lands (it publishes a GitHub prerelease, marked as prerelease, for each
  alpha tag). Write it as: a prerelease is never `releases/latest` (that
  redirect resolves to the latest FULL release only), so the recipe pins a
  tag. Never "pre-releases publish images and tags only" — the brief's own
  phrase, withdrawn by this ruling.
- Opus's ruling told to the owner with alpha.2 (the ledger of Dec 18, 15:38):
  the docs site tracks `main`, not the shipped images — "a standing policy
  the owner never stated; a 'tracks `main`' line owed in the docs".

THE FACTS, read from the tree at `2095ffa2` (`main` at the dispatch; the
lane's reads are in `~/.tmp-ci/docs-micro-1218-logs/02-reads.log`):

- `releases/latest` resolves to the latest FULL release only (GitHub's
  rule: prereleases and drafts are never "latest"). Today, with no full
  release, it falls back to the releases LIST (one hop to
  `/burgdev/testorama/releases`): no tag, and the old recipe's
  `sed 's|.*/tag/||'` yields none. Raw by tag answers 200 with no redirect
  (`01-url-probes.log`); the tag `v0.1.0-alpha.2` carries
  `scripts/testo.sh` and `.github/actions/upload/action.yml`.
- The images: `Dockerfile` (`USER nonroot` = uid 65532, the bare binary as
  entrypoint, no shell), `docker/Dockerfile.ui` (`USER 101`, `EXPOSE 8080`).
  The binary's default bind is `127.0.0.1:0` (`internal/config`), so a
  container must set `TESTORAMA_ADDR`.
- `8670` is the justfile's `demo_port` ("8670 (not the crowded 8080)");
  `DEVELOPMENT.md`'s demo section says the same. Every docs page uses 8080.
- The version law is `DEVELOPMENT.md`'s Bump rules table; the release
  recipe's bump base is the latest STRICT tag (`v0.0.0` before the first
  stable — prereleases never feed the math), so the next stable computes to
  `v0.1.0` from today's tags (the brief's parenthetical "`v0.2.0`" is
  corrected below).
- The M0 metric set: `NewMetrics` (`internal/obs/metrics.go`) and the
  scrape-time collectors (`internal/obs/collector.go`) — 19 names;
  `testorama_up` is set to 1 once and never to 0.
- The replica truth, by symbol: `migrateAtBoot` and `(*db.DB).Migrate` (no
  locker), `(*Registry).RunOnce` (the job lease), `(*Manager).finishTimedOut`
  (the claim), `internal/live/bridge.go` (LISTEN/NOTIFY), `SessionStore`
  (peppered rows), `(*Server).tusStagingDir` (a local directory),
  `internal/auth/oidc.go` and `internal/mcp/hosted.go` (state in memory),
  `handleRemoteImportStatus` falling back to `writeImportJobDurable` (a
  remote import's live state on the replica that runs it).

The change is built on `2095ffa2` in a private clone; the worktree is
read-only. The report's hostnames never reach the committed tree (the
forbidden list lives in the lane's logs, never in this folder).

## The zone (the implementation's files; the spec pass touched the change folder alone)

| File | Items |
| --- | --- |
| `docs-site/docs/send-results/ci.md` | 1 |
| `examples/ci/gitlab-ci.yml`, `examples/ci/Jenkinsfile`, `examples/ci/github-actions.yml`, `examples/ci/README.md` | 1 (the snippets ci.md embeds) |
| `docs-site/docs/quick-start.md` | 2 |
| `docs-site/docs/self-hosting/install.md`, `docs-site/docs/self-hosting/serverless.md`, `examples/config/volume-watch/docker-compose.yml` | 2 (the same pin; see "silent on") |
| `README.md` | 2, 3 |
| `docs-site/docs/self-hosting/upgrade.md` | 4, 7 (one link) |
| `docs-site/docs/self-hosting/monitoring.md` | 5, 7 (one link) |
| `docs-site/docs/index.md` | 6, 7 (the index link) |
| `docs-site/docs/self-hosting/kubernetes.md` (NEW), `docs-site/sidebars.ts` | 7 |
| `docs-site/docs/self-hosting/set-up-for-your-team.md` | 8 |
| `docs-site/docs/self-hosting/auth.md` | 9 |

Zero `web/src`, zero Go, zero migrations, zero config: an empty diff under
`web/src` is the A18 proof (the code review alone is owed).

## The items (spec-as-list — a section per item, with its pin)

Every pin is a command over the tree; every mutant is applied to a scratch
copy, reds at its pin, and is restored. The strict docs build
(`./devtool docs build`) is every item's gate: the pages are MDX, the
examples embed through the snippet seam with `check_paths`, and a broken
link or snippet fails it.

### 1. The CI recipes fetch the uploader by a pinned tag (`ci.md` and `examples/ci/`)

**Source**: the report's item 5; the boundary "say nothing about a client
image or release assets".

**As it stands**: ci.md's "The client binary" item says the recipes resolve
the latest release first ("GitLab and Jenkins resolve the tag from the
`releases/latest` redirect, then fetch the versioned archive with curl"),
and the three embedded files carry that: GitLab's and Jenkins' `run`
snippets download `testo-client` through `releases/latest` and
`releases/download`, GitHub Actions' `run` snippet through `gh release
download`; the three `fallback` snippets fetch `raw/main/scripts/testo.sh`
("pin the URL to a release tag in real use") or the action `@main`. None of
the `run` snippets works today: there is no release to download from, and no
URL a plain curl can fetch a client binary from at a prerelease tag. The
framing presupposes them: the page's intro ("The `testo run` recipes wrap a
test command…"), the table's `scripts/testo.sh` row ("the fallback recipes
below"), each system's lead-in ("The zero-binary fallback …"), and the
examples' `:run`/`:fallback` markers.

**What changes**: one recipe per CI system, the `scripts/testo.sh` one,
fetched BY TAG through a pinned tag variable — `TESTORAMA_TAG: "v0.1.0-alpha.2"`
in GitLab, an `env.TAG`/parameter in Jenkins, `@v0.1.0-alpha.2` on the
action in GitHub Actions — from the raw-by-tag URL
(`https://raw.githubusercontent.com/burgdev/testorama/${TESTORAMA_TAG}/scripts/testo.sh`).
The three `run` snippets and ci.md's binary-download prose go, and the
framing that presupposed them goes with them (round 1, D2): the bash
uploader is presented as THE recipe per system — the page's intro, the
table's `scripts/testo.sh` row (no "the fallback recipes below"), each
system's lead-in (no "The zero-binary fallback") and `examples/ci/README.md`
reworded, the examples' snippet markers renamed (the name is the
implementer's) — while the table's three rows stay as the tool matrix with
`testo run` linked to [CLI](cli.md). The page's "what a job needs" names the
uploader (`scripts/testo.sh`: bash, zip, curl or wget), the server URL and
the key, and the page says NOTHING on where a binary comes from — in
particular not "no client binary is published yet", which goes false the
day `add-prerelease-client-assets` lands, against the master's own ruling
on the why-sentence. One sentence why, in the
master's wording: a prerelease is never `releases/latest` (that redirect
resolves to the latest full release only), so the recipe pins a tag — a
sentence that stays true the day the sibling change publishes prereleases.
`examples/ci/README.md` describes the one snippet per file.

**Pin**: P1a `grep -rnE 'releases/latest|releases/download|gh release
download|raw/main|@main\b' examples/ci/` = 0 lines; P1b the raw-by-tag URL
in GitLab and Jenkins and `@v0.1.0-alpha.2` on the action; P1c every tag the
recipes name exists and carries the file (`git cat-file -e
"$tag:scripts/testo.sh"`, `git cat-file -e
"$tag:.github/actions/upload/action.yml"`); P1d ci.md names
`releases/latest` on exactly one line and that line reads "latest full
release", and the page never says "publish images and tags only" (the
master's ruling); P1e ci.md carries none of "client image", "release
assets", `ghcr.io/burgdev/testo-client`; P1f `grep -ci fallback
docs-site/docs/send-results/ci.md` = 0.

**Mutants**: M1 `raw/main` back in GitLab → P1a; M2 the `releases/latest`
lookup back in Jenkins → P1a; M3 `@main` back on the action → P1a; M4 the
tag changed to a tag that does not exist → P1c; M5 a sentence promising a
client image → P1e; M27 the prose's lookup sentence back ("resolve the tag
from the `releases/latest` redirect") → P1d; M28 the why sentence's
withdrawn phrase back ("publish images and tags only") → P1d; M29 the
"zero-binary fallback" lead-in back → P1f.

### 2. The quick start pins `v0.1.0-alpha.2` and says `:edge` tracks `main`

**Source**: the report's item 11 (the master: "alpha.2 is out"); the
ledger's "`:edge` continues to track `main`".

**What changes**: `quick-start.md`'s Docker command pins
`ghcr.io/burgdev/testorama:v0.1.0-alpha.2`; its tag-policy block ends with
one sentence in plain words — `:edge` tracks `main` (rebuilt when a merge
carries the `BUILD:docker` label, `.github/workflows/docker.yml`), so it is
the image to run when following these pages between releases; a tag runs
its release. The same pin, every command a reader copies: `install.md`'s
Docker command, `serverless.md`'s `# or:` line, and the volume-watch compose
example (`examples/config/volume-watch/docker-compose.yml`, embedded in
`send-results/volume.md`). Prose that names `v0.1.0-alpha.1` as an example
of a prerelease stays (true), and so does upgrade.md's history note ("from
`v0.1.0-alpha.1` or earlier: its container port moves from 80 to 8080").

**Pin**: P2a every `ghcr.io/burgdev/testorama…:` tag in quick-start.md is
`v0.1.0-alpha.2`; P2b quick-start.md contains "`:edge` tracks `main`";
P2c no command or `image:` line under `README.md`, `docs-site/docs/`,
`examples/` names `v0.1.0-alpha.1` (`grep -rnE
'ghcr.io/burgdev/testorama[a-z-]*:v0\.1\.0-alpha\.1'` = 0); P2d every image tag quick-start.md pins exists (`git cat-file -e "$tag^{commit}"`).

**Mutants**: M6 quick-start's tag back to alpha.1 → P2a, P2c, P3c (the
README's tag no longer equals it); M6b quick-start's tag changed to
`v0.2.0`, a tag that does not exist → P2a, P2d; M7 the `:edge` sentence
removed → P2b; M8 install.md's tag back → P2c.

### 3. The README's Docker quick start agrees with the docs on the port

**Source**: the report's item 11 ("The README uses port 8670 and the docs
use 8080").

**What changes**: `README.md`'s Docker quick start publishes
`127.0.0.1:8080:8080` with `TESTORAMA_ADDR=0.0.0.0:8080` and pins the same
tag as quick-start.md (item 2), and carries the one sentence that explains
both ports: the server listens on the port `TESTORAMA_ADDR` names — `8080`
in every command the docs show (the single-binary image has no `EXPOSE`;
8080 is the docs' convention and the UI image's port); `8670` is only the
developer demo recipe's port (`just demo`, `DEMO_PORT`).

**Pin**: P3a README.md carries `127.0.0.1:8080:8080` and
`TESTORAMA_ADDR=0.0.0.0:8080`; P3b every line of README.md that carries
`8670` carries `demo` too, and at least one does; P3c README.md's image tag
equals quick-start.md's.

**Mutants**: M9 the `-p` line back to 8670 → P3a, P3b; M10 the sentence
removed → P3b.

### 4. The upgrade page shows real tags and the version law

**Source**: the report's item 11 ("tags like `v1.9.0` that don't exist").

**What changes**: the basic upgrade moves between two tags that exist
(`v0.1.0-alpha.1` → `v0.1.0-alpha.2`) with "replace the tags with yours";
the migrate Job example carries `v0.1.0-alpha.2` on its image line and a
name spelled from it. One sentence states the version law in
`DEVELOPMENT.md`'s words (Bump rules): on the `0.x` line a breaking release
bumps the minor and everything else is a patch (a minor for features), so
no `v1.x` tag is cut before the `1.0` line. The page states the law, not a
number: the release recipe computes the next version from the latest strict
tag, which is `v0.0.0` today.

**A correction to the brief**: it reads "the next stable is `v0.2.0` by the
breaking law". The recipe's bump base is the latest STRICT tag
(`justfile`, `_release-cut`: "v0.0.0 before the first release … prerelease
tags never feed the version math"), so `just release cut minor` from
today's tags yields `v0.1.0`. A page printing `v0.2.0` as the next stable
would print another tag that does not exist — the defect this item cures.
The brief's "Compose example's version line" is the migrate Job's `image:`
line: upgrade.md carries no Compose example.

**Pin**: P4a `grep -cE 'v1\.[0-9]+\.[0-9]+' upgrade.md` = 0; P4b every
`ghcr.io/burgdev/testorama…:v…` tag on the page exists (`git cat-file -e
"$tag^{commit}"`); P4c the page names `DEVELOPMENT.md` and its Bump rules.

**Mutants**: M11 `v1.9.0` back → P4a; M12 the Job's tag changed to one that
does not exist → P4b.

### 5. The monitoring page: the scrape and the alerts (`monitoring.md`)

**Source**: the report's item 12; the master: "the global scrape token; the
admin token also works but never belongs in a scrape config"; "each on a
metric name that EXISTS in the M0 set".

**What changes** (the "Metrics and tracing" section grows; the health
endpoints table and the two probe blocks stay): `/metrics` takes the bearer
token `TESTORAMA_METRICS_TOKEN` — set it on the server, keep it in a
Secret; the admin token also answers (`(*Server).scrapeAuth`,
`internal/server/routes_obs.go`: the global scrape token or the admin
token, never a project-scoped key) but never belongs in a scrape
configuration: it carries full rights and rotates. One Prometheus scrape
configuration (`authorization: {type: Bearer, credentials_file: <the Secret's
mounted key>}`) and one ServiceMonitor (`monitoring.coreos.com/v1`, the
endpoint's `authorization: {type: Bearer, credentials: {name: <Secret>,
key: token}}`). `/healthz` stays liveness, `/readyz` readiness (the page's
rows; `handleHealthz`, `handleReadyz`). Five alerts, each on a registered
name with the label values the binary writes:

All five names are registered by `NewMetrics` (`internal/obs/metrics.go`);
the last column is the writer that sets the label values.

| Alert | Expression | Written by (label values) |
| --- | --- | --- |
| the instance is missing | `absent(testorama_up)` for 5m | set to 1 once at construction, never to 0 — so never `== 0` |
| storage errors | `sum by (backend, op) (rate(testorama_storage_ops_total{outcome="error"}[5m])) > 0` for 10m | `(*Metrics).StorageOp` (`ok` or `error`) |
| uploads rejected | `sum(rate(testorama_ingest_uploads_total{outcome="rejected"}[15m])) > 0` | `(*Metrics).IngestUpload` (`ok`, `rejected`, `quarantined`) |
| a job failing | `sum by (job) (increase(testorama_job_finished_total{outcome="error"}[1h])) > 0` | `(*Registry).RunOnce` through `JobFinishedEvent` (`ok`, `error`, `busy`) |
| a quota scope that cannot shrink | `max by (scope, project) (testorama_quota_unreachable) == 1` | the quota job (`scope`, `project`) |

**Pin**: P5a the page carries `TESTORAMA_METRICS_TOKEN`, `kind:
ServiceMonitor`, `type: Bearer`, a `credentials` Secret name; P5b the
never-sentence ("never belongs in a scrape configuration" or "never goes
into the configuration"); P5c every `testorama_[a-z_]+` token on the page
is a name `NewMetrics` or the collectors register (`comm -23` of the two
sorted sets is empty); P5d `absent(testorama_up)` present and
`testorama_up == 0` absent; P5e the `/healthz`-liveness and
`/readyz`-readiness rows remain.

**Mutants**: M13 an invented name (`testorama_disk_full`) in an alert →
P5c; M14 `testorama_up == 0` → P5d; M15 the never-sentence removed → P5b;
M15b a probe row (`GET /healthz` liveness or `GET /readyz` readiness)
removed → P5e.

### 6. The docs index: the pages track `main` (`docs-site/docs/index.md`)

**Source**: Opus's ruling (above); the brief's item 6.

**What changes**: one line after the index's opening paragraph: these pages
track `main`, not a shipped image — built from the development branch on
every push (`.github/workflows/docs.yml`; no handbook version is cut,
`docs-site/versions.json` is empty), a tagged release may lack what a page
describes, and `:edge` is the image that follows `main`.

**Pin**: P6a exactly one line of index.md matches `track[s]* `main`` and it
carries `:edge`.

**Mutant**: M16 the line removed → P6a.

### 7. The Kubernetes page (NEW `self-hosting/kubernetes.md`)

**Source**: the report's item 11 (the Deployment facts: uid 65532, a
read-only root filesystem with emptyDirs for `/tmp` and the tus staging
dir, `Recreate` while migrations run at start, the probes on `/healthz` and
`/readyz`, Postgres in the C collation, S3 with path style, OIDC as a
public PKCE client) and the brief: "THE REPLICA STATEMENT must be TRUE to
the code". The master: "a page, not a book".

**What changes** — the page's content, in order:

1. **The Deployment** (the single-binary image at `v0.1.0-alpha.2`, `args:
   ["serve"]`): `securityContext` `runAsUser`/`runAsGroup` 65532,
   `readOnlyRootFilesystem: true`, no privilege escalation, all capabilities
   dropped; `emptyDir` mounts at `/tmp` (with S3 storage every object put is
   spooled through the OS temp dir — `(*S3).Put` → `spoolHash`,
   `internal/storage/s3.go` — so size it for the largest upload in flight
   and for a remote import's staged files, bounded by its caps)
   and at the tus staging directory (`TESTORAMA_TUS_STAGING_DIR` on an
   `emptyDir`); `TESTORAMA_ADDR=0.0.0.0:8080` (the binary's default is
   `127.0.0.1:0`, `internal/config`); `strategy: Recreate` (below);
   `httpGet` probes `/healthz` (liveness) and `/readyz` (readiness) on 8080
   (`handleHealthz` answers from the first microsecond; `handleReadyz` →
   `obs.Readiness.Check`: db ping, storage HEAD, config, migrations, with
   the reason codes `db-ping`, `storage-unreachable`, `config-invalid`,
   `migrations-behind-binary`); container port 8080; `TESTORAMA_BASE_URL`
   and `TESTORAMA_TRUSTED_PROXIES` for the ingress ([Reverse
   proxies](reverse-proxy.md)); the secret variables (`TESTORAMA_KEY_PEPPER`,
   `TESTORAMA_ADMIN_TOKEN` when used, `AWS_ACCESS_KEY_ID`,
   `AWS_SECRET_ACCESS_KEY`) through `secretKeyRef` with placeholder names.
2. **Postgres in the C collation**: the database-level statement of
   [Database and storage](database-storage.md) (`CREATE DATABASE …
   LC_COLLATE 'C' LC_CTYPE 'C' TEMPLATE template0`), the `postgres` image's
   `POSTGRES_INITDB_ARGS` (`--encoding=UTF8 --lc-collate=C --lc-ctype=C`),
   and CloudNativePG's `bootstrap.initdb` `localeCollate`/`localeCType`
   (their defaults are `C`). The server warns on every boot when
   `lc_collate` is not `C` (`warnNonCCollation`).
3. **S3 with path style**: `TESTORAMA_STORAGE=s3://<bucket>/<prefix>?region=…&endpoint=…&pathstyle=1`,
   credentials from a Secret; no disk-cap alarm with S3.
4. **Single sign-on as a public PKCE client**: `TESTORAMA_OIDC_ISSUER_URL`
   and `TESTORAMA_OIDC_CLIENT_ID`, the redirect URI
   `https://<host>/api/v1/auth/oidc/callback`, no client secret
   (`internal/auth/oidc.go`); at Zitadel the application type User Agent and
   the authentication method None.
5. **The UI**: the single binary serves it on 8080 (the recommendation), or
   the `testorama-ui` image in its `proxy` variant as a second Deployment
   in front — uid 101, port 8080, `/tmp` and `/etc/nginx/conf.d` writable
   at start (`docker/ui-init.sh`) — behind the same ingress.
6. **Migrations** (round 1, D1 — the record's text): "`Recreate` makes
   every old pod exit before a new one boots (no old binary serves the new
   schema) — but the new pods boot together and each migrates, so at two
   or more replicas run the migrate Job and start the pods with
   `--no-migrate` ([Upgrade](upgrade.md#controlled-migrations-fleets))".
   Why both new pods migrate: each runs `serve` → `migrateAtBoot` →
   `(*db.DB).Migrate` → goose's provider with no locker, and goose's
   version table has no uniqueness on `version_id` (a read-before-apply
   list, not a guard). Adding a replica of the image already running
   applies nothing: goose's `Up` returns when nothing is pending.
7. **THE REPLICA STATEMENT**, each clause cited by symbol:
   - **Migrations take no cross-instance lock.** `serve` migrates before it
     binds (`migrateAtBoot`, `internal/commands/full`) and `(*db.DB).Migrate`
     builds goose's provider with no locker (`internal/db`; goose v3.30.2:
     "If WithSessionLocker is not called, locking is disabled"). Pods that
     boot together on a new schema race one migration; a rolling update
     serves the old image on the new schema while the new pod migrates.
   - **Background jobs run on exactly one replica at a time**: every pass
     claims a database lease under a heartbeat (`(*Registry).RunOnce`,
     `internal/ops/jobs.go`: "any number of workers may run Start
     concurrently — exactly one executes each job"). A remote import's live
     status is read in full only from the replica that runs it; any other
     replica answers from its database row (`handleRemoteImportStatus`
     falling back to `writeImportJobDurable`,
     `internal/server/routes_remoteimport.go`; the import's progress rides
     the outbox to every replica).
   - **An abandoned live test run is finished by a claim-shaped update**
     (`(*Manager).finishTimedOut`, `internal/live/finisher.go`): the
     replica that loses the claim changes nothing.
   - **Live events reach every replica**: each tails the event outbox, and
     on Postgres `TESTORAMA_SSE_NOTIFY=auto` (the default) adds
     LISTEN/NOTIFY (`internal/live/bridge.go`: "ingest on instance A reaches
     SSE clients connected to instance B").
   - **Sessions and API keys are database rows** hashed with
     `TESTORAMA_KEY_PEPPER` (`internal/auth/sessions.go`): every replica
     runs the same pepper and, when set, the same admin token. Per-IP rate
     limits count per replica (`IPRateLimiter`).
   - **The tus staging directory is one replica's local disk**
     (`(*Server).tusStagingDir`, `internal/server/tus.go`: explicit
     `TESTORAMA_TUS_STAGING_DIR`, else `tus-staging` inside the fs storage
     root, else the OS temp dir with a boot warning). A creation answers a
     relative URL, so behind a load balancer a resume may reach another
     replica: with
     per-replica staging that replica answers 404 and the client starts the
     upload again; with `TESTORAMA_TUS_STAGING_DIR` on a volume every
     replica mounts, any replica continues any upload (tusd's file locker
     takes advisory file locks beside the staged files,
     `filelocker.New(dir)`). Batch uploads never touch it (the `testo`
     clients route files above `--tus-threshold`, 10 MB, through tus).
   - **Single sign-on and the hosted MCP endpoint keep their state in
     memory**: a sign-in round-trip's PKCE verifier exists only on the
     replica that started it (`internal/auth/oidc.go`: "State is IN MEMORY
     by decision … multi-instance scale-out would revisit this"), and the
     hosted MCP transport's sessions likewise (`internal/mcp/hosted.go`,
     `WithStateful(true)`): with more than one replica the ingress keeps a
     client's requests on one replica (session affinity), or a sign-in
     fails at its callback.
   - **The count** (round 1, D1 and F2/F5; THE MASTER's RULINGS, Dec 18):
     the code's truth with its conditions, never a product promise — so no
     blessing is needed for the page to say it; the owner reads it at the
     landing. On Postgres and S3, two or more replicas run against one
     database and one bucket — with migrations run once — at two or more
     replicas through the migrate Job and `--no-migrate`
     ([Upgrade](upgrade.md#controlled-migrations-fleets)); `Recreate` alone
     only keeps the old binary off the new schema, because the new pods
     boot together and each migrates — with `TESTORAMA_TUS_STAGING_DIR` on
     a volume every replica can mount at once (ReadWriteMany — an
     `emptyDir` is one pod's, a ReadWriteOnce PVC one node's) when an
     interrupted resumable upload must survive a replica change, or
     per-replica staging otherwise (accepting a restart from byte zero);
     and with session affinity for single sign-on and the hosted MCP
     endpoint — a DEPLOYMENT REQUIREMENT of two or more replicas today
     (the sign-in state is in memory by a recorded decision,
     `internal/auth/oidc.go`), whose cure as a code fix is queued as its
     own change (the queued list below). On SQLite, one replica (a code
     fact: one writer on a local file); on `fs://` storage, one replica as
     a deployment fact — the database file and the blobs are the pod's own
     (`fs://` on a shared volume is not a tested setup). Postgres and S3
     are the path to more.

**Nothing from the report's deployment**: placeholders only
(`testorama.example.com`, a bucket named `testorama`); the report's
hostnames, service names, address range and project name are a forbidden
list in the lane's logs (`forbidden-strings.txt`), never in this folder.

**Registered**: `docs-site/sidebars.ts` (Self-hosting, after
`self-hosting/reverse-proxy`), the "Host it" door of
`docs-site/docs/index.md`, and one link each where the handbook already
talks Kubernetes: install.md's Next steps, upgrade.md's fleet section,
monitoring.md's probe block.

**Pin**: P7a the page exists and `sidebars.ts` and index.md name it; P7b
`grep -ciF -f forbidden-strings.txt kubernetes.md` = 0; P7c the Deployment
YAML, parsed (PyYAML `safe_load`): `runAsUser` 65532,
`readOnlyRootFilesystem` true, an `emptyDir` volume mounted at `/tmp` and
one at the path `TESTORAMA_TUS_STAGING_DIR` names, `strategy.type`
`Recreate`, the probes' `httpGet.path` `/healthz` and `/readyz` on 8080,
`TESTORAMA_ADDR=0.0.0.0:8080`, `serve` in `args`; P7d the page carries
`POSTGRES_INITDB_ARGS`, `pathstyle=1`, `/api/v1/auth/oidc/callback`, `User
Agent`; P7e every citation of the replica statement holds — the page
names the token on the left and the tree carries the evidence on the right
(today, all eleven hold):

| the page names | the tree carries |
| --- | --- |
| `migrateAtBoot` | `internal/commands/full/serve.go`: `func migrateAtBoot(` |
| `(*db.DB).Migrate` | `internal/db/db.go`: `goose.NewProvider(dialect, d.Write, mfs)` and no goose option |
| `(*Registry).RunOnce` | `internal/ops/jobs.go`: `func (r *Registry) RunOnce(` |
| `(*Manager).finishTimedOut` | `internal/live/finisher.go`: `func (m *Manager) finishTimedOut(` |
| `bridge.go` | `internal/live/bridge.go`: `const NotifyChannel` |
| `sessions.go` | `internal/auth/sessions.go`: `HashToken(s.pepper, token)` |
| `(*Server).tusStagingDir` | `internal/server/tus.go`: `func (s *Server) tusStagingDir(` |
| `oidc.go` | `internal/auth/oidc.go`: `State is IN MEMORY` |
| `hosted.go` | `internal/mcp/hosted.go`: `WithStateful(true)` |
| `spoolHash` | `internal/storage/s3.go`: `func spoolHash(` and `os.CreateTemp` |
| `routes_remoteimport.go` | `internal/server/routes_remoteimport.go`: `func (s *Server) handleRemoteImportStatus(` and `func (s *Server) writeImportJobDurable(` |

P7f the page is at most 240 lines (the longest
self-hosting page today is 194).

**Mutants**: M17 `RollingUpdate` → P7c; M18 `readOnlyRootFilesystem: false`
→ P7c; M19 the `/tmp` mount dropped → P7c; M20 a real hostname planted →
P7b; M21 a cited symbol renamed on the page (`migrateAtBoot` →
`migrateOnBoot`) → P7e; M22 the readiness probe on `/healthz` → P7c.

### 8. The team-setup page: the banner's other spelling (`set-up-for-your-team.md`)

**Source**: the landed `fix-pg-s3-blockers` ruling (C3: "a wildcard bind
prints the listener's own report — `http://0.0.0.0:8080`, or
`http://[::]:8080` on a dual-stack host"; "The docs' example lines stay as
printed").

**What changes**: one note after the bind example's console block: the
banner prints the address the listener reports (`listenerURL`,
`internal/commands/full/serve.go`), so a dual-stack host prints
`http://[::]:8080` for the same `0.0.0.0:8080` bind. The example line
itself stays. (Evidence: the built binary on `0.0.0.0:0` printed
`http://[::]:45087` on this host — `~/.tmp-ci/fix-pg-s3-logs/impl-50-banner-wildcard.log`;
`TestServingBannerStatesTheRealBindAddress` pins both spellings.)

**Pin**: P8a the page carries `[::]:8080` and still carries, unchanged,
`serving on http://0.0.0.0:8080 (db=sqlite storage=fs auth=keys)`.

**Mutants**: M23 the note removed → P8a; M24 the example line changed to
`[::]:8080` → P8a.

### 9. The auth page: the mint sentence (`auth.md`)

**Source**: the key-and-error change's review (`fix-alpha3-key-and-error-contract`,
tasks 1.7: the line "for the master to fold, after the paragraph 'Personal
access tokens (`POST /api/v1/me/tokens`) are capped at mint to your own
scopes …'"), owed by that change's landing; true to the code
(`handleKeyCreate`, `internal/server/routes_admin.go`; `handlePATMint`,
`internal/server/routes_users.go`: both answer `data` with the token beside
the record and the top-level `token`).

**What changes**: exactly this sentence, as one paragraph after that
paragraph: "Every mint (`POST /api/v1/admin/keys`, `POST /api/v1/me/tokens`)
answers the new key under `data` with its plaintext token beside it, as
`data.token`; the top-level `token` carries the same value for older
clients and is removed in the first release cut on or after 2027-02-15.
The token is shown exactly once: store it now ([Set up for your
team](set-up-for-your-team.md#3-mint-a-key-for-ci))."

**Pin**: P9a the page's text with its line breaks collapsed to single
spaces carries the sentence exactly once, and the text immediately before
it ends with "the natural agent credential
([MCP](../developers/mcp.md))." (the cap paragraph's last words).

**Mutants**: M25 the sentence moved before the paragraph → P9a (the
adjacency); M26 one word changed ("older clients" → "old clients") → P9a.

## Spec deltas (the ruling)

ONE delta file under `docs`,
`openspec/changes/fix-micro-2026-12-18-docs/specs/docs/spec.md`, through the
rooted assembler (`~/.tmp-ci/docs-micro-1218-logs/build-deltas.py`, not
committed; the micro-1217b lineage re-rooted, with the ci-e2e lane's ADDED
leg). The previous letter is cut from the root's own history
(`2095ffa2:openspec/specs/docs/spec.md`).

- **MODIFIED** — `Container image tags and user-facing quickstart examples
  match the release workflows and binary` (the nearest requirement; items
  1–4), carried whole: three declared spans, each asserted to occur once —
  the alpha-day scenario's example tag moves `v0.1.0-alpha.1` →
  `v0.1.0-alpha.2` (ONE word, declared, replaced); one paragraph inserted
  after the letter's second paragraph (the port law: 8080 in every quick
  start, 8670 the demo recipe's port alone; the fetch law: by a pinned tag,
  never `releases/latest`; the upgrade law: existing tags as commands, the
  version law stated, never `v1.x`); one scenario appended ("The README and
  the handbook agree on the port and the fetch"). The gate line reads
  `declared spans 3, replaced words 1 (declared), lost words 0`, rc 0.
- **ADDED** — three true additions (absent from the root spec): "The
  Kubernetes page matches the images and states the replica truth" (item
  7, two scenarios), "The monitoring page documents the scrape and the
  alerts the metrics support" (item 5, two scenarios), "The handbook states
  which code it tracks and which address the banner prints" (items 6 and
  8, one scenario each).
- **Item 9 writes no letter**: the law it answers is the key-and-error
  change's own `docs` delta ("Guides-first documentation": "a guide that
  shows a key or a personal token being minted shows the 201 answer as the
  server sends it … and names `data.token` as the field to read";
  `openspec/changes/fix-alpha3-key-and-error-contract/specs/docs/spec.md`,
  landed in PR #38, not yet archived). Two live deltas on one letter would
  collide at the archive; this change folds the sentence and leaves that
  requirement to its owner.

The root spec is not this change's to edit; the delta is re-derived into it
at the archive.

## The pins and the mutants (docs: greps over the tree, each mutant red, then restored)

| Pin | Red by |
| --- | --- |
| P1a no `releases/*`, `gh release`, `raw/main`, `@main` under `examples/ci/` | M1, M2, M3 |
| P1b the raw-by-tag URL; the action at `@v0.1.0-alpha.2` | M1, M3 |
| P1c every recipe tag exists and carries the file | M4 |
| P1d ci.md's one `releases/latest` line reads "latest full release"; the withdrawn phrase absent | M27, M28 |
| P1e no client image or release assets named | M5 |
| P1f no "fallback" on ci.md | M29 |
| P2a–P2d the quick-start pin; the `:edge` sentence; no alpha.1 command; the tag exists | M6, M6b, M7, M8 |
| P3a–P3c the README's port, its one 8670 sentence, the tag equal to quick-start's | M6, M9, M10 |
| P4a–P4c no `v1.x`; every tag exists; the law named | M11, M12 |
| P5a–P5e the scrape tokens; the never-sentence; registered names only; `absent()`; the probe rows | M13, M14, M15, M15b |
| P6a the one "tracks `main`" line | M16 |
| P7a–P7f the page registered; no report identifier; the Deployment's facts; the four tokens; the eleven citations; the length | M17–M22 |
| P8a the note and the unchanged line | M23, M24 |
| P9a the exact sentence, once, after the cap paragraph | M25, M26 |

## What the brief was silent on, and this lane's decision (for the review)

- **The `testo-client` download recipes** (item 1): the brief names
  `releases/latest`; the GitHub Actions `run` snippet (`gh release
  download`) fails the same way, and no curl-able URL serves a client
  binary at a prerelease tag. The three `run` snippets fold into the one
  by-tag `scripts/testo.sh` recipe per system; the binary path stays a
  table row and a link to the CLI page; `add-prerelease-client-assets`
  restores a download recipe when the assets exist. Alternative refused:
  keeping the `run` snippets with a "needs a release" caveat — that talks
  about release assets and stays broken to copy.
- **The pin's reach** (item 2): the brief names quick-start.md; the same
  pin stands in three more commands (install.md, serverless.md, the
  volume-watch compose). Absorbed by A16 (one class, one lane): three
  one-word edits. The master may strike them.
- **The README's tag** (item 3): "agree with the docs" reads as the port
  and the tag; the README pins what quick-start.md pins.
- **"the next stable is `v0.2.0`"** (item 4): corrected above — the page
  states the law, not a number.
- **"the Compose example's version line"** (item 4): upgrade.md has no
  Compose example; read as the migrate Job's image line.
- **The alerts' list** (item 5): five, the ones an operator acts on; the
  liveness alert is `absent(testorama_up)` because the gauge never reads
  0. `testorama_testrun_success_ratio` was left out: a low ratio is the
  product's news, not an operator's alert.
- **The registration** (item 7): the sidebar entry, the index's "Host it"
  door, and a link from the three pages that already talk Kubernetes. The
  docs spec's "llms.txt index" has no generator in the tree (none in the
  docs site's package, config or justfile) — nothing to register in.
- **The tus staging path on the page**: the docs' own convention (`/data`,
  an `emptyDir`), not the report's path.
- **CloudNativePG**: the brief names `POSTGRES_INITDB_ARGS`; that variable
  is the `postgres` image's. CloudNativePG's initdb bootstrap takes
  `localeCollate`/`localeCType` (defaults `C`) — the page names both, and
  the database-level statement that works on any Postgres.
- **The count's wording and the session-affinity clause** (item 7; THE
  MASTER's RULINGS, Dec 18, after round 1): the replica statement states
  the CODE's truth with its conditions, never a product promise — so no
  blessing is needed for the page to say it; the owner reads it at the
  landing. Session affinity for single sign-on is stated as a DEPLOYMENT
  REQUIREMENT of two or more replicas today (the sign-in state is in
  memory by a recorded decision), and its cure as a code fix is QUEUED as
  its own change (the queued list below). The report runs single sign-on
  behind an ingress; the existing serverless page's "Multi-instance
  correctness" section does not carry the clause (returned below).

## Returned to the queue (named, never dropped)

- **`serverless.md`'s "Multi-instance correctness"** lacks the sign-in and
  MCP clause item 7 states. A VERBATIM-TRIVIAL fold for the master (one
  bullet after "Live test runs"): "**Single sign-on and the hosted MCP
  endpoint** keep their state in memory (`internal/auth/oidc.go`,
  `internal/mcp/hosted.go`): with more than one instance, keep a client's
  requests on one instance (session affinity), or a sign-in fails at its
  callback."
- **The quick-start's and install.md's "releases page" prose** ("during
  prereleases … binaries attach to the release workflow run instead"):
  release assets, which this micro may not describe; `add-prerelease-client-assets`
  owns the sentence when the assets exist.
- **The sign-in state in the database** — THE MASTER's RULING (Dec 18):
  the session-affinity requirement's cure is a code fix, queued as its
  own change: the sign-in round-trip's state persisted so any replica
  finishes a login (the hosted MCP transport's sessions with it); until
  it lands, the page states the requirement.
- **A Helm chart or Kustomize base** (the report's item 13): a packaging
  decision awaiting the owner (`add-helm-chart`).
