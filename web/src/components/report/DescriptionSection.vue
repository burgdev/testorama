<script setup lang="ts">
/**
 * DescriptionSection (report-UX slice 3): a test's description (free
 * markdown) on the Metadata tab — MarkdownPreview from the design-system
 * package (the same renderer attachment previews use — no new
 * dependency). The text stands whole (improve-test-view-results-first:
 * nothing stands below that a clamp would protect); a long one also
 * offers the fullscreen reading column.
 */
import { computed, inject, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { MarkdownPreview } from '@allurereport/web-components'
import TorIcon from '@/components/ui/TorIcon.vue'
import { useOverlayRoute } from '@/composables/useOverlayRoute'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import { FS_BENEATH } from '@/lib/attachmentTypes'

const props = defineProps<{
  description?: string
  /** where the text comes from, when it is not the result's own */
  source?: string
  /** the fullscreen rung's key (S6, §7.8): the result id —
   *  `?fs=desc:<key>`; without it there is no fullscreen affordance */
  fsKey?: string
}>()

/** the description rung: `?fs=desc:<key>` (Back closes it staying on
 *  the surface; the shared URL reopens the doc) */
const overlay = useOverlayRoute()
/** beneath the full-size view this mount reads no `fs`: the view's own
 *  description opens the dialog, once */
const beneath = inject(FS_BENEATH, ref(false))
const fullscreen = computed(
  () => !beneath.value && !!props.fsKey && overlay.overlay.value?.kind === 'desc' && overlay.overlay.value.key === props.fsKey,
)

/** cheap long-doc heuristic: ~5+ prose lines or explicit breaks. Read
 *  from the prop each time: the test case's text arrives after mount */
const isLong = computed(
  () => (props.description?.length ?? 0) > 600 || (props.description?.split('\n').length ?? 0) > 8,
)
</script>

<template>
  <section
    v-if="props.description"
    class="desc"
    aria-label="Description"
    data-testid="result-description"
  >
    <div class="desc-head">
      <span class="desc-title">Description</span>
      <span
        v-if="source"
        class="desc-source"
      >{{ source }}</span>
      <button
        v-if="fsKey && isLong"
        class="ghost tor-ring-inset"
        type="button"
        data-testid="description-fullscreen"
        @click="overlay.openOverlay('desc', fsKey, $event.currentTarget as Element | null)"
      >
        <TorIcon
          name="fullscreen"
          :size="14"
        />
        Fullscreen
      </button>
    </div>
    <div class="desc-body">
      <PreactIsland
        :comp="MarkdownPreview"
        :island-props="{ attachment: { text: props.description } }"
      />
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
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border-subtle);
}
.desc-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.desc-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.desc-source {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.desc-head .ghost {
  margin-left: auto;
}
.desc-body {
  min-width: 0;
  overflow-wrap: anywhere;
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
@media (pointer: coarse) {
  .ghost {
    height: 44px;
  }
}
/* the fullscreen's reading column (TorFullscreen owns the panel): the
 * prose caps at 75ch (§7.6's reading law) */
.desc-full-body {
  width: min(760px, 100%);
  margin: 0 auto;
}
</style>
