/**
 * The entity-card injection contract (add-design-system S2, DESIGN.md
 * §3.5): cards are T3 (they call the API), TorEntityId is T2 — so the
 * card arrives through an INJECTED registry, never an import. The real
 * registry (`components/entity/registry.ts`) is provided at app root
 * in `main.ts` (S3 — never App.vue); the styleguide provides a FIXTURE
 * registry with latency/failure toggles (views/styleguide/fixtures.ts);
 * without any provider the card action falls back to COPY — exactly
 * what a unit-test mount or an unprovided app sees.
 */
import type { Component, InjectionKey } from 'vue'
import type { EntityKind } from '@/lib/entityId'

export interface EntityCardRegistry {
  /** the lazy card component for a kind, or null when the kind has no
   *  card yet (`result`, `caseRevision` reject card at the type level
   *  in S3; this is the runtime mirror) */
  component: (kind: EntityKind) => Component | null
}

/** the provide/inject key (main.ts provides; ui/ + styleguide inject) */
export const ENTITY_CARDS: InjectionKey<EntityCardRegistry> = Symbol('tor-entity-cards')
