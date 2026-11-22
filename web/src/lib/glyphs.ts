/**
 * The design system's glyph vocabulary (fix-defect-icon-system §2b):
 * domain concepts → TorIcon names. This file holds NO SVGs and imports
 * NO icon packages — it maps concepts to registry names, TorIcon.vue is
 * the only place a name maps to an SVG source (the icon-source
 * discipline, §2d.1). Every surface that draws an ENTITY or a DEFECT
 * STATE reads it here; the pins live in tests/glyphLaw.spec.ts.
 */

/** the entity glyphs: the main menu is canonical; every surface that
 *  draws an entity reads it here (fix-defect-icon-system) */
export const ENTITY_GLYPH = {
  dashboards: 'charts',
  testruns: 'play',
  testcases: 'layers',
  /** the OWNER'S RULING (2026-11-22, "Bug"): the Defects entity glyph
   *  is Allure's bug (TorIcon `bug` → lineDevBug2) — the shield with a
   *  check read "verified"; the bug says "defect" and matches the
   *  report's own defect badge family */
  defects: 'bug',
  milestones: 'milestone',
  storage: 'database',
  settings: 'settings',
  projects: 'projects',
  spaces: 'boxes',
} as const

export type EntityConcept = keyof typeof ENTITY_GLYPH

/** the defect lifecycle glyphs + tones (DESIGN.md §2a): the circle
 *  grammar — ring = phase (dashed candidate / outline active / filled
 *  settled), inner mark = which state (plus / dot / check / minus),
 *  tone = the lane color. Triangles are alarms, non-circles are
 *  modifiers; no state may use a non-circle glyph. */
export const DEFECT_STATE_GLYPH = {
  queue: { icon: 'suggestion', tone: 'unknown' },
  dismissed: { icon: 'suggestion-dismissed', tone: 'muted' },
  new: { icon: 'defect-new', tone: 'failed' },
  known: { icon: 'defect-open', tone: 'failed' },
  fixed: { icon: 'defect-fixed', tone: 'unstable' },
  verified: { icon: 'defect-closed', tone: 'passed' },
  invalid: { icon: 'defect-invalid', tone: 'skipped' },
  muted: { icon: 'bell-off', tone: 'muted' },
} as const

export type DefectGlyphState = keyof typeof DEFECT_STATE_GLYPH

/** tone lookup for a wire state or row kind (null for unknown states) */
export function defectGlyph(
  state: string,
): { icon: string; tone: string } | null {
  const g = (DEFECT_STATE_GLYPH as Record<string, { icon: string; tone: string } | undefined>)[state]
  return g ?? null
}
