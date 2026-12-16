# Design: update-vendored-allure-report

## 1. The law

**The vendored report is the Allure Report release that ships the `@allurereport/web-components`
version the web app depends on — today 3.34.1 — vendored whole and verbatim.** The shell Testorama
synthesizes is that release's own CLI shell with five recorded deviations and no others. The viewer
wears the app's palette and type stack whatever order the viewer's own styles arrive in. Every data
file the viewer fetches is synthesized or answered empty, and the recording that proves it is
re-made against the matching CLI. No attachment leaves the instance by the viewer's own actions. The
viewer's pages are Allure's pixels and move with the release; ours do not move at all. The
acceptance (the P table), the mutants (the M table) and the pixel table are in the proposal; this
design holds the laws and the mechanisms.

## 2. How the files are produced

1. `npm pack @allurereport/plugin-awesome@3.34.1` (or the registry tarball), its integrity checked
   against the registry document's `dist.integrity` (the sha512 above; the lane records the sha256
   it computed).
2. `tar -xf` the package; `dist/static/report.tar` is the viewer — the `web-awesome` package's
   `dist/multi` contents as the plugin's own build packed them
   (`pack-report-static.mjs…--allow-chunks`). Extract it FLAT into
   `internal/reports/vendor/awesome/` replacing every build file; `VENDORED.md` is the one file of
   ours in that directory.
3. WHOLE, NEVER PRUNED. The CLI selects the assets a report needs (allure3#1219) because it knows
   the report; Testorama serves arbitrary testruns and cannot. `feature-assets.json` and
   `manifest.json` are generation-time metadata the viewer never fetches (zero references in the
   3.34.1 bundles) and are vendored anyway: they are the build's.
4. `VENDORED.md` IS THE RE-RECORD. It carries: the package and version; the registry tarball URL;
   `dist.integrity` (sha512) AND `dist.shasum` (sha1) — npm tarballs are immutable per version, the
   sha512 is what a re-fetch is checked against; the sha256 of `report.tar` as extracted, so the
   commit and the registry are tied; the file count, the byte total and the sha256 of the entry
   bundle the manifest's `main.js` names; the five notice files by name with a sha256 each; the
   upstream tag and commit (`v3.34.1`, `9e28273`) with the library versions read from its lockfile
   (§6); the vendoring date and command; and this sentence: the build is not reproducible from
   source by us — the published artefact is the source of truth, its identity the registry
   integrity, the commit the durable copy. Its licence table is GENERATED from the inventory (§6),
   never typed. The contract test recomputes the file count, the byte total and the entry bundle's
   sha256 from the embedded tree (P8).

`//go:embed vendor/awesome` embeds the directory as before; `AssetNames` lists its top-level files
(the tar is flat); the offline export (`internal/offline/export.go`) copies that set next to the
shell, so it follows the new tree without an edit.

The size: 33 build files and 2.34 MiB become 116 files and 7.82 MiB. The binary grows by about 5.5
MiB uncompressed; 4.95 MiB of that is the Mermaid feature's 66 chunks (§6, the owner's
confirmation).

## 3. What our server depends on in the viewer (the build's contract)

Read from the 3.34.1 bundles (the probes under the logs dir), each a dependency
`serveViewerTree`/`serveShell`/`ShellHTML` already carries:

- THE MANIFEST: `ShellAssets` reads `main.js` and `main.css`. 3.34.1's manifest has `main.js` and NO
  `main.css` (the CSS lives in the JS). RULE: `main.js` is required (a manifest without it is the
  error it is today); `main.css` is optional and served when the manifest carries one. The tip's
  `ShellAssets` fails on the 3.34.1 tree — the first red.
- THE LOADER: the app lifts `document.getElementById("allure-app-loader")` when its layout mounts
  (one reference). The id is load-bearing today and stays so.
- THE BASE: every fetch and every lazy chunk resolves against
  `document.head.querySelector("base")?.href` and webpack's public path (`document.baseURI`); the
  shell's base-URL script provides it.
- THE OPTIONS: `globalThis.allureReportOptions` carries the release's keys; 3.34.1's CLI writes
  `git`, `runSummaryByEnv`, `stepTreeExpansion`, `defaultSortBy` and `overviewHref` beside the ones
  we write. The viewer reads `allureVersion`, `cacheKey` (the bust parameter), `sections`,
  `groupBy`, `layout`, `theme` and the rest by name.
