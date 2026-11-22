# Tasks (add-settings-redesign)

The source of truth is DESIGN.md in this change (§3 rulings, §4
migration map, §5 zone fold, §6 slicing). Every slice follows THE
PIPELINE LAW. Code review: opus for R1 and R3, sonnet for R2, R4 and
R5; the opus UX review is added on R2, R3 and R4 (screenshot pairs vs
`evidence/`, both themes, 1440 and 390 widths).

## R0 spec review + preconditions
- [x] 0.1 Research (GitHub, GitLab, Linear, Vercel, Sentry) and audit written (DESIGN.md §1, §2); before screenshots in `evidence/`
- [x] 0.2 Opus spec review of this change (fresh context); fix-first rounds applied in DESIGN.md (round 1: FIX-FIRST, 10 items — the "Review rounds" ledger)
- [ ] 0.3 Owner calls DESIGN.md §8 answered or defaults accepted
- [ ] 0.4 add-design-system zones.md updated by its orchestrator: S6b loses `components/settings/**` + `views/SettingsView.vue`; zone `SETTINGS` added (DESIGN.md §5, incl. `stores/auth.ts`) with the OUT→SETTINGS `!` exclusions in the `OUT` block (`stores/auth.ts`, `stores/historyPrefs.ts`, `useUserPref.ts` are `OUT` today; the new `stores/prefs.ts`, `lib/prefs/**`, `lib/settingsIndex.ts` would be born inside `OUT`'s globs — DESIGN.md §5); every cross-zone file §5/§6 touch a NAMED hand-over (`useTheme.ts` from S1b/DONE; `ThemeToggle.vue`, `AppLanding.vue`, `DashboardView.vue`, `nav/NavInfoItem.vue` lent by S6b; `ResultsTreeSidebar.vue` (SCALE's own file) + `TestRunsView.vue` (S5, SCALE-dirty in the worktree) in the first slice after add-web-scale commits; `App.vue` + `router/routes.ts` from DONE — R1 takes `App.vue`, R2 takes `App.vue` + `routes.ts`, R3 takes both again (§6); `compareModePrefs.ts` from S6 (R1); `useSplitWidth.ts` unzoned today, placed for R1; `stores/dashboards.ts` OUT→R1, returns after); `check-design-zones.sh` green — the script is delivered by add-design-system's own task S0.4 and is not in the repo at HEAD, so this gate runs once that change lands it

