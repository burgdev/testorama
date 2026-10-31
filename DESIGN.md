# DESIGN.md — design system for testorama

Audience: contributors to the web UI, docs site, and plugin UIs. System design lives in
`docs/explanation/architecture.md`; this file is the **visual/UX source of truth**.

## Brand tokens (single source)

<!-- tokens -->
Derived from the logo's gradient spectrum; status colors follow Allure semantics and stay
deliberately distinct from brand greens so a *status* never reads as *brand*.

| Token | Hex | Use |
|---|---|---|
| `brand.teal` | `#046C73` | light-scheme primary, links, social-card bg |
| `brand.spring` | `#27CA85` | dark-scheme primary, dark-scheme links |
| `brand.lime` | `#BDF62E` | dark-scheme accent, highlights on dark |
| `brand.olive` | `#86b709` | light-scheme accent |
| `status.passed` | `#16a34a` | result status only |
| `status.failed` | `#dc2626` | result status only |
| `status.broken` | `#d97706` | result status only |
| `status.skipped` | `#6b7280` | result status only |
| neutrals | theme | spacing/borders/text from Naive UI theme vars |
<!-- /tokens -->

## Logo system

* **Mono mark (`assets/logo_mono.svg`, `fill="currentColor"`)** is the default in adaptive
  UI chrome — headers, drawers, anywhere the background flips. It inherits text color and
  therefore always has correct contrast.
* **Color mark (`assets/logo.svg`)** only on controlled surfaces: favicon, social cards,
  login/about pages with known backgrounds.
* **Favicon (`assets/favicon.svg`)**: color mark with an in-SVG `prefers-color-scheme`
  query — dark mode lifts the deep-teal stop (`#046C73` → `#27CA85`).
* Sizing: mono mark at 1.5rem in header contexts; clearspace ≥ 25% of mark height.

## Color semantics

Status vocabulary is normative (spec 01): result `status` (passed/failed/broken/skipped/
unknown), launch `verdict` (derived), `lifecycle` (live/finished/closed), defect `state`.
Status colors apply ONLY to these meanings — never decorative use of status colors, never
brand greens for statuses. `live` may use `brand.spring` (it is a brand moment, not a
result status).

## Dark / light

Both schemes are first-class; tokens switch per scheme (teal/olive light, spring/lime
dark). Never hardcode a status hex where a token exists. Respect `prefers-color-scheme`
with a manual toggle (three-way: system → light → dark).

## Typography & layout

System font stack (`system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`) + `ui-monospace`
for code/ids. Data-dense by default: compact table rows, monospace ids, right-aligned
numbers, tabular figures. Progressive disclosure: counters first, drill-down on click,
raw/JSON behind a toggle.

## Components (web UI)

Base library **Naive UI** (MIT) themed through our tokens (Naive UI theme overrides +
CSS vars). Custom components only where Naive has no fit (status-chip row, filter-chip
input — the PoC-proven pattern). Charts via vue-echarts using brand/status tokens only.

## Accessibility

WCAG AA contrast on all text/status pairs · full keyboard flow (tables: arrow keys,
filters: enter/edit) · visible focus rings · `prefers-reduced-motion` respected · status
never conveyed by color alone (icon/label paired).

## Iconography

Lucide set (docs already use it; UI uses the same). One icon per concept; no mixing sets.

## Voice & content

Diátaxis structure in docs; imperative task-oriented headings; no marketing filler;
every code snippet runnable. Errors say what happened + what to do next.

## Process

UI changes require a design pass (impeccable skill) + visual verification (screenshots
reviewed by a vision-capable reviewer) before commit — see the per-change pipeline in
`openspec/changes/README.md`.
