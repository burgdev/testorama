# Tasks: fix-micro-2026-12-17

THE LAWS: private clone at `~/.tmp-ci/micro-1217` on branch `fix-micro-2026-12-17`
from `56cd3024ce3b092c304eeff0e8b88896fedbf688` (`main` at the dispatch; its
parent `f92a44ef`); the worktree READ-ONLY; logs under
`~/.tmp-ci/micro-1217-logs/`; `TMPDIR=~/.tmp-ci`; no design; zero `web/src`;
zero product code (one Go comment, one OpenAPI schema, three tests, one
justfile leg); Go tests only through `./devtool test` under
`scripts/compile-slot.sh` with `GOFLAGS=-p=4 GOMAXPROCS=4`; one heavy gate at
a time (the box thermally throttling); `dev lint` ONCE, at the end. The
owner's words are spec content, carried verbatim in the proposal.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Both confirmation records read first, in full:
  `_work/briefs/train-confirmation-1217c-opus.md` (CONFIRMED; H2; R2, R3, R4;
  the unnamed `document.open` road) and `train-confirmation-1217-sonnet.md`
  (CONFIRMED; defects 1–3; the N1 mutant; the trailing-dot probe).
- [x] 1.2 The clone made from the worktree by a plain local `git clone`
  (reads only; no lock on the worktree's index), the branch cut at `56cd3024`
  (`00-clone.log`); `just dev-build`: "devtool: built ./devtool" in 0.4 s
  (`01-dev-build.log`).
- [x] 1.3 The private install in the clone's own `web/node_modules` (a
  directory, never a symlink): `pnpm install --frozen-lockfile
  --prefer-offline`, "Done in 2.5s", pid 4016156 (`02-pnpm-install-web.log`,
  `.pid`); `docs-site/node_modules` installed by the docs recipe itself.
