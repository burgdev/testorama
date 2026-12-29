<script setup lang="ts">
/**
 * AttachmentPairView (openspec add-report-v3, C1; add-compare-refinements
 * tasks 1+2 and the Opus review §3): ONE paired row of the attachment
 * compare — COLLAPSED by default to its row (icon, name, flag). The row
 * is a real disclosure in the house C2 grammar (chevron + fold:
 * visibility+inert law, the delayed flip), and what a collapsed row
 * still shows follows the same-vs-different rule (sameness quiet,
 * difference loud):
 *
 *   identical      muted "= identical", NO body and NO byte fetch —
 *                  equal blob hashes already prove the bytes; the
 *                  loads kick only if the user expands to inspect
 *   differs, text  the first diff hunk as an inline teaser (one context
 *                  line + a few changed lines, the textTeaser derivation)
 *                  with a quiet "Show the full diff"
 *   differs, image a small thumbnail pair + "Open compare"
 *   one-sided      its flag, collapsed; expand renders the natural
 *                  per-kind element
 *
 * The opened bodies (S5): image pairs keep ImageCompare (Allure's
 * ImageDiff reused) + the OnionSkin toggle; TEXT pairs render through
 * TextCompare alone — the old `pair | diff` segment and the synced
 * CodeViewer columns are gone (one control, one view; this also
 * retires the dead synced-scroll binding and its role=tab mismatch,
 * the reviewer's D7/S5).
 */
import { computed, onMounted, ref, useId, watch } from 'vue'

import type { AttachmentPair } from './attachmentPairing'
import { attachmentChipKind } from './attachmentPairing'
import { loadImageMode, saveImageMode, type ImageCompareMode } from './compareModePrefs'
import { useSideObjectUrl, useSideText } from './attachmentLoaders'
import { attachmentUrl } from '../resultDoc'
import { downloadUrl } from '@/api/client'
import { humanBytes } from '@/lib/format'
import { diffTeaser } from './textTeaser'
import ImageCompare from './ImageCompare.vue'
import OnionSkin from './OnionSkin.vue'
import TextCompare from './TextCompare.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = defineProps<{ pair: AttachmentPair }>()

// --- the disclosure: collapsed by default (the owner's ask) ----------------------

const open = ref(false)
// Vue 3.5's useId() returns a STRING (not a ref)
const bodyId = useId()
/** the fold is ALWAYS the aria-controls target (id + role + label never
 *  unbind); closed folds go INERT + visibility:hidden — out of the tab
 *  order AND the a11y tree while the geometry animates (the C2 law) */
const foldProps = computed(() => ({
  id: bodyId,
  role: 'region',
  'aria-label': `${props.pair.name} compare body`,
  inert: !open.value || undefined,
}))

// --- header ----------------------------------------------------------------

/** the pair's leading glyph: the attachment KIND as a TorIcon registry
 *  name (the chip's own vocabulary — one path, fix-icon-consistency
 *  2.5; these were raw icon ids on a SvgIcon island, three of them
 *  drawing cut off) */
const KIND_ICON: Record<string, string> = {
  image: 'image',
  video: 'play-circle',
  csv: 'file',
  html: 'file',
  markdown: 'file',
  echarts: 'file',
  text: 'file',
  download: 'download',
  missed: 'x-circle',
}

const iconName = computed(
  () => KIND_ICON[attachmentChipKind((props.pair.base ?? props.pair.current)!.link)] ?? 'download',
)

/** the row flag: a difference carries the hue; sameness is the muted
 *  "= identical" mark (never green — green reads as a passed status) */
const flag = computed(() => {
  const p = props.pair
  if (p.identical) return '= identical'
  if (p.onlyBase) return 'base only'
  if (p.onlyCurrent) return 'current only'
  if (p.contentChanged) return 'content differs'
  return ''
})

// --- mode state (image only; S5 retired the text pair's own mode) ---------------

const imageMode = ref<ImageCompareMode>(loadImageMode())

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

// --- loads: previews fetch, inspection fetches on demand -------------------------

const baseText = useSideText(() => props.pair.base)
const currentText = useSideText(() => props.pair.current)
const textReady = computed(() => !!baseText.text.value && !!currentText.text.value)
const textBlocked = computed(
  () => baseText.capped.value || currentText.capped.value || !!baseText.error.value || !!currentText.error.value,
)

const baseObj = useSideObjectUrl(() => props.pair.base)
const currentObj = useSideObjectUrl(() => props.pair.current)

/** a collapsed row previews its DIFFERENCE (the teaser needs both
 *  texts, the thumbnail pair needs both screenshots); identical and
 *  one-sided rows fetch NOTHING until expanded (the review's "no byte
 *  fetch for identical pairs") */
const previewsDifference = computed(
  () => props.pair.contentChanged && (props.pair.family === 'text' || props.pair.family === 'image'),
)

let kicked = false
function kickLoads() {
  if (props.pair.family === 'text') {
    void baseText.load()
    void currentText.load()
  } else {
    void baseObj.load()
    void currentObj.load()
  }
}

