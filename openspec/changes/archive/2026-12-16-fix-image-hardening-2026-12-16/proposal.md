# Proposal: fix-image-hardening-2026-12-16

<change type="fix" scope="docker, examples, docs, ci-release, cli">Trivy's nightly scan of Dec 15 left eight open code-scanning alerts on `main`, and the owner's rulings of Dec 16 close them all in this change: the UI image runs unprivileged from start to finish on nginx's own unprivileged build, now the numbered `1.30` line pinned by digest (DS-0002, HIGH); the two server images move to the supported distroless line, `static-debian13:nonroot`, pinned by digest (the four Debian advisories had no fix on the frozen debian12 line); all three images carry a `HEALTHCHECK` (DS-0026 × 3) — the servers through a new `healthcheck` subcommand of the binary, the UI through its own `/healthz` — and the self-hosting docs state the platform probes beside it</change>

## Why

### The findings (the nightly of Dec 15; `main` `50234c9b`; eight alerts)

| Alert | Check | Severity | Where | What | This change |
| --- | --- | --- | --- | --- |
| #99 | `DS-0002` | HIGH | `docker/Dockerfile.ui` | the final stage was `nginx:1.28-alpine` with no `USER` line: the image started as root | **FIXED** — unprivileged from start to finish (below) |
| #93–#96 | `DLA-4845-1` (ca-certificates), `DLA-4792-1`, `DLA-4854-1`, `DLA-4867-1` (tzdata) | — | `Dockerfile`, `Dockerfile.srv` (the pinned `static-debian12:nonroot@sha256:afa5c872…`) | outdated `ca-certificates` (20250419~deb12u1, fixed in u2) and `tzdata` (2026b, fixed in 2026f) on a line frozen upstream | **FIXED — the debian13 move** (ruling 1, below) |
| #97, #98, #100 | `DS-0026` | LOW | the three Dockerfiles | no `HEALTHCHECK` | **FIXED — HEALTHCHECK in all three** (ruling 3, below) |

Reproduced on this lane before any edit (trivy `0.77.0`, installed under
the logs folder only; logs `~/.tmp-ci/image-hardening-1216-logs/`):
`trivy config .` on `50234c9b` — `docker/Dockerfile.ui`: `DS-0002
(HIGH): Specify at least 1 USER command in Dockerfile with non-root user
as argument` and `DS-0026 (LOW)`; `Dockerfile` and `Dockerfile.srv`:
`DS-0026 (LOW)` (`before/config-before.txt`); `trivy image` on the
pinned digest, amd64 and arm64 — exactly the four DLAs, installed
`ca-certificates 20250419~deb12u1` (fixed `20250419~deb12u2`) and
`tzdata 2026b-0+deb12u1` (fixed `2026c`, `2026e`, `2026f`)
(`scans/old-amd64.json`, `scans/old-arm64.json`).

### The owner's rulings (Dec 16) — all four applied

The first round queued three rulings and recorded its options; the
master put them to the owner on Dec 16 and relayed the answers. The
owner's rulings, carried verbatim: "1. yes", "2. yes",
"3. what is better? Both?", "4. yes". Applied as:

1. **Ruling 1 — the server base: the debian13 move.** Both server images
   move to `gcr.io/distroless/static-debian13:nonroot`, pinned by digest
   (below).
