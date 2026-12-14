/**
 * dashboardLayout spec (add-dashboard-refactoring §3.1/§3.4, slice C):
 * the v1→v2 migration GOLDEN (rendered geometry within ±1 v2 row — the
 * design-7 risk contract), idempotence (a v2 doc never drifts), the
 * collision compaction, and the first-fit placement.
 */
import { describe, expect, it } from 'vitest'
import {
  DEFAULT_SIZES,
  GAP,
  GRID_COLS,
  MIN_SIZES,
  ROW_H,
  V1_ROW_H,
  firstFit,
  migrateDoc,
  overlaps,
  pxGeometry,
} from '@/lib/dashboardLayout'
import type { DashboardDoc, GridPos, Widget } from '@/api/types'

const w = (id: string, p: GridPos, extra?: Partial<Widget>): Widget => ({
  id,
  type: 'kpi',
  title: id,
  gridPos: p,
  query: { source: 'runs', metric: 'pass_rate' },
  ...extra,
})

const doc = (version: number, widgets: Widget[]): DashboardDoc => ({ version, name: 'T', widgets })

describe('migrateDoc — the v1→v2 golden (geometry within ±1 row)', () => {
  it('maps x*2, w*2 and keeps rendered top/height within one v2 row (52px) for every widget', () => {
    const v1 = doc(1, [
      w('a', { x: 0, y: 0, w: 3, h: 2 }),
      w('b', { x: 3, y: 2, w: 9, h: 5 }, { type: 'verdict-trend' }),
      w('c', { x: 0, y: 7, w: 12, h: 4 }, { type: 'counts-bar' }),
      w('d', { x: 5, y: 11, w: 4, h: 3 }, { type: 'verdict-pie' }),
      w('e', { x: 0, y: 14, w: 6, h: 8 }, { type: 'metric-line' }),
    ])
    const v2 = migrateDoc(v1)
    expect(v2.version).toBe(2)
    const TOL = ROW_H + GAP // ±1 v2 row (40px + 12px gap)
    const byId = new Map(v2.widgets.map((x) => [x.id, x]))
    for (const orig of v1.widgets) {
      // x/w map exactly (both grids span the full width)
      expect(byId.get(orig.id)!.gridPos.x).toBe(orig.gridPos.x * 2)
      expect(byId.get(orig.id)!.gridPos.w).toBe(orig.gridPos.w * 2)
      // rendered geometry: the v1 rect on 72px rows vs the v2 rect on 40px
      const g1 = pxGeometry(orig.gridPos, V1_ROW_H, GAP)
      const g2 = pxGeometry(byId.get(orig.id)!.gridPos, ROW_H, GAP)
      expect(Math.abs(g2.top - g1.top)).toBeLessThanOrEqual(TOL)
      expect(Math.abs(g2.height - g1.height)).toBeLessThanOrEqual(TOL)
    }
  })

  it('deep boards stay within the golden bound (the pixel-true scale, not n*72/40)', () => {
    // y=20 on 72px rows: the naive n*72/40 formula would drift 192px
    // (3.7 rows); the pixel-true scale must stay within one row
    const v1 = doc(1, [w('deep', { x: 0, y: 20, w: 6, h: 3 }, { type: 'verdict-trend' })])
    const v2 = migrateDoc(v1)
    const g1 = pxGeometry(v1.widgets[0].gridPos, V1_ROW_H, GAP)
    const g2 = pxGeometry(v2.widgets[0].gridPos, ROW_H, GAP)
    expect(Math.abs(g2.top - g1.top)).toBeLessThanOrEqual(ROW_H + GAP)
  })

  it('DEEP STACK of h=2 widgets: ±1 row holds at any depth (h=2 maps exactly: 3 rows = 156px)', () => {
    const widgets = Array.from({ length: 24 }, (_, i) =>
      w(`s${i}`, { x: 0, y: i * 2, w: 8, h: 2 }, { type: 'kpi' }))
    const v1 = doc(1, widgets)
    const v2 = migrateDoc(v1)
    // source: y=2i rows of 84px → top 168i px; migrated stack: each h=2
    // maps to exactly 3 rows (156px) — no inflation, tops stay ±1 row
    for (let i = 0; i < widgets.length; i++) {
      const g1 = pxGeometry(widgets[i].gridPos, V1_ROW_H, GAP)
      const g2 = pxGeometry(v2.widgets[i].gridPos, ROW_H, GAP)
      expect(Math.abs(g2.top - g1.top)).toBeLessThanOrEqual(ROW_H + GAP)
    }
    for (const a of v2.widgets) {
      for (const b of v2.widgets) {
        if (a.id !== b.id) expect(overlaps(a.gridPos, b.gridPos)).toBe(false)
      }
    }
  })

  it('DEEP STACK of h=1 widgets: the documented bound (52px + 20px per stacked floor-inflated widget)', () => {
    // h=1 maps to h=2 (the design's floor): 84px of source on 104px of
    // target — each stacked widget inflates the next top by 20px. The
    // flat ±1-row claim is FALSE here by construction; the documented
    // bound is 52 + 20·i px (the relaxed claim, review should-fix 5)
    const widgets = Array.from({ length: 24 }, (_, i) =>
      w(`s${i}`, { x: 0, y: i, w: 8, h: 1 }, { type: 'kpi' }))
    const v1 = doc(1, widgets)
    const v2 = migrateDoc(v1)
    for (let i = 0; i < widgets.length; i++) {
      const g1 = pxGeometry(widgets[i].gridPos, V1_ROW_H, GAP)
      const g2 = pxGeometry(v2.widgets[i].gridPos, ROW_H, GAP)
      expect(g2.top - g1.top).toBeGreaterThanOrEqual(0) // compaction only pushes DOWN
      expect(g2.top - g1.top).toBeLessThanOrEqual(ROW_H + GAP + 20 * i)
    }
    for (const a of v2.widgets) {
      expect(a.gridPos.h).toBe(2) // the h ≥ 2 floor
      for (const b of v2.widgets) {
        if (a.id !== b.id) expect(overlaps(a.gridPos, b.gridPos)).toBe(false)
      }
    }
  })

  it('rounding collisions compact: no overlaps, everything in bounds, order preserved', () => {
    // two widgets whose rounded rects would overlap at the same y
    const v1 = doc(1, [
      w('a', { x: 0, y: 1, w: 6, h: 3 }, { type: 'verdict-trend' }),
      w('b', { x: 0, y: 2, w: 6, h: 2 }, { type: 'verdict-pie' }),
    ])
    const v2 = migrateDoc(v1)
    expect(v2.widgets.map((x) => x.id)).toEqual(['a', 'b']) // doc order kept
    for (const a of v2.widgets) {
      expect(a.gridPos.x).toBeGreaterThanOrEqual(0)
      expect(a.gridPos.x + a.gridPos.w).toBeLessThanOrEqual(GRID_COLS)
      expect(a.gridPos.h).toBeGreaterThanOrEqual(2)
      for (const b of v2.widgets) {
        if (a.id !== b.id) expect(overlaps(a.gridPos, b.gridPos)).toBe(false)
      }
    }
    // 'a' stays at its rounded y; 'b' compacts BELOW the collision
    expect(v2.widgets[0].gridPos.y).toBe(Math.round(1 * (V1_ROW_H + GAP) / (ROW_H + GAP)))
    expect(v2.widgets[1].gridPos.y).toBeGreaterThanOrEqual(
      v2.widgets[0].gridPos.y + v2.widgets[0].gridPos.h,
    )
  })

  it('is idempotent: a v2 doc passes through unchanged (no drift on reload)', () => {
    const v2 = doc(2, [w('a', { x: 7, y: 3, w: 10, h: 6 }, { type: 'counts-bar' })])
    const again = migrateDoc(v2)
    expect(again).toBe(v2) // same reference, zero mutation
    const once = migrateDoc(migrateDoc(doc(1, [w('a', { x: 1, y: 4, w: 5, h: 3 })])))
    const twice = migrateDoc(migrateDoc(doc(1, [w('a', { x: 1, y: 4, w: 5, h: 3 })])))
    expect(once).toEqual(twice)
  })
})