- [x] 1.4 The facts read, not assumed: the licence inventory is read from
  disk at test time (`LoadVendoredLicenceInventory`, `os.ReadFile`), so a
  mutant on it compiles nothing; the reference options line carries 43 key
  paths, ours 41 (the two: the release's `executor.type` and
  `executor.reportUrl`); the server loads its TLS pair once at boot
  (`newTLSListener`, `internal/commands/full/serve.go`); the UI image
  listened on 80 at `v0.1.0-alpha.1` and on 8080 since PR #17
  (`docker/nginx-default.conf`, `EXPOSE 8080`); the five release keys'
  derivations in `internal/reports/synthesize.go` (`identityOf`,
  `testCaseOf`, `hasRetriesStatusChange`, the result detail's writer);
  `api/openapi-v1.json` and the dated snapshot byte-identical before the
  change (md5 `b1842f9b…`, 1,015,986 bytes).

## 2. The items

- [x] 2.1 Item 1 — `just _sec-licenses`: the third leg's `-run` list gains
  `TestVendoredNoticeIsGenerated`; the leg's comment says why (six lines).
- [x] 2.2 Item 2 — `internal/reports/shell_mirror_test.go`: `orderedKeys`
  (the top level) becomes `orderedKeyPaths` (every key path, document order,
  recursive: `walkObject`/`walkValue`, arrays walked for objects);
  `underPrefix` splits `executor.*` out; `executorKeyPaths` is the constant
  of our shape as landed; `firstDifference` names the first parting; the
  file's header names the nested walk.
- [x] 2.3 Item 3 — `internal/healthcheck/healthcheck_test.go`:
  `stallingListener`/`serveStalling` (accepts, never answers; connections
  counted and closed with the test) and
  `TestCheckSpentBudgetStopsAtTheFirstLoopback` (one port on both loopbacks
  through `samePortOnBothLoopbacks`; the first loopback stalls, the second
  is an HTTP stub answering 200; the pins: no connection and no request on
  the second, the failure names the first and the deadline and never
  `[::1]`, the return within `2×budget`; one log line with the measures).
- [x] 2.4 Item 4 — `docs-site/docs/self-hosting/monitoring.md`: the TLS
  paragraph (ten lines as the lane built it, thirteen after the review's
  fold) after the wildcard/TLS sentence; one comment line in the Kubernetes
  block. +12 lines as the lane built it (+15 after the fold), nothing else.
- [x] 2.5 Item 5 — `internal/server/openapi.go`: `ResultDocument` gains
  `testCaseHash`, `parametersHash`, `retryHash`, `environmentHash`
  (`map[string]any{"type": "string", "nullable": true, …}`),
  `retriesStatusChange`; `testCase`'s object, `id` and `allureId`
  descriptions say the empty `allureId` is omitted. `./devtool openapi`
  (`09-devtool-openapi.log`): `api/openapi-v1.json` +24 −3, nothing else;
  the dated snapshot recut by `cp api/openapi-v1.json
  docs-site/static/openapi-specs/2026-11-09.json` (the cut-date law), +24 −3,
  `cmp` identical (md5 `72d2dd7b…`, 1,017,631 bytes).
- [x] 2.6 Item 6 — `docs-site/docs/self-hosting/upgrade.md`: the port
  paragraph (six lines) under "The basic upgrade". +7 lines, nothing else.
- [x] 2.7 Item 7 — `internal/reports/shell.go`: `openGuardScript`'s header
  gains one sentence at the end of THE RULE (three lines). A comment; +4 −1
  (the re-wrapped line).
- [x] 2.8 The delta, through the rooted assembler (task 4.3).

## 3. The pins and the mutants (each red, then restored)

- [x] 3.1 Item 1's three mutants, each: the OLD leg's command line by hand
  under the compile slot, then the GATE `just _sec-licenses` with the new
  list; restored by `git checkout --` of the one mutated file (none carried
  an edit of this lane), md5 verified (`03-lic-mutants-summary.log`,
  `lic-*-oldleg.log`, `lic-*-gate.log`):
  - a row removed (`ansi-to-html@0.7.2`, 16 lines): old leg rc 0; GATE rc 1 —
    `--- FAIL: TestVendoredNoticeIsGenerated`,
    `vendor_inventory_test.go:137` (143805 bytes committed, 143247 rendered)
    and `:164` (the table);
  - a variant licence text altered (one line appended to
    `vendor_licenses/marked@16.4.2.LICENSE`): old leg rc 0; GATE rc 1 — `:137`
    (143844 rendered);
  - the canonical `licenses/mit.txt` altered (one line appended): old leg rc
    0; GATE rc 1 — `:137` (143854 rendered).
- [x] 3.2 Item 2's pin green on the untouched product (`04-mirror-green.log`);
  the path lists printed once by a scratch test, deleted at once
  (`05-scratch-paths.log`, `.lists.txt`); the mutants, each through
  `./devtool test TestShellMirrorsReference ./internal/reports`
  (`06-mirror-mutant-*.log`): N1 `ci.jobRunName` → `json:"-"` — `:82`, "at
  18: got `ci.jobRunBranch`, want `ci.jobRunName`"; N1b
  `executor.buildOrder` → `json:"-"` — `:85`; N1c `runSummary.duration` →
  `json:"-"` — `:82`. Taken again on the FINAL files after item 7 and the
  helper's rewording (`07-mirror-green-final.log`,
  `07-mirror-mutant-N1-final.log`: `:82`, the same line), the restore through
  a kept copy, md5 `6d0e35a5…` before and after.
- [x] 3.3 Item 3's pin: `-race -count=3 -v` by hand (`08-hc-green-v.log`) —
  `--- PASS` ×3, "the budget 500ms spent on http://127.0.0.1:<port>/healthz
  (1 connection(s) held, never answered); [::1]:<port> not asked; Check
  returned after 500.49ms / 500.34ms / 501.32ms"; the mutant (the break
  dropped, `i > 0 &&` → `i < 0 &&`) through the devtool
  (`08-hc-mutant-break-dropped.log`): `healthcheck_test.go:424`, "the second
  loopback ([::1]:<port>) was asked after the budget was spent: 1 request(s),
  its first connection from "[::1]:<port>" — want none"; restored from a kept
  copy, md5 `6fc1321e…` before and after.
