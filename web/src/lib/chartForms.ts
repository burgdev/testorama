/**
 * chartForms (improve-dashboards design 3): THE ONE TABLE of the chart
 * forms a widget offers — per family and per axis — and the resolution
 * law that picks the rendered form. Pure functions, no DOM: the
 * renderer, the board runtime and the builder's config panel all read
 * here; nothing else decides a form.
 *
 * THE AXES. A run trend (verdict trend, quality stack) plots runs on a
 * time axis — until a board grouping re-buckets it onto the GROUP axis
 * (fix-dashboards-grouping B1): its categories are then sorted by size,
 * and a line across them draws a trend that does not exist, so the
 * group axis offers no Lines, Steps or Area. A counts bar and a verdict
 * pie always speak a group axis (buckets); a metric line always a time
 * axis; a KPI is a scalar and offers nothing.
 *
 * THE RESOLUTION: the viewer's preference, else the document's
 * `display.form`, else the family default — and a stored form the family
 * does not offer on the CURRENT axis falls to the default (validate,
 * never throw: a viewer who stored Lines and then grouped the board
 * sees Stacked bars, and Lines again when the grouping clears).
 *
 * THE PREFERENCE (`chart_forms`, account, projectMap): `{ [projectId]:
 * { "<boardId>/<widgetId>": form } }`. Its writers are pure and live
 * here: `withChartForm` touches the whole board (its entries become the
 * hottest), then trims the value under the server's 4 KiB value cap —
 * the COLDEST board's entries drop first; `clearBoardForms` is what the
 * board's Reset calls (that board's forms, never another board's).
 */
import type { ChartForm, Widget } from '@/api/types'
import { fitPrefValue, isChartForm, type ChartFormsPref } from '@/lib/prefs/registry'

export {
  CHART_FORMS,
  isChartForm,
  PREF_VALUE_MAX_BYTES,
  prefValueBytes,
  fitPrefValue,
  GROUPING_RECENT_MAX,
  type ChartFormsPref,
  type GroupingRecentPref,
} from '@/lib/prefs/registry'

/** the widget families that share a form table */
export type ChartFamily = 'run-trend' | 'counts' | 'verdict-pie' | 'metric' | 'kpi'

/** time: runs or captures along an axis; group: buckets sorted by size */
export type ChartAxis = 'time' | 'group'

/** every registered widget type belongs to exactly one family */
export function familyOf(type: Widget['type']): ChartFamily {
  switch (type) {
    case 'verdict-trend':
    case 'quality-stack':
      return 'run-trend'
    case 'counts-bar':
      return 'counts'
    case 'verdict-pie':
      return 'verdict-pie'
    case 'metric-line':
      return 'metric'
    default:
      return 'kpi'
  }
}

/** the axis a widget's answer plots on: a grouped answer (buckets — the
 *  CountsBarData wire shape) puts a run trend on the group axis */
export function chartAxisOf(type: Widget['type'], data: unknown): ChartAxis {
  switch (familyOf(type)) {
    case 'counts':
    case 'verdict-pie':
      return 'group'
    case 'metric':
    case 'kpi':
      return 'time'
    default:
      return isBucketData(data) ? 'group' : 'time'
  }
}

/** the grouped-mode detector of the wire shape (buckets) */
export function isBucketData(d: unknown): boolean {
  return !!d && typeof d === 'object' && !Array.isArray(d) && Array.isArray((d as { buckets?: unknown }).buckets)
}

/** the forms a family offers on an axis, in menu order (design 3's
 *  table; the first is the default) */
export function formsFor(family: ChartFamily, axis: ChartAxis): ChartForm[] {
  switch (family) {
    case 'run-trend':
      return axis === 'group'
        ? ['bars', 'horizontal-bars', 'percent', 'table']
        : ['bars', 'lines', 'area', 'steps', 'percent', 'horizontal-bars', 'table']
    case 'counts':
      return ['bars', 'horizontal-bars', 'donut', 'table']
    case 'verdict-pie':
      return ['donut', 'horizontal-bars', 'table']
    case 'metric':
      return ['lines', 'steps', 'bars', 'area', 'table']
    default:
      return []
  }
}

/** the family's default form on an axis (the table's first row) */
export function defaultForm(family: ChartFamily, axis: ChartAxis): ChartForm {
  return formsFor(family, axis)[0] ?? 'bars'
}

/** the form's name as the menu and the trigger's label read it — the
 *  stack families say "Stacked" where the chart stacks */
export function formLabel(form: ChartForm, family: ChartFamily): string {
  switch (form) {
    case 'bars':
      return family === 'run-trend' ? 'Stacked bars' : 'Bars'
    case 'horizontal-bars':
      return 'Horizontal bars'
    case 'lines':
      return 'Lines'
    case 'area':
      return family === 'run-trend' ? 'Stacked area' : 'Area'
    case 'steps':
      return 'Steps'
    case 'percent':
      return '100% stacked'
    case 'donut':
      return 'Donut'
    default:
      return 'Table'
  }
}