- THE FETCH SET: `widgets/{globals,statistic,environments,
  allure_environment,tree-filters,quality-gate,categories,nav,charts,
  variables,metrics,pie_chart,timeline,resolution-categories}.json`,
  `widgets/<env>/{tree,statistic,search-index,nav,categories,variables,
  pie_chart,resolution-categories}.json`, `data/test-results/<id>.json`,
  `data/test-env-groups/<id>.json`, `data/attachments/<hash><ext>?attachment`. New since 3.16.0:
  `resolution-categories.json` (global and per environment) and `metrics.json`; both are answered
  (§5).
- THE STYLES: injected at run time by webpack's style-loader, APPENDED to `<head>`
  (`n.appendChild(r)` in the bundle), under our policy `style-src 'self' 'unsafe-inline'` —
  unchanged and sufficient.
- THE HTML ATTACHMENT PREVIEW (since 3.20.1): a `sandbox="allow-scripts"` srcdoc iframe whose own
  meta CSP admits inline scripts. A srcdoc document INHERITS the shell's policy, so under our nonce
  CSP every inline script there is refused — the attachment's own (inert, as spec 06 wants) AND the
  release's resize helper (the preview keeps its 150 px initial height and scrolls); three
  "Executing inline script violates" console lines per preview are EXPECTED and recorded. No cure
  exists short of `unsafe-inline` on the shell or a fork; a recorded difference (§9).
- THE FONTS: `data:font/woff2;base64,…` and `data:font/woff;base64,…` inside `app-*.js`
  (`PTRootUIWebVF`, `JetBrainsMonoVF`), reachable only through the package's
  `--font-family`/`--font-family-mono` — which the raised `brand.css` now wins, so the faces are not
  requested on any measured surface. The rule still widens to `font-src 'self' data:` — the house
  baseline (`uiBaseCSP`, both nginx confs), data: fonts inside user HTML previews, and the release's
  own face instead of a refusal wherever the binding might fail; bytes of the bundle itself, no
  network: a font cannot run script, fetch or read the page.
- THIRD-PARTY HOSTS: the bundles FETCH from none (no analytics, font, script, style, image or
  connect host — every fetch resolves against the `<base>`), but their bytes NAME nine: `www.w3.org`
  (namespace URIs), `chevrotain.io`, `github.com`, `en.wikipedia.org`, `langium.org` (library link
  targets), `www.eclipse.org` (elkjs's namespace), `localhost` (the no-`<base>` fallback),
  `allurereport.org` (the footer link) and `trace.playwright.dev` — the Playwright trace opener
  (`Nl`/`kl` in `app-*.js`): on a user's click it opens that third-party page in a new window and
  hands it a `.zip` attachment's blob by `postMessage`; in the 3.16.0 bundle too, unrecorded until
  now. The page load DOES leave the origin (measured, §8) and the handoff is the viewer's design;
  the policy that reaches both is §8's, a RULING the owner confirms with the elkjs one. The fixture
  records every named host with its class; P6 reds on any `https?://` host outside it.

The shell's inline scripts stay nonce-tagged; the count is the template's (§4). Nothing in the
viewer's own document needs `unsafe-inline` for scripts, a wider connect-src or a third-party
origin; the one thing the policy refuses on purpose is the HTML attachment preview's inline scripts
(above). The popups it refuses on purpose are §8's.

## 4. The shell mirrors the release's shell

The CLI's template (`plugin-awesome`'s `generateStaticFiles`) renders `@allurereport/core-api`'s
`createAppLoaderMarkup`, `appLoaderStyles`, `createFaviconLinkTag`, `createBaseUrlScript` and an
options object whose keys the release decides. Today's `ShellHTML` mirrors the 3.16.0 template with
two RECORDED deviations (VENDORED.md: no analytics; `brand.css`) and two UNRECORDED: a spinner-only
loader with its own CSS and `aria-label="loading report"` (the release's carries the logo SVG,
`role="status"`, `aria-live="polite"` and a dark-mode block), and the omitted `window.allure` shim —
dead in both bundles (zero references; the viewer reads `allureReportData`, single-file mode only),
so it stays omitted, now recorded.

