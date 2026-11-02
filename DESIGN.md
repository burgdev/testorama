# DESIGN.md — design system for Testorama

Audience: contributors to the web UI, docs site, embedded report shell, and plugin UIs.
System design lives in `docs/explanation/architecture.md`; this file is the **visual/UX
source of truth**. Register: **product** (design serves the tool). Color strategy:
**Restrained** — tinted neutrals + teal accent ≤10% of surface; the full-status palette is
reserved for data.

## Token architecture (3 layers)

We share the **Allure web-components variable vocabulary** (`@allurereport/web-components`,
`--palette-*` → `--color-*`, switched by `[data-theme="dark"]`) so our SPA, the embedded
Allure viewer, and plugin UI mounts speak one variable language. Our brand palette
replaces their violet; **status hues stay Allure-true** (statuses are the shared language
of reports, not brand territory).

```text
Layer 1  palette primitives   --palette-*   brand ramp + tinted neutrals + status hues
Layer 2  semantic vars        --color-*     surfaces/text/border/control/intent/status/chart
Layer 3  component aliases    tags, dashboard, density tokens (our additions)
```

Theme switching: `data-theme="dark"` on `<html>` drives Allure vars, Naive UI's dark
theme, and our aliases from one switch (three-way toggle: system → light → dark).

<!-- tokens -->
## Palette & semantic foundation (consumed, not copied)

The **entire layer-1 palette and layer-2 semantic system comes from the published
`@allurereport/web-components` package (Apache-2.0, npm), imported via its `index.css`**
— gray-neutral ramps, day/night alpha steps, status ramps (red/amber/green/slate/violet),
chart categorical + heatmap, syntax/ANSI, decorative colors, fonts (PTRootUI +
JetBrainsMono), icons (`allureIcons`), and the Preact web components themselves. We never
copy or re-derive those ramps; updates ride the package (pinned per release).

**Our brand is a thin override at the semantic seam** (`web/src/styles/brand.css`, also
injected into the embedded viewer shell): the brand ramp plus ~12 rebound semantic slots.
`--palette-*` stays untouched — which is why statuses, charts and syntax remain
Allure-true 1:1 while intent/link/focus/nav read as Testorama:

```css
:root {
  /* brand ramp (from the logo gradient) */
  --tor-teal-600: #046C73;  --tor-teal-700: #03565C;
  --tor-spring-500: #27CA85; --tor-spring-600: #1FA96C;
  --tor-lime-400: #BDF62E;  --tor-olive-600: #86B709;

  /* brand slots — light */
  --color-intent-primary-bg: var(--tor-teal-600);
  --color-link-text: var(--tor-teal-600);
  --color-focus-ring: var(--tor-teal-600);
  --color-nav-item-text-active: var(--tor-teal-700);
}
:root[data-theme="dark"] {
  --color-intent-primary-bg: var(--tor-spring-600);
  --color-link-text: var(--tor-spring-500);
  --color-focus-ring: var(--tor-spring-500);
  --color-nav-item-text-active: var(--tor-spring-500);
}
```

(Hover/active/subtle steps of the brand slots follow the package's darken/lighten
pattern; the full list lives in `brand.css` — the authoritative file.)
<!-- /tokens -->

## Semantic vars (layer 2) — light / dark

Same names as Allure's `semantic.scss`; our values:

| Group | Light | Dark |
|---|---|---|
| `--color-bg-canvas` / `-primary` / `-raised` | n75 / n0 / n0 | n800 / n900 / n850 |
| `--color-text-primary` / `-secondary` / `-muted` | n800 / n600 / n500 | n100 / n300 / n400 |
| `--color-border-subtle` / `-default` / `-strong` | n150 / n250 / n600 | n850 / n750 / n300 |
| `--color-link-text` (hover/active) | teal-600 (teal-700) | spring-500 |
| `--color-focus-ring` | teal-600 | spring-500 |
| `--color-intent-primary-bg` (hover/active) | teal-600 (+darken steps) | spring-600 (+darken) |
| `--color-control-bg` (+hover/active/ghost) | n150/n200/n250 + transparent | n800/n750/n700 |
| `--color-nav-item-bg-active` / `-text-active` | teal @8–16% / teal-700 | spring @12% / spring-500 |
| `--color-row-bg-hover` / `-selected` | n75 / n150 | n900 / n850 |

**Intent set** (danger/success/warning/info) and **status set**
(failed/broken/passed/skipped/unknown, each with `-bg -bg-subtle -text -border -on-bg
-chart -chart-fill` roles): keep Allure's day/night values for hue fidelity; audit once
for AA on our neutrals. **Charts:** categorical ramp 1–8 = `spring, teal, amber, violet,
rose, sky, slate, lime` (brand-led, then complementary); heatmap low/mid/high =
passed/amber/failed hues. **Syntax/ANSI + decorative 1–5:** inherit Allure values.

## Typography & spacing (layer 3)

* Scale (ratio ≥1.25 between major steps): `12 · 14 · 18 · 24 · 32` px; UI base 14,
  table cells 13, code/ids `ui-monospace`/JetBrainsMono 13. Body line length 65–75ch.
* Spacing: 4px base → `4 8 12 16 24 32 48`; table row height 32 (compact density).
* Radius: `4` controls · `8` cards/panels · `12` overlays. Elevation: 2 shadows + overlay
  scrim only. Motion: 120/200/320ms, ease-out-quart; never animate layout properties;
  `prefers-reduced-motion` honored.

