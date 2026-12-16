# Tasks: fix-image-hardening-2026-12-16

THE LAWS: private clone at `~/.tmp-ci/image-hardening-1216` on branch
`fix-image-hardening-2026-12-16` from `50234c9b` (that commit is `main`;
the change contains only its own files on top of it); the worktree
READ-ONLY; logs under `~/.tmp-ci/image-hardening-1216-logs/`;
`TMPDIR=~/.tmp-ci`; another lane owns `web/package.json`,
`web/pnpm-lock.yaml` and `web/tests/defectCompareGroups.spec.ts` —
untouched (the diff under `web/` is empty). The brief's words are spec
content, carried verbatim in the proposal. Zero Go, zero `web/src`; the
zone is `docker/`, the two UI compose examples, `DEVELOPMENT.md`,
`docs-site/docs/self-hosting/reverse-proxy.md` and the change folder.

## 1. The findings, reproduced before any edit (`50234c9b`)

- [x] 1.1 `trivy config .` (trivy `0.77.0`, installed under the logs folder only, checksum-verified): `docker/Dockerfile.ui` — `DS-0002 (HIGH): Specify at least 1 USER command in Dockerfile with non-root user as argument` and `DS-0026 (LOW)`; `Dockerfile`, `Dockerfile.srv` — `DS-0026 (LOW)` (`before/config-before.txt`).
- [x] 1.2 `trivy image` on the pinned `gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872…`, amd64 and arm64: exactly the four advisories — `DLA-4845-1` ca-certificates `20250419~deb12u1` (fixed `20250419~deb12u2`), `DLA-4792-1` / `DLA-4854-1` / `DLA-4867-1` tzdata `2026b-0+deb12u1` (fixed `2026c`, `2026e`, `2026f`) (`scans/old-amd64.json`, `scans/old-arm64.json`).

## 2. The UI image: unprivileged from start to finish

