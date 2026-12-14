/**
 * matrixMode (openspec fix-compare-unified, opus M1+M3+S1+S2): the
 * pure layer of MATRIX mode — the rail is a compact PARAMETER TABLE
 * (never 18 copies of the same test name):
 *
 *   - columns = ONLY the parameters that VARY across the variants;
 *     constants collapse into one muted "Shared:" caption
 *   - cells that differ from the base read the --tor-diff-* tokens —
 *     the table itself previews the parameter diff
 *   - the CURRENT variant is included and carries the Base mark
 *   - group-by (S2): any varying param when ≥2 vary; the grouped
 *     column moves to the group header
 *
 * The wire: GET /testruns/{run}/results?fields=parameters (the
 * backend field this change adds) — one listing, every variant's
 * values; no per-variant document fetches.
 */
import type { PairLineChip } from './compareModes'

/** one variant row of the rail (the anchor's own params come from its
 * doc; siblings' from the listing's parameters field) */
export interface MatrixVariant {
  rid: string
  status: string
  duration: number
  seq: number
  createdAt: number
  message?: string
  params: Record<string, string>
  /** the anchor result (the variant the user came from) */
  isCurrent: boolean
}

/** the table's column model: the varying params are columns; the
 * shared ones collapse to the caption (opus M3's exact anatomy) */
export interface MatrixColumns {
  varying: string[]
  shared: { name: string; value: string }[]
}

/** varying = at least two distinct values across the variants
 * (ordered by first appearance — the ingest order reads naturally) */
export function matrixColumns(variants: MatrixVariant[]): MatrixColumns {
  const order: string[] = []
  const values = new Map<string, Set<string>>()
  for (const v of variants) {
    for (const [k, val] of Object.entries(v.params)) {
      if (!values.has(k)) {
        values.set(k, new Set())
        order.push(k)
      }
      values.get(k)!.add(val)
    }
  }
  const varying = order.filter((k) => (values.get(k)?.size ?? 0) > 1)
  const shared: { name: string; value: string }[] = []
  for (const k of order) {
    if ((values.get(k)?.size ?? 0) === 1) shared.push({ name: k, value: variants[0]?.params[k] ?? '' })
  }
  return { varying, shared }
}

/** one param cell vs the base row: the diff preview's predicate */
export function cellDiffers(base: MatrixVariant | undefined, v: MatrixVariant, param: string): boolean {
  if (!base || v.rid === base.rid) return false
  return (v.params[param] ?? '') !== (base.params[param] ?? '')
}

/** does the VARIANT differ from the base at all (status or message —
 * S1's "Differs from base" chip; params differ by construction in
 * this mode, so they never count) */
export function variantDiffers(base: MatrixVariant | undefined, v: MatrixVariant): boolean {
  if (!base || v.rid === base.rid) return false
  return v.status !== base.status || (v.message ?? '') !== (base.message ?? '')
}

/** M8's default target: the FIRST variant that differs (status or
 * params) from the base — the question the mode exists to answer */
export function defaultMatrixTarget(variants: MatrixVariant[], baseRid: string): string {
  const base = variants.find((v) => v.rid === baseRid)
  const differing = variants.find((v) => {
    if (!base || v.rid === baseRid) return false
    return v.status !== base.status || JSON.stringify(v.params) !== JSON.stringify(base.params)
  })
  return differing?.rid ?? variants.find((v) => v.rid !== baseRid)?.rid ?? ''
}

/** M4's matrix line 2: the parameter DELTA as chips — only the
 * changed params, `browser chrome → firefox` on the diff tokens; the
 * identical ones collapse to the muted "+N identical" disclosure
 * (sameness is not a signal). */
export function matrixPairLine(base: MatrixVariant | undefined, target: MatrixVariant | undefined): PairLineChip[] {
  const out: PairLineChip[] = []
  if (!base || !target) return out
  const keys = new Set([...Object.keys(base.params), ...Object.keys(target.params)])
  const changed: { k: string; a: string; b: string }[] = []
  let identical = 0
  for (const k of keys) {
    const a = base.params[k] ?? ''
    const b = target.params[k] ?? ''
    if (a !== b) changed.push({ k, a, b })
    else identical++
  }
  for (const c of changed) {
    out.push({
      kind: 'diff',
      text: `${c.k} ${c.a || '∅'} → ${c.b || '∅'}`,
      title: `parameter ${c.k} differs between the two variants`,
    })
  }
  if (!changed.length) out.push({ kind: 'muted', text: 'identical parameters', title: 'the two variants carry the same parameter values' })
  if (identical > 0 && changed.length) out.push({ kind: 'muted', text: `+${identical} identical`, title: `${identical} parameters are identical on both sides` })
  return out
}

/** the diff body's Parameters lead (M4): one row per param — changed
 * rows marked (the +/− glyph + the amber data mark, never a status
 * hue), identical rows quiet */
export interface ParamDeltaRow {
  name: string
  base: string
  target: string
  changed: boolean
}

export function paramDeltaRows(base: MatrixVariant | undefined, target: MatrixVariant | undefined): ParamDeltaRow[] {
  if (!base || !target) return []
  const keys = new Set([...Object.keys(base.params), ...Object.keys(target.params)])
  return [...keys]
    .sort((a, b) => a.localeCompare(b))
    .map((k) => {
      const bv = base.params[k] ?? ''
      const tv = target.params[k] ?? ''
      return { name: k, base: bv, target: tv, changed: bv !== tv }
    })
}

// --- S1 filters --------------------------------------------------------------------

export interface MatrixFilterState {
  statuses: Set<string>
  /** per-VARYING-param facet: chosen values (multi-select) */
  facets: Record<string, Set<string>>
  /** status or message differs from the base */
  differsOnly: boolean
}

export function emptyMatrixFilter(): MatrixFilterState {
  return { statuses: new Set(), facets: {}, differsOnly: false }
}

export function matrixRowPasses(
  f: MatrixFilterState,
  variants: MatrixVariant[],
  baseRid: string,
  v: MatrixVariant,
): boolean {
  if (f.statuses.size > 0 && !f.statuses.has(v.status)) return false
  if (f.differsOnly && !variantDiffers(variants.find((x) => x.rid === baseRid), v)) return false
  for (const [k, chosen] of Object.entries(f.facets)) {
    if (!chosen.size) continue
    if (!chosen.has(v.params[k] ?? '')) return false
  }
  return true
}

// --- S2 group-by -------------------------------------------------------------------

/** one group of variants under a grouped param value */
export interface MatrixGroup {
  /** the grouped param's value on every row in the group */
  value: string
  rows: MatrixVariant[]
}

/** group by one varying param: the grouped column leaves the table
 * (its value moves to the header); groups render worst-status-first
 * within the original order */
export function groupVariants(variants: MatrixVariant[], by: string): MatrixGroup[] {
  const order: string[] = []
  const map = new Map<string, MatrixVariant[]>()
  for (const v of variants) {
    const key = v.params[by] ?? ''
    if (!map.has(key)) {
      map.set(key, [])
      order.push(key)
    }
    map.get(key)!.push(v)
  }
  const rank = (s: string): number => (s === 'failed' ? 0 : s === 'broken' ? 1 : s === 'unknown' ? 2 : s === 'skipped' ? 3 : 4)
  return order.map((value) => ({ value, rows: map.get(value)! })).sort((a, b) => {
    const wa = Math.min(...a.rows.map((r) => rank(r.status)))
    const wb = Math.min(...b.rows.map((r) => rank(r.status)))
    return wa - wb
  })
}
