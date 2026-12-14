/**
 * boardRefresh (add-dashboard-refactoring §5.1, slice D): the board
 * auto-refresh cadence — ONE module-level home shared by the tab strip
 * control (DashboardTabs), the board view (DashboardBoardView), the
 * bare/TV header (BoardBareHeader), and the single-widget route
 * (BoardWidgetView). Only one of those surfaces is ever mounted at a
 * time (the shell renders one board), so a module singleton is the
 * honest shape — simpler than a pinia store for two refs and a timer.
 *
 * The contract (design §5.1):
 *   - the ⟳ control offers Off / 30s / 1m / 5m / On run finish;
 *   - `?refresh=` (seconds, MIN 30) overrides the doc's default
 *     (`doc.refresh`, set in the dashboard settings panel; 0/absent = off);
 *   - the live SSE store triggers a refresh when a testrun in the
 *     project finishes — boards update when data changes, not only on a
 *     timer (interval modes get the event trigger TOO; "On run finish"
 *     is event-only; Off is fully manual);
 *   - a trigger NEVER fights the runtime's request sequence id: it only
 *     bumps `generation`, the runtime's existing watch re-runs load(),
 *     and stale responses keep dropping by the seq guard (§4.2).
 */
import { ref, watch, onScopeDispose } from 'vue'
import { useLiveStore } from '@/stores/live'
import { storedKey } from '@/api/client'

export type RefreshMode =
  | { kind: 'off' }
  | { kind: 'interval'; sec: number }
  | { kind: 'run' }

/** the ⟳ control's choices (the value is the ?refresh= URL token) */
export const REFRESH_CHOICES: { value: string; label: string; short: string }[] = [
  { value: 'off', label: 'Off', short: 'Off' },
  { value: '30', label: 'Every 30 seconds', short: '30s' },
  { value: '60', label: 'Every minute', short: '1m' },
  { value: '300', label: 'Every 5 minutes', short: '5m' },
  { value: 'run', label: 'On run finish', short: 'Run' },
]

/** the TV/kiosk floor: sub-30s cadences would hammer the widget-data
 *  endpoint for no visible gain on a screen nobody sits at */
export const MIN_REFRESH_SEC = 30

/**
 * parse one ?refresh= token into a mode; null = the param is absent (or
 * unparseable junk) → the doc's default rules. 'off'/'0' force off even
 * when the doc default is on; 'run' (aliases: 'sse', 'onrun') is the
 * event-driven mode; numbers clamp up to the 30s floor.
 */
export function refreshModeFromQuery(v: unknown): RefreshMode | null {
  if (v === undefined || v === null || v === '') return null
  const s = String(v).trim().toLowerCase()
  if (s === 'off' || s === '0') return { kind: 'off' }
  if (s === 'run' || s === 'sse' || s === 'onrun') return { kind: 'run' }
  const n = Number(s)
  if (Number.isFinite(n) && n > 0) return { kind: 'interval', sec: Math.max(MIN_REFRESH_SEC, Math.floor(n)) }
  return null
}

/** the doc's stored default (DashboardSettingsPanel writes seconds) */
export function refreshModeFromDoc(sec: number | undefined | null): RefreshMode {
  const n = Number(sec ?? 0)
  return n > 0 ? { kind: 'interval', sec: Math.max(MIN_REFRESH_SEC, Math.floor(n)) } : { kind: 'off' }
}

/** the control's short label for a mode (⟳ 1m / ⟳ Run / ⟳ Off) */
export function refreshShortLabel(m: RefreshMode): string {
  if (m.kind === 'run') return 'Run'
  if (m.kind === 'off') return 'Off'
  if (m.sec % 60 === 0) return `${m.sec / 60}m`
  return `${m.sec}s`
}

/** is the board live-updating (the header's live dot)? */
export function modeIsLive(m: RefreshMode): boolean {
  return m.kind !== 'off'
}

// ── the singleton state (one board surface at a time; see the header) ──

/** bump = "refresh now" — the runtime's watch re-runs load() through the
 *  SAME sequence-id path as every other reload (stale drops intact) */
