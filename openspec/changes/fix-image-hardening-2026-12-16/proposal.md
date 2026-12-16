# Proposal: fix-image-hardening-2026-12-16

<change type="fix" scope="docker, examples, docs, ci-release">Trivy's nightly scan of Dec 15 left eight open code-scanning alerts on `main`: the UI image started as root (DS-0002, HIGH) — it now runs unprivileged from start to finish on nginx's own unprivileged build, port 8080; the four Debian advisories on the server images' distroless base come back BLOCKED with the evidence (the `static-debian12` line is frozen upstream — no digest of it will ever fix them; the debian13 move is the owner's ruling); the three HEALTHCHECK findings stay the owner's decision, queued with both options</change>

## Why

### The findings (the nightly of Dec 15; `main` `50234c9b`; eight alerts)

| Alert | Check | Severity | Where | What | This change |
| --- | --- | --- | --- | --- | --- |
| #99 | `DS-0002` | HIGH | `docker/Dockerfile.ui` | the final stage was `nginx:1.28-alpine` with no `USER` line: the image started as root | **FIXED** — unprivileged from start to finish (below) |
| #93–#96 | `DLA-4845-1` (ca-certificates), `DLA-4792-1`, `DLA-4854-1`, `DLA-4867-1` (tzdata) | — | `Dockerfile`, `Dockerfile.srv` (the pinned `static-debian12:nonroot@sha256:afa5c872…`) | outdated `ca-certificates` (20250419~deb12u1, fixed in u2) and `tzdata` (2026b, fixed in 2026f) | **BLOCKED — ruling 3** (below); the published `v0.1.0-alpha.1` images carry them and no tag moves |
| #97, #98, #100 | `DS-0026` | LOW | the three Dockerfiles | no `HEALTHCHECK` | **the owner's decision — ruling 1**, queued; none added |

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

### Ruling 1 — HEALTHCHECK: queued, the owner's decision (none added)

The brief: "#97, #98, #100 `DS-0026` LOW (no HEALTHCHECK in the three
images) are THE OWNER's decision (an in-image check against a platform
probe): do NOT add one; state the two options with their costs in the
proposal as a queued ruling." The two options:

1. **An in-image `HEALTHCHECK`** (clears the three alerts; `docker ps`
   shows `(healthy)` for a bare `docker run`). Costs: the two server
   images are shell-less distroless with no HTTP client, so the check
   must be the binary itself — a `healthcheck` subcommand on
   `testorama` and `testo-server` that dials `/healthz` on its own
   listener (address derived from `TESTORAMA_ADDR` / `PORT`) and exits
   0 or 1: a new CLI surface on two binaries, and a liveness-only check
   (`/readyz` is the one that says "serving"). The UI image has busybox
   but neither `wget` nor `curl` linked, so its check is either
   process-alive only (`pidof nginx`, weak) or ships an HTTP client —
   an `apk add`, a `RUN` the ci-release letter forbids in the final
   stage, and a package surface on a hardened image.
2. **Platform probes, no `HEALTHCHECK`** (the stance both server
   Dockerfiles already record: "HEALTHCHECK deferred — K8s probes
   preferred (no shell in distroless)"; the serverless guide's
   `/healthz` liveness and `/readyz` readiness). Costs: the three
   `DS-0026` LOW alerts stay in code scanning until dismissed as the
   ruling's record, a bare `docker run` shows no health, and a compose
   `depends_on: condition: service_healthy` has no in-container client
   to call. Benefit: no CLI or image surface, and readiness stays
   richer than liveness.

Not ruled here. Nothing in the three Dockerfiles adds a `HEALTHCHECK`.

### Ruling 2 — the delta: `ci-release :: Container image` changes its letter

