# Proposal: fix-deps-npm-web-2026-12-16

<change type="fix" scope="web, security, server, docs, tests">Take over Dependabot PR #10 (`web: bump the npm-web group in /web with 20 updates`): nineteen of its twenty bumps land exactly as #10 writes them — `@playwright/test` is held at the base's `^1.64.1` by the master's ruling on the lane's matrix, a browser-exposed selection race taking its own change with the Playwright move riding on it — `@allurereport/web-components` 3.22.1 → 3.34.1 included by the owner's ruling under the EPL-2.0 arm (`elkjs`); the license gate carries a NAME-level exception with the ruling as its reason; the web build generates a third-party notices file (every production dependency, full licence text) with a banner on every built JS/CSS asset, served at `/third-party-notices.txt` and pinned by a Go integration test; the one test the new `@vue/test-utils` types red is typed as the library now expects; the journey fetch guard's law restated by failure kind — a cancellation (`net::ERR_ABORTED`) is not a failed fetch, any URL — with two committed negative-control cells (a refused and a failed request red by name).</change>

## Why

This change's first shape (the master's brief of 2026-12-16) held
`@allurereport/web-components` at 3.22.1 because its new version brings
`elkjs` under the license gate, and queued the licence question. Asked,
the owner ruled (Dec 16):

> "Updare allure componets, add lic Notice .."

The reading (the typos are the owner's, carried as written): "Update
Allure components, add licence notice." Two orders: (1) the component
library IS bumped — the exclusion this change first carried is LIFTED;
(2) a licence notice is ADDED for what the bump brings in. The ruling
admits `elkjs` under the EPL-2.0 arm of its dual licence, used unmodified
from npm; the master's brief of 2026-12-16 bounds how: a NAME-level
exception in the license gate carrying the ruling as its reason, the
licence string never opened for other packages, the notice generated from
the installed tree (never hand-written), reachable from the running app
at a stable URL and pinned by a Go integration test, and one paragraph
in `DEVELOPMENT.md` saying how it is produced.

The owner's standing rulings this change also answers: Dependabot's
grouped PRs are taken over by a lane when they cannot merge as opened
(`fix-micro-2026-12-15`: #4's seven majors at once closed; this is its
successor group, majors now excluded by `dependabot.yml`), and the
license allowlist is the owner's (`docs/how-to/dependencies.md`). PR #10
cannot merge as opened for two reasons its own CI names; both are
settled here, and the license question the CI raised is answered by the
ruling above. Product code is untouched (`web/src` is byte-identical to
`3546e20b`).

## The facts (PR #10, read from the PR and its CI)

- PR #10: branch `dependabot/npm_and_yarn/web/npm-web-85edaa7eeb`, head
  `14aa0b7a4960b7d3460e76d60ddd538d2f0dca92`, opened 2026-12-15
  17:38 UTC, "web: bump the npm-web group in /web with 20 updates",
  against `e08854fb`. `web/package.json` and `web/pnpm-lock.yaml` are
  byte-identical between `e08854fb` and this change's parent
  `3546e20b` (`git diff --stat` empty), so the PR's "before" lines are
  exactly ours and only its two files are taken — never its whole diff
  (the PR branched before `3546e20b`; its diff also carries 40 files of
  `main`'s own movement, which are NOT this change's). This change's
  `web/package.json` diff is byte-identical to PR #10's minus the
  `@playwright/test` line, which stays the base's (fix round 3; the
  held-line section below).
- The 20 updates: `@allurereport/web-components` 3.22.1 → 3.34.1,
  `@codemirror/commands` ^6.11.1 → ^6.11.2, `@codemirror/view`
  ^6.43.15 → ^6.44.3, `@lezer/javascript` ^1.5.6 → ^1.5.8, `@sentry/vue`
  11.10.0 → 11.27.0, `d3-shape` 3.2.0 → 3.2.1, `vue` ^3.5.26 → ^3.5.47,
  `vue-echarts` ^8.0.1 → ^8.4.0, `vue-router` ^4.6.4 → ^4.6.5,
  `@axe-core/playwright` ^4.10.2 → ^4.14.1, `@playwright/test` ^1.64.1
  → ^1.66.0, `@types/node` ^26.6.6 → ^26.6.12, `@vitejs/plugin-vue`
  ^6.0.4 → ^6.1.1, `@vue/test-utils` ^2.5.1 → ^2.6.0, `eslint` ^10.14.0
  → ^10.17.0, `eslint-plugin-vue` ^10.12.0 → ^10.13.0, `globals`
  ^17.14.0 → ^17.15.0, `typescript-eslint` ^8.72.1 → ^8.75.0, `vite`
  ^7.2.7 → ^7.3.8, `vue-tsc` ^3.2.3 → ^3.4.1.
