# Proposal: fix-deps-parse5-2026-12-21

<change type="fix" scope="web, security, docs">Bump ONE lockfile entry — `parse5` 8.1.0 → 8.1.1, the fix of GHSA-wp8c-jm64-5g84 (HIGH, CVSS 8.7), published 2026-11-19 and blocking the security gate on every pull request and on `main` since; the lockfile only (`jsdom`'s range `^8.0.0` admits the fix, so `package.json` is untouched and no override is written); a spec as a list in the form of `fix-deps-npm-web-2026-12-16`, its archived predecessor.</change>

## Why

The master's brief of 2026-12-21, verbatim: "a new HIGH advisory
blocks the security gate on every pull request and on `main`:
`parse5@8.1.0`, GHSA-wp8c-jm64-5g84, CVSS 8.7, fixed in 8.1.1" — "CI's
security workflow (`_sec-deps`: osv-scanner over
`web/pnpm-lock.yaml`, blocking at HIGH+) … `main`'s last run passed (the
advisory was published since); PR #74's run red. `parse5@8.1.0` enters
through ONE importer: `jsdom@27.4.0` (the web unit tests' DOM: a
development dependency chain; read the lockfile to confirm no production
importer)."

The owner's standing rulings this change answers, none of them new: the
security spec's "Single local security entry point" lists osv-scanner
over `web/pnpm-lock.yaml` and `pnpm audit --audit-level=high` among the
scanners, each runnable through its own `_sec-*` recipe; the recipe
itself states the cure — "reachable vulnerabilities BLOCK the gate -
bump the dependency or triage with a baseline (DEVELOPMENT.md)". A
baseline is a suppression with a review date; here the fix exists, so
the law's first cure is the right one: bump the dependency. And the
archived dependency change's own hand-off — its MODERATE `semver` row
"pre-existing at the base — the next dependency review takes it first"
— is why this change is one entry wide (A16: an item that outgrows the
brief returns to the master; the `semver` advisory is another item, with
another importer, and is returned below, not absorbed).

## The advisory (the reading)

GHSA-wp8c-jm64-5g84 / CVE-2026-133245 — "parse5: denial of service
through incorrect low-surrogate pairing" (osv.dev's record, read on
2026-12-21): published 2026-11-19T18:31:57Z, modified 2026-12-21;
CVSS 3.1 `AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:H` — 7.5, HIGH (CVSS 4.0 `AV:N/AC:L/AT:N/PR:N/UI:N/VC:N/VI:N/VA:H/SC:N/SI:N/SA:N` — 8.7, the score osv-scanner prints). Affected:
`npm parse5`, introduced 7.0.0, fixed 8.1.1. The fix: inikulin/parse5
PR #1921, commit `9b57bf87`, release v8.1.1. What it fixes, in the
record's words: "an uncaught exception vulnerability in
`Preprocessor#_processSurrogate` that allows remote attackers to crash
applications by supplying two consecutive low surrogates … which decodes
to out-of-range code point 0x110000 and throws a RangeError from
`parse`, `parseFragment`, or streaming parsers, crashing Node.js
processes."

**Is a development-only DOM parser in the test environment exposed in
this tree?** No — not as an attack surface; yes — to the gate. Read on
the lockfile at `3c16d653` (`web/pnpm-lock.yaml`):

- `parse5@8.1.0` has exactly ONE importer: `jsdom@27.4.0`
  (`parse5: ^8.0.0`). `jsdom` is a direct devDependency of the web
  workspace (`specifier: ^27.0.0`, `version: 27.4.0`), resolved for
  vitest's DOM (`vitest@4.1.12(...)(jsdom@27.4.0)`); the `jsdom: '*'`
  line in `vitest@4.1.12`'s own peer block is an optional peer slot,
  not an import. No `dependencies` entry reaches it; the tree's
  `overrides:` carry no parse5 line.
- What parses: the unit tests' own rendered markup — the components'
  output and fixture HTML, authored in the repository. The vulnerable
  path needs two consecutive low surrogates in the input; no test
  authors them, and nothing from the network reaches jsdom. The crash
  would be a `RangeError` in the Node process running vitest — the
  harness, never the product.
