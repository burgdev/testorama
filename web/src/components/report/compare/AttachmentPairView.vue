<script setup lang="ts">
/**
 * AttachmentPairView (openspec add-report-v3, C1): ONE paired row of
 * the attachment compare — the header (kind icon, name, side flags)
 * plus the family view:
 *
 *   image  ImageCompare (Allure's ImageDiff reused; upstream's own tab
 *          row is the mode selector) + the OnionSkin toggle — the one
 *          custom mode. Tab clicks inside the island are observed by
 *          delegation so the chosen mode persists per kind.
 *   text   the synced CodeViewer pair by default (Allure's CodeViewer
 *          x2, scroll-synced) or the TextCompare diff view, chosen by
 *          OUR segmented control (there is no upstream toolbar for a
 *          text pair to reuse) — persisted per kind.
 *   other  honest side-by-side through the natural per-kind element:
 *          video players, sandboxed html frames, download rows.
 *          (The attachment chip stays the rich per-kind renderer for
 *          single attachments; C2's restyle may lift its previews into
 *          this slot once the compare section re-composes.)
 *
 * One-sided pairs (base only / current only) render the single side
 * with its side label — no compare chrome.
 */
import { computed, onMounted, reactive, ref } from 'vue'
import { h as ph } from 'preact'
import {
  allureIcons,
  SvgIcon,
} from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import type { AttachmentPair } from './attachmentPairing'
import { attachmentChipKind } from './attachmentPairing'
import {
  loadImageMode,
  loadTextMode,
  saveImageMode,
  saveTextMode,
  type ImageCompareMode,
  type TextCompareMode,
} from './compareModePrefs'
import { useSideObjectUrl, useSideText } from './attachmentLoaders'
import { attachmentUrl } from '../resultDoc'
import { downloadUrl } from '@/api/client'
import { humanBytes } from '@/lib/format'
import { PreactIsland } from '@/lib/preactIsland'
import ImageCompare from './ImageCompare.vue'
import OnionSkin from './OnionSkin.vue'
import TextCompare from './TextCompare.vue'

const props = defineProps<{ pair: AttachmentPair }>()

// --- header ------------------------------------------------------------

const KIND_ICON: Record<string, string> = {
  image: allureIcons.lineImagesImage,
  video: allureIcons.lineHelpersPlayCircle,
  csv: allureIcons.lineFilesFile2,
  html: allureIcons.lineFilesFile2,
  markdown: allureIcons.lineFilesFile2,
  echarts: allureIcons.lineFilesFile2,
  text: allureIcons.lineFilesFile2,
  download: allureIcons.lineGeneralDownloadCloud,
  missed: allureIcons.lineGeneralXCircle,
}

const iconIslandProps = computed(() => ({
  id: KIND_ICON[attachmentChipKind((props.pair.base ?? props.pair.current)!.link)] ?? allureIcons.lineGeneralDownloadCloud,
  size: 'xs',
}))

const flag = computed(() => {
  const p = props.pair
  if (p.identical) return 'identical'
  if (p.onlyBase) return 'base only'
  if (p.onlyCurrent) return 'current only'
  if (p.contentChanged) return 'content differs'
  return ''
})

// --- mode state (persisted per kind) ----------------------------------

const imageMode = ref<ImageCompareMode>(loadImageMode())
const textMode = ref<TextCompareMode>(loadTextMode())

/** upstream tab testid → our mode (the delegation map) */
const MODE_BY_TAB: Record<string, ImageCompareMode> = {
  'tab-side-by-side': 'side-by-side',
  'tab-overlay': 'overlay',
  'tab-diff': 'diff',
  'tab-expected': 'base',
  'tab-actual': 'current',
}

/** clicks on ImageDiff's own tabs bubble here — the chosen mode
 *  persists (the spec's "the mode persists per kind") */
function onIslandClick(ev: Event) {
  const tab = (ev.target as HTMLElement).closest?.('[data-testid^="tab-"]') as HTMLElement | null
  if (!tab) return
  const mode = MODE_BY_TAB[tab.dataset.testid ?? '']
  if (mode) {
    imageMode.value = mode
    saveImageMode(mode)
  }
}

function toggleOnion() {
  imageMode.value = imageMode.value === 'onion' ? 'side-by-side' : 'onion'
  saveImageMode(imageMode.value)
}

/** the island only ever sees its own five modes — the template guards
 *  onion away, this keeps the prop type honest for vue-tsc */
const islandMode = computed<Exclude<ImageCompareMode, 'onion'>>(() =>
  imageMode.value === 'onion' ? 'side-by-side' : imageMode.value,
)

function setTextMode(m: TextCompareMode) {
  textMode.value = m
  saveTextMode(m)
}

// --- text pair: both sides' text + the synced CodeViewer columns ------

const baseText = useSideText(() => props.pair.base)
const currentText = useSideText(() => props.pair.current)
const textReady = computed(() => !!baseText.text.value && !!currentText.text.value)
const textBlocked = computed(
  () => baseText.capped.value || currentText.capped.value || !!baseText.error.value || !!currentText.error.value,
)

