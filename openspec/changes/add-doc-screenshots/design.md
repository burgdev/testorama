# Design: the docs screenshot pipeline

## Decisions

1. **Generated, never committed captures.** The PNGs live under
   gitignored `docs/assets/screenshots/` with stable names
   (`<shot>-light.png` / `<shot>-dark.png`); pages never reference
   them directly. The indirection is a generated fragment per shot
   (`docs/_docs-shots/<shot>.md`, gitignored) that references either
   the real PNG (when it exists) or the committed placeholder SVG —
   exactly the `docs/changelog/` generated-page pattern. A fresh
   clone: placeholder pair, strict build green.

2. **The docs theme mechanism, not a new one.** Zensical (Material's
   successor) natively hides `#only-light`/`#only-dark` images per
   color scheme. Each fragment is the two-image pair; the site's
   palette toggle swaps them. `shots.css` only adds figure chrome —
   no new toggle, no JS.

3. **Both theme keys, per context (the B1A-01 law).** The capture
   sets `theme` AND `testorama.theme` in localStorage, one fresh
   browser context per theme (the init script is per-context). One
   key alone silently captures the wrong theme.

4. **Entity discovery, not pinning.** Run ids, case ids, defect ids,
   board ids, and the demo space slug are discovered through the
   public API at capture time (rich-palette run selection for the
   report shot, deepest-history case, most-occurrences defect,
   Trends board, the 758-test avantgarde run when present). A surface
   the demo data cannot populate is skipped and recorded in the
   manifest; its page rides the placeholder until the demo grows.

5. **Settling rules from the parity sweep.** Content-waited capture
   (each shot's own testids), `document.fonts.ready`, a fixed settle
   window (charts + SSE: `networkidle` never fires with the event
   stream open), viewport 1440×900, no `fullPage` (scrollWidth-safe
   by construction, recorded in the manifest anyway).

6. **Freshness is stated, never guessed.** The manifest records
   capture time + commit; `_freshness.md` compares against the last
   `web/src` commit and renders an honest note (fresh / stale /
   none-yet) on the guides index. Stale captures say so.

7. **Regeneration is one command.** `just docs screenshots` builds
   the demo server if needed, seeds the demo data (runs + milestones
   + boards), captures both themes, rewrites the fragments.
   Idempotent: stable names, deterministic discovery.

## Considered and rejected

- **Committing the PNGs** — rot; the owner asked for auto-generated.
- **A docs-plugin that screenshots at build time** — builds would
  need a browser + a live server; CI-hostile and slow. Captures are
  a developer-side regeneration step, like the OpenAPI docgen.
- **One combined light/dark side-by-side image** — doubles the width
  and follows the site theme poorly; the native pair mechanism is
  exactly what "based on docu theme" asked for.