const generation = ref(0)
/** the LAST COMPLETED data load (written by the runtime, read by the
 *  bare header's "updated HH:MM" stamp); 0 = nothing loaded yet */
const lastRefreshAt = ref(0)

let timer: ReturnType<typeof setInterval> | null = null
let currentMode: RefreshMode = { kind: 'off' }

function clearTimer() {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

/** set the cadence (a component-scoped wrapper: `useBoardAutoRefresh`
 *  manages the lifetime; calling this directly is for tests) */
export function setBoardRefreshMode(m: RefreshMode) {
  currentMode = m
  clearTimer()
  if (m.kind === 'interval') timer = setInterval(() => { generation.value++ }, m.sec * 1000)
}

/** manual/event-driven trigger (the SSE run-finish path, tests) */
export function triggerBoardRefresh() {
  generation.value++
}

/** the runtime marks a completed batch (the header stamp's source) */
export function markBoardRefreshed() {
  lastRefreshAt.value = Date.now()
}

/** read-only handles for the reactive bits (the runtime watches
 *  generation; the headers read lastRefreshAt) */
export function useBoardRefreshState() {
  return { generation, lastRefreshAt, mode: () => currentMode }
}

/** the effective mode from URL + doc (the one resolver every surface
 *  shares): the URL token wins, else the doc default, else off */
export function effectiveRefreshMode(urlToken: unknown, docRefresh: number | undefined | null): RefreshMode {
  return refreshModeFromQuery(urlToken) ?? refreshModeFromDoc(docRefresh)
}

/**
 * useBoardAutoRefresh: the board surface's refresh lifecycle.
 *
 * Owns TWO things while `active`:
 *   1. the cadence timer (mode → setBoardRefreshMode; cleared on
 *      inactive/unmount);
 *   2. the live-store subscription — `project.<id>` scoped, and ONLY
 *      while the mode is live (review fix-first 2: OFF SUBSCRIBES TO
 *      NOTHING — the subscription gate includes the mode, so an off
 *      board never holds an SSE connection open on a board view or an
 *      embed).
 *
 * The trigger wiring (the NARROWED reading, review fix-first 2):
 *   - testrun.finished is the ONE frame both live modes trigger on
 *     (interval boards update when data changes, not only on a timer;
 *     run boards are exactly this frame);
 *   - run mode additionally rides ONLY the transport's POLLING true-up
 *     ticks — a polling deployment delivers no frames at all, so its
 *     periodic onResume is the last signal (and it is loose there by
 *     design: started runs and reconnects ride the same ticks). Under
 *     live SSE the connect/reconnect onResume stays silent (the mount
 *     fetch already covered it); a started run never triggers a
 *     live-SSE board.
 */
export function useBoardAutoRefresh(o: {
  project: () => string
  mode: () => RefreshMode
  active: () => boolean
}) {
  const live = useLiveStore()
  let unsub: (() => void) | null = null

  watch(
    [o.mode, o.active],
    ([m, a]) => setBoardRefreshMode(a ? m : { kind: 'off' }),
    { immediate: true },
  )

  function subscribe(p: string) {
    unsub?.()
    unsub = live.subscribe(
      {
        topics: [`project.${p}`],
        onEvent: (ev: { event: string }) => {
          // the ONE frame both live modes share: a finished testrun is
          // the data change the design names ("not only on a timer")
          if (ev.event === 'testrun.finished' && currentMode.kind !== 'off') triggerBoardRefresh()
        },
        onResume: () => {
          // run mode's FALLBACK only (see the header): polling ticks
          if (currentMode.kind === 'run' && live.conn === 'polling') triggerBoardRefresh()
        },
      },
      { apiKey: () => storedKey() },
    )
  }

  // OFF SUBSCRIBES TO NOTHING: the gate includes the mode — a mode
  // flip re-subscribes/unsubscribes through the same watch
  watch(
    [() => o.project(), o.active, () => o.mode().kind !== 'off'],
    ([p, a, wantsLive]) => {
      if (a && p && wantsLive) subscribe(p)
      else {
        unsub?.()
        unsub = null
      }
    },
    { immediate: true },
  )

  onScopeDispose(() => {
    unsub?.()
    unsub = null
    clearTimer()
  })
}
