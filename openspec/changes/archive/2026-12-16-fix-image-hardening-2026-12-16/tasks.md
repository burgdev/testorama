# Tasks: fix-image-hardening-2026-12-16

THE LAWS: private clone at `~/.tmp-ci/image-hardening-1216` on branch
`fix-image-hardening-2026-12-16` from `50234c9b` (the change contains
only its own files on top of it; the fix round merged `main` `0c43f65d`
first — PRs #14 and #15 — a clean merge); the worktree READ-ONLY; logs
under `~/.tmp-ci/image-hardening-1216-logs/` (the fix round's files are
numbered from `26-`, the fix round 2's from `52-`); `TMPDIR=~/.tmp-ci`. The brief's words are spec
content, carried verbatim in the proposal. The zone: `docker/`, the two
UI compose examples, `DEVELOPMENT.md`, the self-hosting docs, the change
folder, and — since the fix round — the `healthcheck` subcommand's Go
files (`internal/healthcheck/`, `internal/commands/full/healthcheck.go`,
`cmd/testorama/main.go`, `cmd/testorama-srv/{main,serve}.go` and their
tests). Zero `web/src`, zero migration.

## 1. The findings, reproduced before any edit (`50234c9b`)

- [x] 1.1 `trivy config .` (trivy `0.77.0`, installed under the logs folder only, checksum-verified): `docker/Dockerfile.ui` — `DS-0002 (HIGH): Specify at least 1 USER command in Dockerfile with non-root user as argument` and `DS-0026 (LOW)`; `Dockerfile`, `Dockerfile.srv` — `DS-0026 (LOW)` (`before/config-before.txt`).
- [x] 1.2 `trivy image` on the pinned `gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872…`, amd64 and arm64: exactly the four advisories — `DLA-4845-1` ca-certificates `20250419~deb12u1` (fixed `20250419~deb12u2`), `DLA-4792-1` / `DLA-4854-1` / `DLA-4867-1` tzdata `2026b-0+deb12u1` (fixed `2026c`, `2026e`, `2026f`) (`scans/old-amd64.json`, `scans/old-arm64.json`).

## 2. The UI image: unprivileged from start to finish

- [x] 2.1 `docker/Dockerfile.ui`: the final stage is nginx's own unprivileged build (the first round: `nginxinc/nginx-unprivileged:1.28-alpine`; the fix round: the numbered `1.30-alpine`, pinned by digest — 8.2), with `USER 101` and `EXPOSE 8080` stated; the `nginx-check` ship-check stage takes the same base; the installed default variant is `COPY --chown=101:101`; zero `RUN` in the final stage; the header documents the arrangement.
- [x] 2.2 `docker/nginx-default.conf`, `docker/nginx-proxy.conf`: `listen 80; listen [::]:80;` → `listen 8080; listen [::]:8080;`; the exact `location = /env.js` blocks serve `root /tmp/testorama;`. The CSP strings are byte-identical (the `web/tests/security` readers and the justfile's CSP lint read them).
- [x] 2.3 `docker/ui-init.sh`: the proxy variant is substituted straight into `/etc/nginx/conf.d/default.conf` (the template keeps its placeholder); the runtime `env.js` is generated from the bundle's pristine template into `/tmp/testorama/env.js` at every start; the fail-fast checks and `nginx -t` unchanged.
- [x] 2.4 `examples/config/ui-proxy/docker-compose.yml`, `examples/config/ui-split/docker-compose.yml`: `"8090:80"` → `"8090:8080"` (host port unchanged).
- [x] 2.5 Docs: `docs-site/docs/self-hosting/reverse-proxy.md` gains the image's user and port (the compose `ui` block it embeds carries the new mapping); `DEVELOPMENT.md` `BUILD:docker` records the unprivileged image and the server-base facts with the re-pin procedure. Read and left true: `README.md`, the demo recipes, `examples/config/*/README.md` ("UI on :8090" is the host port).

## 3. The server base: the evidence, then the move (ruling 1)

- [x] 3.1 `docker buildx imagetools inspect gcr.io/distroless/static-debian12:nonroot` → `sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab`, the digest both Dockerfiles already pinned (since `497a4f23`, 2026-10-31); the registry's `Docker-Content-Digest` header for the tag agrees (`digests/imagetools-nonroot.txt`). Old digest = new digest.
- [x] 3.2 The cause, read at the source: distroless commit `3833bee1` "Remove debian12 builds" (PR #2156, merged 2026-09-10) deleted the bookworm locks and every debian12 target; `SUPPORT_POLICY.md` lists Debian 13 alone; the newest commit with a `static-debian12` tag is `b105d385` (2026-09-10). The four DLAs were announced 2026-09-23 to 2026-10-29 — after the freeze.
- [x] 3.3 The debian13 candidate resolved and scanned: `gcr.io/distroless/static-debian13:nonroot` → `sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`; `ca-certificates 20250419+deb13u1`, `tzdata 2026f`, 0 OS advisories on amd64 and arm64 (`digests/imagetools-debian13-nonroot.txt`, `scans/debian13-*.json`).

## 4. The first round's proofs — the three images built and run (`proof.sh`, `proof-iter-SUMMARY.txt`)

- [x] 4.1 Builds under `scripts/compile-slot.sh`, the master's helper's commands: `build server rc=0 350s size=73142874`, `build srv rc=0 85s size=55976538`, the UI image `rc=0 181s size=60081500` on its first build (`iter-build-ui.log`); `version server: v0.1.0-alpha.1-iter`, `version srv: v0.1.0-alpha.1-iter`.
- [x] 4.2 The UI container's processes: `docker exec ih-iter-ui ps -o pid,user,comm` — `1 nginx nginx`, `49 nginx nginx`, `50 nginx nginx` …; the host's view `docker top -o pid,uid,gid,comm`: `21 uid/gid 101:101 nginx`; `processes NOT running as nginx inside the container: 0`; `root-owned nginx processes in the container (expect 0): 0`; `docker exec id`: `uid=101(nginx) gid=101(nginx)`.
- [x] 4.3 The SPA on the documented port (`-p 127.0.0.1:18082:8080`): `GET / -> 200 ; GET /env.js -> 200 ; GET /projects/demo/runs (client route) -> 200`; `/assets/index-B9i7hKiU.js -> 200 cache-control=public, max-age=31536000, immutable`; `/env.js cache-control=no-store content-type=application/javascript`, `apiUrl: 'http://localhost:8081'`; `content-security-policy present: 1`; `listen 8080; listen [::]:8080;`.
- [x] 4.4 The writable paths as shipped: `101:101 /etc/nginx/conf.d/default.conf 101:101 /tmp/testorama/env.js`; read-only: `0:0 /etc/testorama 0:0 /etc/testorama/nginx-proxy.conf 0:0 /usr/share/nginx/html 0:0 /usr/share/nginx/html/env.js`; the template stays pristine (2 placeholders); after corrupting `/tmp/testorama/env.js` and `docker restart`, `apiUrl: 'http://localhost:8081'` again.
- [x] 4.5 The proxy variant with the server image as its upstream: `GET / -> 200 ; GET /env.js -> 200 ; GET /api/v1/health through the proxy to the server -> 200`; `proxy_pass http://ih-iter-server:8080;`; `template placeholders kept: 2`; `processes not nginx (expect 0): 0`.
- [x] 4.6 Fail-fast kept: `TESTORAMA_API_URL=not-a-url` → `testorama-ui: TESTORAMA_API_URL must be an absolute http(s) URL (or empty = same-origin), got 'not-a-url'`, `rc=1`.
- [x] 4.7 Both server images to an OK `/healthz`: the server (sqlite on `--tmpfs /data:uid=65532,gid=65532`) — `{"status":"ok"}` `[200]`, `/readyz` `[200]`, the process `65532:65532 testorama`; the serverless flavor (Postgres 17 on a docker network, `PORT=8080`) — `{"status":"ok"}` `[200]`, the process `65532:65532 testo-server`, `/readyz` `[503] migrations-behind-binary` (the flavor's documented posture: migrations run in `jobs`).
- [x] 4.8 The config scan after the first round: `trivy config .` — `docker/Dockerfile.ui: Tests: 27 (SUCCESSES: 26, FAILURES: 1)`, `DS-0026 (LOW)` alone; `DS-0002` gone (`after/config-after.txt`).

## 5. The first round's gates

- [x] 5.1 The rooted assembler `~/.tmp-ci/image-hardening-1216-logs/build-deltas.py` (not committed): `--check --root` exit 0, zero `CHECK FAILED`, `TOTAL replaced words (declared): 6`, `TOTAL lost words: 0` (370 words in, 474 out; `deltas-check.log`).
- [x] 5.2 `openspec validate fix-image-hardening-2026-12-16 --strict`: "Change 'fix-image-hardening-2026-12-16' is valid"; `--all --strict`: "Totals: 30 passed, 0 failed (30 items)" (`gate-validate.log`, `gate-validate-all.log`).
- [x] 5.3 `bash scripts/check-vocabulary.sh`: "vocab: OK — 3169 files walked, no stray L-word outside the 41 allowlisted legitimate uses" (`gate-vocab.log`).
- [x] 5.4 `./devtool typos`: "typos: OK — 2 at or under the dictionary's recorded count 2" (the two pre-existing: `web/src/views/TestRunReportView.vue:7079`, `web/tests/navRailRound3.spec.ts:6`) (`gate-typos.log`).
- [x] 5.5 A18: `git diff --cached --stat -- web/src` empty; zero Go, zero migration; `./devtool lint` not run — no Go file changes in the first round.

## 6. The first round's rulings — resolved by the owner on Dec 16

- [x] 6.1 Ruling 3 (HEALTHCHECK, `DS-0026` × 3): queued by the first round; the owner's "3. what is better? Both?" → both, split by tool (section 8).
- [x] 6.2 Ruling 2 (the delta): `ci-release :: Container image` changed its letter in three declared places and gained ONE scenario, `The UI image runs unprivileged from start to finish`; the fix round re-cuts it in two declared places and adds a second scenario (8.4).
- [x] 6.3 Ruling 1 (the server base): BLOCKED by the first round with the evidence; the owner's "1. yes" → the debian13 move (8.1).

## 7. The first round's commit

- [x] 7.1 One commit by strict pathspec on `fix-image-hardening-2026-12-16` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`, parent `50234c9b` (`646960d2`), then the reviewer's seven verbatim-trivial folds (`c4a291e4`); no other branch touched; the worktree untouched.
- [x] 7.2 Parked for the reviews (A10: code review; no UI review — no pixel moves).

## 8. The fix round — the owner's rulings applied (Dec 16)

- [x] 8.0 `main` `0c43f65d` (PR #14 the web dependencies and the licence notice in the web build; PR #15) merged into the branch first: a clean merge (`a7f7f7eb`, parents `c4a291e4` and `0c43f65d`; `DEVELOPMENT.md` auto-merged with both sides intact). The owner's words carried verbatim in the proposal, inside the dictionary's owner-quote window.
- [x] 8.1 Ruling 1 — `Dockerfile` and `Dockerfile.srv`: `FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` — the digest re-resolved live with `docker buildx imagetools inspect` and confirmed unchanged from the first round's (`digests-r2/debian13-nonroot.txt`).
- [x] 8.2 Ruling 2 — `docker/Dockerfile.ui`: both stages on `nginxinc/nginx-unprivileged:1.30-alpine@sha256:f5116ed4606f3eb015dd4a8e28cb9b351476dc0ad4bc6e9f93b19cec130cdf03` (the numbered tag resolved live; `1.30.6-alpine`, `1.30-alpine` and `stable-alpine` are one digest today; the NUMBERED name is pinned, never `stable-alpine`, never `latest`; `digests-r2/nginx-unpriv-1.30-alpine.txt`).
- [x] 8.3 Ruling 3 — `HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --start-interval=1s --retries=3` in all three Dockerfiles: the servers `CMD ["/usr/local/bin/testorama", "healthcheck"]` / `["/usr/local/bin/testo-server", "healthcheck"]`, the UI `CMD ["sh", "-c", "wget -q -O - http://127.0.0.1:8080/healthz | grep -qx ok"]`; the numbers and their reasons in the design (D3).
- [x] 8.4 The delta re-cut by the rooted assembler: two declared spans (the final-stage clause with all three bases, the digest rule, `HEALTHCHECK` in the metadata clause and the HEALTHCHECK law; the arm64 base) and two appended scenarios; `--check --root` exit 0, `TOTAL replaced words (declared): 8`, `TOTAL lost words: 0` (370 in, 705 out; `35-deltas-check.log`).
- [x] 8.5 Ruling 4 — not this change (the vendored Allure Report moves in its own change): recorded in the proposal's queue notes.

## 9. The `healthcheck` subcommand

- [x] 9.1 `internal/healthcheck/healthcheck.go`: `Target{Addr, TLS}` + `URL()` (a wildcard bind dialed through its loopback; the config default's port 0 refused with `TESTORAMA_ADDR` named), `Check(ctx, target, timeout)` (one GET, no proxy from the environment, no kept connection; nil on 200), `Command(ctx, prog, args, target, stdout, stderr)` (`--addr`, `--timeout` default 3 s; help 0; usage 2; pass 0 with one stdout line; failure 1).
- [x] 9.2 `cmd/testorama`: `case "healthcheck"` → `full.Healthcheck` (`internal/commands/full/healthcheck.go`: `config.FromEnv()`, the TLS posture from `server.tls`); the arm exits without capturing (a probe's verdict is not a crash); the root help gains the block.
- [x] 9.3 `cmd/testorama-srv`: `resolveListen` extracted from `serve` (the flavor's one address law: `--addr` > `TESTORAMA_ADDR` > `PORT` > the config default); `healthcheckCommand` shares it; `case "healthcheck"`; the root help gains the block; the package doc names the arm.
- [x] 9.4 The unit test (`internal/healthcheck/healthcheck_test.go`): the address law (9 cases), 200-and-only-200 (204, 301, 503 fail; the request is `GET /healthz`), the failure causes (refused, budget, plain HTTP against a TLS listener), TLS without judging the certificate, and the command's contract (one stdout line on a pass, nothing on stdout on a failure, `--addr` override, the config default refused with the knob named, usage errors, help on stderr).
- [x] 9.5 The wiring tests: `cmd/testorama/healthcheck_e2e_test.go` (`TestE2EHealthcheckArm`: the wildcard `TESTORAMA_ADDR` reaches the check, exit 0 / 1 / 2, the config default names the knob; `TestE2EHealthcheckFailureIsNeverCaptured`: a failing probe with the error plane wired reaches the DSN stub zero times); `cmd/testorama-srv/healthcheck_test.go` (`TestSrvHealthcheckArm`: `PORT` alone, `TESTORAMA_ADDR` over `PORT`, the default, a malformed `PORT`, usage, help).
- [x] 9.6 The docs line: `docs-site/docs/self-hosting/monitoring.md` "Health checks" names the subcommand and its exit contract (10.1).

## 10. The docs and the compose examples

- [x] 10.1 `docs-site/docs/self-hosting/monitoring.md`: a "Health checks" section — the images' built-in checks (what each dials, interval, start period, timeout, retries), liveness-only, the platform probes (liveness `/healthz`, readiness `/readyz`, restart-on vs route-on), the fresh-database `/readyz` 503 until the first `jobs` pass, and the two probe forms (Kubernetes; Compose override).
- [x] 10.2 `docs-site/docs/self-hosting/serverless.md`: one sentence on the image's own `HEALTHCHECK` (`PORT`) and the fresh-database `/readyz`, linking to the section.
- [x] 10.3 `examples/config/ui-proxy/docker-compose.yml`: `ui` → `depends_on: testorama: condition: service_healthy` (the embedded block in `reverse-proxy.md` follows). `examples/config/ui-split/docker-compose.yml`: `api-edge` gains the condition; the static `ui` keeps start order only (commented why).
- [x] 10.4 `DEVELOPMENT.md` `BUILD:docker`: the UI base named with its digest; "Base digests, and the re-pin procedure" (debian13; the numbered nginx tag; the digest rule for each: zero OS advisories on the server images, the UI base's count recorded and re-resolved; Dependabot's `/`-only watch); "The in-image health checks" (the numbers, the reasons, the two probes, change the three together).

## 11. The proofs (the brief's d)

Run on the working tree's images before the commit (`build3.sh`, `proof-r2.sh`, `mutants-r2.sh`; `32-iter-*`, `36-proof-r2iter.out`, `proof-r2iter-SUMMARY.txt`, `mutants-r2iter.txt`), then re-run on the committed tree — the committed-tree run is the handoff's record.

- [x] 11.1 The three images built from the tree under `scripts/compile-slot.sh`: `build server rc=0 195s size=74001494`, `build ui rc=0 101s size=66903921`, `build srv rc=0 49s size=56245334` (`32-iter-build-*.log`); the committed tree's three are rebuilt cold (`--no-cache`).
- [x] 11.2 `docker image inspect` shows each HEALTHCHECK config (`Interval 30s, Timeout 5s, StartPeriod 10s, StartInterval 1s, Retries 3`); `docker ps` reports `(healthy)` within the start period: the server 1.3 s, the serverless flavor 2.4 s, the UI 1.3 s, the UI proxy 1.3 s after the first start (`Up 2 seconds (healthy)`, `Up 1 second (healthy)`; every `FailingStreak` 0).
- [x] 11.3 The UI image as uid 101 on 8080 (`docker exec id` → `uid=101(nginx)`; 21 nginx processes at `101:101`, 0 root-owned) with `/healthz` `[200] body='ok' cache-control='no-store' content-type='text/plain'`; both server images to `/healthz` `[200]`; the serverless flavor's `/readyz` `[503] migrations-behind-binary (version table unreadable)` → `docker exec … testo-server jobs` `rc=0 … "migrated": true` → `/readyz [200]`; the fat server's `/readyz [200]` from boot (its migrations run at boot).
- [x] 11.4 The first review's four mutants still red (`mutants-r2iter.txt`): USER root — `docker exec id` → `uid=0(root)`, 1 root-owned nginx process; listen 80 — the build fails, `bind() to 0.0.0.0:80 failed (13: Permission denied)`; the env.js location removed — `/env.js` `cache-control='no-cache'` serving `apiUrl: '@@TESTORAMA_API_URL@@'`; one compose file at `8090:80` — `GET http://localhost:8090/` → curl `000 rc=56` (the unmutated compose from the same tree: `/`, `/healthz`, `/api/v1/health` all 200, and `up` logs `testorama-1 Healthy` before `ui-1 Started`).
- [x] 11.5 Two new mutants red (`mutants-r2iter.txt`): the server's HEALTHCHECK pointing at a dead port (`--addr 127.0.0.1:9`) — `(unhealthy)` 68 s after start, `FailingStreak=3`, the probe line naming the refusal; the UI's `/healthz` location removed from both variants — `(unhealthy)` 68 s after start, while `curl /healthz` answers `200 text/html` (the SPA fallback).

## 12. The scans (the brief's e)

- [x] 12.1 `trivy image` on the debian13 base, amd64 and arm64: 0 OS advisories (`scans-r2/base-debian13-*.json`; `33-scan-bases.out`); on the built server images: 0 and 0 (`scans-r2/r2iter-server.json`, `r2iter-srv.json`).
- [x] 12.2 `trivy image` on the UI base, both arches: 120 (5 CRITICAL, 28 HIGH, 30 MEDIUM, 57 LOW; nginx 16 — 4 CRITICAL, 2 HIGH, 10 MEDIUM) against the first round's 346 on `1.28-alpine` (`scans-r2/base-nginx-unpriv-1.30-*.json`); the built UI image carries the same 120 (`r2iter-ui.json`; it adds no package).
- [x] 12.3 `trivy config .`: `DS-0002` and `DS-0026` gone from all three Dockerfiles — 0 misconfigurations (`after-r2/config-after-r2.txt`).

## 13. The fix round's gates

- [x] 13.1 `./devtool test` for the new subcommand (`just testf` under `scripts/compile-slot.sh`): the package (`27-test-healthcheck-pkg-v.log`: `TestTargetURL` 9 cases, `TestCheckPassesOnlyOn200` 4, `TestCheckFailures` 3, `TestCheckTLS`, `TestCommand`), the fat binary's wiring (`28-test-healthcheck-fat.log`), the serverless flavor's (`29-test-healthcheck-srv.log`) — all `ok`.
- [x] 13.2 `./devtool typos` — 2, the dictionary's recorded count (`38-gate-typos.log`); `bash scripts/check-vocabulary.sh` — 3178 files walked, OK (`39-gate-vocab.log`); `openspec validate fix-image-hardening-2026-12-16 --strict` — valid (`40-gate-validate.log`), `--all --strict` — 30 passed (`41-gate-validate-all.log`); `dev lint` once, at the very end (the handoff's gate line).
- [x] 13.3 A18: no pixel moves — `git diff --cached --stat -- web/src` empty (the `web/` changes on the branch are main's own, from PR #14).

## 14. The fix round's commit

- [x] 14.1 One commit by strict pathspec on `fix-image-hardening-2026-12-16` as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`, parent the merge `a7f7f7eb`; no other branch touched; the worktree untouched.
- [ ] 14.2 Park (not archived): the change lands after the focused re-check.

## 15. The fix round 2 — the focused re-check's D1 and D2 (`_work/briefs/code-review-fix-image-hardening-2026-12-16.round2-prereview-glm54.md`, FIX-FIRST)

- [x] 15.1 D1 — `internal/healthcheck`'s `Check` no longer follows redirects: the client's `CheckRedirect` returns `http.ErrUseLastResponse` (one GET; the first answer is the verdict — stated in the design's D4 and in S1). The pin, `TestCheckFailures/redirect_with_a_Location`: a 302 WITH a `Location` to a 200 handler fails naming `302` and the listener sees exactly one request; the 204, 301 (without a `Location`) and 503 cases kept. Mutant red: the `CheckRedirect` line removed → `--- FAIL: TestCheckFailures/redirect_with_a_Location` ("err = <nil>, want the failure naming 302"); restored, md5 equal (`go-mutants-r2.txt`).
- [x] 15.2 D2 — `cmd/testorama-srv/healthcheck_test.go` pins `--addr` on the serverless binary: `runSrv(… "healthcheck", "--addr", "0.0.0.0:"+port)` with `PORT` and `TESTORAMA_ADDR` empty → exit 0, the pass line naming `http://127.0.0.1:<port>/healthz`. Mutants red, both at that line (`--- FAIL: TestSrvHealthcheckArm`, "--addr: exit 1"): the reviewer's G5 (the shared `Command` ignoring `--addr`) and the arm dropping its `args`; restored, md5 equal.
- [x] 15.3 The letters: S1 (six sentences, one law each) and S2, and the record lines F1–F3, applied by the reviewer's `folds.py --apply` (exact text, each anchor once on `6a6abfa8`). The assembler: the lane's `build-deltas.py` regenerated by `folds.py --assembler` from the pre-fold copy (`build-deltas.fixround1.py`), byte-identical to the reviewer's `build-deltas.recheck.py`; `--check --root` rc 0, `TOTAL replaced words (declared): 8`, `TOTAL lost words: 0` (370 → 775 words; `58-assembler-check.log`).
- [x] 15.4 The proofs on the committed tree: the focused Go tests (`./internal/healthcheck`, `./cmd/testorama`, `./cmd/testorama-srv`) green through the devtool; the two server images rebuilt from the tip — `(healthy)` in `docker ps`, `/healthz` 200, the srv `/readyz` 503 then 200 after one `jobs` pass; the UI image is untouched by this round (no change under `docker/`), so it is not rebuilt; `dev lint` once at the end, `./devtool typos`, vocab, `openspec validate --strict`, the assembler.
- [x] 15.5 One commit by strict pathspec on top of `6a6abfa8`, as the bot; PARK.

## 16. The fix round 3 — PR #17's CI: D3 (the TLS probe skipped verification) and D4 (the dead-port twin)

- [x] 16.1 D3 — `internal/healthcheck`: `InsecureSkipVerify` is gone (the semgrep law `go-insecure-skip-verify`, no exemption in production code). `Target.TLS` became `Target.TLSCertFile` (the server's own configured certificate, `server.tls.cert_file`); `tlsClientConfig` builds the root pool from that file (the leaf as its own root) and takes `ServerName` from the certificate (`certificateName`: the first DNS SAN a client may verify by — a wildcard is skipped —, else the first IP SAN, else the common name); a file that cannot be read, carries no certificate or names nothing usable fails the check before the dial with the cause named. The TLS posture is resolved in ONE place, `tlsListenerOn` (`internal/commands/full/serve.go`), used by `Serve` and `Healthcheck`. Tests: `TestCheckTLSVerifiesTheConfiguredCertificate` (the configured certificate passes; another fails naming `x509:`; an unreadable file, a file without a certificate, a certificate naming nothing each fail naming the cause) and `TestCertificateName` (5 cases); the non-TLS cases unchanged. Mutant red: `RootCAs` replaced by an empty pool → `--- FAIL: TestCheckTLSVerifiesTheConfiguredCertificate/the_configured_certificate_passes`; restored, md5 equal (`go-mutants-r3.txt`). `just _sec-semgrep` rc 0 — `Findings: 0 (0 blocking)`, `Ran 104 rules on 1456 files: 0 findings.` (`74-sec-semgrep-after.log`; the before: `69-`, 1 blocking).
- [x] 16.2 D3's letter — one sentence, one law, inserted by the assembler into BOTH `openspec/specs/ci-release/spec.md` and the archived delta (byte-identical blocks, 801 words): "Over TLS, the check SHALL verify the listener against the server's own configured certificate (`server.tls.cert_file`, the leaf as its own root) and fail when it cannot." The assembler re-based for the archived state (`build-deltas.py`: the previous letter cut from the root's history at `5d003768`, one declared span, both files checked): `--check --root` rc 0, `TOTAL replaced words (declared): 0`, `TOTAL lost words: 0` (`77-assembler-r3-check.log`). The design's D4 and the proposal's TLS sentence updated.
- [x] 16.3 D4 — `cmd/testorama/healthcheck_e2e_test.go`'s inline `deadPort` (a bind-and-close twin) is gone; the dead port joins the shared helper set: `deadPort(t)` beside `freePort` in `e2e_test.go`, going through `freePort` (no second `net.Listen`); `TestE2ENoFreePortServerBoot` names it with an exact floor (one `freePort` reference inside it). The whole `./cmd/testorama` package through the devtool: `ok … 135.072s`, 66 top-level tests, 0 fail, `--- PASS: TestE2ENoFreePortServerBoot` (`72-test-cmd-testorama-whole.log`; the before: `70-guard-before.log`, red at `healthcheck_e2e_test.go:62`). Mutants red: the inline twin put back (the two test files at `5d003768`) → `healthcheck_e2e_test.go:62 (deadPort): forbidden net.Listen use`; the helper listening inline → `e2e_test.go:264 (deadPort): forbidden net.Listen use` and `freePort references in deadPort = 0, want exact floor 1`; restored, md5 equal.
- [x] 16.4 The proofs on the committed tree: the two server images rebuilt from the tip (cached), `(healthy)` in `docker ps`, `/healthz` 200, the srv `/readyz` 503 then 200 after one `jobs` pass; one TLS run of the server image with a self-signed certificate mounted read-only — `(healthy)` and the health log naming a 200 over TLS; `dev lint` once, `./devtool typos`, vocab, `openspec validate --all --strict` (29 items: the change is archived).
- [x] 16.5 One commit by strict pathspec on top of `5d003768` (the archive commit), as the bot; PARK.
