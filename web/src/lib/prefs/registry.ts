/**
 * The preference registry (openspec add-settings-redesign §3.3): every
 * preference in the app is declared HERE and read only through
 * `usePref(key)` (stores/prefs.ts). Direct localStorage / /me/prefs
 * access for a registered key outside stores/prefs.ts is forbidden —
 * a design-law gate (tests/prefsStorageLaw.spec.ts) enforces it.
 *
 * `sync: 'account'` follows the signed-in user across browsers through
 * /me/prefs (login sessions only); `sync: 'device'` never leaves the
 * browser (screen-shaped choices). `projectMap` marks values shaped
 * `{ [projectId]: T }` — the first entries dropped when a bucket
 * outgrows its 64 KiB cap (LRU by last write). A value the SERVER caps
 * (4 KiB per KV value: maxSettingValue answers 400 bad-settings-value
 * above it) trims itself before every write through `fitPrefValue`
 * (below) — the bucket cap never sees those bytes.
 *
 * The classification rule (DESIGN §3.1): changing it affects only what
 * *I* see or receive → Preference. Navigation memory is NOT a
 * preference (tie-breaker 3) — the only such record R1 keeps, the
 * per-browser last-project note, lives in the device bucket under the
 * internal `_lastProject` key (underscore-prefixed: never listed,
 * never synced).
 */

import type { ChartForm } from '@/api/types'

/** one registry entry (DESIGN §3.3) */
export interface PrefDef<T> {
  /** the wire key (settings-key regex); for device prefs, the bucket key */
  readonly key: string
  readonly sync: 'account' | 'device'
  readonly default: T
  /** invalid → default, never throw */
  readonly validate: (v: unknown) => v is T
  /** value is { [projectId]: T } — LRU-capped under the bucket cap */
  readonly projectMap?: boolean
  /** documents the entry where the design table carries a note */
  readonly note?: string
}

// ── shared validators ─────────────────────────────────────────────────

const oneOf =
  <V extends string>(values: readonly V[]) =>
  (v: unknown): v is V =>
    typeof v === 'string' && (values as readonly string[]).includes(v)

/** a finite number or null (null = "unset, follow the default") */
const numOrNull = (v: unknown): v is number | null =>
  v === null || (typeof v === 'number' && Number.isFinite(v))

/** a string→T map (projectMap values); every entry must validate */
const mapOf =
  <T>(entry: (v: unknown) => boolean) =>
  (v: unknown): v is Record<string, T> => {
    if (!v || typeof v !== 'object' || Array.isArray(v)) return false
    for (const val of Object.values(v as Record<string, unknown>)) if (!entry(val)) return false
    return true
  }

// ── the vocabularies (kept in sync with their owning surfaces) ────────

export type ThemeMode = 'system' | 'light' | 'dark'
export const THEME_MODES: readonly ThemeMode[] = ['system', 'light', 'dark']
export type Density = 'comfortable' | 'compact'
export type MotionPref = 'system' | 'reduced'
/** start_page: the literal modes; any other non-empty string pins a project id */
export type StartPage = 'last_project' | 'projects' | (string & {})
export type ProjectsView = 'cards' | 'list'
export type RunsView = 'table' | 'cards'
export type ImageCompareMode = 'side-by-side' | 'overlay' | 'diff' | 'base' | 'current' | 'onion'
export const IMAGE_MODES: readonly ImageCompareMode[] = [
  'side-by-side',
  'overlay',
  'diff',
  'base',
  'current',
  'onion',
]
export interface DashPrefsEntry {
  default?: string
  tabs?: string[]
}
export type DashUserPrefs = Record<string, DashPrefsEntry>

/** the chart-form vocabulary (improve-dashboards design 3; the owning
 *  table is lib/chartForms.ts, which re-exports these) */
export const CHART_FORMS: readonly ChartForm[] = [
  'bars',
  'horizontal-bars',
  'lines',
  'area',
  'steps',
  'percent',
  'donut',
  'table',
] as const

