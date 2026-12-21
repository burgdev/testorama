# Tasks: fix-deps-parse5-2026-12-21

THE LAWS: private self-contained clone at `~/.tmp-ci/deps-parse5` on
branch `fix-deps-parse5-2026-12-21` from `3c16d653bee247d4cd923b3a081b97406b6851e6`
(`main`; the change contains only its own files on top of it); the
worktree READ-ONLY; logs under `~/.tmp-ci/deps-parse5-logs/`;
`TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules` (a real directory: the
clone carried none, and `pnpm install` ran in the clone itself, never
through a symlink); raw pnpm for the lockfile step and the install only,
every test through the devtool under `scripts/compile-slot.sh`; no
server, no port; never a commit. PATH: `/usr/bin:/bin:/usr/local/bin`
and `/usr/lib/go-1.27/bin` first in every shell (go 1.27.5, git,
python3, just and osv-scanner 2.7.0 resolve there); for the web
commands only, nvm's node 24.13.0 bin directory precedes them, because
jsdom 27.4.0's `engines` floor (`^20.19.0 || ^22.12.0 || >=24.0.0`)
excludes the system node 18 — that directory shadows nothing but the
node toolchain (`node`, `npm`, `npx`, `corepack`, `pnpm`, `yarn`,
`openspec`). One design decision, recorded here (no design.md: no
product code — `web/src` is byte-identical to the parent). The master's
brief is carried verbatim in the proposal with its reading.

## 1. The reading