THE RULE: the shell is the vendored release's CLI shell with exactly these deviations — (D1) no
analytics tags; (D2) the `brand.css` link in the head; (D3) the per-request CSP nonce on every
inline script; (D4) the `window.allure` shim omitted; (D5) a reduced-motion guard on the loader's
spinner (the release's styles carry none; hard rule 8 binds the shell we serve): a three-line
`prefers-reduced-motion` block in OUR shell constant, the vendored bytes untouched. THE DEVIATION
IDS ARE THIS SECTION'S; a parenthesised "(D9)" below is the review's numbering, not a deviation.
Everything else — the loader's markup and styles, the favicon, the base-URL script's text, the
options object's keys and their order, the `allureReportDataReady` line — is the release's, copied
at the re-vendor from `@allurereport/core-api@<v>`'s `static.js`.

THE PIN (P3): the reference report's `index.html` (§5) IS the CLI's shell for the frozen corpus. The
test renders `ShellHTML` for the same run, strips the nonce attributes, the brand.css link and the
D5 block (D9) from ours and the analytics block (D1) and the window.allure shim block (D4) from the
CLI's, treats the title text and the options values as per-run values (compared as derived from the
run), and compares byte for byte elsewhere — whitespace, case and indentation mirrored, never
normalized; the options objects are parsed and compared on keys and order. A re-vendor that changes
a fragment without re-copying it reds here, not in a browser.

The loader's pixels are the release's (shown until the app mounts): they move with the re-vendor and
are shot as a before/after pair, the spinner at rest under `prefers-reduced-motion: reduce` in the
after (the proposal, "Whose pixels").

## 5. The data contract and the fetch contract

THE GENERATORS (ours; `Snapshot.Data` in `internal/reports/synthesize.go` dispatches by directory):
`rootFile` (`summary.json`, `test-results.json`), `widgetFile` (the global widgets), `tabWidgetFile`
(`widgets/default/*`), `historyTrend` (`data/history-trend.json`), `testResult`
(`data/test-results/<id>.json`), `envGroup` (`data/test-env-groups/<id>.json`); attachments stream
through `serveAttachment`/`AttachmentLive` under `data/attachments/`. The offline export writes the
same set from its own `dataFiles` list (`internal/offline/export.go`).

THE CONTRACT'S SOURCE is the release's own generator, `@allurereport/plugin-awesome@<v>`'s
`dist/generators.js` and `plugin.js` (which files it writes, and through which writer), and the
reference report its CLI writes over the frozen conformance corpus
(`internal/reports/testdata/conformance/reference`). On the re-vendor:

- THE REFERENCE IS REGENERATED by the matching CLI (`allure@3.34.1`) over the same corpus, committed
  in place of the 3.16.0 one. The conformance test (`TestConformanceAgainstReferenceReport` and its
  attachment, result and env-group siblings) compares ours with it under `conformanceDeviations`. A
  reference counter or key we lack is a gap to close; a deliberate difference is added to that map
  with its reason — never a silent one (P7).
- THE FETCH SET IS RE-RECORDED: a headless click-through of the NEW build over a real
  `allure@3.34.1generate` report of the fixture results (`internal/ingest/testdata/allure2`), every
  fetched path recorded and normalized, written to `testdata/golden-fetch-paths.json` with
  `vendored_version` 3.34.1 and a refreshed `method` (P6). The set must be same-origin only; the
  recorded bytes are searched for third-party hosts against the fixture's recorded list (§3). The
  recording notes the expected console lines (the preview's refusals, §9) and triages every other
  one (ours → a finding; upstream → recorded).
- THE RESOLUTION WIDGET: `widgetFile` and `tabWidgetFile` answer `resolution-categories.json` with
  the release's shape and no groups (`{"groups":[]}` — `generateResolutionCategories` writes
  `{groups }`); the reader sees what the CLI's own no-resolutions report shows — no Resolutions
  surface, no error (probed). Testorama's verdicts are not projected into Allure's resolution groups
  (queued, the proposal).