onMounted(() => {
  if (previewsDifference.value) {
    kicked = true
    kickLoads()
  }
})
// NOTE (the teaser-fetch-while-closed ruling, task 9): a differing
// text/image pair fetches its bytes while the row is COLLAPSED — and
// even while the whole attachments SECTION fold is still closed (the
// fold hides by visibility, it never unmounts rows). That is the
// design: the teaser/thumbnail pair IS the collapsed preview, so its
// bytes are the price of showing the difference up front; identical
// and one-sided rows fetch NOTHING until expanded. Gating the teaser
// fetch on section-open would need the section state threaded through
// AttachmentCompare into every row to save a bounded,
// differences-only cost — not worth the coupling.
watch(open, (o) => {
  if (o && !kicked) {
    kicked = true
    kickLoads()
  }
})

// --- the teaser (first diff hunk, while collapsed) -------------------------------

const teaser = computed(() => {
  if (open.value) return null
  if (!props.pair.contentChanged || props.pair.family !== 'text') return null
  if (textBlocked.value || !textReady.value) return null
  return diffTeaser(baseText.text.value, currentText.text.value)
})

const GLYPH: Record<'ctx' | 'add' | 'del', string> = { ctx: ' ', add: '+', del: '-' }

// --- other family / one-sided: object URLs + natural elements ---------------------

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

function dl(side: 'base' | 'current') {
  const s = side === 'base' ? props.pair.base : props.pair.current
  if (!s) return
  void downloadUrl(attachmentUrl(s.testrunId, s.resultId, s.link.id), s.link.name || s.link.originalFileName || s.link.id)
}
</script>

<template>
  <section
    class="pair"
    :class="{ open, same: pair.identical }"
    :data-testid="`att-pair-${pair.key}`"
    :data-family="pair.family"
  >
    <header class="pair-head">
      <button
        type="button"
        class="pair-toggle tor-ring-inset"
        :aria-expanded="open"
        :aria-controls="bodyId"
        :data-testid="`att-toggle-${pair.key}`"
        @click="open = !open"
      >
        <span
          class="pair-chev"
          aria-hidden="true"
        ><TorIcon
          name="chevron-down"
          :size="12"
        /></span>
        <TorIcon
          class="pair-icon"
          :name="iconName"
          :size="12"
        />
        <span class="pair-name tor-mono">{{ pair.name }}</span>
        <span
          v-if="flag"
          class="pair-flag"
          :class="{ same: pair.identical }"
        >{{ flag }}</span>
      </button>

      <!-- image: the ONE custom mode toggle (upstream tabs carry the
           rest) — a sibling action, never nested in the disclosure -->
      <button
        v-if="open && pair.family === 'image' && pair.base && pair.current"
        type="button"
        class="pair-togglebtn tor-hit"
        :aria-pressed="imageMode === 'onion'"
        data-testid="pair-onion-toggle"
        @click="toggleOnion"
      >
        Onion skin
      </button>
    </header>

    <!-- the collapsed DIFFERENCE previews (task 1): the text teaser /
         the image thumbnail pair — quiet chrome, the diff content up
         front -->
    <div
      v-if="teaser"
      class="pair-teaser"
      data-testid="att-teaser"
    >
      <p
        v-for="(l, i) in teaser.lines"
        :key="i"
        class="pair-teaser-line"
        :class="l.kind"
        data-testid="att-teaser-line"
      >
        <span
          class="pair-teaser-glyph tor-mono"
          aria-hidden="true"
        >{{ GLYPH[l.kind] }}</span><span class="pair-teaser-text tor-mono">{{ l.text }}</span>
      </p>
      <button
        type="button"
        class="pair-openhint"
        data-testid="att-teaser-open"
        @click="open = true"
      >
        {{ teaser.more > 0 ? `Show the full diff (${teaser.more} more changed lines)` : 'Show the full diff' }}
      </button>
    </div>
    <div
      v-else-if="!open && pair.family === 'image' && pair.contentChanged && pair.base && pair.current"
      class="pair-thumbs"
      data-testid="att-thumbs"
    >
      <template v-if="baseObj.url.value && currentObj.url.value">
        <figure class="pair-thumb">
          <img
            :src="baseObj.url.value"
            alt="Base screenshot"
          >
          <figcaption>Base</figcaption>
        </figure>
        <figure class="pair-thumb">
          <img
            :src="currentObj.url.value"
            alt="Current screenshot"
          >
          <figcaption>Current</figcaption>
        </figure>
        <button
          type="button"
          class="pair-openhint"
          data-testid="att-thumbs-open"
          @click="open = true"
        >
          Open compare
        </button>
      </template>
      <p
        v-else-if="baseObj.error.value || currentObj.error.value"
        class="pair-note"
      >
        One screenshot failed to load.
      </p>
      <p
        v-else
        class="pair-note"
        aria-busy="true"
      >
        Loading screenshots…
      </p>
    </div>

    <div
      class="pair-fold"
      :class="{ open }"
      v-bind="foldProps"
    >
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
            :aria-busy="!(baseObj.error.value || currentObj.error.value) || undefined"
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

        <!-- TEXT pair: TextCompare alone (S5) -->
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
            v-else-if="textReady"
            :base="baseText.text.value!"
            :current="currentText.text.value!"
          />
          <p
            v-else
            class="pair-note"
            aria-busy="true"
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
    </div>
  </section>