- [x] 1.1 The advisory: GHSA-wp8c-jm64-5g84 / CVE-2026-133245, "parse5:
  denial of service through incorrect low-surrogate pairing",
  published 2026-11-19, HIGH, CVSS 3.1 7.5 / CVSS 4.0 8.7; `npm parse5`, introduced
  7.0.0, fixed 8.1.1; an uncaught `RangeError` in
  `Preprocessor#_processSurrogate` on two consecutive low surrogates
  (osv.dev's record, read on 2026-12-21) — in the proposal.
- [x] 1.2 The importers, by my own read of `web/pnpm-lock.yaml` at
  `3c16d653`: `parse5@8.1.0` has ONE importer, `jsdom@27.4.0`
  (`parse5: ^8.0.0`) — a direct devDependency (`^27.0.0`) resolved for
  vitest's DOM; the `jsdom: '*'` line in `vitest@4.1.12`'s own peer
  block is an optional peer slot; no production importer; no
  `overrides` line.
- [x] 1.3 The exposure: a development-only DOM parser under the
  unit-test harness — not an attack surface in this tree (the tests'
  own markup is what it parses; the product's built assets carry
  neither package); the gate blocks regardless, by design (the lockfile,
  every importer, failing closed) — in the proposal.
- [x] 1.4 The licence notice: `web/scripts/third-party-notices.ts`
  renders `pnpm licenses list --prod --json` (PRODUCTION dependencies);
  on the bumped install the list carries 282 package versions and
  names neither `parse5` nor `jsdom`
  (`07-licenses-prod-summary.txt`); `just _sec-licenses` exit 0
  (`08-just-sec-licenses.log`). `dev build` does NOT rebuild the
  notices (the Go build alone; the notice is `dev web build`'s) — said
  in the proposal.

## 2. The bump (the lockfile only)

- [x] 2.1 The range admits the fix: `jsdom@27.4.0` declares
  `dependencies.parse5 = "^8.0.0"` (the installed
  `web/node_modules/jsdom/package.json`; the registry agrees).
  `web/package.json` untouched (`git diff --quiet -- web/package.json`);
  no override written (none needed; an override would have been the
  master's ruling).
- [x] 2.2 `parse5@8.1.1` published 2026-11-07 — past the 48h
  `minimumReleaseAge` of `web/pnpm-workspace.yaml`; its one dependency
  `entities: ^9.0.0` resolves to the lock's `entities@9.0.0`, as before.
- [x] 2.3 `CI=true pnpm update parse5 --depth Infinity --prefer-offline`
  in `web/` of the clone (pnpm 10.28.2, node 24.13.0): exit 0
  (`01-pnpm-update-parse5.log`); the installed versions read back
  (`installed-versions.txt`): jsdom 27.4.0, parse5 8.1.1
  (`node_modules/.pnpm/parse5@8.1.1`).
- [x] 2.4 The diff is the one entry: `git diff --stat` —
  `web/pnpm-lock.yaml | 8 ++++----` (4 insertions, 4 deletions, three
  hunks): the `packages:` key and its integrity
  (`sha512-EcR/6WDcU7b2N3vQSxKALCk9lXGtUMQxXio008OEMBE0kavu/7JLfBEeFPzi43nMqVDSbEn3QCK+BMCc9zO//w==`,
  the registry's `dist.integrity` for 8.1.1), the `snapshots:` key, and
  `jsdom@27.4.0`'s `parse5: 8.1.1`. Lock sha256 `c7a090081c466a…` →
  `f2e554a14fc192b…`.
- [x] 2.5 `pnpm install --frozen-lockfile --prefer-offline`: exit 0 —
  "Lockfile is up to date, resolution step is skipped"
  (`02-pnpm-install-frozen.log`); a non-frozen install leaves the lock
  byte-identical (`02b-pnpm-install-nonfrozen.log`, the same sha256).

## 3. The proofs

- [x] 3.1 The gate's own tool (on the box: `osv-scanner` 2.7.0, the
  justfile's pin), the `_sec-deps` command: the BASE lock (under its
  own name in the logs dir) — 0 Critical, 1 High (`parse5 8.1.0`, fixed
  8.1.1), 1 Medium (`03-osv-before.log`); the bumped lock — 0 Critical,
  0 High, 1 Medium (`03-osv-after.log`). The recipe, `just _sec-deps`,
  on the bumped lock: exit 0 — "security: no npm HIGH+ advisories"
  (`04-just-sec-deps.log`).
- [x] 3.2 The remaining row: `semver@7.8.5`, GHSA-rfgr-cjwv-66j6,
  MODERATE (6.2), through `eslint-plugin-vue` — development-only,
  below the gate, pre-existing at the base; returned (A16).
- [x] 3.3 The second opinion, the `_sec-web` gate's own command: `pnpm
  audit --audit-level=high` in `web/` — exit 0, "1 vulnerabilities
  found / Severity: 1 moderate" (`05-pnpm-audit-high.log`).
- [x] 3.4 THE WHOLE WEB UNIT SUITE, once: `bash scripts/compile-slot.sh
  ./devtool web test` (slot 1 of 2, holder pid 2816649): exit 0 —
  token-lint OK, vocabulary OK (3331 files), quarantine OK, vue-tsc
  clean, vitest 333 files / 5560 passed / 2 skipped / 0 failed (272.43
  s), eslint 0 errors (134 pre-existing `vue/*` warnings on untouched
  files) (`06-dev-web-test.log`).

## 4. The spec

- [x] 4.1 The delta ruling: `openspec/specs/security/spec.md` read
  ("Single local security entry point", "Mechanical dependency gates");
  `openspec/specs/ci-release/spec.md` names Dependabot's cadence only.
  This change is the bump the gate's law prescribes; no letter moves;
  no `specs/` delta owed by the lane (the master's is 4.2).
- [x] 4.2 The validator: `openspec validate fix-deps-parse5-2026-12-21 --strict`
  exits 0 at the tip (the master's commit: one delta on `security`, the
  standing requirement "Mechanical dependency gates" carried whole with one
  scenario appended: a HIGH or CRITICAL advisory on a development-only
  chain blocks the gate until the lockfile names the fixed version: the
  lane had found the validator's "at least one delta" check red on a
  delta-less change and returned it honestly).
## 5. The gates

- [x] 5.1 The vocabulary gate (`bash scripts/check-vocabulary.sh`:
  "vocab: OK" — inside `06-`, and once more after the spec was written,
  `gate-vocabulary.log`).
- [x] 5.2 `./devtool typos` at the dictionary's recorded count
  (`gate-typos.log`).
- [x] 5.3 A18: `git diff --stat -- web/src` empty — no pixel moves; the
  code review alone.
- [x] 5.4 `dev lint` ONCE, at the very end, under the slot (slot 1 of
  2, holder pid 2873330): exit 0 — "lint-directives: green: 1336 Go
  file(s) walked", "0 issues." (74 s; no Go file changed)
  (`gate-lint.log`).
- [x] 5.5 The files-touched list in the handoff: the lockfile and this
  change folder, nothing else; the lane parks, never commits.
