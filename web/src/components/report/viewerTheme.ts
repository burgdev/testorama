/**
 * Viewer theme + brand sync (add-ui-refactor task 5): the wrapped viewer
 * resolves its scheme from its OWN document's [data-theme] attribute
 * ("auto" falls back to prefers-color-scheme), so a viewer in an iframe
 * would follow the OS — not the app toggle. The wrapper (same-origin)
 * writes the app's resolved scheme straight into the viewer document
 * after load and on every app theme change; dark and light stay in
 * parity on both surfaces.
 *
 * BRAND: the accents (links, selection, focus, primary intent) are the
 * app's layer-2 semantic slots — the same names the viewer's own
 * stylesheet defines. The served shell's brand.css rebinds them with a
 * plain :root block, which LOSES to the viewer's own
 * `:root:not([data-theme=dark])` blocks (the specificity trap web-side
 * brand.css already documents) — so the wrapper carries the values
 * itself: the app's COMPUTED tokens are written as inline custom
 * properties on the viewer's <html> (inline beats every stylesheet
 * rule, both schemes, one source of truth — the app cascade). Status
 * colors are never touched: Allure-true stays 1:1.
 */

/** Write the scheme into a viewer document (same-origin). No-op when the
 *  document is unreachable (cross-origin/blank frame) — never throws. */
export function applyViewerTheme(
  doc: Document | null | undefined,
  theme: 'light' | 'dark',
): boolean {
  try {
    const el = doc?.documentElement
    if (!el) return false
    el.setAttribute('data-theme', theme)
    return true
  } catch {
    // cross-origin frame: contentDocument access throws — leave the
    // viewer to its own auto scheme
    return false
  }
}

/** the brand ramp (plain hexes — the semantic slots below reference
 *  these via var(); computed custom properties keep the raw token
 *  string, so the ramps must ride along for the references to resolve
 *  inside the viewer document) */
const RAMP_VARS = [
  '--tor-teal-500',
  '--tor-teal-600',
  '--tor-teal-700',
  '--tor-spring-400',
  '--tor-spring-500',
  '--tor-spring-600',
] as const

/** the accent family: brand slots the viewer rebinds (spec: teal accents
 *  replace Allure indigo; statuses stay Allure-true — never listed here).
 *  Values may carry var()/color-mix() tokens — carried verbatim, they
 *  resolve against the ramps above once both are inline on <html>. */
const BRAND_VARS = [
  '--color-intent-primary-bg',
  '--color-intent-primary-bg-hover',
  '--color-intent-primary-bg-active',
  '--color-intent-primary-on-bg',
  '--color-link-text',
  '--color-link-text-hover',
  '--color-link-text-active',
  '--color-focus-ring',
  '--color-nav-item-text-active',
  '--color-nav-item-bg-active',
] as const

const CARRY_VARS = [...RAMP_VARS, ...BRAND_VARS] as readonly string[]

/** Carry the app's resolved brand accents into a viewer document as
 *  inline custom properties. Same-origin; false when unreachable. */
export function applyViewerBrand(
  doc: Document | null | undefined,
  vars: Record<string, string> = readAppBrandVars(),
): boolean {
  try {
    const el = doc?.documentElement
    if (!el) return false
    for (const [k, v] of Object.entries(vars)) {
      if (v) el.style.setProperty(k, v)
    }
    return true
  } catch {
    return false
  }
}

/** the app's computed accent values (theme-resolved — resolved theme
 *  swaps recompute through the cascade). */
export function readAppBrandVars(): Record<string, string> {
  const cs = getComputedStyle(document.documentElement)
  const out: Record<string, string> = {}
  for (const v of CARRY_VARS) {
    const val = cs.getPropertyValue(v).trim()
    if (val) out[v] = val
  }
  return out
}
