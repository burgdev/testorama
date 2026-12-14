/**
 * The styleguide's fixture card registry (§4.1): `ENTITY_CARDS` whose
 * binder renders the REAL cards (components/entity/cards/*) fed by
 * the wire-shaped fixtures (fixtures.ts's FIXTURE_CARD_ENTITIES — the
 * card contract's `data` short-circuit: no fetch, no store), with
 * LATENCY and FAILURE toggles driving the REAL frame's owned states
 * (EntityCard with loading/error — the skeleton and the §3.5 failed
 * line, state included for defects). The opus-review fix round
 * replaced S2's stub FixtureCard here (§4.1 drift: the stub was a
 * second copy of the frame's markup, so the real cards had no visual
 * baseline and the two frames could drift); the stub still serves the
 * Motion and TorPopover section demos. The app's registry (main.ts)
 * is this same real registry minus the toggles.
 */
import { defineComponent, h, onBeforeUnmount, onMounted, reactive, ref, type Component } from 'vue'
import { ENTITY_CARDS, type EntityCardRegistry } from '@/components/ui/entityCards'
import { entityCardRegistry } from '@/components/entity/registry'
import EntityCard from '@/components/entity/EntityCard.vue'
import type { EntityCardKind } from '@/components/entity/useEntityFetch'
import type { EntityKind } from '@/lib/entityId'
import { FIXTURE_CARD_ENTITIES, FIXTURE_IDS } from './fixtures'

/** the shared toggles (the TorEntityIdCard section writes) */
export const fixtureCardCfg = reactive({ latencyMs: 0, fail: false })

/** the REAL lazy registry (module state: defineAsyncComponent loaders
 *  memoize — one chunk per kind however many binders mount) */
const REAL = entityCardRegistry()

/** the §4.1 binder: the real card with fixture data once the latency
 *  passes, and the real frame for the two toggled states */
function binder(kind: EntityCardKind, real: Component) {
  return defineComponent({
    name: 'FixtureCardBinder',
    setup() {
      const loaded = ref(fixtureCardCfg.latencyMs === 0)
      let timer: ReturnType<typeof setTimeout> | undefined
      onMounted(() => {
        if (!loaded.value) timer = setTimeout(() => (loaded.value = true), fixtureCardCfg.latencyMs)
      })
      onBeforeUnmount(() => clearTimeout(timer))
      return () => {
        const id = FIXTURE_IDS[kind]
        // the FAILURE toggle: the real frame's §3.5 failed state, the
        // defect's wire state riding the failed line (the pairing the
        // fix round restored)
        if (fixtureCardCfg.fail) {
          return h(EntityCard, {
            kind,
            id,
            error: true,
            state: kind === 'defect' ? FIXTURE_CARD_ENTITIES.defect.state : undefined,
          })
        }
        // the LATENCY toggle: the real frame's loading skeleton
        if (!loaded.value) return h(EntityCard, { kind, id, loading: true })
        // the loaded card: fixture data through the contract's
        // provided path — the fetch never runs in the styleguide
        return h(real, { id, project: 'demo', data: FIXTURE_CARD_ENTITIES[kind] })
      }
    },
  })
}

/** the fixture registry StyleguideView provides as ENTITY_CARDS */
export function fixtureCardRegistry(): EntityCardRegistry {
  return {
    component: (kind: EntityKind) => {
      const real = REAL.component(kind)
      return real ? binder(kind as EntityCardKind, real) : null
    },
  }
}

export { ENTITY_CARDS }