- [x] 2.1 `docker/Dockerfile.ui`: the final stage is `nginxinc/nginx-unprivileged:1.28-alpine` (multi-arch: amd64, arm64, arm/v7, 386, ppc64le, riscv64, s390x), with `USER 101` and `EXPOSE 8080` stated; the `nginx-check` ship-check stage moves to the same base; the installed default variant is `COPY --chown=101:101`; zero `RUN` in the final stage; the header documents the arrangement.
- [x] 2.2 `docker/nginx-default.conf`, `docker/nginx-proxy.conf`: `listen 80; listen [::]:80;` → `listen 8080; listen [::]:8080;`; the exact `location = /env.js` blocks serve `root /tmp/testorama;`. The CSP strings are byte-identical (the `web/tests/security` readers and the justfile's CSP lint read them).
- [x] 2.3 `docker/ui-init.sh`: the proxy variant is substituted straight into `/etc/nginx/conf.d/default.conf` (the template keeps its placeholder); the runtime `env.js` is generated from the bundle's pristine template into `/tmp/testorama/env.js` at every start; the fail-fast checks and `nginx -t` unchanged.
- [x] 2.4 `examples/config/ui-proxy/docker-compose.yml`, `examples/config/ui-split/docker-compose.yml`: `"8090:80"` → `"8090:8080"` (host port unchanged).
- [x] 2.5 Docs: `docs-site/docs/self-hosting/reverse-proxy.md` gains the image's user and port (the compose `ui` block it embeds carries the new mapping); `DEVELOPMENT.md` `BUILD:docker` records the unprivileged image and the server-base facts with the re-pin procedure. Read and left true: `README.md`, the demo recipes, `examples/config/*/README.md` ("UI on :8090" is the host port).

## 3. The server base: BLOCKED (ruling 3) — no digest moves

- [x] 3.1 `docker buildx imagetools inspect gcr.io/distroless/static-debian12:nonroot` → `sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab`, the digest both Dockerfiles already pin (since `497a4f23`, 2026-10-31); the registry's `Docker-Content-Digest` header for the tag agrees (`digests/imagetools-nonroot.txt`). Old digest = new digest.
- [x] 3.2 The cause, read at the source: distroless commit `3833bee1` "Remove debian12 builds" (PR #2156, merged 2026-09-10) deleted the bookworm locks and every debian12 target; `SUPPORT_POLICY.md` lists Debian 13 alone; the newest commit with a `static-debian12` tag is `b105d385` (2026-09-10). The four DLAs were announced 2026-09-23 to 2026-10-29 — after the freeze. `Dockerfile` and `Dockerfile.srv` are not touched by this change.
- [x] 3.3 The debian13 candidate resolved and scanned for the ruling: `gcr.io/distroless/static-debian13:nonroot` → `sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`; `ca-certificates 20250419+deb13u1`, `tzdata 2026f`, 0 OS advisories on amd64 and arm64 (`digests/imagetools-debian13-nonroot.txt`, `scans/debian13-*.json`).

## 4. The proofs — the three images built and run (`proof.sh`, `proof-iter-SUMMARY.txt`)

- [x] 4.1 Builds under `scripts/compile-slot.sh`, the master's helper's commands: `build server rc=0 350s size=73142874`, `build srv rc=0 85s size=55976538`, the UI image `rc=0 181s size=60081500` on its first build (`iter-build-ui.log`); `version server: v0.1.0-alpha.1-iter`, `version srv: v0.1.0-alpha.1-iter`.
- [x] 4.2 The UI container's processes: `docker exec ih-iter-ui ps -o pid,user,comm` — `1 nginx nginx`, `49 nginx nginx`, `50 nginx nginx` …; the host's view `docker top -o pid,uid,gid,comm`: `21 uid/gid 101:101 nginx`; `processes NOT running as nginx inside the container: 0`; `root-owned nginx processes in the container (expect 0): 0`; `docker exec id`: `uid=101(nginx) gid=101(nginx)`.
- [x] 4.3 The SPA on the documented port (`-p 127.0.0.1:18082:8080`): `GET / -> 200 ; GET /env.js -> 200 ; GET /projects/demo/runs (client route) -> 200`; `/assets/index-B9i7hKiU.js -> 200 cache-control=public, max-age=31536000, immutable`; `/env.js cache-control=no-store content-type=application/javascript`, `apiUrl: 'http://localhost:8081'`; `content-security-policy present: 1`; `listen 8080; listen [::]:8080;`.
- [x] 4.4 The writable paths as shipped: `101:101 /etc/nginx/conf.d/default.conf 101:101 /tmp/testorama/env.js`; read-only: `0:0 /etc/testorama 0:0 /etc/testorama/nginx-proxy.conf 0:0 /usr/share/nginx/html 0:0 /usr/share/nginx/html/env.js`; the template stays pristine (2 placeholders); after corrupting `/tmp/testorama/env.js` and `docker restart`, `apiUrl: 'http://localhost:8081'` again.
- [x] 4.5 The proxy variant with the server image as its upstream: `GET / -> 200 ; GET /env.js -> 200 ; GET /api/v1/health through the proxy to the server -> 200`; `proxy_pass http://ih-iter-server:8080;`; `template placeholders kept: 2`; `processes not nginx (expect 0): 0`.
- [x] 4.6 Fail-fast kept: `TESTORAMA_API_URL=not-a-url` → `testorama-ui: TESTORAMA_API_URL must be an absolute http(s) URL (or empty = same-origin), got 'not-a-url'`, `rc=1`.
- [x] 4.7 Both server images to an OK `/healthz`: the server (sqlite on `--tmpfs /data:uid=65532,gid=65532`) — `{"status":"ok"}` `[200]`, `/readyz` `[200]`, the process `65532:65532 testorama`; the serverless flavor (Postgres 17 on a docker network, `PORT=8080`) — `{"status":"ok"}` `[200]`, the process `65532:65532 testo-server`, `/readyz` `[503] migrations-behind-binary` (the flavor's documented posture: migrations run in `jobs`).
- [x] 4.8 The config scan after: `trivy config .` — `docker/Dockerfile.ui: Tests: 27 (SUCCESSES: 26, FAILURES: 1)`, `DS-0026 (LOW)` alone; `DS-0002` gone; no new finding (`after/config-after.txt`).

## 5. The gates

- [x] 5.1 The rooted assembler `~/.tmp-ci/image-hardening-1216-logs/build-deltas.py` (not committed): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL replaced words (declared): 6`, `TOTAL lost words: 0` (370 words in, 474 out; `deltas-check.log`).
- [x] 5.2 `openspec validate fix-image-hardening-2026-12-16 --strict`: "Change 'fix-image-hardening-2026-12-16' is valid"; `--all --strict`: "Totals: 30 passed, 0 failed (30 items)" (`gate-validate.log`, `gate-validate-all.log`).
- [x] 5.3 `bash scripts/check-vocabulary.sh`: "vocab: OK — 3169 files walked, no stray L-word outside the 41 allowlisted legitimate uses" (`gate-vocab.log`).
- [x] 5.4 `./devtool typos`: "typos: OK — 2 at or under the dictionary's recorded count 2" (the two pre-existing: `web/src/views/TestRunReportView.vue:7079`, `web/tests/navRailRound3.spec.ts:6`) (`gate-typos.log`).
- [x] 5.5 A18: `git diff --cached --stat -- web/src` empty; zero Go, zero migration; `./devtool lint` not run — no Go file changes, so its verdict cannot move.

## 6. The rulings

- [x] 6.1 Ruling 1, HEALTHCHECK (`DS-0026` × 3): the owner's decision, queued with both options and their costs (proposal, Ruling 1); none added.
- [x] 6.2 Ruling 2, the delta: `ci-release :: Container image` changes its letter in three declared places (the UI image's final base, twice; the metadata clause) and gains ONE scenario, `The UI image runs unprivileged from start to finish`; the sentences read are quoted in the proposal. `security`'s `Nightly finding` was read and does not bind the images.
- [x] 6.3 Ruling 3, the server base: BLOCKED with the evidence — the `static-debian12` tag is frozen upstream at the digest already pinned; the debian13 move (digest `sha256:8ce6dd87…`, 0 OS advisories) is the owner's decision; `DEVELOPMENT.md` carries the facts and the procedure.

## 7. The clone's commit

- [x] 7.1 One commit by strict pathspec on `fix-image-hardening-2026-12-16` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`, parent `50234c9b`; no other branch touched; the worktree untouched.
- [ ] 7.2 Park for the reviews (A10: code review; no UI review — no pixel moves) and the master's landing.
