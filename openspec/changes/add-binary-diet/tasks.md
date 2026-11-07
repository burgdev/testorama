# Tasks

- [x] 1. Vendor the 8 woff2 files (IBM Plex Sans latin/latin-ext x
       400/500/600, JetBrains Mono latin/latin-ext x 400) into
       `web/src/assets/fonts/`
- [x] 2. `web/src/styles/fonts.css` — woff2-only @font-face with the
       fontsource unicode-ranges; import from `main.ts` in place of the
       four `@fontsource` imports; drop both `@fontsource/*` deps and
       refresh `pnpm-lock.yaml` (no other importer: grep + `pnpm why` clean)
- [x] 3. `testorama-font-diet` vite plugin: strip legacy `.woff` src
       entries from the vendored Allure vf @font-face (only when a `.woff2`
       sibling entry exists) + `closeBundle` deletes unreferenced dist
       `.woff` (referenced ones kept + warned — fail-safe); fonts excluded
       from `assetsInlineLimit`
- [x] 4. NOTICE: attribute the vendored woff2 subsets (entries 2–3, OFL 1.1
       unchanged)
- [x] 5. DESIGN.md fonts section: latin + latin-ext woff2-only, the new
       numbers, the vendor-strip no longer "optional"
- [x] 6. Verify: vitest suite, `just web build`, font file/byte count
       before/after (49/991 KiB → 10/351 KiB), zero dangling font `url()`s
       in built css, zero unreferenced shipped fonts
- [ ] 7. Review, orchestrator commit (pathspecs), `just check committed`
       (blocked while orgs-slice-2's in-flight internal/ refactor leaves
       the shared tree red — see lane report)
- [ ] 8. Phase 2 (follow-up change, NOT here): brotli/gzip pre-compression
       + Go content-encoding negotiation — queued behind orgs-slice-2