/** the menu rows: the offered forms with their labels */
export function formChoices(family: ChartFamily, axis: ChartAxis): { form: ChartForm; label: string }[] {
  return formsFor(family, axis).map((form) => ({ form, label: formLabel(form, family) }))
}

/** RESOLUTION (design 3): the preference, else the document's form, else
 *  the family default; a stored form the family does not offer on the
 *  current axis falls to the default. */
export function resolveForm(
  preference: ChartForm | undefined,
  document: ChartForm | undefined,
  family: ChartFamily,
  axis: ChartAxis,
): ChartForm {
  const offered = formsFor(family, axis)
  if (preference !== undefined && offered.includes(preference)) return preference
  if (document !== undefined && offered.includes(document)) return document
  return offered[0] ?? 'bars'
}

/** one widget's rendered form from its type, its answer and the stored
 *  switch — the one call the renderer and the board runtime share */
export function widgetForm(widget: Widget, data: unknown, stored: ChartForm | undefined): ChartForm {
  return resolveForm(stored, widget.display?.form, familyOf(widget.type), chartAxisOf(widget.type, data))
}

/** "your view: <form>" (design 3; opus's G2/G5): the viewer's stored
 *  switch resolves differently from what the document resolves to on
 *  this axis. Read only where the form trigger renders (`view`: view
 *  mode on a board) — the TV board, the single-widget surface and the
 *  builder show the author's form, whatever the viewer stored. A stored
 *  form the family cannot offer here resolves to the document's and
 *  says nothing. */
export function viewMark(widget: Widget, stored: ChartForm | undefined, data: unknown, view: boolean): string {
  if (!view || stored === undefined) return ''
  const family = familyOf(widget.type)
  const axis = chartAxisOf(widget.type, data)
  const resolved = resolveForm(stored, widget.display?.form, family, axis)
  const documented = resolveForm(undefined, widget.display?.form, family, axis)
  return resolved === documented ? '' : `your view: ${formLabel(resolved, family)}`
}

// ── the preference's pure writers ────────────────────────────────────────

/** the per-widget key inside a project's map */
export function chartFormKey(boardId: string, widgetId: string): string {
  return `${boardId}/${widgetId}`
}

/** the board half of a key (board ids carry no slash) */
function boardOf(key: string): string {
  const i = key.indexOf('/')
  return i === -1 ? key : key.slice(0, i)
}

/** the stored switch for one widget (undefined = none stored) */
export function storedChartForm(value: ChartFormsPref | undefined, projectId: string, key: string): ChartForm | undefined {
  const form = value?.[projectId]?.[key]
  return isChartForm(form) ? form : undefined
}

/** THE COLDEST BOARD, project-major: the first project in write order,
 *  its first key's board — its entries drop together, the project when
 *  it empties. (The value is a project map, so no order spans projects:
 *  the law reads "the coldest project's coldest board", said as such —
 *  the code review's F9.) */
function evictColdestBoard(draft: ChartFormsPref, keepProject: string, keepBoard: string): boolean {
  const projects = Object.keys(draft)
  for (const projectId of projects) {
    const keys = Object.keys(draft[projectId] ?? {})
    if (!keys.length) {
      delete draft[projectId]
      return true
    }
    const board = boardOf(keys[0]!)
    if (projects.length === 1 && board === keepBoard && projectId === keepProject) return false // the entry just written is never the price
    const map = draft[projectId]!
    for (const k of keys) if (boardOf(k) === board) delete map[k]
    if (!Object.keys(map).length) delete draft[projectId]
    return true
  }
  return false
}

/** set one widget's form: the whole board becomes the hottest (its
 *  entries re-inserted last), the project too, and the value is trimmed
 *  under the server's cap — the coldest project's coldest board's entries
 *  drop first */
export function withChartForm(value: ChartFormsPref | undefined, projectId: string, key: string, form: ChartForm): ChartFormsPref {
  const draft: ChartFormsPref = { ...(value ?? {}) }
  const board = boardOf(key)
  const map: Record<string, ChartForm> = { ...(draft[projectId] ?? {}) }
  for (const k of Object.keys(map)) {
    if (boardOf(k) === board) {
      const v = map[k]
      delete map[k]
      map[k] = v
    }
  }
  delete map[key] // the written entry is the board's hottest
  map[key] = form
  delete draft[projectId]
  draft[projectId] = map
  return fitPrefValue(draft, (d) => evictColdestBoard(d, projectId, board))
}

/** the board's Reset: that board's entries in that project, and no
 *  other board's, go; an emptied project goes with them */
export function clearBoardForms(value: ChartFormsPref | undefined, projectId: string, boardId: string): ChartFormsPref {
  if (!value?.[projectId]) return { ...(value ?? {}) }
  const map = { ...value[projectId] }
  for (const k of Object.keys(map)) if (boardOf(k) === boardId) delete map[k]
  const draft = { ...value }
  if (Object.keys(map).length) draft[projectId] = map
  else delete draft[projectId]
  return draft
}

