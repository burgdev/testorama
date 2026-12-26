<script setup lang="ts">
/**
 * THE ONE VIEW OF A FILE (openspec fix-attachment-viewer-ux, R3): the row
 * and the dialog both draw an attachment through this, so they differ by the
 * room alone. Which view it is, the chip decides (`view`), once for both;
 * nothing here reads a file.
 *
 * In the row it is the preview strip under the row (`att-preview`, its testid
 * by the branch the kind takes); in the dialog it is the dialog's content.
 * Text, code, a table and Markdown start at the top; a picture, a video, a
 * comparison and a message are centred while they are smaller than the space
 * (`margin: auto`, never a centring that pushes a long file's first lines out
 * of reach).
 */
import { type Directive } from 'vue'
import { ImageDiff } from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import { MarkdownPreview } from '@allurereport/web-components'
import { PreactIsland } from '@/lib/preactIsland'
import { VChart, useChartTheme } from '@/lib/echartsCore'
import TorIcon from '@/components/ui/TorIcon.vue'
import type { AttachmentViewKind } from '@/lib/attachmentTypes'

/** the comparison's two pictures, and the difference where the file has it */
export interface ImageSides {
  name: string
  expected: string
  actual: string
  diff?: string
}

defineProps<{
  view: AttachmentViewKind
  room: 'row' | 'dialog'
  /** the branch the kind takes: the row's testid and its strip's class */
  branch: 'image' | 'video' | 'imagediff' | 'csv' | 'html' | 'echarts' | 'md' | 'text'
  name: string
  sizeText: string
  /** the failed read's message ('' none) */
  error: string
  retryable: boolean
  src: string
  srcdoc: string
  sandbox: string
  rows: string[][]
  cutAt: number
  chart: Record<string, unknown> | null
  chartError: string
  diff: ImageSides | null
  code: Record<string, unknown>
  codeKey: string
  markdown: string
}>()

const emit = defineEmits<{ (e: 'retry'): void; (e: 'chart-error'): void }>()

/** every VChart here reads the registered tor theme (§6.2): axis/legend
 *  text follows the scheme and re-pixels on flips */
const { chartTheme } = useChartTheme()

/** THE COMPARISON'S PICTURES ARE NAMED: the package draws them with no
 *  `alt` and takes none as a prop, so each takes the side its source
 *  shows, again whenever the reader changes the view */
const sideWatchers = new WeakMap<HTMLElement, MutationObserver>()
function nameSides(el: HTMLElement, sides: ImageSides) {
  for (const img of el.querySelectorAll('img')) {
    const src = img.getAttribute('src')
    const side = src === sides.actual ? 'actual' : src === sides.expected ? 'expected' : 'difference'
    img.alt = `${sides.name}: ${side}`
  }
}
const vNamedSides: Directive<HTMLElement, ImageSides> = {
  mounted(el, { value }) {
    nameSides(el, value)
    const watcher = new MutationObserver(() => nameSides(el, value))
    watcher.observe(el, { childList: true, subtree: true, attributes: true, attributeFilter: ['src'] })
    sideWatchers.set(el, watcher)
  },
  unmounted(el) {
    sideWatchers.get(el)?.disconnect()
  },
}

const STRIP: Record<string, string> = {
  csv: 'att-preview-table', html: 'att-preview-html', echarts: 'att-preview-echarts', md: 'att-preview-md',
}
</script>

