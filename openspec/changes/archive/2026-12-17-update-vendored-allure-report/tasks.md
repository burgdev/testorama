# Tasks: update-vendored-allure-report

THE LAWS: a private self-contained clone on a lane branch from `main` (this
spec was written at `0c43f65d`); the worktree READ-ONLY; logs under
`~/.tmp-ci/<lane>-logs/`; `TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules`
(a real directory, never a symlink); every test through the devtool (`dev
test <Focus> <pkg>` focused, `dev build`, `dev check`, `dev web …`), `dev
lint` ONCE at the end; private ports, never 8670 or 8694; every server
started in the background with its pid recorded and stopped at the end. A4:
the specs state what a test pins and which mutants red; the mechanics are
the implementer's. The owner's ruling is in the proposal, verbatim, with its
reading. The design is `design.md` (fourteen sections, 383 lines); the
acceptance, the mutants and the pixel table are the proposal's.

THE ORDER: task 1.1 waits for the master's answer to the proposal's two rulings (elkjs 0.9.3 under the owner's 2026-12-16 admission or the Mermaid
feature pruned; the preview recorded) and for the landing of `fix-awesome-trace-popup`
(design §8). Everything else is independent of those answers except where a task says
so.

## 1. The vendoring (the update)

- [x] 1.1 Fetch `@allurereport/plugin-awesome@3.34.1` and verify the
  tarball's integrity against the registry document (the sha512 and the
  sha1 in the proposal); extract `dist/static/report.tar` FLAT into
  `internal/reports/vendor/awesome/`, replacing every build file — 116
  files, 7.82 MiB, whole and unpruned (or, on the owner's NO, the Mermaid
  feature's 66 chunks left out and the absence recorded in `VENDORED.md`).
  Nothing of the build is edited, reformatted or renamed.
- [x] 1.2 `internal/reports/vendor.go`: `VendoredVersion` becomes `3.34.1`;
  its comment names the source package (`@allurereport/plugin-awesome`,
  `dist/static/report.tar`); `ShellAssets` requires `main.js` and treats
  `main.css` as optional — served when the manifest carries one, never an
  error when it does not (design §3; P2).
- [x] 1.3 `VENDORED.md` is the re-record (design §2): package, version, the
  registry tarball URL, `dist.integrity` (sha512) and `dist.shasum` (sha1),
  the sha256 of `report.tar`, the file count and byte total, the sha256 of
  the entry bundle the manifest's `main.js` names, the five notice files by
  name with a sha256 each, the upstream tag and commit (`v3.34.1`,
  `9e28273`) with the library versions read from its lockfile, the
  vendoring date and command, and the sentence that the build is not
  reproducible from source by us; its licence table is GENERATED from the
  inventory (task 7.1), never typed; its upgrade checklist re-stated per
  this design (the matching CLI, the reference, the recording against the
  host list, the shell fragments with the reduced-motion guard and the landed start-up guard, the brand check, the inventory's three pins). The typos exclusion's glob already
  covers `.js`, `.json`, `.txt`: `_typos.toml` is not touched.
- [x] 1.4 P1: a Go pin reads `web/package.json`'s
  `@allurereport/web-components` version and `VendoredVersion` and asserts
  the two strings equal; the same test reads `VENDORED.md`,
  `testdata/golden-fetch-paths.json` and a rendered shell's
  `allureVersion` and asserts they name that string.
- [x] 1.5 P8's tree pin: the contract test recomputes the vendored tree's
  file count and total bytes and the sha256 of `manifest.json`'s `main.js`,
  and asserts them against the inventory's record (design §6).

## 2. The shell and the policy

- [x] 2.1 `internal/reports/shell.go`: the fixed fragments become the
  release's own — the loader markup, the loader styles, the favicon and
  the base-URL script copied from `@allurereport/core-api@3.34.1`'s
  `static.js`, the nonce attribute added to every inline script — the
  options object carries the release's keys in the release's order
  (`shellOptions`: the new `git`, `runSummaryByEnv`, `stepTreeExpansion`,
  `defaultSortBy`, `overviewHref` in their places; absent values omitted as
  the CLI omits them), and the loader's spinner carries D5, a
  `prefers-reduced-motion` block of ours in the shell constant (the
  vendored bytes untouched). The deviations are exactly D1–D6 (design §4; D6 is the landed start-up guard, read as found) and the function's comment enumerates them.
- [x] 2.2 `internal/server/routes_reports.go` (`serveShell`): the CSP's
  `font-src` becomes `'self' data:` and nothing else in the header moves — the guard `fix-awesome-trace-popup` landed is a script in `ShellHTML`, not a byte of this header (design §8); nothing else widens (P4). The stale comment naming "the window.allure shim" among the inline scripts says what the shell emits (four inline scripts: options, the landed start-up guard, base-URL, data-ready) and why the shim is omitted (D4).
- [x] 2.3 P3: a Go test renders `ShellHTML` for the conformance run and
  compares it with the reference report's `index.html` (task 4.1) — the nonce attributes, the `brand.css` link, the reduced-motion block and the start-up guard's script REQUIRED PRESENT in ours, then stripped, and the analytics block and the
  `window.allure` shim REQUIRED PRESENT in the CLI's, then stripped (a missing one
  is the red), the title text and the options values treated as per-run
  values — byte for byte elsewhere (whitespace, case and indentation
  mirrored, never normalized); the options compared on keys and order.
- [x] 2.4 `it_reports_test.go` and `it_result_viewer_test.go`: the
  asset lists no longer require a stylesheet from `ShellAssets` (they
  require `main.js`, `brand.css` and a font); the nonce and script-tag counts follow the template (four inline scripts plus the bundle — the landed guard's is the fourth); the CSP assertion reads `font-src 'self' data:` — and the header byte-identity assertion `fix-awesome-trace-popup` landed re-pins its expected header to the widened one, while its guard assertions pass untouched. `internal/offline/export_test.go`
  likewise.
- [ ] 2.5 The journey battery and the click-through run on the shell `fix-awesome-trace-popup`
  landed, BEFORE the handoff: the result opens, a download starts, the trace action shows
  the viewer's blocked dialog (`fix-awesome-trace-popup`'s cell, run unchanged on the 3.34.1
  tree); a refused surface beyond that change's record (design §13) returns to the master
  against it — nothing is widened here.

## 3. The brand binding

- [x] 3.1 `internal/reports/assets/brand.css`: every rule whose selector
  is the package's own at equal specificity — the plain `:root` blocks, the
  theme blocks, the chip seam rules, the single-attribute tree status bar
  rule, and any other the enumeration of task 3.3 finds — selects one
  specificity step above it (design §7); every VALUE is byte-identical to
  `web/src/styles/brand.css`'s (the sync law); the header comment states
  the order-independent law and why (the viewer injects its styles at run
  time, appended after this file).
- [x] 3.2 P5: a browser cell (the journey battery's, on the seeded run)
  opens the STANDALONE `/testruns/{id}/report/awesome/` mount in both
  themes and reads computed values: `--font-family` begins with the app's
  type stack, `--color-bg-canvas` and `--color-intent-primary-bg` equal the
  app's for the theme, a failed status chip's background and colour equal
  the tinted pair, the tree status bar's font-size is 12px (design §7).
- [x] 3.3 THE ENUMERATION CELL (a vitest spec): it lists every rule of the
  viewer mirror that is NOT raised, each with its reason (today the two
  prism dark blocks, `.code-toolbar > .toolbar` and the `@font-face`
  heads), and reds on any mirror selector outside the raised forms and that
  list (M13 → P9).
- [x] 3.4 `web/tests/auditFixCluster2.spec.ts`'s SYNC LAW pin matches the
  viewer mirror's selectors with their type-selector prefix allowed; every
  value comparison stays (P9).

## 4. The data contract and the fetch contract

- [x] 4.1 Regenerate `internal/reports/testdata/conformance/reference` with
  the matching CLI (`allure@3.34.1`) over the frozen corpus, exactly as the
  3.16.0 reference was produced (a scratch directory; the results, the
  widgets, the data files and `index.html` committed in place of the old
  ones); the provenance note names the command and the version.
- [x] 4.2 `conformance_test.go` and its siblings run green against the new
  reference: every gap closed in the synthesizer, every deliberate
  difference added to `conformanceDeviations` with its reason (P7). The
  header's "allure@3.16.0 awesome" citation names the rule, not a number.
- [x] 4.3 Re-record the fetch set (VENDORED.md's checklist, design §5): a
  real `allure@3.34.1 generate` report of `internal/ingest/testdata/allure2`,
  served beside the NEW vendored build; a headless click-through — overview,
  tree expand, result detail (latest and retry), history and attachments
  tabs, attachment preview (the trace action's blocked dialog among it), the HTML attachment preview (its expected CSP
  lines), search, graphs, timeline, categories, the quality-gate,
  global-attachments, global-errors and RESOLUTIONS tabs, two testruns'
  mounts side by side — every fetched path recorded and normalized;
  `testdata/golden-fetch-paths.json` rewritten (`vendored_version` 3.34.1,
  the `method` refreshed). Same-origin only; the recorded bytes are
  searched for third-party hosts against the fixture's recorded list (every
  host named with its class; `trace.playwright.dev` first among the handoff
  targets). The recording notes the expected console lines and triages every
  other one (ours → a finding; upstream → recorded).
- [x] 4.4 `internal/reports/synthesize.go`: `widgetFile` and `tabWidgetFile`
  answer `resolution-categories.json` with `{"groups":[]}` and
  `metrics.json` with `{"current":[],"history":[]}` — the release's keys
  with no entries, both fetched on every load (design §5; the master's
  ruling on metrics); the offline export's `dataFiles` gains both; every
  other path the recording names is synthesized (P6).
- [x] 4.5 `synthesize_history_test.go`'s header: the 3.34.1 citation
  re-read and recorded (design §5, the history item); the pinned fields
  stand or the finding returns.
- [x] 4.6 `internal/server/openapi.go`: the `vendored_version` description
  names the release ("the vendored Allure Report release — the one that
  ships the app's web-components version"), and `api/openapi-v1.json` is
  regenerated by the recipe.

## 5. The pins and the mutants

- [x] 5.1 P1–P9 as the proposal's table states them, each green on the
  change.
- [x] 5.2 The mutants M1–M15 by mutation (the proposal's table), each reds
  its pin and the pin alone; the red lines recorded in the handoff (A9:
  the reviewer re-runs them).

## 6. The parity specs and the screenshots

- [x] 6.1 `web/tests/runGlobalsParity.spec.ts`: the five lost regexes
  re-pinned to the 3.34.1 anatomy with the facts unchanged; the new
  `ResolutionCategories` tab noted in the header.
- [x] 6.2 `web/tests/donutParity.spec.ts`: the bundle read through
  `manifest.json`'s `main.js` (no hashed name in the source); the sort
  literal re-pinned; for each lost pin (the success-rate floor, the ring's
  data construction) the 3.34.1 StatusChart source read and the outcome
  recorded in the spec's header — RE-PINNED, or, where the oracle's fact
  moved, a RULING that already stands in the design (§10) and a queue
  entry; never only a test header.
- [x] 6.3 `web/tests/reportBackNavigation.spec.ts`: the oracle citation
  re-verified against the 3.34.1 navigation and re-recorded.
- [x] 6.4 The rigs re-captured on the seeded run, both themes:
  `capture-pairs.mjs` (`report-awesome`), `parity-capture.mjs` (the five
  `awesome*` views), `meta-tab-capture.mjs` — Allure's pixels, recorded as
  "the oracle moved"; every OUR partner and every committed baseline
  (`keyViews`, `styleguide`) byte-identical to the tip's (an empty diff
  under `web/src` and zero differing baselines; a differing one is a
  finding, never re-baselined).
- [x] 6.5 The a11y scan's compare route: findings inside the viewer's
  iframe recorded as Allure's; ours clean.
- [x] 6.6 The dashboards' two rulings re-measured against the 3.34.1
  oracle (a 100% stacked trend; the History block's bars): unchanged —
  recorded in the handoff; changed — returned to the master.

## 7. The licence inventory, its notice and the gate's third leg

- [x] 7.1 THE INVENTORY (a checked-in file outside the vendored directory,
  e.g. `internal/reports/vendor_licenses.yml`): one row per embedded
  library — name, version, licence identifier, copyright line or "none
  stated", source (the npm package@version and its repository), the
  release's notice file when it ships one, and a presence marker the bundle
  carries; the versions read from `packages/web-awesome/package.json` and
  the root `yarn.lock` at tag `v3.34.1`, cross-checked against the version
  strings the bundles carry; a library the lockfile lists only through another
  package's bundle (`dagre` inside `dagre-d3-es` 7.0.14, `langium` inside
  `@mermaid-js/parser` 2.0.1) is a row through its carrier (design §6, rule 2b); elkjs 0.9.3
  under the EPL-2.0 arm of the
  owner's ruling of 2026-12-16 with "distributed unmodified" and its
  source; the embedded fonts (OFL-1.1) as rows.
- [x] 7.2 THE GENERATOR: inventory + `licenses/` (+ the release's own
  `*.LICENSE.txt`, set beside their rows) → `VENDORED.md`'s licence table
  and the vendored tree's NOTICE under `internal/reports/assets/`, served
  on every viewer mount beside `brand.css` through `BrandFile` and written
  by the offline export through `BrandAssetNames`; `licenses/epl-2.0.txt`
  added (the text the web build's notice already carries); `NOTICE` item 1
  rewritten to point at the notice (the embedded libraries are no longer
  "the same attribution" as Allure's own assets).
- [x] 7.3 P8's three pins (design §6): the tree identity (task 1.5), a
  listed library whose presence marker the bytes no longer carry, and a
  copyleft family string for a library the inventory does not name.
- [x] 7.4 THE SERVED-NOTICE PIN: a Go integration test reads the served
  text — elkjs under its arm with the EPL-2.0 text, the mermaid feature's
  MIT libraries with their copyright lines — and the export writes the same
  file.
- [x] 7.5 THE THIRD LEG: `just security licenses` (`_sec-licenses` only)
  runs the inventory check beside `go-licenses` and the pnpm allowlist; the
  security delta of this change says so (`specs/security/spec.md`).

## 8. The trace opener's law — read as found

- [x] 8.1 The journey cell `trace-opener-never-leaves` and the docs line are
  `fix-awesome-trace-popup`'s and are landed before task 1.1; this lane runs the cell
  unchanged on the 3.34.1 tree and records its green in the handoff (design §8).

## 9. The docs and the changelog line

- [x] 9.1 `DEVELOPMENT.md`'s parity row stands. `SECURITY.md`'s scope line
  is not this change's.
- [x] 9.2 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Update the vendored Allure Awesome viewer to
  3.34.1**.

## 10. The UI review owed

- [x] 10.1 Pixels the reader sees move on the Awesome mount (the release's
  own pages, the loader, the brand binding restored, the preview from blank
  to rendered): a UI review is owed. Its evidence: the before (`0c43f65d`)
  and after pairs of the standalone mount and of the wrapped viewer in the
  report dialog, both themes, from the rigs of task 6.4; the loader's first
  paint as its own pair, the spinner at rest under `prefers-reduced-motion:
  reduce` in the after; the HTML attachment preview's pair (the proposal's).
  The review's finding classes: the brand binding lost (ours), our chrome
  moved (ours), Allure's anatomy changed (the oracle's — recorded, never
  fixed in a fork), the preview's refusals (expected).

## 11. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 11.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 11.2 `openspec validate update-vendored-allure-report --strict`
  (`gate-validate.log`) and `--all --strict` (`gate-validate-all.log`).
- [x] 11.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 11.4 `./devtool typos` (`gate-typos.log`).
- [x] 11.5 The design at 400 lines or fewer; no line-number citation in
  the change's files.