/** two panes, one vertical scrollbar position — the default text mode */
const paneEls = reactive<{ base: HTMLElement | null; current: HTMLElement | null }>({ base: null, current: null })
let syncing = false
function syncScroll(from: 'base' | 'current') {
  if (syncing) return
  const src = paneEls[from]
  const dst = paneEls[from === 'base' ? 'current' : 'base']
  if (!src || !dst) return
  syncing = true
  dst.scrollTop = src.scrollTop
  syncing = false
}

const baseCodeProps = computed(() => ({ children: ph('code', { class: 'language-text' }, baseText.text.value) }))
const currentCodeProps = computed(() => ({ children: ph('code', { class: 'language-text' }, currentText.text.value) }))

// --- other family / one-sided: object URLs + natural elements ---------

const baseObj = useSideObjectUrl(() => props.pair.base)
const currentObj = useSideObjectUrl(() => props.pair.current)

const sideKind = computed< 'image' | 'video' | 'html' | 'missed' | 'file' >(() => {
  // reachable for one-sided rows and the other family: a single-side
  // image pair previews as an image, not a download
  const chip = attachmentChipKind((props.pair.base ?? props.pair.current)!.link)
  if (chip === 'image') return 'image'
  if (chip === 'video') return 'video'
  if (chip === 'html') return 'html'
  if (chip === 'missed') return 'missed'
  return 'file'
})

onMounted(() => {
  if (props.pair.family === 'text') {
    void baseText.load()
    void currentText.load()
  } else {
    // image (incl. the onion mode), other families and one-sided
    // rows all ride the pair-level object URLs — one fetch per side
    void baseObj.load()
    void currentObj.load()
  }
})

function dl(side: 'base' | 'current') {
  const s = side === 'base' ? props.pair.base : props.pair.current
  if (!s) return
  void downloadUrl(attachmentUrl(s.testrunId, s.resultId, s.link.id), s.link.name || s.link.originalFileName || s.link.id)
}
</script>

<template>
  <section
    class="pair"
    :data-testid="`att-pair-${pair.key}`"
    :data-family="pair.family"
  >
    <header class="pair-head">
      <PreactIsland
        class="pair-icon"
        :comp="SvgIcon"
        :island-props="iconIslandProps"
      />
      <span class="pair-name tor-mono">{{ pair.name }}</span>
      <span
        v-if="flag"
        class="pair-flag"
        :class="{ same: flag === 'identical' }"
      >{{ flag }}</span>

      <!-- image: the ONE custom mode toggle (upstream tabs carry the rest) -->
      <button
        v-if="pair.family === 'image' && pair.base && pair.current"
        type="button"
        class="pair-toggle"
        :aria-pressed="imageMode === 'onion'"
        data-testid="pair-onion-toggle"
        @click="toggleOnion"
      >
        Onion skin
      </button>

      <!-- text: our segmented control (no upstream toolbar exists) -->
      <div
        v-else-if="pair.family === 'text' && pair.base && pair.current"
        class="pair-seg"
        role="group"
        aria-label="Text compare mode"
      >
        <button
          v-for="m in ['pair', 'diff'] as const"
          :key="m"
          type="button"
          class="pair-seg-btn"
          role="tab"
          :aria-selected="textMode === m"
          :data-testid="`pair-text-${m}`"
          @click="setTextMode(m)"
        >
          {{ m === 'pair' ? 'Side by side' : 'Diff' }}
        </button>
      </div>
    </header>

    <div class="pair-body">
      <!-- IMAGE pair -->
      <template v-if="pair.family === 'image' && pair.base && pair.current">
        <OnionSkin
          v-if="imageMode === 'onion'"
          :base-url="baseObj.url.value"
          :current-url="currentObj.url.value"
        />
        <p
          v-else-if="!baseObj.url.value || !currentObj.url.value"
          class="pair-note"
        >
          {{ baseObj.error.value || currentObj.error.value ? 'One screenshot failed to load.' : 'Loading screenshots…' }}
        </p>
        <div
          v-else
          @click.capture="onIslandClick"
        >
          <ImageCompare
            :key="pair.key + ':' + baseObj.url.value + ':' + currentObj.url.value"
            :base-url="baseObj.url.value"
            :current-url="currentObj.url.value"
            :name="pair.name"
            :mode="islandMode"
          />
        </div>
      </template>

      <!-- TEXT pair -->
      <template v-else-if="pair.family === 'text' && pair.base && pair.current">
        <p
          v-if="textBlocked"
          class="pair-note"
          role="note"
        >
          {{ baseText.capped.value || currentText.capped.value ? 'One side is too large for an inline compare (over 512 KB).' : 'One side failed to load.' }}
          <button
            type="button"
            class="pair-dl"
            @click="dl('base')"
          >
            Download base
          </button>
          <button
            type="button"
            class="pair-dl"
            @click="dl('current')"
          >
            Download current
          </button>
        </p>
        <TextCompare
          v-else-if="textMode === 'diff' && textReady"
          :base="baseText.text.value!"
          :current="currentText.text.value!"
        />
        <div
          v-else-if="textReady"
          class="pair-cols"
          data-testid="text-pair-synced"
        >
          <div
            class="pair-col"
            @scroll.passive="syncScroll('base')"
          >
            <p class="pair-col-label">
              Base
            </p>
            <div
              :ref="(el) => (paneEls.base = el as HTMLElement)"
              class="pair-scroll"
            >
              <PreactIsland
                :comp="CodeViewer"
                :island-props="baseCodeProps"
              />
            </div>
          </div>
          <div
            class="pair-col"
            @scroll.passive="syncScroll('current')"
          >
            <p class="pair-col-label">
              Current
            </p>
            <div
              :ref="(el) => (paneEls.current = el as HTMLElement)"
              class="pair-scroll"
            >
              <PreactIsland
                :comp="CodeViewer"
                :island-props="currentCodeProps"
              />
            </div>
          </div>
        </div>
        <p
          v-else
          class="pair-note"
        >
          Loading text…
        </p>
      </template>

      <!-- OTHER family / one-sided rows: the honest natural elements -->
      <template v-else>
        <div class="pair-cols other">
          <div
            v-for="side in ['base', 'current'] as const"
            :key="side"
            class="pair-col"
          >
            <p class="pair-col-label">
              {{ side === 'base' ? 'Base' : 'Current' }}
            </p>
            <template v-if="side === 'base' ? pair.base : pair.current">
              <p
                v-if="(side === 'base' ? baseObj.error.value : currentObj.error.value)"
                class="pair-note"
              >
                failed to load
              </p>
              <img
                v-else-if="sideKind === 'image' && (side === 'base' ? baseObj.url.value : currentObj.url.value)"
                class="pair-media"
                :src="side === 'base' ? baseObj.url.value : currentObj.url.value"
                :alt="`${side} attachment ${pair.name}`"
              >
              <video
                v-else-if="sideKind === 'video' && (side === 'base' ? baseObj.url.value : currentObj.url.value)"
                class="pair-media"
                :src="side === 'base' ? baseObj.url.value : currentObj.url.value"
                controls
              />
              <iframe
                v-else-if="sideKind === 'html' && (side === 'base' ? baseObj.url.value : currentObj.url.value)"
                class="pair-frame"
                :src="side === 'base' ? baseObj.url.value : currentObj.url.value"
                sandbox=""
                :title="`${side} html preview (${pair.name})`"
              />
              <p
                v-else-if="sideKind === 'missed'"
                class="pair-note"
              >
                Missed attachment: the bytes never arrived with the results.
              </p>
              <button
                v-else
                type="button"
                class="pair-dl"
                @click="dl(side)"
              >
                Download ({{ humanBytes((side === 'base' ? pair.base!.link.contentLength : pair.current!.link.contentLength) ?? 0) }})
              </button>
            </template>
            <p
              v-else
              class="pair-note"
            >
              Not on this side
            </p>
          </div>
        </div>
      </template>
    </div>
  </section>
