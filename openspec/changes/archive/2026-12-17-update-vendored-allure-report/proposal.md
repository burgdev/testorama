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
  fonts (`font-src 'self' data:`); the guard that keeps the report from opening a popup is
  `fix-awesome-trace-popup`'s, landed before this one and kept byte for byte (design §8); the
  shell's fixed fragments are the release's
  own (loader, base-URL script, options keys), with a reduced-motion guard
  of ours on the loader.
- THE BRAND BINDING'S SELECTORS: the viewer's `brand.css` wins by
  specificity, not by order (design §7) — its values do not change.
- THE FETCH CONTRACT AND THE DATA CONTRACT: re-recorded and regenerated
  against `allure@3.34.1`; the new `resolution-categories` and `metrics`
  widgets answered in the release's shape with no entries.
- THE ORACLE-SIDE PINS: the minified-anatomy regexes of
  `runGlobalsParity.spec.ts` and `donutParity.spec.ts` re-pinned to the
  3.34.1 bundle with their FACTS unchanged; the sync-law pin reads the viewer
  mirror's new selectors; an enumeration cell lists the mirror's unraised
  rules.
- THE ORACLE'S SCREENSHOTS: every `awesome*` capture is Allure's and is
  re-captured, never compared as ours ("Whose pixels", below).
- THE LICENCE INVENTORY AND ITS NOTICE: the mermaid feature embeds elkjs
  0.9.3 (`EPL-2.0 OR GPL-3.0-or-later`), mermaid, cytoscape, dagre and
  KaTeX with no notice file of their own in the release; a checked-in
  inventory generates `VENDORED.md`'s licence table and a notice the binary
  serves on every viewer mount; `licenses/epl-2.0.txt`, `NOTICE` item 1 and
  the licence gate's third leg land with it (design §6).

## What does NOT change

- OUR PIXELS: `web/src` is untouched — the A18 proof is its empty diff; the
  committed visual baselines (`keyViews`, `styleguide`) stay byte-identical.
  The composed report is built from web-components 3.34.1 since PR #14.
- THE IMPORT READER'S FIXTURES: `internal/importfmt/testdata/allure3-report`,
  `allure3-rich` and `ingest`'s "3.16.0 `{byId:{}}` map" pin the Allure 3
  report FORMAT as a 3.16.0 CLI wrote it for the IMPORT lane; they are not
  the viewer and do not move here.
- THE COMPOSED TREE'S ONE ROW PER LEVEL: the oracle now compacts single-child
  chains; ours does not — recorded as a difference ("The re-baseline rule",
  below), never silently, and adopted only by a change of its own (pixels
  move).
- THE DONUT'S SUCCESS RATE: ours keeps passed/total, floored — a RULING
  (design §10), never a silent move.
- THE DASHBOARDS' TWO RULINGS: their SHALLs stand; only the version they
  name becomes explicitly the version MEASURED, bound to the rule above.
- THE MOUNT: `handleReportViewerRoot` still 301s the bare path onto the
  trailing-slash mount; `handleReportViewer` still serves the `awesome` style
  segment through `serveReportStyleData` → `serveViewerTree`; the SPA wraps
  the same-origin mount in `ReportViewer.vue`. No route, status code or
  auth order changes.

## THE RULINGS THIS SPEC ASKS THE OWNER TO CONFIRM

The owner admitted `elkjs` BY NAME under the EPL-2.0 arm on 2026-12-16 for
the web app (the security spec's name-level exception). The vendored 3.34.1
viewer embeds the same package under ANOTHER RELEASE — elkjs 0.9.3, Allure's
build of the npm package inside `plugin-awesome`'s tar (allure3 `v3.34.1`'s
lockfile: `elkjs ^0.9.3`, mermaid 12.2.0), where the web app ships elkjs
0.12.2 (mermaid 12.4.1; `web/pnpm-lock.yaml`) — in its Mermaid feature (66
of the 116 files, 4.95 MiB of the 7.82 MiB tar), and that tree is scanned by
NEITHER licence gate (`go-licenses` walks Go modules; the pnpm gate walks
`web/`). DEFAULT TAKEN HERE: the whole build is vendored and the inventory
rides the same ruling (design §6). If the owner scopes that ruling to the
web app alone, the alternative is to PRUNE the `attachment-mermaid` feature
from the vendored tree: no elkjs, 4.95 MiB less in the binary, and a Mermaid
attachment opened in the Awesome viewer 404s its chunks (our composed report
renders it; the oracle then cannot). The master carries the answer to the
implementer before task 1.1.

