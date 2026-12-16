# Proposal: update-vendored-allure-report

## Why

THE OWNER'S RULING (Dec 16). Asked whether the vendored Allure Report should
move with the components update ([Update the web dependencies, ship a licence notice and harden the journey guard (#14)](https://github.com/burgdev/testorama/pull/14),
merged 2026-12-16 as `0c798ce0`), the owner answered question 4 of the
exchange. The owner's word, carried verbatim: "4. yes" — the vendored parity
oracle moves with the app's `@allurereport/web-components`. That update was
the owner's own; its ask, as the owner typed it: "Updare allure componets, add lic Notice .."
This spec answers the two questions the ruling leaves open: TO WHICH release
the vendored report moves, and HOW, with the parity law kept.

Today the two have diverged. `web/package.json` depends on
`@allurereport/web-components` 3.34.1 — the library OUR composed report is
built from — while the vendored viewer under `internal/reports/vendor/awesome/`
is `@allurereport/web-awesome` 3.16.0 (vendored 2026-10-31; `VENDORED.md`),
the parity oracle every tree, tab, icon and hierarchy pin is measured
against. The oracle is thirteen releases behind the library: since then
Allure compacted single-child tree groups, made Quality Gates the first tab,
added a Resolutions tab and a Mermaid attachment viewer, changed its success
rate, and rebuilt its packaging. A parity oracle that old no longer tells us
what "looks structurally like awesome" means for the components we ship.

## The target, with its mapping evidence

**TARGET: Allure Report 3.34.1** — the `v3.34.1` tag of
`allure-framework/allure3` (published 2026-12-09, the latest 3.x, not a
prerelease), vendored from `@allurereport/plugin-awesome@3.34.1`. The chain,
each link read from the registry or the repository (the probes and their
outputs are under `/home/tobias/.tmp-ci/oracle-spec-logs/`, named below):

1. `web/package.json` pins `@allurereport/web-components` **3.34.1**; on npm
   that package's `latest` is 3.34.1 (`npm-web-components.json`,
   2026-12-09T14:48:50Z).
2. `@allurereport/web-awesome` on npm STOPS at 3.16.0: `latest` is 3.16.0 and
   no 3.17.0 was ever published (`npm-web-awesome.json`). The package did not
   die — it stopped being PUBLISHED: `@allurereport/plugin-awesome` carried it
   as a dependency at 3.16.0 and not at 3.16.1 (`packaging-move-evidence.txt`;
   the 3.16.1 note "Avoid installing bundled web dependencies with the Allure
   CLI", allure3#922).
3. `@allurereport/plugin-awesome@3.34.1` (npm `latest`, 2026-12-09T14:48:15Z)
   builds its viewer with
   `pack-report-static.mjs ../web-awesome/dist/multi ./dist/static/report.tar --allow-chunks`
   and ships that tar (`npm-plugin-awesome.json`,
   `plugin-awesome-3.34.1/package/package.json`). Its tarball's integrity was
   verified against the registry (`sha512-PjLKyZkLdQDzkZikATcnFRfdUoUCeTXlilMHSqwWnNkvGBleiGPyz1z7EcFlbdNu2uxmgxpzf/xpz89urFZEMw==`,
   sha1 `623ebda41ff3ff200c151c7fef0ae042738ef4b6`); `dist/static/report.tar`
   holds 116 files — 109 `.js`, `manifest.json`, `feature-assets.json`, and
   FIVE `*.LICENSE.txt` (`report-tar-3.34.1/`).
4. At the tag itself: `packages/web-awesome/package.json` is
   `@allurereport/web-awesome` **3.34.1**, `private: true`, depending on
   `@allurereport/web-components: workspace:*` — 3.34.1 at that tag — and its
   entry imports `@allurereport/web-components`' `index.css` and `/core`
   (`monorepo-v3.34.1-*.json`, `monorepo-mapping-evidence.txt`). So the viewer
   in the tar is built FROM web-components 3.34.1, the version the app pins.
5. The CLI `allure@3.34.1` (npm `latest`) depends on
   `@allurereport/plugin-awesome` 3.34.1 (`npm-allure-cli-map.txt`): one
   release, one version, across the monorepo ("Fix version duplication across
   packages", allure3#1200).

Hence the RULE, rather than a number: the vendored report is the Allure
Report release that ships the web-components version the web app depends on.
At 3.34.1 the two version strings are equal, and a pin reads both.

## What changed in the viewer, 3.16.0 → 3.34.1 (`release-notes-3.16.1-to-3.34.1.txt`)

On the surfaces our parity tests pin — all Allure's, all moving with the
oracle:

- BUILD AND PACKAGING: lazy-loaded attachment viewers and chart families
  (3.22.0#1155); asset dependency manifests (3.33.0#1159 — the new
  `feature-assets.json`); per-report asset selection for directory reports
  (3.34.0#1219 — the CLI prunes; we serve arbitrary runs and vendor the whole
  build). The 3.34.1 build has NO stylesheet files and NO font files: its CSS
  is injected at run time by the style-loader and its fonts are base64 data
  URIs inside `app-*.js`; its chunk names changed shape (`<id>-<hash>.js`),
  and its `manifest.json` has no `main.css` key.
- TREE AND HIERARCHY: paging per level and collapse-all (3.19.0#974);
  parameters rendered in the tree (3.20.1#1063); single-child groups
  compacted into one row named `a > b` (3.34.0#1366 — a RENDER-side transform,
  `compactTreeGroups` in `web-awesome/src/utils/tree.ts`; the `tree.json`
  data shape is unchanged: `pr1366-generators.patch`).
- TABS AND NAV: a Resolutions tab and its `resolution-categories.json`
  widget (3.16.1#886); Quality Gates made the first tab (3.34.0#1412); the
  overview link's icon and the tabs' focus polished (3.21.0#1143); retry
  status changes indicated separately (3.21.0#978).
- HEADER: the selected environment's interval (3.18.0#854); CI, branch and
  commit (3.22.0#1174, 3.33.0#1240, 3.34.0#1323); counters hidden once every
  result of a status is resolved (3.34.0#1319); passed status on a passed
  quality gate (3.34.0#1320); a Persian locale and RTL layout (3.34.0#1355).
- CHARTS: a new success-rate calculation (3.18.0#937) and rounding
  (3.19.0#1023); retries in the timeline and duration charts (3.21.0#1081);
  unified flaky detection (3.22.0#1083); tooltip fixes (3.33.0#1250,
  3.34.0#1341, #1343, #1370); cumulative and per-run trends (3.34.0#1359).
- GLOBALS, ATTACHMENTS, HISTORY, SEARCH: an attachment copy button
  (3.18.0#984); WebP (3.18.0#910); HTML attachments scripted in a sandbox
  (3.20.1#1046); Mermaid attachments (3.21.0#1111); history keyed by retry
  hash (3.19.0#903) and sorted oldest first (3.20.0#1034); a severity filter
  (3.18.0#920) and search aligned with the indexed fields (3.21.0#1082).
- STATE: per-report state isolated for reports sharing one origin
  (3.34.0#1318 — our per-testrun mounts); rendering without local storage
  (3.34.0#1404).

## What moves

- THE VENDORED TREE: `internal/reports/vendor/awesome/` becomes the 116
  files of `@allurereport/plugin-awesome@3.34.1`'s `dist/static/report.tar`,
  verbatim and unpruned (today: 33 build files, 2.34 MiB; then: 116 files,
  7.82 MiB). `VendoredVersion`, `VENDORED.md`,
  the recorded fetch contract and the shell's `allureVersion` move together.
- THE SHELL'S DEPENDENCIES ON THE BUILD: `ShellAssets` requires `main.js` and
  treats `main.css` as optional; the shell's CSP admits the viewer's embedded
  fonts (`font-src 'self' data:`); the shell's fixed fragments are the
  release's own (loader, base-URL script, options keys).
- THE BRAND BINDING'S SELECTORS: the viewer's `brand.css` wins by
  specificity, not by order (design §5) — its values do not change.
- THE FETCH CONTRACT AND THE DATA CONTRACT: re-recorded and regenerated
  against `allure@3.34.1`; the new `resolution-categories` widget answered
  with no groups.
- THE ORACLE-SIDE PINS: the minified-anatomy regexes of
  `runGlobalsParity.spec.ts` and `donutParity.spec.ts` re-pinned to the
  3.34.1 bundle with their FACTS unchanged; the sync-law pin reads the viewer
  mirror's new selectors.
- THE ORACLE'S SCREENSHOTS: every `awesome*` capture is Allure's and is
  re-captured, never compared as ours (design §9).
- THE LICENCE INVENTORY: the mermaid feature embeds elkjs
  (`EPL-2.0 OR GPL-3.0-or-later`), mermaid, cytoscape, dagre and KaTeX with
  no notice file of their own in the release; `VENDORED.md` names them
  (design §6).

## What does NOT change

- OUR PIXELS: `web/src` is untouched — the A18 proof is its empty diff; the
  committed visual baselines (`keyViews`, `styleguide`) stay byte-identical.
  The composed report is built from web-components 3.34.1 since PR #14.
- THE IMPORT READER'S FIXTURES: `internal/importfmt/testdata/allure3-report`,
  `allure3-rich` and `ingest`'s "3.16.0 `{byId:{}}` map" pin the Allure 3
  report FORMAT as a 3.16.0 CLI wrote it for the IMPORT lane; they are not
  the viewer and do not move here.
- THE COMPOSED TREE'S ONE ROW PER LEVEL: the oracle now compacts single-child
  chains; ours does not — recorded as a difference (design §10), never
  silently, and adopted only by a change of its own (pixels move).
- THE DASHBOARDS' TWO RULINGS: their SHALLs stand; only the version they
  name becomes explicitly the version MEASURED, bound to the rule above.
- THE MOUNT: `handleReportViewerRoot` still 301s the bare path onto the
  trailing-slash mount; `handleReportViewer` still serves the `awesome` style
  segment through `serveReportStyleData` → `serveViewerTree`; the SPA wraps
  the same-origin mount in `ReportViewer.vue`. No route, status code or
  auth order changes.

## THE ONE RULING THIS SPEC ASKS THE OWNER TO CONFIRM

The owner admitted `elkjs` BY NAME under the EPL-2.0 arm on 2026-12-16 for
the web app (the security spec's name-level exception). The vendored 3.34.1
viewer embeds the same package, unmodified, in its Mermaid feature — 66 of
the 116 files, 4.95 MiB of the 7.82 MiB tar — and that tree is scanned by
NEITHER licence gate (`go-licenses` walks Go modules; the pnpm gate walks
`web/`). DEFAULT TAKEN HERE: the whole build is vendored and the inventory
rides the same ruling (design §6). If the owner scopes that ruling to the
web app alone, the alternative is to PRUNE the `attachment-mermaid` feature
from the vendored tree: no elkjs, 5.2 MiB less in the binary, and a Mermaid
attachment opened in the Awesome viewer 404s its chunks (our composed report
renders it; the oracle then cannot). The master carries the answer to the
implementer before task 1.1.

## Queued (returned to the master, not absorbed — A16)

- PROJECTING VERDICTS INTO RESOLUTIONS: Testorama's verdicts and resolution
  policies are not yet written into Allure's resolution groups; the widget
  answers with no groups (design §4). A product change of its own.
- THE COMPOSED TREE'S COMPACTION (allure3#1366): adopting the oracle's
  single-child compaction moves our pixels — its own change, with its spec
  and UI review.
- THE DASHBOARDS' TWO RULINGS RE-MEASURED: this change re-measures the 3.34.1
  oracle's trend forms and History block (design §9); a changed anatomy
  returns as a finding, never as a fold here.
- THE IMPORT LANE'S 3.34.1 FIXTURES: a report the 3.34.1 CLI writes, as
  `importfmt` testdata, is the import reader's to add.
- `SECURITY.md`'s scope line (the vendored viewer bundles out of scope for
  advisories) is a policy statement; it is not this change's to move.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/oracle-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate update-vendored-allure-report --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's `HANDOFF-spec.txt`.