export function isChartForm(v: unknown): v is ChartForm {
  return typeof v === 'string' && (CHART_FORMS as readonly string[]).includes(v)
}

/** `chart_forms`: projectId → { "<boardId>/<widgetId>": form } — the
 *  viewer's switch, keyed per board widget */
export type ChartFormsPref = Record<string, Record<string, ChartForm>>

/** `grouping_recent`: projectId → the last distinct groupings applied
 *  there (each the `?group_by=` grammar), most recent first, at most five */
export type GroupingRecentPref = Record<string, string[]>

/** how many distinct groupings Recent keeps per project */
export const GROUPING_RECENT_MAX = 5
/** one recent entry's length bound: a grouping grammar of three keys of
 *  the server's 128 chars joined by two commas (the code review's F14: a
 *  128 bound refused one legal three-level entry, and with it the WHOLE
 *  stored value at the next load) */
export const GROUPING_ENTRY_MAX = 3 * 128 + 2

const isGroupingEntry = (v: unknown): v is string[] =>
  Array.isArray(v) &&
  v.length <= GROUPING_RECENT_MAX &&
  v.every((g) => typeof g === 'string' && g.length > 0 && g.length <= GROUPING_ENTRY_MAX)

const isDashEntry = (v: unknown): v is DashPrefsEntry => {
  if (!v || typeof v !== 'object' || Array.isArray(v)) return false
  const e = v as Record<string, unknown>
  if (e.default !== undefined && (typeof e.default !== 'string' || !e.default)) return false
  if (e.tabs !== undefined) {
    if (!Array.isArray(e.tabs)) return false
    if (!e.tabs.every((t) => typeof t === 'string' && t.length > 0 && t.length <= 64)) return false
  }
  return true
}

// ── the registry (DESIGN §3.3 "the registry at landing") ──────────────

/** `theme` — three-way; apply mirrors the resolved scheme into the
 *  design system's own `theme` localStorage key so the vendored Allure
 *  viewer's import-time bootstrap agrees (useTheme.ts; the mirror is
 *  rewritten on every apply and SPARED by the legacy sweep). */
const theme: PrefDef<ThemeMode> = {
  key: 'theme',
  sync: 'account',
  default: 'system',
  validate: oneOf(THEME_MODES),
  note: 'the ALLURE_THEME_KEY mirror is live, not legacy — never swept',
}

const density: PrefDef<Density> = {
  key: 'density',
  sync: 'account',
  default: 'comfortable',
  validate: oneOf(['comfortable', 'compact'] as const),
  note: 'wired to --tor-row-height 34/28 in R2',
}

const motion: PrefDef<MotionPref> = {
  key: 'motion',
  sync: 'account',
  default: 'system',
  validate: oneOf(['system', 'reduced'] as const),
  note: 'reduced forces the reduced-motion tokens',
}

const startPage: PrefDef<StartPage> = {
  key: 'start_page',
  sync: 'account',
  default: 'last_project',
  validate: (v): v is StartPage => typeof v === 'string' && v.length > 0 && v.length <= 128,
  note: "'last_project' | 'projects' | a pinned project id; the per-browser last-project record itself is navigation memory (device bucket `_lastProject`), not a preference",
}

const testrunsView: PrefDef<RunsView> = {
  key: 'testruns_view',
  sync: 'account',
  default: 'table',
  validate: oneOf(['table', 'cards'] as const),
}

const projectsView: PrefDef<ProjectsView> = {
  key: 'projects_view',
  sync: 'account',
  default: 'cards',
  validate: oneOf(['cards', 'list'] as const),
}

const isStringArray = (v: unknown): v is string[] =>
  Array.isArray(v) && v.every((x) => typeof x === 'string')

const historyColumns: PrefDef<Record<string, string[]>> = {
  key: 'history_columns',
  sync: 'account',
  default: {},
  validate: mapOf<string[]>(isStringArray),
  projectMap: true,
}

