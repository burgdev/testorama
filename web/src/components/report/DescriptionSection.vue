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
import { ref } from 'vue'
import { NModal } from 'naive-ui'
import { PreactIsland } from '@/lib/preactIsland'
import { MarkdownPreview } from '@allurereport/web-components'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{ description?: string }>()

/** the clamp applies once the content overflows ~5 lines (CSS-driven;
 * the toggle only shows for genuinely long docs) */
const expanded = ref(false)
const fullscreen = ref(false)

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
        class="ghost"
        type="button"
        data-testid="description-fullscreen"
        @click="fullscreen = true"
      >
        <TorIcon
          name="fullscreen"
          :size="13"
        />
        Fullscreen
      </button>
    </div>

    <!-- fullscreen: the same renderer, a scrollable overlay pane -->
    <NModal
      :show="fullscreen"
      class="tor-desc-modal"
      @update:show="(v: boolean) => (fullscreen = v)"
    >
      <div
        class="dialog"
        role="dialog"
        aria-label="Description"
        data-testid="description-dialog"
      >
        <header class="dialog-head">
          <h3>Description</h3>
          <button
            class="iconbtn"
            type="button"
            aria-label="Close"
            @click="fullscreen = false"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </header>
        <div class="dialog-body">
          <PreactIsland
            :comp="MarkdownPreview"
            :island-props="{ attachment: { text: props.description } }"
          />
        </div>
      </div>
    </NModal>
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
.dialog {
  width: min(760px, calc(100vw - 32px));
  height: min(85vh, 900px);
  display: flex;
  flex-direction: column;
  border-radius: var(--tor-radius-popover, 8px);
  border: 1px solid var(--color-border-default);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.dialog-head {
  display: flex;
  align-items: center;
  padding: var(--tor-space-4) var(--tor-space-5);
  border-bottom: 1px solid var(--color-border-subtle);
}
.dialog-head h3 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  flex: 1;
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.dialog-body {
  padding: var(--tor-space-4) var(--tor-space-5);
  overflow-y: auto; /* the dialog scrolls its body, never the page */
  min-height: 0;
}
</style>