- THE METRICS WIDGET (the master's ruling): the viewer fetches `widgets/metrics.json` on EVERY load
  (probed at 3.34.1, whatever `sections` says) — so it is answered like the other widget files, in
  the release's keys with no entries: `{"current":[],"history":[]}` (the generator writes no file
  when the CLI found no metrics — the keys are the release's, the emptiness ours). MEASURED at
  3.34.1 (`fixpass/probes5.out`, M-A): no Metrics surface mounts (the nav and result tabs are the
  404's) and the 404 console line on every load is gone.
- THE EXPORT LIST: `dataFiles` gains every concrete path the recording names (the two widgets); its
  test pins the list against the golden fixture's concrete paths so the two cannot drift again.
- THE HISTORY CITATION: `synthesize_history_test.go`'s header cites `TrHistoryItem.getDate` at
  3.16.0; the lane re-reads the 3.34.1 viewer's history item (the release changed history's id and
  order: allure3#903, #1034) and re-records the citation. The pinned fields (`stop`, `start`,
  `duration`) are the model's and are expected to stand; a change is a finding.

## 6. The licence inventory

The 3.16.0 tree carried one notice file (DOMPurify, Prism, Sortable). The 3.34.1 tar carries five —
`app-*.js.LICENSE.txt` (DOMPurify 3.5.0, regenerator-runtime, filesize 10.1.6),
`3667-*.js.LICENSE.txt` (Sortable), `5851-*.js.LICENSE.txt` (Prism), `8936-*.js.LICENSE.txt` (the
Promise/A+ thenable, a Bezier and a spring helper) and `attachment-markdown-*.js.LICENSE.txt`
(markdown-it 15.0.3) — notice headers, not licence texts. But the Mermaid feature's chunks embed
libraries the release ships NO notice file for: elkjs (`org.eclipse.elk`, 23 markers in `5183-*.js`;
`EPL-2.0 ORGPL-3.0-or-later`; version 0.9.3 by the tag's `yarn.lock`, where the web app ships 0.12.2
— another release of the same package), mermaid 12.2.0, cytoscape 3.34.3, dagre, KaTeX 0.18.10,
langium, chevrotain 13.2.0 (MIT). Neither licence gate sees this tree.

RULES: (1) THE INVENTORY IS THE SOURCE, NOT THE NOTICE. A checked-in inventory outside the vendored
directory (VENDORED.md stays the one file of ours in it) carries one row per embedded library —
name, version, licence identifier, copyright line or "none stated", source (the npm package@version
and its repository), the release's notice file when it ships one, and a PRESENCE MARKER: a string
the bundle carries for that library — and is the single source of two generated files:
`VENDORED.md`'s licence table, and the vendored tree's NOTICE (every row with its full licence text:
the release's own `*.LICENSE.txt` where it ships one, else the package's own licence file at the
recorded version, else the repository's text for that identifier, named as such). The notice is
generated at the re-vendor, lives under `internal/reports/assets/` (served on every viewer mount
beside `brand.css` through `BrandFile`, written by the offline export through `BrandAssetNames` —
the smallest in-zone shape; a root-level route is the implementer's alternative and takes
`internal/server/routes_ui.go` into the zone), and `NOTICE`'s attribution points at it. The embedded
fonts (PT Root UI, JetBrains Mono; OFL-1.1) are rows too. (2) THE VERSIONS COME FROM THE RELEASE
TAG: the tar carries no dependency metadata; each row's version is read from
`packages/web-awesome/package.json` and the root `yarn.lock` at the tag, cross-checked against the
version string the bundle carries where it carries one (mermaid "12.2.0", DOMPurify "3.5.0"; elkjs
carries none). (3) THE EPL-2.0 DUTY, DONE: elkjs's row carries the EPL-2.0 arm of the owner's ruling
with its date, the version (0.9.3 at 3.34.1 — another release than the web app's 0.12.2), the words
"distributed unmodified", where its source lives, its copyright line and the EPL-2.0 text
(`licenses/epl-2.0.txt`, the text the web build's notice already carries); every MIT and BSD library
the release ships no notice for (mermaid, cytoscape, dagre, KaTeX, langium, chevrotain and the rest
of the tag's closure) carries its copyright line and licence text the same way — the release's five
notice files cover six libraries, not these. (4) THE GATE IS THE OWNER'S: the embedded tree is the
licence gate's third leg — `just security licenses` runs the contract check below beside
`go-licenses` and the pnpm allowlist (the security spec's gate requirement is MODIFIED by this
change to say so). (5) THREE PINS, NOT ONE (P8): the tree's identity (file count, byte total,
entry-bundle sha256 against the inventory's record) reds on ANY new tree until the inventory is
re-made — the guard that cannot be dodged, since a minified bundle carries no licence name (at
3.34.1 the 116 `.js` files contain no Eclipse, GNU, Affero, LGPL or MPL string; the one copyleft
string is elkjs's namespace `org.eclipse.elk`); a presence marker missing for an inventoried library
reds (a stale row); a copyleft family string present for a library the inventory does not name reds.

ONE DEPARTURE FROM THE REVIEW'S LETTER, for round 2: the release's notice files are headers, not
licence texts, so rule (1) takes the licence text from the package's own file at the recorded
version, else the repository's, and sets the release's `*.LICENSE.txt` BESIDE it — the MIT, BSD and
EPL duties want the text; the delta carries the same order.

## 7. The brand binding

THE DEFECT THIS CHANGE WOULD ELSE SHIP. `brand.css` wins today by being LATER than the vendored
stylesheet at equal specificity — its own comment says so; its theme blocks mirror the package's
selectors (`:root:not([data-theme='dark'])`, `:root[data-theme='dark']`). At 3.34.1 the package's
theme CSS arrives at run time, appended to `<head>` AFTER the `brand.css` link, with the SAME
selectors (`:root:not([data-theme=dark]){--color-bg-canvas:…}`,
`.styles_status-label__x.styles_status_passed__y{…}`): equal specificity, later — the package wins.
The type stack goes first (`:root{--font-family:"PTRootUIWebVF"…}` lands after ours; its font would
then be refused by the old CSP (only while the binding is broken: M5's browser half reproduces under
M6 alone); with the binding restored the release's faces are never requested), then the neutrals,
the control fills, the tinted status chips. The SPA's wrapper (`viewerTheme.ts`) carries only the
accent family inline, so the wrapped viewer keeps its links and primary intent; the STANDALONE mount
— Open in Allure, the external view, every parity rig — has no wrapper and loses the whole binding.
MEASURED on the real 3.34.1 build, both themes (the review's `probe7.out`, `p6-brand-*.png`): the
tip's selectors lose — PTRootUIWebVF, the package's canvas and primary, solid chips, an 11 px tree
status bar.

THE RULE: the viewer's `brand.css` wins by SPECIFICITY, order-independent — EVERY rule of it whose
selector is the package's own at equal specificity selects one step above it: the plain `:root`
blocks → `html:root`; the theme blocks → `html:root:not(…)` / `html:root[data-theme='dark']`; the
two-attribute chip seam rules → `:root[class*=…][class*=…]`; the single-attribute tree status bar
rule (the 12 px lift — the package's own block at (0,1,0) lands later and won at 3.34.1: 11 px
measured) → `:root [class*=…]`. THE ENUMERATION IS PINNED, not entrusted: a spec cell lists every
rule of the mirror that is NOT raised, each with its reason (no package rule declares a property it
declares on the same elements — today the two prism dark blocks, `.code-toolbar >.toolbar` and the
`@font-face` heads), and reds on any mirror selector outside the raised forms and that list (M13 →
P9). Its VALUES stay the synced copy of `web/src/styles/brand.css` (the sync law;
`auditFixCluster2.spec.ts`'s pin compares them — that pin matches the viewer mirror's selector
exactly and re-baselines to the mount's selector, the values still compared). The app's own
`brand.css` is NOT touched: its order is static (Vite imports).

THE PIN (P5): the standalone mount in a real browser, both themes; computed `--font-family` begins
with the app's type stack, `--color-bg-canvas` and `--color-intent-primary-bg` equal the app's
values for the theme, a failed status chip's computed background and colour equal the tinted pair,
and the tree status bar's computed font-size is 12px. With the selectors restored to the package's
specificity the package's values win and the pin reds.

## 8. THE TRACE OPENER — a RULING (the owner's to confirm)

WHAT THE VIEWER DOES (read in the 3.16.0 bundle; the same code at 3.34.1): an attachment typed
`application/vnd.allure.playwright-trace` carries a trace action; on a click it calls
`window.open("", "_blank")`, writes a loader page into that popup, fetches the attachment, navigates
the POPUP to `https://trace.playwright.dev/`, and 1750 ms later calls `postMessage({method:"load",
params:{trace: <blob>}}, "https://trace.playwright.dev")`.

MEASURED (the probes under `fixpass/probes*.out`; the narrative is the proposal's, "The trace
opener, measured"): today's policy does NOT block the opener — the popup opened and the hosted
viewer loaded, fourteen requests leaving the browser for the host at 3.16.0, fifteen at 3.34.1,
`connect-src 'self'` and `frame-src` never seeing a popup navigation or a `postMessage`; the blob
step did not complete under the probe (the viewer's popup handle read `closed` by its 1750 ms step),
so nothing is claimed about it; and the CSP `sandbox` directive WITHOUT `allow-popups` reaches it —
`window.open` returns null, the viewer shows its OWN popup-blocked dialog, ZERO requests reach the
host, and with `allow-top-navigation-by-user-activation` the result opens and a download starts; the
one visible cost: the footer's `target="_blank"` credit link no longer opens a tab.

THE DEFAULT (the master's; the owner's to confirm): no attachment ever leaves the instance by the
viewer's own actions. The shell's policy keeps `connect-src 'self'` and `frame-src` as today and
gains `sandbox allow-scripts allow-same-origin allow-forms allow-downloads allow-modals
allow-top-navigation-by-user-activation` — no `allow-popups`; the design records "the hosted trace
viewer is unavailable in Testorama" as a deliberate difference with its reason (a self-hosted
results platform: test attachments may carry secrets); the docs say so in one line
(`docs-site/docs/guides/testruns.md`); and the pin P10 proves it: the journey cell
`trace-opener-never-leaves` clicks the trace action and asserts no popup opens, no request leaves
the origin, and the blocked dialog shows. The whole journey battery and the click-through run under
the sandboxed shell before the handoff (a refused surface is a finding).

OPTION B (the owner's): allow the host by an opt-in configuration, off by default — the flag adds
`allow-popups` to the sandbox for that deployment.

## 9. THE HTML ATTACHMENT PREVIEW — a RULING (the owner's to confirm)

MEASURED, today against the target, the same run and method (the pair and the table are the
proposal's, "The HTML attachment preview, measured"): today the 3.16.0 viewer frames a `blob:` URL
that our policy REFUSES (`frame-src` falls back to `default-src 'self'`) — an EMPTY 150 px band, the
attachment's bytes served `text/plain`; at 3.34.1 the srcdoc document RENDERS in 150 px (its
document 166 px tall: it scrolls), the attachment's script inert, a CSP line logged. So the clipping
is NOT new: today's preview shows nothing at all, and the target's shows the content unsized — an
improvement, with the release's resize helper refused (§3).

THE DEFAULT (the master's; the owner's to confirm): RECORD AS A DELIBERATE DIFFERENCE — attachments
stay inert and unscripted under our policy (attachments are uploaded content), the preview renders
but keeps its 150 px and scrolls, and its refusals are expected console lines; no cure is owed by
this change, because it is already so today.

THE OPTIONS, queued for a change of their own: (a) give the preview its height WITHOUT inline script
— a sized wrapper of our own, or a nonce'd injection by our wrapper for the helper alone; (b) serve
the preview from its own origin with its own CSP (`sandbox` plus inline allowed), as Allure does —
the user-content plane is its natural home.

## 10. THE DONUT'S SUCCESS RATE — a RULING (the owner's to confirm)

The 3.34.1 oracle's success rate is passed over passed + failed + broken with no floor ("Calculated
from passed, failed, and broken tests. Skipped and unknown tests are excluded."; allure3#937); ours
reads passed/total, floored to two decimals (`formatPassShare`). OURS STAYS: Allure parity is the
default, not the law (hard rule 6) — a recorded difference, never a silent move — and the queue
entry "revisit the success-rate rule" holds the adoption. It is recorded HERE and in §11's rule,
never only in a test header.

## 11. The parity specs

THE RULE: a pin whose FACT the 3.34.1 bundle still carries re-pins to the new anatomy, no ruling
needed; a pin whose FACT the oracle moved becomes a RULING in this design (§10) and a queue entry —
never only a test header. Ours never moves (the empty diff under `web/src`, the committed baselines,
the brand VALUES). The per-spec readings (`runGlobalsParity`, `donutParity`, `reportBackNavigation`,
the sync-law pin, the enumeration cell), the dashboards' re-measure and the tree's compaction are
the proposal's ("The re-baseline rule"), with the pixel table.

## 12. Alternatives considered and rejected

- KEEP 3.16.0 (parity against a thirteen-release-old oracle): the owner's ruling says no; and the
  oracle no longer matches the library our report is built from.
- VENDOR FROM THE MONOREPO SOURCE (built by us): a build of ours, not the release's bytes; the
  published tar IS that directory, packed by the release's own script. Rejected.
- PRUNE THE MERMAID FEATURE BY DEFAULT: −4.95 MiB and no elkjs, but the oracle could no longer
  render a Mermaid attachment and the tree would not be verbatim. Held as the owner's alternative
  (§6).
- KEEP THE SHELL AS IT IS (fix only what breaks): leaves the loader's unrecorded drift and makes the
  next re-vendor a browser hunt; the reference comparison turns it into one assertion. Rejected.
- LET `brand.css` WIN BY ORDER (re-append the link after the app boots): lazy chunks inject later
  still; a MutationObserver re-append flickers. Specificity is the one order-independent answer.
- `!important` ON EVERY DECLARATION in the mirror: breaks the byte-level sync law for a problem one
  type selector solves.
- THE TRACE OPENER, KEPT AS IT STANDS (on par with Allure, user-initiated): leaves the "no
  attachment leaves" law untrue to its letter; the sandbox reaches it at the measured cost of one
  credit link; a FORK of the bundle to drop the action is forbidden.
- THE PREVIEW CURED NOW (a wrapper's nonce, or its own origin): a real gain, but not a regression of
  this change (today's preview is blank); queued.

## 13. Risks and their bounds

- BINARY SIZE: +5.5 MiB uncompressed in the embed (the Mermaid closure). Bounded by the owner's
  confirmation; a NO prunes.
- THE SANDBOX'S REACH: every `window.open` and `target="_blank"` in the viewer is refused —
  measured: the trace opener, the footer's credit link. A surface that needs a popup and appears
  after a re-vendor is a finding of the click-through (P10's cell and the battery run under the
  sandbox).
- ETAG AND CACHE: the snapshot ETag includes `VendoredVersion` (`etagFor`): every testrun's data and
  the shell's `cacheKey` change at the deploy — by design; the vendored assets are content-hashed
  and immutable.
- THE VIEWER'S STATE ISOLATION (allure3#1318): the viewer scopes its stored state per report on a
  shared origin — in our favour; the click-through opens two testruns' mounts side by side and reads
  each keeping its own tree state.

- A NEW FETCH the click-through does not exercise: bounded by the bundle grep — every `widgets/`,
  `data/` and `.json` literal in the bundles is read and is either recorded or named in the golden
  fixture as deliberately absent with its reason.
- THE ORACLE'S a11y: findings inside the viewer's iframe are Allure's and are recorded, never fixed
  in a fork.

## 14. The zone

`internal/reports/vendor/awesome/**` and its `VENDORED.md`; `internal/reports/vendor.go`
(`VendoredVersion`, `ShellAssets`); `internal/reports/shell.go` (the mirror, the loader's guard);
`internal/server/routes_reports.go` (the shell's CSP: `font-src`, the `sandbox` directive; the stale
shim comment at `serveShell`); `internal/reports/assets/brand.css` (its selectors) and
`internal/reports/assets/` (the generated notice); `internal/reports/synthesize.go` (`widgetFile`,
`tabWidgetFile`: the two widgets); `internal/offline/export.go` (`dataFiles`);
`internal/reports/testdata/**` (the golden fixture, the regenerated reference); the reports, server
and offline tests; the inventory file and its generator; `licenses/epl-2.0.txt`; `NOTICE` (item 1);
`justfile` (`_sec-licenses` only); the journey cell `trace-opener-never-leaves` and its fixture
attachment; the oracle-side web specs (`runGlobalsParity`, `donutParity`, `reportBackNavigation`'s
header, `auditFixCluster2`'s sync-law pin, the enumeration cell); `internal/server/openapi.go`'s
`vendored_version` description with its generated `api/openapi-v1.json`; one line in
`docs-site/docs/guides/testruns.md` (the hosted trace viewer); this change's
`specs/security/spec.md`. OUT OF THE ZONE: `web/src/**` (the empty diff is the A18 proof),
`web/package.json` (read only), `internal/importfmt/**`, `_typos.toml` (its vendor glob already
covers `.js`, `.json`, `.txt`).