const groupingLast: PrefDef<Record<string, string>> = {
  key: 'grouping_last',
  sync: 'account',
  default: {},
  validate: mapOf<string>((v) => typeof v === 'string'),
  projectMap: true,
  note: "the ResultsTreeSidebar reader rides the store since the R1 fix round (the direct /me/prefs read broke under the anonymous walls: GET [] / PUT 403)",
}

const compareMode: PrefDef<ImageCompareMode> = {
  key: 'compare_mode',
  sync: 'account',
  default: 'side-by-side',
  validate: oneOf(IMAGE_MODES),
  note: 'the image pair mode; the text pair|diff pref died with S5',
}

const dashboards: PrefDef<DashUserPrefs> = {
  key: 'dashboards',
  sync: 'account',
  default: {},
  validate: mapOf<DashPrefsEntry>(isDashEntry),
  projectMap: true,
  note: 'the stores/dashboards resolution law is unchanged; the store is a registry client',
}

/** the viewer's chart-form switch (improve-dashboards design 3): a
 *  choice about the DATA I read follows me — account; keyed per board
 *  widget so one board's Reset clears its own. Trimmed under the
 *  server's 4 KiB value cap before every write (lib/chartForms.ts
 *  withChartForm rides fitPrefValue): the coldest PROJECT's coldest board
 *  first — projects in write order, a project's boards in write order
 *  (the code review's F9: the value is a project map, so the order is
 *  project-major; the law says so). */
const chartFormsPref: PrefDef<ChartFormsPref> = {
  key: 'chart_forms',
  sync: 'account',
  default: {},
  validate: mapOf(mapOf(isChartForm)),
  projectMap: true,
  note: "the viewer's chart form per board widget (\"<boardId>/<widgetId>\"), improve-dashboards design 3; Reset clears one board's entries (lib/chartForms.ts clearBoardForms); the value trims under the server's 4 KiB cap before every write, the coldest board first",
}

/** the picker's Recent section (improve-dashboards design 1): the last
 *  five distinct groupings applied in the project, most recent first —
 *  a recorded deliberate choice, like grouping_last, never tie-breaker
 *  3's last-viewed note. Written by composables/useGroupingRecent.ts
 *  whenever a grouping becomes active (a pick, a preset, a quick chip
 *  or a URL); trimmed under the server's cap likewise. */
const groupingRecent: PrefDef<GroupingRecentPref> = {
  key: 'grouping_recent',
  sync: 'account',
  default: {},
  validate: mapOf<string[]>(isGroupingEntry),
  projectMap: true,
  note: "the last five distinct groupings applied per project (the picker's Recent section), improve-dashboards design 1; the writer is composables/useGroupingRecent.ts",
}

const navCollapsed: PrefDef<boolean> = {
  key: 'nav_collapsed',
  sync: 'device',
  default: false,
  validate: (v): v is boolean => typeof v === 'boolean',
  note: 'device (owner call §8.3): a laptop and a 27" monitor want different answers',
}

/** split widths: null = follow the pane (useSplitWidth's re-deriving
 *  default); a number is a stored pick (re-clamped at read) */
const splitWidth = (key: string, surface: string): PrefDef<number | null> => ({
  key,
  sync: 'device',
  default: null,
  validate: numOrNull,
  note: `${surface} master-detail split — "Reset layout" (Connection & data) clears it`,
})

const splitReport = splitWidth('split.report', 'the report tree')
const splitDefects = splitWidth('split.defects', 'the defects registry')
const splitCases = splitWidth('split.case', 'the cases master-detail')
/** declared for "Reset layout"; its reader (TestRunCompareView's RATIO
 *  model — a different geometry from useSplitWidth) swaps in the first
 *  slice after add-web-scale commits, together with its legacy-key
 *  migration (tor.compare-split) */
const splitCompare = splitWidth('split.compare', 'the compare body ratio')

const navbadgesVisits: PrefDef<Record<string, unknown>> = {
  key: 'navbadges.visits',
  sync: 'device',
  default: {},
  validate: mapOf<unknown>(() => true),
  projectMap: true,
  note: 'bookkeeping, not a choice — never listed; stores/navBadges.ts migrates to usePref in a later slice (its per-uid keys stand until then)',
}

