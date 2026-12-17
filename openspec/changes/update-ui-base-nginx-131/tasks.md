# Tasks: update-ui-base-nginx-131

THE LAWS: private clone at `~/.tmp-ci/ui-base-131` on branch
`update-ui-base-nginx-131` from `55943102ee6ed132b009532c877c2b576e72560c`
(`main` at the dispatch); the worktree READ-ONLY; logs under
`~/.tmp-ci/ui-base-131-logs/`; `TMPDIR=~/.tmp-ci`; no design; zero
`web/src`; zero product code, zero Go, zero migrations, zero workflows (one
Dockerfile, one docs page, the change folder); the box thermally throttling:
one heavy gate at a time, every script under `timeout`; `dev lint` ONCE, at
the end. The master's words are spec content, carried in the proposal.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 The lane-worker skill, the image lane's build script (`build3.sh`),
  proof pattern (`proof.sh`) and scan script (`scan-bases.sh`), the
  docs-deploy lane's assembler, the precedent micro
  (`fix-micro-2026-12-17-b`: proposal, tasks, delta) read.
- [x] 1.2 The clone by a plain local `git clone` of the shared repo (no lock
  on the worktree's index), the branch cut at `55943102`; `just dev-build`:
  "devtool: built ./devtool" in 0.57s (`02-dev-build.log`).
- [x] 1.3 The facts read, not assumed:
  - the forced nightly, run `50018625620` (a `workflow_dispatch` on
    `55943102`, 09:16 UTC): three `trivy` legs green; the open code-scanning
    alerts after it: 126, ALL on `library/testorama-ui` (5 critical, 31 high,
    33 medium, 57 low), none on the server images; by package, from the
    alert tables: nginx 6 and Alpine's own 30
    (`20-nightly-run.log`, `21-nightly-trivy-{ui,server,srv}.log`,
    `22-alerts-*.summary`);
  - the line: `stable-alpine` = `1.30-alpine` = `1.30.6-alpine` =
    `f5116ed4…`; `mainline-alpine` = `1.31-alpine` = `1.31.7-alpine` =
    `b5047b9b…`; no `1.30.7-alpine` tag (`13-imagetools-inspect.log`,
    `14-stable-vs-mainline.log`) — the brief's rule text ("current stable
    release ... today 1.31-alpine") is false on "stable"; the letter, the
    comment and the docs state the mainline;
  - the 1.31 index digest `b5047b9b…` is live, eight platforms, amd64 and
    arm64 among them (the re-pin procedure's step 1);
  - the live mentions of the 1.30 line outside the archive and the ledger:
    `DEVELOPMENT.md` (two), `docker/Dockerfile.ui`'s comment (one), the
    letter (two) — all four files this change's.

## 2. The items

- [x] 2.1 Item 1 — `docker/Dockerfile.ui`: PR #25's exact two-line diff
  (`gh pr diff 25 -R burgdev/testorama` → `git apply`; `10-pr25.diff`,
  `11-applied.diff`): the tag AND its digest on both `FROM` lines; the file
  verified byte-identical to the PR head's file (`12-pr25-Dockerfile.ui`)
  before the comment edit. The comment: "(1.30) ... stable line" → "newest
  minor line (1.31 today — the mainline; Dependabot's `/docker` entry bumps
  it)". +6 −4 (the two `FROM` lines; the comment: four lines for two).
- [x] 2.2 Item 2 — the delta through the rooted assembler (task 4.1):
  `openspec/changes/update-ui-base-nginx-131/specs/ci-release/spec.md`, one
  MODIFIED requirement (`Container image`), two declared replacements.
- [x] 2.3 Item 3 — `DEVELOPMENT.md`: the UI image paragraph's base
  (`1.31-alpine`), the digest rule's line (`1.31-alpine@sha256:b5047b9b…`),
  the base's history in the paragraph's own voice (six lines), step 3's
  count line (the two bases' HIGH/CRITICAL-with-a-fix counts of Dec 17).
  +15 −6.

## 3. The proofs (the image built from the tip and RUN)

- [x] 3.1 The builds, `build3.sh` over the UI spec under the compile slot,
  from the clone's tree: cached — `build ui rc=0 82s size=67568906`
  (`40-build3.out`, `40-build-ui.log`); cold (`BUILD3_NOCACHE=1`) — `build
  ui rc=0 94s size=67568906` (`41-build3.out`, `41-build-ui.log`). The
  comparison image: the parent tree (`git archive 55943102`), cached — `build
  ui rc=0 2s size=66904423` (`42-build3.out`; `web/` unchanged between the
  parent and the tip, so only the nginx stages rebuilt).
- [x] 3.2 The runtime proofs (`proof-ui.sh`, the proof pattern's UI section;
  `proof-131cold-SUMMARY.txt`, `proof-131cached-SUMMARY.txt` — identical on
  both builds):
  - every process uid 101: `docker top` 21 processes (static) and 21
    (proxy), `101:101` × all; `docker exec id` → `uid=101(nginx)
    gid=101(nginx)`; pid 1 → `nginx /usr/sbin/nginx ... Uid: 101 101 101
    101`; processes not nginx: 0;
  - `listen 8080` (and `[::]:8080`); the listener sockets `:1F90` on v4 and
    v6;
  - `GET /healthz` → `ok [200]`, the body exactly `ok`; `GET /` → 200
    `text/html`; `/env.js` 200; the client route 200; an asset 200
    `immutable`; a missing asset 404;
  - `nginx -t` as uid 101: in the build — `nginx-check`'s `RUN` carries both
    `test is successful` lines (`41-build-ui.log`), the stage inherits the
    base's `USER 101` (`docker image inspect` → `User=101`), and a tiny
    `--progress=plain` build from the same base prints `101` / `nginx` /
    `nginx version: nginx/1.31.7` / `test is successful` for a `RUN` of that
    shape (`55-nginx-check-uid-build.log`); at runtime — `docker exec <ui>
    nginx -t` → `syntax is ok`, `test is successful`;
  - `env.js` regenerated on restart: `/tmp/testorama/env.js` (`101:101`)
    corrupted → `/env.js` answers `corrupted`; after `docker restart`,
    `apiUrl: 'http://localhost:8081'` again, ownership `101:101`,
    `/healthz` `ok [200]`, every process uid 101 again;
  - the base's facts inside the image: `nginx/1.31.7`, Alpine `3.24.2`,
    `nginx-1.31.7-r1`, `USER 101`, `EXPOSE 8080`, the `HEALTHCHECK` as
    before; `Health.Status=healthy after 1s`, failing streak 0; the proxy
    variant: `proxy_pass` to the upstream, `/`, `/env.js`, `/healthz` and an
    asset all 200; fail-fast on a bad `TESTORAMA_API_URL`: rc 1 with the
    message.
- [x] 3.3 The scans (the local Trivy 0.77.0, DB of 2026-12-17, the master's
  flags `--ignore-unfixed --severity HIGH,CRITICAL`; `60-scans.out`,
  `scans/COUNTS.txt`): the built 1.31 image — **30** (1 critical, 29 high;
  nginx 0); the parent's built 1.30 image — **36** (5 critical, 31 high;
  nginx 6: CVE-2026-113425, -121810, -123007, -123633 critical, -118899,
  -123634 high, `1.30.6-r1 → 1.30.7-r0`); the base tags equal their built
  images on both arches (1.31: 30, 1.30: 36; amd64 and arm64) — the `COPY`
  layers add no OS package. The 30 that remain are Alpine's own: libxml2 7,
  libexpat 4, libxslt 3, busybox 2, busybox-binsh 2, libcrypto3 2, libssl3
  2, ssl_client 2, curl 1, libcurl 1, musl 1, musl-utils 1, zlib 1,
  brotli-libs 1 (critical) — QUEUED (the proposal).

## 4. The pins, the mutants and the gates

- [x] 4.1 The rooted assembler (`ui-base-131-logs/build-deltas.py`, not
  committed; the docs-deploy lane's copy re-rooted, the image-hardening
  lane's exit rule): `--check --root` rc 0 — `== ci-release :: Container
  image: previous letter @55943102 995 words -> delta 1003 words; declared
  spans 2, replaced words 3 (declared), lost words 0`; "check ok:
  openspec/specs/ci-release/spec.md untouched (equals the letter
  @55943102)"; "check ok: …/specs/ci-release/spec.md matches derivation"
  (`30-deltas-build.log`, `31-deltas-check.log`).
- [x] 4.2 `ui-base-131-logs/pins-check.py` (not committed): 13 pins over the
  four files, green on the tree (`32-pins-green.log`, "pins-check: OK — 13
  of 13 green").
- [x] 4.3 The eleven mutants (`mutants.py`, each an exact-text replacement on
  a scratch copy; `33-mutants.log`): "mutants: 11 of 11 red at their pin" —
  M1 the `nginx-check` stage left on 1.30 → P1; M2 the final digest's one
  hex digit → P1; M3 the comment's number stale → P2; M4 an `apk upgrade`
  layer in the final stage (the forbidden cure) → P3; M5 the prose back to
  the bare literal → P4; M6 the scenario's number at 1.30 → P4b/P4c; M7 a
  second requirement in the delta → P4d; M8 the root spec edited (a
  `--shared` clone) → P5; M9 the UI image line at 1.30 → P6; M10 the line
  named "stable" (the brief's wording) → P6d; M11 the digest line on the old
  digest → P6b. The real tree green before and after; the scratch removed.
- [x] 4.4 The workflow pins untouched: `git diff --quiet 55943102 --
  .github/` rc 0; nothing staged under `.github/` (`70-gates.log`).
- [x] 4.5 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (`71-typos.log`; both pre-existing).
- [x] 4.6 `bash scripts/check-vocabulary.sh` with the change staged:
  "vocab: OK" (`72-vocab.log`).
- [x] 4.7 `openspec validate update-ui-base-nginx-131 --strict`: "Change
  'update-ui-base-nginx-131' is valid" (`73-validate.log`).
- [x] 4.8 `./devtool lint` ONCE, at the end: rc 0 (`74-lint.log`).
- [x] 4.9 A18: `git diff --cached --stat -- web/src` empty; zero product
  code, zero Go, zero migration, zero workflow; one Dockerfile (+6 −4), one
  docs page (+15 −6), and the change folder (proposal, tasks, the delta).

## 5. The clone's commit

- [x] 5.1 One commit by strict pathspec on `update-ui-base-nginx-131` as
  `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`,
  parent `55943102`; no other branch touched; the worktree untouched.
- [ ] 5.2 Park for the one GLM review (A13) and the master's landing. THE
  OWNER'S RULING carried: the UI base follows nginx's mainline (the
  proposal, item 2) — confirmed at the review, or the change is not landed.

## A conduct note

- The brief's rule text named 1.31 "nginx's current stable release"; the
  tags read otherwise (`stable-alpine` is 1.30). The letter, the comment
  and the docs state the true line and the handoff carries the fact first;
  no file was written to match the brief's wording against the fact.
- The proof script removed its own network before the containers attached
  on the first run (every proof line red by that, none by the image); the
  pattern's order restored (containers before the runs, the network at the
  end) and both images proven again. The mutants runner's first two runs
  reported NOT RED for red pins (the matcher read the line's prefix, which
  is `RED `) and its root-spec mutant lacked a directory; both fixed in the
  checks, the files untouched — the check serves the files.
