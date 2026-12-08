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
 *
 * THE MARK'S BOX (improve-stacked-bars-axis-mark design 7): a label's
 * status dot rides its label as a rich fragment with its own `width`
 * and `height` (the gap before the word a rich fragment of a width
 * alone), so under a `rich` key those two scale with the `fontSize`
 * beside them — a TV wall's dot keeps its proportion to its word (8 →
 * 10 beside 13 → 16.25). The axis label's OWN truncation `width` never
 * sits under `rich` and stays: the slot does not grow with the TV.
 * THE RADIUS IS THE DOT'S TOO (the opus UI review's F1): `borderRadius`
 * scales with the box (4 → 5), or a 10 px box keeps the 8 px box's radius
 * and the round dot turns a rounded square on the wall (a fill ratio of
 * 0.87 against a circle's 0.79, the ring a squircle with it).
 */
export function scaleFontSizes(node: unknown, scale: number): void {
  if (scale === 1) return
  walk(node, scale, false)
}

function walk(node: unknown, scale: number, inRich: boolean): void {
  if (!node || typeof node !== 'object') return
  if (Array.isArray(node)) {
    for (const item of node) walk(item, scale, inRich)
    return
  }
  const rec = node as Record<string, unknown>
  for (const [k, v] of Object.entries(rec)) {
    if (k === 'fontSize' && typeof v === 'number' && Number.isFinite(v)) rec[k] = v * scale
    else if (inRich && (k === 'width' || k === 'height' || k === 'borderRadius') && typeof v === 'number' && Number.isFinite(v)) rec[k] = v * scale
    else if (v && typeof v === 'object') walk(v, scale, inRich || k === 'rich')
  }
}
