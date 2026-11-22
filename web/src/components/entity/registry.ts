/**
 * THE entity-card registry (add-design-system S3, DESIGN.md §3.5):
 * kind → lazy card component. Provided ONCE at app root
 * (`app.provide(ENTITY_CARDS, entityCardRegistry())` in main.ts —
 * never App.vue, zones.md's phase-C note) so `ui/` never imports
 * `components/entity/` (the tier law): TorEntityId receives the card
 * through the injection.
 *
 * LAZY BY CONSTRUCTION: every card is a `defineAsyncComponent` — the
 * chunk loads on FIRST RENDER, never on import, so a page that never
 * opens a card never loads card code (§3.5).
 *
 * THE ALLOWED SET (§3.5): `EntityCardKind` — defect, run, case,
 * suggestion, link. `result` and `caseRevision` have no card (they
 * reject `action="card"` at the type level here and fall back to copy
 * at runtime: `component()` returns null).
 *
 * THE LINK RULING (see cards/LinkCard.vue): link IS registered (the
 * card exists), but its fetch has no single-entity endpoint — the
 * frame's failed state renders if a link card ever opens; no zone
 * opens one (§3.7 gives link ids `copy`).
 */
import { defineAsyncComponent, type Component } from 'vue'
import { ENTITY_CARDS, type EntityCardRegistry } from '@/components/ui/entityCards'
import type { EntityCardKind } from './useEntityFetch'

const CARDS: Record<EntityCardKind, Component> = {
  defect: defineAsyncComponent(() => import('./cards/DefectCard.vue')),
  run: defineAsyncComponent(() => import('./cards/RunCard.vue')),
  case: defineAsyncComponent(() => import('./cards/CaseCard.vue')),
  suggestion: defineAsyncComponent(() => import('./cards/SuggestionCard.vue')),
  link: defineAsyncComponent(() => import('./cards/LinkCard.vue')),
}

/** the app-root registry (main.ts provides this) */
export function entityCardRegistry(): EntityCardRegistry {
  return {
    // Object.hasOwn, never `in`: `kind in CARDS` also matches
    // prototype keys ('toString' in CARDS is true — the review's
    // should-fix 7)
    component: (kind) => (Object.hasOwn(CARDS, kind) ? CARDS[kind as EntityCardKind] : null),
  }
}

export { ENTITY_CARDS }
export type { EntityCardKind }
