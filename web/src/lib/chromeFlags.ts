/**
 * THE chrome-flag table (add-design-system S-N, DESIGN.md §7.4): the
 * ONE place that knows what `?nav=0`, `?zen=1`, `?embed=1`, `?fs=`,
 * `?tv=`, `?navcol=`, `?show=` mean per route. Before this file the
 * app spelled "chrome off" three ways (report `?nav=0` embed, board
 * `?nav=0` fullscreen, defect `?nav=0&full=1` standalone) and
 * `App.vue`'s `embedMode` carried the per-route clauses; now it reads
 * `chromeOf(route)` and the clauses live here as DATA.
 *
 * THE DECIDED TABLE (§7.4, review M1 — recorded rulings, never silent
 * drift):
 *
 * | URL | Meaning | Why |
 * |---|---|---|
 * | report `?nav=0` | **embed**, unchanged | the external contract: the parity harness and iframes |
 * | any route `?embed=1` | **embed**, unchanged | the metrics iframe contract |
 * | route `meta.bare` | **embed** | the pre-existing bare routes (login, widget, …) |
 * | board `?nav=0` | **zen** (a read-only alias of `?zen=1`) | it was always the user's wall-screen mode; a bare-board iframe uses `?embed=1`, which works on every route |
 * | defect-detail `?nav=0` (`&full=1`) | **zen** (alias), `full=1` keeps its own in-place meaning | the standalone defect is a user mode with an exit |
 * | compare `?nav=0` | a FOURTH meaning (the nav column) — read as an alias of `?navcol=0` (S6 renames the writer) | one flag, one meaning |
 * | `/_styleguide` `?zen=1` | **zen**, no alias | the harness surface is born zen-capable (`ZEN_ROUTES`) |
 *
 * THE ALIAS LAW: aliases are READ IN PLACE, never rewritten — no
 * redirect, no `replace` at boot, so an old link opens in zen directly
 * with no embed-to-shell swap and no remount. The ONE history work a
 * first-entry alias URL gets is the §7.3 base entry (a `replace` with
 * the base URL beneath the SAME alias URL — see `dropDeepLinkFlags`),
 * which is bookkeeping beneath the spelling, not a rewrite of it.
 *
 * QUERY PRESERVATION IS A CONTRACT (§7.4): every query writer starts
 * from `withFlags(route, patch)` (or spreads `route.query`), never a
 * bare query object — the session flags below survive every step.
 */
import type { RouteLocationNormalizedLoaded, LocationQueryRaw } from 'vue-router'

/** the session flags every query writer must carry (§7.4); `full`
 * stays out — it is the defects surface's OWN width key (S4), read
 * per-route, never a chrome flag */
export const CHROME_FLAGS = ['zen', 'tv', 'fs', 'embed', 'nav', 'navcol', 'show'] as const
export type ChromeFlag = (typeof CHROME_FLAGS)[number]

/**
 * WHERE ZEN EXISTS (§7.6, round-3 review): the report, the defects
 * surface, a dashboard board, compare — plus `/_styleguide`, the
 * harness surface (§7.4's table). Settings and lists of lists do not
 * get zen. A writer navigating to any other route drops `zen` (and
 * `fs`) — `withFlags` reads this set.
 */
export const ZEN_ROUTES: ReadonlySet<string> = new Set([
  'testrun-report',
  'defects',
  'defect-detail',
  'board',
  'testrun-compare',
  'compare-mode',
  'compare-results',
  'styleguide',
])

/** the compare family: `?nav=0` there is the NAV-COLUMN ruling (the
 * fourth meaning, §7.4) — S6 renames the writer to `?navcol=0` and
 * the alias stays readable indefinitely */
export const COMPARE_ROUTES: ReadonlySet<string> = new Set([
  'report-compare',
  'testrun-compare',
  'compare-mode',
  'compare-results',
])

/** the loose route shape `chromeOf` reads (a real route, a test
 * fixture, a partial — name + query + meta is all the table needs) */
