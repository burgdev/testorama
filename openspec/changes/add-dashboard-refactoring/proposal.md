# Dashboards refactoring + nav restructure + theme fixes

Status: Proposed (user feedback 2026-11-07, verbatim). UX design by
claude-opus-5-5 (plan mode) BEFORE implementation.

## Motivation (user, verbatim)

1. "Drop Projects from the left menu, it can be selected in the
   navbar. Open with dashboards."

2. "Improve dashboard to have a default one (per project, can be
   overwritten by user). Add quick dashboard access, plus a menu for
   the 'others'. Organized as tabs. Then a dashboard edit/add menu,
   which more or less shows what we have now. Basically do a proper
   dashboard refactoring. I can also not define projects dashboards
   right now. Resize and drag is not very obvious in edit mode. I also
   don't see the grid (which it needs to fit do). Can we make
   dashboards more flexible? Also with filters (either add as menu to
   select, or fix for a dashboard). Do you know how I mean? Dashboards
   should also have a fullscreen view (standalone, e.g. for
   management), for sharing or widgets somewhere else."

3. "The dark theme color text is not good (too dark). Text size is too
   small in general. Column names should be vertical (or a setting for
   it), maybe just angled. Sometimes date would be nice as well. When
   I hover over a bar the not highlighted columns are barely visible,
   don't dim them so much."

4. Process: "Use opus ux designer as help."

## Scope

### A. Nav restructure

- Left menu drops the "Projects" entry (project selection lives in the
  navbar); the app opens on dashboards.

### B. Dashboards refactoring (the core)

- DEFAULT dashboard per project, user-overridable.
- QUICK ACCESS to frequent dashboards + a menu for the others;
  dashboards organized as TABS.
- Edit/add mode keeps roughly the current builder surface but fixes:
  - PROJECT dashboards currently cannot be defined (bug/missing).
  - Resize/drag affordances too subtle in edit mode.
  - The GRID must be visible in edit mode (snap target).
  - More flexibility overall.
- FILTERS: either a selectable filter menu on the dashboard or a
  filter pinned per dashboard (design decides; possibly both).
- FULLSCREEN/STANDALONE view for a dashboard (management screens,
  sharing) and for single widgets (embedding elsewhere).

### C. Theme + chart polish

- Dark theme body text contrast too low (too dark) — fix the token(s).
- Global text size too small — bump the base scale (tokens, not
  per-component hacks).
- Bar/column charts: category names vertical or angled (optionally a
  setting); dates on axis where useful.
- Hover emphasis: non-highlighted columns over-dimmed — soften.

## Process law

- The Opus UX designer (claude-opus-5-5, plan mode, read-only)
  produces the design FIRST (this is UI work: impeccable + DESIGN.md +
  PRODUCT.md are law); implementation lanes follow the approved
  design.
- DESIGN.md token changes ride this change (fonts lane owns DESIGN.md
  until binary-diet-1 lands; sequence accordingly).

## Impact

- web/src: nav.ts, App.vue shell, DashboardsView / DashboardBoardView
  / DashboardView, dashboards/{DashboardBuilder,DashboardRuntime,
  WidgetRenderer}, dashboards store (project scope + defaults), router
  (fullscreen routes), brand.css/tokens.css (theme+type scale), ECharts
  theming (axis labels, emphasis dim).
- Possibly server: per-user default dashboard preference + project
  dashboard scope (investigate; may ride existing settings surfaces).
