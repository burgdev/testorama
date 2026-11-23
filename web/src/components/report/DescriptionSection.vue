<script setup lang="ts">
/**
 * DescriptionSection (report-UX slice 3): the test's `description` field
 * (allure: free markdown) rendered under the title — MarkdownPreview from
 * the design-system package (the same renderer attachment previews use —
 * no new dependency). Long descriptions CLAMP with a fade + Show more;
 * the fullscreen dialog (the established dialog pattern) keeps long docs
 * readable.
 *
 * DARK UNTIL SERVER PICKUP: the synthesized per-result doc does not carry
 * `description` yet (reports lane, convStepList-adjacent work) — the
 * section renders nothing until the field flows, like stage durations.
 */
import { computed, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { MarkdownPreview } from '@allurereport/web-components'
import TorIcon from '@/components/ui/TorIcon.vue'
import { useOverlayRoute } from '@/composables/useOverlayRoute'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'

const props = defineProps<{
  description?: string
  /** the fullscreen rung's key (S6, §7.8): the result id —
   *  `?fs=desc:<key>`; without it there is no fullscreen affordance */
  fsKey?: string
}>()

/** the clamp applies once the content overflows ~5 lines (CSS-driven;
 * the toggle only shows for genuinely long docs) */
const expanded = ref(false)
/** the description rung: `?fs=desc:<key>` (Back closes it staying on
 *  the surface; the shared URL reopens the doc) */
const overlay = useOverlayRoute()
const fullscreen = computed(
  () => !!props.fsKey && overlay.overlay.value?.kind === 'desc' && overlay.overlay.value.key === props.fsKey,
)

/** cheap long-doc heuristic: ~5+ prose lines or explicit breaks */
const isLong = (props.description?.length ?? 0) > 600 || (props.description?.split('\n').length ?? 0) > 8
</script>

<template>
  <section
    v-if="props.description"
    class="desc"
    aria-label="Description"
    data-testid="result-description"
  >
    <div
      class="desc-body"
      :class="{ clamped: isLong && !expanded }"
    >
      <PreactIsland
        :comp="MarkdownPreview"
        :island-props="{ attachment: { text: props.description } }"
      />
    </div>
    <div
      v-if="isLong"
      class="desc-actions"
    >
      <button
        class="ghost"
        type="button"
        data-testid="description-show-more"
        @click="expanded = !expanded"
      >
        {{ expanded ? 'Show less' : 'Show more' }}
      </button>
      <button
        v-if="fsKey"
        class="ghost"
        type="button"
        data-testid="description-fullscreen"
        @click="overlay.openOverlay('desc', fsKey, $event.currentTarget as Element | null)"
      >
        <TorIcon
          name="fullscreen"
          :size="13"
        />
        Fullscreen
      </button>
    </div>

    <!-- fullscreen (S6, §7.8 rung 5): a TorFullscreen artifact over the
         `?fs=desc:<key>` rung — the reading column caps at 75ch (§7.6) -->
    <TorFullscreen url-key="fs"
      :open="fullscreen"
      title="Description"
      data-testid="description-dialog"
      @close="overlay.closeOverlay()"
    >
      <div class="desc-full-body">
        <PreactIsland
          :comp="MarkdownPreview"
          :island-props="{ attachment: { text: props.description } }"
        />
      </div>
    </TorFullscreen>
  </section>
</template>

<style scoped>
.desc {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.desc-body {
  min-width: 0;
  max-height: none;
}
.desc-body.clamped {
  /* ~5 prose lines; the fade marks the cut */
  max-height: 120px;
  overflow: hidden;
  position: relative;
  -webkit-mask-image: linear-gradient(to bottom, black 70%, transparent 100%);
  mask-image: linear-gradient(to bottom, black 70%, transparent 100%);
}
.desc-actions {
  display: flex;
  gap: var(--tor-space-2);
}
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 11px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the fullscreen's reading column (TorFullscreen owns the panel): the
 * prose caps at 75ch (§7.6's reading law) */
.desc-full-body {
  width: min(760px, 100%);
  margin: 0 auto;
}
</style>
