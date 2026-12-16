# Design: update-vendored-allure-report

## 1. The law

**The vendored report is the Allure Report release that ships the
`@allurereport/web-components` version the web app depends on — today
3.34.1 — vendored whole and verbatim.** The shell Testorama synthesizes is
that release's own CLI shell with four recorded deviations and no others.
The viewer wears the app's palette and type stack whatever order the
viewer's own styles arrive in. Every data file the viewer fetches is
synthesized, and the recording that proves it is re-made against the
matching CLI. The viewer's pages are Allure's pixels and move with the
release; ours do not move at all.

## 2. How the files are produced

1. `npm pack @allurereport/plugin-awesome@3.34.1` (or the registry tarball),
   its integrity checked against the registry document's `dist.integrity`
   (the sha512 above; the lane records the sha256 it computed).
2. `tar -xf` the package; `dist/static/report.tar` is the viewer — the
   `web-awesome` package's `dist/multi` contents as the plugin's own build
   packed them (`pack-report-static.mjs … --allow-chunks`). Extract it FLAT
   into `internal/reports/vendor/awesome/` replacing every build file;
   `VENDORED.md` is the one file of ours in that directory.
3. WHOLE, NEVER PRUNED. The CLI selects the assets a report needs
   (allure3#1219) because it knows the report; Testorama serves arbitrary
   testruns and cannot. `feature-assets.json` and `manifest.json` are
   generation-time metadata the viewer never fetches (zero references in
   the 3.34.1 bundles) and are vendored anyway: they are the build's.
4. `VENDORED.md` records: the package and version, the build flavor (the
   tar, its file count and total bytes), the plugin tarball's registry
   integrity, the sha256 of `report.tar` and of the entry bundle, the
   notice files by name, and the licence inventory (§6). The contract test
   recomputes the file count, the total bytes and the entry bundle's sha256
   from the embedded tree (P8).

`//go:embed vendor/awesome` embeds the directory as before; `AssetNames`
lists its top-level files (the tar is flat); the offline export
(`internal/offline/export.go`) copies that set next to the shell, so it
follows the new tree without an edit.

The size: 33 build files and 2.34 MiB become 116 files and 7.82 MiB. The
binary grows by about 5.5 MiB uncompressed; 4.95 MiB of that is the
Mermaid feature's 66 chunks (§6, the owner's confirmation).

## 3. What our server depends on in the viewer (the build's contract)

Read from the 3.34.1 bundles (the probes under the logs dir), each a
dependency `serveViewerTree`/`serveShell`/`ShellHTML` already carries:

- THE MANIFEST: `ShellAssets` reads `main.js` and `main.css`. 3.34.1's
  manifest has `main.js` and NO `main.css` (the CSS lives in the JS).
  RULE: `main.js` is required (a manifest without it is the error it is
  today); `main.css` is optional and served when the manifest carries one.
  The tip's `ShellAssets` fails on the 3.34.1 tree — the first red.
- THE LOADER: the app lifts `document.getElementById("allure-app-loader")`
  when its layout mounts (one reference). The id is load-bearing today and
  stays so.
- THE BASE: every fetch and every lazy chunk resolves against
  `document.head.querySelector("base")?.href` and webpack's public path
  (`document.baseURI`); the shell's base-URL script provides it.
- THE OPTIONS: `globalThis.allureReportOptions` carries the release's keys;
  3.34.1's CLI writes `git`, `runSummaryByEnv`, `stepTreeExpansion`,
  `defaultSortBy` and `overviewHref` beside the ones we write. The viewer
  reads `allureVersion`, `cacheKey` (the bust parameter), `sections`,
  `groupBy`, `layout`, `theme` and the rest by name.
