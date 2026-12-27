/**
 * THE PURE CHART OPTION CHECK (split off metricCharts, openspec
 * improve-web-performance R6): what reads a stored chart option without
 * drawing it. No chart engine is imported here, so a route that only
 * checks an option (or normalizes a series answer) does not load one.
 * metricCharts re-exports it all; the sanitize laws are stated there.
 */
import type { SeriesGroup } from '@/api/types'

/** the JSON-safe subset an option tree may carry after validation */
export type JsonSafe =
  | string
  | number
  | boolean
  | null
  | JsonSafe[]
  | { [key: string]: JsonSafe }

/** strings that could become code at render time — mirrors internal/metrics/charts.go. */
const EVALISH = /\bfunction\b|=>|eval\s*\(|new\s+function\b|javascript:|import\s*\(|require\s*\(/i
/** keys that would overwrite JS built-ins when spread into an option object. */
const UNSAFE_KEYS = /^(__proto__|constructor|prototype)$/

export class OptionUnsafeError extends Error {}

/**
 * sanitizeOption validates a STORED option at load (function-safe subset)
 * and returns the tooltip hardening. Throws OptionUnsafeError when the
 * stored doc no longer passes the subset check.
 */
export function sanitizeOption(stored: unknown): Record<string, unknown> {
  const walked = walk(stored, [])
  if (typeof walked !== 'object' || walked === null || Array.isArray(walked)) {
    throw new OptionUnsafeError('stored option must be a JSON object')
  }
  return hardenTooltip(walked as Record<string, unknown>)
}

function walk(v: unknown, path: string[]): JsonSafe {
  if (typeof v === 'string') {
    if (EVALISH.test(v)) {
      throw new OptionUnsafeError(`option string at ${path.join('.')} is not JSON-safe`)
    }
    return v
  }
  if (Array.isArray(v)) return v.map((el, i) => walk(el, [...path, String(i)]))
  if (typeof v === 'object' && v !== null) {
    const out: Record<string, JsonSafe> = {}
    for (const [k, val] of Object.entries(v)) {
      if (UNSAFE_KEYS.test(k)) {
        throw new OptionUnsafeError(`option key "${k}" is not allowed`)
      }
      out[k] = walk(val, [...path, k])
    }
    return out
  }
  if (typeof v === 'number' && !Number.isFinite(v)) {
    throw new OptionUnsafeError('non-finite numbers are not JSON-safe')
  }
  if (typeof v === 'boolean' || v === null) return v
  if (typeof v === 'number') return v
  if (v === undefined) return null
  throw new OptionUnsafeError(`unsupported option value at ${path.join('.')}`)
}

/**
 * The HTML-sink closure — DEEP (metric-s2 review F1): richText+confine is
 * forced on EVERY tooltip object the walk finds, not just the top-level
 * one. ECharts allows a per-series `tooltip` (and one nested under an
 * `axisPointer` block); resting on the two environment facts — (a) only
 * the registered feature subset can reach an HTML-mode sink, (b) our own
 * templates always emit richText — is no longer load-bearing: any stored
 * pref or future re-vendor that reintroduces a nested HTML tooltip is
 * hardened here anyway. Tooltips render as richText (canvas), never HTML,
 * and are confined to the chart box (embed iframes are small).
 *
 * Returns a rebuilt tree (input is not mutated); JSON-safe trees only —
 * sanitizeOption's walk guarantees that for stored prefs.
 */
export function hardenTooltip(option: Record<string, unknown>): Record<string, unknown> {
  // SAFETY: hardenAll round-trips the tree shape it is given — a JSON
  // object in yields a JSON object out, so the double assertion only
  // re-frames the same value between the public API and JsonSafe types.
  const out = hardenAll(option as unknown as JsonSafe) as unknown as Record<string, unknown>
  if (!out.tooltip) out.tooltip = { renderMode: 'richText', confine: true }
  return out
}

/** every object under a `tooltip` key — at ANY depth — comes back with
 *  renderMode/confine forced; non-object tooltip values are replaced. */
function hardenAll(node: JsonSafe): JsonSafe {
  if (Array.isArray(node)) return node.map(hardenAll)
  if (typeof node !== 'object' || node === null) return node
  const out: Record<string, JsonSafe> = {}
  for (const [k, v] of Object.entries(node)) {
    out[k] = k === 'tooltip' ? hardenedTooltip(v) : hardenAll(v)
  }
  return out
}

function hardenedTooltip(v: JsonSafe): Record<string, JsonSafe> {
  const t: Record<string, JsonSafe> =
    typeof v === 'object' && v !== null && !Array.isArray(v) ? { ...v } : {}
  t.renderMode = 'richText'
  t.confine = true
  return t
}

/** strips HTML-significant chars from strings injected from API data */
export function dataText(s: string): string {
  return s.replace(/[<>]/g, '')
}

/** Group normalization at the API boundary: Go marshals an empty points
 *  slice as null — every consumer downstream iterates points, so null
 *  becomes [] exactly once, here. */
export function normalizeGroups(groups: SeriesGroup[] | null | undefined): SeriesGroup[] {
  return (groups ?? []).map((g) => ({ group: g.group ?? '', points: g.points ?? [] }))
}
