# Vendored Allure Awesome viewer

- **Package:** `@allurereport/plugin-awesome` (since 3.16.1 the viewer is no
  longer published as `@allurereport/web-awesome`; it ships inside the plugin,
  whose own build packs `web-awesome`'s `dist/multi` contents)
- **Pinned version:** `3.34.1` — Allure Report **3.34.1**, by the rule: the
  release that ships the `@allurereport/web-components` version the web app
  depends on (`web/package.json`; a pin reads both, `TestVendoredVersionIsTheAppsComponentsVersion`)
- **Vendored from:** the package's `dist/static/report.tar` — the static
  build of the Awesome viewer, 116 files (109 `.js`, `manifest.json`,
  `feature-assets.json`, five `*.LICENSE.txt`), extracted FLAT into this
  directory, whole and unpruned. `feature-assets.json` and `manifest.json`
  are generation-time metadata the viewer never fetches (zero references in
  the 3.34.1 bundles) and are vendored anyway: they are the build's. The CLI
  selects the assets a report needs (allure3#1219) because it knows the
  report; Testorama serves arbitrary testruns and cannot.
- **Vendored:** 2026-12-16, with the commands at the end of this record.

The 3.34.1 build has no stylesheet files and no font files: its CSS is
injected at run time by webpack's style-loader (appended to `<head>`), and
its faces are base64 data URIs inside `app-*.js`. Its `manifest.json` has no
`main.css` key.

## Identity (the registry, the tree, the upstream)

| what | value |
|---|---|
| registry tarball | <https://registry.npmjs.org/@allurereport/plugin-awesome/-/plugin-awesome-3.34.1.tgz> |
| `dist.integrity` (sha512) | `sha512-PjLKyZkLdQDzkZikATcnFRfdUoUCeTXlilMHSqwWnNkvGBleiGPyz1z7EcFlbdNu2uxmgxpzf/xpz89urFZEMw==` |
| `dist.shasum` (sha1) | `623ebda41ff3ff200c151c7fef0ae042738ef4b6` |
| sha256 of `dist/static/report.tar` | `7b5fc02c5cd6057a63d82e2febc227710e84c52b5a86caf2074f55f88dadaa9a` (8,287,744 bytes) |
| build files | 116 |
| byte total | 8,198,023 (7.82 MiB) |
| entry bundle (`manifest.json`'s `main.js`) | `app-6b18034d27687d2999a4.js` |
| sha256 of the entry bundle | `0c8e136516a4231bb4eb3e50ad7441dc85da8108080dac1297e6629921730623` |
| upstream tag / commit | `v3.34.1` / `9e28273` (<https://github.com/allure-framework/allure3/tree/v3.34.1>) |

npm tarballs are immutable per version: the sha512 is what a re-fetch is
checked against; the tar's sha256 ties the commit and the registry together.
The file count, the byte total and the entry bundle's sha256 are recomputed
from the embedded tree by the licence gate's first pin
(`internal/reports/vendor_licenses.yml`, `TestVendoredTreeIdentityMatchesInventory`).

The release's own notice files — webpack's bundler-attributed headers, not
licence texts — by name with each one's sha256:

| file | sha256 |
|---|---|
| `app-6b18034d27687d2999a4.js.LICENSE.txt` | `f9381848edd4142f69f3026e0c652fd34e8fdf76f73b39f88a94a6f1fd28fbf3` |
| `3667-d4a4f9993926a473e018.js.LICENSE.txt` | `0de1fa0fb451f45b00d428618372f96a085f2d58de018da68e127d918c10c325` |
| `5851-0af3137b389a6c88dd8e.js.LICENSE.txt` | `038ff4874e618fd0b442678a65ec3eb65d447b3d53196d75233d5a7e2ca91a8e` |
| `8936-ba55b44c94cdcb9ed55e.js.LICENSE.txt` | `417e4d9cd1c713dd76240fbcae19324fafce38cf4a98a6fa78ce59c19fe6d1f9` |
| `attachment-markdown-db5aadd587f451fc3f42.js.LICENSE.txt` | `a7dcdaabaaba825d1c95a2ba8806174efbe4ab0fb309e6ccbfdca5a7c83a7c5b` |

**The build is not reproducible from source by us: the published artefact
is the source of truth — its identity the registry integrity, the commit
the durable copy.** The library versions the build embeds are read from the
upstream tag's lockfile (`packages/web-awesome/package.json` and the root
`yarn.lock` at `v3.34.1`), the tar carrying no dependency metadata; they
live in the licence inventory, not here by hand.

## The shell

The shell `index.html` is NOT vendored: the Allure 3 CLI writes it at report
generation time with `window.allureReportOptions` injected. Testorama
synthesizes the same shell per test run (`internal/reports/shell.go`), and
since 3.34.1 it mirrors the release's own CLI shell byte for byte — the
template of `@allurereport/plugin-awesome@3.34.1`'s `dist/generators.js`
over `@allurereport/core-api@3.34.1`'s `static.js` — with exactly six
recorded deviations and no others (`TestShellMirrorsReference` compares ours
with the reference report's `index.html`):

1. **D1 — no analytics.** The CLI template appends a `googletagmanager.com`
   gtag loader (`G-LNDJ3J7WT0`) plus a `google-analytics.com` collect
   config. A self-hosted viewer must not phone home, so the synthesized
   shell omits every analytics tag.
2. **D2 — `brand.css`** is linked in the head (Testorama brand palette
   slots + the unified type stack, per `DESIGN.md`), served from the
   `reports` package's embedded assets, in the release's own stylesheet-link
   form.
3. **D3 — the per-request CSP nonce** on every inline script (four of them:
   the options object, the base-URL script, the start-up guard, the
   data-ready line).
4. **D4 — the `window.allure` shim is omitted.** No viewer bundle reads it
   (zero references in the 3.16.0 and the 3.34.1 bundles alike; the viewer
   reads `allureReportData` in single-file mode only).
5. **D5 — a reduced-motion guard on the loader's spinner.** The release's
   loader styles carry none; hard rule 8 binds the shell we serve. Three
   lines of ours inside the style element; the vendored bytes are untouched.
6. **D6 — the start-up guard `fix-awesome-trace-popup` landed** in the boot
   slot before the bundle (a `window.open` wrapper by which the embedded
   report opens no popup), read as found and moved not one byte.

The loader's pixels are the release's (its logo, its `role="status"` /
`aria-live="polite"` markup, its dark-mode block) and move with the
re-vendor; the id `allure-app-loader` is load-bearing (the app lifts the
loader by it once its layout mounts).

## Licence

The release is Apache-2.0 (Qameta Software). Its five `*.LICENSE.txt` files
above are the bundler's attributed notices for six libraries (DOMPurify,
regenerator-runtime, filesize, Sortable, Prism, markdown-it) — headers, not
licence texts. The Mermaid feature's chunks embed libraries the release
ships no notice for (elkjs under `EPL-2.0 OR GPL-3.0-or-later`, mermaid,
cytoscape, dagre, KaTeX, langium, chevrotain and the rest of the tag's
closure), which neither licence gate saw before 3.34.1.

**The inventory is the source, not the notice.** Every embedded library is
a row of the checked-in inventory `internal/reports/vendor_licenses.yml`
(this file stays the one file of ours in this directory); the table below
and the notice the binary serves on every viewer mount (`NOTICE` beside
`brand.css`, written by the offline export too) are GENERATED from it —
never typed. elkjs is written under the EPL-2.0 arm of the owner's ruling of
2026-12-16, distributed unmodified, its source named in its row.

<!-- licence-table:begin -->
_This table is generated from `internal/reports/vendor_licenses.yml` — the
inventory's rows land with task 7.1 of `update-vendored-allure-report` and
the generator (task 7.2) writes this block; nothing here is typed by hand._
<!-- licence-table:end -->

## Upgrade checklist

Re-vendoring is a deliberate, tested step. The version lives in ONE place
(`VendoredVersion` in `internal/reports/vendor.go`), echoed by this record,
the recorded fetch contract and the shell's `allureReportOptions.allureVersion`;
a re-vendor moves all four together (P1).

1. **Pick the release by the rule:** the Allure Report release that ships
   the app's `@allurereport/web-components` version (`web/package.json`). A
   components update landed without the re-vendor reds
   `TestVendoredVersionIsTheAppsComponentsVersion`.
2. **Fetch and verify:** `npm pack @allurereport/plugin-awesome@<new>` (or
   the registry tarball), its sha512 and sha1 checked against the registry
   document's `dist.integrity` and `dist.shasum`. Extract
   `dist/static/report.tar` FLAT into this directory, replacing every build
   file — whole, never pruned; nothing of the build edited, reformatted or
   renamed. Re-record this file's Identity section (the tar's sha256, the
   file count, the byte total, the entry bundle's sha256, the notice files).
3. **The matching CLI — never an older one:** regenerate the reference
   report over the frozen corpus
   (`npx -y allure@<new> generate internal/reports/testdata/conformance/allure-pytest -o <scratch>`,
   in a directory that is not a git repository — the CLI writes a `git` key
   into the options inside one) and commit it in place of the old one, with
   its `index.html` (the shell mirror's reference) and its `PROVENANCE.md`.
   `TestShellMirrorsReference` reds on any fragment that changed and was not
   re-copied.
4. **The shell fragments:** copy `@allurereport/core-api@<new>`'s
   `static.js` — the loader markup, its styles and logo, the favicon data
   URI, the base-URL script's text, the tag builders — and the template's
   whitespace (the first head tag indented, the rest joined by newlines) into
   `internal/reports/shell.go`. Keep the six deviations: D3 the nonce on
   every inline script, D5 the reduced-motion guard and D6 the landed
   start-up guard byte for byte (its body is `fix-awesome-trace-popup`'s).
5. **`ShellAssets`:** `main.js` required, `main.css` optional — the
   packaging is the release's to change (3.34.1 carries no stylesheet file).
   The CSP's `font-src` admits `data:` (the build's faces are data URIs);
   nothing else widens — scripts stay `'self'` plus the nonce.
6. **Re-record the fetch contract:** serve a real report generated with the
   matching `allure@<new>` CLI from the fixture results
   (`internal/ingest/testdata/allure2`) beside the NEW vendored build, and
   headless-drive it: overview, tree expand, result detail (latest and
   retry), history and attachments tabs, previews, search, graphs, timeline,
   categories, the quality gate, global attachments and errors, the
   resolutions tab, and two testruns' mounts side by side — recording every
   fetched path. Normalize the run-specific segments
   (`data/test-results/<id>.json`, `data/test-env-groups/<id>.json`,
   `data/attachments/<id>`) and write the set to
   `internal/reports/testdata/golden-fetch-paths.json` with `vendored_version`
   and a refreshed `method`. Same-origin only: a recording that names any
   other path, or bytes that name a host the fixture does not record, reds
   the contract test.
7. **Close every gap the release opened in the data contract:** the
   conformance test compares ours with the reference key by key
   (`assertKeyCoverage`); a reference key ours lacks, or a shared counter,
   flag or hash that drifted, is closed in `internal/reports/synthesize.go`
   or listed in `conformanceDeviations` / `conformanceLacking` /
   `conformanceDiffers` with its reason — never silently.
8. **Re-check the brand binding:** the viewer injects its styles at run
   time, AFTER `brand.css`; the mirror in `internal/reports/assets/brand.css`
   wins by SPECIFICITY (every rule that meets a package rule at equal
   specificity selects one step above it; the unraised rules are a recorded
   list — the enumeration cell under `web/tests`). The browser cell reads
   the computed values on the standalone mount, both themes.
9. **The inventory's three pins:** re-make
   `internal/reports/vendor_licenses.yml` (the tree's identity, one row per
   embedded library with its presence marker), regenerate this file's
   licence table and the served notice, add the licence texts the notice
   needs under `licenses/`, and run `just security licenses`: the tree's
   identity, every row's presence marker and the copyleft family strings
   against the inventory.
10. **The oracle-side parity specs and the rigs:** `runGlobalsParity`,
    `donutParity` and `reportBackNavigation` re-pin to the new bundle's
    anatomy with their facts unchanged (a fact the oracle moved becomes a
    ruling in the change's design, never only a test header); the capture
    rigs re-capture the viewer's pixels as "the oracle moved" — every one of
    OUR baselines stays byte-identical.

## The commands (this re-vendor, 2026-12-16)

```sh
curl -sSO https://registry.npmjs.org/@allurereport/plugin-awesome/-/plugin-awesome-3.34.1.tgz
# integrity against the registry document: dist.integrity (sha512), dist.shasum (sha1)
tar -xf plugin-awesome-3.34.1.tgz                      # → package/
find internal/reports/vendor/awesome -maxdepth 1 -type f ! -name VENDORED.md -delete
tar -xf package/dist/static/report.tar -C internal/reports/vendor/awesome
npx -y allure@3.34.1 generate internal/reports/testdata/conformance/allure-pytest -o <scratch>
```

The previous record: `@allurereport/web-awesome` 3.16.0, `dist/multi`,
vendored 2026-10-31 (33 build files, 2.34 MiB; the reference report
`allure@3.16.0`'s).
