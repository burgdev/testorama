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

- [x] 8. stores/dashboards.ts (list/defaults/tabs/canShare + resolution
      rules per design 2.4) — the 2.x lane. Delivered: per-project
      list/templates/projectDefault/projectTabs + the `dashboards` user
      pref and the maintainer gate; the resolution getters EXACTLY per
      design (tabs = user ?? project ?? position-fallback, filtered to
      visible, default first; defaultId = user ?? project ?? tabs[0];
      landing = session-restored else defaultId); stale ids skipped at
      read + pruned on write; single-flight loads; LRU eviction under
      the server's 4 KiB KV value cap; localStorage mirror fallback
      when /me/prefs is refused. VERIFIED server state: both keys pass
      as open-KV JSON ≤ 4096 bytes today (internal/query/settings.go
      validateSettingValue — unknown keys pass); the value-shape
      validation is the NOTED orgs-slice-2 follow-up (internal/* is
      their zone)
- [x] 9. DashboardsShell + nested routes (board, board-edit,
      dashboards-manage) + DashboardTabs (design 2.1–2.3). Delivered:
      the shell with the always-mounted tab strip + 120ms opacity
      crossfade; '' = the landing resolver (session restore else
      defaultId, template-picker empty state when no boards); manage =
      the old list view (inline delete confirm, never window.confirm);
      edit IS a route with the onBeforeRouteLeave inline confirm bar;
      ProjectHomeRedirect collapsed to a plain replace (resolution
      moved into the shell); DashboardTabs with the full tablist a11y
      contract, home/me glyphs, More popover (Pinned/Project/Personal,
      pin toggles, + New + Manage footer), the context menu (Set as my
      default / Set as project default (maintainers) / Unpin /
      Duplicate / Publish to project / Make a personal copy / Copy
      link), drag + Alt+Arrow reorder persisting to user tabs, and the
      2px FULL underline active law. Open fullscreen renders DISABLED
      in the context menu (slice D ships the standalone view); the ⟳
      refresh and ⛶ controls are slice D
- [x] 10. prefs: user `dashboards` key + project `dashboard_tabs` +
      server shape validation (design 2.3). Client side DELIVERED (see
      8): both keys against the existing prefs/settings APIs, shapes
      enforced client-side (≤ 20 ids ≤ 64 chars; the user map LRU under
      4 KiB). SERVER shape validation NOT done — internal/query/
      settings.go is orgs-slice-2's zone (follow-up noted there: reject
      `dashboard_tabs` non-arrays > 20 and `dashboards` values over
      4 KiB or off-shape; the planes currently accept any JSON ≤ 4 KiB)
- [x] 10b. scope moves ride the new shell (design 2.5): Publish to
      project / Make a personal copy / Edit-a-copy wired through the
      tab context menu, the tab strip's Edit cluster, the board header
      menu, and the manage row menu (all through the store, the
      canMaintainProject gate). The full edit-mode settings panel
      (visibility field inside the builder) rides slice C's builder
      split
- [x] 10c. specs: dashboardsStore.spec (18→23: resolution + prefs +
      gates + the fix-round plane-policy/LRU-order/local-hydration
      suites), dashboardTabs.spec (18→19: the a11y contract + menus +
      reorder + the overflowed-tab index test), dashboardShellRoutes.spec
      (11→13: nesting, landing, session restore, the unsaved-draft
      guard, the /edit non-maintainer route gate + maintainer keep);
      dashboards.spec / boardRouteGuard.spec / journey nav+dashboards
      updated to the new IA (nav.e2e also fixed the stale slice-A
      Projects-first assertion)
- [x] 10d. FIX-FIRST review round (5 defects + smaller): plane switch
      ONLY on 401/403 (ApiError.status; a 500 keeps the server plane and
      surfaces false — callers toast); the local plane is reactive +
      hydrated (prefsFor reads the state map; loadPrefs folds every
      mirror in, so a reload never wipes saved tabs); TRUE LRU (the
      touched project re-inserts after the build loop — touch A,B,A,C
      now evicts B); reorder maps through FULL-list indexes (an
      overflowed/appended tab moves the right board, boundaries clamp);
      drag gains draggable=false + post-drag click suppression;
      NDropdown separators are type:divider; the roving tabindex keeps
      a tab stop when the active board is not in the strip; the /edit
      route itself gates non-maintainer project-board edits (redirects
      to the view; the Edit-a-copy button owns the fork); one prefs
      GET per pinia (single-flight promise) instead of one per racing
      project load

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