## Fonts

**One pairing everywhere — IBM Plex Sans (UI) + JetBrains Mono (code, ids, hashes) —
across the web app, the embedded/served Allure reports, and the docs site.** We control
all three surfaces, so a single type system is the strongest brand position; IBM Plex Sans
brings real dev-tool character and excellent tabular figures
(`font-variant-numeric: tabular-nums` on all tables). Self-hosted latin-subset woff2
(~136 KB total; no external font fetches — air-gap friendly):

* **Web app**: subset bundled in the SPA (Vite asset).
* **Embedded/served reports**: `brand.css` (the same file that rebinds the brand palette
  slots) also overrides the shell's font stack — the report reads as Testorama; PTRootUI
  stays in the vendored bundle only as an unused fallback (strip-at-vendor is optional).
  Covered by the golden fetch-contract test.
* **Docs site**: `docs/assets/fonts.css` (`extra_css`) with the same woff2s in
  `docs/assets/fonts/`.
* Plugin mounts inherit the host surface's font via the bridge.

## Web components & the embedded viewer

* `npm add @allurereport/web-components` in `web/`; `import "…/index.css"` for the var
  system; register its custom elements for Vue (`compilerOptions.isCustomElement`).
  Prefer their status/chart components where they fit (visual continuity with reports).
* **Embedded viewer branding**: the vendored Awesome shell gets a serve-time injected
  `brand-overrides.css` that redefines `--palette-*` brand slots to our ramp (statuses
  untouched) — the report reads as Testorama while staying Allure-true. Task lives in
  `add-reports`; the golden fetch-contract test covers the injected file.
* Plugin UI mounts (iframes) receive the same var definitions via the bridge so plugin
  UIs match without depending on our component stack.

## Logo system

* **Mono mark (`assets/logo_mono.svg`, `fill="currentColor"`)** — default in adaptive
  chrome (headers, drawers); inherits text color, always correct contrast. 1.5rem in
  header contexts; clearspace ≥ 25% of mark height.
* **Color mark (`assets/logo.svg`)** — controlled surfaces only: favicon, social cards,
  login/about, **and the web app's sidebar brand header — the single brand moment of
  the app chrome, at 1.5rem, mono everywhere else in the shell**. **Favicon
  (`assets/favicon.svg`)** self-adapts via in-SVG `prefers-color-scheme` (deep-teal
  stop lifts to spring on dark).

## Color semantics (normative)

Status vocabulary per spec 01: result `status`, test run `verdict` (derived), `lifecycle`,
defect `state`. Status colors only ever mean status — never decorative; brand greens
never mean status. `live` may use `spring` (brand moment, not a status). Charts use the
categorical ramp for non-status series, status hues only for status series.

## Iconography

**Primary: `allureIcons`** (the ~85-icon set shipped by `@allurereport/web-components`:
line-style UI icons plus tracker/service brand marks). **Fallback: Lucide** for concepts
allureIcons lacks. Rationale: one visual language between app chrome and the embedded
reports — notably the triage-state glyphs (`line-alerts-regressed / -fixed /
-malfunctioned / -new`) map 1:1 to our defect/status-change kinds, and the bundled brand
marks (github, gitlab, bitbucket, jenkins, circleci, azure, drone, playwright) serve the
tracker-adapter UI directly.

Rules: one icon per concept (allureIcons wins when it exists there); never two different
icons for the same concept within a surface; docs site keeps Zensical's theme icons
(theme surface). Vue consumption: import the raw SVGs from the package into a `TorIcon`
wrapper component (tree-shakeable, no Preact runtime needed) — decided in `add-ui-shell`.

## Accessibility

WCAG AA on text/status pairs in both schemes · full keyboard flow (arrow-key tables,
enter/edit filters) · visible focus rings (`--color-focus-ring`) · status never conveyed
by color alone (icon or label paired) · reduced-motion respected.

## Style laws (apply to every UI change)

* OKLCH thinking; no `#000`/`#fff`; neutrals tinted toward brand.
* Theme is a decision, not a default: write the scene sentence first (who, where, ambient
  light) — both schemes ship because CI-watching happens in offices and on-call happens
  at night.
* Hierarchy via scale + weight contrast; vary spacing for rhythm; cards only when they
  are the best affordance (never nested); most content needs no container.
* **Bans:** side-stripe accent borders · gradient text · glassmorphism-by-default ·
  hero-metric template · identical card grids · modal-as-first-thought.
* Copy: every word earns its place; errors say what happened + what to do next; **no em
  dashes** in UI copy.
* Category-reflex check: if the palette is guessable from "test tool" alone, rework.

## Naming convention

**Testorama** (capital T) when naming the product in prose, headings, titles, tables.
**testorama** (lowercase) in every URL, path, code identifier, command, env var, and file
name — rename tooling must never touch link targets or code spans.

## Voice & docs

Diátaxis structure; imperative, task-oriented headings; runnable snippets; no marketing
filler.

## Process

UI changes require a design pass (impeccable skill, gates followed) + visual verification
(screenshots reviewed by a vision-capable reviewer) before commit — see
`openspec/changes/README.md`.

## Canonical brand assets

`assets/brand/` is the single source of truth (favicon.svg, logo.svg,
logo_mono.svg — the mono/favicon variants self-adapt light/dark via in-SVG
media queries). Consumers (web/public, docs/assets, report brand layer) copy
from there; never edit the copies.