export interface ChromeRouteLike {
  name?: unknown
  query?: Record<string, unknown> | undefined
  meta?: { bare?: boolean } | undefined
}

export interface ChromeState {
  /** the bare embed shell (App.vue's `v-if` branch): content only */
  embed: boolean
  /** the full shell with its chrome hidden (`.shell.is-zen`) */
  zen: boolean
}

function q(route: ChromeRouteLike, key: string): string | undefined {
  const raw = route.query?.[key]
  if (typeof raw === 'string') return raw
  if (Array.isArray(raw) && typeof raw[0] === 'string') return raw[0]
  return undefined
}

/**
 * The per-route chrome table (§7.4). THE ONLY PLACE that decides
 * embed vs zen; `App.vue`'s `embedMode` and `useZen().active` both
 * read this. Zen is never true inside embed (§7.6: zen inside embed
 * is a no-op — embed already has no chrome, and the pill is not
 * rendered).
 */
export function chromeOf(route: ChromeRouteLike): ChromeState {
  const name = typeof route.name === 'string' ? route.name : ''
  const embed =
    q(route, 'embed') === '1' ||
    route.meta?.bare === true ||
    (name === 'testrun-report' && q(route, 'nav') === '0')
  if (embed) return { embed: true, zen: false }
  // the zen aliases, read in place (§7.4): board and defect-detail
  // `?nav=0` are the user's chrome-off mode, `?zen=1` the spelling
  const alias = (name === 'board' || name === 'defect-detail') && q(route, 'nav') === '0'
  const zen = ZEN_ROUTES.has(name) && (alias || q(route, 'zen') === '1')
  return { embed: false, zen }
}

/** true when the route's navigation column is hidden — `?navcol=0`,
 * with the compare family's legacy `?nav=0` read as the alias (§7.4's
 * fourth meaning; S6 renames the writers, the alias stays readable) */
export function navColumnOff(route: ChromeRouteLike): boolean {
  const name = typeof route.name === 'string' ? route.name : ''
  if (q(route, 'navcol') === '0') return true
  return COMPARE_ROUTES.has(name) && q(route, 'nav') === '0'
}

/** the flag literal builders — L20's single-writer rule means the
 * `'1'`/`'0'` literals live only in this file. `flagValue` is the ON
 * builder (`zen=1`); `offValue` writes a flag whose SET state is an
 * explicit `'0'` (`navcol=0` — the S6 review round: the compare
 * column toggle hides with `navcol=0` and shows by REMOVING the
 * flag, the shown state being the default; `navcol=1` would be an
 * unread third state) */
export function flagValue(on: boolean): '1' | undefined {
  return on ? '1' : undefined
}

export function offValue(off: boolean): '0' | undefined {
  return off ? '0' : undefined
}

function firstString(v: unknown): string | undefined {
  if (typeof v === 'string' && v !== '') return v
  if (Array.isArray(v) && typeof v[0] === 'string' && v[0] !== '') return v[0]
  return undefined
}

/**
 * Prototype-chain keys excluded by SPA carried-query builders
 * (`fix-codeql-spa-sweep`):
 *  - `Map` + `Object.fromEntries` eliminates dynamic property writes
 *    (`DataFlow::PropWrite` / `DeleteExpr`) and prevents own-object
 *    `[[Prototype]]` mutation via `CreateDataPropertyOrThrow`, yet still
 *    materializes own `__proto__`, `constructor`, and `prototype` keys.
 *  - Dropping `__proto__` is load-bearing at the vue-router boundary:
 *    without it `stringifyQuery` re-emits `__proto__=` and array values
 *    mutate `resolved.query`'s prototype inside `normalizeQuery`.
 *  - Dropping `constructor` and `prototype` is URL hygiene/legibility.
 *
 * Bounded promise: ONLY these three keys are filtered here. Upstream
 * `vue-router` `parseQuery` still produces native-function text for other
 * `Object.prototype` keys (e.g. `toString`) and for `Array.prototype`
 * collisions (e.g. `filter` when paired with `?__proto__=`); those
 * upstream parser quirks are NOT claimed fixed by this guard.
 */
