# Proposal: fix-deps-npm-web-2026-12-16

<change type="fix" scope="web, security, server, docs, tests">Take over Dependabot PR #10 (`web: bump the npm-web group in /web with 20 updates`) whole: all 20 bumps land exactly as #10 writes them, `@allurereport/web-components` 3.22.1 → 3.34.1 included by the owner's ruling under the EPL-2.0 arm (`elkjs`); the license gate carries a NAME-level exception with the ruling as its reason; the web build generates a third-party notices file (every production dependency, full licence text) with a banner on every built JS/CSS asset, served at `/third-party-notices.txt` and pinned by a Go integration test; the one test the new `@vue/test-utils` types red is typed as the library now expects; the journey fixture's designed-close exemption reaches the cells that open their own context, with a negative-control cell (the Playwright 1.66 bump reports the stream's close where 1.64 did not).</change>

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
  `web/package.json` diff is byte-identical to PR #10's (all 20 lines).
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

For the record, measured base against tip (`ab-mermaid/` under the
logs dir; the base at `3546e20b` = web-components 3.22.1 / mermaid
11.17.2, the tip = 3.34.1 / 12.4.1):

- (a) The built dist: neither side carries mermaid code, the string
  `MermaidPreview`, `elkjs`, or any of the library's lazy chunk files
  (the library lazy-loads its own prebuilt chunks by relative URL —
  `./MermaidPreview-*.js` is named only in the library's `Attachment`
  kind map — which Vite does not bundle). The one `mermaid` token in
  each dist is the library's CSS class `.styles_mermaid-attachment-preview__…`
  (base 217 files, tip 218; the +1 is the notice). 7.9 MB of elkjs stay
  in `node_modules`.
- (b) At runtime, on both builds and (as a cross-check) the tip under
  the old harness: a result whose description carries a ```mermaid
  fence is NOT rendered as a description at all on either side — the
  server's document carries no `description` field (`DescriptionSection`
  is dark by its own comment until the doc carries one), independent of
  the library. A `text/markdown` attachment carrying the same fence,
  opened the way `attachments.e2e.ts` opens one, renders through the
  library's `MarkdownPreview` in an `about:srcdoc` iframe on both sides
  as a highlighted CODE BLOCK — `pre 2, code 2` (`language-mermaid`,
  `language-js`), `svg 0`, no `.mermaid` node — with no request for
  `MermaidPreview-*.js` or any mermaid/elkjs resource, no HTTP failure
  and no console line (`frame-base.json`, `frame-tip.json`,
  `frame-tip-oldharness.json`; screenshots `attachment-base.png`,
  `attachment-tip.png`, `attachment-tip-oldharness.png`). **The tip
  renders what the base rendered: never a diagram.** Not a regression;
  recorded for the owner's file.
- The CSP (`routes_ui.go` `uiCSPWith`, `docker/nginx-proxy.conf`,
  `docker/nginx-default.conf`): `script-src 'self'` everywhere, so a
  same-origin lazy chunk load is allowed; no `worker-src`/`child-src`
  anywhere, so a `blob:` worker is blocked under all three, a
  same-origin-URL worker is allowed by the server and nginx-proxy
  (`default-src 'self'` fallback) and blocked by nginx-default
  (`default-src 'none'`). The tip's bundle requests nothing the base's
  did not, so nothing it needs is blocked; had the mermaid path been
  bundled, a `blob:` layout worker would have been.

## The notice (generated, never hand-written)

- Producer: `web/scripts/third-party-notices.ts` (TypeScript, no new
  dependency — the "Need" criterion of the dependency spec: pnpm is the
  data source, the rest is ~200 lines), called by the
  `testorama-third-party-notices` plugin in `web/vite.config.ts` in
  `closeBundle`, after the bundle is written and before
  `scripts/gen-embed.sh` embeds `dist`.
- Data: `pnpm licenses list --prod --json` — the license gate's own
  source — flattened to one entry per installed version: 281 package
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
- File: `web/dist/third-party-notices.txt` (596 KB), served by the Go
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
--prefer-offline` then passes: "Lockfile is up to date"). All 20 direct
packages resolve to EXACTLY PR #10's versions (`installed-versions.txt`
under the logs dir), and every package name PR #10 carries is in this
lock. Dependabot floats whole subtrees; a plain `pnpm install` does not
(a range a locked version already satisfies is not re-resolved). PR #10's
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
`eslint`-family packages (`lock-transitive-floats.txt`). Those floats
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

Proof on the tip: the whole journey battery from a clean scratch server
(`45-`): 505 cells — 496 passed, 5 failed, 4 skipped. The fold's own
targets are green (`listsMobile`, `mobileDefectsComments` 2/2, `nav`
13/13, `audit-cells` 6/6); the negative-control cell's logic is proven
by a scratch replica under both harnesses (`fetchGuard-cell-replica-*.txt`:
the list renders, the refused stream is recorded by name with
`net::ERR_CONNECTION_REFUSED`). The battery is NOT yet at the base's
500 / 0 / 4, and the five reds name the reason — the finding below,
which is the master's to rule on.

