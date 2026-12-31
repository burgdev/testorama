<script setup lang="ts">
/**
 * App shell: left nav + top bar.
 *
 * Topbar (openspec add-ui-nav + direction doc §3): breadcrumb (All
 * projects → project → section), the theme toggle, and the user chip
 * (keyed/anonymous → Settings). It carries no filter (add-ui-page-anatomy
 * D1): a list renders its TorFilter inside its own TorFilterBar.
 * Naive UI is themed through themeOverrides that point at the SAME CSS
 * vars the chrome uses (brand.css) — one source of truth per scheme.
 */
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NConfigProvider,
  NDropdown,
  NSelect,
  darkTheme,
  type GlobalThemeOverrides,
} from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import IdentityCluster from '@/components/nav/IdentityCluster.vue'
import ToastStack from '@/components/ToastStack.vue'
import NavBadge from '@/components/nav/NavBadge.vue'
import { badgeText } from '@/components/nav/NavBadge.vue'
import NavInfoItem from '@/components/nav/NavInfoItem.vue'
import SpaceGlyph from '@/components/nav/SpaceGlyph.vue'
import BottomBar from '@/components/nav/BottomBar.vue'
import type { BottomTab } from '@/components/nav/bottomBar.types'
import RunSwitcher from '@/components/report/RunSwitcher.vue'
import type { SwitchRun } from '@/components/report/runSwitcher.types'
import { useTheme } from '@/composables/useTheme'
import { usePageTitle } from '@/composables/usePageTitle'
import { useProjectsStore } from '@/stores/projects'
import { useDashboardsStore } from '@/stores/dashboards'
import { useAuthStore } from '@/stores/auth'
import { useRunContextStore } from '@/stores/runContext'
import { BADGE_POLL_MS, badgeUserId, useNavBadgesStore } from '@/stores/navBadges'
import { usePref, usePrefsStore } from '@/stores/prefs'
import { NAV_ITEMS, FIRST_SECTION, PROJECT_SECTIONS, sectionRouteOf, projectLabel } from '@/lib/nav'
import { ENTITY_GLYPH } from '@/lib/glyphs'
import { GENERAL_SPACE, GENERAL_SPACE_LABEL, resolveSpaceScope, spaceSegmentOf, useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { safeNext } from '@/lib/safeUrl'
import { isOffProject, useShellProject } from '@/lib/shellProject'
import { unauthorizedUnderGuard } from '@/lib/refusedSession'
import { chromeOf } from '@/lib/chromeFlags'
import { shortId } from '@/lib/entityId'
import { useZen } from '@/composables/useZen'
import { replayBlockedTraversal, clearBlockedTraversal } from '@/composables/useLayerRouter'
import { setDirtyDiscardHook, setDirtyKeepHook, openLayers } from '@/components/ui/layers'
import { installGlobalKeys, installKeyRegistry, keyHelp, type GoPlace } from '@/components/ui/keys'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorZenPill from '@/components/ui/TorZenPill.vue'
import { storedKey } from '@/api/client'
import { STATUS_PALETTE } from '@/styles/statusPalette'

/** ONE GLYPH GRID (fix-nav-selectors): every rail glyph renders at this
 * px size in BOTH states — the JS twin of --tor-nav-glyph. The
 * toggle between expanded and mini must change neither a glyph's size
 * nor its position: the icons never “grow” into the wider rail. The
 * size is the icon ladder's `l` rung (20 — fix-icon-consistency 2.6:
 * the rail's 18 was off-ladder; TorIcon's `size` is typed to the
 * ladder, so this constant must name a rung). */
const NAV_GLYPH = 20

const { resolved } = useTheme()
const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()
const dashboardsStore = useDashboardsStore()
const auth = useAuthStore()

const project = computed(() => (route.params.project as string) ?? '')
const hasKey = ref(!!storedKey())
// the browser tab's title (openspec add-page-titles R3): this one call,
// in the component that renders the shell and the bare branch alike
usePageTitle()
const runContext = useRunContextStore()

// ── THE ONE PROJECT BEHIND THE SHELL (refine-shell-and-tables R1): the
// rail's links, their badges, the `g` keys and the links to Settings read
// this one answer (lib/shellProject.ts)
const shellProject = useShellProject()

// ── nav badges (lane G6): ONE aggregate poll per effective project ──
const badges = useNavBadgesStore()
function refreshBadges() {
  // wait for the auth probe (fix round): binding before the profile
  // loads stamps and polls under the WRONG identity — 'anon' for a
  // signed-in user — and the reload's first counts arrive keyed to a
  // stamp set that isn't theirs
  if (auth.status === 'loading') return
  const prevUid = badges.userId
  badges.setUser(badgeUserId(auth.profile))
  // identity settled mid-visit: re-stamp the CURRENT surface (fix
  // round). A deep link/reload on /testruns runs the route watcher
  // BEFORE the profile exists — its markVisited hit the empty identity
  // and was dropped, so the badge survived the very visit that should
  // have cleared it. Only on identity CHANGE: polls never re-stamp.
  if (prevUid !== badges.userId) {
    const surface = VISIT_SECTIONS[String(route.name)]
    if (surface) badges.markVisited(surface)
  }
  // no project is a switch too: the store clears the counts and asks nothing
  void badges.load(shellProject.value)
}
let badgeTimer: ReturnType<typeof setInterval> | undefined
/** visit-clears (the G6 semantics): landing on a surface stamps it — the
 *  same section mapping isActive uses, so what the badge points at is
 *  exactly what clears it. Defects stay sticky; storage is state. */
const VISIT_SECTIONS: Record<string, 'testruns' | 'cases'> = {
  testruns: 'testruns',
  'testrun-report': 'testruns',
  'testrun-compare': 'testruns',
  cases: 'cases',
  'case-detail': 'cases',
  'case-metrics': 'cases',
}
watch(
  () => route.name,
  (name) => {
    const surface = VISIT_SECTIONS[String(name)]
    if (surface) badges.markVisited(surface)
  },
  { immediate: true },
)
watch(shellProject, refreshBadges)
watch(
  // profile AND status: a signed-out settle (profile stays null) must
  // re-run refreshBadges too — the profile-only watcher never fired
  () => [auth.profile, auth.status],
  () => refreshBadges(), // identity change: new stamp set + counts
)

/** the collapsible nav (item 5): mini = logo + icons. R1: the
 *  registered `nav_collapsed` DEVICE pref (owner call §8.3 — a laptop
 *  and a 27" monitor want different answers; local-first bucket, no
 *  sync) through the ONE store */
const navCollapsedPref = usePref('nav_collapsed')
const navCollapsed = computed(() => navCollapsedPref.value.value)
function setNavCollapsed(v: boolean) {
  navCollapsedPref.set(v)
}
const prefsStore = usePrefsStore()

/** ONE rail law, TWO triggers (fix round, blocking): the CSS breakpoint
 *  already renders the mini treatment at the NARROW tier (≤1023px), but
 *  the COMPONENTS (badge dot vs chip, the info button vs inline text)
 *  and the .mini class followed the PREF alone — a narrow viewport got
 *  a 56px rail with expanded-chrome children (chips, the inline info
 *  text). railMini is the union: the pref OR the viewport — the rail
 *  is mini at BOTH tiers below wide (narrow AND compact: a 390 phone
 *  is compact, not narrow, and it still gets the mini rail today —
 *  the compact bottom bar is R2), so the component state keys on
 *  !wide, the exact range of the CSS rule below with no band gaps.
 *  The tier line is lib/viewport.ts's (Block 0 R1): the rail goes
 *  mini on the SAME 1023px line the panes change posture on (owner
 *  decision D2: shell and panes change posture together — 861–1023
 *  changes, the 1440 desktop is untouched). */
const { wide, compact } = useViewport()
const railMini = computed(() => navCollapsed.value || !wide.value)

/** ONE SHELL (fix-one-shell, the audit's M4): the breadcrumb ALWAYS
 *  lives in the top bar — the split views (report, compare, defects)
 *  no longer hide it to carry their own in-pane trail; their panes
 *  start BELOW the topbar, and the trail's run tail (the report's run
 *  switcher) renders HERE as a peer of the project and dashboard
 *  selects. `meta.hideCrumbs` stays as the general hook for a surface
 *  that genuinely owns its whole chrome. */
const hideCrumbs = computed(() => route.meta.hideCrumbs === true)

/** embed mode (add-metric-history slice 2 + add-design-system §7.4):
 *  the chrome table lives in `lib/chromeFlags.ts` — THE one place
 *  that knows what `?embed=1`, `meta.bare`, the report's `?nav=0`
 *  (the external embed contract) and the zen aliases mean per route.
 *  S-N moved the board and defect-detail `?nav=0` clauses OUT of the
 *  embed branch: those routes now render the FULL shell in zen
 *  (`.shell.is-zen` hides the chrome) instead of the bare embed
 *  shell — the aliases are read in place, never rewritten (§7.4),
 *  and the surfaces' own old readers keep running until their zones
 *  rewire them (S4/S6b; the §7.4 phase C→E gap, stated). */
const chrome = computed(() => chromeOf(route))
const embedMode = computed(() => chrome.value.embed)

/* ZEN (§7.6): a flag on the same route, NEVER an input to embedMode —
 * any flag that crossed App.vue's v-if/v-else branches would remount
 * the whole surface. The `.shell.is-zen` class hides the side nav,
 * the top bar and the bottom bar only; <main> and its <router-view>
 * stay at the same position in the tree, so selection, tabs, filters
 * and scroll survive entering and exiting. Zen inside embed is a
 * no-op: embed already has no chrome, and the pill is not rendered. */
const zen = useZen()
const zenActive = computed(() => zen.active.value && !embedMode.value)

/* ── THE §8.3 GLOBAL KEYS (S-N) ─────────────────────────────────────
 * The registry + the grammar live in ui/keys.ts; the ACTIONS are
 * injected here (the shell owns the help dialog, the filter focus
 * and the router). installGlobalKeys registers `?` help, `/` filter,
 * `f` zen, the `g`-go places and the reserved Ctrl/Cmd+K.
 *
 * THE INTERIM ROUTE GATE (the fix-round amendment to §7.6/§8.3): the
 * defects + compare surfaces still run their OWN pre-registry window
 * keymaps (components/defects/keymap.ts — DefectsView installs it on
 * both the list and the detail routes — and report/compare's
 * CompareShell + CompareFilterBar), and their letters collide with
 * the §8.3 grammar: `f` is MARK-FIXED on a defect detail, `/`
 * focuses the compare filter, the `g` letters are compare verbs
 * (`b` sets the base). Until those zones adopt the registry (S4's
 * defects slice, S6's compare slice), the global single keys + `g`
 * sequences gate OFF on their routes — one key, one action, the
 * surface's own. */
// S6 re-ruled the compare free keys (§7.6/§8.3's interim gate): the
// compare verbs registered into ui/keys.ts with CompareShell, so the
// compare routes leave the legacy set and the global grammar
// (`f` zen, `?` help, `/` filter, `g` go) is live there. The defects
// routes stay gated until S4 lands its registry adoption.
// S4 HAS LANDED IT (the F-RE-RULING): the defects keymap registers
// through ui/keys.ts (scope 'surface' — its letters win over the
// global grammar: `f` marks a defect fixed while one is open and
// falls through to zen on the bare registry; `?` opens the surface's
// generated sheet). The legacy set is EMPTY — S7 deletes it with the
// last pre-registry listener.
const LEGACY_KEYMAP_ROUTES = new Set<string>([])
const helpOpen = ref(false)
const helpGroups = computed(() => keyHelp())

/** `/` focuses the surface filter: the page's own TorFilter, found by
 *  its input's testid (add-ui-page-anatomy D1: the top bar carries no
 *  filter; a surface without one has nothing to focus) */
function focusSurfaceFilter(): void {
  const input = document.querySelector<HTMLInputElement>(
    '[data-testid="tor-filter-input"], [data-testid="filter-input"]',
  )
  input?.focus()
}

/** `g <letter>` — the go-to places (§8.3's grammar), project-scoped
 *  like every shell nav target */
function goToPlace(place: GoPlace): void {
  const names: Record<GoPlace, string> = {
    testruns: 'testruns',
    defects: 'defects',
    testcases: 'cases',
    boards: 'dashboards',
    milestones: 'milestones',
  }
  const p = shellProject.value
  if (!p) return
  void router.push({ name: names[place], params: projectParams(p) })
}

installGlobalKeys({
  help: () => {
    helpOpen.value = true
  },
  filter: focusSurfaceFilter,
  zen: () => zen.toggle(),
  zenEsc: () => zenActive.value && openLayers().length === 0,
  goTo: goToPlace,
  yieldSurface: () => LEGACY_KEYMAP_ROUTES.has(String(route.name ?? '')),
})

// ── blocker #1 (ux-overhaul): Settings opens the CURRENT project ──────
/** every Settings entry point (nav item, user menu, identity chips)
 *  routes through here: the target carries ?project= so the settings
 *  view lands on the user's project scope */
function openSettings() {
  const query: Record<string, string> = shellProject.value ? { project: shellProject.value } : {}
  router.push({ name: 'settings', query })
}

/**
 * Picker options grouped by space (add-spaces): space buckets in server
 * order (the API sorts spaces position/name), ungrouped projects LAST.
 * A spaceless install keeps the flat list — no single "Ungrouped" group
 * wrapping everything (the pre-spaces look).
 */
const projectOptions = computed<
  Array<{ label: string; value: string } | { type: 'group'; label: string; key: string; children: { label: string; value: string }[] }>
>(() => {
  const rows = projects.items.map((p) => ({
    label: projectLabel(p.id, projects.items),
    value: p.id,
    spaceName: p.spaceName ?? '',
    spaceId: p.spaceId ?? '',
  }))
  if (!rows.some((r) => r.spaceName !== '')) return rows.map(({ spaceName: _s, ...r }) => r)
  const groups: { type: 'group'; label: string; key: string; children: { label: string; value: string }[] }[] = []
  const bySpace = new Map<string, { label: string; children: { label: string; value: string }[] }>()
  const ungrouped: { label: string; value: string }[] = []
  for (const r of rows) {
    if (r.spaceId === '') ungrouped.push({ label: r.label, value: r.value })
    else {
      // bucket by spaceId (same-name spaces must not merge); first-seen
      // order follows the server's space ordering of the listing
      const bucket = bySpace.get(r.spaceId) ?? { label: r.spaceName, children: [] as { label: string; value: string }[] }
      bucket.children.push({ label: r.label, value: r.value })
      bySpace.set(r.spaceId, bucket)
    }
  }
  for (const [id, { label, children }] of bySpace) groups.push({ type: 'group', label, key: `space:${id}`, children })
  if (ungrouped.length) groups.push({ type: 'group', label: 'Ungrouped', key: 'space:__none', children: ungrouped })
  return groups
})

const { projectParams } = useSpaceNav()

// ── the space selector (add-spaces-first-class, the owner ruling: ────
// "Above dashboards (on the left menu) I want to select my space (if
// more than one)") — the spaces of the visibility-scoped projects
// listing, in its order; ungrouped projects answer the reserved
// "general" segment (the default space). ONE space: no selector — the
// space still rides every URL. Switching navigates to the new space's
// landing (SpaceView — member projects + aggregate health).
const spaceOptions = computed(() => {
  const byKey = new Map<string, { key: string; value: string; label: string; iconUrl?: string }>()
  for (const p of projects.items) {
    const key = p.spaceId || GENERAL_SPACE
    if (!byKey.has(key))
      byKey.set(key, {
        key,
        value: key,
        label: p.spaceId ? p.spaceName || p.spaceId : GENERAL_SPACE_LABEL,
        // the space's icon URL rides the listing (fix-nav-selectors);
        // the first member carries it — one space, one mark
        iconUrl: p.spaceIcon || undefined,
      })
  }
  return [...byKey.values()]
})
/** the NSelect option rows (and the trigger's selected label) render
 *  the space's MARK — the uploaded icon or the first letter — through
 *  the same SpaceGlyph grammar (the owner's [A] ruling) */
function renderSpaceLabel(option: { label?: string; iconUrl?: string }) {
  return h('span', { class: 'space-option' }, [
    h(SpaceGlyph, { label: option.label ?? '', iconUrl: option.iconUrl ?? '' }),
    h('span', { class: 'space-option-label' }, option.label ?? ''),
  ])
}
/** the ACTIVE space: the current route's segment when it names an
 *  option, else the current project's OWN space — global pages with no
 *  space in scope select nothing. The segment is resolved through the
 *  listing first (fix-space-slug, the opaque-segment law): a
 *  slug-healed URL (the server canonicalizes space segments to slugs
 *  on reload) resolves to its space id, so the highlight holds on the
 *  space LANDING too — not only on project-scoped routes where the
 *  project's own space derives it. */
const currentSpace = computed(() => {
  const seg = route.params.spaceId ? String(route.params.spaceId) : ''
  const segScope = seg ? resolveSpaceScope(seg, projects.items) : ''
  if (segScope && spaceOptions.value.some((o) => o.value === segScope)) return segScope
  const p = route.params.project ? String(route.params.project) : ''
  if (!p) return ''
  const derived = spaceSegmentOf(p, projects.items)
  return spaceOptions.value.some((o) => o.value === derived) ? derived : ''
})
const currentSpaceLabel = computed(
  () => spaceOptions.value.find((o) => o.value === currentSpace.value)?.label ?? '',
)
function switchSpace(id: string | number | null) {
  const v = id === null ? '' : String(id)
  if (!v || v === currentSpace.value) return
  void router.push({ name: 'space', params: { spaceId: v } })
}

/** THE SWITCHER'S MENU WIDTH (fix-mobile-parity-2, the owner's
 *  report 1: "Project dropdown on mobile too small"): Naive defaults
 *  consistentMenuWidth=true, so the menu COPIES the trigger's width —
 *  and the compact trail's .crumb-project collapses to ~73px (18% of
 *  a 390 screen; every name died at "de…"). consistent=false drops
 *  VFollower's width lock — the panel then sizes to its content,
 *  clamped here to min(90vw, max-content) with a 240px floor. NOTE:
 *  turning the prop off also disables the menu's virtual scroll
 *  (Select gates it on the consistent width) — fine for a project
 *  list; row ellipsis + the ≥44px touch targets ride the UNSCOPED
 *  CSS beside .switcher-all.
 *
 *  S-C1's implementation fix (audit fix-audit-cluster-1, the
 *  fix-candidates' named fix shape): the menuProps WIDTH key never
 *  survives Naive's style binding (only the min-width half rendered
 *  — the menu measured 859px on a 390 viewport, unclamped). The
 *  width now rides the UNSCOPED .tor-switcher-menu rule below; the
 *  style key stays ONLY as the min-width half it always rendered. */
const switcherMenuProps = {
  class: 'tor-switcher-menu',
  style: { minWidth: '240px' },
}

/** THE DASHBOARD SWITCHER'S MENU WIDTH (audit S-C4,
 *  fix-audit-cluster-1): same crumb family, same content-sized law
 *  as the project switcher above — consistentMenuWidth defaults true
 *  and copies the collapsed trigger's width (the 390 cells measured
 *  38vw, every board name dying at "Re…"). The width rides an
 *  UNSCOPED class rule, NOT the menuProps style key: the audit's
 *  S-C1 finding proved Naive drops that key at render (only the
 *  min-width half survives) — the class route is the one that
 *  renders. */
const dashboardMenuProps = {
  class: 'tor-dswitch-menu',
}

function switchProject(id: string | null) {
  if (!id) return
  // blocker #4 (ux-overhaul): the landing must be a project-scoped
  // SECTION LIST — a detail view maps to its section first
  // (sectionRouteOf: the old testrunId/caseId is not this project's)
  // and any route without a :project scope (the spaces overview
  // /spaces/:spaceId, the projects overview, settings, storage, an
  // unknown name) opens the new project at its landing section (§1.2).
  // The SPACE segment follows the target project (add-spaces-first-
  // class): switching projects switches spaces when the target lives
  // in another one
  const target = sectionRouteOf(route.name as string)
  router.push({
    name: PROJECT_SECTIONS.has(target) ? target : FIRST_SECTION,
    params: projectParams(id),
    query: {},
  })
}

/** nav hrefs need a project even on the landing (no :project param):
 *  they open the shell's one project (lib/shellProject.ts: the address,
 *  Settings' ?project=, the remembered one, the first listed), else back
 *  to the landing.
 *  Built via router.resolve({name, params}) — the router's own truth:
 *  route NAME ≠ URL segment (cases → /testcases), so hand-concatenated
 *  paths 404 on the first mismatch (the 'Test cases' NotFound bug). */
function navTarget(item: { name: string; global?: boolean }): string {
  // Settings is project-wired (blocker #1): the nav href carries
  // ?project= so the rail item agrees with the user menu and the
  // identity chips on what Settings opens
  if (item.global) {
    if (item.name === 'settings' && shellProject.value)
      return router.resolve({ name: item.name, query: { project: shellProject.value } }).href
    return router.resolve({ name: item.name }).href
  }
  // review minor 3: section links open the SAME project every other
  // shell surface agrees on (the one chain), never a silent items[0]
  // behind the user's working project. The space segment follows that
  // project (add-spaces-first-class)
  const p = shellProject.value
  return p ? router.resolve({ name: item.name, params: projectParams(p) }).href : '/projects'
}

// ── the nav split (UX batch 2): main sections first, Storage + the
// personal pages (Preferences, Settings) as the separated "not commonly
// used" tail pinned at the rail's bottom
/** the PERSONAL row, first of the tail (fix-mobile-prefs-settings, the
 *  owner's "I want a preferences menu entry as well" + "I dont see
 *  it"; fix-micro-2026-12-04, the owner's ruling of 2026-12-03:
 *  "on desktop it is not on the left nav bar .. (where settings is
 *  as well)"): the preferences home rides the tail ABOVE Settings on
 *  the rail at EVERY tier (the wide rail included) and so in the More
 *  sheet too, in EVERY auth state (anonymous included: the page + the
 *  local prefs bucket are the whole point). This REVERSES the earlier
 *  ruling that the wide rail keeps its shape and desktop discovers
 *  Preferences through the identity menu (userMenu below): that menu
 *  renders for a signed-in user only (nav/IdentityCluster), so on an
 *  auth=none server and for a signed-out visitor Preferences had no
 *  desktop entry at all. The person glyph `user`: the personal-home
 *  noun the identity cluster below the rail already carries; the gear
 *  stays Settings' alone (two gears in one list would read as
 *  duplicates). */
const TAIL_PREFERENCES: (typeof NAV_ITEMS)[number] = { name: 'preferences', label: 'Preferences', icon: 'user', global: true }
const TAIL_SETTINGS: (typeof NAV_ITEMS)[number] = { name: 'settings', label: 'Settings', icon: ENTITY_GLYPH.settings, global: true }
const mainNavItems = computed(() => NAV_ITEMS.filter((i) => !i.global))
// the tail's personal order: Preferences ABOVE Settings (the identity
// menu's own order; one nav law across the rail, the More sheet and the menu)
const tailNavItems = computed(() => [...NAV_ITEMS.filter((i) => i.global), TAIL_PREFERENCES, TAIL_SETTINGS])
function isNavActive(item: { name: string }): boolean {
  return item.name === 'settings' ? route.name === 'settings' : isActive(item.name)
}

/** THE RAIL NAMES THE PROJECT (refine-shell-and-tables R3): on a page
 *  without a project in its address. The name is the listing's, never an
 *  id: unread, or an id it does not list, leaves the name empty */
const offProject = computed(() => isOffProject(route))
const railProjectName = computed(() =>
  offProject.value ? (projects.items.find((p) => p.id === shellProject.value)?.name ?? '') : '',
)
/** the line stands on the expanded rail alone; its room is held while
 *  the listing is unread, and there is none when there is no project */
const showRailProject = computed(
  () => offProject.value && !railMini.value && (!projects.loaded || !!shellProject.value),
)

/** the COMPACT nav (Block 0 R2, owner decision D1 — the bottom bar):
 *  the same items, hrefs, active law, and badge grammar as the rail,
 *  pre-resolved into tab rows for nav/BottomBar.vue. THE FIVE-ITEM
 *  RULE (B0R2-01, fix-nav-selectors): the bar holds FOUR section tabs
 *  + More — Dashboards, Test runs, Test cases, Defects, More — with
 *  Milestones in the More sheet and every label FULL (never truncated;
 *  the measured “Dashboar…” at 390 was the defect). The rail's tail
 *  (Storage + Preferences + Settings) rides the More sheet with it, in
 *  the rail's order: ONE list (tailNavItems), never a second append. */
function toBottomTab(item: (typeof NAV_ITEMS)[number]): BottomTab {
  return {
    name: item.name,
    label: item.label,
    icon: item.icon,
    href: navTarget(item),
    active: isNavActive(item),
    aria: navAriaLabel(item),
    title: navTitle(item),
    badges: badges.badgesFor(item.name),
  }
}
const BOTTOM_MORE_SECTIONS = new Set(['milestones'])
const bottomTabs = computed<BottomTab[]>(() =>
  mainNavItems.value.filter((i) => !BOTTOM_MORE_SECTIONS.has(i.name)).map(toBottomTab),
)
const bottomMoreTabs = computed<BottomTab[]>(() => [
  ...mainNavItems.value.filter((i) => BOTTOM_MORE_SECTIONS.has(i.name)),
  ...tailNavItems.value,
].map(toBottomTab))

/** the accessible name of one nav item: label + every badge's shown
 *  form, then every badge's meaning — the DOT (mini) and the chips
 *  (expanded) are aria-hidden, so the LINK carries the full sense. ONE
 *  form at every count (fix round, the opus review P2-3); the defect
 *  rail joins BOTH lanes.
 *
 *  THE SHOWN FORMS RIDE RIGHT BEHIND THE LABEL (fix round, R1 — the
 *  live serious `label-content-name-mismatch` on the Defects item,
 *  WCAG 2.5.3): axe reads the row's visible text — the label and the
 *  chip's digits, glued by the DOM into e.g. "Defects99+99+" — and
 *  requires those words INSIDE the accessible name, contiguously. The
 *  old words-only name ("Defects, 150 open defects, 1211 suggestions")
 *  splits them (tokens defects/99/99 vs defects/150/open/…), and no
 *  words-only form can ever contain the glued token, so the row also
 *  renders ONE plain space between the label and the badge cluster (a
 *  whitespace-only flex item never renders; see the template). The name
 *  is therefore: label, then the shown (capped) numbers, then the
 *  counts in words — "Defects 99+ 99+: 150 open defects, 1211
 *  suggestions" — which contains the visible text exactly and keeps
 *  the full meaning. The badge's shown text is badgeText (NavBadge.vue):
 *  ONE capping rule, two readers. */
function navAriaLabel(item: { name: string; label: string }): string {
  const list = badges.badgesFor(item.name)
  if (list.length === 0) return item.label
  const shown = list.map((b) => badgeText(b)).join(' ')
  const words = list.map((b) => b.aria).join(', ')
  return `${item.label} ${shown}: ${words}`
}

/** the link's HOVER TOOLTIP (fix round 2, R2-F2): the WORDS ONLY — a
 *  mouse user hovering the label already sees the numbers on screen;
 *  repeating the shown forms (the screen-reader string) is noise there.
 *  The accessible name keeps them (2.5.3 needs the visible text inside
 *  it); the tooltip is for humans. */
function navTitle(item: { name: string; label: string; global?: boolean }): string {
  // away from a project an entry that opens one names it (R4): all the
  // mini rail and the bar have to say which
  const label = !item.global && railProjectName.value ? `${item.label} · ${railProjectName.value}` : item.label
  const list = badges.badgesFor(item.name)
  if (list.length === 0) return label
  return `${label}, ${list.map((b) => b.aria).join(', ')}`
}

/** nav highlight (ux-overhaul #7): a detail view highlights its
 *  section — derived from the SAME DETAIL_SECTIONS map the project
 *  switcher uses, so defect-detail, defect-compare, case-metrics and
 *  the direct compare keep their highlight (and crumb section)
 *  instead of dropping it; section routes highlight themselves
 *  (sectionRouteOf passes them through unchanged) */
function isActive(name?: string): boolean {
  if (!name) return false
  return sectionRouteOf(String(route.name)) === name
}

const sectionLabel = computed(() => {
  if (route.name === 'settings') return 'Settings'
  // Preferences is no NAV_ITEM either: its own plain leaf, as Settings has
  if (route.name === 'preferences') return 'Preferences'
  const item = NAV_ITEMS.find((i) => isActive(i.name))
  return item?.label ?? ''
})

// ── the board crumb segments (UX batch 2–4): on a board route the
// section segment becomes a LINK into the dashboards section (charts
// icon, same weight as the Projects root) and a FOURTH segment — the
// dashboard selector — shows the active board's name (all visible
// boards in the dropdown; selecting navigates). On board-edit the
// fourth segment stays the board name (edit is the shell's state)
const onBoard = computed(() => route.name === 'board' || route.name === 'board-edit')
const dashboardId = computed(() => (route.params.dashboardId as string) ?? '')
const boardOptions = computed(() => {
  const list = dashboardsStore.projects[project.value]?.list ?? []
  return [...list]
    .sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
    .map((d) => ({ label: d.doc?.name ?? d.name, value: d.id }))
})
function switchBoard(id: string | null) {
  if (!id || !project.value) return
  void router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: id } })
}

