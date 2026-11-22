/**
 * The styleguide's fixture card registry (§4.1): `ENTITY_CARDS` over
 * stub FixtureCards, with LATENCY and FAILURE toggles shared reactive
 * state (the section flips them, the registry reads them — so the
 * loading skeleton and the §3.5 failed state show wherever a card can
 * open). S3's real registry replaces this in the app (main.ts).
 */
import { defineComponent, h, reactive } from 'vue'
import { ENTITY_CARDS, type EntityCardRegistry } from '@/components/ui/entityCards'
import type { EntityKind } from '@/lib/entityId'
import FixtureCard from './FixtureCard.vue'

/** the shared toggles (the TorPopover section's card demo writes) */
export const fixtureCardCfg = reactive({ latencyMs: 0, fail: false })

/** the fixture registry StyleguideView provides as ENTITY_CARDS */
export function fixtureCardRegistry(): EntityCardRegistry {
  return {
    component: (kind: EntityKind) =>
      defineComponent({
        name: 'FixtureCardBinder',
        render() {
          return h(FixtureCard, {
            kind,
            latencyMs: fixtureCardCfg.latencyMs,
            fail: fixtureCardCfg.fail,
          })
        },
      }),
  }
}

export { ENTITY_CARDS }