- CI finding 1: `web/tests/defectCompareGroups.spec.ts(203,29): error
  TS2345` — `@vue/test-utils` 2.6.0 adds `& { props?: P | null }` to
  `mount`'s options type (`ComponentMountingOptions<C, P> & { props?: P
  | null }`, `node_modules/@vue/test-utils/dist/src/mount.d.ts`), so
  the spec's ERASED options type (`Parameters<typeof trackedMount>[1]`,
  which resolves to `props?: {} | null`) no longer assigns to a
  component with real props. The web build step failed, and with it
  every CI job that builds the web.
- CI finding 2: `@allurereport/web-components` 3.34.1 depends on
  `mermaid` 12.4.1, which depends on `elkjs` 0.12.2 (`EPL-2.0 OR
  GPL-3.0-or-later`; the package's `LICENSE.md` is the Eclipse Public
  License v 2.0 text; author Ulf Rüegg; source `github.com/kieler/elkjs`);
  3.22.1 depends on `mermaid` 11.17.2 and no `elkjs`. `just
  _sec-licenses`'s pnpm gate redded: "packages outside the allowlist".

## The component bump and the licence (the owner's ruling applied)

`@allurereport/web-components` 3.34.1 lands. The license gate
(`_sec-licenses` in the justfile) keeps its `ALLOWED` licence string
UNTOUCHED and gains a NAME-level exception `PKG_EXCEPTIONS["elkjs"]`
whose reason carries the ruling (the owner's ruling of 2026-12-16), the
arm (EPL-2.0 of `EPL-2.0 OR GPL-3.0-or-later`), the unmodified use from
npm via `@allurereport/web-components`, and the notice the web build
ships at `/third-party-notices.txt`; the block's comment now names its
two classes — licences pnpm cannot classify (khroma) and owner-approved
packages — never a blanket pass on a licence. The negative control ran:
with `elkjs` and `khroma` exempt, no other production package sits
outside the allowlist, so opening the licence string would have been
both unnecessary and against the brief.

For the owner's file: the reachability measurements (mermaid, elkjs, the
CSP) are recorded in their own queued section below, as the master asked.

## The notice (generated, never hand-written)

- Producer: `web/scripts/third-party-notices.ts` (TypeScript, no new
  dependency — the "Need" criterion of the dependency spec: pnpm is the
  data source, the rest is ~200 lines), called by the
  `testorama-third-party-notices` plugin in `web/vite.config.ts` in
  `closeBundle`, after the bundle is written and before
  `scripts/gen-embed.sh` embeds `dist`.
- Data: `pnpm licenses list --prod --json` — the license gate's own
  source — flattened to one entry per installed version: 282 package
  versions. Each entry: name, version, licence identifier, copyright
  line (the licence file's own line when it carries one; otherwise the
  entry SAYS so and gives the package metadata's author), source
  (`homepage`), and the FULL licence text read from the installed
  package (`LICENSE*`/`LICENCE*`/`COPYING*`, a `NOTICE` file after it
  for Apache-2.0 §4(d)). A package that ships no licence file under an
  id whose full text the repository keeps (the six `@allurereport/*`
  packages, Apache-2.0) gets that text from `licenses/apache-2.0.txt`,
  named as such; one that ships none under any other id says exactly
  that. `elkjs 0.12.2`: `Licence: EPL-2.0 OR GPL-3.0-or-later`, its
  `LICENSE.md` (the Eclipse Public License v 2.0) in full, `Author
  (package metadata): Ulf Rügg`, `Source:
  https://github.com/kieler/elkjs#readme`. The preamble states the
  standing policy in one sentence: a dual licence is used under its
  non-GPL arm (elkjs under EPL-2.0, the owner's ruling of 2026-12-16).
- File: `web/dist/third-party-notices.txt` (597 KB), served by the Go
  binary — which embeds `web/dist` through `web/distembed_gen.go` — at
  the stable URL `/third-party-notices.txt` as an exact bundle file:
  text/plain, `no-cache`, `nosniff`, never the SPA history fallback
  (the fallback answers `text/html` and only for client-router paths;
  an existing dist file is served before it). No route code changed:
  `.txt` was already in `uiContentType`'s suffix allowlist.
- Banner: every built `.js` and `.css` under `dist/assets` (202 assets)
  starts with `/*! Testorama third-party licence notices:
  /third-party-notices.txt */` — a comment in both languages, the
  Eclipse Public License's "prominent notice". No source maps are
  emitted (`build.sourcemap: false`), so the prepended line shifts
  nothing; the step is idempotent (a second run skips what already
  carries it).
- The pin: `TestUIThirdPartyNotices` (`internal/server/it_ui_test.go`)
  — GET `/third-party-notices.txt` answers 200 as text/plain, with
  `elkjs`, `EPL-2.0 OR GPL-3.0-or-later`, `Eclipse Public License` and
  `never hand-written` in the text, WITHOUT the SPA shell (`id="app"`
  absent — the fallback did not swallow it), `no-cache` and `nosniff`;
  the counted skip (`server.SkipWithoutBundle`) when the binary was
  compiled without the bundle. Ran through `./devtool test`:
  `--- PASS: TestUIThirdPartyNotices (4.05s)`.
- The generator's own pins: `web/tests/thirdPartyNotices.spec.ts`
  (11 cells): the per-package facts from the tree only; the licence
  file's own copyright line used when present; the elkjs shape (dual
  licence, no copyright line in the file — says so, gives author and
  source, prints the EPL text); the Apache-2.0 fallback named; the
  banner on `.js`/`.css` only, once, never doubled; the build step's
  wiring; and the installed tree really carrying elkjs under EPL-2.0
  with its source.
- The doc: one paragraph in `DEVELOPMENT.md` (Dependency policy, "Web
  third-party notices") saying how it is produced and how to regenerate
  it by hand (`node scripts/third-party-notices.ts` from `web/`, Node
  24).

## The lock: what pnpm writes, what Dependabot floated

The lock is regenerated by pnpm 10.28.2 in the clone (`pnpm install
--prefer-offline` from the base lock; `pnpm install --frozen-lockfile
--prefer-offline` then passes: "Lockfile is up to date"). Nineteen of
the twenty direct packages resolve to EXACTLY PR #10's versions — the
twentieth, `@playwright/test`, is held at the base's 1.64.1 (fix round
3) — (`installed-versions.txt` under the logs dir), and every package
name PR #10 carries is in this lock. Dependabot floats whole subtrees; a
plain `pnpm install` does not (a range a locked version already
satisfies is not re-resolved). PR #10's
lock therefore carries newer versions of about twenty transitive package
families (47 entries, 27 of them the `@rollup/rollup-*` binaries) that
this change's lock keeps at their base versions: `rollup` 4.67.4 (PR
4.71.0), `@babel/parser` 7.29.12 (7.29.19) and its three `@babel/*`
siblings, `acorn` 8.19.0 (8.19.2), `postcss` 8.5.32 (8.5.35),
`postcss-selector-parser` 7.1.7 (7.2.1), `brace-expansion` 5.0.12
(5.1.4), `@eslint-community/regexpp` 4.12.2 (4.12.4), `@types/estree`
1.0.10 (1.0.11), `semver` 7.8.5 (7.8.6), `vue-component-type-helpers`
3.3.14 (3.4.1), `@lezer/common` 1.5.6 (1.5.7), `@lezer/lr` 1.4.12
(1.4.13; the PR carries both), the `vscode-*` trio, and four
`eslint`-family packages (`lock-transitive-floats.txt`).
  One of those floats now carries an advisory: `semver` 7.8.5 —
  GHSA-rfgr-cjwv-66j6 / CVE-2026-137201 (MODERATE, a ReDoS in range
  parsing, published 2026-12-15, fixed in 7.8.6 — the version PR #10
  carried); dev-only in this tree (eslint's family), below the HIGH+
  gate (`osv-scanner` and `pnpm audit` both green), pre-existing at the
  base — the next dependency review takes it first. Those floats
are not "updates" in PR #10's own sense (its title counts the 20 DIRECT
bumps) and are not taken here (A16: an item that outgrows the batch
returns); they belong to the next dependency review. Every fresh
resolution this lock makes is under the 48h `minimumReleaseAge`
(`web/pnpm-workspace.yaml`); the spec-versus-config disagreement on
that number (3 days in the spec, 48h in the config) is already queued
as F2 by `fix-micro-2026-12-15` and is not re-raised here. One peer
warning is upstream packaging, not this change's: `eslint-plugin-vue`
10.13.0 names a peer range `vue-eslint-parser@^10.4.2` but 10.4.2 was
never published (10.4.1 → 10.5.0); PR #10 carries the same 10.4.1 and
eslint runs with zero errors.

## The type fix (in the test, as the library now expects)

`defectCompareGroups.spec.ts` wraps the tracked mount to inject the
active pinia into `global.plugins`. The wrapper used to be typed with
ERASED parameters (`Parameters<typeof trackedMount>[0|1]`) and an `as
Parameters<typeof trackedMount>[1]` cast on the merged options — a
shape that compiled only while `mount` kept a loose overload. The
smallest truthful fix gives the wrapper the library's own signature
outright: `const mount: typeof trackedMount = (comp, opts) => { …
return trackedMount(comp, { ...opts, global: { ...opts?.global, plugins
} }) }` — TypeScript contextually types `comp` and `opts` with the
library's generics, so every call site's options (props, slots, global)
are checked against the component it mounts, as the library now
expects. No cast, no `any`, no `@ts-ignore`; the wrapper's body is
unchanged; nothing else in the file moves.

## The vendored Awesome report (the parity oracle) is NOT updated

The oracle — the vendored real Allure report 3.16.0 under
`internal/importfmt/testdata/allure3-report/` and
`internal/ingest/testdata/allure3-globals/` — is NOT touched by this
change: bumping the component LIBRARY (`@allurereport/web-components`,
the pieces our Vue surfaces consume behind `PreactIsland`) and bumping
the ORACLE the parity tests measure against are two different decisions
with different evidence burdens (a new oracle re-baselines every parity
pin). Its update is its own change, QUEUED for the master's queue. What
this change proves on the widened tip: the parity specs that read the
library's dist or the Awesome report (`attachmentParity`, `treeOrder`,
`testRunReport`, `glyphLaw`, `torIconRegistry`, `runGlobalsParity`,
`donutParity`, `scrollLaw`, `caseShellParity`, `statusBadge`,
`reportTypeFloor` — 11 files, 9 of them reading the vendored dist or
the report) are among the 326 green unit files, and the visual report
and tree surfaces are byte-identical to their baselines (below).

## Spec deltas (the ruling)

`openspec/specs/security/spec.md` is the only main spec that states the
rules this change touches (`ci-release/spec.md` names Dependabot's
cadence but no licence, gate or notice rule). Two requirements' letters
change; both deltas are MODIFIED through the rooted assembler, pure
additions after unique anchors, 0 lost words.

- **`Automated dependency updates`: no letter changes.** The sentence
  read: "`.github/dependabot.yml` SHALL open weekly, grouped update PRs
  for the gomod ecosystem (root), npm (`web/`), github-actions and
  docker. Security updates SHALL NOT wait for the weekly window." It
  still holds word for word: this change edits neither `dependabot.yml`
  nor the cadence; PR #10 IS that weekly group, taken over by hand.
- **`Selection criteria for new dependencies`: the License bullet's
  letter changes.** The sentence read: "**License**: on the allowlist in
  `docs/how-to/dependencies.md` (permissive licenses compatible with
  Apache-2.0: MIT, BSD-2/3, Apache-2.0, ISC, MPL-2.0 for unmodified use;
  OFL for fonts). GPL, AGPL, SSPL and licenses that are missing or
  unclear are rejected." After it: "The owner may admit ONE named
  package under the weak-copyleft arm of a dual licence (EPL-2.0) by a
  dated ruling, used unmodified from npm, recorded as a NAME-level
  exception in the license gate (`PKG_EXCEPTIONS` in `just
  _sec-licenses`, its reason carrying the ruling, the arm, the
  unmodified use and the shipped notice) — never by widening the
  licence string; `elkjs` (under `@allurereport/web-components` through
  `mermaid`) is the first (the owner's ruling of 2026-12-16)." Plus the
  scenario `Owner-admitted package under a dual licence's weak-copyleft
  arm` (285 words in, 453 out, 0 lost).
- **`Mechanical dependency gates`: the letter gains the notice.** The
  sentence read: "The `licenses/` + `NOTICE` attribution SHALL be
  regenerated or checked whenever the dependency set changes." After
  it: the web build SHALL also generate its own third-party notices from
  the installed production tree, never hand-written — the file's
  contents, the banner, the stable URL served as an exact bundle file,
  the integration-test pin. Plus the scenario `The notices reach a
  browser from the running binary` (232 words in, 396 out, 0 lost).
  The gate sentence itself ("`pnpm licenses list` checked against the
  allowlist") is untouched: the NAME-level exception is the gate's own
  mechanism, now with the ruling as a reason.
- **`journey-battery/spec.md`: the guard's law ADDED.** Read in fix round
  2 for a letter to change: the spec's eight requirements state nothing
  about failed fetches (a grep over every main spec for `failed fetch`,
  `fetch guard`, `zero failed`, `requestfailed`, `network failure`,
  `ERR_ABORTED` finds only `web-ui-shell`'s UI failed-fetch STATE and
  `integrations`' live-stream DELIVERY semantics) — the law's one home
  was the fixture's header. Round 2 recorded "no delta owed"; the
  master's round-3 ruling expects the law in the spec ("it is the law
  under both harnesses"), so it is written as an ADDED requirement,
  `The fetch guard judges a failure by its kind` (263 words, two
  scenarios: a navigation-cancelled request does not fail a cell; a
  refused connection does) through the rooted assembler, which checks
  it absent from the main spec (`specs/journey-battery/spec.md`).

## The journey fixture under the new harness (the fix round)

The Playwright 1.64.1 → 1.66.0 bump (Chromium 1248 → 160) changes what
the journeys' fetch guard sees. Measured on the same tip build under
both harnesses (`events-abort-probe2-1.64.txt`, `-1.66.txt`): the live
store's own abort of the events stream (`live.ts` `_haltTransport`)
arrives as `net::ERR_ABORTED` under both; a document unload with the
stream open arrives as `net::ERR_ABORTED` under 1.66 and as NOTHING under
1.64. The designed client-close is the same teardown either way, and the
fixture's `isDesignedAbort` (a GET of the events URL whose text says
ABORTED — nothing else) already exempts it. The first round's reading of
an "empty errorText" was wrong: `listsMobile` prints no text because its
OWN inline collector never printed one and never applied the exemption —
the actual cause of its red. Five cells carried that inline collector
(`listsMobile`, `mobileDefectsComments` twice, `nav`, `audit-cells`):
the cells that open their own mobile context had copied the guard's
three listeners instead of sharing them. The fold (the master's ruling:
test mechanics made necessary by the change's own dependency bump belong
to the change):

- `helpers.ts`: `isDesignedAbort` is exported unchanged in logic, its
  comment now says what the new harness reports and why both close
  paths are the designed close; `collectFetchFailures(page)` is the
  ONE collector (the three listeners and the two exemptions) for the
  shared fixture and for cells with their own context; the fixture
  exposes `fetchFailures` (the live list) beside `clean`.
- The five cells replace their inline trio with `collectFetchFailures
  (page)` — one line each; the errorText now lands in their messages
  (a side effect, named: these cells gain the fixture's designed-probe
  exemption for the login 503, as the fixture's header documents it).
- The negative control, a committed cell that stages the failure itself
  (`fetchGuard.e2e.ts`): the events URL is refused at the route level
  (`net::ERR_CONNECTION_REFUSED`, a text the exemption does not match)
  and the guard's live list must name it — a blanket exemption on the
  URL would leave the list empty and red the cell.

Proof of the first fold (round 1): the whole journey battery from a clean
scratch server (`45-`): 505 cells — 496 passed, 5 failed, 4 skipped; the
fold's own targets green. The five reds named the next finding — which
the next section records as the master's ruling.

## The guard's law by failure kind (fix round 2 — the master's ruling)

THE MASTER'S RULING (Dec 16, fix round 2), on the lane's returned item:
option (B). The lane's probe had settled it — under Chromium 1248 the
guard never saw navigation cancels, so its effective law was already "a
cancelled request is not a failed fetch"; (B) restates that law by
failure KIND instead of by URL, and supersedes the earlier
"narrow-by-URL" ruling. Applied:

- `helpers.ts` `isDesignedAbort(errorText)`: `errorText ===
  'net::ERR_ABORTED'` — the full string, any method, any URL, nothing
  else. The events-URL special case is gone (it was the one cancellation
  the old harness reported). The comment states the law in true
  sentences: `net::ERR_ABORTED` is, by Chromium's construction, a
  client-side cancellation (a navigation's cancel of what was still in
  flight, an `AbortController`, a teardown); it is not a server or
  network failure — those arrive as a status through `response` (a 5xx)
  or under their own text (`net::ERR_CONNECTION_REFUSED`,
  `net::ERR_FAILED`, …) and count; and the harness fact with the probe's
  numbers — Chromium 1248 (Playwright 1.64): 0 aborted on the probe's
  goto; Chromium 160 (Playwright 1.66): 5 (`nav-abort-probe-*.txt`). The
  header's "Failed = …" sentence carries the same law.
- The three cells that still held a hand-copy of the URL rule
  (`attachmentBack`, `ds-runs-narrow`,
  `settings-filter-group-membership`) now call the shared function on
  their `requestfailed` line — their own bespoke status exemptions (a
  designed `PUT …/prefs` 403, the login 503) untouched.
- THE TWO CONTROLS, committed (`fetchGuard.e2e.ts`): the events URL
  refused at the route level must red by name
  (`net::ERR_CONNECTION_REFUSED`); a second cell stages
  `route.abort('failed')` on an API URL the list page makes
  (`/api/v1/me/nav-badges`) and must red by name (`net::ERR_FAILED`).
  Both green in the sense "the guard reds": each asserts the guard's
  live list names its staged failure with its text.

THE HARNESS FACT (the ruling's evidence, re-measured): on one build, a
`goto` fired right after the first page commits — Playwright 1.64.1 /
Chromium 1248 reports 0 cancelled requests on `requestfailed`;
1.66.0 / Chromium 160 reports 5 `net::ERR_ABORTED` for ordinary requests
(`/env.js`, the index and vendor JS, the CSS).

### The batteries on the tip (clean before and after, port 8961, pid recorded)

- RUN 1 (`51-`): **506 cells — 502 passed, 0 failed, 4 skipped** (25.3
  min); both controls green.
- RUN 2 (`52-`): **506 cells — 501 passed, 1 failed, 4 skipped** (25.5
  min); both controls green. The one red is NOT the guard:
  `attach-picker-popover-390` (light) timed out on the cell's own 15 s
  wait for `[data-testid="detail-tab-defects"]` after its deep link — the
  residual below. Zero guard reds across both runs: the ruling's fix
  holds.
- The base pair: 500 passed, 4 skipped, 0 failed (`12-`); the cell count
  is 506 for the two controls (504 + 2).

### The five-times runs, each file alone (the recipe's own Playwright command with a file filter and `--repeat-each 5`; the devtool has no focused journey)

- `ds-runs-live` ×5: **15 passed, 0 failed** (`54-focus-ds-runs-live-x5.log`).
- `attach-picker-popover-390` ×5: 9 passed, 1 failed — the dark variant,
  first repetition, the same 15 s wait for the Defects tab
  (`54-focus-attach-picker-popover-390-x5.log`).

### Fix round 3 — the master's ruling on the residual, and the held line

THE MASTER'S RULING (Dec 16, fix round 3), on the lane's matrix above:
the variable is the browser, and a change is not landable with an
intermittent journey cell. So this change HOLDS `@playwright/test` at the
base version — `^1.64.1`, exactly as `main` has it — and lands everything
else. The guard law stays: it is true under both harnesses (under the old
one it covers the events stream's designed close, the one cancel that
harness reports — probe A in `events-abort-probe2-1.64.txt`: the store's
own abort arrives as `net::ERR_ABORTED` under 1.64.1 too). The product
race becomes ITS OWN change, with the Playwright move riding on it
(the queued entry below).

- **The held line as it reads:** `"@playwright/test": "^1.64.1"` — byte
  for byte the base's line (`git show 3546e20b:web/package.json`).
- **Nineteen of #10's twenty updates land now:** `@allurereport/web-components`
  3.22.1 → 3.34.1, `@codemirror/commands` ^6.11.1 → ^6.11.2,
  `@codemirror/view` ^6.43.15 → ^6.44.3, `@lezer/javascript` ^1.5.6 →
  ^1.5.8, `@sentry/vue` 11.10.0 → 11.27.0, `d3-shape` 3.2.0 → 3.2.1,
  `vue` ^3.5.26 → ^3.5.47, `vue-echarts` ^8.0.1 → ^8.4.0, `vue-router`
  ^4.6.4 → ^4.6.5, `@axe-core/playwright` ^4.10.2 → ^4.14.1, `@types/node`
  ^26.6.6 → ^26.6.12, `@vitejs/plugin-vue` ^6.0.4 → ^6.1.1,
  `@vue/test-utils` ^2.5.1 → ^2.6.0, `eslint` ^10.14.0 → ^10.17.0,
  `eslint-plugin-vue` ^10.12.0 → ^10.13.0, `globals` ^17.14.0 → ^17.15.0,
  `typescript-eslint` ^8.72.1 → ^8.75.0, `vite` ^7.2.7 → ^7.3.8,
  `vue-tsc` ^3.2.3 → ^3.4.1. **One is held:** `@playwright/test` ^1.64.1
  → ^1.66.0 — for the matrix's reason (the lane's lines, quoted): "base
  build + old harness **10/10**; tip build + old harness **10/10**; base
  build + new harness **8/10**; tip build + new harness **9/10**" on
  `attach-picker-popover-390`, five times each — "the web build is not
  the variable … the browser is."
- **The lock:** a plain non-frozen install would have KEPT 1.66.0 (`^1.64.1`
  is satisfied by 1.66.0), so the lock is regenerated from the BASE lock
  with the current `package.json` — the round-1 procedure — which keeps
  the unchanged specifier at the base's resolution and resolves the other
  nineteen as before. The family sits as `main` has it:
  `@playwright/test@1.64.1`, `playwright@1.64.1`, `playwright-core@1.64.1`,
  `@axe-core/playwright@4.14.1(playwright-core@1.64.1)`; the frozen
  install passes (`72-`, `73-`, `final3-pnpm-lock.yaml`). Two
  consequences of regenerating from the base lock, neither changing the
  bundle: `vue-eslint-parser`'s `eslint-scope` edge keeps the base's
  `9.1.2` beside eslint 10.17's `9.1.3` (pnpm's preferred versions; with
  it `esrecurse` and `@types/esrecurse`, exactly as the base lock carries
  them — dev-side), and `d3@7.9.0` (which Dependabot floated to 7.9.2)
  keeps its exact pin `d3-path@3.1.0` beside the `3.1.1` `d3-shape@3.2.1`
  now resolves — a production-tree duplicate (`d3` itself reaches no
  built asset) that adds one ISC entry to the notice (282 package versions).

### Fix round 3's proof on the final tip (the old harness, Chromium 1248)

- `dev web test`: exit 0 — vue-tsc clean, vitest 326 files / 5404 passed
  / 1 skipped, eslint 0 errors (`80-`).
- `dev web build`: exit 0 — "third-party-notices: wrote
  third-party-notices.txt (282 package versions, 597346 bytes); bannered
  202 asset(s)"; 218 files embedded (`81-`).
- The Go pin: `--- PASS: TestUIThirdPartyNotices (5.51s)` (`82-`).
- `just _sec-licenses`: exit 0 — "web dependency licenses within the
  allowlist" (`83-`).
- THE WHOLE BATTERY, TWICE, clean before and after, port 8961, pids
  recorded: RUN 1 — **506 cells, 502 passed, 0 failed, 4 skipped**
  (26.9 min, `90-`); RUN 2 — **506 cells, 502 passed, 0 failed, 4
  skipped** (27.2 min, `91-`). The base's parity line is 500 / 0 / 4 plus
  this change's two control cells, both green in both runs; every
  formerly flaky cell green in both (`attach-picker-popover-390` 2/2,
  `ds-runs-live` 3/3, `report-attachments-sheet` 14/14,
  `report-tags-row`, `listsMobile`).
- Five times each alone, the old harness: `ds-runs-live` **15 passed, 0
  failed** (`93-focus-oldharness-ds-runs-live-x5.log`);
  `attach-picker-popover-390` **10 passed, 0 failed**
  (`93-focus-oldharness-attach-picker-popover-390-x5.log`).

## QUEUED CHANGE, as the ledger will carry it: `fix-report-deeplink-selection-race`

1. **What:** under Chromium 160 a same-document fragment deep link issued
   right after a page's first load (`goto('…/report')`, then
   `goto('…/report#<rid>')`) intermittently leaves the result unselected
   — no detail, no tabs — inside 15 s; the lane's A/B probe met it on a
   fresh seed (`ab-diag2`: `selected: false` after 6 s).
2. **Diagnosis — SUPERSEDED** by `fix-report-deeplink-selection-race`'s
   own spec (its `proposal.md`, "The race as the code reads it"; branch
   `spec-fix-report-deeplink-selection-race`): the report's hash
   selection is never reached. The flat report URL mounts the redirect
   resolver (`ProjectSpaceRedirect.vue`), whose one-shot `router.replace`
   (once per mount, `hash: ''`) is cancelled (`NAVIGATION_CANCELLED`) when
   the second `goto` lands as a same-document fragment navigation inside
   its pending window; `TestRunReportView` never mounts and nothing ever
   selects. The browser moves only the odds (the base build shows it
   under Chromium 160; neither build under Chromium 1248); the cure is
   the resolver's, not the report view's.
3. **The matrix** (`61-matrix-*.log`, `attach-picker-popover-390` ×5
   each): base build + old harness 10/10; tip build + old harness 10/10;
   base build + new harness 8/10; tip build + new harness 9/10.
4. **The reproducer:** `ab-diag2.mjs` (the lane's logs dir) — open a
   seeded result's report by `#<rid>`, wait 6 s, read
   `[data-testid="composed-result-detail"]`; the cells that expose it:
   `attach-picker-popover-390` (both themes), `report-attachments-sheet`
   pin 4 (`#tab=attachments&pick=`, a deep link of the same family).
5. **Users on a current Chromium may meet the race today:** it predates
   this change — the base build reds under Chromium 160 with this change
   nowhere in the tree.
6. **Options seen — (a) SUPERSEDED:** this lane read (a) as a fix in the
   report view; that change's spec rules the report's selection machinery
   sound and untouched and places the cure in the resolver alone
   (`ProjectSpaceRedirect.vue`: a navigation that supersedes a pending
   redirect and lands on the flat URL again is followed by its own
   redirect, carrying its hash); (b) the cells that only USE a deep link
   to reach a surface select by a tree click instead — not taken there;
   the deep-link cells stay deep.
7. **The Playwright 1.66 move rides on (a):** `@playwright/test` ^1.64.1
   → ^1.66.0 (Chromium 1248 → 160) re-lands with the fix, with the
   battery run twice under the new harness as the proof; the guard law
   (this change) needs nothing further for it.
8. **Records:** `61-matrix-*.log`, `ab-mermaid/diag-att-tip.png` and
   `diag-tip2.png`, `52-battery-run2.log` (the light variant's timeout),
   `54-focus-attach-picker-popover-390-x5.log`, this change's proposal.

## For the owner's file — QUEUED, not this change's: mermaid and elkjs reachability, base against tip

The record stands as measured (`ab-mermaid/` under the logs dir):

- **(a) The built dist:** neither side carries mermaid code, the string
  `MermaidPreview`, `elkjs`, or any of the library's lazy chunk files
  (the library lazy-loads its own prebuilt chunks by relative URL —
  `./MermaidPreview-*.js` is named only in the library's `Attachment`
  kind map — which Vite does not bundle). The one `mermaid` token in each
  dist is the library's CSS class `.styles_mermaid-attachment-preview__…`
  (base 217 files, tip 218; the +1 is the notice). 7.9 MB of elkjs stay
  in `node_modules`: the exposure the ruling admits is tree-level (what
  the build installs and the notice names), not artifact-level.
- **(b) At runtime,** on both builds and (as a cross-check) the tip under
  the old harness: a ```mermaid fence in a result's description is NOT
  rendered as a description on either side — the served document carries
  no `description` field (`DescriptionSection` is dark by its own
  comment), independent of the library. A `text/markdown` attachment
  carrying the fence, opened the way `attachments.e2e.ts` opens one,
  renders through the library's `MarkdownPreview` in an `about:srcdoc`
  iframe on both sides as a highlighted CODE BLOCK — `pre 2, code 2`
  (`language-mermaid`, `language-js`), `svg 0`, no `.mermaid` node — with
  no request for `MermaidPreview-*.js` or any mermaid/elkjs resource, no
  HTTP failure and no console line (`frame-base.json`, `frame-tip.json`,
  `frame-tip-oldharness.json`; screenshots `attachment-base.png`,
  `attachment-tip.png`, `attachment-tip-oldharness.png`). **Diagrams are
  not rendered on either side; the tip renders what the base rendered.**
  Not a regression.
- **The CSP** (`routes_ui.go` `uiCSPWith`, `docker/nginx-proxy.conf`,
  `docker/nginx-default.conf`): `script-src 'self'` everywhere, so a
  same-origin lazy chunk load would be allowed; no `worker-src` /
  `child-src` anywhere, so a `blob:` worker would be blocked under all
  three (a same-origin-URL worker: allowed by the server and nginx-proxy
  through the `default-src 'self'` fallback, blocked by nginx-default's
  `default-src 'none'`). The tip's bundle requests nothing the base's did
  not, so nothing it needs is blocked; had the mermaid path been bundled,
  a `blob:` layout worker would have been.

## Conduct note

- In fix round 1 a cd-less heredoc wrote a scratch probe
  (`nav-abort-probe.mjs`, untracked) into the SHARED worktree's root —
  the one place a lane never writes. Noticed through the lens's advisory
  on it, removed the moment it was seen; the worktree's status was clean
  before and after, nothing else of mine was there; the probe was
  re-filed under the lane's logs dir. Recorded here because the master
  asked that the conduct record stay honest, not because it changed
  anything in the tree.
- In the first round `pnpm exec playwright install chromium` (the
  browser step of the install) garbage-collected the shared browser
  builds that had no live `.links` entry (`chromium-1248` and its headless
  shell — what every lane at `main` ran; `chromium-1255` and
  `ffmpeg-1011`, which nothing on the box mapped to). Restored 1248 from
  the base clone with the GC skipped and wrote a protective `.links`
  entry naming the shared worktree's `playwright-core@1.64.1` so no
  lane's future install deletes it again; 1255 was not restored. Reported
  to the master in that round's handoff.

## Queued (returned to the master, not absorbed — the zone law, A16)

1. The vendored Awesome report 3.16.0's update (above): its own change.
2. The residual, ruled in round 3: `fix-report-deeplink-selection-race`
   (the queued entry above), with the Playwright 1.66 move riding on its
   product fix.
3. `perf.vis.ts`'s 60fps probe reds on this box at base and on this
   change alike (one rAF delta of 33.3 ms under 4x throttle; A/B
   identical): pre-existing, not this change's.
4. Mermaid and elkjs reachability (the section above): the owner's file.

## The gates (evidence under `/home/tobias/.tmp-ci/deps-web-1216-logs/`)

- `dev web test`: exit 0 — vue-tsc clean, vitest 326 files / 5404
  passed / 1 skipped (the 325 pre-existing files plus the generator's
  spec), eslint 0 errors (108 warnings, every one a `vue/*`
  template-style rule on product components this change does not
  touch) — on the final tip, `80-dev-web-test.log` (earlier: `25-`,
  `43-`, `46-`, `50-`).
- `dev web build`: exit 0 — "web-build: UI embedded"; the plugin's line
  on the final tip: "third-party-notices: wrote
  third-party-notices.txt (282 package versions, 597346 bytes);
  bannered 202 asset(s)"; 218 files embedded (`81-`; earlier `22-`:
  281 versions, 596447 bytes).
- `./devtool test TestUIThirdPartyNotices ./internal/server`: on the
  final tip `--- PASS: TestUIThirdPartyNotices (5.51s)` (`82-`; earlier
  `23b-`).
- `just _sec-licenses`: exit 0 — "security: web dependency licenses
  within the allowlist", `elkjs 0.12.2` read under `EPL-2.0 OR
  GPL-3.0-or-later`; the negative control above (`83-`; earlier `24-`).
- The visual cell suites (`dev visual`, private port 8961), twice —
  BEFORE the component bump (3.22.1 + the 19) and AFTER it (3.34.1 +
  the 19): 38 of 39 green both times; every screenshot cell passed
  (`keyViews` 18/18 = the report and tree views, `styleguide` 4/4 = 52
  baselines, `dashboardsHoverAfterSwitch`, `dashboardsTooltip`,
  `coarseFloor` 2/2, `a11y` 12/12), and in update mode all 70 committed
  baselines were rewritten BYTE-IDENTICAL both times (`git status` on
  `web/tests/visual/__screenshots__`: 0 changed; sha256 drift 0 against
  the committed set). The base build reproduces them byte-identically
  too. Twelve versions of the component library moved no pixel on any
  pinned surface: no baseline is updated, no UI review is owed under
  A18. The one red is `perf.vis.ts`'s 60fps probe — pre-existing (the
  queued list, item 3).
- The journey gate (`dev web journey`, port 8961, clean before and
  after, pid recorded), fix round 3 on the FINAL tip (the old harness,
  Chromium 1248): RUN 1 — **506 cells, 502 passed, 0 failed, 4 skipped**
  (`90-`); RUN 2 — **506 cells, 502 passed, 0 failed, 4 skipped** (`91-`);
  the base's parity line (500 / 0 / 4) plus the two controls, green in
  both; every formerly flaky cell green in both. Five times each alone,
  the old harness: `ds-runs-live` 15 / 0; `attach-picker-popover-390`
  10 / 0 (`93-focus-oldharness-*`). History: fix round 2 under the NEW
  harness — 506 / 502 / 0 (`51-`) and 506 / 501 / 1 (`52-`, the race);
  the matrix (`61-matrix-*`): both builds 10 / 10 under the old harness,
  the base build 8 / 10 and the tip 9 / 10 under the new one. The first
  runs: 504 / 496 / 4 (`11-`), 504 / 498 / 2 (`32-`), 505 / 496 / 5
  (`45-`); the base pair at `3546e20b` on the old lock: 500 passed, 4
  skipped, 0 failed (`12-`).
- `dev lint` once at the end; `./devtool typos`; `openspec validate
  --strict`; the rooted assembler `--check --root` exit 0, 0 lost words
  (`gate-deltas-check.log`): recorded in `tasks.md`.