/** THE COMPACT CRUMB COMPRESSION (Block 0 R2, §2.2): at ≤640 the trail
 *  reads [Projects icon] / [project select] / … / [last segment] — the
 *  middle folds behind one ellipsis when a TAIL follows the section
 *  (the report's run switcher, the compare run + Compare leaf, the
 *  board's dashboard select). On plain section routes the section
 *  leaf IS the last segment and stays. Every visible segment keeps
 *  its title; the ellipsis carries the folded labels as its title.
 *  E2 (fix-ux-escalations): at compact the BOARD tail yields to the
 *  page's h1 (the name reads once) — no tail, no ellipsis; the
 *  section link is the trail's last segment instead. */
const crumbHasTail = computed(
  () =>
    (!!project.value && onReport.value) ||
    (!!project.value && onCompare.value && !!reportRunId.value) ||
    (!compact.value && onBoard.value && boardOptions.value.length > 0),
)
const crumbEllipsisTitle = computed(() => {
  const parts: string[] = []
  if (sectionLabel.value) parts.push(sectionLabel.value)
  if (project.value && onCompare.value && reportRunId.value) parts.push(compareRunCited.value)
  return parts.join(' / ')
})

// ── the run segment (fix-one-shell M4): the trail's tail on run-scoped
// routes. The REPORT's tail is the RunSwitcher itself — a control, the
// same grammar as the project/dashboard selects beside it; the COMPARE
// trail names the current run as a link into its report, then the
// Compare leaf. The run's loaded detail comes from the runContext
// store (id-keyed: the views fetch it, the shell reads it; until it
// lands, and when it fails, the run is named by its short id, the full
// id in the title: openspec fix-loading-states R5).
const onReport = computed(() => route.name === 'testrun-report')
const onCompare = computed(() => route.name === 'testrun-compare')
const showHiddenRoute = computed(() => (route.query.show as string) === 'hidden')
const reportRunId = computed(() => (route.params.testrunId as string) ?? '')
const reportRunDetail = computed(() => runContext.byId[reportRunId.value] ?? null)
const compareRunName = computed(
  () => runContext.byId[reportRunId.value]?.title || runContext.byId[reportRunId.value]?.externalRef || '',
)
const compareRunTitle = computed(() => compareRunName.value || shortId('run', reportRunId.value))
/** the run as a title attribute cites it: an unnamed one by its full id too */
const compareRunCited = computed(
  () => compareRunName.value || `${compareRunTitle.value} (${reportRunId.value})`,
)
function switchToRun(r: SwitchRun) {
  if (r.id === reportRunId.value) return
  // the query rides along explicitly (show=hidden keeps the maintainer
  // view across the switch; vue-router does not inherit it)
  void router.push({
    name: 'testrun-report',
    params: { ...projectParams(project.value), testrunId: r.id },
    query: { ...route.query },
  })
}