<template>
  <div
    :class="room === 'row' ? ['att-preview', STRIP[branch]] : ['att-view', `att-view-${view}`]"
    :data-testid="room === 'row' ? `att-preview-${branch}` : undefined"
    :data-view="view"
  >
    <template v-if="view === 'failed'">
      <div :class="{ 'att-failed': room === 'dialog' }">
        <p
          class="att-text-err"
          role="alert"
        >
          Failed to load attachment: {{ error }}
        </p>
        <!-- the row's Retry stands under its strip; the dialog's here -->
        <button
          v-if="room === 'dialog' && retryable"
          type="button"
          class="att-retry-btn tor-ring-inset"
          @click="emit('retry')"
        >
          <TorIcon
            name="refresh"
            :size="14"
          />
          Retry
        </button>
      </div>
    </template>
    <p
      v-else-if="view === 'removed'"
      class="att-note"
    >
      This file was removed from storage.
    </p>
    <p
      v-else-if="view === 'empty'"
      class="att-note"
    >
      This file is empty.
    </p>
    <p
      v-else-if="view === 'none'"
      class="att-note"
    >
      No preview for this kind of file: use the download button.
    </p>
    <p
      v-else-if="view === 'too-big'"
      class="att-text-err"
      :data-testid="room === 'row' ? 'att-too-big' : undefined"
    >
      This file is too large to preview ({{ sizeText }}): use the download button.
    </p>
    <p
      v-else-if="view === 'unreadable'"
      class="att-text-err"
    >
      This image comparison cannot be shown: use the download button.
    </p>
    <p
      v-else-if="view === 'chart-refused'"
      class="att-text-err"
      role="alert"
      data-testid="echarts-error"
    >
      {{ chartError }}
    </p>
    <img
      v-else-if="view === 'image'"
      :src="src"
      :alt="name"
    >
    <video
      v-else-if="view === 'video'"
      :src="src"
      controls
      preload="metadata"
    />
    <PreactIsland
      v-else-if="view === 'imagediff' && diff"
      v-named-sides="diff"
      class="att-diff"
      :comp="ImageDiff"
      :island-props="{ diff }"
    />
    <template v-else-if="view === 'table'">
      <table
        class="att-table"
        :class="{ 'att-modal-table': room === 'dialog' }"
      >
        <tbody>
          <tr
            v-for="(r, ri) in rows"
            :key="ri"
            :class="{ head: ri === 0 }"
          >
            <td
              v-for="(cell, ci) in r"
              :key="ci"
            >
              {{ cell }}
            </td>
          </tr>
        </tbody>
      </table>
      <p
        v-if="rows.length >= cutAt"
        class="att-table-cap tor-nums"
      >
        showing the first {{ cutAt }} rows: download for the full file
      </p>
    </template>
    <!-- sandbox with NO allow-* flags: no scripts, no same-origin, no
         navigation: inert by construction while still rendering.
         OBJECT-URL src (not srcdoc): progressive paint on multi-MB
         documents; srcdoc re-serializes the entire HTML as a string
         attribute: slow and blocking. The object URL is RE-TYPED to
         text/html at creation: the serving mime is the inert text/plain
         downgrade, which an iframe renders as source (owner round
         2026-11-10) -->
    <iframe
      v-else-if="view === 'html'"
      :src="src || undefined"
      :srcdoc="src ? undefined : srcdoc"
      :sandbox="sandbox"
      :title="name"
      class="att-html-frame"
      :class="{ 'att-modal-html': room === 'dialog' }"
    />
    <div
      v-else-if="view === 'chart-empty'"
      class="att-echarts-empty"
      :data-testid="room === 'row' ? 'echarts-empty' : undefined"
    >
      <p>No chart data in this attachment</p>
    </div>
    <template v-else-if="view === 'chart' && chart">
      <VChart
        v-if="room === 'row'"
        :option="chart"
        :theme="chartTheme"
        autoresize
        class="att-echarts-frame"
        @error="emit('chart-error')"
      />
      <div
        v-else
        class="att-modal-echarts"
      >
        <div class="att-modal-echarts-frame">
          <VChart
            :option="chart"
            :theme="chartTheme"
            autoresize
            style="width: 100%; height: 100%"
            @error="emit('chart-error')"
          />
        </div>
      </div>
    </template>
    <!-- a block of its own: the package's preview is a flex child that
         would take a height of nothing in a column sized by its content -->
    <div
      v-else-if="view === 'markdown'"
      class="att-md"
    >
      <PreactIsland
        :comp="MarkdownPreview"
        :island-props="{ attachment: { text: markdown } }"
      />
    </div>
    <template v-else-if="view === 'code'">
      <PreactIsland
        v-if="room === 'row'"
        :key="codeKey"
        :comp="CodeViewer"
        :island-props="code"
      />
      <div
        v-else
        class="att-modal-code-wrap"
      >
        <PreactIsland
          :key="codeKey"
          class="att-modal-code"
          :comp="CodeViewer"
          :island-props="code"
        />
      </div>
    </template>
    <template v-else>
      <!-- PROPER STATES (work order): never a silent stuck loading -->
      <div
        v-if="branch === 'echarts' || branch === 'md'"
        class="att-echarts-loading"
        :data-testid="room === 'row' && branch === 'echarts' ? 'echarts-loading' : undefined"
      >
        <span
          class="tor-live-dot"
          aria-hidden="true"
        />
        <span>{{ branch === 'echarts' ? 'Rendering chart…' : 'Loading…' }}</span>
      </div>
      <span
        v-else
        class="att-loading"
      >Loading…</span>
    </template>
  </div>
</template>

<style scoped>
/* ── in the row: the preview strip, flush with the row's content edge, full
 * pane width (opus #3: the inset floating block read as disconnected) */
