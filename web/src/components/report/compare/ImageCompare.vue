<script setup lang="ts">
/**
 * ImageCompare (openspec add-report-v3, C1 — specs/compare "Images:
 * Allure's ImageDiff reused (side-by-side default via wrapper,
 * overlay=slider, canvas-diff util feeds the diff mode) + custom
 * OnionSkin").
 *
 * REUSE-FIRST (the parity law): the image views are 100% Allure's
 * ImageDiff from @allurereport/web-components — side-by-side, the
 * overlay slider curtain, the single-side views and the diff view are
 * their component, mounted through PreactIsland. What this wrapper
 * adds, each noted because upstream cannot express it:
 *
 *   1. Base/Current vocabulary: ImageDiff speaks expected/actual —
 *      relabeled through its i18n prop (the design's "relabel
 *      Base/Current via i18n").
 *   2. The initial mode: upstream has NO initialMode prop — its tabs
 *      default to the first available mode (actual). The wrapper PINS
 *      the chosen mode by clicking the corresponding tab the moment
 *      the tabs render (a MutationObserver; the tabs only exist after
 *      the images load). That click is the ONLY intervention — every
 *      later mode switch happens through upstream's own tabs, driven
 *      by the user.
 *   3. The diff image: upstream renders a diff view only when the
 *      report data carries one. Our imagePixelDiff canvas util
 *      synthesizes it for ANY two screenshots and feeds the diff prop
 *      ("canvas-diff util feeds the diff mode").
 *
 * Object URLs arrive as props — the pair view owns loading and
 * revocation (the review-F2 law: bytes flow through the API client,
 * element srcs ride object URLs), so the onion mode and this view
 * share one fetch per side.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ImageDiff } from '@allurereport/web-components/core'
import type { ImageCompareMode } from './compareModePrefs'
import { imagePixelDiffUrl } from './imagePixelDiff'
import { PreactIsland } from '@/lib/preactIsland'

const props = defineProps<{
  /** object URL of the base screenshot (caller-owned) */
  baseUrl: string
  /** object URL of the current screenshot (caller-owned) */
  currentUrl: string
  /** display name for the pair (rides ImageDiff's diff.name) */
  name?: string
  /** the mode to pin on mount (and re-pin on change): one of
   *  ImageDiff's five; 'onion' never reaches here */
  mode: Exclude<ImageCompareMode, 'onion'>
}>()

const root = ref<HTMLElement | null>(null)
const diffUrl = ref('')
const changedPixels = ref<number | null>(null)
const diffFailed = ref(false)

/** ImageDiff's own tab testids — the pin shim's only contract */
const TAB_BY_MODE = {
  'side-by-side': 'tab-side-by-side',
  overlay: 'tab-overlay',
  diff: 'tab-diff',
  base: 'tab-expected',
  current: 'tab-actual',
} as const

/** the relabel: expected→Base, actual→Current (everything else keeps
 *  upstream wording — undefined falls through to their defaults) */
const i18n = (key: string): string | undefined => {
  if (key === 'image.expected' || key === 'mode.expected') return 'Base'
  if (key === 'image.actual' || key === 'mode.actual') return 'Current'
  return undefined
}

const islandProps = computed(() => ({
  diff: {
    name: props.name,
    expected: props.baseUrl || undefined,
    actual: props.currentUrl || undefined,
    diff: diffUrl.value || undefined,
  },
  i18n,
}))

// --- synthesize the pixel diff once both urls are present -----------

let diffSeq = 0
async function computeDiff() {
  const my = ++diffSeq
  if (!props.baseUrl || !props.currentUrl) return
  const diff = await imagePixelDiffUrl(props.baseUrl, props.currentUrl)
  if (my !== diffSeq) return
  if (diff) {
    diffUrl.value = diff.url
    changedPixels.value = diff.changed
  } else {
    diffFailed.value = true
  }
}

onMounted(computeDiff)
watch(
  () => [props.baseUrl, props.currentUrl] as const,
  () => void computeDiff(),
)

// --- the mode pin (upstream lacks initialMode) ---------------------

let observer: MutationObserver | null = null

function stopObserver() {
  observer?.disconnect()
  observer = null
}

/** upstream defaults its tabs to the FIRST available mode and its own
 *  load effect RESETS to that default whenever an image (re)load
 *  settles — the island's mount double-paint and the late-arriving
 *  diff image both re-run it. A one-shot click gets clobbered, so the
 *  pin is a quiet heal: whenever the island's selected tab diverges
 *  from props.mode, click it back. It converges with the user too —
 *  PairView mirrors every real tab click into props.mode (its click
 *  delegation), so the heal target is always the LATEST intent. */
function pinMode() {
  const want = TAB_BY_MODE[props.mode]
  const rootEl = root.value
  if (!rootEl) return
  const heal = () => {
    const el = rootEl.querySelector(`[data-testid="${want}"]`)
    if (el && el.getAttribute('aria-current') !== 'true') (el as HTMLElement).click()
  }
  stopObserver()
  heal()
  observer = new MutationObserver(heal)
  observer.observe(rootEl, {
    childList: true,
    subtree: true,
    attributes: true,
    attributeFilter: ['aria-current'],
  })
}

onMounted(() => pinMode())
watch(
  () => props.mode,
  () => pinMode(),
)
onBeforeUnmount(stopObserver)
</script>

<template>
  <div
    ref="root"
    class="ic"
    data-testid="image-compare"
  >
    <!-- the upstream component, whole: its tabs, its views, its
         slider — only relabeled and pinned -->
    <PreactIsland
      :comp="ImageDiff"
      :island-props="islandProps"
    />
    <p
      v-if="changedPixels === 0"
      class="ic-clean"
    >
      Pixels identical under tolerance: the sides render the same.
    </p>
    <p
      v-else-if="diffFailed"
      class="ic-note"
    >
      Diff image unavailable in this browser; the side-by-side, overlay and onion modes still compare honestly.
    </p>
  </div>
</template>

<style scoped>
.ic {
  min-width: 0;
}
.ic-clean {
  margin: var(--tor-space-2) 0 0;
  font-size: var(--tor-text-xs);
  color: var(--color-status-passed-text);
}
.ic-note {
  margin: var(--tor-space-2) 0 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