describe('firstFit — the + Add widget placement (§3.4)', () => {
  it('finds the FIRST free slot large enough, not always the bottom', () => {
    const placed = [{ gridPos: { x: 0, y: 0, w: 12, h: 5 } }, { gridPos: { x: 12, y: 0, w: 12, h: 5 } }]
    // a 8×5 hole exists at row 5 under the second widget? no: row 0 is
    // full; the first 8-wide slot is at y=5
    expect(firstFit(placed, 8, 5)).toEqual({ x: 0, y: 5, w: 8, h: 5 })
    // a 4×2 fits in the gap to the RIGHT of nothing at y=0? row 0 is
    // fully occupied (0-11, 12-23), so y=5 too
    expect(firstFit(placed, 4, 2)).toEqual({ x: 0, y: 5, w: 4, h: 2 })
  })

  it('fills pockets: a left-top hole is used before lower rows', () => {
    const placed = [
      { gridPos: { x: 0, y: 0, w: 16, h: 5 } }, // leaves 16..24 free at y=0..4
    ]
    expect(firstFit(placed, 6, 5)).toEqual({ x: 16, y: 0, w: 6, h: 5 })
  })

  it('falls to a fresh row below everything when the grid is dense', () => {
    const placed = Array.from({ length: 3 }, (_, r) => ({
      gridPos: { x: 0, y: r * 5, w: GRID_COLS, h: 5 },
    }))
    expect(firstFit(placed, 8, 5)).toEqual({ x: 0, y: 15, w: 8, h: 5 })
  })
})

describe('grid constants (§3.1)', () => {
  it('v2 = 24 columns × 40px rows; defaults/minima per type: kpi 4×2, pie 6×6, charts 8×5', () => {
    expect(GRID_COLS).toBe(24)
    expect(ROW_H).toBe(40)
    expect(DEFAULT_SIZES.kpi).toEqual({ w: 4, h: 2 })
    expect(DEFAULT_SIZES['verdict-pie']).toEqual({ w: 6, h: 6 })
    expect(DEFAULT_SIZES['verdict-trend']).toEqual({ w: 8, h: 5 })
    expect(DEFAULT_SIZES['counts-bar']).toEqual({ w: 8, h: 5 })
    expect(DEFAULT_SIZES['metric-line']).toEqual({ w: 8, h: 5 })
    expect(DEFAULT_SIZES['quality-stack']).toEqual({ w: 8, h: 5 })
    expect(MIN_SIZES).toEqual(DEFAULT_SIZES)
  })
})
