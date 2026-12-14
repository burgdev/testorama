<script setup lang="ts">
/**
 * The styleguide's stub entity card (§4.1's fixture registry): the
 * EntityCard FRAME anatomy (header glyph + two-tone id + copy, body
 * facts, "Open in <place>" footer) over frozen fixtures, with the
 * LATENCY and FAILURE toggles the registry drives — the loading
 * skeleton (§3.5) and the failed state's exact §3.5 copy ("<Noun>
 * unavailable (pruned or hidden)" + the short id + Copy id; no Open
 * link, the target would 404). S3's real cards replace it in the app;
 * this file never leaves views/styleguide/.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ENTITY, type EntityKind } from '@/lib/entityId'
import { FIXTURE_CARDS, FIXTURE_IDS } from './fixtures'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'

const props = withDefaults(
  defineProps<{
    kind: EntityKind
    /** the loading-skeleton delay (ms; 0 = immediate) */
    latencyMs?: number
    /** render the §3.5 failed state */
    fail?: boolean
  }>(),
  { latencyMs: 0, fail: false },
)

const loaded = ref(props.latencyMs === 0)
let timer: ReturnType<typeof setTimeout> | undefined
onMounted(() => {
  if (!loaded.value) timer = setTimeout(() => (loaded.value = true), props.latencyMs)
})
onBeforeUnmount(() => clearTimeout(timer))

const data = computed(() => FIXTURE_CARDS[props.kind])
const spec = computed(() => ENTITY[props.kind])
const glyph = computed(
  (): string => ({ run: 'play', result: 'file', defect: 'bug', suggestion: 'suggestion', case: 'layers', caseRevision: 'refresh', link: 'link', detector: 'terminal' })[props.kind],
)
</script>

<template>
  <div
    class="fxc"
    data-testid="fixture-card"
    :data-kind="kind"
  >
    <!-- the loading skeleton: the frame's own state (§3.5) -->
    <div
      v-if="!loaded"
      class="fxc-load"
    >
      <span class="fxc-skel tor-shimmer" />
      <span class="fxc-skel tor-shimmer" />
      <span class="fxc-skel fxc-skel-w tor-shimmer" />
    </div>
    <!-- the failed state (§3.5): the noun + the reason + the short id +
         Copy id; NO Open link (the target would 404) -->
    <div
      v-else-if="fail"
      class="fxc-fail"
    >
      <TorIcon
        :name="glyph"
        :size="14"
        aria-hidden="true"
      />
      <span>{{ spec.noun }} unavailable (pruned or hidden)</span>
      <TorEntityId
        :id="FIXTURE_IDS[kind]"
        class="fxc-fail-id"
        :kind="kind"
        action="copy"
        variant="chip"
      />
    </div>
    <template v-else>
      <header class="fxc-head">
        <TorIcon
          :name="glyph"
          :size="14"
          aria-hidden="true"
        />
        <TorEntityId
          :id="FIXTURE_IDS[kind]"
          :kind="kind"
          variant="chip"
        />
        <TorCopyButton
          icon-only
          label="Copy id"
          :text="FIXTURE_IDS[kind]"
        />
      </header>
      <div class="fxc-title">
        {{ data.title }}
      </div>
      <TorMetaLine
        class="fxc-facts"
        :items="data.facts"
      />
      <footer class="fxc-foot">
        <span class="fxc-open">Open in {{ data.openIn }}</span>
        <TorIcon
          name="chevron-right"
          :size="12"
          aria-hidden="true"
        />
      </footer>
    </template>
  </div>
</template>

<style scoped>
.fxc {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.fxc-load {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.fxc-skel {
  height: 12px;
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-secondary);
}
.fxc-skel-w {
  width: 60%;
}
.fxc-fail {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.fxc-fail-id {
  margin-inline-start: auto;
}
.fxc-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  color: var(--color-text-muted);
}
.fxc-head > :last-child {
  margin-inline-start: auto;
}
.fxc-title {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.fxc-facts {
  font-size: var(--tor-text-min);
}
.fxc-foot {
  display: flex;
  align-items: center;
  gap: 4px;
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  color: var(--color-link-text);
  font-size: var(--tor-text-sm);
}
</style>