- THE FETCH SET: `widgets/{globals,statistic,environments,
  allure_environment,tree-filters,quality-gate,categories,nav,charts,
  variables,metrics,pie_chart,timeline,resolution-categories}.json`,
  `widgets/<env>/{tree,statistic,search-index,nav,categories,variables,
  pie_chart,resolution-categories}.json`,
  `data/test-results/<id>.json`, `data/test-env-groups/<id>.json`,
  `data/attachments/<hash><ext>?attachment`. New since 3.16.0:
  `resolution-categories.json` (global and per environment) and
  `metrics.json`; a 404 on `metrics.json` is tolerated by the viewer (the
  metrics section is added only when the CLI found metrics).
- THE STYLES: injected at run time by webpack's style-loader, APPENDED to
  `<head>` (`n.appendChild(r)` in the bundle), under our policy
  `style-src 'self' 'unsafe-inline'` — unchanged and sufficient.
- THE FONTS: `data:font/woff2;base64,…` and `data:font/woff;base64,…`
  inside `app-*.js` (`PTRootUIWebVF`, `JetBrainsMonoVF`). Our shell's
  `font-src 'self'` BLOCKS a data: font: the rule widens to
  `font-src 'self' data:` — bytes of the bundle itself, no network.
- NO THIRD-PARTY HOST: the bundles reference no analytics, font or script
  host; the `https://` strings in them are library comments and link
  targets (w3.org namespaces, documentation URLs, `allurereport.org`).

The shell's inline scripts stay nonce-tagged; the count is the template's
(§4). Nothing in the viewer needs `unsafe-inline` for scripts, a wider
`connect-src`, or a third-party origin.

## 4. The shell mirrors the release's shell

The CLI's template (`plugin-awesome`'s `generateStaticFiles`) renders
`@allurereport/core-api`'s `createAppLoaderMarkup`, `appLoaderStyles`,
`createFaviconLinkTag`, `createBaseUrlScript` and an options object whose
keys the release decides. Today's `ShellHTML` mirrors the 3.16.0 template
with two RECORDED deviations (VENDORED.md: no analytics; `brand.css`) and
two UNRECORDED ones: its loader is a spinner-only block with its own CSS
and `aria-label="loading report"` (the release's carries the logo SVG,
`role="status"`, `aria-live="polite"` and a dark-mode block), and it omits
the `window.allure` shim the template writes. The shim is dead in both
bundles (`window.allure`: zero references; the viewer reads
`allureReportData`, which only the single-file mode writes) — so it stays
omitted, now recorded.

THE RULE: the shell is the vendored release's CLI shell with exactly these
deviations — (D1) no analytics tags; (D2) the `brand.css` link in the head;
(D3) the per-request CSP nonce on every inline script; (D4) the
`window.allure` shim omitted. Everything else — the loader's markup and
styles, the favicon, the base-URL script's text, the options object's keys
and their order, the `allureReportDataReady` line — is the release's, copied
at the re-vendor from `@allurereport/core-api@<v>`'s `static.js`.

THE PIN (P3): the reference report's `index.html` (§5) IS the CLI's shell
for the frozen corpus. The test renders `ShellHTML` for the same run,
strips the nonce attributes and the `brand.css` link from ours and the
analytics block from the CLI's, and compares byte for byte outside the
options object; the options objects are parsed and compared on keys and
order, values only where both derive from the run. A re-vendor that changes
a fragment without re-copying it reds here, not in a browser.

The loader's pixels are the release's (shown until the app mounts): they
move with the re-vendor and are shot as a before/after pair (§9).

## 5. The data contract and the fetch contract

THE GENERATORS (ours; `Snapshot.Data` in `internal/reports/synthesize.go`
dispatches by directory): `rootFile` (`summary.json`,
`test-results.json`), `widgetFile` (the global widgets), `tabWidgetFile`
(`widgets/default/*`), `historyTrend` (`data/history-trend.json`),
`testResult` (`data/test-results/<id>.json`), `envGroup`
(`data/test-env-groups/<id>.json`); attachments stream through
`serveAttachment`/`AttachmentLive` under `data/attachments/`. The offline
export writes the same set from its own `dataFiles` list
(`internal/offline/export.go`).