- The product's own surface carries neither package: the web build's
  third-party notices are rendered from `pnpm licenses list --prod
  --json`, the production closure, which names neither `parse5` nor
  `jsdom` (282 package versions on the bumped install, the archived
  change's count); the Go binary embeds `web/dist` and parses no HTML.
- The gate blocks regardless, by design: `_sec-deps` scans the LOCKFILE
  (every importer, development or production) and fails closed on any
  npm HIGH or CRITICAL row. So the exposure in this tree is the gate's
  — every pull request's security job and `main`'s nightly are red
  until the lock carries 8.1.1 — and the bump is the whole cure.

## The bump (the lockfile only)

- **The range admits the fix.** `jsdom@27.4.0` declares
  `dependencies.parse5 = "^8.0.0"` (the installed
  `web/node_modules/jsdom/package.json`; the registry agrees). The fix
  is therefore the lockfile's alone: `web/package.json` is untouched
  (`git diff --quiet -- web/package.json`), and no `overrides` line is
  written (an override would have been the master's ruling; it is not
  needed).
- **The release age.** `parse5@8.1.1` was published 2026-11-07T21:41:41Z
  — weeks past the 48h `minimumReleaseAge` of
  `web/pnpm-workspace.yaml` — so the fresh resolution needs no
  exclusion (the config's list stays empty and commented).
- **The dependency is unchanged.** `parse5@8.1.1` depends on
  `entities: ^9.0.0`, resolved to the lock's `entities@9.0.0` exactly as
  8.1.0 did.
- **The command**, in `web/` of the private clone (pnpm 10.28.2, the
  `packageManager` pin; node 24.13.0): `CI=true pnpm update parse5
  --depth Infinity --prefer-offline` — exit 0 (`01-pnpm-update-parse5.log`).
  The installed versions read back: jsdom 27.4.0, parse5 8.1.1
  (`node_modules/.pnpm/parse5@8.1.1`; `installed-versions.txt`).
- **The diff is the one version string and its integrity hash, nothing
  else.** `git diff --stat`: `web/pnpm-lock.yaml | 8 ++++----` — 4
  insertions, 4 deletions, three hunks: (1) under `packages:`, the key
  `parse5@8.1.0` → `parse5@8.1.1` and its integrity
  `sha512-sq3qBFpee5jeocbFbO48VHlGr8sT7mbXS0vxlKN6sottBtJzrOG3998sr0llSZcQAGgfpdmEYAIZE0P9z0dE8w==`
  → `sha512-EcR/6WDcU7b2N3vQSxKALCk9lXGtUMQxXio008OEMBE0kavu/7JLfBEeFPzi43nMqVDSbEn3QCK+BMCc9zO//w==`
  (the registry's `dist.integrity` for 8.1.1); (2) under
  `snapshots:`, `jsdom@27.4.0`'s line `parse5: 8.1.0` → `parse5:
  8.1.1`; (3) the snapshot key `parse5@8.1.0` → `parse5@8.1.1`, its
  `dependencies: entities: 9.0.0` unchanged. No other package, no
  specifier, no other hash moves. The lock's sha256: `c7a090081c466a…`
  at `3c16d653` → `f2e554a14fc192b…` on the tip.
- **The lock is pnpm's own resolution, not a hand edit.** `pnpm install
  --frozen-lockfile --prefer-offline` on the bumped lock: exit 0 —
  "Lockfile is up to date, resolution step is skipped"
  (`02-pnpm-install-frozen.log`); a NON-frozen install after it leaves
  the file byte-identical (the same sha256; `02b-`).

## The proofs

- **The gate's own tool** (on the box: `osv-scanner` 2.7.0, the
  justfile's `sec_osv_scanner_version`), the `_sec-deps` command
  (`osv-scanner scan source --config osv-scanner.toml -L …
  --format table`): on the BASE lock, written to the logs dir under its
  own name — "Total 2 packages affected by 2 known vulnerabilities
  (0 Critical, 1 High, 1 Medium, …)", the HIGH row `parse5 8.1.0`,
  fixed 8.1.1 (`03-osv-before.log`); on the bumped lock — "(0 Critical,
  0 High, 1 Medium, …)" (`03-osv-after.log`). The gate recipe itself,
  `just _sec-deps`, on the bumped lock: exit 0 — "security: no npm
  HIGH+ advisories" (`04-just-sec-deps.log`).
- **The one remaining row** is `semver@7.8.5`, GHSA-rfgr-cjwv-66j6
  (MODERATE, 6.2, fixed in 7.8.6), through `eslint-plugin-vue` —
  development-only, below the HIGH+ gate, pre-existing at the base and
  already recorded by the archived dependency change as the next
  review's first item. Returned to the master below (A16), not
  absorbed.
- **The second opinion**, the `_sec-web` gate's own command: `pnpm
  audit --audit-level=high` in `web/` — exit 0, "1 vulnerabilities
  found / Severity: 1 moderate" (`05-pnpm-audit-high.log`).
- **THE WHOLE WEB UNIT SUITE, once**, through the devtool under the
  compile slot (`bash scripts/compile-slot.sh ./devtool web test`; slot
  1 of 2, holder pid 2816649; `TMPDIR=$HOME/.tmp-ci`): exit 0 —
  token-lint OK, the vocabulary gate OK (3331 files walked), the
  quarantine gate OK, vue-tsc clean, vitest **333 files passed / 5560
  passed | 2 skipped / 0 failed** (272.43 s), eslint 0 errors (134
  warnings, every one a `vue/*` template-style rule on files this
  change does not touch) (`06-dev-web-test.log`). jsdom is the tests'
  DOM: the bumped parser ran under every one of the 5,562 cells.

## The licence notice: unchanged

`web/scripts/third-party-notices.ts` renders PRODUCTION dependencies
only — `pnpm licenses list --prod --json`, the `dependencies` closure.
`parse5` enters through `jsdom`, a devDependency, so it is in no
notice: the list on the bumped install (282 package versions) names
neither `parse5` nor `jsdom` (`07-licenses-prod-summary.txt`). The
licence gate on the bumped install, `just _sec-licenses`: exit 0
(`08-just-sec-licenses.log`).

Does `dev build` rebuild the notices? No: `just build` is the Go build
alone (`_build-dev`: `go build -o bin/testorama ./cmd/testorama`). The
notice is written by the vite plugin's `closeBundle` in `dev web build`
(`_web-build-steps`: `pnpm run build`), before `scripts/gen-embed.sh`
embeds the dist. With the notice's input unchanged, no web build is
owed for it, and none was run for it.

## Spec deltas: one, on `security`

THE MASTER's RULING at the commit: the validator requires at least one delta,
and the law implies a fact it does not spell out: a HIGH or CRITICAL advisory
blocks the dependency gate even when only a development chain imports the
package (today's case: the web unit tests' DOM parser). The delta carries the
standing requirement "Mechanical dependency gates" whole (85 of its 85 lines
in order) and appends ONE scenario stating that fact. No other capability's
text changes: the lockfile's version and integrity alone move.

## Queued (returned to the master, not absorbed — A16, the zone law)

1. `semver@7.8.5` (GHSA-rfgr-cjwv-66j6 / CVE-2026-137201, MODERATE,
   fixed in 7.8.6) through `eslint-plugin-vue`: below the HIGH+ gate;
   the archived change's queued item; the next dependency review takes
   it first.
2. An observation, not this change's: under osv-scanner 2.7.0 the
   `_sec-deps` recipe's REPORT-ONLY leg prints "could not determine
   extractor suitable to this file: …/go.sum" (the leg's `|| true`
   keeps the gate green, and govulncheck is the Go authority by the
   spec). `go.sum` and the recipe are outside this change's zone; the
   security gate's owner may want the leg looked at.

## The gates

Evidence under `/home/tobias/.tmp-ci/deps-parse5-logs/`. The vocabulary
gate (inside `06-`, and once more after the spec was written);
`./devtool typos` (`gate-typos.log`); `openspec validate
fix-deps-parse5-2026-12-21 --strict` — exit 0 at the tip ("is valid":
one delta on `security`, the master's at the commit); before it, exit 1
on the one "at least one delta" check, returned honestly
(`gate-validate.log`); A18 —
`git diff --stat -- web/src` is empty, no pixel moves, the code review
alone; the files-touched list in the handoff: the lockfile and this
change folder, nothing else. Recorded in `tasks.md`.
