/**
 * RunsRow's model — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so it lives in this sibling module, where every language tool resolves
 * it; the SFC imports and re-exports it. Types, consts and pure helpers:
 * nothing here holds state.
 */

import type { RouteLocationRaw } from 'vue-router'

/** the wire row widened by the surface's derivations (see RunsSurface) */
export interface RunsRowData {
  resultId: string
  caseId: string
  caseName: string
  testrunId: string
  runTitle: string
  branch: string
  status: string
  durationMs: number
  messageFirstLine: string
  bodyDiffers: boolean
  createdAt: number
  matchState: 'matched' | 'ran' | 'passed' | 'skipped'
  caseFullName?: string
  resultFullName?: string
  retries: number
  attempts: {
    resultId: string
    status: string
    matched: boolean
    durationMs: number
    at: number
    attemptNo: number
  }[]
  /** the row's run's CHOSEN prop chips (the By-test-name grammar) */
  rowProps: [string, string][]
  /** the vs pairing (M8): the link target, or the honest degrade */
  vs: RouteLocationRaw | null
  vsReason: string
  vsBase: string
  showVs: boolean
  /** fix-compare-unified M6: the row is a comparison BASELINE — no
   *  older run is loaded, so this row anchors what the rows above it
   *  compare against (the Base glyph in the compare cell) */
  baseline: boolean
}

/** one failure's text, once fetched (the surface owns the fetch) */
export interface RunsRowDoc {
  status: string
  message: string
  trace: string
}

/** a failure row renders a body in its collapsible */
export function isFailureRow(r: RunsRowData): boolean {
  const s = r.status || 'failed'
  return s === 'failed' || s === 'broken' || s === 'unknown'
}

/** does the row have anything to disclose? (attempts beyond the first,
 *  or a failure body to render — a plain passed row has neither).
 *  EXPORTED for the surface's keyboard walk (fix-ui-polish item 8),
 *  which asks the same question for →/← row disclosure. */
export function hasRowDisclosure(r: RunsRowData): boolean {
  return r.retries > 0 || isFailureRow(r)
}
