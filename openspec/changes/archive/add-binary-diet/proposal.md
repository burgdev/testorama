# Add binary diet — phase 1: the dist font cut

## Why

User law: the web assets land in the static `testorama` binary — every
byte in `web/dist` is a byte in the Go embed AND in every served page's
disk/cache footprint. Measured baseline: `dist/assets` shipped **49 font
files / 991 KiB (1,014,652 B)**, of which the product renders a small
fraction:

* the four `@fontsource/*` imports (IBM Plex Sans 400/500/600, JetBrains
  Mono 400) each declared `@font-face` for EVERY subset (latin, latin-ext,
  cyrillic, cyrillic-ext, greek, vietnamese) x BOTH formats (woff2 + woff)
  — Vite dutifully emitted all of them;
* `@allurereport/web-components` ships variable fonts (PTRootUI,
  JetBrainsMono) as woff2 + a legacy `.woff` twin each (~220 KiB of
  binaries the browser only fetches as a last-resort src entry — and for
  PTRootUIWebVF the vendor CSS lists its `.woff` URL FIRST with a
  woff2-variations format hint, so a naive strip would 404).

## What changes

1. **App faces (fontsource cut)**: `web/src/assets/fonts/` vendors
   exactly 8 woff2 files — IBM Plex Sans latin + latin-ext x {400,500,600},
   JetBrains Mono latin + latin-ext x 400 (~145 KiB) — declared by a new
   `web/src/styles/fonts.css` (woff2-only `src`, subset `unicode-range`
   carried over from the fontsource CSS so a page fetches one file per
   script actually rendered). `main.ts` imports it instead of the four
   `@fontsource` CSS imports; both `@fontsource/*` packages drop out of
   `web/package.json` / `pnpm-lock.yaml`. NOTICE entries 2–3 updated to
   attribute the vendored woff2s (same fonts, same OFL 1.1).
2. **Allure vf faces (woff twin strip)**: a `testorama-font-diet` Vite
   plugin in `web/vite.config.ts` —
   * `transform` (enforce: 'pre'): inside `@font-face` rules of the vendored
     `@allurereport/web-components/dist/index.css`, drop `src` entries
     whose URL ends `.woff` — but ONLY when the same face also declares a
     `.woff2` entry (a `.woff`-only face is left untouched);
   * `closeBundle`: delete every `.woff` in `dist/` that no built css/js
     references. A still-referenced `.woff` is KEPT and warned about, so a
     vendor upgrade can never 404 a font — it can only fail to shrink.
   Fonts are also excluded from `assetsInlineLimit` (never base64-inlined
   into the css).
3. Subsets dropped entirely: cyrillic(+ext), greek, vietnamese — latin +
   latin-ext cover the product's languages (the docs site's font story is
   unchanged).

## Measured result

| | files | bytes | |
|---|---|---|---|
| before | 49 | 1,014,652 B (991 KiB) | all subsets, woff2+woff |
| after | 10 | 359,632 B (351 KiB) | 8 vendored woff2 (145 KiB) + 2 Allure vf woff2 (206 KiB) |

**−640 KiB (−64.6%)** from the embed. Verification: every `url()` in the
built css resolves to an existing dist file (zero dangling refs, zero
unreferenced shipped fonts); `just web build` logs the strip + delete
counts.

## Phase 2 (NOT this change — queued behind orgs-slice-2)

Pre-compression of embedded assets (brotli/gzip sidecars + Go
`Accept-Encoding` negotiation serving them) touches
`scripts/gen-embed.sh` + `internal/server` asset serving — orgs-slice-2's
zone right now. Tracked here as the follow-up; do not implement in this
lane.

## Zone

`web/src/styles/`, `web/src/assets/fonts/`, `web/src/main.ts`,
`web/vite.config.ts`, `web/package.json` + `pnpm-lock.yaml`, `NOTICE`,
`openspec/changes/add-binary-diet/`, `DESIGN.md` (fonts section).