## RETURNED TO THE MASTER: the new harness reports every request a navigation cancels

The ruling's premise — the events stream's designed close, exempt on the
events URL — is true but not the whole of it. Measured on the same tip
build under both harnesses, a navigation fired while the first page's
requests are still in flight (`nav-abort-probe-*.txt`): Playwright 1.64.1
/ Chromium 1248 reports NOTHING on `requestfailed`; 1.66.0 / Chromium 160
reports FIVE `net::ERR_ABORTED` for ordinary requests — `/env.js`, the
index and vendor JS, the CSS. The battery's remaining reds are all this
class, timing-dependent on which requests a cell's next `goto` catches:
`attach-picker-popover-390` dark (`/report` and the Allure font, aborted
by the cell's second `goto` of the same page), `ds-runs-live` (nine API
GETs aborted by its next navigation), `report-tags-row` (eleven to
  twenty-two, likewise), `report-attachments-sheet` pin 4 in two of four
runs. None is a dying API call — the guard's own purpose — and none can
be exempted by an events-URL rule. The options, for the master's ruling:

- (A) NARROW, causal: the guard exempts an abort only when a main-frame
  navigation just committed (`page.on('framenavigated')`; a short window
  after it) — the navigation's own cancel, any URL; in-app aborts outside
  a navigation stay counted (the events-URL rule stays for the store's
  own abort). More mechanics; a timing window.
- (B) THE LAW TRANSLATED: `net::ERR_ABORTED` is, by Chromium's
  construction, a CANCELLATION (a navigation, an `AbortController`, an
  element gone) — never a server or network failure, which carries its
  own status (the `response` listener) or its own text
  (`ERR_CONNECTION_REFUSED`, `ERR_NAME_NOT_RESOLVED`, `ERR_FAILED`…).
  The guard exempts `ERR_ABORTED` for every URL and nothing else; the
  negative-control cell (and a second staged `net::ERR_FAILED`) prove
  real failures still red. This is what the guard effectively enforced
  under 1248, which reported none of these cancels: not a widening of
  the law, its faithful reading under the new harness.
- (D) Hold `@playwright/test` at 1.64.1 (drop that one of the 20 bumps):
  the battery stays as it was; the Playwright update waits for a change
  that carries (A) or (B).

Not applied here: the master ruled the exemption narrow, and widening a
guard is the master's call, not the lane's.

## Queued (returned to the master, not absorbed — the zone law, A16)

1. The vendored Awesome report 3.16.0's update (above): its own change.
2. `perf.vis.ts`'s 60fps probe reds on this box at base and on this
   change alike (one rAF delta of 33.3 ms under 4x throttle; A/B
   identical): pre-existing, not this change's.
3. `report-tags-row`'s earlier reds carry the same ledger flake the Dec 15
   micro recorded (an 8-second visibility timeout); on the fix round's
   battery its red is the navigation-cancel class above.

## The gates (evidence under `/home/tobias/.tmp-ci/deps-web-1216-logs/`)

- `dev web test`: exit 0 — vue-tsc clean, vitest 326 files / 5404
  passed / 1 skipped (the 325 pre-existing files plus the generator's
  spec), eslint 0 errors (108 warnings, every one a `vue/*`
  template-style rule on product components this change does not
  touch) — `25-dev-web-test.log`.
- `dev web build`: exit 0 — "web-build: UI embedded"; the plugin's line
  "third-party-notices: wrote third-party-notices.txt (281 package
  versions, 596447 bytes); bannered 202 asset(s)"; 218 files embedded
  (`22-`).
- `./devtool test TestUIThirdPartyNotices ./internal/server`: `---
  PASS: TestUIThirdPartyNotices (4.05s)` (`23b-`).
- `just _sec-licenses`: exit 0 — "security: web dependency licenses
  within the allowlist", `elkjs 0.12.2` read under `EPL-2.0 OR
  GPL-3.0-or-later`; the negative control above (`24-`).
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
- The journey gate (`dev web journey`, port 8961): the fix round's
  battery on the folded tip — 505 cells, 496 passed, 5 failed, 4
  skipped (`45-`), clean before and after; the earlier runs 504 / 498 /
  2 (`32-`) and 504 / 496 / 4 (`11-`); the base pair at `3546e20b` on the
  old lock: 500 passed, 4 skipped, 0 failed (`12-`). The five reds are
  the returned finding above.
- `dev lint` once at the end; `./devtool typos`; `openspec validate
  --strict`; the rooted assembler `--check --root` exit 0, 0 lost words
  (`gate-deltas-check.log`): recorded in `tasks.md`.