/** theme overrides: surface/typography slots read the shared CSS vars
 *  (they land verbatim in Naive's CSS), but the COLOR family goes through
 *  seemly's rgba parser, which cannot resolve var() — those get real hex
 *  per scheme from the same brand ramp (brand.css is the source).
 *  resolved drives the swap, so data-theme and Naive switch together.
 *  R0-c (audit cluster 2): the muted hexes follow the brand.css nudge
 *  (#5f6b6a → #596463 / #94a09f → #a2afae). I1 note: inputColor stays
 *  the VAR — the probe proved the var chain paints the NSelect fill
 *  (--n-color → --color-control-bg on .n-base-selection-label), so the
 *  brand.css rebind reaches Naive's fills without a hex feed. */
const BRAND: Record<'light' | 'dark', { primary: string; hover: string; active: string; muted: string }> = {
  light: { primary: '#046c73', hover: '#035b62', active: '#03565c', muted: '#596463' }, // teal-600 ramp + text-muted
  dark: { primary: '#1fa96c', hover: '#23b679', active: '#1a9665', muted: '#a2afae' }, // spring-600 ramp + text-muted
}

const overrides = computed<GlobalThemeOverrides>(() => {
  const brand = BRAND[resolved.value]
  const status = STATUS_PALETTE[resolved.value]
  return {
  common: {
    fontFamily: 'var(--tor-font-ui)',
    fontFamilyMono: 'var(--tor-font-mono)',
    // the type-scale bump (§6.3): Naive's three sizes follow the app
    // tokens — base 15, small 14, mini 13 (nothing renders below 12)
    fontSize: '15px',
    fontSizeSmall: '14px',
    fontSizeMini: '13px',
    borderRadius: '4px',
    borderRadiusSmall: '3px',
    primaryColor: brand.primary,
    primaryColorHover: brand.hover,
    primaryColorPressed: brand.active,
    primaryColorSuppl: brand.primary,
    textColorBase: 'var(--color-text-primary)',
    textColor1: 'var(--color-text-primary)',
    textColor2: 'var(--color-text-secondary)',
    textColor3: 'var(--color-text-muted)',
    bodyColor: 'var(--color-bg-canvas)',
    cardColor: 'var(--color-bg-primary)',
    modalColor: 'var(--color-bg-overlay)',
    popoverColor: 'var(--color-bg-overlay)',
    tableColor: 'var(--color-bg-primary)',
    inputColor: 'var(--color-control-bg)',
    actionColor: 'var(--color-bg-canvas)',
    // the placeholder hex seam (fix-b2-tokens B2-03): Naive's default
    // light placeholder measured 1.51:1 ("Please Select" on storage);
    // the muted hex rides the same documented seemly hex seam as the
    // status/brand colors above — covers NInput/NSelect/NDatePicker
    placeholderColor: brand.muted,
    placeholderColorDisabled: brand.muted,
    hoverColor: 'var(--color-row-bg-hover)',
    borderColor: 'var(--color-border-default)',
    dividerColor: 'var(--color-border-subtle)',
    // status hex (not var()): this family feeds seemly rgba() too — the
    // values come from the Allure palette per scheme (statusPalette.ts,
    // sourced from @allurereport/web-components — statuses stay Allure-true)
    errorColor: status.failed,
    warningColor: status.broken,
    successColor: status.passed,
    infoColor: brand.primary,
    focusColor: brand.primary,
  },
  // THE SELECT follows the control looks (openspec refine-control-look, R4):
  // live it is raised (inputColor above, through brand.css) with the house
  // border in both themes (Naive's dark theme makes its own transparent);
  // off it is the grey fill (base.css clears its border); the chevron and
  // the off words read the secondary ink. Naive writes these into CSS as
  // they stand, so tokens pass.
  Select: {
    peers: {
      InternalSelection: {
        border: '1px solid var(--color-border-default)',
        colorDisabled: 'var(--color-control-bg)',
        arrowColor: 'var(--color-text-secondary)',
        arrowColorDisabled: 'var(--color-text-secondary)',
        textColorDisabled: 'var(--color-text-secondary)',
        placeholderColorDisabled: 'var(--color-text-secondary)',
      },
    },
  },
  // The one Naive text field (the custom grouping's label key,
  // NAutoComplete) takes the same border: the dark theme's own is
  // transparent. The product never disables it.
  Input: {
    border: '1px solid var(--color-border-default)',
  },
  }
})