The sentence read: "… and every final stage
(`distroless/static-debian12:nonroot` and official multi-arch
`nginx:1.28-alpine`) SHALL remain on the target platform with zero `RUN`
instructions (base pull and `COPY` only, including `COPY --chmod=0755`
for `docker/ui-init.sh` and copying the validated configs from
`nginx-check` so BuildKit always executes the `nginx -t` ship-check)."
and the multi-arch scenario's "(and the official `linux/arm64/v8`
`nginx:1.28-alpine` base for the UI image)". The UI image's final base
is no longer the official root image, so the letter changes in three
declared places: (A) `official multi-arch nginx:1.28-alpine` → the
multi-arch `nginxinc/nginx-unprivileged:1.28-alpine`; (B) the
final-stage clause admits image metadata — `(base pull, COPY and image
metadata — LABEL, USER, EXPOSE — only, including …)`; (C) the scenario's
arm64 base → the `linux/arm64/v8`
`nginxinc/nginx-unprivileged:1.28-alpine` base. The server images'
base keeps its letter (`distroless/static-debian12:nonroot`: ruling 3
leaves it in place). ONE scenario is added as the requirement's last,
`The UI image runs unprivileged from start to finish`, stating the
acceptance. `openspec/specs/security/spec.md`'s `CI security workflow
and cadence` was read: its `Nightly finding` scenario ("WHEN the nightly
Trivy scan finds a HIGH CVE in the base image THEN the job fails, the
finding appears in the repo's code scanning alerts, and PR jobs are
unaffected") describes the scan that raised these alerts and binds the
workflow, not the images — no letter of it changes.

Assembled by the rooted `~/.tmp-ci/image-hardening-1216-logs/build-deltas.py`
(kept in the logs folder, not committed) from the main spec's own bytes:
`--check --root` exit 0, zero `CHECK FAILED`, `TOTAL replaced words
(declared): 6`, `TOTAL lost words: 0` (370 words in, 474 out;
`deltas-check.log`). No other open change exists (`openspec/changes/`
holds `archive/` alone).

### Ruling 3 — the server base: BLOCKED, with the evidence (no digest moves)

The brief's task: "re-pin the distroless digest in both server images to
the current `static-debian12:nonroot`". `DEVELOPMENT.md` has no
documented procedure, so the lane resolved the tag live, twice:

- `docker buildx imagetools inspect gcr.io/distroless/static-debian12:nonroot`
  → `Digest: sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab`;
  the registry's own `Docker-Content-Digest` header for the tag says
  the same (`digests/imagetools-nonroot.txt`, `digests/created.sh`
  run). **That is the digest both Dockerfiles already pin** (since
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

The lane did not move the base on its own call — a base image's major
is the owner's ruling in this repo (the node major held on 2026-12-15).
The two options, for the ruling:

1. **Move both server images to `gcr.io/distroless/static-debian13:nonroot`,
   pinned by digest** — the current supported line. Resolved:
   `Digest: sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`
   (amd64 `sha256:89e00a7e…`, arm64 `sha256:1bc76f0b…`;
   `digests/imagetools-debian13-nonroot.txt`). Scanned, both arches:
   `ca-certificates 20250419+deb13u1` (trixie's fixed version, the
   `DSA-6572-1` update), `tzdata 2026f`, **0 OS advisories**
   (`scans/debian13-amd64.json`, `scans/debian13-arm64.json`). Costs: a
   Debian major (12 → 13) under a CGO-free static binary that links
   none of it — the image holds six packages (`base-files`,
   `ca-certificates`, `media-types`, `netbase`, `tzdata`,
   `tzdata-legacy`) plus the `nonroot` user; the ci-release letter changes (`static-debian12:nonroot` →
   `static-debian13:nonroot`); the re-pin is two `FROM` lines and the
   same proof by running (below). Benefit: the tag moves with every
   distroless release, so Dependabot's docker ecosystem (weekly, grouped)
   can keep the digest fresh instead of a frozen line that accumulates
   one unfixable advisory per Debian LTS notice.
2. **Stay on `static-debian12` and dismiss the four alerts** — zero
   change; cost: every later bookworm DLA is unfixable on this line and
   reopens with every nightly until each is dismissed by hand, and the
   `ca-certificates` one is a real trust-store update (two compromised
   root certificates removed upstream).

`DEVELOPMENT.md` records the freeze, the four advisories and the re-pin
procedure (resolve with `imagetools inspect`, the same line in both
Dockerfiles, verify with `trivy image`) so the ruling lands as a
two-line change.

## What Changes

### The UI image: unprivileged from start to finish (the nginx-unprivileged pattern)

Before: `USER` absent (root), container port **80**, compose `8090:80`.
After: **uid 101** (`nginx`), container port **8080**, compose `8090:8080`.

1. `docker/Dockerfile.ui`'s final stage is `nginxinc/nginx-unprivileged:1.28-alpine`
   — NGINX Inc.'s build of the same 1.28 line, arranged for uid 101 by
   its maintainers: `USER 101`, `EXPOSE 8080`, the pid file and the five
   temp paths under `/tmp`, `/etc/nginx` writable by the runtime user,
   and the `/docker-entrypoint.d` scripts adapted to non-root (the
   `nginx -t` ship-check stage `nginx-check` moves to the same base, so
   the check parses with the nginx the image ships — and runs as the
   runtime user). The final stage gains `USER 101` (the base sets it;
   stated so the Dockerfile says what the image does and `DS-0002`
   reads it) and `EXPOSE 8080`; still zero `RUN`. The installed
   default variant is `COPY --chown=101:101`'d (the entrypoint
   overwrites it at every start); the bundle and the two templates stay
   root-owned and read-only.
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
   compose `ui` block) gains the image's user and port; `DEVELOPMENT.md`'s
   `BUILD:docker` section records the unprivileged image and the
   server-base facts. Read and left true: `README.md` (the server
   image's `chown` note; no statement about the UI image), the demo
   recipes (they run the Go binary, not the UI image), the examples'
   READMEs ("UI on :8090" is the host port).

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

## The proofs (the images built and run; `proof.sh` under the logs folder)

The master's helper's build path (`docker buildx build --platform
linux/amd64 --build-arg VERSION=… -f <file> -t local/<tag>:<label>
--load .`, each build under `scripts/compile-slot.sh`), then the
running containers (`proof-<label>-SUMMARY.txt`; `<label>` = `iter` on
the working tree, `commit` on the committed tree — the handoff reports
both):

- **Builds**: `build server rc=0 350s size=73142874`, `build srv rc=0
  85s size=55976538`, the UI image `rc=0 181s size=60081500` on its
  first build (`iter-build-ui.log`; cached in the proof runs); the version
  build-arg lands: `version server: v0.1.0-alpha.1-iter`, `version srv:
  v0.1.0-alpha.1-iter`.
- **The UI container's processes** (`docker exec ih-iter-ui ps -o pid,user,comm`,
  master = pid 1): `1 nginx nginx`, `49 nginx nginx`, `50 nginx nginx`
  … 21 nginx processes, all `uid/gid 101:101` in the host's view
  (`docker top -o pid,uid,gid,comm`); `processes NOT running as nginx
  inside the container: 0`; `root-owned nginx processes in the
  container (expect 0): 0`; `docker exec id`: `uid=101(nginx)
  gid=101(nginx)`.
- **The SPA on the documented port** (`-p 127.0.0.1:18082:8080`):
  `GET / -> 200 ; GET /env.js -> 200 ; GET /projects/demo/runs (client
  route) -> 200`; `/assets/index-B9i7hKiU.js -> 200 cache-control=public,
  max-age=31536000, immutable`; `/env.js cache-control=no-store
  content-type=application/javascript` with `apiUrl: 'http://localhost:8081'`;
  `content-security-policy present: 1`; the installed variant listens on
  `listen 8080; listen [::]:8080;`.
- **The writable paths, as shipped**: `101:101 /etc/nginx/conf.d/default.conf
  101:101 /tmp/testorama/env.js`; the read-only side: `0:0 /etc/testorama
  0:0 /etc/testorama/nginx-proxy.conf 0:0 /usr/share/nginx/html 0:0
  /usr/share/nginx/html/env.js`; `the bundle's template stays pristine
  (placeholders left): 2`; after corrupting `/tmp/testorama/env.js` and
  `docker restart`: `apiUrl: 'http://localhost:8081'` again.
- **The proxy variant, against the running server image as its
  upstream**: `GET / -> 200 ; GET /env.js -> 200 ; GET /api/v1/health
  through the proxy to the server -> 200`; `proxy_pass http://ih-iter-server:8080;`;
  `template placeholders kept: 2`; `processes not nginx (expect 0): 0`.