## R1 the prefs core
- [ ] 1.1 `lib/prefs/registry.ts`: `PrefDef` (key, sync account|device, default, validate, projectMap) and the initial registry (DESIGN.md §3.3 table)
- [ ] 1.2 `stores/prefs.ts` + `usePref(key)`: owner buckets `testorama.prefs.v1:<owner>` + `:device`, synchronous boot read (theme before first paint), 64 KiB bucket cap with projectMap LRU
- [ ] 1.3 Hydration exactly per §3.3 steps 1–5 (pending wins, server wins, first-sync adopt — and ONLY on the first sync: afterwards a server-lacking key is a deletion, the default returns, nothing is re-pushed; first sign-in seeds missing keys; signed-out switches to `local`; auth-unknown keeps the account bucket; unregistered server keys untouched)
- [ ] 1.4 Sync only for `auth.status === 'user'`; `stores/auth.ts` splits the non-401 `/me` failure into **auth unknown** (keeps the last owner's bucket, writes pending, re-probes — never the shared bucket); coalesced PUT (400ms); failed PUT → pending + "Offline · will sync"; retry on `online` / visibility; re-read on visible after 60s and on `tor:keychange`; two-tab discipline (re-read before write, pending merge, `storage` event)
- [ ] 1.5 One-time legacy migration: `testorama.theme`, `tor-projects-view`, `tor.compare-mode.*`, `testorama.lastProject`, `tor.compare-split` into buckets WITHOUT pending (the account wins; seeding only via first sign-in), then removed; the `ALLURE_THEME_KEY` mirror spared (rewritten on every theme apply, documented in the registry)
- [ ] 1.6 Call sites → `usePref`: useTheme + ThemeToggle (S1b/DONE + S6b hand-overs), App `nav_collapsed` (now device), DashboardView + AppLanding (S6b hand-overs), compareModePrefs, useSplitWidth, historyPrefs, stores/dashboards (resolution law unchanged); TestRunsView + ResultsTreeSidebar `grouping_last` in the first slice after add-web-scale commits; `useUserPref.ts` / `historyPrefs.ts` deleted when importer-free
- [ ] 1.7 Server: `DELETE /api/v1/me/prefs` (204, audit `prefs.reset`, total — unregistered keys included); ALL FOUR writes (PUT, reset DELETE, per-key DELETE, POST import) refuse `anonymous` with 403 `prefs-need-identity`; GET answers `[]` and export answers empty; the EXISTING 4 KiB cap (`query/settings.go` `maxSettingValue`) kept + adversarially tested; OpenAPI + `api/openapi-v1.json` regenerated
- [ ] 1.8 Tests: store unit cases per hydration rule (incl. reset-not-resurrected after the first sync, auth-unknown offline boot, two-tab merge) + coalescing + offline retry + legacy migration (no pending, mirror spared); Go IT for reset (total) and the anonymous refusal on all four writes (adversarial: a key principal cannot reach another principal's prefs; the existing 4 KiB 400); design-law entry banning direct `localStorage` for registered keys outside `stores/prefs.ts`

## R2 Preferences
- [ ] 2.1 Route `/preferences/:section?` + `PreferencesView.vue`, the rail (Preferences / Account / This browser), Account group hidden unless signed in
- [ ] 2.2 Appearance (theme, density → `--tor-row-height`, motion → reduced-motion tokens), Defaults (start page, runs view, projects view, report grouping, compare mode, my default dashboards, history columns read-only + reset), Notifications (moved)
- [ ] 2.3 Account: Profile & password (new, `me/password`), Access tokens, Sessions (`git mv` into `components/preferences/`); no ids shown (S6b item)
- [ ] 2.4 Connection & data: the API-key slot (neutral Save), sync status, Reset preferences (inline confirm), Reset layout (device split widths), export/import of my prefs; UserPlane's raw KV table deleted
- [ ] 2.5 Instant apply + header status line (`aria-live=polite`)
- [ ] 2.6 Identity chip menu: Preferences first for every auth state; Settings only with a settings write capability — the `canWriteSettings` getter on the auth store (DESIGN.md §3.1); signed-out sliders door (owner call §8.4 default)

## R3 the Settings shell
- [ ] 3.1 Routes `/settings/:topic?`, `/spaces/:spaceId/settings/:topic?`, `/spaces/:spaceId/projects/:project/settings/:topic?` (space-first law); `/spaces/general/settings` → `/settings/<topic>` (no space plane); landing topics (org Defects, space General, project Report defaults)
- [ ] 3.2 Rail: scope select in the header (grouped, searchable), grouped topics filtered by scope in canonical order (DESIGN.md §3.1 table), router-link items, compact master-detail below 768px
- [ ] 3.3 `SettingsSection`, `SettingRow` (2fr/3fr grid, stack below 720px), `SettingsSaveBar` (dirty-only, Discard/Save, "Saved" fade); dirty sections on the layer-stack dirty contract (BLOCKED fallback if add-design-system S2 is absent)
- [ ] 3.4 Read-only rendering for non-writers (disabled controls + one caption, never a 403 wall; inherited values via the project-scoped effective reads — `defects:read` — never the global admin plane; door via `canWriteSettings`)
- [ ] 3.5 Legacy redirect table (DESIGN.md §4.3), replacing `TAB_SECTION` / `SECTION_REMAP`; Sidebar Settings door + `settingsProject` target the path routes
- [ ] 3.6 About footer removed; server version + API link move into the `NavInfoItem` popover (hand-over from S6b)
- [ ] 3.7 `lib/settingsIndex.ts` (topics + preferences, keywords, scopes); `ScopeEmptyState.vue` and its call sites deleted

## R4 the section migration
- [ ] 4.1 Report defaults, Metrics (split from General), Export & import (a section, not a dashed card)
- [ ] 4.2 Defects (ResolutionPolicyForm onto rows + section save; Inherit/Manual part of the dirty state; "Edit at Organization" link)
- [ ] 4.3 Labels & properties, Filters, Link types (660px breakpoint folds into the 720px stack rule), Requirements, Milestones
- [ ] 4.4 Space General (name, icon, members from SpacesSection), Spaces, Virtual projects, Variables, Runtime (Advanced, last)
- [ ] 4.5 Collections commit per item (inline add/edit Save, inline delete confirm, reorder on drop + Undo toast)
- [ ] 4.6 S6b settings items: MyTokens copy; Import / Mint / Reveal (dirty guard) → TorDialog; bottom drawers → TorSheet (BLOCKED with the owner's wording if S2 is absent)
- [ ] 4.7 Cards removed from every settings section; the design-law ratchet for `SETTINGS` emptied

## R5 docs + journeys
- [ ] 5.1 `docs-site/docs/guides/preferences.md` (new: the two homes, what syncs, signed-out behavior, reset) + `docs-site/sidebars.ts`
- [ ] 5.2 `docs-site/docs/guides/projects-settings.md` updated to the new URLs, rail and save model
- [ ] 5.3 Journeys: `settings-ia.e2e.ts` (doors, scope switch, legacy redirects to the space-scoped URLs + the `general` redirect, read-only member, dirty-leave ask), `settings-prefs-sync.e2e.ts` (two contexts one user: visibility refresh; offline pending wins; reset on A not resurrected by B; offline boot keeps the account bucket; two same-user tabs; sign-out shows local)
- [ ] 5.4 Docs screenshots refreshed; spec deltas merged on archive
