/**
 * dashboardLayout (add-dashboard-refactoring §3.1/§3.4, slice C): the
 * doc v2 grid geometry — 24 columns × 40px rows, gap 12 — plus the
 * v1→v2 migration (x*2, w*2; y/h rounded with collision compaction)
 * and the first-fit placement for "+ Add widget".
 *
 * ONE home for the geometry every dashboard surface reads (the runtime
 * grid, the editor lattice, the builder save); the server mirrors the
 * same bounds in internal/query/dashboards.go (the client migration is
 * the belt-and-suspenders for docs served before the server normalized
 * at read — the server is the parser of record).
 */
import type { DashboardDoc, GridPos, Widget, WidgetType } from '@/api/types'

/** doc v2 (design 3.1): 24 columns, 40px rows, 12px gap */
export const DOC_VERSION = 2
export const GRID_COLS = 24
export const ROW_H = 40
export const GAP = 12

/** the v1 grid (12 columns, 72px rows) — the migration source */
export const V1_COLS = 12
export const V1_ROW_H = 72
/**
 * The v1→v2 vertical scale maps PIXELS, not bare row counts:
 * (72+12)/(40+12) = 84/52. The design's literal n*72/40 drifts ~6% with
 * depth (the gap compounds differently), breaking the golden ±1-row
 * bound by y=7; the pixel-true scale keeps every y/h within half a unit
 * of rounding — the golden bound holds for ANY depth (design 7 risk:
 * "v1 → v2 → render geometry within ±1 row" is the contract).
 */
export const V1_ROW_SCALE = (V1_ROW_H + GAP) / (ROW_H + GAP)

/**
 * Default sizes per type (design 3.1/§3.4): the size a fresh widget
 * wants — also the first-fit footprint. kpi 4×2, verdict-pie 6×6,
 * every chart 8×5. (The satisfies keeps the literal key types: lookups
 * stay exhaustively typed instead of widening to string.)
 */
export const DEFAULT_SIZES = {
  kpi: { w: 4, h: 2 },
  'verdict-pie': { w: 6, h: 6 },
  'verdict-trend': { w: 8, h: 5 },
  'counts-bar': { w: 8, h: 5 },
  'metric-line': { w: 8, h: 5 },
  'quality-stack': { w: 8, h: 5 },
} as const satisfies Record<WidgetType, { w: number; h: number }>

/**
 * Minimum sizes per type (design 3.1, enforced by the editor's resize
 * clamps): a widget never shrinks below what its content needs.
 */
export const MIN_SIZES = DEFAULT_SIZES

/** rects overlap on the grid? (closed intervals of cells) */
export function overlaps(a: GridPos, b: GridPos): boolean {
  return a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h
}

/** does a rect fit inside the grid? */
export function inBounds(p: GridPos): boolean {
  return p.x >= 0 && p.w >= 1 && p.x + p.w <= GRID_COLS && p.y >= 0 && p.h >= 1
}

/**
 * firstFit (design 3.4): the first free slot large enough for a w×h
 * footprint, scanning top-to-bottom then left-to-right — NOT always the
 * bottom. Falls back to a row below everything when the grid is dense.
 */
export function firstFit(widgets: { gridPos: GridPos }[], w: number, h: number): GridPos {
  const maxRow = widgets.reduce((m, x) => Math.max(m, x.gridPos.y + x.gridPos.h), 0)
  for (let y = 0; y <= maxRow; y++) {
    for (let x = 0; x + w <= GRID_COLS; x++) {
      const cand = { x, y, w, h }
      if (!widgets.some((o) => overlaps(cand, o.gridPos))) return cand
    }
  }
  return { x: 0, y: maxRow, w, h }
}

/**
 * compactDown: the collision resolution for placement — the LOWEST y ≥
 * target where the rect fits under the already-placed set (vertical
 * compaction, the same policy grid-layout-plus applies on drags).
 */
function compactDown(rect: GridPos, placed: GridPos[]): GridPos {
  let y = rect.y
  // step down one row at a time while any placed rect blocks; bounded
  // by one row past the deepest placed bottom (a fit always exists there)
  const floor = placed.reduce((m, p) => Math.max(m, p.y + p.h), rect.y) + 1
  while (y < floor && placed.some((p) => overlaps({ ...rect, y }, p))) y++
  return { ...rect, y }
}