THE TRACE OPENER is `fix-awesome-trace-popup`'s to confirm and to land first (design §8); this
spec references it and orders none of it. Two rulings ride the elkjs one, each with its
measurements and its text in the design marked the owner's to confirm: THE HTML ATTACHMENT
PREVIEW (design §9) — recorded as a deliberate difference, since it is already so today; THE
DONUT'S SUCCESS RATE (design §10) — a ruling, not an ask: ours stays, and the queue entry
"revisit the success-rate rule" holds the adoption.

## The trace opener — `fix-awesome-trace-popup`'s

The cure, its pin and its docs line are that change's (design §8): it lands
before this one, and this spec orders none of it. Its measurements — this
review's on the real 3.34.1 and 3.16.0 builds, and this lane's — are carried
to that change's record by this lane's handoff note for it
(`fixpass2/NOTE-for-fix-awesome-trace-popup.md` under the logs dir), not
restated here.

## The HTML attachment preview, measured

The same run, the same attachment (`page.html`, 428 B: a heading, a
paragraph, an inline script that would append "script ran: 2", an image),
the same steps (the result, its Attachments tab, the row clicked); the pair
`fixpass/probes/H1-baseline-page.png` (3.16.0) and
`fixpass/probes/MB-3341-page.png` (3.34.1), beside the review's own
`p10-pays_by_paypal-2.png`.

| | 3.16.0 today (H1, `probes.out`) | 3.34.1 (M-B, `probes5.out`) |
|---|---|---|
| the frame | `sandbox="allow-same-origin"`, `src` a `blob:` URL | `sandbox="allow-scripts"`, `srcdoc` |
| under our policy | the frame is REFUSED ("Framing 'blob:…' violates the following Content Security Policy directive: default-src 'self'… frame-src was not explicitly set, so default-src is used"): an EMPTY 150 px band | the document RENDERS ("Checkout page", "captured DOM", the image) in an 813×150 px frame |
| the attachment's script | nothing runs — nothing renders | inert: no "script ran" line; "Executing inline script violates … script-src 'self' 'nonce-…'" logged |
| the height | — | the document 166 px tall in a 150 px frame: it scrolls |
| the bytes | `200 text/plain; charset=utf-8` (the XSS guard's downgrade) | fetched by the viewer, wrapped into the srcdoc |

WHAT THIS SETTLES: the clipping is NOT new — today's preview shows nothing
at all; the target's shows the content unsized (the release's inline resize
helper refused). 3.34.1 is the better of the two, and neither runs the
attachment's script.

## The re-baseline rule (the parity specs, the dashboards, the tree)

THE SOURCE-READING SPECS (vitest, read the vendored tree at test time):

- `runGlobalsParity.spec.ts` reads every `.js` and pins minified anatomy.
  Probed against the 3.34.1 bundle: five of nine regexes LOST — the tab
  enum is an object literal now (`GlobalErrors:"globalErrors"`, plus a
  `ResolutionCategories` tab), the error tab's badge and the attachment row
  (`{link:{…},used:!0}, type:"attachment"`) are written differently. The
  FACTS stand (the two tabs exist, errors badge FAILED, both group by
  environment, honest empty states, rows through the attachment item): the
  regexes re-pin, the facts do not move.
