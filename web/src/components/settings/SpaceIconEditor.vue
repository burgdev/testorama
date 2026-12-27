<script setup lang="ts">
/**
 * SpaceIconEditor (fix-nav-selectors, task 3): the operator's side of
 * the space icon pipeline. One inline row per space card — no modal —
 * carrying the current MARK (the uploaded icon or the letter
 * fallback), the picker, and the CROP STAGE for raster inputs.
 *
 * THE PIPELINE (the owner's ruling verbatim: "svg or png, with crop
 * option and reduce it before storing"): svg passes through as vector
 * bytes (the server sanitizes; rasterizing would discard why anyone
 * picks svg); every raster input (png/jpg/webp) opens the square crop
 * stage — pan by drag, zoom by wheel or the slider — and Apply crops
 * + downscales to a 128px png IN THE BROWSER (lib/spaceIcon) before
 * the upload. The server re-caps and re-sanitizes; this UI is the
 * craft, the server is the boundary.
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import SpaceGlyph from '@/components/nav/SpaceGlyph.vue'
import {
  acceptedSpaceIconKind,
  cropSpaceIconToPng,
  decodeSpaceIcon,
  SPACE_ICON_TARGET,
  type SpaceIconCrop,
} from '@/lib/spaceIcon'
import type { SpaceRecord } from '@/api/types'

const props = defineProps<{ space: SpaceRecord }>()
const emit = defineEmits<{ (e: 'changed'): void }>()

const toast = useToastStore()

const open = ref(false)
const busy = ref(false)
const error = ref('')

/** the decoded source + the committed crop model */
const kind = ref<'svg' | 'png' | null>(null)
const svgBlob = ref<Blob | null>(null)
const bitmap = ref<ImageBitmap | null>(null)
const zoom = ref(1)
const sx = ref(0)
const sy = ref(0)

/** the svg preview object URL (revoked on change/unmount) */
let svgPreviewURL = ''
function setSvgPreview(url: string) {
  if (svgPreviewURL) URL.revokeObjectURL(svgPreviewURL)
  svgPreviewURL = url
}
onBeforeUnmount(() => {
  if (svgPreviewURL) URL.revokeObjectURL(svgPreviewURL)
  bitmap.value?.close()
})

const sourceSide = computed(() => {
  const b = bitmap.value
  if (!b) return 0
  return Math.min(b.width, b.height)
})
/** the crop square's side in SOURCE pixels (zoom 1 = the largest
 *  inscribed square) */
const cropSide = computed(() => (sourceSide.value ? sourceSide.value / zoom.value : 0))
const crop = computed<SpaceIconCrop>(() => ({ sx: sx.value, sy: sy.value, side: cropSide.value }))
const minSide = 24
const maxZoom = computed(() => (sourceSide.value ? sourceSide.value / minSide : 1))

const PREVIEW = 168

function clampOffsets() {
  const b = bitmap.value
  if (!b) return
  const side = cropSide.value
  sx.value = Math.min(Math.max(0, sx.value), Math.max(0, b.width - side))
  sy.value = Math.min(Math.max(0, sy.value), Math.max(0, b.height - side))
}

function setZoom(z: number) {
  const b = bitmap.value
  if (!b) return
  const next = Math.min(Math.max(1, z), maxZoom.value)
  // zoom keeps the crop's CENTER fixed, then re-clamps
  const cx = sx.value + cropSide.value / 2
  const cy = sy.value + cropSide.value / 2
  zoom.value = next
  const side = sourceSide.value / next
  sx.value = cx - side / 2
  sy.value = cy - side / 2
  clampOffsets()
  drawPreview()
}

const canvas = ref<HTMLCanvasElement | null>(null)

function drawPreview() {
  const c = canvas.value
  const b = bitmap.value
  if (!c || !b || !cropSide.value) return
  c.width = PREVIEW
  c.height = PREVIEW
  const ctx = c.getContext('2d')
  if (!ctx) return
  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(b, sx.value, sy.value, cropSide.value, cropSide.value, 0, 0, PREVIEW, PREVIEW)
}

watch([sx, sy, zoom], drawPreview)

/** pan by pointer drag: canvas px → source px at the current scale */
let dragging = false
let lastX = 0
let lastY = 0
function onPointerDown(e: PointerEvent) {
  if (!bitmap.value) return
  dragging = true
  lastX = e.clientX
  lastY = e.clientY
  ;(e.target as HTMLElement).setPointerCapture?.(e.pointerId)
}
function onPointerMove(e: PointerEvent) {
  if (!dragging || !bitmap.value) return
  const scale = cropSide.value / PREVIEW
  sx.value -= (e.clientX - lastX) * scale
  sy.value -= (e.clientY - lastY) * scale
  lastX = e.clientX
  lastY = e.clientY
  clampOffsets()
}
function onPointerUp() {
  dragging = false
}
function onWheel(e: WheelEvent) {
  e.preventDefault()
  setZoom(zoom.value * (e.deltaY < 0 ? 1.12 : 1 / 1.12))
}

async function pick(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  error.value = ''
  if (!file) return
  const k = acceptedSpaceIconKind(file)
  if (!k) {
    error.value = 'Pick an svg, png, jpg or webp image (at most 8 MiB).'
    input.value = ''
    return
  }
  bitmap.value?.close()
  bitmap.value = null
  svgBlob.value = null
  kind.value = k
  if (k === 'svg') {
    svgBlob.value = file
    setSvgPreview(URL.createObjectURL(file))
    return
  }
  try {
    const b = await decodeSpaceIcon(file)
    bitmap.value = b
    zoom.value = 1
    // start at the image's visual center (portrait/landscape alike)
    sx.value = (b.width - sourceSide.value) / 2
    sy.value = (b.height - sourceSide.value) / 2
    clampOffsets()
    drawPreview()
  } catch {
    error.value = 'That image did not decode; try another file.'
    kind.value = null
  } finally {
    input.value = ''
  }
}