onMounted(async () => {
  // key-auth lifecycle: client dispatches tor:* window events
  window.addEventListener('tor:unauthorized', onUnauthorized)
  window.addEventListener('tor:keychange', onKeyChange)
  // THE KEY REGISTRY (§8.3, S-N): the one window listener + the §8.3
  // global grammar with App-injected actions (zen, help, filter, the
  // g-go places). `f` therefore works on EVERY surface from this
  // slice on, before any zone adopts the registry.
  installKeyRegistry()
  // the §7.3 replay rule: a dirty layer that closed after its ask
  // re-issues the blocked traversal through the binding's rule (wait
  // settled, then router.go(original delta) — never a push). The KEEP
  // hook is the other half (the fix round): "Keep editing" declines
  // the ask, and the blocked traversal it answered is no longer owed —
  // a later ✕-initiated Discard must never replay a dead delta.
  setDirtyDiscardHook(() => {
    void replayBlockedTraversal()
  })
  setDirtyKeepHook(() => {
    clearBlockedTraversal()
  })
  // (the rail's narrow trigger now rides useViewport — @/lib/viewport,
  // Block 0 R1: the shell and the panes change tier together)
  refreshBadges()
  // the ambient badge poll (60s, hidden tabs skip): the rail nudges,
  // it never races the live surfaces' own refreshes
  badgeTimer = setInterval(() => {
    if (document.visibilityState !== 'hidden') refreshBadges()
  }, BADGE_POLL_MS)
  await Promise.all([projects.load(), auth.load()])
})
onUnmounted(() => {
  window.removeEventListener('tor:unauthorized', onUnauthorized)
  window.removeEventListener('tor:keychange', onKeyChange)
  if (badgeTimer) clearInterval(badgeTimer)
})

/** remember the last visited project (§1.3): AppLanding's 2nd
 *  resolution step reads it when no user pref pins a default.
 *  IMMEDIATE: a direct entry (fresh load onto /projects/demo/…) counts
 *  as a project entry too (UX batch 5a — the write fires on EVERY
 *  project entry, initial load included). R1: the record is the
 *  device bucket's `_lastProject` (navigation memory, not a pref) */
watch(
  project,
  (p) => {
    if (!p) return
    prefsStore.setLastProject(p)
  },
  { immediate: true },
)

async function onUnauthorized(ev: Event) {
  // THE LOOP GUARD (openspec fix-report-viewer-session-cookie, design
  // §4): at most ONE automatic single sign-on redirect per page load.
  // When THIS page load arrived through the provider's return
  // (?sso=ok — the flag the login view's handler set), the pre-return
  // document already spent the budget: the shell probes /api/v1/me
  // ONCE before anything else, and a live session renders the
  // refused-session state instead of any redirect — a server-side
  // refusal can never turn into the SSO login loop again. A dead
  // session still reaches the honest door (the guard never blocks
  // re-authentication, only the loop); a probe already in flight
  // waits for its answer (neither door nor state).
  const verdict = await unauthorizedUnderGuard(ev)
  if (verdict === 'refused') return
  if (verdict === 'wait') return
  // the credential died (revoked session/key), or no SSO return rode
  // this page load: the identity door is the honest destination — it
  // re-probes and offers sign-in; ?next= returns
  // THE ADDRESS, never the current route (fix-login-door-next-lost): on
  // a hard load `route` is the router's START location until the first
  // navigation settles — after the route chunk's import — and the shell's
  // own probes answer inside that window; the router's history holds the
  // address the browser was given before the router has a route. Resolved
  // synchronously (resolve loads no component): the bounce never waits
  // for a chunk the reader will not see, and the door's own address is
  // never bounced. Not cached: every 401 reads where the reader is THEN
  const where = router.resolve(router.options.history.location)
  if (where.name !== 'login') {
    // safeNext (add-security-gates §web-hardening "No open redirects",
    // task 8.3): only a same-origin path rides in ?next= — a hostile
    // fullPath (`//host`, `/\host`) carries NO next and the consumer
    // falls back to its landing default instead of an off-origin ride
    const next = where.fullPath !== '/' ? safeNext(where.fullPath) : undefined
    router.push({ name: 'login', query: next ? { next } : {} })
  }
}
function onKeyChange() {
  hasKey.value = !!storedKey()
  projects.load(true)
  void auth.load()
}

/** the chip's display status: AUTH UNKNOWN renders the neutral
 *  anonymous chip (a blip must not flip the identity area to a login
 *  door on an auth=none server); it re-resolves when the probe
 *  answers */
const displayStatus = computed(() => (auth.status === 'unknown' ? 'anonymous' : auth.status))

/** the identity menu's items (login sessions): PREFERENCES first (the
 *  owner's ask — above Settings, for every auth state), Settings only
 *  with a settings write capability (add-settings-redesign §3.1), then
 *  Sign out, apart. Who is signed in is the head, passed beside them */
const userMenu = computed(() => [
  { key: 'preferences', label: 'Preferences' },
  ...(auth.canWriteSettings ? [{ key: 'settings', label: 'Settings' }] : []),
  { key: 'signout', label: 'Sign out', apart: true },
])

async function onUserMenu(key: string) {
  if (key === 'preferences') router.push({ name: 'preferences' })
  if (key === 'settings') openSettings()
  if (key === 'signout') {
    await auth.logout()
    router.push({ name: 'login' })
  }
}
</script>