const PROTOTYPE_QUERY_KEYS: ReadonlySet<string> = new Set([
  '__proto__',
  'constructor',
  'prototype',
])

export function isSafeQueryKey(key: string): boolean {
  return !PROTOTYPE_QUERY_KEYS.has(key)
}

/**
 * THE query writer (§7.4's contract): start from the CURRENT query,
 * keep every other key (the session flags included), apply the patch
 * (`undefined` removes). With a `target` (a cross-route write):
 * `fs` always drops (the artifact belonged to the old page), `zen`
 * survives only onto a `ZEN_ROUTES` target, and the surface-bound
 * `nav`/`tv` drop (their meaning is per-route — carrying a board's
 * `nav=0` onto the report would flip it to embed). `embed`, `show`
 * and `navcol` keep their meaning everywhere and ride along.
 */
export function withFlags(
  from: { name?: unknown; query?: Record<string, unknown> | undefined },
  patch: Record<string, string | undefined> = {},
  target?: { name?: unknown },
): Record<string, string> {
  const next = new Map<string, string>()
  for (const [k, v] of Object.entries(from.query ?? {})) {
    if (!isSafeQueryKey(k)) continue
    const s = firstString(v)
    if (s !== undefined) next.set(k, s)
  }
  for (const [k, v] of Object.entries(patch)) {
    if (!isSafeQueryKey(k)) continue
    if (v === undefined) next.delete(k)
    else next.set(k, v)
  }
  if (target) {
    const toName = typeof target.name === 'string' ? target.name : ''
    const fromName = typeof from.name === 'string' ? from.name : ''
    if (toName !== fromName) {
      // a route change re-means every per-route flag: `fs` always
      // drops (the artifact belonged to the old page); the zen
      // aliases' `nav` and the board's `tv` drop (carrying a board's
      // nav=0 onto the report would flip it to embed — §7.4's
      // one-flag-one-meaning); `zen` survives only onto a zen-capable
      // target. `embed`, `show` and `navcol` mean the same everywhere
      // and ride along.
      next.delete('fs')
      next.delete('nav')
      next.delete('tv')
      if (!ZEN_ROUTES.has(toName)) next.delete('zen')
    }
  }
  return Object.fromEntries(next)
}

/**
 * The BASE-entry query (§7.3's first-entry rule): drop every deep-link
 * state this change knows — `zen` and its `nav=0` alias, and `fs` —
 * keeping everything else (a board's `tv=1` and a defect's `full=1`
 * are the surface's own state and survive; §7.6: "Exiting an alias
 * URL drops only the chrome-off part"). `useZen`, `useOverlayRoute`
 * and `useSelectionRoute` seed a first entry with this so Back from a
 * shared deep link lands on the overview state instead of leaving the
 * app.
 */
export function dropDeepLinkFlags(query: Record<string, unknown> | undefined): Record<string, string> {
  const next = withFlags({ query })
  delete next.zen
  delete next.nav
  delete next.fs
  return next
}

/** the zen-exit query: drop `zen` and, on an ALIAS landing, the
 * alias's `nav` — the surface's own keys (`tv`, `full`) stay */
export function dropZenFlags(
  from: { name?: unknown; query?: Record<string, unknown> | undefined },
): Record<string, string> {
  const next = withFlags(from)
  const name = typeof from.name === 'string' ? from.name : ''
  const alias = (name === 'board' || name === 'defect-detail') && next.nav === '0'
  delete next.zen
  if (alias) delete next.nav
  return next
}

// re-export the router types the writers speak (type-only — lib/ never
// binds a router instance; the composables do)
export type { RouteLocationNormalizedLoaded, LocationQueryRaw }