THE CONTRACT'S SOURCE is the release's own generator,
`@allurereport/plugin-awesome@<v>`'s `dist/generators.js` and `plugin.js`
(which files it writes, and through which writer), and the reference report
its CLI writes over the frozen conformance corpus
(`internal/reports/testdata/conformance/reference`). On the re-vendor:

- THE REFERENCE IS REGENERATED by the matching CLI (`allure@3.34.1`) over
  the same corpus, committed in place of the 3.16.0 one. The conformance
  test (`TestConformanceAgainstReferenceReport` and its attachment, result
  and env-group siblings) compares ours with it under
  `conformanceDeviations`. A reference counter or key we lack is a gap to
  close; a deliberate difference is added to that map with its reason —
  never a silent one (P7).
- THE FETCH SET IS RE-RECORDED: a headless click-through of the NEW build
  over a real `allure@3.34.1 generate` report of the fixture results
  (`internal/ingest/testdata/allure2`), every fetched path recorded and
  normalized, written to `testdata/golden-fetch-paths.json` with
  `vendored_version` 3.34.1 and a refreshed `method` (P6). The set must be
  same-origin only; the recorded bytes are searched for the hosts too.
- THE RESOLUTION WIDGET: `widgetFile` and `tabWidgetFile` answer
  `resolution-categories.json` with the release's shape and no groups
  (`{"groups":[]}` — `generateResolutionCategories` writes `{ groups }`);
  Testorama's verdicts are not projected into Allure's resolution groups
  (queued, the proposal). `metrics.json` is NOT added: the shell's
  `sections` carries no `metrics`, the viewer fetches it only for that
  section, and a 404 is the viewer's own tolerated answer.
- THE EXPORT LIST: `dataFiles` gains every concrete path the recording
  names (the resolution widget); its test pins the list against the
  golden fixture's concrete paths so the two cannot drift again.
- THE HISTORY CITATION: `synthesize_history_test.go`'s header cites
  `TrHistoryItem.getDate` at 3.16.0; the lane re-reads the 3.34.1 viewer's
  history item (the release changed history's id and order: allure3#903,
  #1034) and re-records the citation. The pinned fields (`stop`, `start`,
  `duration`) are the model's and are expected to stand; a change is a
  finding.

## 6. The licence inventory

The 3.16.0 tree carried one notice file (DOMPurify, Prism, Sortable). The
3.34.1 tar carries five — `app-*.js.LICENSE.txt` (DOMPurify 3.5.0,
regenerator-runtime, filesize 10.1.6), `3667-*.js.LICENSE.txt` (Sortable),
`5851-*.js.LICENSE.txt` (Prism), `8936-*.js.LICENSE.txt` (the Promise/A+
thenable, a Bezier and a spring helper) and `attachment-markdown-*.js.
LICENSE.txt` (markdown-it 15.0.3) — all permissive, all vendored verbatim
beside their bundles. But the Mermaid feature's chunks embed libraries the
release ships NO notice file for: elkjs (`org.eclipse.elk`, 23 markers in
`5183-*.js`; `EPL-2.0 OR GPL-3.0-or-later`), mermaid, cytoscape, dagre and
KaTeX (MIT). Neither licence gate sees this tree.