2. **Ruling 2 — the UI base: the numbered 1.30 line.** The UI image moves
   from `nginxinc/nginx-unprivileged:1.28-alpine` (the first round's base,
   NGINX Inc.'s last 1.28 build, one patch behind the stock image) to
   `nginxinc/nginx-unprivileged:1.30-alpine`, pinned by digest — never the
   floating `stable-alpine`, never `latest`.
3. **Ruling 3 — HEALTHCHECK: both, split by tool.** The owner asked "what
   is better?"; the master's answer, now the law: an in-image check is
   what `docker run`, Compose and Swarm run, Kubernetes ignores it and
   uses its own probes — so all three images carry a `HEALTHCHECK` AND the
   docs state the platform probes beside it.
4. **Ruling 4 — NOT this change.** The vendored Allure Report moves in its
   own change.

### Ruling 1 — the server base (the evidence, and the move)

The first round's task was to re-pin the distroless digest in both server
images; it resolved the tag live, twice, and found the line frozen:

- `docker buildx imagetools inspect gcr.io/distroless/static-debian12:nonroot`
  → `Digest: sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab`;
  the registry's own `Docker-Content-Digest` header for the tag says
  the same (`digests/imagetools-nonroot.txt`, `digests/created.sh`
  run). **That was the digest both Dockerfiles already pinned** (since
  `497a4f23`, 2026-10-31): old digest = new digest; the tag never moved.
- Why it never will: distroless **removed its debian12 builds on
  2026-09-10** — `GoogleContainerTools/distroless` commit `3833bee1`
  "Remove debian12 builds" (PR #2156, "time to deprecate these builds"),
  which deleted the bookworm lock files and every debian12 target; the
  repository's `SUPPORT_POLICY.md` lists Debian 13 alone. The newest
  commit carrying an `static-debian12` image tag is `b105d385`
  (2026-09-10); no build after it exists.
- The four advisories post-date the freeze: `DLA-4792-1` (2026-09-23,
  tzdata 2026c), `DLA-4845-1` (2026-10-20, ca-certificates 20250419~deb12u2:
  compromised eMudhra intermediates, two root certificates removed),
  `DLA-4854-1` (2026-10-23, tzdata 2026e), `DLA-4867-1` (2026-10-29,
  tzdata 2026f). **No published `static-debian12` digest fixes them, and
  none ever will.** The published `v0.1.0-alpha.1` images carry them; no
  tag moves.

The move (ruling 1): `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`
— the digest the first round resolved and this round resolved again,
unchanged (`digests-r2/debian13-nonroot.txt`; amd64 child
`sha256:89e00a7e…`, arm64 child `sha256:1bc76f0b…`), the same `FROM`
line in `Dockerfile` and `Dockerfile.srv`. The image holds six packages
(`base-files`, `ca-certificates`, `media-types`, `netbase`, `tzdata`,
`tzdata-legacy`) plus the `nonroot` user, under a CGO-free static binary
that links none of it. Scanned both arches, this round again
(`scans-r2/base-debian13-{amd64,arm64}.json`): **0 OS advisories**.
Benefit: the tag moves with every distroless release, so Dependabot's
docker ecosystem (weekly, grouped, `directory: "/"`) can keep the digest
fresh instead of a frozen line that accumulates one unfixable advisory
per Debian LTS notice.

### Ruling 2 — the UI base (the numbered tag, pinned)

The first round's base, `nginxinc/nginx-unprivileged:1.28-alpine`, was
NGINX Inc.'s last 1.28 build (nginx 1.28.2-r1, 2026-02-23), one patch
behind the stock image's 1.28.3-r1; its scan read 346 open OS advisories
(`scans/base-nginxinc_nginx-unprivileged_1.28-alpine.json`). The 1.30
line is nginx's current stable line. Resolved live
(`digests-r2/nginx-unpriv-1.30-alpine.txt`): the numbered tag
`nginxinc/nginx-unprivileged:1.30-alpine` → index digest
`sha256:f5116ed4606f3eb015dd4a8e28cb9b351476dc0ad4bc6e9f93b19cec130cdf03`
(amd64 child `sha256:e2a8fca8…`, arm64 child `sha256:4d831b13…`; eight
platforms — amd64, arm64, arm/v6, arm/v7, 386, ppc64le, riscv64, s390x).
On 2026-12-16 the three
names `1.30.6-alpine`, `1.30-alpine` and `stable-alpine` resolve to that
one digest — the pin takes the NUMBERED name, so that the day nginx
publishes 1.32 the line here does not drift under a floating word, and
pins the digest, so that a re-publish under the same name cannot move the
base silently. The base: nginx 1.30.6, alpine 3.24.2, `USER 101`,
`EXPOSE 8080`, busybox `wget` present, built 2026-10-19.

Scanned, both arches (`scans-r2/base-nginx-unpriv-1.30-{amd64,arm64}.json`):
**120 OS advisories** (5 CRITICAL, 28 HIGH, 30 MEDIUM, 57 LOW) — nginx 16
(4 CRITICAL, 2 HIGH, 10 MEDIUM), curl and libcurl 24 each, libxml2 13,
libcrypto3/libssl3 12 each; against the 1.28 base's 346 (nginx 33). The
count is the Alpine 3.24 repository's, which the zero-`RUN` final stage
cannot `apk upgrade` away (the ci-release letter); the pin is re-resolved
by the `DEVELOPMENT.md` procedure when a newer 1.30.x build lands.

### Ruling 3 — HEALTHCHECK: both, split by tool

The first round's brief held this as the owner's decision and queued two
options: (1) an in-image `HEALTHCHECK` (clears the three alerts; `docker
ps` shows `(healthy)` for a bare `docker run`) at the cost of a new CLI
surface on two shell-less binaries and an HTTP client question on the UI
image; (2) platform probes alone, leaving the three `DS-0026` LOW alerts
in code scanning. The owner asked which is better; the master's answer,
applied: **both, split by tool** — `docker run`, Compose and Swarm run the
image's `HEALTHCHECK`; Kubernetes ignores `HEALTHCHECK` and runs its own
liveness/readiness probes. So:

- **The two server images** run the binary itself — a new `healthcheck`
  subcommand of `testorama` and `testo-server`, one shared helper
  (`internal/healthcheck`) that dials the configured listen address
  (`TESTORAMA_ADDR`, the config default when unset; `PORT` too in the
  serverless flavor, by serve's own address law) at `/healthz` with a
  short timeout and exits 0 on 200, 1 otherwise. Distroless has no curl,
  no wget and no shell: the binary is the only HTTP client the image
  can carry, and it adds none of the surface an `apk add` would.
- **The UI image** runs busybox `wget` against a NEW `location = /healthz`
  in BOTH nginx variants (200, the one-word body `ok`, `no-store`). The
  body is what makes the check honest: with the location gone, the SPA
  fallback (`try_files … /index.html`) would answer 200 for `/healthz`
  and hide a broken image — the probe greps for exactly `ok`.
- **The cadence**, in all three Dockerfiles:
  `--interval=30s --timeout=5s --start-period=10s --start-interval=1s --retries=3`.
  The servers bind in under two seconds (measured: healthy 1.3 s and
  2.4 s after start); the 10 s start period covers that five times over,
  and inside it a probe runs every second, so `docker ps` reads
  `(healthy)` within a second or two and a compose
  `depends_on: condition: service_healthy` unblocks its dependents as
  fast (with the 30 s interval alone, the first probe would land at 30 s);
  past the start period a probe runs every 30 s (a liveness cadence; the
  endpoint consults nothing), three consecutive failures mark the
  container `(unhealthy)`, and the 5 s timeout sits above the check's own
  3 s budget so the check exits with its own line before the runtime
  kills it. `--start-interval` needs Docker Engine 25 or later; an older
  daemon ignores the field and keeps the rest of the check.
- **Liveness only.** `/readyz` is the platform's readiness probe and never
  the image's: a server that is up but not ready must stay running.
- **The docs** (`docs-site/docs/self-hosting/monitoring.md`, a new
  "Health checks" section; one sentence in `serverless.md`): what each
  built-in check dials, the interval and start period, the platform
  probes (liveness `/healthz`, readiness `/readyz`), and that on a fresh
  database the serverless image's `/readyz` answers 503 until the first
  `jobs` pass. The compose examples gain `depends_on: condition:
  service_healthy` where a service needs the server (the UI proxy's
  upstream; the split example's API edge).

The `DS-0026` findings are gone from all three Dockerfiles
(`trivy config .` after: zero findings — the proofs below).

### Ruling 2 of the first round — the delta: `ci-release :: Container image` changes its letter

The sentence read: "… and every final stage
(`distroless/static-debian12:nonroot` and official multi-arch
`nginx:1.28-alpine`) SHALL remain on the target platform with zero `RUN`
instructions (base pull and `COPY` only, including `COPY --chmod=0755`
for `docker/ui-init.sh` and copying the validated configs from
`nginx-check` so BuildKit always executes the `nginx -t` ship-check)."
and the multi-arch scenario's "(and the official `linux/arm64/v8`
`nginx:1.28-alpine` base for the UI image)". The letter changes in two
declared places, now that all three bases moved and the final stage
carries a `HEALTHCHECK`: (A) the final-stage clause — the two server
images on `distroless/static-debian13:nonroot`, the UI image on the
multi-arch `nginxinc/nginx-unprivileged:1.30-alpine`, each pinned by its
multi-arch index digest; the metadata clause admits `HEALTHCHECK`
alongside `LABEL`, `USER`, `EXPOSE`; and the HEALTHCHECK law follows as
new sentences (what each image runs, the start period, liveness only,
which tools run it); (C) the scenario's arm64 base → the
`linux/arm64/v8` `nginxinc/nginx-unprivileged:1.30-alpine` base. TWO
scenarios are appended as the requirement's last: the first round's
`The UI image runs unprivileged from start to finish`, and
`Every image reports its health`, stating the acceptance (healthy within
the start period; the subcommand's exit codes; a dead port or a missing
`/healthz` location turns a container `(unhealthy)`).
`openspec/specs/security/spec.md`'s `CI security workflow and cadence`
was read: its `Nightly finding` scenario describes the scan that raised
these alerts and binds the workflow, not the images — no letter of it
changes. `openspec/specs/server-ops/spec.md`'s `UI container image` and
`Health endpoints` were read too: the first says the image serves the SPA
with an env.js and a proxy variant, the second that the server exposes
`/healthz` and `/readyz` — the new `location = /healthz` and the
subcommand add to both without contradicting a letter.

Assembled by the rooted `~/.tmp-ci/image-hardening-1216-logs/build-deltas.py`
(kept in the logs folder, not committed; the first round's spans are kept
beside it as `build-deltas.round1.py`) from the main spec's own bytes:
`--check --root` exit 0, zero `CHECK FAILED`, `TOTAL replaced words
(declared): 8`, `TOTAL lost words: 0` (370 words in, 705 out;
`35-deltas-check.log`).

## What Changes

### The UI image: unprivileged from start to finish (the nginx-unprivileged pattern)

Before: `USER` absent (root), container port **80**, compose `8090:80`.
After: **uid 101** (`nginx`), container port **8080**, compose `8090:8080`.

1. `docker/Dockerfile.ui`'s final stage is `nginxinc/nginx-unprivileged:1.30-alpine@sha256:f5116ed4…`
   — NGINX Inc.'s build of the 1.30 line, arranged for uid 101 by its
   maintainers: `USER 101`, `EXPOSE 8080`, the pid file and the five
   temp paths under `/tmp`, `/etc/nginx` writable by the runtime user,
   and the `/docker-entrypoint.d` scripts adapted to non-root (the
   `nginx -t` ship-check stage `nginx-check` takes the same pinned line,
   so the check parses with the nginx the image ships — and runs as the
   runtime user). The final stage states `USER 101` (the base sets it;
   stated so the Dockerfile says what the image does and `DS-0002` reads
   it) and `EXPOSE 8080`; still zero `RUN`. The installed default variant
   is `COPY --chown=101:101`'d (the entrypoint overwrites it at every
   start); the bundle and the two templates stay root-owned and
   read-only.
2. The listen port of both variants (`docker/nginx-default.conf`,
   `docker/nginx-proxy.conf`): `listen 80; listen [::]:80;` → `listen
   8080; listen [::]:8080;` — uid 101 holds no capability (`CapEff` 0,
   measured), so the image must not need a privileged port: the build's
   `nginx -t` as uid 101 refuses `listen 80` (`bind() to 0.0.0.0:80 failed
   (13: Permission denied)`), and so does a pod on the kernel's default
   `net.ipv4.ip_unprivileged_port_start`; a Docker daemon, which sets that
   sysctl to 0 in its network namespaces, lets uid 101 bind 80 (measured).
3. `docker/ui-init.sh` writes only where the image arranged it: the
   proxy variant is substituted straight into the installed slot
   (`sed … "$conf_dir/nginx-proxy.conf" > /etc/nginx/conf.d/default.conf`;
   the template keeps its placeholder), and the runtime `env.js` is
   generated from the bundle's pristine template into
   `/tmp/testorama/env.js` at EVERY start, served by the exact
   `location = /env.js` blocks (`root /tmp/testorama;`). The
   read-only bundle is never written. Consequence, recorded: every
   start re-derives both files from the pristine templates — before, the
   first start consumed the placeholders in the container's own copies,
   so a template kept across starts (a volume or bind mount over
   `/usr/share/nginx/html` or `/etc/testorama`) kept the first values for
   good while the log line claimed the new ones; a plain `docker restart`
   never carried new values (the env is fixed at creation), before or after.
4. The two compose examples publish `8090:8080` (host port unchanged);
   `docs-site/docs/self-hosting/reverse-proxy.md` (which embeds the
   compose `ui` block) carries the image's user and port through that
   block; `DEVELOPMENT.md`'s `BUILD:docker` section records the bases,
   the digests, the re-pin procedure and the health checks. Read and
   left true: `README.md` (the server image's `chown` note; no statement
   about the UI image), the demo recipes (they run the Go binary, not
   the UI image), the examples' READMEs ("UI on :8090" is the host port).

### The two server images: the supported distroless line

`Dockerfile` and `Dockerfile.srv` take the same `FROM
gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87…` (ruling 1);
nothing else in them moves — the build stages, `USER nonroot`, the
entrypoints and the no-arg-is-serve contract of the serverless flavor
are as they were. `DEVELOPMENT.md` records the debian12 history (the
freeze, the four advisories) and the re-pin procedure for both bases
(`imagetools inspect` → the index digest → the same `image:tag@sha256:…`
in every Dockerfile that names the base → rebuild → `trivy image` on the
built images, both arches), and the digest rule for each: the server
base must read zero OS advisories; the UI base's count is the Alpine
repository's and is re-resolved, not upgraded in place.

### The `healthcheck` subcommand (one helper, two binaries)

- `internal/healthcheck`: `Target{Addr, TLS}`, `Target.URL()` (a wildcard
  bind is dialed through the loopback of its own family — `0.0.0.0` →
  `127.0.0.1`, `::` → `::1`; the config default `127.0.0.1:0` is refused
  with the knob named: a kernel-picked port cannot be probed),
  `Check(ctx, target, timeout)` (one GET — the first answer is the verdict,
  a redirect is not followed; no proxy from the environment; no kept
  connection; nil on 200) and `Command(ctx, prog, args, target,
  stdout, stderr)` — the whole subcommand: `--addr` repeats a
  `serve --addr` value, `--timeout` bounds the dial (default 3 s), help
  exits 0, a flag problem is a usage error (exit 2), a pass prints one
  line on stdout, a failure returns the error (exit 1). A listener that
  speaks TLS (`server.tls.cert_file`/`key_file`, resolved by the same
  function `serve` uses, `tlsListenerOn`) is dialed over https and
  VERIFIED against the server's own configured certificate — the leaf
  as its own root, the name taken from the certificate — never by
  skipping verification: another certificate fails the handshake at
  the x509 check, the name before the trust (a certificate under
  another name: "certificate is valid for"; a stranger under the
  configured name: `x509: certificate signed by unknown authority`),
  and a certificate
  file that cannot be read or names nothing usable fails the check with
  the cause named (the fix round 3: the first round's skip was red under
  the semgrep law `go-insecure-skip-verify`, and the owner's ruling is
  no exemption in production code).
- `cmd/testorama` dispatches `healthcheck` to `full.Healthcheck`: the
  address is resolved through the same layers `serve` uses
  (`config.FromEnv()`: `testorama.toml`, `TESTORAMA_ADDR`, the config
  default). The arm exits by its own line: a probe's verdict is never
  captured to the error plane (every failed probe of an outage would
  otherwise report; pinned by `TestE2EHealthcheckFailureIsNeverCaptured`,
  the mirror of `TestE2EFailingCommandReachesErrorDSN`).
- `cmd/testorama-srv` dispatches to `healthcheckCommand`; serve's address
  law (`--addr` > `TESTORAMA_ADDR` > the platform's `PORT` > the config
  default) moves into one function, `resolveListen`, that `serve` and the
  arm share.
- The help text: one block in each binary's root help; a unit test in
  the package (the address law, 200-and-only-200, the three failure
  causes, TLS, the command's exit codes); a wiring test per binary (the
  fat one through `main()`'s exit paths, including the no-capture law);
  a docs line (the "Health checks" section names the subcommand).

### The UI's own liveness: `location = /healthz`

Both nginx variants gain an exact-match `location = /healthz` returning
200 with the body `ok` and `Cache-Control: no-store` — liveness of THIS
nginx, never of the API: the proxy variant does not forward it to the
server (that upstream's readiness is the server's own `/readyz`, a
platform probe). The image's `HEALTHCHECK` is
`wget -q -O - http://127.0.0.1:8080/healthz | grep -qx ok`.

### The compose examples

`examples/config/ui-proxy/docker-compose.yml`: `ui` depends on
`testorama` with `condition: service_healthy` (the proxy's upstream
answers before nginx starts). `examples/config/ui-split/docker-compose.yml`:
`api-edge` gains the same condition; its static `ui` keeps a start-order
dependency only (a static host needs no server — the api-edge is the
service that waits). `examples/config/volume-watch/` and the Zitadel
stack were read: no service there needs the server up before it starts.

**Reader-facing, carried as `BREAKING`**: the published UI image's container
port moves 80 → 8080 with the next tag (`v0.1.0-alpha.1` listens on 80).
Anyone running it with a mapping of their own — `-p 8090:80`, a compose
`8090:80`, a Service `targetPort: 80` — changes the container side to
8080 (the examples and `reverse-proxy.md` already say so); a host-owned
bind mount over `/etc/nginx/conf.d/` now fails at start, since uid 101
cannot overwrite it (the image installs its variant itself — never mount
it). The PR carries the `BREAKING` label, so the changelog groups the
entry first and the bump level follows (`ci-release`'s changelog law),
and its body carries this line; an owner's ruling that the alpha line is
exempt from the label leaves the body's line in place.

## The proofs (the images built and run)

The master's helper's build path (`docker buildx build --platform
linux/amd64 --build-arg VERSION=… -f <file> -t local/<tag>:<label>
--load .`, each build under `scripts/compile-slot.sh`), then the
running containers (`proof-r2.sh` under the logs folder; the images
carry the `HEALTHCHECK` configs as written — `docker image inspect`
shows `Interval 30s, Timeout 5s, StartPeriod 10s, StartInterval 1s,
Retries 3` on each):

- **`docker ps` reads `(healthy)` within the start period**: on the
  working tree's images (`proof-r2iter-SUMMARY.txt`): the server 1.3 s,
  the serverless flavor 2.4 s, the UI 1.3 s and the UI proxy 1.3 s after
  the first start — `Up 2 seconds (healthy)`, `Up 1 second (healthy)`;
  each container's `FailingStreak` 0 and its last probe
  `exit=0 testorama: healthcheck ok — GET http://127.0.0.1:8080/healthz 200`.
- **Both server images to `/healthz` 200, `/readyz` after one `jobs`
  pass**: the server (sqlite on `--tmpfs /data:uid=65532,gid=65532`,
  `serve`) — `/healthz {"status":"ok"} [200]`, `/readyz [200]` (its
  migrations run at boot), the process `65532:65532 testorama`; the
  serverless flavor (Postgres 17 on a docker network, `PORT=8080`) —
  `/healthz [200]`, `/readyz [503] migrations-behind-binary (version
  table unreadable)` on the fresh database, `docker exec … testo-server
  jobs` `rc=0 … "migrated": true`, then `/readyz [200]`; the process
  `65532:65532 testo-server`.
- **The subcommand by hand, inside the containers**:
  `testorama healthcheck` `rc=0 :: testorama: healthcheck ok — GET
  http://127.0.0.1:8080/healthz 200`; `--addr 127.0.0.1:9` `rc=1 ::
  … dial tcp 127.0.0.1:9: connect: connection refused`; `--timeout 1ns`
  `rc=1 :: … context deadline exceeded`; `--help` `rc=0`, the usage page;
  `testo-server healthcheck` with `PORT=8080` alone `rc=0`, the dead-port
  dial `rc=1`.
- **The UI's `/healthz`**: `[200] body='ok' cache-control='no-store'
  content-type='text/plain'` on the static variant and on the proxy
  variant; `GET / -> 200`, `GET /env.js -> 200` (`no-store`,
  `apiUrl: 'http://localhost:8081'`), the client route `-> 200`; through
  the proxy, `/api/v1/health -> 200`; the probe's own command by hand
  `rc=0`.
- **The UI container's processes** (unchanged from the first round):
  `21` nginx processes, all `uid/gid 101:101` in the host's view;
  `docker exec id`: `uid=101(nginx) gid=101(nginx)`; root-owned nginx
  processes 0; the installed variant listens on `listen 8080; listen
  [::]:8080;`.

The committed-tree re-run (the images rebuilt from the commit), the six
mutants, the scans and the gates are the handoff's record
(`proof-r2commit-*`, `mutants-r2commit.txt`, `scans-r2/` under the logs folder).

## Queue notes (named, never dropped)

- **Ruling 4** (the vendored Allure Report) is its own change, not this one.
- **The nightly scans one image**: `security.yml` builds `Dockerfile`
  alone (`docker build -t testorama:scan .`); the UI and srv images'
  bases are never scanned. The UI base's 120 advisories (above) therefore
  never reach code scanning — a queue item: scan the three images nightly.
- **Dependabot does not watch `docker/`**: `.github/dependabot.yml` has
  one docker entry (`directory: "/"`), so the two server digests can be
  bumped by Dependabot and the UI base's is re-pinned by hand
  (`DEVELOPMENT.md`'s procedure). A `directory: "/docker"` entry is a
  one-line follow-up, not this change's.
- **`--start-interval` needs Docker Engine 25+**: an older daemon ignores
  the field (the image config is JSON; unknown fields are dropped) and
  runs the check at the plain 30 s interval — the first probe then lands
  at 30 s and `docker ps` reads `(healthy)` at about that time.