.att-preview {
  /* user round 12: content starts below the title (no indent), lighter
   * bg, tighter margin — Awesome's attachment content box */
  border-top: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  padding: 2px 4px;
  overflow-x: auto;
  max-width: 100%;
}
/* ONE background (user round 9: the raised slab read as a thick border):
 * the pre renders transparent ON the preview strip */
.att-preview :deep(pre[class*='language-']),
.att-preview :deep(pre[class*='language-'] code) {
  background: transparent;
  color: var(--color-text-primary);
}
.att-preview img,
.att-preview video {
  display: block;
  max-width: 100%;
  height: auto;
  border-radius: var(--tor-radius-control);
}
.att-preview :deep(pre) {
  margin: 0;
  max-height: 320px;
  overflow: auto;
}
.att-preview-table {
  padding: var(--tor-space-2);
}
.att-preview-html {
  padding: var(--tor-space-2);
}
.att-preview-md {
  max-height: 400px;
  overflow-y: auto;
  padding: var(--tor-space-2) var(--tor-space-3);
}

/* ── in the dialog: the content of its one scroller. `margin: auto` centres
 * what is smaller than the space and collapses to nothing for what is
 * larger, so a long file starts at its top */
.att-view {
  align-self: stretch;
  min-width: 0;
  margin-block: auto;
  display: flex;
  flex-direction: column;
  align-items: center;
}
/* a rendered document takes all the room there is */
.att-view-html {
  flex: 1 0 auto;
  margin-block: 0;
}
/* reading matter starts at the top, as Allure's does: the two sides of a
 * switch then start at one place */
.att-view-markdown,
.att-view-code,
.att-view-table {
  margin-block: 0;
}
.att-view img,
.att-view video {
  max-width: 100%;
  object-fit: contain;
  border-radius: var(--tor-radius-control);
}
.att-view .att-diff,
.att-view .att-md,
.att-view .att-modal-code-wrap {
  align-self: stretch;
  min-width: 0;
}
.att-modal-table {
  align-self: stretch;
}
.att-modal-code-wrap {
  display: flex;
  flex-direction: column;
}
.att-modal-code {
  align-self: stretch;
  min-width: 0;
}
.att-modal-code :deep(pre) {
  margin: 0;
  max-height: none;
}

.att-text-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.att-note {
  margin: 0;
  padding: var(--tor-space-2) 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.att-loading {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.att-failed {
  padding: var(--tor-space-1) var(--tor-space-2);
}
.att-retry-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 28px;
  padding: 0 var(--tor-space-3);
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.att-retry-btn:hover {
  background: var(--color-control-bg-hover);
}
@media (pointer: coarse) {
  .att-retry-btn {
    min-height: 44px;
  }
}
/* CSV table view (Awesome's AttachmentTable look): sticky head row,
 * zebra-free, hairline grid, mono cells */
.att-table {
  border-collapse: collapse;
  width: 100%;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
}
.att-table td {
  border: 1px solid var(--color-border-subtle);
  padding: 3px 8px;
  color: var(--color-text-primary);
  text-align: left;
  white-space: nowrap;
  max-width: 320px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.att-table tr.head td {
  background: var(--color-bg-raised);
  font-weight: 500;
  position: sticky;
  top: 0;
}
.att-table-cap {
  margin: 6px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* HTML preview: a fixed-height sandboxed frame */
.att-html-frame {
  width: 100%;
  min-height: 240px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  /* matches the srcdoc body paint per theme (bg-primary light / the
   * dark literal) — a raw #fff frame flashed white in dark mode
   * (ux-overhaul lane E, audit major #9) */
  background: var(--color-bg-primary);
  display: block;
}
.att-modal-html {
  flex: 1;
  min-height: 60vh;
}

/* echarts attachment frames — display:block is NOT optional:
 * vue-echarts v8 renders an <x-vue-echarts> custom element (inline by
 * default — height/width silently don't apply and every chart measures
 * 0×0; found by the journey suite's ECharts journey) */
.att-echarts-frame {
  display: block;
  width: 100%;
  min-height: 200px;
  height: 300px;
  border: 0;
}
.att-modal-echarts-frame {
  /* concrete viewport height: 100% chains through the Teleport'd modal
     measured 0 at init in real browsers (vue-echarts sized its canvas
     0×0 and autoresize never recovered) — found by the journey suite */
  height: 60vh;
  min-height: 400px;
}
.att-modal-echarts {
  width: 100%;
  height: auto;
  display: flex;
  flex-direction: column;
}

/* echarts + markdown loading/empty states */
.att-echarts-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 120px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.att-echarts-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 120px;
  color: var(--color-text-muted);
}
.att-echarts-empty p {
  margin: 0;
  font-size: var(--tor-text-sm);
}
</style>