RULES: (1) `VENDORED.md`'s licence section is an INVENTORY — one row per
embedded library: name, licence identifier, source package, the notice
file when the release ships one; the embedded fonts (PT Root UI, JetBrains
Mono; OFL-1.1, the repository's `licenses/ofl-1.1.txt`) named too, since
they left their files for the bundle. (2) elkjs is written under the
EPL-2.0 arm of the owner's ruling of 2026-12-16 — the same package,
unmodified, from the same upstream tree as the web app's (the proposal's
confirmed ruling; a NO prunes the Mermaid feature instead, and the tree
then carries a recorded absence). (3) THE MARKER CHECK (P8) reads every
vendored `.js` for the copyleft families' own strings — `Eclipse Public
License`, `org.eclipse.elk`, `GNU General Public License`, `GNU Affero`,
`GNU Lesser` — and reds on any the inventory does not name by library. The
next re-vendor cannot smuggle a copyleft library past the tree again.

## 7. The brand binding

THE DEFECT THIS CHANGE WOULD ELSE SHIP. `brand.css` wins today by being
LATER than the vendored stylesheet at equal specificity — its own comment
says so, and its theme blocks mirror the package's selectors on purpose
(`:root:not([data-theme='dark'])`, `:root[data-theme='dark']`). At 3.34.1
the package's theme CSS arrives at run time, appended to `<head>` AFTER
the `brand.css` link, with the SAME selectors (`:root:not([data-theme=
dark]){--color-bg-canvas:…}`, `.styles_status-label__x.styles_status_
passed__y{…}`): equal specificity, later — the package wins. The type
stack goes first (`:root{--font-family:"PTRootUIWebVF"…}` lands after ours;
its font is then blocked by the old CSP, so the viewer falls back to the
system font), then the neutrals, the control fills, the tinted status
chips. The SPA's wrapper (`viewerTheme.ts`) carries only the accent family
inline, so the wrapped viewer keeps its links and primary intent; the
STANDALONE mount — Open in Allure, the external view, every parity rig —
has no wrapper and loses the whole binding.

THE RULE: the viewer's `brand.css` wins by SPECIFICITY, order-independent
— EVERY rule of it whose selector is the package's own at equal
specificity selects one step above it: the plain `:root` blocks →
`html:root`; the theme blocks → `html:root:not(…)` /
`html:root[data-theme='dark']`; the two-attribute chip seam rules → `:root
[class*=…][class*=…]` — or an equivalent the implementer proves under both
injection orders (the implementer enumerates the rules by reading the
package's injected CSS against the mirror; the three families above are
the ones this spec read). Its VALUES stay the synced
copy of
`web/src/styles/brand.css` (the sync law; `auditFixCluster2.spec.ts`'s pin
compares them — that pin matches the viewer mirror's selector exactly and
re-baselines to the mount's selector, the values still compared). The app's
own `brand.css` is NOT touched: its order is static (Vite imports).

THE PIN (P5): the standalone mount in a real browser, both themes; computed
`--font-family` begins with the app's type stack, `--color-bg-canvas` and
`--color-intent-primary-bg` equal the app's values for the theme, a failed
status chip's computed background and colour equal the tinted pair. With
the selectors restored to the package's specificity the package's values
win and the pin reds.

## 8. What a test pins (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | `VendoredVersion` equals `web/package.json`'s web-components version; `VENDORED.md`, `golden-fetch-paths.json` and the shell's `allureVersion` name the same string | Go, reading both files | one moves alone |
| P2 | `ShellAssets`: `main.js` required and served; `main.css` served when present, its absence no error | Go | the 3.34.1 manifest is rejected, or a `main.js` goes missing |
| P3 | the shell equals the reference `index.html` byte for byte outside D1–D4 and the per-run values; options keys and order equal | Go + the reference | a fragment or a key is stale |
| P4 | the shell's CSP carries `font-src 'self' data:`; scripts stay `'self' 'nonce-…'` with no `unsafe-inline` | Go (`it_reports_test.go`) | the old `font-src`, or a widened script-src |
| P5 | the brand binding survives the injected styles (§7) | a browser cell, both themes | the package's values win |
| P6 | every recorded path is synthesized and valid JSON, same-origin only; `resolution-categories.json` answers `{"groups":[]}`; the vendored bytes name no third-party host | Go (the golden contract) | a gap, a cross-origin path, a host in the bytes |
| P7 | ours match the regenerated reference under the deviation list | Go (conformance) | a counter or key drifts |
| P8 | the inventory names every embedded library; the marker check; the recorded file count, byte total and entry-bundle sha256 | Go | an unnamed marker, a changed tree |
| P9 | the oracle-side web specs read the 3.34.1 bundle and hold their facts | vitest | a fact moved, or the two brand.css files drift |

P3's reference and P7's reference are the same regenerated report.

## 9. The mutants (each reds its named pin)

| # | the mutant | reds | how it reads |
|---|---|---|---|
| M1 | `VendoredVersion` bumped, the golden fixture left at 3.16.0 | P1, P6 | two strings; the golden fixture's version guard fires |
| M2 | `ShellAssets` demands `main.css` (the tip's own shape) | P2, P3 | the 3.34.1 tree fails to boot |
| M3 | the loader or base-URL script left at the 3.16.0 text | P3 | the byte comparison fails on that fragment |
| M4 | an analytics tag, or the `window.allure` shim, emitted | P3 | a byte outside D1–D4 |
| M5 | `font-src 'self'` restored | P4 | the policy line differs; in the browser the embedded font's load is refused |
| M6 | `brand.css`'s selectors at the package's specificity | P5 | the package's indigo and font win |
| M7 | the `resolution-categories.json` case dropped | P6 | the recorded path answers `ErrUnavailable` |
| M8 | a cross-origin path written into the recording | P6 | the same-origin assertion fires |
| M9 | elkjs's row removed from the inventory | P8 | the marker check reds on `org.eclipse.elk` |
| M10 | a value changed in the viewer mirror alone | P9 | the sync-law pin reds |

A mutant that survives its pin is a finding against the pin (A9).

## 10. The parity specs and the screenshots — whose pixels

THE SOURCE-READING SPECS (vitest, read the vendored tree at test time):

- `runGlobalsParity.spec.ts` reads every `.js` and pins minified anatomy.
  Probed against the 3.34.1 bundle (`parity-spec-regex-probe.txt`): six
  of nine regexes LOST — the tab enum is an object literal now
  (`GlobalErrors:"globalErrors"`, plus a `ResolutionCategories` tab), the
  error tab's badge and the attachment row (`{link:{…},used:!0},
  type:"attachment"`) are written differently. The FACTS stand (the two
  tabs exist, errors badge FAILED, both group by environment, honest empty
  states, rows through the attachment item): the regexes re-pin, the
  facts do not move.
- `donutParity.spec.ts` names the bundle by its hashed file (must read
  `manifest.json`'s `main.js` instead) and pins literals: the ring geometry
  survives verbatim; the ascending sort lost one parenthesis (`.padAngle
  (.03).sortValues((e,t)=>e-t)`); the success-rate floor and the ring-data
  construction are GONE (allure3#937 changed the success rate). The lane
  reads the 3.34.1 StatusChart source for each lost pin and records
  RE-PINNED (the same fact, new anatomy) or a RULING (the oracle's fact
  moved; ours stays — a recorded difference, `formatPassShare` included).
- `reportBackNavigation.spec.ts` cites the oracle's navigation law in its
  header; the lane re-verifies the 3.34.1 navigation (push on open,
  replace in-detail) and re-records the citation.
- `auditFixCluster2.spec.ts`'s SYNC LAW pin re-baselines its selector match
  to the viewer mirror's (§7); its value comparisons stay.

THE PIXELS:

| rig | cell | whose pixels | this change |
|---|---|---|---|
| `capture-pairs.mjs` | `report-awesome-*` | Allure's | re-captured; the pair says "the oracle moved" |
| `parity-capture.mjs` | `awesome`, `awesome-selected`, `awesome-v3*` | Allure's | same |
| `meta-tab-capture.mjs` | `awesome-meta-*` | Allure's | same |
| every rig's OUR partner (`report-ours`, the key views, the styleguide) | ours | **byte-identical**; a differing baseline is a defect, never re-baselined |
| `a11y.vis.ts` `audit-report-compare-light` | our page, Allure's iframe | a finding inside the iframe is Allure's and is recorded; ours stays clean |
| the shell's loading state | the release's loader, served by our shell | Allure's; moves with the release; shot as a before/after pair |

`.parity/` is gitignored: the pairs are review evidence, never committed.

THE DASHBOARDS' TWO RULINGS (`web-ui-dashboards`): the lane re-measures
the 3.34.1 oracle for a 100% stacked trend and for the History block's
horizontal stacked bars. Unchanged: the handoff records it. Changed: the
finding returns to the master (a change of the dashboards' own) — the
deltas here already bind the version named to the rule.

THE TREE: the oracle renders single-child chains as one row (`a > b`,
allure3#1366); the composed tree keeps one row per level. RECORDED as a
difference in the proposal; adopting it is another change.

## 11. Alternatives considered and rejected

- KEEP 3.16.0 (parity against a thirteen-release-old oracle): the owner's
  ruling says no; and the oracle no longer matches the library our report
  is built from.
- VENDOR FROM THE MONOREPO SOURCE (`packages/web-awesome/dist/multi` built
  by us): a build of ours, not the release's bytes; the published tar IS
  that directory, packed by the release's own script. Rejected.
- PRUNE THE MERMAID FEATURE BY DEFAULT: −4.95 MiB and no elkjs, but the
  parity oracle could no longer render a Mermaid attachment and the tree
  would no longer be verbatim. Held as the owner's alternative (§6).
- KEEP THE SHELL AS IT IS (fix only what breaks): leaves the loader's
  unrecorded drift and makes the next re-vendor a browser hunt; the
  reference comparison turns it into one assertion. Rejected.
- LET `brand.css` WIN BY ORDER (re-append the link after the app boots):
  lazy chunks inject later still; a MutationObserver re-append flickers.
  Specificity is the one order-independent answer.
- `!important` ON EVERY DECLARATION in the mirror: breaks the byte-level
  sync law for a problem one type selector solves.

## 12. Risks and their bounds

- BINARY SIZE: +5.5 MiB uncompressed in the embed (the Mermaid closure).
  Bounded by the owner's confirmation; a NO prunes.
- ETAG AND CACHE: the snapshot ETag includes `VendoredVersion`
  (`etagFor`), so every testrun's synthesized data and the shell's
  `cacheKey` change at the deploy — by design; the vendored assets are
  content-hashed and immutable.
- THE VIEWER'S STATE ISOLATION (allure3#1318): the viewer now scopes its
  stored state per report on a shared origin — ours are per-testrun mounts
  on one origin; the change is in our favour and is verified by the
  click-through (two testruns' mounts opened side by side keep their own
  tree state).
- THE WRAPPED VIEWER (`ReportViewer.vue`): the iframe's document is the
  same shell; P5's standalone pin covers its stylesheet. The wrapper's
  inline accents remain correct and untouched.
- A NEW FETCH the click-through does not exercise (a feature the fixture
  run lacks): bounded by the bundle grep — every `widgets/`, `data/` and
  `.json` literal in the bundles is read and each is either recorded or
  named in the golden fixture as deliberately absent with its reason.
- THE ORACLE'S a11y: findings inside the viewer's iframe are Allure's and
  are recorded, never fixed in a fork.

## 13. The zone

`internal/reports/vendor/awesome/**` and its `VENDORED.md`;
`internal/reports/vendor.go` (`VendoredVersion`, `ShellAssets`);
`internal/reports/shell.go` (the mirror); `internal/server/routes_reports.go`
(the shell's CSP `font-src`; the stale shim comment at `serveShell`);
`internal/reports/assets/brand.css` (its selectors);
`internal/reports/synthesize.go` (`widgetFile`, `tabWidgetFile`: the
resolution widget); `internal/offline/export.go` (`dataFiles`);
`internal/reports/testdata/**` (the golden fixture, the regenerated
reference); the reports, server and offline tests; the oracle-side web
specs (`runGlobalsParity`, `donutParity`, `reportBackNavigation`'s header,
`auditFixCluster2`'s sync-law pin); `internal/server/openapi.go`'s
`vendored_version` description with its generated `api/openapi-v1.json`
(the string names the release now, not the retired package); the docs
line in `docs-site/docs/guides/testruns.md` if it names a version (it
does not today). OUT OF THE ZONE: `web/src/**` (the empty diff is the A18
proof), `web/package.json` (read only), `internal/importfmt/**`,
`_typos.toml` (its vendor glob already covers `.js`, `.json`, `.txt`).