- [x] 3.4 Item 5's two pins (`10-openapi-tests.log`): `ok
  github.com/burgdev/testorama/internal/server 1.527s`; the pre-change
  artifacts put back (`10-openapi-tests-stale.log`): `openapi_test.go:42`
  ("api/openapi-v1.json is stale") and `:134` ("…2026-11-09.json drifted
  from generated OpenAPI"); the new artifacts restored from kept copies,
  `cmp` identical.

## 4. The gates

- [x] 4.1 The touched families whole through the devtool:
  `./devtool test . ./internal/reports` — `ok … 161.389s` (-race)
  (`12-reports-whole.log`); `./devtool test . ./internal/healthcheck` — `ok
  … 1.638s` (`13-healthcheck-whole.log`); the server's two OpenAPI tests
  focused (`10-openapi-tests.log`, above).
- [x] 4.2 `just _sec-licenses` on the final tree: rc 0 — "security: web
  dependency licenses within the allowlist", "compile-slot: took slot 1 of
  2", "ok … internal/reports 1.150s", "security: the Go-embedded trees'
  inventory check passed" (`14-sec-licenses-green.log`).
- [x] 4.3 The rooted assembler (`micro-1217-logs/build-deltas.py`, not
  committed; a copy of the hc-names lane's, re-rooted):
  `--check --root` rc 0 — `== tui :: The result-document API: previous letter
  @56cd3024 83 words -> delta 165 words as the lane built it, 168 after the
  review's fold; declared spans 1, replaced words 0 (declared), lost words 0`;
  "check ok: openspec/specs/tui/spec.md untouched
  (equals the letter @56cd3024)"; "check ok: …/specs/tui/spec.md matches
  derivation" (`11-deltas-build.log`, `11-deltas-check.log`).
- [x] 4.4 `openspec validate fix-micro-2026-12-17 --strict`: "Change
  'fix-micro-2026-12-17' is valid"; `--all --strict`: "Totals: 30 passed, 0
  failed (30 items)" (`17-validate.log`, `17-validate-all.log`).
- [x] 4.5 `./devtool docs build --quiet`: rc 0 in 3m18s (`16-docs-build.log`);
  the built site carries both new passages
  (`build/self-hosting/monitoring/index.html`,
  `build/self-hosting/upgrade/index.html`) and the built
  `openapi-specs/2026-11-09.json` equals the canonical; by hand, no compile:
  `node scripts/docs-versions-check.mjs` — "docs-versions-check: OK — API
  axis: registry [2026-11-09] ↔ dated specs in lockstep"
  (`16b-docs-versions-check.log`).
- [x] 4.6 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (both pre-existing: `TestRunReportView.vue`,
  `navRailRound3.spec.ts`) (`15-typos-1.log`, and again after tasks.md:
  `15-typos-2.log`, the same line).
- [x] 4.7 `bash scripts/check-vocabulary.sh` with the change staged: "vocab:
  OK — 3218 files walked, no stray L-word outside the 41 allowlisted
  legitimate uses"; the staged diff itself: 0 (`18-vocab.log`).
- [x] 4.8 `./devtool lint` ONCE, at the end: rc 0 in 1m43s — "lint-directives:
  green: 1275 Go file(s) walked, no void //nolint directive", compile slot 1
  of 2, "0 issues." (`19-lint.log`).
- [x] 4.9 A18: `git diff --cached --stat -- web/src` empty; zero product
  code, zero migration; two tests and one helper file, one Go comment, one
  OpenAPI schema and its two artifacts, one justfile leg, two docs pages, and
  the change folder.

## 5. The clone's commit

- [x] 5.1 One commit by strict pathspec on `fix-micro-2026-12-17` as
  `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`,
  parent `56cd3024`; no other branch touched; the worktree untouched.
- [ ] 5.2 Park for the one GLM review (A13) and the master's landing.

## A conduct note

- Two steps by hand outside the devtool's letter, both light, both capped
  (`-p=4`, `GOMAXPROCS=4`) and both beside a devtool gate that stands on its
  own: the OLD licence leg's command line (3.1, to show the gap on this
  tree's own bytes) and one `-race -count=3 -v` run of item 3's test for its
  PASS lines (3.3); `node scripts/docs-versions-check.mjs` (4.5) and the
  dated snapshot's copy (2.5) are the recipe's own steps, read-only or the
  documented law.
- One `git checkout -- internal/reports/shell.go` restoring item 2's mutant
  also undid the uncommitted item 7 (the lane-worker skill's recorded
  hazard); re-applied at once and verified by grep, md5 and `git diff
  --stat`; every later restore went through a kept copy.
- The first `./devtool openapi` failed on a compile error of this lane's
  (type elision in an `any` element), after the recipe's redirect had
  truncated `api/openapi-v1.json` to 0 bytes; the artifact was restored from
  git (it carried no edit of this lane), the literal fixed, the recipe re-run
  green.