- **Fail-fast kept**: `TESTORAMA_API_URL=not-a-url` → `testorama-ui:
  TESTORAMA_API_URL must be an absolute http(s) URL (or empty =
  same-origin), got 'not-a-url'`, `rc=1`.
- **Both server images to an OK `/healthz`**: the server (`--tmpfs
  /data:uid=65532,gid=65532`, `serve`): `{"status":"ok"} [200]` (`/readyz`
  `[200]` too), the process `uid/gid 65532:65532 testorama`; the
  serverless flavor (Postgres 17 on a docker network, `PORT=8080`):
  `{"status":"ok"} [200]`, the process `65532:65532 testo-server`
  (`/readyz` `[503] migrations-behind-binary` — the flavor's documented
  posture: migrations run in `jobs`, not `serve`).
- **The config scan after**: `trivy config .` — `docker/Dockerfile.ui`:
  `Tests: 27 (SUCCESSES: 26, FAILURES: 1)`, `DS-0026 (LOW)` alone;
  `DS-0002` gone; no new finding (`after/config-after.txt`).

## Queue notes (named, never dropped)

- **Ruling 1** (HEALTHCHECK) and **ruling 3** (the debian13 move), above.
- **The nightly scans one image**: `security.yml` builds `Dockerfile`
  alone (`docker build -t testorama:scan .`); the UI and srv images'
  bases are never scanned. Their packages carry open Alpine advisories
  today on either nginx base (the lane's scan of both:
  `scans/base-*.json`) — a queue item: scan the three images nightly.