// ── the server's per-value cap ─────────────────────────────────────────

/** the server caps one KV value at 4096 bytes (maxSettingValue answers
 *  400 bad-settings-value above it); keep headroom for the PUT envelope
 *  — the stores/dashboards.ts precedent (MAX_PREF_BYTES). A projectMap
 *  value that can outgrow it trims itself under this before every
 *  write, so the sync never meets a 400. */
export const PREF_VALUE_MAX_BYTES = 3800

/** the measure the server caps: the bytes of the value's own JSON */
export function prefValueBytes(v: unknown): number {
  return new TextEncoder().encode(JSON.stringify(v)).length
}

/** fit a value under the cap: a deep copy with what `evict` names
 *  dropped, coldest first, until the JSON fits (or `evict` reports
 *  nothing left to drop — the one entry just written is never the
 *  price of the cap). Never throws; never mutates the caller's value. */
export function fitPrefValue<T>(value: T, evict: (draft: T) => boolean, maxBytes = PREF_VALUE_MAX_BYTES): T {
  if (prefValueBytes(value) <= maxBytes) return value
  let draft: T
  try {
    draft = structuredClone(value)
  } catch {
    draft = JSON.parse(JSON.stringify(value)) as T
  }
  let guard = 0
  while (prefValueBytes(draft) > maxBytes && guard++ < 1000) {
    if (!evict(draft)) break
  }
  return draft
}

/** the typed registry: key → PrefDef */
export interface PrefRegistry {
  theme: PrefDef<ThemeMode>
  density: PrefDef<Density>
  motion: PrefDef<MotionPref>
  start_page: PrefDef<StartPage>
  testruns_view: PrefDef<RunsView>
  projects_view: PrefDef<ProjectsView>
  history_columns: PrefDef<Record<string, string[]>>
  grouping_last: PrefDef<Record<string, string>>
  compare_mode: PrefDef<ImageCompareMode>
  dashboards: PrefDef<DashUserPrefs>
  chart_forms: PrefDef<ChartFormsPref>
  grouping_recent: PrefDef<GroupingRecentPref>
  nav_collapsed: PrefDef<boolean>
  'split.report': PrefDef<number | null>
  'split.defects': PrefDef<number | null>
  'split.case': PrefDef<number | null>
  'split.compare': PrefDef<number | null>
  'navbadges.visits': PrefDef<Record<string, unknown>>
}

export const PREF_REGISTRY: PrefRegistry = {
  theme,
  density,
  motion,
  start_page: startPage,
  testruns_view: testrunsView,
  projects_view: projectsView,
  history_columns: historyColumns,
  grouping_last: groupingLast,
  compare_mode: compareMode,
  dashboards,
  chart_forms: chartFormsPref,
  grouping_recent: groupingRecent,
  nav_collapsed: navCollapsed,
  'split.report': splitReport,
  'split.defects': splitDefects,
  'split.case': splitCases,
  'split.compare': splitCompare,
  'navbadges.visits': navbadgesVisits,
}

/** every registered key (wire/bucket key set) */
export const PREF_KEYS = Object.keys(PREF_REGISTRY) as (keyof PrefRegistry & string)[]

/** the account-synced keys (the ones /me/prefs ever sees) */
export const ACCOUNT_PREF_KEYS = PREF_KEYS.filter((k) => PREF_REGISTRY[k].sync === 'account')

/** look a def up by key; unknown key → undefined (never throw).
 *  SAFETY: the spread widens the typed registry into a string-indexed
 *  view — every value is a PrefDef of its own T; the value type only
 *  widens (covariant), so no entry is misrepresented. */
const DEFS: Record<string, PrefDef<unknown>> = { ...PREF_REGISTRY }
export function prefDef(key: string): PrefDef<unknown> | undefined {
  return DEFS[key]
}

/** validate against a def, falling back to its default (never throw) */
export function prefValid<T>(def: PrefDef<T>, v: unknown): T {
  return def.validate(v) ? v : def.default
}
