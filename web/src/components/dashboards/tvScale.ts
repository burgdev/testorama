/**
 * tvScale (add-dashboard-refactoring §5.1, slice D): the TV/kiosk
 * scale. `?nav=0&tv=1` sets the `--tor-dash-scale` token to `1.25` on
 * the board root — CSS text (widget titles, KPI values) multiplies
 * through calc() on the tokens, and ECharts fontSize values multiply
 * here (canvas text cannot read CSS vars, so the option walk is the
 * only lever).
 */
export const TV_SCALE = 1.25

/**
 * walk one built ECharts option and multiply every numeric `fontSize`
 * by `scale` (in place — the runtime builds a FRESH option per render,
 * so nothing shared is mutated). Every text surface that names a size
 * (root textStyle, axisLabel, legend, label, rich styles, tooltip)
 * carries `fontSize`, so the walk reaches all of them without knowing
 * the option's shape.
 */
export function scaleFontSizes(node: unknown, scale: number): void {
  if (scale === 1 || !node || typeof node !== 'object') return
  if (Array.isArray(node)) {
    for (const item of node) scaleFontSizes(item, scale)
    return
  }
  const rec = node as Record<string, unknown>
  for (const [k, v] of Object.entries(rec)) {
    if (k === 'fontSize' && typeof v === 'number' && Number.isFinite(v)) rec[k] = v * scale
    else if (v && typeof v === 'object') scaleFontSizes(v, scale)
  }
}