function reset() {
  kind.value = null
  svgBlob.value = null
  setSvgPreview('')
  bitmap.value?.close()
  bitmap.value = null
  zoom.value = 1
  sx.value = 0
  sy.value = 0
  error.value = ''
}

async function apply() {
  if (!kind.value) return
  busy.value = true
  error.value = ''
  try {
    let blob: Blob
    let mime: string
    if (kind.value === 'svg') {
      blob = svgBlob.value!
      mime = 'image/svg+xml'
    } else {
      blob = await cropSpaceIconToPng(bitmap.value!, crop.value)
      mime = 'image/png'
    }
    await api(`/api/v1/admin/spaces/${encodeURIComponent(props.space.id)}/icon`, {
      method: 'PUT',
      rawBody: blob,
      contentType: mime,
    })
    toast.success(`Space icon set for "${props.space.name}"`)
    reset()
    open.value = false
    emit('changed')
  } catch (err) {
    error.value = failText('Icon not saved', err)
  } finally {
    busy.value = false
  }
}

async function removeIcon() {
  busy.value = true
  error.value = ''
  try {
    await api(`/api/v1/admin/spaces/${encodeURIComponent(props.space.id)}/icon`, { method: 'DELETE' })
    toast.success(`Space icon removed: "${props.space.name}" shows its letter`)
    emit('changed')
  } catch (err) {
    error.value = failText('Icon not removed', err)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div
    class="icon-editor"
    :data-testid="`space-icon-editor-${space.id}`"
  >
    <div class="current">
      <span class="tor-sr">Current space mark</span>
      <SpaceGlyph
        :label="space.name"
        :icon-url="space.iconUrl ?? ''"
      />
      <button
        class="tor-btn ghost small"
        type="button"
        :data-testid="`space-icon-toggle-${space.id}`"
        :aria-expanded="open"
        @click="open = !open"
      >
        {{ open ? 'Close icon' : 'Set icon' }}
      </button>
      <button
        v-if="space.iconUrl"
        class="tor-btn ghost small danger"
        type="button"
        :data-testid="`space-icon-remove-${space.id}`"
        :disabled="busy"
        title="Remove the icon; the space shows its first letter"
        @click="removeIcon"
      >
        Remove
      </button>
    </div>

    <div
      v-if="open"
      class="stage"
    >
      <p class="stage-copy">
        A square mark, cropped here and reduced to {{ SPACE_ICON_TARGET }}px before storing. Svg
        keeps its vectors; png, jpg and webp become a cropped png.
      </p>
      <input
        class="file-input"
        type="file"
        accept=".svg,image/svg+xml,image/png,image/jpeg,image/webp"
        :aria-label="`Icon file for ${space.name}`"
        :data-testid="`space-icon-file-${space.id}`"
        @change="pick"
      >
      <!-- svg: the pass-through preview -->
      <img
        v-if="kind === 'svg' && svgPreviewURL"
        class="svg-preview"
        :src="svgPreviewURL"
        alt=""
        width="168"
        height="168"
      >
      <!-- raster: the crop stage (pan by drag, zoom by wheel or slider) -->
      <div
        v-else-if="kind === 'png'"
        class="crop-wrap"
      >
        <canvas
          ref="canvas"
          class="crop-canvas"
          width="168"
          height="168"
          aria-label="Crop preview: drag to reposition"
          role="img"
          data-testid="space-icon-crop"
          tabindex="0"
          @pointerdown="onPointerDown"
          @pointermove="onPointerMove"
          @pointerup="onPointerUp"
          @pointercancel="onPointerUp"
          @wheel="onWheel"
        />
        <label class="zoom-row">
          Zoom
          <input
            type="range"
            min="1"
            :max="maxZoom"
            step="0.01"
            :value="zoom"
            :data-testid="`space-icon-zoom-${space.id}`"
            @input="setZoom(Number(($event.target as HTMLInputElement).value))"
          >
        </label>
      </div>
      <p
        v-if="error"
        class="bad"
        role="alert"
      >
        {{ error }}
      </p>
      <div class="stage-actions">
        <button
          class="tor-btn primary small"
          type="button"
          :disabled="!kind || busy"
          data-testid="space-icon-apply"
          @click="apply"
        >
          {{ busy ? 'Saving…' : 'Save icon' }}
        </button>
        <button
          class="tor-btn ghost small"
          type="button"
          :disabled="busy"
          @click="reset"
        >
          Clear pick
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.icon-editor {
  margin-block: var(--tor-space-2) 0;
}
.current {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.stage {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  margin-top: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.stage-copy {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.file-input {
  font-size: var(--tor-text-sm);
}
/* the picker's own button is the house's small ghost: the browser draws it
 * in Arial with an outset border, and it inherits neither from the input */
.file-input::file-selector-button {
  height: 24px;
  margin-inline-end: var(--tor-space-2);
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.file-input::file-selector-button:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.crop-wrap {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.crop-canvas {
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  touch-action: none;
  cursor: grab;
}
.crop-canvas:active {
  cursor: grabbing;
}
.svg-preview {
  width: 168px;
  height: 168px;
  object-fit: contain;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
}
.zoom-row {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.stage-actions {
  display: flex;
  gap: var(--tor-space-2);
}
.bad {
  color: var(--color-intent-danger-text, var(--color-text-primary));
  font-size: var(--tor-text-sm);
  margin: 0;
}
</style>
