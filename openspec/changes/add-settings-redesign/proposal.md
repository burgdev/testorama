# Redesign settings: separate Preferences from Settings, local-first synced prefs, contextual admin settings

## Why (the owner's words, verbatim)

2026-11-22: "I dont like the settings, refactor and redesign it. Driven
by claude ux designer. I also the user settings / or better preferences
should be separated, not? Store user prefs in localstoeage, syncwd for
authentiicted users. Check screenshots/tutorial from other famous saas,
e.g github, gitlab and so on ..."

The audit (DESIGN.md §2) found personal surfaces filed inside the
scoped admin page (the scope switcher stays live over Preferences),
15 of 30 scope/topic cells rendering "this lives elsewhere" empty
states, a raw key/value table as the global front door, a Preferences
page that is a raw JSON table, six independent `/me/prefs` loaders,
two undesigned storage dialects (some prefs follow you, some do not,
by accident), and in auth=none one server prefs row shared by every
browser. The owner's "localStorage, synced for authenticated users"
is not met today (DESIGN.md §2.3).

The research (DESIGN.md §1: GitHub, GitLab, Linear, Vercel, Sentry,
official docs) shows one consistent shape: personal and admin are
different doors; admin settings are reached from their context with
the scope in the URL path; a grouped rail lists only what exists at
that level; personal appearance applies instantly while admin
mutations save explicitly per section; danger zone last.

## What Changes

1. **Two homes** (DESIGN.md §3.1). **Preferences** at
   `/preferences/:section?` from the identity menu, for every auth
   state (Appearance, Defaults, Notifications; Account: Profile &
   password, Access tokens, Sessions; This browser: Connection & data).
   **Settings** at `/settings/:topic?` (organization),
   `/spaces/:id/settings/:topic?`,
   `/spaces/:id/projects/:p/settings/:topic?` (the space-first URL
   law; `/spaces/general/settings` redirects to the organization),
   with a scope select in the rail header and a grouped rail that lists
   only the topics that exist at the scope (canonical order kept).
2. **The classification rule:** affects only what I see or receive →
   Preference; changes what others see or what the server does →
   Setting.
3. **The page pattern** (§3.2): sections with hairlines instead of
   cards; the label-left/control-right `SettingRow`; collections as
   full-width lists; danger zone last; instant apply for preferences
   (with a sync status line), explicit per-section save with a save bar
   for admin scalars, per-item commit for collections; dirty sections
   on the layer stack's dirty contract.
4. **The prefs model** (§3.3): one typed registry + one store;
   local-first buckets per owner in localStorage; account prefs sync
   per key through the existing `/me/prefs` for login sessions only;
   exact hydration and conflict rules (pending offline writes win,
   otherwise server wins, per-key last write wins, offline beats a
   newer other-device change; seeding only until a bucket's first
   sync — afterwards a server-lacking key is a deletion and the
   default returns; a network-failed auth probe keeps the account
   bucket under auth-unknown); legacy local keys migrate once,
   without pending.
5. **Server deltas:** `DELETE /api/v1/me/prefs` (reset all, total);
   all four prefs writes (PUT, reset DELETE, per-key DELETE, import)
   refuse the shared `anonymous` principal, whose list and export
   answer empty; the existing 4 KiB value cap kept and adversarially
   tested.
6. **Migration** (§4): every old item mapped; every old `/settings?…`
   link redirects; About moves to the build chip; the raw prefs table
   and `ScopeEmptyState` are deleted; the runtime KV table is demoted to
   Advanced; new Profile & password (the `me/password` API had no UI).
7. **Design-system coordination** (§5): add-design-system S6b's
   settings items fold into this change; a new `SETTINGS` zone replaces
   S6b's settings globs and names every cross-zone hand-over
   (`useTheme.ts`, ThemeToggle, AppLanding, DashboardView,
   NavInfoItem, ResultsTreeSidebar after add-web-scale; the zones.md
   edit belongs to that change's orchestrator).

Out of scope: the members/access admin UI (`add-members-ui`, a reserved
rail slot only), a settings search UI (the command palette consumes
`lib/settingsIndex.ts`).

## Owner requirements (carried)

| # | Verbatim | State |
|---|---|---|
| R1 | "I dont like the settings, refactor and redesign it. Driven by claude ux designer." | RULED (DESIGN.md §3, §4); build R3–R4 |
| R2 | "I also the user settings / or better preferences should be separated, not?" | RULED: yes, two homes (§3.1); build R2–R3 |
| R3 | "Store user prefs in localstoeage, syncwd for authentiicted users." | RULED: the prefs contract (§3.3); build R1 |
| R4 | "Check screenshots/tutorial from other famous saas, e.g github, gitlab and so on ..." | DONE: DESIGN.md §1 (five products, URLs listed) |

## Impact

* Specs: `web-ui-settings` (modified: the user-plane resolution
  scenario's self-service rule; added: preferences home, settings IA,
  page pattern, prefs sync contract, reset endpoint).
* Web: new `views/PreferencesView.vue`, `components/preferences/**`,
  `stores/prefs.ts`, `lib/prefs/**`, `lib/settingsIndex.ts`,
  `components/settings/frame/**`; rewritten `views/SettingsView.vue`;
  every `components/settings/*` section re-laid; routes, identity menu,
  NavInfoItem; `stores/auth.ts` (auth-unknown state, canWriteSettings);
  call-site swaps in App, AppLanding, TestRunsView, DashboardView,
  ResultsTreeSidebar, compare prefs, split widths, dashboards store,
  ThemeToggle (each cross-zone file a named hand-over, DESIGN.md §5).
* Server: `routes_settings.go`, `query/settings.go`, `auth/routes.go`,
  OpenAPI.
* Docs: new `guides/preferences.md`, updated `guides/projects-settings.md`,
  `docs-site/sidebars.ts`.
* Cross-change: add-design-system zones.md (S6b settings globs →
  `SETTINGS`), its S2 primitives (TorDialog, TorSheet, layer-stack
  dirty contract) are an R3/R4 dependency with a BLOCKED fallback;
  add-detector-platform renders its detection policy into the reserved
  Triage → Detection slot.