- **The UI base's patch level**: `nginxinc/nginx-unprivileged:1.28-alpine`
  is NGINX Inc.'s last 1.28 build (nginx 1.28.2-r1, 2026-02-23; its tag
  digest `sha256:7377697a…` has not moved since), one patch behind the
  stock image's 1.28.3-r1 that the UI image left. The cost, counted
  (Trivy 0.77.0, the Dec 16 DB; `scans/base-*.json`): the unprivileged
  base carries 346 open OS advisories against the stock base's 331 — on
  the nginx package 33 (6 CRITICAL, 13 HIGH, 13 MEDIUM, 1 LOW) against
  22 (5, 9, 8); the fifteen more are the fixes in Alpine's 1.28.3-r0/r1
  builds (eleven on nginx, among them CVE-2026-42945 (CRITICAL) and
  CVE-2026-27651/-27654/-32647/-42946 (HIGH)) and the newer libexpat
  (CVE-2026-32776/-32777/-32778, MEDIUM) and libpng (CVE-2026-25646,
  HIGH) builds. Both bases
  sit behind the Alpine 3.23 repo, which the zero-`RUN` letter keeps the
  image from `apk upgrade`-ing, and the nightly scans `Dockerfile` alone,
  so none of these appear in code scanning. Dependabot does not watch
  this base (`.github/dependabot.yml` has one docker entry,
  `directory: "/"`), and could not bump a frozen tag anyway.
  `nginxinc/nginx-unprivileged:stable-alpine` (nginx 1.30.6-r1, alpine
  3.24.2, built 2026-10-19, `USER 101`, `EXPOSE 8080`) builds the same
  image (every proof of this change green on it) with 120 advisories —
  nginx 16 (4 CRITICAL, 2 HIGH, 10 MEDIUM); the 1.28 → stable move is
  the owner's ruling, queued with these numbers.