/**
 * migrateDoc (design 3.1): v1 → v2. x*2, w*2; y, h →
 * round(n*(72+12)/(40+12)) with h clamped to ≥2, then collision
 * compaction (rounding can grow rects into neighbors: widgets resolve
 * top-left first, each pushed to the lowest non-overlapping y). v2+
 * docs pass through unchanged (idempotent — geometry never drifts on
 * re-load).
 *
 * GEOMETRY BOUND, precisely stated (the flat ±1-row claim is false for
 * stacks of min-height widgets): a widget's rendered top stays within
 * ONE v2 row (52px) of its v1 rendering PLUS the accumulated height
 * inflation of widgets stacked above whose mapped height exceeds their
 * source height (≤26px each from rounding; h=1 widgets are the worst
 * case at +20px each — the h≥2 floor maps 84px of source onto 104px,
 * so a 24-stack of h=1 widgets drifts ~20px per widget BY
 * CONSTRUCTION). Deep-stack goldens pin the bound here and in
 * TestDashboardMigrationGeometry (Go).
 */
export function migrateDoc(doc: DashboardDoc): DashboardDoc {
  if (!doc || (doc.version ?? 1) >= DOC_VERSION) return doc
  const out: DashboardDoc = { ...doc, version: DOC_VERSION }
  const mapped = doc.widgets.map((w) => ({
    ...w,
    gridPos: {
      x: Math.min(w.gridPos.x * 2, GRID_COLS - 2),
      y: Math.max(0, Math.round(w.gridPos.y * V1_ROW_SCALE)),
      w: Math.min(Math.max(w.gridPos.w * 2, 2), GRID_COLS),
      h: Math.max(2, Math.round(w.gridPos.h * V1_ROW_SCALE)),
    } as GridPos,
  }))
  // collision compaction in reading order (y, then x): deterministic
  const ordered = [...mapped].sort((a, b) => a.gridPos.y - b.gridPos.y || a.gridPos.x - b.gridPos.x)
  const placed: GridPos[] = []
  const byId = new Map<string, Widget>()
  for (const w of ordered) {
    const next = compactDown(w.gridPos, placed)
    placed.push(next)
    byId.set(w.id, { ...w, gridPos: next })
  }
  // keep the ORIGINAL widget order (doc order is render order)
  out.widgets = doc.widgets.map((w) => byId.get(w.id) ?? w)
  return out
}

/**
 * The rendered pixel geometry of one rect on a grid (rows × rowH with
 * gap) — the golden-test math: a migrated widget must land within one
 * v2 row (ROW_H + GAP px) of where the v1 doc rendered.
 */
export function pxGeometry(p: GridPos, rowH: number, gap: number): { top: number; height: number } {
  return {
    top: p.y * (rowH + gap),
    height: p.h * rowH + (p.h - 1) * gap,
  }
}

// ── the mobile-law geometry (fable Block 0 §2.4, R4) ──────────────────

/**
 * The compact stack's height math, ONE home: a widget keeps its row
 * footprint honestly — h rows × ROW_H plus the (h-1) inner gaps — so a
 * stacked chart keeps the aspect its desktop gridPos promises.
 */
export function stackHeight(h: number): number {
  return h * ROW_H + (h - 1) * GAP
}

/**
 * The compact stack's render order (§2.4: "order by (y, x)") — the
 * wide grid places by absolute coordinates so doc order is free; the
 * stack flows, so its order is READING order.
 */
export function readingOrder<T extends { gridPos: GridPos }>(widgets: T[]): T[] {
  return [...widgets].sort((a, b) => a.gridPos.y - b.gridPos.y || a.gridPos.x - b.gridPos.x)
}

/**
 * narrowFlow (§2.4 narrow tier): the grid STAYS 24 columns, but
 * widgets narrower than NARROW_PROMOTE_MIN promote to it and KPI
 * tiles promote to NARROW_TILE_COLS (tiles pair 2-up). Promotion
 * changes spans, so positions re-flow through firstFit in (y, x)
 * order (in-place span swaps would overlap the doc's neighbors — a
 * 4×w=6 tile row promoted to 12 spans half the grid). Heights are
 * untouched; the result maps widget id → the tier's GridPos. Wide
 * NEVER flows (the 1440 pair is pixel-stable).
 */
export const NARROW_PROMOTE_MIN = 6
export const NARROW_TILE_COLS = 12

export function narrowFlow(widgets: Widget[]): Map<string, GridPos> {
  const out = new Map<string, GridPos>()
  const placed: { gridPos: GridPos }[] = []
  for (const w of readingOrder(widgets)) {
    const floor = w.type === 'kpi' ? NARROW_TILE_COLS : NARROW_PROMOTE_MIN
    const width = Math.min(Math.max(w.gridPos.w, floor), GRID_COLS)
    const fit = firstFit(placed, width, w.gridPos.h)
    placed.push({ gridPos: fit })
    out.set(w.id, fit)
  }
  return out
}