</template>

<style scoped>
.pair {
  display: flex;
  flex-direction: column;
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-1) var(--tor-space-3);
}
.pair-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.pair-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
  min-height: 30px;
  padding: 1px 2px;
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.pair-toggle:hover {
  background: var(--color-row-bg-hover);
  border-radius: var(--tor-radius-control);
}
.pair-toggle:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
.pair-chev {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  color: var(--color-text-muted);
}
.pair-chev :deep(.preact-island),
.pair-chev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.pair:not(.open) .pair-chev :deep(svg) {
  transform: rotate(-90deg);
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
/* the identical row reads QUIET (task 2): the difference rows carry
 * the hue and the space; sameness steps back */
.pair.same .pair-name {
  color: var(--color-text-secondary);
}
.pair.same .pair-icon {
  opacity: 0.6;
}
.pair-flag {
  flex: none;
  display: inline-flex;
  align-items: center;
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  /* the difference flags are DIFF marks, not statuses — the diff
   * amber, never the salmon broken hue ("content differs" beside real
   * broken tests must not read as broken) */
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 1px 8px;
}
/* sameness is a muted text mark, never a hue (green reads "passed") */
.pair-flag.same {
  color: var(--color-text-muted);
  background: none;
}
.pair-togglebtn {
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
.pair-togglebtn:hover {
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
}
.pair-togglebtn[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 500;
}

/* the collapsed previews */
.pair-teaser {
  display: flex;
  flex-direction: column;
  gap: 1px;
  margin: 2px 0 2px 22px;
  padding: var(--tor-space-1) var(--tor-space-2);
  border-left: 2px solid var(--color-border-subtle);
  max-width: 72ch;
}
.pair-teaser-line {
  margin: 0;
  display: flex;
  gap: 6px;
  font-size: var(--tor-text-min);
  line-height: 1.5;
}
.pair-teaser-glyph {
  flex: none;
  width: 10px;
  text-align: center;
  color: var(--color-text-muted);
}
.pair-teaser-line.add .pair-teaser-glyph {
  color: var(--color-status-passed-text);
}
.pair-teaser-line.del .pair-teaser-glyph {
  color: var(--color-status-failed-text);
}
.pair-teaser-text {
  min-width: 0;
  white-space: pre-wrap;
  word-break: break-word;
  color: var(--color-text-secondary);
}
.pair-teaser-line.add .pair-teaser-text {
  color: var(--color-text-primary);
}
.pair-teaser-line.del .pair-teaser-text {
  color: var(--color-text-secondary);
}
/* R0-b (audit cluster 2): the diff CONTEXT line was quieter-by-opacity
 * (0.75 on secondary text — a silently failing pair). Quieter text
 * picks a lower TOKEN: the context lines read muted, never alpha. */
.pair-teaser-line.ctx .pair-teaser-text {
  color: var(--color-text-muted);
}
.pair-teaser-line.ctx .pair-teaser-glyph {
  color: var(--color-text-muted);
}
.pair-openhint {
  align-self: flex-start;
  margin-top: 2px;
  border: 0;
  background: none;
  padding: 1px 2px;
  font-family: inherit;
  font-size: var(--tor-text-min);
  color: var(--color-link-text);
  cursor: pointer;
}
.pair-openhint:hover {
  color: var(--color-link-text-hover);
  text-decoration: underline;
}
.pair-thumbs {
  display: flex;
  align-items: flex-end;
  gap: var(--tor-space-3);
  margin: 2px 0 2px 22px;
}
.pair-thumb {
  margin: 0;
  min-width: 0;
}
.pair-thumb img {
  display: block;
  max-height: 72px;
  max-width: 100%;
  width: auto;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-subtle);
  object-fit: contain;
}
.pair-thumb figcaption {
  margin-top: 2px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}

/* the fold: the house C2 disclosure law (grid-rows 0fr→1fr + opacity,
 * visibility delayed until the close finishes, inert while closed,
 * instant under reduced motion) */
.pair-fold {
  visibility: hidden;
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s linear var(--tor-motion-base);
}
.pair-fold.open {
  visibility: visible;
  grid-template-rows: 1fr;
  opacity: 1;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s;
}
.pair-body {
  overflow: hidden;
  min-height: 0;
  min-width: 0;
  padding-top: 2px;
}

.pair-cols {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--tor-space-3);
  min-width: 0;
}
.pair-col {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.pair-col-label {
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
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
@media (prefers-reduced-motion: reduce) {
  .pair-fold,
  .pair-fold.open,
  .pair-chev :deep(svg) {
    transition: none;
  }
}
/* fix-touch-floors, lot 2 (R10, X): the pair's head row is a control */
@media (pointer: coarse) {
  .pair-toggle {
    min-height: 44px;
  }
}
</style>
