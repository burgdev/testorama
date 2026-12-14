/**
 * useGroupingRecent (improve-dashboards design 1): the picker's RECENT
 * section — the last five DISTINCT groupings applied in the project,
 * most recent first, kept in the account preference `grouping_recent`
 * (per project) and written whenever a grouping becomes active: a pick,
 * a preset, a quick chip or a URL (the level control watches its own
 * value, so every path through the host lands here once).
 *
 * A recorded deliberate choice, like `grouping_last` — never
 * tie-breaker 3's last-viewed note. The value trims itself under the
 * server's 4 KiB cap before every write (the coldest project's oldest
 * entry first), so the sync never meets a 400.
 */
import { computed } from 'vue'
import { usePref } from '@/stores/prefs'
import { GROUPING_ENTRY_MAX, GROUPING_RECENT_MAX, fitPrefValue, type GroupingRecentPref } from '@/lib/prefs/registry'

/** the pure writer: `groupBy` becomes the project's most recent entry;
 *  the same value already first writes nothing (the same reference comes
 *  back, so the caller skips the store write) */
export function rememberGrouping(value: GroupingRecentPref | undefined, projectId: string, groupBy: string): GroupingRecentPref {
  const g = groupBy.trim()
  // an entry the validator would refuse (over three keys of 128) is never
  // written: one such entry would invalidate the WHOLE stored value at
  // the next load (the code review's F14)
  if (!g || g.length > GROUPING_ENTRY_MAX) return value ?? {}
  const prev = value?.[projectId] ?? []
  const next = [g, ...prev.filter((x) => x !== g)].slice(0, GROUPING_RECENT_MAX)
  if (next.length === prev.length && next.every((x, i) => x === prev[i])) return value ?? {}
  const draft: GroupingRecentPref = { ...(value ?? {}) }
  delete draft[projectId] // the touched project is the hottest
  draft[projectId] = next
  return fitPrefValue(draft, (d) => {
    // the coldest project (first in write order) loses its oldest entry
    const projects = Object.keys(d)
    if (projects.length <= 1) return false // the entry just written is never the price
    const coldest = projects[0]!
    const list = d[coldest]!
    list.pop()
    if (!list.length) delete d[coldest]
    return true
  })
}

/** the composable: the project's recent groupings (most recent first)
 *  and the writer; `project` is read lazily so a route change re-points */
export function useGroupingRecent(project: () => string) {
  const recent = usePref('grouping_recent')
  const list = computed(() => recent.value.value[project()] ?? [])
  function remember(groupBy: string) {
    const next = rememberGrouping(recent.value.value, project(), groupBy)
    if (next !== recent.value.value) recent.set(next)
  }
  return { list, remember }
}
