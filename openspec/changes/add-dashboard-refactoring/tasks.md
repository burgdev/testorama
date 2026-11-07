# add-dashboard-refactoring: tasks

Slice A (quick wins, design §7) — this lane. Slices B–E follow in later
lanes (tasks appended as they start).

## Slice A — theme/charts, type, nav, project dashboards, edit visibility

- [x] 1.1 brand.css dark text lift (`--color-text-secondary` #b8c2c1,
       `--color-text-muted` #94a09f) + the SYNCED copy in
       internal/reports/assets/brand.css (design 6.1)
- [x] 1.2 echartsCore `chartChrome` (resolved CSS vars via
       getComputedStyle) + registered `tor-light`/`tor-dark` themes +
       re-registration on scheme flips (`useChartTheme`) (design 6.2)
- [x] 1.3 `SERIES_EMPHASIS` (blur 0.55) spread into every bar/line
       series + pie emphasis/blur; MetricPlot injects the floor
       runtime-side (design 6.5)
- [x] 1.4 `categoryAxisLabel` auto rotation 0/45/90 by measured width +
       `runLabels` title/date/title+date rich text; reactive scheme
       passed into the builders (design 6.4)
- [x] 1.5 `:theme` on every VChart mount (WidgetRenderer, MetricPlot,
       RunOverviewView ×2, AttachmentChip ×2; MetricSparkline is pure
       SVG — no VChart, noted in the report)
- [x] 2.1 tokens.css type scale: 2xs 12 floor, xs 13, sm 14, base 15,
       md 16, lg 19, xl 24, kpi 34; row height 34; line-height tokens
       (design 6.3)
- [x] 2.2 `.tor-type-v1` parity pin on the 4 report roots
- [x] 2.3 Naive UI fontSize overrides (15/14/13)
- [x] 2.4 the hard-coded font-size sweep: 230 declarations across 56
       files → tokens (design 6.3; the design's 232 count included 2
       token-internal definitions)
- [x] 2.5 the lint: eslint `tor/no-raw-font-size` (vue style + inline
       styles) + the vitest fontSizeLint spec (css coverage, shared
       allowlist)
- [x] 3.1 nav.ts drops Projects; FIRST_SECTION = dashboards (design 1.1)
- [x] 3.2 routes.ts `/` → AppLanding resolver (pref → lastProject →
       projects[0] → overview) (design 1.3)
- [x] 3.3 App.vue: switcher footer "All projects" + placeholder when no
       project; switchProject lands on dashboards; lastProject write
- [x] 3.4 the nav contract test updated (primitives + badgesAndNav)
- [x] 4.1 the New-dashboard popover (name / start-from / visible-to,
       maintainer gate + hint, scope default per design 2.5)
- [x] 4.2 Publish to project + Make a personal copy (list row and board
       header menus) + Edit a copy on non-maintainer project boards
- [x] 5.1 `--tor-grid-*` tokens (lane/line/target) both themes,
       documented in DESIGN.md (design 3.2)
- [x] 5.2 the visible lattice: measured column geometry, fade-in, 6
       spare rows, dashed outline
- [x] 5.3 the always-on 32px edit bar (grip/title/Configure/Duplicate/
       Remove; drag-allow-from), selection outline + aria-selected
- [x] 5.4 SPIKE grid-layout-plus resizeOption: PASS — the prop spreads
       after the built-in edges (verified in dist source); visible
       corner grip + right/bottom edge strips shipped through it
- [x] 5.5 placeholder drop-target styling + the live size badge (8 × 5,
       grid units) + gesture lift/opacity + 200ms neighbor reflow
       (transform only)
- [x] 6. DESIGN.md: type scale, parity pin, row height, dark text lift
       (measured deviations), `--tor-grid-*`
- [x] 7. spec delta: specs/dashboards/spec.md (this change)

## Slice B — IA (store, shell + nested routes, tabs, prefs)

- [ ] 8. stores/dashboards.ts (list/defaults/tabs/canShare + resolution
      rules per design 2.4) — the 2.x lane
- [ ] 9. DashboardsShell + nested routes (board, board-edit,
      dashboards-manage) + DashboardTabs (design 2.1–2.3)
- [ ] 10. prefs: user `dashboards` key + project `dashboard_tabs` +
      server shape validation (design 2.3)

## Slice C — doc v2, filters, config panel, keyboard, undo

- [ ] 11. 24×40 grid + migration (client + server + templates, design 3.1)
- [ ] 12. filter layers + DashboardFilterBar (design 4)
- [ ] 13. WidgetConfigPanel upgrade + builder split + first-fit (design 3.4)
- [ ] 14. keyboard move/resize + undo stack + live-region announcements

## Slice D — fullscreen, TV, same-origin embed (design 5.1–5.2)

## Slice E — share links, security-critical (design 5.3)

## Per-slice ship gates (every slice)

- [ ] docs: how-to build-a-dashboard page + zensical nav + spec delta
      (slice A: spec delta shipped; the how-to page rides the slice B
      lane that owns the new create/edit surfaces end-to-end)
