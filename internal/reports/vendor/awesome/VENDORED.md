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
over `@allurereport/core-api@3.34.1`'s `static.js` — with exactly eight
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
3. **D3 — the per-request CSP nonce** on every inline script (six of them:
   the options object, the base-URL script, the start-up guard, the trace
   notice, the attachment fetch guard, the data-ready line).
4. **D4 — the `window.allure` shim is omitted.** No viewer bundle reads it
   (zero references in the 3.16.0 and the 3.34.1 bundles alike; the viewer
   reads `allureReportData` in single-file mode only).
5. **D5 — a reduced-motion guard on the loader's spinner.** The release's
   loader styles carry none; hard rule 8 binds the shell we serve. Three
   lines of ours inside the style element; the vendored bytes are untouched.
6. **D6 — the start-up guard `fix-awesome-trace-popup` landed** in the boot
   slot before the bundle (a `window.open` and `document.open` wrapper by
   which the embedded report opens no popup), hardened by
   `fix-popup-guard-hardening`: the host compared after normalization (its
   case folded, its trailing dots and percent-encoded dots stripped), the
   destination's string value taken once, `document.open` read by argument
   count (three or more: the window-open form). The wrapper is ours, never
   the release's: read as found and stripped whole.
7. **D7 — the trace notice beside the guard** (`add-trace-blocked-notice`),
   three parts of ours: a style element after the loader's in the head; a
   closed `<dialog>` (a modal alertdialog) and its script in the boot slot
   right after the guard's script and before the bundle's tags. The viewer's
   trace action, refused by D6, shows a popup-blocked dialog of its own whose
   advice ("Allow popups and retry") can never succeed under the guard; the
   notice replaces it: the trace stays on the instance, the way out (download
   the attachment, open it with Playwright's trace viewer locally) and the
   row's own download as its primary button. The script reads the package's
   own test ids (`attachment-modal`, `pw-trace-popup-blocked`,
   `attachment-download-button`, `test-result-attachment` — pinned in the
   entry bundle as `TestShellTraceNoticeHooks`), never its CSS-module class
   names, and the vendored bytes are untouched: it hides the vendored overlay
   while the notice shows and closes the vendored modal through the viewer's
   own backdrop-tap handler. The script carries the nonce (D3: one of the
   six) and
   names neither `window.open` nor the host, so the mirror's D6 predicate
   finds the guard alone; every `--tor-*` line of its style is a synced copy
   of `web/src/styles/tokens.css` (`TestShellNoticeTokensSync`). THE SHIELD
   (`fix-notice-state-keyboard-shield`): while the notice is open, in any of
   its states and through its fade, the script stops every `keydown` on the
   window before the viewer's document listeners, preventing no default, so
   no shortcut acts behind the notice and Escape over the viewer's own modal
   closes the notice alone (`TestShellNoticeKeyboardShield`). The why is the
   viewer's own rule: it switches its shortcuts off while its own attachment
   modal is open, and it cannot know our dialog. Part of D7, not a deviation
   of its own. Ours and never the release's: read as found and stripped whole.
8. **D8 — the attachment fetch guard after the notice's script**
   (`fix-embedded-report-download-window`), the shell's own `window.fetch`
   wrapper: the vendored download reads no status and would save an error
   answer's body (a 404's JSON) as the attachment's file, silently — reachable
   by a reader's ordinary press while an attachment removed from the storage
   behind the ledger's back is still listed present (the lazy law). The guard
   refuses an answer that is not ok on the mount's attachment path (a
   same-origin `http(s)` URL whose pathname ends in
   `/data/attachments/<one segment>`, the query not read), tells the trace
   notice by `tor:attachment-refused` (the notice's refused state, D7's dialog
   in a new state) and rejects with a marked error the shell consumes
   itself; an ok answer passes untouched and no server byte moves. The script
   carries the nonce (D3: one of the six) and names neither `window.open`
   nor the host nor the notice's marker, so the mirror's D6 and D7 predicates
   find their scripts alone; the mirror strips it by its own marker
   (`tor-attachment-fetch-guard`, `TestShellMirrorsReference`'s D8 strip;
   `TestShellAttachmentFetchGuard` reads its law strings). Ours and never the
   release's: read as found and stripped whole.

The loader's pixels are the release's (its logo, its `role="status"` /
`aria-live="polite"` markup, its dark-mode block) and move with the
re-vendor; the id `allure-app-loader` is load-bearing (the app lifts the
loader by it once its layout mounts).

## Licence