</template>

<style scoped>
.pair {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-3);
}
.pair-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.pair-icon {
  flex: none;
  color: var(--color-text-muted);
}
.pair-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pair-flag {
  flex: none;
  display: inline-flex;
  align-items: center;
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-status-broken-text);
  background: var(--color-status-broken-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 1px 8px;
}
.pair-flag.same {
  color: var(--color-status-passed-text);
  background: transparent;
}
.pair-toggle {
  flex: none;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  padding: 2px 10px;
  min-height: 24px;
  font-family: inherit;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.pair-toggle:hover {
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
}
.pair-toggle[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 600;
}
.pair-toggle:focus-visible,
.pair-seg-btn:focus-visible,
.pair-dl:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.pair-seg {
  flex: none;
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.pair-seg-btn {
  border: 0;
  background: none;
  padding: 2px 10px;
  min-height: 24px;
  font-family: inherit;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.pair-seg-btn + .pair-seg-btn {
  border-left: 1px solid var(--color-border-default);
}
.pair-seg-btn:hover {
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
}
.pair-seg-btn[aria-selected='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 600;
}
.pair-body {
  min-width: 0;
}
.pair-cols {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--tor-space-2);
  min-width: 0;
}
.pair-cols.other {
  gap: var(--tor-space-3);
}
.pair-col {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.pair-cols:not(.other) .pair-col + .pair-col {
  padding-left: var(--tor-space-2);
  border-left: 1px solid var(--color-border-subtle);
}
.pair-col-label {
  margin: 0;
  font-size: 10px;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}
.pair-scroll {
  overflow: auto;
  max-height: 70vh;
  min-width: 0;
}
.pair-media {
  max-width: 100%;
  max-height: 60vh;
  object-fit: contain;
  border-radius: var(--tor-radius-control);
}
.pair-frame {
  width: 100%;
  height: 320px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
}
.pair-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-2);
}
.pair-dl {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  padding: 1px 8px;
  font-family: inherit;
  font-size: var(--tor-text-xs);
  color: var(--color-link-text);
  cursor: pointer;
}
.pair-dl:hover {
  color: var(--color-link-text-hover);
  background: var(--tor-chip-bg);
}
</style>
