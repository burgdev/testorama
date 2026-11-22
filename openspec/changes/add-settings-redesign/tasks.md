# Tasks (add-settings-redesign)

The source of truth is DESIGN.md in this change (§3 rulings, §4
migration map, §5 zone fold, §6 slicing). Every slice follows THE
PIPELINE LAW. Code review: opus for R1 and R3, sonnet for R2, R4 and
R5; the opus UX review is added on R2, R3 and R4 (screenshot pairs vs
`evidence/`, both themes, 1440 and 390 widths).

## R0 spec review + preconditions
- [x] 0.1 Research (GitHub, GitLab, Linear, Vercel, Sentry) and audit written (DESIGN.md §1, §2); before screenshots in `evidence/`
- [ ] 0.2 Opus spec review of this change (fresh context); fix-first rounds applied in DESIGN.md
- [ ] 0.3 Owner calls DESIGN.md §8 answered or defaults accepted
- [ ] 0.4 add-design-system zones.md updated by its orchestrator: S6b loses `components/settings/**` + `views/SettingsView.vue`; zone `SETTINGS` added (DESIGN.md §5); `check-design-zones.sh` green

## R1 the prefs core
- [ ] 1.1 `lib/prefs/registry.ts`: `PrefDef` (key, sync account|device, default, validate, projectMap) and the initial registry (DESIGN.md §3.3 table)
- [ ] 1.2 `stores/prefs.ts` + `usePref(key)`: owner buckets `testorama.prefs.v1:<owner>` + `:device`, synchronous boot read (theme before first paint), 64 KiB bucket cap with projectMap LRU
- [ ] 1.3 Hydration exactly per §3.3 steps 1–5 (pending wins, server wins, first-sync adopt, first sign-in seeds missing keys, signed-out switches to `local`, unregistered server keys untouched)
- [ ] 1.4 Sync only for `auth.status === 'user'`; coalesced PUT (400ms); failed PUT → pending + "Offline · will sync"; retry on `online` / visibility; re-read on visible after 60s and on `tor:keychange`
- [ ] 1.5 One-time legacy migration: `testorama.theme`, `tor-projects-view`, `tor.compare-mode.*`, `testorama.lastProject`, `tor.compare-split` into buckets, then removed
- [ ] 1.6 Call sites → `usePref`: useTheme + ThemeToggle, App `nav_collapsed` (now device), TestRunsView, DashboardView, AppLanding (`start_page`), ResultsTreeSidebar `grouping_last`, compareModePrefs, useSplitWidth, historyPrefs, stores/dashboards (resolution law unchanged); `useUserPref.ts` / `historyPrefs.ts` deleted when importer-free
- [ ] 1.7 Server: `DELETE /api/v1/me/prefs` (204, audit `prefs.reset`); PUT/DELETE refuse `anonymous` with 403 `prefs-need-identity`, GET answers `[]`; 4 KiB value cap on user_prefs; OpenAPI + `api/openapi-v1.json` regenerated
- [ ] 1.8 Tests: store unit cases per hydration rule + coalescing + offline retry + legacy migration; Go IT for reset and the anonymous refusal (adversarial: a key principal cannot reach another principal's prefs); design-law entry banning direct `localStorage` for registered keys outside `stores/prefs.ts`

## R2 Preferences
- [ ] 2.1 Route `/preferences/:section?` + `PreferencesView.vue`, the rail (Preferences / Account / This browser), Account group hidden unless signed in
- [ ] 2.2 Appearance (theme, density → `--tor-row-height`, motion → reduced-motion tokens), Defaults (start page, runs view, projects view, report grouping, compare mode, my default dashboards, history columns read-only + reset), Notifications (moved)
- [ ] 2.3 Account: Profile & password (new, `me/password`), Access tokens, Sessions (`git mv` into `components/preferences/`); no ids shown (S6b item)
- [ ] 2.4 Connection & data: the API-key slot (neutral Save), sync status, Reset preferences (inline confirm), Reset layout (device split widths), export/import of my prefs; UserPlane's raw KV table deleted
- [ ] 2.5 Instant apply + header status line (`aria-live=polite`)
- [ ] 2.6 Identity chip menu: Preferences first for every auth state; Settings only with a settings write capability; signed-out sliders door (owner call §8.4 default)

## R3 the Settings shell
- [ ] 3.1 Routes `/settings/:topic?`, `/spaces/:spaceId/settings/:topic?`, `/projects/:projectId/settings/:topic?`; landing topics (org Defects, space General, project Report defaults)
- [ ] 3.2 Rail: scope select in the header (grouped, searchable), grouped topics filtered by scope in canonical order (DESIGN.md §3.1 table), router-link items, compact master-detail below 768px
- [ ] 3.3 `SettingsSection`, `SettingRow` (2fr/3fr grid, stack below 720px), `SettingsSaveBar` (dirty-only, Discard/Save, "Saved" fade); dirty sections on the layer-stack dirty contract (BLOCKED fallback if add-design-system S2 is absent)
- [ ] 3.4 Read-only rendering for non-writers (disabled controls + one caption, never a 403 wall)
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
- [ ] 5.3 Journeys: `settings-ia.e2e.ts` (doors, scope switch, legacy redirects, read-only member, dirty-leave ask), `settings-prefs-sync.e2e.ts` (two contexts one user: visibility refresh; offline pending wins; sign-out shows local)
- [ ] 5.4 Docs screenshots refreshed; spec deltas merged on archive