The release is Apache-2.0 (Qameta Software). Its five `*.LICENSE.txt` files
above are the bundler's attributed notices for six libraries (DOMPurify,
regenerator-runtime, filesize, Sortable, Prism, markdown-it) — headers, not
licence texts. The Mermaid feature's chunks embed libraries the release
ships no notice for (elkjs 0.9.3 — declared `EPL-2.0`; the elkjs project
dual-licenses `EPL-2.0 OR GPL-3.0-or-later`, its later releases stating the
second arm — mermaid, cytoscape, dagre, KaTeX, langium, chevrotain and the
rest of the tag's closure), which neither licence gate saw before 3.34.1.

**The inventory is the source, not the notice.** Every embedded library is
a row of the checked-in inventory `internal/reports/vendor_licenses.yml`
(this file stays the one file of ours in this directory); the table below
and the notice the binary serves on every viewer mount beside `brand.css`
(`third-party-notices.txt`, written by the offline export too) are
GENERATED from it by `go generate ./internal/reports` — never typed. elkjs
is written under the EPL-2.0 arm of the owner's ruling of 2026-12-16,
distributed unmodified, its source named in its row.

<!-- licence-table:begin -->
Generated by `go generate ./internal/reports` (internal/reports/genvendor) from
`internal/reports/vendor_licenses.yml` — 128 libraries embedded in the vendored
bytes, one row each; never typed here. The served notice
(`assets/third-party-notices.txt`) carries each row's full licence text.

| library | version | licence | copyright | source | presence |
|---|---|---|---|---|---|
| @braintree/sanitize-url | 7.1.2 | MIT | Copyright (c) 2017 Braintree | npm @braintree/sanitize-url@7.1.2 (https://registry.npmjs.org/@braintree/sanitize-url/-/sanitize-url-7.1.2.tgz); https://github.com/braintree/sanitize-url.git | marker `whitespaceEscapeCharsRegex` |
| @chevrotain/cst-dts-gen | 13.2.0 | Apache-2.0 | none stated (the package's licence file is the Apache-2.0 text and carries no copyright line) | npm @chevrotain/cst-dts-gen@13.2.0 (https://registry.npmjs.org/@chevrotain/cst-dts-gen/-/cst-dts-gen-13.2.0.tgz); https://github.com/Chevrotain/chevrotain.git | marker `referencedRule` |
| @chevrotain/gast | 13.2.0 | Apache-2.0 | none stated (the package's licence file is the Apache-2.0 text and carries no copyright line) | npm @chevrotain/gast@13.2.0 (https://registry.npmjs.org/@chevrotain/gast/-/gast-13.2.0.tgz); https://github.com/Chevrotain/chevrotain.git | marker `visitRepetitionMandatoryWithSeparator` |
| @chevrotain/regexp-to-ast | 13.2.0 | Apache-2.0 | none stated (the package's licence file is the Apache-2.0 text and carries no copyright line) | npm @chevrotain/regexp-to-ast@13.2.0 (https://registry.npmjs.org/@chevrotain/regexp-to-ast/-/regexp-to-ast-13.2.0.tgz); https://github.com/Chevrotain/chevrotain.git | marker `regExpUnicodeEscapeSequenceAtom` |
| @chevrotain/utils | 13.2.0 | Apache-2.0 | none stated (the package's licence file is the Apache-2.0 text and carries no copyright line; author per the package metadata: Shahar Soel) | npm @chevrotain/utils@13.2.0 (https://registry.npmjs.org/@chevrotain/utils/-/utils-13.2.0.tgz); https://github.com/Chevrotain/chevrotain.git | through `chevrotain@13.2.0` |
| @floating-ui/core | 1.8.0 | MIT | Copyright (c) 2021-present Floating UI contributors | npm @floating-ui/core@1.8.0 (https://registry.npmjs.org/@floating-ui/core/-/core-1.8.0.tgz); https://github.com/floating-ui/floating-ui.git | marker `clippingAncestors` |
| @floating-ui/dom | 1.8.0 | MIT | Copyright (c) 2021-present Floating UI contributors | npm @floating-ui/dom@1.8.0 (https://registry.npmjs.org/@floating-ui/dom/-/dom-1.8.0.tgz); https://github.com/floating-ui/floating-ui.git | marker `stable both-edges` |
| @floating-ui/utils | 0.2.12 | MIT | Copyright (c) 2021-present Floating UI contributors | npm @floating-ui/utils@0.2.12 (https://registry.npmjs.org/@floating-ui/utils/-/utils-0.2.12.tgz); https://github.com/floating-ui/floating-ui.git | marker `:popover-open` |
| @iconify/utils | 3.1.7 | MIT | Copyright (c) 2021-PRESENT Vjacheslav Trushkin | npm @iconify/utils@3.1.7 (https://registry.npmjs.org/@iconify/utils/-/utils-3.1.7.tgz); https://github.com/iconify/iconify.git | marker `Invalid icon name: ` |
| @marcbachmann/cel-js | 8.0.0 | MIT | Copyright (c) 2025 Marc Bachmann | npm @marcbachmann/cel-js@8.0.0 (https://registry.npmjs.org/@marcbachmann/cel-js/-/cel-js-8.0.0.tgz); https://github.com/marcbachmann/cel-js.git | marker ` already registered` |
| @mermaid-js/parser | 2.0.1 | MIT | Copyright (c) 2023 Yokozuna59 | npm @mermaid-js/parser@2.0.1 (https://registry.npmjs.org/@mermaid-js/parser/-/parser-2.0.1.tgz); https://github.com/mermaid-js/mermaid.git | marker `LangiumDocumentFactory` |
| @nivo/annotations | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/annotations@0.99.0 (https://registry.npmjs.org/@nivo/annotations/-/annotations-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `note is invalid for canvas implementation` |
| @nivo/arcs | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/arcs@0.99.0 (https://registry.npmjs.org/@nivo/arcs/-/arcs-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `interpolateTextPosition` |
| @nivo/axes | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/axes@0.99.0 (https://registry.npmjs.org/@nivo/axes/-/axes-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `truncateTickAt` |
| @nivo/bar | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/bar@0.99.0 (https://registry.npmjs.org/@nivo/bar/-/bar-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `barAriaDescribedBy` |
| @nivo/canvas | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/canvas@0.99.0 (https://registry.npmjs.org/@nivo/canvas/-/canvas-0.99.0.tgz); https://github.com/plouc/nivo.git | through `@nivo/bar@0.99.0` |
| @nivo/colors | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/colors@0.99.0 (https://registry.npmjs.org/@nivo/colors/-/colors-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `, must be between 3~11` |
| @nivo/core | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/core@0.99.0 (https://registry.npmjs.org/@nivo/core/-/core-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `ResponsiveWrapper` |
| @nivo/funnel | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/funnel@0.99.0 (https://registry.npmjs.org/@nivo/funnel/-/funnel-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `enableBeforeSeparators` |
| @nivo/heatmap | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/heatmap@0.99.0 (https://registry.npmjs.org/@nivo/heatmap/-/heatmap-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `,legends:[],annotations:[],isInteractive:!0,hoverT` |
| @nivo/legends | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/legends@0.99.0 (https://registry.npmjs.org/@nivo/legends/-/legends-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `ContinuousColorsLegendSvgGradient` |
| @nivo/line | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/line@0.99.0 (https://registry.npmjs.org/@nivo/line/-/line-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `data.yFormatted` |
| @nivo/pie | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/pie@0.99.0 (https://registry.npmjs.org/@nivo/pie/-/pie-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `arcLinkLabelsStraightLength` |
| @nivo/scales | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/scales@0.99.0 (https://registry.npmjs.org/@nivo/scales/-/scales-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `Invalid tickValues: ` |
| @nivo/text | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/text@0.99.0 (https://registry.npmjs.org/@nivo/text/-/text-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `outlineOpacity` |
| @nivo/theming | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/theming@0.99.0 (https://registry.npmjs.org/@nivo/theming/-/theming-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `Unable to find the theme, did you forget to wrap y` |
| @nivo/tooltip | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/tooltip@0.99.0 (https://registry.npmjs.org/@nivo/tooltip/-/tooltip-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `useTooltipState must be used within a TooltipProvider` |
| @nivo/treemap | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/treemap@0.99.0 (https://registry.npmjs.org/@nivo/treemap/-/treemap-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `parentLabelTextColor` |
| @nivo/voronoi | 0.99.0 | MIT | Copyright (c) Raphaël Benitte | npm @nivo/voronoi@0.99.0 (https://registry.npmjs.org/@nivo/voronoi/-/voronoi-0.99.0.tgz); https://github.com/plouc/nivo.git | marker `enableTouchCrosshair` |
| @preact/compat | 18.3.1 | MIT | Copyright (c) 2019-present Preact Team | npm @preact/compat@18.3.1 (https://registry.npmjs.org/@preact/compat/-/compat-18.3.1.tgz); https://github.com/preactjs/compat-alias-package.git | through `@allurereport/web-components@3.34.1` |
| @preact/signals | 2.6.1 | MIT | Copyright (c) 2022-present Preact Team | npm @preact/signals@2.6.1 (https://registry.npmjs.org/@preact/signals/-/signals-2.6.1.tgz); https://github.com/preactjs/signals.git | marker `ReactiveTextNode` |
| @preact/signals-core | 1.12.2 | MIT | Copyright (c) 2022-present Preact Team | npm @preact/signals-core@1.12.2 (https://registry.npmjs.org/@preact/signals-core/-/signals-core-1.12.2.tgz); https://github.com/preactjs/signals.git | marker `Out-of-order effect` |
| @react-spring/animated | 10.0.3 | MIT | Copyright (c) 2018-present Paul Henschel, react-spring, all contributors | npm @react-spring/animated@10.0.3 (https://registry.npmjs.org/@react-spring/animated/-/animated-10.0.3.tgz); https://github.com/pmndrs/react-spring.git | marker `AnimatedComponent` |
| @react-spring/core | 10.0.3 | MIT | Copyright (c) 2018-present Paul Henschel, react-spring, all contributors | npm @react-spring/core@10.0.3 (https://registry.npmjs.org/@react-spring/core/-/core-10.0.3.tgz); https://github.com/pmndrs/react-spring.git | marker ` object that is frozen. Did you forget to pass` |
| @react-spring/rafz | 10.0.3 | MIT | Copyright (c) 2018-present Paul Henschel, react-spring, all contributors | npm @react-spring/rafz@10.0.3 (https://registry.npmjs.org/@react-spring/rafz/-/rafz-10.0.3.tgz); https://github.com/pmndrs/react-spring.git | marker `rafz` |
| @react-spring/shared | 10.0.3 | MIT | Copyright (c) 2018-present Paul Henschel, react-spring, all contributors | npm @react-spring/shared@10.0.3 (https://registry.npmjs.org/@react-spring/shared/-/shared-10.0.3.tgz); https://github.com/pmndrs/react-spring.git | marker `FluidValue.observers` |
| @react-spring/web | 10.0.3 | MIT | Copyright (c) 2018-present Paul Henschel, react-spring, all contributors | npm @react-spring/web@10.0.3 (https://registry.npmjs.org/@react-spring/web/-/web-10.0.3.tgz); https://github.com/pmndrs/react-spring.git | marker `createStringInterpolator` |
| @upsetjs/venn.js | 2.0.0 | MIT | Copyright (c) 2013 Ben Frederickson | npm @upsetjs/venn.js@2.0.0 (https://registry.npmjs.org/@upsetjs/venn.js/-/venn.js-2.0.0.tgz); https://github.com/upsetjs/venn.js.git | marker `Initial bisect points must have opposite signs` |
| Bezier curve function generator (a snippet) | a snippet inside @allurereport/web-components@3.34.1's own source | MIT | Copyright Gaetan Renaudeau (the release's notice header) | a snippet copied into allure3's web-components (https://github.com/allure-framework/allure3 at v3.34.1) | the release's notice header (`8936-ba55b44c94cdcb9ed55e.js.LICENSE.txt`) |
| JetBrains Mono VF (JetBrainsMonoVF) | 2.304 | OFL-1.1 | Copyright 2020 The JetBrains Mono Project Authors (https://github.com/JetBrains/JetBrainsMono) (the font's own name table) | the font files @allurereport/web-components@3.34.1 ships (dist/fonts/JetBrainsMono_vf.woff2 and .woff), embedded in app-6b18034d27687d2999a4.js as data: URIs, byte-equal to those files | marker `JetBrainsMonoVF` |
| PT Root UI VF (PTRootUIWebVF) | 2.001G | OFL-1.1 | Copyright © 2018 ParaType Inc., ParaType Ltd. All rights reserved. (the font's own name table) | the font files @allurereport/web-components@3.34.1 ships (dist/fonts/pt-root-ui_vf.woff2 and .woff; ParaType Ltd: https://www.paratype.ru), embedded in app-6b18034d27687d2999a4.js as data: URIs, byte-equal to those files | marker `PTRootUIWebVF` |
| Promises/A+ 1.1.1 thenable (a snippet) | a snippet inside @allurereport/web-components@3.34.1's own source | MIT | Copyright (c) 2013-2014 Ralf S. Engelschall (the release's notice header) | a snippet copied into allure3's web-components (https://github.com/allure-framework/allure3 at v3.34.1); the promise polyfill: https://github.com/then/promise | the release's notice header (`8936-ba55b44c94cdcb9ed55e.js.LICENSE.txt`) |
| Runge-Kutta spring physics function generator (a snippet) | a snippet inside @allurereport/web-components@3.34.1's own source | MIT | Copyright Koen Bok, Framer.js (the release's notice header) | a snippet adapted from Framer.js (https://github.com/framer/framer) into allure3's web-components (https://github.com/allure-framework/allure3 at v3.34.1) | the release's notice header (`8936-ba55b44c94cdcb9ed55e.js.LICENSE.txt`) |
| ansi-to-html | 0.7.2 | MIT | Copyright (c) 2012 Rob Burns | npm ansi-to-html@0.7.2 (https://registry.npmjs.org/ansi-to-html/-/ansi-to-html-0.7.2.tgz); https://github.com/rburns/ansi-to-html.git | marker `xterm256Background` |
| chevrotain | 13.2.0 | Apache-2.0 | none stated (the package's licence file is the Apache-2.0 text and carries no copyright line; author per the package metadata: Shahar Soel) | npm chevrotain@13.2.0 (https://registry.npmjs.org/chevrotain/-/chevrotain-13.2.0.tgz); https://github.com/Chevrotain/chevrotain.git | marker `Make sure that all grammar rule definitions are done before ` |
| clsx | 2.1.1 | MIT | Copyright (c) Luke Edwards <luke.edwards05@gmail.com> (lukeed.com) | npm clsx@2.1.1 (https://registry.npmjs.org/clsx/-/clsx-2.1.1.tgz); https://github.com/lukeed/clsx.git | through `@allurereport/web-components@3.34.1` |
| cose-base | 1.0.3 | MIT | Copyright (c) 2019 - present, iVis@Bilkent. | npm cose-base@1.0.3 (https://registry.npmjs.org/cose-base/-/cose-base-1.0.3.tgz); https://github.com/iVis-at-Bilkent/cose-base.git | marker `calculateNodesToApplyGravitationTo` |
| cose-base | 2.2.0 | MIT | Copyright (c) 2019 - present, iVis@Bilkent. | npm cose-base@2.2.0 (https://registry.npmjs.org/cose-base/-/cose-base-2.2.0.tgz); https://github.com/iVis-at-Bilkent/cose-base.git | marker `nodeToRelativeConstraintMapHorizontal` |
| cytoscape | 3.34.3 | MIT | Copyright (c) 2016-2026, The Cytoscape Consortium. | npm cytoscape@3.34.3 (https://registry.npmjs.org/cytoscape/-/cytoscape-3.34.3.tgz); https://github.com/cytoscape/cytoscape.js.git | marker `A Cytoscape container has style position:static` |
| cytoscape-cose-bilkent | 4.1.0 | MIT | Copyright (c) 2016-2018, The Cytoscape Consortium. | npm cytoscape-cose-bilkent@4.1.0 (https://registry.npmjs.org/cytoscape-cose-bilkent/-/cytoscape-cose-bilkent-4.1.0.tgz); https://github.com/cytoscape/cytoscape.js-cose-bilkent.git | marker `PER_LEVEL_IDEAL_EDGE_LENGTH_FACTOR` |
| cytoscape-fcose | 2.2.0 | MIT | Copyright (c) 2018 - present, iVis-at-Bilkent. | npm cytoscape-fcose@2.2.0 (https://registry.npmjs.org/cytoscape-fcose/-/cytoscape-fcose-2.2.0.tgz); https://github.com/iVis-at-Bilkent/cytoscape.js-fcose.git | marker `gravityRangeCompound` |
| d3 | 7.9.0 | ISC | Copyright 2010-2023 Mike Bostock | npm d3@7.9.0 (https://registry.npmjs.org/d3/-/d3-7.9.0.tgz); https://github.com/d3/d3.git | through `d3-selection@3.0.0` |
| d3-array | 2.12.1 | BSD-3-Clause | Copyright 2010-2020 Mike Bostock | npm d3-array@2.12.1 (https://registry.npmjs.org/d3-array/-/d3-array-2.12.1.tgz); https://github.com/d3/d3-array.git | through `d3-sankey@0.12.3` |
| d3-array | 3.2.4 | ISC | Copyright 2010-2023 Mike Bostock | npm d3-array@3.2.4 (https://registry.npmjs.org/d3-array/-/d3-array-3.2.4.tgz); https://github.com/d3/d3-array.git | through `d3-scale@4.0.2` |
| d3-axis | 3.0.0 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-axis@3.0.0 (https://registry.npmjs.org/d3-axis/-/d3-axis-3.0.0.tgz); https://github.com/d3/d3-axis.git | marker `tickSizeInner` |
| d3-brush | 3.0.0 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-brush@3.0.0 (https://registry.npmjs.org/d3-brush/-/d3-brush-3.0.0.tgz); https://github.com/d3/d3-brush.git | marker `handleSize` |
| d3-collection | 1.0.7 | BSD-3-Clause | Copyright 2010-2016, Mike Bostock | npm d3-collection@1.0.7 (https://registry.npmjs.org/d3-collection/-/d3-collection-1.0.7.tgz); https://github.com/d3/d3-collection.git | through `d3-tip@0.9.1` |
| d3-color | 3.1.0 | ISC | Copyright 2010-2022 Mike Bostock | npm d3-color@3.1.0 (https://registry.npmjs.org/d3-color/-/d3-color-3.1.0.tgz); https://github.com/d3/d3-color.git | marker `cubehelix` |
| d3-delaunay | 6.0.4 | ISC | Copyright 2018-2021 Observable, Inc. | npm d3-delaunay@6.0.4 (https://registry.npmjs.org/d3-delaunay/-/d3-delaunay-6.0.4.tgz); https://github.com/d3/d3-delaunay.git | marker `voronoi` |
| d3-dispatch | 3.0.1 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-dispatch@3.0.1 (https://registry.npmjs.org/d3-dispatch/-/d3-dispatch-3.0.1.tgz); https://github.com/d3/d3-dispatch.git | through `d3-zoom@3.0.0` |
| d3-drag | 3.0.0 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-drag@3.0.0 (https://registry.npmjs.org/d3-drag/-/d3-drag-3.0.0.tgz); https://github.com/d3/d3-drag.git | through `d3-zoom@3.0.0` |
| d3-ease | 3.0.1 | BSD-3-Clause | Copyright 2010-2021 Mike Bostock | npm d3-ease@3.0.1 (https://registry.npmjs.org/d3-ease/-/d3-ease-3.0.1.tgz); https://github.com/d3/d3-ease.git | through `d3-transition@3.0.1` |
| d3-format | 1.4.5 | BSD-3-Clause | Copyright 2010-2015 Mike Bostock | npm d3-format@1.4.5 (https://registry.npmjs.org/d3-format/-/d3-format-1.4.5.tgz); https://github.com/d3/d3-format.git | through `d3-sankey@0.12.3` |
| d3-format | 3.1.2 | ISC | Copyright 2010-2026 Mike Bostock | npm d3-format@3.1.2 (https://registry.npmjs.org/d3-format/-/d3-format-3.1.2.tgz); https://github.com/d3/d3-format.git | marker `formatPrefix` |
| d3-hierarchy | 3.1.2 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-hierarchy@3.1.2 (https://registry.npmjs.org/d3-hierarchy/-/d3-hierarchy-3.1.2.tgz); https://github.com/d3/d3-hierarchy.git | through `@nivo/treemap@0.99.0` |
| d3-interpolate | 3.0.1 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-interpolate@3.0.1 (https://registry.npmjs.org/d3-interpolate/-/d3-interpolate-3.0.1.tgz); https://github.com/d3/d3-interpolate.git | through `d3-scale@4.0.2` |
| d3-path | 1.0.9 | BSD-3-Clause | Copyright 2015-2016 Mike Bostock | npm d3-path@1.0.9 (https://registry.npmjs.org/d3-path/-/d3-path-1.0.9.tgz); https://github.com/d3/d3-path.git | through `d3-shape@1.3.7` |
| d3-path | 3.1.0 | ISC | Copyright 2015-2022 Mike Bostock | npm d3-path@3.1.0 (https://registry.npmjs.org/d3-path/-/d3-path-3.1.0.tgz); https://github.com/d3/d3-path.git | through `d3-shape@3.2.0` |
| d3-sankey | 0.12.3 | BSD-3-Clause | Copyright 2015, Mike Bostock | npm d3-sankey@0.12.3 (https://registry.npmjs.org/d3-sankey/-/d3-sankey-0.12.3.tgz); https://github.com/d3/d3-sankey.git | marker `circular link` |
| d3-scale | 4.0.2 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-scale@4.0.2 (https://registry.npmjs.org/d3-scale/-/d3-scale-4.0.2.tgz); https://github.com/d3/d3-scale.git | marker `paddingInner` |
| d3-selection | 1.4.2 | BSD-3-Clause | Copyright (c) 2010-2018, Michael Bostock | npm d3-selection@1.4.2 (https://registry.npmjs.org/d3-selection/-/d3-selection-1.4.2.tgz); https://github.com/d3/d3-selection.git | through `d3-tip@0.9.1` |
| d3-selection | 3.0.0 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-selection@3.0.0 (https://registry.npmjs.org/d3-selection/-/d3-selection-3.0.0.tgz); https://github.com/d3/d3-selection.git | marker `compareDocumentPosition` |
| d3-shape | 1.3.7 | BSD-3-Clause | Copyright 2010-2015 Mike Bostock | npm d3-shape@1.3.7 (https://registry.npmjs.org/d3-shape/-/d3-shape-1.3.7.tgz); https://github.com/d3/d3-shape.git | through `d3-sankey@0.12.3` |
| d3-shape | 3.2.0 | ISC | Copyright 2010-2022 Mike Bostock | npm d3-shape@3.2.0 (https://registry.npmjs.org/d3-shape/-/d3-shape-3.2.0.tgz); https://github.com/d3/d3-shape.git | marker `curveCatmullRomClosed` |
| d3-time | 1.1.0 | BSD-3-Clause | Copyright 2010-2016 Mike Bostock | npm d3-time@1.1.0 (https://registry.npmjs.org/d3-time/-/d3-time-1.1.0.tgz); https://github.com/d3/d3-time.git | through `d3-time-format@3.0.0` |
| d3-time | 2.1.1 | BSD-3-Clause | Copyright 2010-2016 Mike Bostock | npm d3-time@2.1.1 (https://registry.npmjs.org/d3-time/-/d3-time-2.1.1.tgz); https://github.com/d3/d3-time.git | through `d3-time-format@3.0.0` |
| d3-time | 3.1.0 | ISC | Copyright 2010-2022 Mike Bostock | npm d3-time@3.1.0 (https://registry.npmjs.org/d3-time/-/d3-time-3.1.0.tgz); https://github.com/d3/d3-time.git | through `d3-time-format@4.1.0` |
| d3-time-format | 3.0.0 | BSD-3-Clause | Copyright 2010-2017 Mike Bostock | npm d3-time-format@3.0.0 (https://registry.npmjs.org/d3-time-format/-/d3-time-format-3.0.0.tgz); https://github.com/d3/d3-time-format.git | through `d3-sankey@0.12.3` |
| d3-time-format | 4.1.0 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-time-format@4.1.0 (https://registry.npmjs.org/d3-time-format/-/d3-time-format-4.1.0.tgz); https://github.com/d3/d3-time-format.git | marker `utcFormat` |
| d3-timer | 3.0.1 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-timer@3.0.1 (https://registry.npmjs.org/d3-timer/-/d3-timer-3.0.1.tgz); https://github.com/d3/d3-timer.git | through `d3-transition@3.0.1` |
| d3-tip | 0.9.1 | MIT | Copyright (c) 2013 Justin Palmer | npm d3-tip@0.9.1 (https://registry.npmjs.org/d3-tip/-/d3-tip-0.9.1.tgz); https://github.com/Caged/d3-tip.git | marker `matrixTransform` |
| d3-transition | 3.0.1 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-transition@3.0.1 (https://registry.npmjs.org/d3-transition/-/d3-transition-3.0.1.tgz); https://github.com/d3/d3-transition.git | through `d3-zoom@3.0.0` |
| d3-zoom | 3.0.0 | ISC | Copyright 2010-2021 Mike Bostock | npm d3-zoom@3.0.0 (https://registry.npmjs.org/d3-zoom/-/d3-zoom-3.0.0.tgz); https://github.com/d3/d3-zoom.git | marker `touchend.zoom touchcancel.zoom` |
| dagre | not stated by the carrier's bytes | MIT | Original dagre copyright: Copyright (c) 2012-2014 Chris Pettitt (the carrier's LICENSE.md) | dagre inside dagre-d3-es@7.0.14 (npm https://registry.npmjs.org/dagre-d3-es/-/dagre-d3-es-7.0.14.tgz; https://github.com/tbo47/dagre-es): its src/dagre is the dagre library's source; the dagre project: https://github.com/dagrejs/dagre | marker `dagre` |
| dagre-d3 | not stated by the carrier's bytes | MIT | Original dagre-d3 copyright: Copyright (c) 2013 Chris Pettitt (the carrier's LICENSE.md) | dagre-d3 inside dagre-d3-es@7.0.14 (the ES port of dagre-d3's renderer): https://github.com/dagrejs/dagre-d3 | marker `removeEdgeLabelProxies` |
| dagre-d3-es | 7.0.14 | MIT | copyright: Copyright (c) 2013 Chris Pettitt | npm dagre-d3-es@7.0.14 (https://registry.npmjs.org/dagre-d3-es/-/dagre-d3-es-7.0.14.tgz); https://github.com/tbo47/dagre-es.git | marker `removeEdgeLabelProxies` |
| dayjs | 1.11.23 | MIT | Copyright (c) 2018-present, iamkun | npm dayjs@1.11.23 (https://registry.npmjs.org/dayjs/-/dayjs-1.11.23.tgz); https://github.com/iamkun/dayjs.git | marker `isDayjs` |
| delaunator | 5.0.1 | ISC | Copyright (c) 2021, Mapbox | npm delaunator@5.0.1 (https://registry.npmjs.org/delaunator/-/delaunator-5.0.1.tgz); https://github.com/mapbox/delaunator.git | marker `trianglesLen` |
| diff | 8.0.3 | BSD-3-Clause | Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com> | npm diff@8.0.3 (https://registry.npmjs.org/diff/-/diff-8.0.3.tgz); https://github.com/kpdecker/jsdiff.git | marker `The segmenter passed must have a granularity of ` |
| dompurify | 3.5.0 | Apache-2.0 — dual-licensed (MPL-2.0 OR Apache-2.0) by its metadata; used under the Apache-2.0 arm — the permissive arm, this lane's reading, not an owner ruling | (c) Cure53 and other contributors (the release's notice header; the package's LICENSE is the Apache-2.0 text without a copyright line) | npm dompurify@3.5.0 (https://registry.npmjs.org/dompurify/-/dompurify-3.5.0.tgz); https://github.com/cure53/DOMPurify.git | marker `refusing to return it` |
| elkjs | 0.9.3 | EPL-2.0 — admitted under this arm by the owner's ruling of 2026-12-16, distributed unmodified | none stated (the package's licence file is the EPL-2.0 text and carries no copyright line; author per the package metadata: Ulf Rüegg) | npm elkjs@0.9.3 (https://registry.npmjs.org/elkjs/-/elkjs-0.9.3.tgz); https://github.com/kieler/elkjs.git | marker `org.eclipse.elk` |
| entities | 2.2.0 | BSD-2-Clause | Copyright (c) Felix Böhm | npm entities@2.2.0 (https://registry.npmjs.org/entities/-/entities-2.2.0.tgz); https://github.com/fb55/entities.git | marker `decodeHTML4Strict` |
| entities | 8.1.0 | BSD-2-Clause | Copyright (c) Felix Böhm | npm entities@8.1.0 (https://registry.npmjs.org/entities/-/entities-8.1.0.tgz); https://github.com/fb55/entities.git | marker `String.prototype.codePointAt` |
| filesize | 10.1.6 | BSD-3-Clause | Copyright (c) 2024, Jason Mulligan | npm filesize@10.1.6 (https://registry.npmjs.org/filesize/-/filesize-10.1.6.tgz); https://github.com/avoidwork/filesize.js.git | marker `Invalid rounding method` |
| graphlib | not stated by the carrier's bytes | MIT | Original graphlib copyright: Copyright (c) 2012-2014 Chris Pettitt (the carrier's LICENSE.md) | graphlib inside dagre-d3-es@7.0.14 (src/graphlib): https://github.com/dagrejs/graphlib | marker `setDefaultEdgeLabel` |
| hachure-fill | 0.5.2 | MIT | Copyright (c) 2023 Preet Shihn | npm hachure-fill@0.5.2 (https://registry.npmjs.org/hachure-fill/-/hachure-fill-0.5.2.tgz); https://github.com/pshihn/hachure-fill.git | through `roughjs@4.6.6` |
| i18next | 26.7.2 | MIT | Copyright (c) 2011-present i18next | npm i18next@26.7.2 (https://registry.npmjs.org/i18next/-/i18next-26.7.2.tgz); https://github.com/i18next/i18next.git | marker `i18next` |
| internmap | 1.0.1 | ISC | Copyright 2021 Mike Bostock | npm internmap@1.0.1 (https://registry.npmjs.org/internmap/-/internmap-1.0.1.tgz); https://github.com/mbostock/internmap.git | through `d3-array@2.12.1` |
| internmap | 2.0.3 | ISC | Copyright 2021 Mike Bostock | npm internmap@2.0.3 (https://registry.npmjs.org/internmap/-/internmap-2.0.3.tgz); https://github.com/mbostock/internmap.git | through `d3-array@3.2.4` |
| katex | 0.18.10 | MIT | Copyright (c) 2013-2020 Khan Academy and other contributors | npm katex@0.18.10 (https://registry.npmjs.org/katex/-/katex-0.18.10.tgz); https://github.com/KaTeX/KaTeX.git | marker `ParseError exception when encountering` |
| khroma | 2.1.0 | MIT — the package's metadata declares no licence; its own `license` file is the MIT text | Copyright (c) 2019-present Fabio Spampinato, Andrew Maney | npm khroma@2.1.0 (https://registry.npmjs.org/khroma/-/khroma-2.1.0.tgz); https://github.com/fabiospampinato/khroma.git | marker `Unsupported color format: ` |
| langium | 4.4.0 | MIT | Copyright 2021 TypeFox GmbH (langium@4.4.0's own LICENSE) | langium inside @mermaid-js/parser@2.0.1 (npm https://registry.npmjs.org/@mermaid-js/parser/-/parser-2.0.1.tgz): the parser's published chunks bundle langium; the langium project: https://github.com/langium/langium | marker `LangiumDocumentFactory` |
| layout-base | 1.0.2 | MIT | Copyright (c) 2019 iVis@Bilkent | npm layout-base@1.0.2 (https://registry.npmjs.org/layout-base/-/layout-base-1.0.2.tgz); https://github.com/iVis-at-Bilkent/layout-base.git | marker `decideDirectionsForOverlappingNodes` |
| layout-base | 2.0.1 | MIT | Copyright (c) 2019 iVis@Bilkent | npm layout-base@2.0.1 (https://registry.npmjs.org/layout-base/-/layout-base-2.0.1.tgz); https://github.com/iVis-at-Bilkent/layout-base.git | marker `decideDirectionsForOverlappingNodes` |
| linkify-it | 6.1.0 | MIT | Copyright (c) 2015 Vitaly Puzrin. | npm linkify-it@6.1.0 (https://registry.npmjs.org/linkify-it/-/linkify-it-6.1.0.tgz); https://github.com/markdown-it/linkify-it.git | marker `get_relative_proto_validator` |
| lodash | 4.18.1 | MIT | Copyright OpenJS Foundation and other contributors <https://openjsf.org/> | npm lodash@4.18.1 (https://registry.npmjs.org/lodash/-/lodash-4.18.1.tgz); https://github.com/lodash/lodash.git | marker `[object Float64Array]` |
| lodash-es | 4.18.1 | MIT | Copyright OpenJS Foundation and other contributors <https://openjsf.org/> | npm lodash-es@4.18.1 (https://registry.npmjs.org/lodash-es/-/lodash-es-4.18.1.tgz); https://github.com/lodash/lodash.git | marker `[object Uint8ClampedArray]` |
| markdown-it | 15.0.3 | MIT | Copyright (c) 2014 Vitaly Puzrin, Alex Kocharin. | npm markdown-it@15.0.3 (https://registry.npmjs.org/markdown-it/-/markdown-it-15.0.3.tgz); https://github.com/markdown-it/markdown-it.git | marker `MarkdownIt. Failed to disable unknown rule(s): ` |
| marked | 16.4.2 | MIT | Copyright (c) 2018+, MarkedJS (https://github.com/markedjs/) | npm marked@16.4.2 (https://registry.npmjs.org/marked/-/marked-16.4.2.tgz); https://github.com/markedjs/marked.git | marker `passThroughHooksRespectAsync` |
| md5 | 2.3.0 | BSD-3-Clause | Copyright © 2011-2012, Paul Vorbach. | npm md5@2.3.0 (https://registry.npmjs.org/md5/-/md5-2.3.0.tgz); https://github.com/pvorb/node-md5.git | marker `md5` |
| mdurl | 2.1.0 | MIT | Copyright (c) 2015 Vitaly Puzrin, Alex Kocharin. | npm mdurl@2.1.0 (https://registry.npmjs.org/mdurl/-/mdurl-2.1.0.tgz); https://github.com/markdown-it/mdurl.git | marker `componentChars` |
| mermaid | 12.2.0 | MIT | Copyright (c) 2014 - 2022 Knut Sveidqvist | npm mermaid@12.2.0 (https://registry.npmjs.org/mermaid/-/mermaid-12.2.0.tgz); https://github.com/mermaid-js/mermaid.git | marker `mermaid` |
| nanoid | 6.0.2 | MIT | Copyright 2017 Andrey Sitnik <andrey@sitnik.es> | npm nanoid@6.0.2 (https://registry.npmjs.org/nanoid/-/nanoid-6.0.2.tgz); https://github.com/ai/nanoid.git | through `@allurereport/web-commons@3.34.1` |
| path-data-parser | 0.1.0 | MIT | Copyright (c) 2020 Preet Shihn | npm path-data-parser@0.1.0 (https://registry.npmjs.org/path-data-parser/-/path-data-parser-0.1.0.tgz); https://github.com/pshihn/path-data-parser.git | marker `Bad segment: ` |
| points-on-curve | 0.2.0 | MIT | Copyright (c) 2020 Preet Shihn | npm points-on-curve@0.2.0 (https://registry.npmjs.org/points-on-curve/-/points-on-curve-0.2.0.tgz); https://github.com/pshihn/bezier-points.git | through `roughjs@4.6.6` |
| points-on-path | 0.2.1 | MIT | Copyright (c) 2020 Preet | npm points-on-path@0.2.1 (https://registry.npmjs.org/points-on-path/-/points-on-path-0.2.1.tgz); https://github.com/pshihn/points-on-path.git | through `roughjs@4.6.6` |
| prismjs | 1.30.0 | MIT | Copyright (c) 2012 Lea Verou | npm prismjs@1.30.0 (https://registry.npmjs.org/prismjs/-/prismjs-1.30.0.tgz); https://github.com/PrismJS/prism.git | marker `Prism` |
| punycode.js | 2.3.1 | MIT | Copyright Mathias Bynens <https://mathiasbynens.be/> | npm punycode.js@2.3.1 (https://registry.npmjs.org/punycode.js/-/punycode.js-2.3.1.tgz); https://github.com/mathiasbynens/punycode.js.git | marker `Overflow: input needs wider integers to process` |
| react-virtualized-auto-sizer | 1.0.26 | MIT | Copyright (c) 2023 Brian Vaughn | npm react-virtualized-auto-sizer@1.0.26 (https://registry.npmjs.org/react-virtualized-auto-sizer/-/react-virtualized-auto-sizer-1.0.26.tgz); https://github.com/bvaughn/react-virtualized-auto-sizer.git | marker `webkitAnimationStart animationstart oAnimationStart` |
| regenerator-runtime | not stated by the bundle | MIT | Copyright (c) 2014-present, Facebook, Inc. (the release's notice header) | the regenerator runtime helpers the release's babel transform inlines (not a lock entry of the runtime closure): https://github.com/facebook/regenerator | the release's notice header (`app-6b18034d27687d2999a4.js.LICENSE.txt`) |
| roughjs | 4.6.6 | MIT | Copyright (c) 2019 Preet Shihn | npm roughjs@4.6.6 (https://registry.npmjs.org/roughjs/-/roughjs-4.6.6.tgz); https://github.com/pshihn/rough.git | marker `roughness` |
| sortablejs | 1.15.7 | MIT | Copyright (c) 2019 All contributors to Sortable | npm sortablejs@1.15.7 (https://registry.npmjs.org/sortablejs/-/sortablejs-1.15.7.tgz); https://github.com/SortableJS/Sortable.git | marker `Sortable: Mounted plugin must be a constructor function, not ` |
| split.js | 1.6.5 | MIT | Copyright (c) 2020 Nathan Cahill | npm split.js@1.6.5 (https://registry.npmjs.org/split.js/-/split.js-1.6.5.tgz); https://github.com/nathancahill/split.git | marker ` did not match a DOM element` |
| stylis | 4.4.0 | MIT | Copyright (c) 2016-present Sultan Tarimo | npm stylis@4.4.0 (https://registry.npmjs.org/stylis/-/stylis-4.4.0.tgz); https://github.com/thysultan/stylis.js.git | marker `middleware` |
| ts-dedent | 2.3.0 | MIT | Copyright (c) 2018 Tamino Martinius | npm ts-dedent@2.3.0 (https://registry.npmjs.org/ts-dedent/-/ts-dedent-2.3.0.tgz); https://github.com/tamino-martinius/node-ts-dedent.git | through `mermaid@12.2.0` |
| uc.micro | 3.0.0 | MIT | Copyright Mathias Bynens <https://mathiasbynens.be/> | npm uc.micro@3.0.0 (https://registry.npmjs.org/uc.micro/-/uc.micro-3.0.0.tgz); https://github.com/markdown-it/uc.micro.git | through `markdown-it@15.0.3` |
| use-debounce | 10.0.6 | MIT | Copyright (c) 2018 Nikita Mostovoy | npm use-debounce@10.0.6 (https://registry.npmjs.org/use-debounce/-/use-debounce-10.0.6.tgz); https://github.com/xnimorz/use-debounce.git | marker `debounceOnServer` |
| uuid | 14.0.3 | MIT | Copyright (c) 2010-2020 Robert Kieffer and other contributors | npm uuid@14.0.3 (https://registry.npmjs.org/uuid/-/uuid-14.0.3.tgz); https://github.com/uuidjs/uuid.git | through `mermaid@12.2.0` |

The rest of the release tag's dependency closure — 72 packages whose code
reaches no viewer bundle (declarations, build and command-line tooling, Node
libraries, tree-shaken modules) — is recorded in the inventory with each
package's measurement.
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
   `internal/reports/shell.go`. Keep the eight deviations: D3 the nonce on
   every inline script, D5 the reduced-motion guard, D6 the start-up
   guard byte for byte (its body is `fix-popup-guard-hardening`'s: the
   `fix-awesome-trace-popup` guard, hardened), D7 the trace notice's
   three parts (its style element, its closed dialog, its script — the four
   hooks it reads re-pinned in the new bundle by
   `TestShellTraceNoticeHooks`, which reds when a re-vendor drops one; its
   shield stops `keydown` alone, and `TestShellNoticeKeyboardShield` reds
   when a re-vendored file adds a `keyup` or `keypress` listener) and
   D8 the attachment fetch guard's script (its marker
   `tor-attachment-fetch-guard` and its event's name `tor:attachment-refused`
   kept word for word — the mirror strips it by the marker, the notice's
   script hears the event: `TestShellAttachmentFetchGuard` reds when either
   drifts).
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
   `internal/reports/vendor_licenses.yml` (the tree's identity; one row per
   embedded library with its version from the release tag's lockfile, its
   own licence file's copyright line, and its presence — a marker the bytes
   carry, or the carrier whose published code imports it), add the licence
   texts the notice needs under `licenses/` (one holder-free text per
   identifier) and the variant files under
   `internal/reports/vendor_licenses/`, run `go generate ./internal/reports`
   (this table and the served notice), and run `just security licenses`:
   the tree's identity, every row's presence, the copyleft family strings
   and the licence identifiers against the inventory.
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