<template>
  <NConfigProvider
    :theme="resolved === 'dark' ? darkTheme : null"
    :theme-overrides="overrides"
  >
    <!-- embed mode (?embed=1): the tier-2 iframe mount: content only -->
    <div
      v-if="embedMode"
      class="embed-shell"
    >
      <main id="main">
        <router-view />
      </main>
    </div>
    <div
      v-else
      :class="['shell', { 'mini-nav': railMini, 'is-zen': zenActive }]"
    >
      <a
        href="#main"
        class="skip-link"
      >Skip to content</a>
      <nav
        class="sidenav"
        :class="{ mini: railMini }"
        aria-label="Primary"
      >
        <div class="nav-head">
          <router-link
            class="brand tor-hit-square"
            to="/projects"
            aria-label="Testorama home (all projects)"
          >
            <!-- the color mark: the sidebar header is the one controlled brand
                 moment (DESIGN.md logo system); mono everywhere else. -->
            <img
              src="/logo.svg"
              width="24"
              height="24"
              alt=""
              aria-hidden="true"
            >
            <span class="brand-name">Testorama</span>
          </router-link>
          <!-- the collapse toggle (lane G1, user sketch 2026-11-08): the
               button STRADDLES the rail/content divider — a bordered
               circular affordance ON the line, vertically in the band
               between the logo and the project switcher row — never a
               bare glyph floating inside the rail. The double chevron
               points where the action goes (« collapses leftward, »
               expands rightward). THE HOUSE SQUARE (openspec
               fix-touch-floors-rest, lot 5, R9): under a finger the
               toggle answers over a centred 44 px square (tor-hit-square)
               with the rail expanded; collapsed, road A below -->
          <button
            class="collapse-toggle tor-hit-square"
            type="button"
            :aria-expanded="!navCollapsed"
            :aria-label="navCollapsed ? 'Expand the navigation' : 'Collapse to icons'"
            :title="navCollapsed ? 'Expand the navigation' : 'Collapse to icons'"
            data-testid="nav-collapse-toggle"
            @click="setNavCollapsed(!navCollapsed)"
          >
            <TorIcon
              :name="navCollapsed ? 'chevrons-right' : 'chevrons-left'"
              :size="16"
            />
          </button>
        </div>
        <!-- THE SPACE SELECTOR (add-spaces-first-class, the owner ruling:
             above Dashboards; only when the user has more than one space
             — one space keeps the URL segment but drops the control).
             Expanded: a labeled select in the rail's control grammar;
             mini: an icon button opening the same options (the rail's
             centered icon grammar). Switching lands on the space's own
             landing page. -->
        <div
          v-if="spaceOptions.length > 1"
          class="space-select"
          data-testid="space-selector"
        >
          <template v-if="!railMini">
            <span
              id="space-label"
              class="tor-sr"
            >Space</span>
            <NSelect
              :value="currentSpace || null"
              :options="spaceOptions"
              :render-label="renderSpaceLabel"
              placeholder="Select space"
              size="small"
              class="space-select-control"
              aria-labelledby="space-label"
              data-testid="space-switcher"
              @update:value="switchSpace"
            />
          </template>
          <NDropdown
            v-else
            :options="spaceOptions"
            trigger="click"
            placement="right-start"
            @select="switchSpace"
          >
            <button
              class="space-mini-btn tor-hit tor-hit-square"
              type="button"
              aria-label="Switch space"
              :title="currentSpaceLabel ? `Space: ${currentSpaceLabel} — switch space` : 'Switch space'"
              data-testid="space-switcher-mini"
            >
              <!-- the CURRENT space's mark (the uploaded icon or the first
                   letter — the owner's [A] ruling) on the same slot grid as
                   every rail glyph. NO corner chevron (owner round 3: "Space
                   dropdown arrow in mini view has a black border and is
                   barely visible. Not sure if arrow is needed"): the mini
                   tile IS the button — the affordance is the tile itself
                   (hover lift + the title carry it); the corner badge was
                   a second, noisier affordance stacked on the first -->
              <SpaceGlyph
                :label="currentSpaceLabel || '?'"
                :icon-url="spaceOptions.find((o) => o.value === currentSpace)?.iconUrl"
              />
            </button>
          </NDropdown>
        </div>
        <!-- the main items: expanded rows are icon + label + badge chip
             (owner round 2026-11-10: "Why is normal left navbar text right
             oriented? Should be left.") — ICON-FIRST like every standard
             rail: the glyph column leads at the left edge, the label
             reads from the left right after it, the chip stays beside
             the label (G6); this supersedes the 2026-11-09 right-anchor
             grammar. Mini keeps the ratified centered grammar (labels
             clip out of flow, chips unmount). The rail's middle section
             scrolls ITSELF (the head and the tail stay pinned — G2; the
             rail never scrolls as a whole, so nothing can ever overflow
             it horizontally — G5's scrollbar killer) -->
        <!-- the project the five entries open, on a page without one in
             its address (refine-shell-and-tables R3): text, outside the
             list, no control and no heading -->
        <p
          v-if="showRailProject"
          class="rail-project"
          :title="railProjectName || undefined"
          data-testid="rail-project"
        >
          {{ railProjectName }}
        </p>
        <ul
          class="nav-main"
          :aria-label="railProjectName || undefined"
        >
          <li
            v-for="item in mainNavItems"
            :key="item.label"
          >
            <!-- ICON-FIRST ROWS (owner round 2026-11-10: "Why is normal left navbar text right oriented? Should be left.", superseding the 2026-11-09 right-anchor grammar): [icon][label][chip] — the glyphs form one crisp column at the inline-start grid (the centerline law below), labels read left from it; the chip stays beside the label (G6). Mini keeps the same grid (labels clip out of flow, chips unmount). -->
            <router-link
              class="nav-item"
              :to="navTarget(item)"
              :class="isNavActive(item) ? 'active' : undefined"
              :aria-current="isNavActive(item) ? 'page' : undefined"
              :aria-label="navAriaLabel(item)"
              :title="navTitle(item)"
            >
              <span class="nav-icon">
                <TorIcon
                  :name="item.icon"
                  :size="NAV_GLYPH"
                />
                <!-- the DOTS live in the icon slot (mini only — the
                     user's dot-only ruling; Defects carries BOTH lanes:
                     open top-right, suggestions bottom-right); the
                     chips mount after the label -->
                <NavBadge
                  v-for="(b, i) in railMini ? badges.badgesFor(item.name) : []"
                  :key="`${b.level}-${i}`"
                  :badge="b"
                  mini
                />
              </span>
              <span class="nav-label">{{ item.label }}</span>{{ ' ' }}<!-- THE
                   VISIBLE-TEXT SPACE (fix round, R1): the interpolation
                   above is one plain space text node between the label
                   and the chips, so the row's visible text tokenizes
                   "Defects 99 99" instead of the glued "Defects99+99+"
                   axe could never match against any name; a
                   whitespace-only flex item renders nothing, so no
                   geometry moves -->
              <!-- the chips at the LABEL'S side (G6: count beside the
                   label, following it in the left-reading flow; the
                   defect rail's two lanes are one stadium badge) -->
              <span
                v-if="!railMini && badges.badgesFor(item.name).length"
                class="nav-badges"
              >
                <!-- ONE badge per item: the Defects item's two lanes
                     are one stadium (the first lane + its peer) -->
                <NavBadge
                  v-for="b in badges.badgesFor(item.name).slice(0, 1)"
                  :key="b.level"
                  :badge="b"
                  :peer="badges.badgesFor(item.name)[1]"
                />
              </span>
            </router-link>
          </li>
        </ul>
        <!-- the tail group (lane G2, the user ruling "settings and info
             needs to be on the bottom"): Storage + Preferences +
             Settings + the build info row, pinned to the rail's bottom
             above nothing else -->
        <ul
          class="nav-tail"
          data-testid="nav-tail"
        >
          <li class="nav-sep" />
          <li
            v-for="item in tailNavItems"
            :key="item.label"
          >
            <router-link
              class="nav-item"
              :to="navTarget(item)"
              :class="isNavActive(item) ? 'active' : undefined"
              :aria-current="isNavActive(item) ? 'page' : undefined"
              :aria-label="navAriaLabel(item)"
              :title="navTitle(item)"
            >
              <span class="nav-icon">
                <TorIcon
                  :name="item.icon"
                  :size="NAV_GLYPH"
                />
                <NavBadge
                  v-for="(b, i) in railMini ? badges.badgesFor(item.name) : []"
                  :key="`${b.level}-${i}`"
                  :badge="b"
                  mini
                />
              </span>
              <span class="nav-label">{{ item.label }}</span>{{ ' ' }}<span
                v-if="!railMini && badges.badgesFor(item.name).length"
                class="nav-badges"
              >
                <!-- ONE badge per item: the Defects item's two lanes
                     are one stadium (the first lane + its peer) -->
                <NavBadge
                  v-for="b in badges.badgesFor(item.name).slice(0, 1)"
                  :key="b.level"
                  :badge="b"
                  :peer="badges.badgesFor(item.name)[1]"
                />
              </span>
            </router-link>
          </li>
          <NavInfoItem :mini="railMini" />
        </ul>
      </nav>

      <header class="topbar">
        <!-- breadcrumb: All projects → project (selector) → section →
             the run tail on run-scoped routes. ONE SHELL (fix-one-shell
             M4): this trail renders on EVERY app route — the split views
             start below it, their panes carry no second breadcrumb. -->
        <nav
          v-if="!hideCrumbs"
          class="crumbs"
          aria-label="Breadcrumb"
        >
          <router-link
            class="crumb root tor-hit"
            to="/projects"
            title="All projects"
            :aria-label="compact ? 'All projects' : undefined"
          >
            <TorIcon
              name="projects"
              :size="14"
            />
            <!-- COMPACT (R2): the root folds to its icon — the label is
                 the first thing the width gives up, the title keeps it -->
            <span
              v-if="!compact"
              class="crumb-root-label"
            >Projects</span>
          </router-link>
          <!-- M10 (fix-one-shell): the project select exists ONLY where a
               project is in scope — on global pages the old disabled-
               looking "Select project" placeholder read as a broken
               control (the audit measured 1.51 contrast); the trail there
               is the root + the section leaf, and the rail/project cards
               remain the way in -->
          <span
            v-if="projectOptions.length && project"
            class="crumb-sep"
            aria-hidden="true"
          >/</span>
          <template v-if="projectOptions.length && project">
            <span
              id="project-label"
              class="tor-sr"
            >Project</span>
            <NSelect
              :value="project || null"
              :options="projectOptions"
              :placeholder="'Select project'"
              size="small"
              class="crumb-project"
              :consistent-menu-width="false"
              :menu-props="switcherMenuProps"
              aria-labelledby="project-label"
              data-testid="project-switcher"
              @update:value="switchProject"
            >
              <!-- the footer action (§1.2): the navbar is the ONE place
                   project selection happens — “All projects” keeps the
                   overview reachable now that the nav item is gone -->
              <template #action>
                <button
                  class="switcher-all"
                  type="button"
                  data-testid="switcher-all-projects"
                  @click="router.push({ name: 'dashboard' })"
                >
                  All projects
                </button>
              </template>
            </NSelect>
          </template>
          <!-- THE COMPACT ELLIPSIS (R2, the compression's fold): when a
               tail follows the section at ≤640, everything between the
               project select and the last segment collapses behind one
               muted … carrying the folded labels as its title -->
          <template v-if="compact && crumbHasTail">
            <span
              class="crumb-sep"
              aria-hidden="true"
            >/</span>
            <span
              class="crumb-ellipsis"
              aria-hidden="true"
              :title="crumbEllipsisTitle"
            >…</span>
          </template>
          <span
            v-if="sectionLabel && !(compact && crumbHasTail)"
            class="crumb-sep"
            aria-hidden="true"
          >/</span>
          <!-- UX batch 2b/2c/4: on a board route the section segment is a
               LINK into the dashboards section (charts icon, the same
               weight as the Projects root icon) and a FOURTH segment —
               the dashboard selector — carries the active board's name.
               Other sections keep the plain aria-current leaf. The leaf
               needs NO project in scope (M10): Settings and Storage name
               themselves after the root. COMPACT (R2): the section folds
               behind the ellipsis when a tail follows — the page's h1 and
               the active tab already carry it. E2 (fix-ux-escalations):
               at compact on a board there is no tail anymore (the board
               segment below yields to the h1), so the section LINK is
               the trail's last segment at every tier. -->
          <router-link
            v-if="sectionLabel && onBoard"
            class="crumb-section link tor-hit"
            :to="{ name: 'dashboards', params: projectParams(project) }"
          >
            <TorIcon
              :name="ENTITY_GLYPH.dashboards"
              :size="14"
            />
            <span class="crumb-label">{{ sectionLabel }}</span>
          </router-link>
          <span
            v-else-if="sectionLabel && !(compact && crumbHasTail)"
            class="crumb-section"
            aria-current="page"
          >{{ sectionLabel }}</span>
          <!-- the RUN TAIL (fix-one-shell M4): the report's trail ends in
               the RunSwitcher (the history-adjacent navigation, lifted
               from the report's own crumbbar — a control like the project
               and dashboard selects); the compare trail names the run as
               a link into its report, then the Compare leaf -->
          <template v-if="project && onReport">
            <span
              class="crumb-sep"
              aria-hidden="true"
            >/</span>
            <RunSwitcher
              class="crumb-run"
              :project="project"
              :current="reportRunId"
              :current-detail="reportRunDetail"
              :ref-scope="reportRunDetail?.externalRef || ''"
              :show-hidden="showHiddenRoute"
              @select="switchToRun"
            />
          </template>
          <template v-else-if="project && onCompare && reportRunId">
            <!-- COMPACT (R2): the run link is part of the folded middle —
                 the ellipsis's title carries it; the Compare leaf stays
                 as the trail's last segment -->
            <template v-if="!compact">
              <span
                class="crumb-sep"
                aria-hidden="true"
              >/</span>
              <router-link
                class="crumb-run-link tor-hit"
                :to="{ name: 'testrun-report', params: { ...projectParams(project), testrunId: reportRunId } }"
                :title="`Open the report of ${compareRunCited}`"
                data-testid="crumb-compare-run"
              ><span class="crumb-label">{{ compareRunTitle }}</span></router-link>
            </template>
            <span
              class="crumb-sep"
              aria-hidden="true"
            >/</span>
            <span
              class="crumb-section"
              aria-current="page"
            >Compare</span>
          </template>
          <!-- E2 (fix-ux-escalations): the board tail is the WIDE tier's —
               at compact the page's h1 names the board once and the
               trail ends at the Dashboards section link -->
          <template v-if="!compact && onBoard && boardOptions.length">
            <span
              class="crumb-sep"
              aria-hidden="true"
            >/</span>
            <span
              id="dashboard-label"
              class="tor-sr"
            >Dashboard</span>
            <NSelect
              :value="dashboardId || null"
              :options="boardOptions"
              size="small"
              class="crumb-project"
              aria-labelledby="dashboard-label"
              data-testid="dashboard-switcher"
              :consistent-menu-width="false"
              :menu-props="dashboardMenuProps"
              @update:value="switchBoard"
            />
          </template>
        </nav>

        <!-- no filter here (add-ui-page-anatomy D1): a list renders its
             TorFilter inside its own TorFilterBar, under its header -->
        <span class="topbar-spacer" />

        <IdentityCluster
          class="topbar-right"
          :status="displayStatus"
          :display-name="auth.displayName"
          :email="auth.profile?.user?.email"
          :roles="auth.rolesSummary"
          :key-name="auth.profile?.name"
          :menu-items="userMenu"
          @menu-select="onUserMenu"
          @open-settings="openSettings()"
          @sign-in="router.push({ name: 'login' })"
        />
      </header>

      <main
        id="main"
        class="content"
        :class="{ wide: route.meta.wide === true, uncapped: route.meta.uncapped === true }"
      >
        <router-view />
      </main>

      <!-- THE COMPACT NAV (Block 0 R2, owner decision D1 — CONFIRMED
           "Bottom bar", fable's drawer overridden): at ≤640 the rail
           leaves the grid (display:none below) and the bottom tab bar
           IS the primary nav — thumb-friendly, the rail's items and
           active grammar, safe-area padded. Mounted ONLY at compact so
           exactly one primary nav lives in the tree per tier. -->
      <BottomBar
        v-if="compact"
        class="shell-bottombar"
        :tabs="bottomTabs"
        :more="bottomMoreTabs"
        :space-options="spaceOptions.length > 1 ? spaceOptions : []"
        :current-space="currentSpace"
        @select-space="switchSpace"
      >
        <!-- fix-mobile-report ask 2: the identity/theme cluster's
             compact home (the More sheet) — the SAME chips the wide
             topbar carries, one implementation (IdentityCluster) -->
        <template #sheet-extra>
          <IdentityCluster
            :status="displayStatus"
            :display-name="auth.displayName"
            :email="auth.profile?.user?.email"
            :roles="auth.rolesSummary"
            :key-name="auth.profile?.name"
            :menu-items="userMenu"
            @menu-select="onUserMenu"
            @open-settings="openSettings()"
            @sign-in="router.push({ name: 'login' })"
          />
        </template>
      </BottomBar>
      <!-- ZEN (§7.6): the one explicit exit — fixed top right (bottom
           right above the safe area on compact), always in the tab
           order, idle-faded. Rendered ONLY in the full shell: zen
           inside embed is a no-op and the pill is not rendered. -->
      <TorZenPill
        v-if="zenActive"
        @exit="zen.exit()"
      />
    </div>
    <!-- THE `?` HELP SHEET (§8.3, the licensed help exception — a brief
         read about the app itself): GENERATED from the key registry, so
         it never drifts from the live bindings. -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line -->
    <TorDialog v-model:open="helpOpen" transient title="Keyboard help" :width="480" data-testid="tor-help-dialog">
      <div
        v-for="g in helpGroups"
        :key="g.group"
        class="tor-help-group"
      >
        <span class="tor-eyebrow">{{ g.group }}</span>
        <dl class="tor-help-list">
          <template
            v-for="e in g.entries"
            :key="e.keys"
          >
            <dt><kbd>{{ e.keys }}</kbd></dt>
            <dd>{{ e.label }}</dd>
          </template>
        </dl>
      </div>
    </TorDialog>
    <ToastStack />
  </NConfigProvider>
</template>

<style scoped>
.embed-shell {
  min-height: 100vh;
}
.shell {
  display: grid;
  /* G5 (user ruling "you can even reduce width a bit"): 240 → 220 —
   * the labels never needed the slack; the scrollbar was the tooltip,
   * not the text */
  grid-template-columns: 220px 1fr;
  /* the rail resize animates the COLUMN (progressive enhancement —
   * engines without animatable grid tracks snap; reduced motion snaps
   * everywhere) */
  transition: grid-template-columns var(--tor-motion-base) var(--tor-ease-out);
  /* auto topbar: 48px at rest; it grows only when the crumb trail wraps */
  grid-template-rows: auto 1fr;
  grid-template-areas: 'sidenav topbar' 'sidenav content';
  height: 100vh;
  height: 100dvh;
  overflow: hidden; /* per-pane scroll law: panes scroll, never the page */
}
.skip-link {
  position: absolute;
  left: -9999px;
  top: 0;
  background: var(--color-bg-raised);
  color: var(--color-text-primary);
  padding: 8px 16px;
  z-index: 100;
}
.skip-link:focus {
  left: 0;
}

.shell.mini-nav {
  /* the collapsed rail (G1, user ruling "the mini menu width is too
   * wide" — ~50% was dead): 56px of centered icon, tight padding —
   * an activity-bar rail, not a clipped-down expanded one. The width
   * IS the glyph grid's anchor (fix-nav-selectors): the slot inset
   * (16) + slot (24) + inset (16) — the mini rail's true center is
   * the expanded rail's icon column, so toggling moves nothing. */
  grid-template-columns: var(--tor-nav-rail-w) 1fr;
}
@media (prefers-reduced-motion: reduce) {
  .shell {
    transition: none;
  }
}
.sidenav {
  grid-area: sidenav;
  /* dark rail in BOTH themes: the rail sits on the recessed canvas step
   * of the elevation ramp — darker than the content panes beside it; the
   * border is the rail's separation line (strong on dark, where canvas
   * and pane sit one step apart — web-brand review finding). */
  border-right: 1px solid var(--tor-rail-border);
  background: var(--color-bg-canvas);
  display: flex;
  flex-direction: column;
  /* THE RAIL RHYTHM (fix-nav-selectors): ONE gap token governs every
   * vertical gap — rows inside a group, the head/selector/list/tail
   * groups, the tail's separator margins. The old stack mixed three
   * ad-hoc gaps (measured 20/31/40 between groups). */
  gap: var(--tor-nav-gap);
  padding: var(--tor-space-3) var(--tor-space-2);
  /* the straddle anchor (G1): the toggle rides the rail's right border;
   * the rail must paint ABOVE its grid siblings so the half of the
   * button that crosses the divider stays visible over the topbar */
  position: relative;
  z-index: 2;
  /* G5 (the audit's nav-rail scrollbar): the rail NEVER scrolls as a
   * whole — the middle list scrolls itself (below), so no child can
   * push the rail's scroll box wider than its column */
  min-width: 0;
}
.brand {
  display: flex;
  align-items: center;
  /* the mark HANGS ON THE GRID (fix-nav-selectors, owner ruling
   * 2026-11-16: "Testorama should be left aligned in normal mode"):
   * the 24px mark sits in the slot column [16..40] exactly like every
   * nav glyph, the wordmark reads at the label column (52) — superseding
   * the 2026-11-09 centered-group grammar; MINI keeps the mark centered
   * (the slot IS the rail's center there) */
  justify-content: flex-start;
  gap: 12px;
  padding: 6px 8px;
  text-decoration: none;
  color: var(--color-text-primary);
  font-weight: 600;
  font-size: var(--tor-text-lg);
  /* THE STATE-CONSTANT HEAD ROW (fix-nav-round3, owner: "Icons move up
   * a bit in mini view"): the wordmark's 19px line box (28.5px) made
   * the expanded head 40.5px tall against mini's 36 (the clipped
   * brand-name leaves the 24px mark alone) — a 4.5px climb everything
   * below the head inherited on every toggle. The line box pinned to
   * the mark's own 24px band makes the row 36px (6+24+6) in BOTH
   * states — mark and wordmark share one vertical band, and nothing
   * below the head moves when the rail flips */
  line-height: 24px;
}
.brand-name {
  /* the wordmark sits at 0 tracking (L13: the ladder is the caps/tight
   * tokens or 0 — 0.01em was invisible slack the law retire) */
  letter-spacing: 0;
}
/* the nav header row: the brand alone flows here — the toggle is
 * absolutely positioned ON the divider (below), vertically aligned
 * with this row */
.nav-head {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: var(--tor-nav-gap);
  flex-shrink: 0;
}
.sidenav ul {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-nav-gap);
}
/* the project's line above the five entries (refine-shell-and-tables
 * R4): 16px, and the rail's own gap under it cancelled, so the entries
 * move 16px and a press at an entry's place on a project's page still
 * meets it. Its text starts at the entries' icon edge (the slot inset:
 * the rail's 8 + this 8) */
.rail-project {
  flex-shrink: 0;
  height: 16px;
  margin: 0 0 calc(-1 * var(--tor-nav-gap));
  padding-inline: var(--tor-space-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  line-height: 16px;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
/* G2+G5: the MAIN list is the rail's own scroll pane (short viewports
 * scroll the sections, never the rail); the head and the tail stay
 * pinned. overflow-x is EXPLICIT (fix round): overflow-y:auto alone
 * computes overflow-x to auto, so a focus ring on the edge rows opened
 * a horizontal scrollbox — hidden kills it, and the 2px inline padding
 * gives the global :focus-visible ring (2px, no offset) room to paint */
.sidenav .nav-main {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  padding-inline: 2px;
  /* the 2px is FOCUS-RING room (hidden overflow clips it otherwise) —
   * the rows inside give it back so the slot column stays at the
   * centerline law's exact [16..40]: 8 (sidenav) + 2 (this pane) + 6
   * (the row) = 16, matching the tail rows' 8 + 8 */
  overscroll-behavior: contain;
}
.sidenav .nav-main .nav-item {
  padding-inline-start: 6px;
}
/* the tail group (G2, user ruling "settings and info needs to be on
 * the bottom"): Storage + Settings + the build-info row — the bottom
 * pin, always flush at the rail's end */
.nav-tail {
  margin-top: auto;
  flex-shrink: 0;
}
.nav-item {
  display: flex;
  align-items: center;
  /* icon-first, reading from the left (owner round 2026-11-10: "Why
   * is normal left navbar text right oriented? Should be left." — this
   * supersedes the 2026-11-09 right-anchor grammar) */
  justify-content: flex-start;
  gap: 12px;
  /* THE CENTERLINE LAW (fix-nav-selectors): the inline-start padding
   * (8) + the sidenav's own padding (8) put the icon slot's left edge
   * at exactly --tor-nav-slot-inset (16) — the 56px mini rail's true
   * centerline — so a state toggle moves no glyph horizontally */
  padding: 8px 10px 8px 8px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--tor-text-md); /* 15 → 16 (owner: "increase … text size in normal mode") */
  transition: background var(--tor-motion-fast) var(--tor-ease-out), color var(--tor-motion-fast) var(--tor-ease-out);
}
/* the badge cluster at the label's side (fix-defect-icon-system §2c):
 * the defect rail's two stadium chips share a 4px (--tor-space-1) gap —
 * one cluster, never a 12px row gap */
.nav-badges {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
  flex: none;
}
/* the icon slot: ONE fixed square (the glyph grid — every rail glyph
 * centers in the same 24px box), the badge dot's anchor (mini) and a
 * stable flex unit. Glyphs read --tor-nav-glyph in BOTH states — the
 * icons neither resize nor move when the rail opens/closes */
.nav-icon {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: var(--tor-nav-slot);
  height: var(--tor-nav-slot);
}
/* the label: left-oriented text after the icon (owner round
 * 2026-11-10); ellipsizes on its right tail — never wraps, never
 * widens the row (G5) */
.nav-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: left;
}
.nav-item:hover {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}
.nav-item.active {
  /* full-width tint pill spanning the row (never a side-stripe) */
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.nav-item.active :deep(svg) {
  color: var(--color-nav-item-icon-active);
}
.nav-item.active:hover {
  background: var(--color-nav-item-bg-active-hover);
}
/* the badge dot's lift-off ring follows the row it sits on (fix round):
 * on the ACTIVE pill the default canvas ring read as a halo mismatch */
.nav-item.active :deep(.nav-badge-dot) {
  box-shadow: 0 0 0 2px var(--color-nav-item-bg-active);
}
.nav-item.active:hover :deep(.nav-badge-dot) {
  box-shadow: 0 0 0 2px var(--color-nav-item-bg-active-hover);
}
.nav-sep {
  height: 1px;
  /* the gap token on both sides — the ONE rhythm (fix-nav-selectors) */
  margin: var(--tor-nav-gap) var(--tor-space-1);
  background: var(--color-border-subtle);
}

/* --- the space selector (add-spaces-first-class): above Dashboards --- */
.space-select {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  /* the rail's own inset (the scroll pane's 2px focus-room): the
   * control reads inset like the rows, not edge-to-edge foreign chrome
   * (the impeccable round: the selector is the list's first item) */
  padding: 0 2px;
}
.space-select-control {
  width: 100%;
}
.space-select-control :deep(.n-base-selection) {
  --n-height: 32px !important;
  /* THE ONE-LINE LAW, EXTENDED TO THE TRIGGER (fix-nav-round3, owner:
   * "A is not at the same position as other icons"): Naive's single
   * inset (--n-padding-single-left: 12px, applied to the inner
   * .n-base-selection-input) plus the label's own 8px put the trigger's
   * glyph at x30 and its label at x54 — a parallel grid 10-14px right
   * of the icon column. The var zeroes here and the label/placeholder
   * rules below carry the WHOLE inset (6px): wrap 2 + label 6 = the
   * glyph's [16..40] slot, + slot 24 + gap 12 = the label at 52 — the
   * exact arithmetic of every rail row (live-measured before x30/cx42
   * → after 16/28). !important: Naive writes the var INLINE on this
   * element — a normal stylesheet rule loses that cascade, and the
   * belt-and-braces input rule below carries the same zero in case the
   * var's consumer ever moves */
  --n-padding-single-left: 0px !important;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  background: var(--color-control-bg);
}
.space-select-control :deep(.n-base-selection-input) {
  padding-inline-start: 0px;
}
.space-select-control :deep(.n-base-selection .n-base-selection-label),
.space-select-control :deep(.n-base-selection .n-base-selection-placeholder) {
  font-weight: 500;
  /* 6 = 16 (the slot column's law) − the wrap's 2 − the control's 10
   * (the sidenav's 8 + the wrap's 2): the glyph box and the placeholder
   * text both land their left edge at exactly 16 */
  padding-inline-start: 6px;
}
/* the suffix chevron (fix-nav-polish, repaired by fix-nav-round3):
 * the old rule targeted .n-base-suffix — an element Naive never
 * renders here (the arrow rides an i.n-base-icon fed by the INLINE
 * --n-arrow-color, a washed rgba(194,194,194) that read near-invisible
 * on the control fill — the sweep's vision pass flagged it). The var
 * override re-themes the arrow itself: text-secondary, the
 * quiet-control grammar; !important because Naive writes the var
 * inline on this element */
.space-select-control :deep(.n-base-selection) {
  --n-arrow-color: var(--color-text-secondary) !important;
}
/* the option rows + trigger ([mark][label]) live in the UNSCOPED
 * block below: Naive renders render-label vnodes outside this
 * component's scoped tree — cloned in the trigger without the scope
 * attribute, portaled to body in the open menu — a scoped rule never
 * matched them (fix-nav-round3's measured missing-gap defect) */
/* MINI: the selector's mark-button anchors on the same grid as every
   row — the 32px hit target's center lands on the rail centerline
   (28): sidenav 8 + the selector's own 2 + this 2px margin = 12, the
   slot column's center. No justify-content flip (the one-line law) */
.space-mini-btn {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  margin-inline-start: 2px;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.space-mini-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the switcher affordance (owner round 3): the mini tile has NO corner
   chevron — "Space dropdown arrow in mini view has a black border and
   is barely visible. Not sure if arrow is needed": the 2px canvas
   lift-off ring read as a black border on the dark rail, and the muted
   10px glyph under it barely resolved. The tile IS the switcher: a
   real button with hover lift and the title's "Switch space" — one
   affordance, not two stacked (the wrapper block is deleted, and the
   flow-child defect it fixed went with it) */

/* --- topbar: breadcrumb + user ------------------------------------------------ */
.topbar {
  grid-area: topbar;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-4);
  min-height: 48px;
  padding: var(--tor-space-1) var(--tor-space-6);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  /* grid item: without this the 1fr column track inherits the topbar's
   * min-content (fixed-width project select) and the whole shell overflows
   * narrow viewports (QA5) — shrink, don't drive the track. */
  min-width: 0;
}
.crumbs {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  flex: none;
}
.crumb.root {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
}
.crumb.root:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
/** THE COARSE FLOOR (fix-a11y-floors-and-popovers, design 5): the
 *  shared `.tor-hit` inset (base.css) gives a compact control a 44px
 *  tall hit area on a coarse pointer without a pixel of visual height.
 *  At the compact tier the root folds to its icon (30×20) and, icon-only,
 *  stands 44 WIDE as well on a coarse pointer (R8); with its label it
 *  keeps its own width. */
@media (pointer: coarse) and (max-width: 640px) {
  .crumb.root {
    min-width: 44px;
    justify-content: center;
  }
}
.crumb-sep {
  color: var(--color-text-muted);
}
.crumb-project {
  width: min(200px, 40vw);
}
.crumb-project.tor-mono {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.crumb-project :deep(.n-base-selection) {
  --n-height: 28px !important;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
}
.crumb-section {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
  white-space: nowrap;
}
/* the run tail (fix-one-shell M4): the RunSwitcher trigger adopts the
 * trail's type grammar (sm, like the project select beside it) */
.crumb-run {
  min-width: 0;
}
.crumb-run :deep(.rs-trigger) {
  font-size: var(--tor-text-sm);
}
/* no name to show: the trail's last control keeps its whole cap, the room
   a long name takes, so the bar does not wrap when it lands. Nothing
   follows it, so no hole shows (the comparison's link and selectors hold
   none) */
.crumb-run :deep(.rs-trigger.unnamed) {
  width: 260px;
}
.crumb-run-link {
  min-width: 0;
  max-width: 220px;
  white-space: nowrap;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
  text-decoration: none;
  border-radius: var(--tor-radius-control);
  padding: 3px 8px;
}
/* the cut sits on the label: a link that clipped itself would cut its
 * own 44px band (openspec fix-touch-floors R6) */
.crumb-run-link > .crumb-label {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
}
.crumb-run-link:hover {
  color: var(--color-link-text);
  background: var(--color-control-bg-hover);
}
/* UX batch 2b/4: the dashboards section segment as a LINK — the same
 * quiet style as the Projects root (icon + label, hover lift) */
.crumb-section.link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  text-decoration: none;
}
.crumb-section.link:hover,
.crumb-section.link:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.topbar-spacer {
  flex: 1;
}
.topbar-right {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex: none;
  margin-left: auto;
}
.content {
  grid-area: content;
  min-width: 0;
  min-height: 0;
  padding: var(--tor-space-6);
  max-width: 1440px;
  width: 100%;
  margin: 0 auto;
  /* per-pane scroll law: the content region is THE scroll pane */
  overflow-y: auto;
  overscroll-behavior: contain;
}
/* wide views (test-run detail): full width, capped at 1920px for very
 * large screens (the design system's content-width upper bound) */
.content.wide {
  max-width: 1920px;
}
/* UNCAPPED views (add-report-refinements item 4 hand-off): the two-panel
 * report spans the full content width — NO cap, at 1920 and at 2560
 * alike (the pane split, not a page column, is the width governor).
 * Fix round (height overflow): the report is also the pane's own
 * world height-wise — flush edges, NO scroll of its own (per-pane
 * law: the report's own columns scroll); .rp fills this box at
 * exactly 100%, where 100dvh overflowed by the topbar */
.content.uncapped {
  max-width: none;
  padding: 0;
  overflow: hidden;
}


/* the COLLAPSIBLE mini view (G1, user ruling): 56px of CENTERED icon —
 * the icon-lock law is RETIRED by the same ruling ("narrow it so icons
 * center with tight padding"): mini clips the labels out of flow, and
 * the rail's WIDTH is the only thing the expanded state shares with
 * the mini.
 *
 * THE ONE-LINE LAW (fix-nav-polish, the owner's "it jumps around, is
 * not centered"): the sidenav KEEPS its horizontal padding in both
 * states and the mini rows keep the expanded anchor — the slot column
 * [16..40] is built by the same paddings in both states, so no glyph
 * moves when the class flips OR while the grid column animates. The
 * old mini overrides (narrow padding + justify-content: center) put
 * the logo at cx16, the mark at cx22.5 and the rows at cx27.5 — three
 * vertical lines — and re-centered everything mid-transition. */
.sidenav.mini .brand-name,
.sidenav.mini .nav-label {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
}
/* the collapse toggle (G1, user sketch): a bordered SQUARE with the
 * control radius (owner round 2026-11-10: "Use a square with small
 * radius for the mini/normal toggle") riding the rail/content divider
 * — centered on the border line, vertically in the band between the
 * logo row and the project switcher row. Raised surface + border +
 * shadow so it reads as a physical handle on the seam, and the focus
 * ring completes the affordance. In MINI view the square steps OFF
 * the line by a small offset (below) so it stops kissing the logo. */
.collapse-toggle {
  position: absolute;
  left: calc(100% - 14px); /* 28px button, center ON the 1px divider */
  top: var(--tor-space-4); /* the logo row's band */
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 1px solid var(--color-border-strong);
  border-radius: var(--tor-radius-control); /* the square's small radius (the control token) */
  background: var(--color-bg-raised);
  box-shadow: var(--tor-shadow-sm);
  color: var(--color-text-muted);
  font: inherit;
  cursor: pointer;
  z-index: 3; /* above the content pane's edge as the rail resizes */
  transition:
    background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out),
    border-color var(--tor-motion-fast) var(--tor-ease-out);
}
/* the MINI-view offset (owner round 2026-11-10: "In mini view you can
 * then use a small offset from the line, so it is not as close to the
 * logo"): the square shifts right of the divider's center — clear of
 * the line, and ~8px off the centered logo's edge instead of the
 * 1.5px kiss the straddle produced in the 56px rail */
.sidenav.mini .collapse-toggle {
  left: calc(100% - 8px);
}
.collapse-toggle:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
  /* the accent border, NOT the focus ring (fix round): hover and focus
   * must never paint the same — accent-border is the app's hover-border
   * token (the keyed chip, the signin chip, the card hovers) */
  border-color: var(--color-accent-border);
}
/* THE TOGGLE UNDER A FINGER, FROM 1024 UP (openspec fix-touch-floors-rest,
   lot 5, R9; the owner's ruling of 2026-12-30 on Q8: "Do the changes u
   recommend."). Expanded: the house square centred on the paint of 28
   (tor-hit-square, base.css), no rule of its own: nothing stands within
   44 of it on any wide page (the root crumb's box begins 4 px past it).
   Collapsed, ROAD A, the trail gives room: a centred square would take 5
   of the brand's 25 points, so the paint stands 3 px further right than a
   fine pointer's, its target hangs from x 50 to 94 and y 4 to 48 (the paint
   at the target's top-left, in 0 and 12), the whole gap between the
   brand's square (ending at 50) and the root crumb; the topbar's left
   padding grows the same 14 px, so the trail starts at 94 (80 today). No
   glyph of the rail moves, and the bar stays 48 tall (measured on the 32
   wide pages at 1024, 1180 and 1440: the spec's `toggle8.log`). Below 1024
   the toggle is hidden, as today; with a fine pointer nothing moves */
@media (pointer: coarse) and (min-width: 1024px) {
  .sidenav.mini .collapse-toggle {
    left: calc(100% - 5px);
  }
  .sidenav.mini .collapse-toggle::before {
    /* from the paint's PADDING box (26, inside its 1 px border): -1 and
     * -17 reach x 50 to 94, -13 and -5 reach y 4 to 48 */
    inset: -13px -17px -5px -1px;
  }
  .shell.mini-nav .topbar {
    padding-left: calc(var(--tor-space-6) + 14px);
  }
}

/* the NARROW tier (≤1023, Block 0 R1 / owner decision D2 — was 860:
 * the shell and the panes change posture on the same tier line, see
 * lib/viewport.ts) */
@media (max-width: 1023px) {
  .shell {
    grid-template-columns: var(--tor-nav-rail-w) 1fr;
    grid-template-areas: 'sidenav topbar' 'sidenav content';
  }
  /* the narrow breakpoint is the MINI treatment (same 56px rail,
   * clipped labels — one rail law, two triggers; railMini applies
   * .sidenav.mini at this tier too, so the anchor rules carry the
   * [16..40] slot column and NO centering overrides live here) */
  .brand-name,
  .nav-label {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
  }
  /* the breakpoint owns the rail (one rail law, two triggers): the
   * collapse toggle only governs the PREF, so at this width it would
   * claim a state it cannot change — hide it rather than lie (Opus I1) */
  .collapse-toggle {
    display: none;
  }
  .content {
    padding: var(--tor-space-4);
  }
}

/* the COMPACT tier (≤640, Block 0 R2 / owner decision D1): the rail
 * leaves the grid — nav/BottomBar.vue (the bottom tab bar) IS the
 * primary nav — and the topbar is ONE row: the crumb trail (the
 * identity/theme cluster leaves it for the bottom bar's More sheet,
 * below; the filter is the page's own since add-ui-page-anatomy D1).
 * Ordered AFTER the narrow block so the single-column shell wins
 * where both match. */
@media (max-width: 640px) {
  .shell,
  .shell.mini-nav {
    grid-template-columns: 1fr;
    grid-template-rows: auto 1fr auto;
    grid-template-areas: 'topbar' 'content' 'bottombar';
  }
  /* one primary nav per tier: the rail unmounts from the a11y tree
   * (the bottom bar carries its items, badges, tail, space selector
   * and build stamp — the More sheet) */
  .sidenav {
    display: none;
  }
  .shell-bottombar {
    grid-area: bottombar;
  }
  /* The one row (D1 retired the filter's): the compressed crumb
   * trail. The crumbs shrink (min-width 0, flex-grow) so the trail
   * never wraps the bar (§2.2 — the pre-R2 overflow: .crumbs {
   * flex: none }) */
  .topbar {
    padding: var(--tor-space-1) var(--tor-space-3);
    row-gap: var(--tor-space-2);
  }
  .crumbs {
    flex: 1 1 auto;
    min-width: 0;
    gap: var(--tor-space-1);
  }
  .crumb-project {
    width: auto;
    max-width: 38vw;
    min-width: 0;
    flex: 0 1 auto;
  }
  .crumb-section,
  .crumb-run,
  .crumb-run-link {
    min-width: 0;
    flex: 0 1 auto;
  }
  .crumb-section {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .crumb-run :deep(.rs-trigger) {
    max-width: 34vw;
  }
  /* a short id is shown whole, its dot beside it: the end is what names
     the run. The one row never wraps here, so no room is held */
  .crumb-run :deep(.rs-trigger.unnamed) {
    width: auto;
    max-width: none;
  }
  /* the compression's fold: a muted ellipsis that never grows the
   * trail (the title carries the folded labels) */
  .crumb-ellipsis {
    flex: none;
    color: var(--color-text-muted);
  }
  .content {
    padding: var(--tor-space-3);
  }
  /* fix-mobile-report (the owner's ask 2, verbatim: "Remove the 2nd
   * top header row with theme toggle and user, probably move it into
   * more (bottom) or add a 3 dots menu"): the identity/theme cluster
   * LEAVES the topbar — the bottom bar's More sheet carries it (the
   * same controls, slotted by App.vue below BottomBar's list). The
   * topbar collapses to the single crumb row; the cluster's old row
   * dies with it (no ~75px of near-empty chrome over the report). */
  .topbar-right {
    display: none;
  }
  /* the detail-open chrome rules live in the UNSCOPED block below:
   * :global(prefix) in a compound selector compiles to the PREFIX
   * ALONE (the .shell .topbar tail silently dropped — the rule then
   * hid <html> itself and the whole app), so the mixed selector is
   * written plain there instead */
}

/* ── THE SHELL'S TOUCH FLOOR (openspec fix-touch-floors R6), after the
 * tier blocks so the block padding holds at every width ─────────────
 * The top bar takes 8px of block padding: 48px stays 48, and where the
 * trail wraps the first line's band is not cut by the window's edge.
 * The rail's rows stand 44 by their box (stacked rows, no room for a
 * band), and the two squares at the top right part by 16px */
@media (pointer: coarse) {
  .topbar {
    padding-block: var(--tor-space-2);
  }
  .sidenav .nav-item {
    min-height: 44px;
  }
  /* the space button's square reaches 6px round its 32px paint: the
   * margin keeps it off the brand above and the first row below */
  .space-mini-btn {
    margin-block: 6px;
  }
  .topbar-right {
    gap: var(--tor-space-4);
  }
}

/* the section LINK wears the 44px band, and a link that clipped itself
 * would cut it: on a PHONE (coarse, compact) the cut moves to its label.
 * Under a mouse the link keeps its own cut, so a word the trail still
 * has room for is not ellipsized (design R2: with a mouse nothing moves) */
@media (pointer: coarse) and (max-width: 640px) {
  .crumb-section.link {
    overflow: visible;
  }
  .crumb-section.link > .crumb-label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}
</style>

<style>
/* the space option rows (also UNSCOPED, see the scoped block's note):
 * Naive renders render-label vnodes without this component's scope
 * attribute — in the trigger (cloned) and in the portaled menu alike */
.space-option {
  display: inline-flex;
  align-items: center;
  /* the row grid's gap: the label reads at the rows' label column
   * (glyph 16..40 + 12 = 52) in the trigger AND the menu rows */
  gap: 12px;
  min-width: 0;
}
.space-option-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* the project switcher's footer action (§1.2): the NSelect #action slot
 * portals into the dropdown menu — UNSCOPED like the space rows, and
 * styled as a full-width menu row (Naive already pads the action slot) */

/* M11 (fix-status-contrast, the UX audit's lane B): the breadcrumb
 * switchers (project / dashboard / scope — every n-select) once got
 * their focus rules HERE — the 2026-11-22 global focus-ring redesign
 * (base.css's :focus-visible outline) retired the rules and left
 * this comment UNCLOSED, so it swallowed the .switcher-all block
 * below: "All projects" rendered as an unstyled wrapping button
 * (fix-mobile-parity-2, the owner's report 1). Closed here — the
 * switchers take the one global ring, and the row styles live. */
.switcher-all {
  display: flex;
  align-items: center;
  width: 100%;
  min-height: 44px; /* fix-mobile-parity-2: a menu row is a touch target */
  /* the options' own x inset (the audit's S-C1 ride-along): Naive's
   * action-slot wrapper already pads 8px <option-padding-left>, so the
   * button's own horizontal padding is what made the row read 8px
   * deeper than the options (x 28 vs 20 in the docked probe) */
  padding: 6px 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  /* uniform row overflow: ellipsis everywhere, never the mixed wrap */
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.switcher-all:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}

/* ── THE SWITCHER MENU (fix-mobile-parity-2 report 1) ───────────────
 * The panel portals to body (UNSCOPED like .switcher-all above). With
 * consistent-menu-width=false + the menuProps width clamp
 * (min(90vw, max-content), floor 240px) the rows size to content and
 * cap at the screen; Naive's option content already ellipsizes — the
 * group headers and the 44px touch targets ride here. S-C1's
 * implementation fix (fix-audit-cluster-1): the menuProps WIDTH key
 * never rendered — and a class `width: min(90vw, max-content)` loses
 * to the menu's intrinsic sizing anyway (measured 859 on a 390
 * viewport). The ceiling rides max-width — the one property that
 * always clamps — with the 240px floor beside it. */
.tor-switcher-menu {
  min-width: 240px;
  max-width: 90vw;
}
/* the mobile cap (the why, recorded in fix-audit-cluster-1's spec):
 * vueuc's select follower takes no horizontal shift — Naive never
 * passes it — so a 90vw menu anchored at the trail's second crumb
 * (x≈70) overflows the right edge by ~31px with a pathological name
 * (the audit probe's 60-char project). At the ≤640 tier the ceiling
 * tightens to the anchor-safe 300px; long names ellipsize per the
 * row law (Naive's option content already does). */
@media (max-width: 640px) {
  .tor-switcher-menu {
    max-width: min(300px, calc(100vw - 90px));
  }
}
.tor-switcher-menu .n-base-select-option,
.tor-switcher-menu .n-base-select-group-header {
  min-height: 44px;
}
.tor-switcher-menu .n-base-select-group-header {
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ── THE DASHBOARD SWITCHER MENU (audit S-C4, fix-audit-cluster-1) ──
 * The same content-sized grammar as .tor-switcher-menu above (the
 * 240px floor, the 90vw ceiling on max-width — a width property
 * loses to the menu's intrinsic sizing); options share the family's
 * 44px touch floor. UNSCOPED: the panel portals to body. */
.tor-dswitch-menu {
  min-width: 240px;
  max-width: 90vw;
}
.tor-dswitch-menu .n-base-select-option {
  min-height: 44px;
}

/* fix-mobile-report (the owner's ask 4: "maybe even remove top navbar
 * completely in test detail view") — UNSCOPED on purpose: the rule
 * keys off <html>'s class (DetailSheet toggles it while a full-screen
 * detail sheet is open) and :global(prefix) inside a compound SELECTED
 * selector compiles to the prefix ALONE in the scoped block, which
 * once hid <html> itself. The mixed selector is written PLAIN here.
 * VISIBILITY, not display: display:none on the grid rows at the
 * drawer-open instant made naive-ui's scroll-lock measure a 0-wide
 * document (offsetWidth 0 → a 390px "scrollbar" margin-right on
 * <html> → the app collapsed to 0×0, found live on the dev harness);
 * visibility keeps the grid's geometry, kills the paint, and the
 * sheet paints over it. */
@media (max-width: 640px) {
  html.tor-detail-open .shell .topbar,
  html.tor-detail-open .shell .shell-bottombar {
    visibility: hidden;
    pointer-events: none;
  }
}

/* ── ZEN (§7.6, S-N) ────────────────────────────────────────────────
 * The chrome hides through the `.shell.is-zen` class ONLY — zen is
 * never an input to the v-if/v-else branch above (that would remount
 * the whole surface; the no-remount proof lives in the ds-nav-zen
 * journey). The rail column animates through the ALREADY-transitioned
 * grid-template-columns (the mini-nav precedent); the chrome elements
 * fade+slide out through allow-discrete display transitions (the
 * §7.5 motion column: chrome fades and slides 8px out, 200ms);
 * <main> and its <router-view> never move in the tree. Ordered AFTER
 * the tier blocks so the (0,2,0) specificity wins the ties. */
.shell .sidenav,
.shell .topbar,
.shell .shell-bottombar {
  transition:
    opacity var(--tor-motion-base) var(--tor-ease-in),
    transform var(--tor-motion-base) var(--tor-ease-in),
    display var(--tor-motion-base) allow-discrete;
}
.shell.is-zen {
  /* the rail column collapses through the ONE anchor token (the
   * centered-mini law's source contract: every rail width reads
   * var(--tor-nav-rail-w)) — animated by the shell's existing
   * grid-template-columns transition like the mini flip */
  grid-template-columns: calc(var(--tor-nav-rail-w) * 0) 1fr;
}
/* COMPACT (≤640): the shell is already single-column ('topbar'
 * 'content' 'bottombar') — zen keeps ONE column and only hides the
 * rows (the pill moves bottom right, §7.6) */
@media (max-width: 640px) {
  .shell.is-zen {
    grid-template-columns: 1fr;
  }
}
.shell.is-zen .sidenav {
  opacity: 0;
  transform: translateX(calc(-1 * var(--tor-shift-pane)));
  display: none;
}
.shell.is-zen .topbar {
  opacity: 0;
  transform: translateY(calc(-1 * var(--tor-shift)));
  display: none;
}
.shell.is-zen .shell-bottombar {
  opacity: 0;
  transform: translateY(var(--tor-shift));
  display: none;
}
@media (prefers-reduced-motion: reduce) {
  /* §6.4: the token block already re-steps the durations to the 80ms
   * opacity-only fade — the slides collapse with the shift tokens */
  .shell .sidenav,
  .shell .topbar,
  .shell .shell-bottombar {
    transform: none;
  }
}

/* THE `?` HELP SHEET's generated content (the TorDialog provides the
 * chrome; the list is a definition pair per binding — keys in kbd,
 * the label beside) */
.tor-help-group {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.tor-help-group + .tor-help-group {
  margin-top: var(--tor-space-3);
}
.tor-help-list {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: var(--tor-space-1) var(--tor-space-3);
  margin: 0;
}
.tor-help-list dt kbd {
  display: inline-block;
  min-width: 20px;
  padding: 0 var(--tor-space-1);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  font-family: var(--font-mono, monospace);
  font-size: var(--tor-text-xs);
  text-align: center;
}
.tor-help-list dd {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
</style>