- `donutParity.spec.ts` names the bundle by its hashed file (must read
  `manifest.json`'s `main.js` instead) and pins literals: the ring geometry
  survives verbatim (RE-PINNED); the ascending sort lost one parenthesis
  (`.padAngle(.03).sortValues((e,t)=>e-t)`, RE-PINNED); the success-rate
  floor and the ring-data construction are GONE. THE RULE: a pin whose FACT
  the 3.34.1 bundle still carries re-pins to the new anatomy, no ruling
  needed; a pin whose FACT the oracle moved becomes a RULING in the design
  (§10) and a queue entry — never only a test header. THE RULING: the
  3.34.1 oracle's success rate is passed over passed + failed + broken, no
  floor ("Calculated from passed, failed, and broken tests. Skipped and
  unknown tests are excluded."); ours keeps the 3.16.0 facts (passed over
  total, floored to two decimals — `formatPassShare`) as a RECORDED
  DIFFERENCE; adopting the oracle's formula is a change of its own (queued).
  The ring's data construction is read once more at 3.34.1 and recorded the
  same way.
- `reportBackNavigation.spec.ts` cites the oracle's navigation law in its
  header; the lane re-verifies the 3.34.1 navigation (push on open,
  replace in-detail) and re-records the citation.
- `auditFixCluster2.spec.ts`'s SYNC LAW pin re-baselines its selector match
  to the viewer mirror's (design §7); its value comparisons stay.
- THE ENUMERATION CELL (design §7): a vitest cell lists the mirror's
  unraised rules and reds on an unlisted selector at the package's
  specificity (M13).

THE DASHBOARDS' TWO RULINGS (`web-ui-dashboards`): the lane re-measures
the 3.34.1 oracle for a 100% stacked trend and for the History block's
horizontal stacked bars. Unchanged: the handoff records it. Changed: the
finding returns to the master (a change of the dashboards' own) — the
deltas here already bind the version named to the rule.

THE TREE: the oracle renders single-child chains as one row (`a > b`,
allure3#1366, a render-side transform — `compactTreeGroups` in
`web-awesome/src/utils/tree.ts`; the `tree.json` shape is unchanged); the
composed tree keeps one row per level. RECORDED as a difference; adopting
it is another change.

## The acceptance: what a test pins (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | `VendoredVersion` equals `web/package.json`'s web-components version; `VENDORED.md`, `golden-fetch-paths.json` and the shell's `allureVersion` name the same string | Go, reading both files | one moves alone |
| P2 | `ShellAssets`: `main.js` required and served; `main.css` served when present, its absence no error | Go | the 3.34.1 manifest is rejected, or a `main.js` goes missing |
| P3 | the shell equals the reference `index.html` byte for byte outside D1–D6 and the per-run values (the nonce attributes, the `brand.css` link, the reduced-motion block and the start-up guard's script REQUIRED PRESENT in ours, then stripped; the analytics block and the `window.allure` shim REQUIRED PRESENT in the CLI's, then stripped; the title text and the options values per-run; whitespace mirrored, never normalized); options keys and order equal | Go + the reference | a fragment or a key is stale, or a recorded deviation missing |
| P4 | the shell's CSP carries `font-src 'self' data:`; what `fix-awesome-trace-popup` landed in the shell (its start-up guard) is still there, byte for byte; scripts stay `'self' 'nonce-…'` with no `unsafe-inline` | Go (`it_reports_test.go`) | the old `font-src`, the landed guard lost or altered, or a widened script-src |
| P5 | the brand binding survives the injected styles (design §7), the tree status bar's computed font-size 12px | a browser cell, both themes | the package's values win |
| P6 | every recorded path is synthesized and valid JSON, same-origin only; `resolution-categories.json` answers `{"groups":[]}` and `metrics.json` `{"current":[],"history":[]}`; the vendored bytes name no host outside the fixture's recorded list (no fetch host at all) | Go (the golden contract) | a gap, a cross-origin path, an unrecorded host in the bytes |
| P7 | ours match the regenerated reference under the deviation list | Go (conformance) | a counter or key drifts |
| P8 | the inventory names every embedded library; the three pins (tree identity, presence markers, copyleft strings); the served notice names elkjs under its arm | Go; `just security licenses` | an unnamed marker, a changed tree, a notice without the entry |
| P9 | the oracle-side web specs read the 3.34.1 bundle and hold their facts, or carry this change's ruling where the oracle's fact moved; the enumeration cell lists every unraised mirror rule | vitest | a fact moved without a ruling, the two brand.css files drift, an unraised selector outside the list |

P3's reference and P7's reference are the same regenerated report.

## The mutants (each reds its named pin)

| # | the mutant | reds | how it reads |
|---|---|---|---|
| M1 | `VendoredVersion` bumped, the golden fixture left at 3.16.0 | P1, P6 | two strings; the golden fixture's version guard fires |
| M2 | `ShellAssets` demands `main.css` (the tip's own shape) | P2, P3 | the 3.34.1 tree fails to boot |
| M3 | the loader or base-URL script left at the 3.16.0 text | P3 | the byte comparison fails on that fragment |
| M4 | an analytics tag, or the `window.allure` shim, emitted | P3 | a byte outside D1–D6 |
| M5 | `font-src 'self'` restored | P4 | the policy line differs (the browser shows a refused face only under M6 as well) |
| M6 | `brand.css`'s selectors at the package's specificity | P5 | the package's indigo and font win |
| M7 | the `resolution-categories.json` or the `metrics.json` case dropped | P6 | the recorded path answers `ErrUnavailable` (a 404 on every load for the metrics widget) |
| M8 | a cross-origin path written into the recording | P6 | the same-origin assertion fires |
| M9 | elkjs's row removed from the inventory | P8 | the presence marker org.eclipse.elk has no row; the served notice lacks the entry |
| M10 | a value changed in the viewer mirror alone | P9 | the sync-law pin reds |
| M11 | a new https:// host in the vendored bytes, the fixture's list unchanged | P6 | the host assertion fires |
| M12 | the entry bundle's bytes changed, or a file added to or removed from the tree, the inventory untouched | P8 | the entry-bundle sha256 (or the file count, the byte total) differs |
| M13 | a mirror rule left at the package's own specificity and absent from the recorded list | P9 | the unraised-selector cell reds |
| M14 | the reduced-motion guard dropped from the shell's loader | P3 | the strip finds no reduced-motion block and reds |
| M15 | a synthesized counter or key changed against the regenerated reference (a status count dropped from `statistic`) | P7 | the conformance test fails naming the file and the key |

A mutant that survives its pin is a finding against the pin (A9).

## Whose pixels

| rig | cell | whose pixels | this change |
|---|---|---|---|
| `capture-pairs.mjs` | `report-awesome-*` | Allure's | re-captured; the pair says "the oracle moved" |
| `parity-capture.mjs` | `awesome`, `awesome-selected`, `awesome-v3*` | Allure's | same |
| `meta-tab-capture.mjs` | `awesome-meta-*` | Allure's | same |
| every rig's OUR partner (`report-ours`, the key views, the styleguide) | ours | **byte-identical**; a differing baseline is a defect, never re-baselined |
| `a11y.vis.ts` `audit-report-compare-light` | our page, Allure's iframe | a finding inside the iframe is Allure's and is recorded; ours stays clean |
| the shell's loading state | the release's loader, served by our shell | Allure's; moves with the release; shot as a before/after pair, the spinner at rest under `prefers-reduced-motion: reduce` in the after |
| the HTML attachment preview | the attachment's document inside Allure's frame | Allure's frame, uploaded content within; the pair is above |

`.parity/` is gitignored: the pairs are review evidence, never committed.

## Queued (returned to the master, not absorbed — A16)

- REVISIT THE SUCCESS-RATE RULE (allure3#937): the 3.34.1 oracle counts
  passed over passed + failed + broken with no floor; ours stays
  passed/total, floored (design §10). Adopting the oracle's formula moves
  our pixels — its own change, with its spec and UI review.
- THE PREVIEW'S HEIGHT: (a) a sized wrapper of ours, or a nonce'd injection
  for the release's resize helper alone; (b) the preview from its own origin
  with its own CSP, as Allure does (design §9) — its own change.
- PROJECTING VERDICTS INTO RESOLUTIONS: Testorama's verdicts and resolution
  policies are not yet written into Allure's resolution groups; the widget
  answers with no groups (design §5). A product change of its own.
- THE COMPOSED TREE'S COMPACTION (allure3#1366): adopting the oracle's
  single-child compaction moves our pixels — its own change, with its spec
  and UI review.
- THE DASHBOARDS' TWO RULINGS, RE-MEASURED AT THE RE-VENDOR ("The
  re-baseline rule", above): the first's premise STANDS — the 3.34.1
  Graphs' "Status dynamics" is a count stack and no bundle carries a share
  axis; the second's anatomy is RE-MEASURED READER-FACING before it
  rules: the 3.16.0 entry bundle carried the History block's horizontal
  stacked bar config (`groupMode:"stacked", layout:"horizontal"`, the
  current/timestamp labels); at 3.34.1 the same config lives in the lazy
  `chart-bar-*.js` chunk (the entry bundle greps 0) and the History TAB
  renders a list of dated items at both versions for the measured data:
  where the bar renders, if anywhere, is the dashboards' change to measure;
  RE-OPENED for the dashboards' own change, never folded here.
- THE BYTE-EQUAL IDENTITY HASHES (the master's ruling on D-a): the result
  detail's `testCaseHash` and `retryHash` carry our case id under the
  release's key names (the standing "ids" deviation); the CLI's testCaseHash
  is md5 of the adapter's `testCaseId`, a value the reports read model does
  not select (`test_results.test_case_id`). A store change — one column into
  `ResultRow` — makes the hashes byte-equal to the CLI's on the corpus.
- TITLEPATH AT INGEST (D-b): the 3.34.1 CLI groups a result that carries a
  `titlePath` by it, before its suite labels, and its search document carries
  it; the adapter's titlePath is not persisted at ingest (the corpus's
  `test_conf.py` against our `test_conf` —
  `conformanceDeviations["tree-grouping"]`). An ingest schema change.
- THE FIVE BRAND VALUES' ALIGNMENT (D-e): the viewer mirror's theme blocks
  differ from `web/src/styles/brand.css` in five values (light and dark
  `--color-status-failed-bg`, light `--color-status-broken-bg`, light and
  dark `--color-status-broken-on-bg`), all pre-existing; aligning them moves
  the Awesome mount's solid fills — its own change, with a UI review; the
  enumeration cell carries them as a ratchet until then.
- THE DEFAULT CATEGORY MATCHING (D-f): the CLI's default categories (Product
  errors / Test errors by status and message) are not projected — the
  categories widget, the per-tab categories, the leaves' categories and
  tree-filters' categories answer none (pre-existing at 3.16.0;
  `conformanceDeviations["categories"]`). A feature of its own.
- THE RIGS (pre-existing, outside this zone): `meta-tab-capture.mjs` expects
  the demo seed's executor metadata and fails on the journey seed's
  ci-nightly#1 (`run-meta-executor did not render`, on main's own server
  alike), never reaching its `awesome-meta-*` cells;
  `parity-capture.mjs`'s unknown-scan print fires on Allure's 3.34.1
  surfaces (the ring's success-rate sentence contains "unknown tests").
- `_typos.toml`: the CoSE layout library's name (`cose-base`,
  `cytoscape-cose-bilkent`, `cytoscape-fcose`) in the inventory, the served
  notice and VENDORED.md reads as fifteen findings; the fold is one
  identifier line under `[default.extend-identifiers]` (`cose = "cose"`,
  verified against a temporary copy of the dictionary) — applied at the
  landing (the code review's F5).
- THE IMPORT LANE'S PROVENANCE LINE: `internal/importfmt/testdata/
  allure3-report/PROVENANCE.md` says its fixtures match "the vendored
  `@allurereport/web-awesome@3.16.0` viewer" — true when written; the
  vendored viewer is 3.34.1 now (the import reader's file, outside this
  zone).
- THE IMPORT LANE'S 3.34.1 FIXTURES: a report the 3.34.1 CLI writes, as
  `importfmt` testdata, is the import reader's to add.
- `SECURITY.md`'s scope line (the vendored viewer bundles out of scope for
  advisories) is a policy statement; it is not this change's to move.
- PRE-EXISTING, NOTED BY THE REVIEW AND THE FIX PASS (outside this spec):
  `AssetNames` lists `VENDORED.md`, so the offline export copies it into
  every exported report (true at 3.16.0 too); a video attachment's `blob:`
  `<video src>` is refused by `media-src`'s fallback to `default-src
  'self'` (same code at 3.16.0; no fixture carries a video); a download's
  filename is the bare blob hash, not the attachment's name (measured at
  both versions, `probes.out` T3c, `probes5.out` M-C); the keyboard-
  shortcuts dialog's React duplicate-key console error is Allure's own.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/oracle-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate update-vendored-allure-report --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` and the lane's `HANDOFF-spec.txt`. The fix pass re-ran every one
(`fixpass/gate-*.log`).
