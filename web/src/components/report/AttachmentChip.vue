<script setup lang="ts">
/**
 * AttachmentChip (openspec add-ui-refactor, web slice 2): one attachment
 * of the composed detail pane — the name chip (a Tag island, the
 * design-system look) plus INLINE OPEN via the served attachment mount
 * (the original bug: the vendored viewer builds hash.ext?attachment URLs
 * the server 404s; OUR urls are the bare hash and always resolve).
 *
 * Preview kind mirrors the SERVER's serving classification
 * (internal/server/routes_reports.go attachmentServeType) so what we
 * attempt always matches what arrives: image/video mimes the server
 * allows render as elements, text-ish kinds fetch and render through
 * CodeViewer, everything else is a download link. User-declared mimes
 * are untrusted input — nothing here ever renders HTML/SVG as markup.
 *
 * REFINEMENT LEDGER: swapping this for the package's own Attachment
 * component needs AttachmentTestStepResult/AttachmentData shapes verified
 * against @allurereport/core-api + web-commons — first cut is the plain
 * typed preview (decision recorded in tasks.md).
 */
import { computed, onBeforeUnmount, onMounted, onUnmounted, ref, watch, type Directive } from 'vue'
import { h as ph } from 'preact'
import { api, apiBlob } from '@/api/client'
import type { ViewerAttachmentLink } from '@/api/types'
import { attachmentUrl } from './resultDoc'
import { ATTACHMENT_IMAGE_MIMES, ATTACHMENT_VIDEO_MIMES, ATTACHMENT_TEXT_EXACT, ATTACHMENT_TEXT_SUFFIXES, ATTACHMENT_ECHARTS_MIMES, looksLikeEchartsOption } from '@/lib/attachmentTypes'
import { PreactIsland } from '@/lib/preactIsland'
import { useTheme } from '@/composables/useTheme'
import { CATEGORICAL_PALETTE } from '@/styles/statusPalette'
import { VChart, useChartTheme } from '@/lib/echartsCore'
import { OptionUnsafeError, sanitizeOption } from '@/lib/metricCharts'
import { IconButton, ImageDiff } from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import { MarkdownPreview } from '@allurereport/web-components'
import { humanBytes } from '@/lib/format'
import { useOverlayRoute } from '@/composables/useOverlayRoute'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import TorIcon, { torAllureId } from '@/components/ui/TorIcon.vue'
const props = withDefaults(
  defineProps<{
    testrunId: string
    /** the result this attachment hangs on ('' with hrefOverride: the
     *  run-plane globals chips have no result context) */
    resultId?: string
    link: ViewerAttachmentLink
    /** 1-based row index (the vendored pane numbers every attachment) */
    index?: number
    /** byte-stream URL OVERRIDE (add-run-artifacts): run-level globals
     *  serve from the run's own /artifacts/{id} endpoint instead of the
     *  per-result attachment mount. Classification, previews, the modal
     *  and the download all stay identical: one plane, one chip. */
    hrefOverride?: string
    /** EXPANDED POSTURE (overhaul-test-detail, the Attachments tab's
     *  right plane): the chip mounts with its preview OPEN — the same
     *  preview implementation, no click needed; the host pane gives it
     *  the room (the host's CSS lifts the inline max-height cap). The
     *  row header stays: name/mime/size, the download and fullscreen
     *  actions are the pane's actions too. */
    expanded?: boolean
  }>(),
  { index: undefined, resultId: '', hrefOverride: undefined, expanded: false },
)

const href = computed(
  () => props.hrefOverride ?? attachmentUrl(props.testrunId, props.resultId, props.link.id),
)
const name = computed(() => props.link.name || props.link.originalFileName || 'attachment')
/** the bare page of a result's attachment (R11). A file of the test run
 *  itself has none: the page serves results alone */
const tabHref = computed(() =>
  props.hrefOverride
    ? ''
    : `/testruns/${encodeURIComponent(props.testrunId)}/attachments/${encodeURIComponent(props.link.id)}`,
)

/** every VChart here reads the registered tor theme (§6.2): axis/legend
 *  text follows the scheme and re-pixels on flips */
const { chartTheme } = useChartTheme()

/** the theme SIGNAL (reactive — unlike a one-shot data-theme DOM read)
 * and the chip's root element (srcdoc font sizes resolve from its
 * cascaded custom properties at build time) */
const { resolved: resolvedTheme } = useTheme()
const attEl = ref<HTMLElement | null>(null)

type Kind = 'image' | 'video' | 'imagediff' | 'csv' | 'html' | 'text' | 'markdown' | 'echarts' | 'download' | 'missed'
const MIME_RE = /^([a-z0-9.+-]+)\/([a-z0-9.+-]+)$/i

/**
 * The EFFECTIVE attachment classification — the vendored package's type
 * coverage (extracted from @allurereport/web-components dist) as the BASE,
 * with OUR security overrides merged on top (attachment parity work order):
 *
 * OVERRIDES (ours, never the package's):
 * - svg: classified as image via <img> (scripts inside SVG don't execute
 *   in the img context; the server's CSP adds defense in depth)
 * - html: sandboxed iframe with the object-URL pattern
 * - the 512KB inline cap (tooBigForInline)
 * - application/pdf: DOWNLOAD (the vendored package doesn't inline it;
 *   the browser's native PDF viewer adds surface — honest download)
 *
 * EXPORTED for the feature-parity test (tests read the vendored dist
 * source and assert our map covers it — a package update adding a type
 * fails the test loudly, the sync becomes a one-liner).
 */
// the MIME sets live in @/lib/attachmentTypes (shared with the parity test)

function classify(ct: string, fileName: string): Kind {
  const m = ct.trim().toLowerCase()
  if (ATTACHMENT_IMAGE_MIMES.has(m)) return 'image'
  if (ATTACHMENT_VIDEO_MIMES.has(m)) return 'video'
  // the screen-diff plugins' comparison (expected, actual, diff as JSON)
  if (m === 'application/vnd.allure.image.diff') return 'imagediff'
  // rendered-view kinds (user round 7): CSV gets a TABLE, HTML a sandboxed
  // preview — both with a source(code) switch; everything text-ish stays
  // code-only.
  if (m === 'text/csv' || m === 'text/tab-separated-values') return 'csv'
  if (m === 'text/html') return 'html'
  if (m === 'text/markdown') return 'markdown'
  // echarts: explicit content-type OR .echarts.json extension
  if (ATTACHMENT_ECHARTS_MIMES.has(m)) return 'echarts'
  if (/\.echarts\.json$/i.test(fileName)) return 'echarts'
  // the broad text family: every text/* and the structured formats the
  // vendored viewer renders as code
  if (m.startsWith('text/') || ATTACHMENT_TEXT_EXACT.has(m) ||
      ATTACHMENT_TEXT_SUFFIXES.some((suf) => m.endsWith(suf))) return 'text'
  // unknown declaration: fall back to the NAME like the server does, but
  // only into the text bucket (extensions the server itself would serve
  // as text); anything ambiguous downloads — inert beats clever.
  if (!m || !MIME_RE.test(m)) {
    if (/\.(csv|tsv)$/i.test(fileName)) return 'csv'
    if (/\.x?html?$/i.test(fileName)) return 'html'
    if (/\.ma?rkd?o?w?n$/i.test(fileName)) return 'markdown'
    if (/\.(txt|log|json|xml|yaml|yml|md|env|ini|cfg|conf)$/i.test(fileName)) return 'text'
    // image/video extensions without a declared MIME
    if (/\.(png|jpe?g|gif|webp|bmp|svg|tiff?)$/i.test(fileName)) return 'image'
    if (/\.(mp4|webm|ogv|ogg)$/i.test(fileName)) return 'video'
    return 'download'
  }
  return 'download'
}

const kind = computed<Kind>(() => (props.link.missed ? 'missed' : classify(props.link.contentType ?? '', props.link.ext || name.value)))

const open = ref(false)
const text = ref('')
const textError = ref('')
/** the failed read's HTTP status: bytes that are gone (the placeholder's
 *  404) are not asked for again */
const errorStatus = ref(0)
const retryable = computed(() => textError.value !== '' && errorStatus.value !== 404)
/** the failed read was a download's: Retry downloads, whatever else the row shows */
let failedDownload = false
function readFailed(err: unknown, ofDownload = false) {
  failedDownload = ofDownload
  textError.value = (err as Error).message
  errorStatus.value = (err as { status?: number }).status ?? 0
}
/** the text of the read that answered (an empty file is an answer too) */
const textRead = ref(false)
let seq = 0

/** rendered-view vs source for the kinds that HAVE a rendered view
 * (user round 7: the source button only exists when there's a source —
 * csv table / html preview / md render); default = the rendered view */
const RENDERED_KINDS = new Set(['csv', 'html', 'echarts', 'markdown'])
const sourceMode = ref(false)

/** CSV → rows for the table view (RFC-4180-ish: quotes, doubled quotes;
 * capped — a huge CSV stays download-only like text) */
const CSV_ROW_CAP = 500
const csvRows = computed<string[][]>(() => {
  if (kind.value !== 'csv' || !text.value) return []
  const rows: string[][] = []
  let row: string[] = []
  let field = ''
  let inQuotes = false
  const src = text.value
  for (let i = 0; i < src.length; i++) {
    const c = src[i]!
    if (inQuotes) {
      if (c === '"') {
        if (src[i + 1] === '"') {
          field += '"'
          i++
        } else inQuotes = false
      } else field += c
      continue
    }
    if (c === '"' && field === '') inQuotes = true
    else if (c === ',') {
      row.push(field)
      field = ''
    } else if (c === '\n' || (c === '\r' && src[i + 1] === '\n')) {
      if (c === '\r') i++
      row.push(field)
      rows.push(row)
      row = []
      field = ''
      if (rows.length > CSV_ROW_CAP) break
    } else field += c
  }
  if (field || row.length) {
    row.push(field)
    rows.push(row)
  }
  return rows.filter((r) => !(r.length === 1 && r[0] === ''))
})
const csvTruncated = computed(() => kind.value === 'csv' && csvRows.value.length >= CSV_ROW_CAP)

/** review F1: cap inline text previews — a huge log must not be fully
 *  downloaded into a CodeViewer; past the cap the chip is download-only. */
const TEXT_CAP_BYTES = 512 * 1024
const tooBigForInline = computed(
  () => (props.link.contentLength ?? 0) > TEXT_CAP_BYTES,
)

/** review F2: element srcs (img/video/anchor href) carry no Bearer and
 *  401 in keyed mode — fetch through the API client (which attaches it)
 *  and preview/download via object URLs, revoked on close/change. */
const objectUrl = ref('')
const loading = ref(false)
let urlSeq = 0

function revokeObjectUrl() {
  if (objectUrl.value) {
    URL.revokeObjectURL(objectUrl.value)
    objectUrl.value = ''
  }
}

async function loadObjectUrl(ofDownload = false) {
  const my = ++urlSeq
  loading.value = true
  textError.value = ''
  try {
    const blob = await apiBlob(href.value)
    if (my !== urlSeq) return
    revokeObjectUrl()
    /* HTML: the server's serving policy (attachmentServeType) serves
     * text/html attachments as inert text/plain — the right call for
     * direct navigations, but the object URL INHERITS that type and an
     * iframe over a text/plain blob renders the SOURCE as preformatted
     * text (owner round 2026-11-10: "HTML attachment preview does not
     * show the page, it shows the html code"). Re-typing the bytes to
     * text/html makes the SANDBOXED iframe render the page; the
     * sandbox (no allow-same-origin, no scripts unless the per-project
     * setting opts in) stays the execution boundary — the serving mime
     * never was. */
    const typed = kind.value === 'html' && blob.type !== 'text/html'
      ? new Blob([blob], { type: 'text/html' })
      : blob
    objectUrl.value = URL.createObjectURL(typed)
  } catch (err) {
    if (my !== urlSeq) return
    // a preview closed before its read failed leaves nothing: reopening asks again
    if (ofDownload || open.value || fullscreen.value) readFailed(err, ofDownload)
  } finally {
    if (my === urlSeq) loading.value = false
  }
}

async function download() {
  if (!objectUrl.value) await loadObjectUrl(true)
  if (!objectUrl.value) return
  const a = document.createElement('a')
  a.href = objectUrl.value
  a.download = name.value
  a.click()
  // the answer took a failed preview's message with it: the shown preview asks again
  if ((open.value || fullscreen.value) && !textRead.value) ensurePreviewLoaded()
}

/** Unanchored case-insensitive match for ECharts image:// symbol/icon URLs
 *  (closes image://, emptyimage://, emptyImage://, protocol-relative, and
 *  any future prefix-stripped ECharts symbol transform; path:// stays allowed). */
const IMAGE_URL_SCHEME = /image:\/\//i

/** Iterative O(N) guard rejecting the two sole ZRender loadImage entry points
 *  in CanvasRenderer: any string matching unanchored /image:\/\//i or any
 *  plain object carrying an own string `image` property at any depth. */
function assertNoImageUrls(root: unknown): void {
  const stack: unknown[] = [root]
  while (stack.length > 0) {
    const cur = stack.pop()
    if (typeof cur === 'string') {
      if (IMAGE_URL_SCHEME.test(cur)) {
        throw new OptionUnsafeError('image:// URLs are not allowed')
      }
      continue
    }
    if (Array.isArray(cur)) {
      for (let i = 0; i < cur.length; i++) stack.push(cur[i])
      continue
    }
    if (typeof cur === 'object' && cur !== null) {
      const obj = cur as Record<string, unknown>
      if (Object.prototype.hasOwnProperty.call(obj, 'image') && typeof obj.image === 'string') {
        throw new OptionUnsafeError('image object references are not allowed')
      }
      for (const val of Object.values(obj)) stack.push(val)
    }
  }
}

/** the parsed echarts option (set by the shape-probe OR by the explicit
 *  echarts kind after text loads and passes sanitizeOption + assertNoImageUrls);
 *  rendered by VChart */
const echartsOption = ref<Record<string, unknown> | null>(null)

/** echarts parse/sanitize/render refusal message (shown inline + fullscreen) */
const echartsError = ref('')

async function loadText() {
  const mySeq = ++seq
  textError.value = ''
  echartsOption.value = null
  echartsError.value = ''
  try {
    const blob = await apiBlob(href.value)
    if (mySeq !== seq) return
    const rawText = await blob.text()
    if (mySeq !== seq) return
    text.value = rawText
    textRead.value = true
    // echarts loading (two paths):
    // 1. kind='echarts': the MIME declared it (vnd.echarts+json) — parse,
    //    sanitize, and guard against canvas/richText image URLs once
    // 2. kind='text': the shape-probe (bare application/json with a series
    //    array + axis/legend/dataset marker) — the zero-ceremony upgrade,
    //    routed through the exact same sanitizeOption + assertNoImageUrls gate
    if (kind.value === 'echarts' || kind.value === 'text') {
      let parsed = false
      let json: unknown
      try {
        json = JSON.parse(rawText)
        parsed = true
      } catch (parseErr) {
        if (kind.value === 'echarts') {
          // declared echarts but malformed JSON: honest error, never silent hang
          echartsError.value = parseErr instanceof RangeError
            ? 'Chart attachment cannot be rendered: option nesting exceeds safe validation depth. Source code and download remain available.'
            : `Invalid JSON in echarts attachment: ${(parseErr as Error).message}. Source code and download remain available.`
        }
        // kind='text': malformed JSON stays text
      }
      if (parsed && (kind.value === 'echarts' || looksLikeEchartsOption(json))) {
        try {
          const safe = sanitizeOption(json)
          assertNoImageUrls(safe)
          echartsOption.value = safe
        } catch (err) {
          echartsOption.value = null
          if (err instanceof OptionUnsafeError) {
            echartsError.value = `Chart attachment cannot be rendered: unsafe option (${err.message}). Source code and download remain available.`
          } else if (err instanceof RangeError) {
            echartsError.value = 'Chart attachment cannot be rendered: option nesting exceeds safe validation depth. Source code and download remain available.'
          } else {
            throw err
          }
        }
      }
    }
  } catch (err) {
    if (mySeq !== seq) return
    if (open.value || fullscreen.value) readFailed(err)
  }
}

/** inject OUR design tokens where the option leaves them unset (the token
 *  bridge: textStyle/color defaults — user-specified values ALWAYS win).
 *  Runs strictly AFTER sanitizeOption + assertNoImageUrls so theme flips
 *  never re-run sanitization and never overwrite hardened tooltips.
 *  Theme source is the useTheme SIGNAL, not a one-shot DOM read — the old
 *  data-theme snapshot went stale the moment the user toggled the scheme
 *  with a chart open (ux-overhaul lane E, audit major #9). */
const themedEchartsOption = computed(() => {
  const opt = echartsOption.value
  if (!opt) return null
  const dark = resolvedTheme.value === 'dark'
  const tokens: Record<string, unknown> = {
    textStyle: { color: dark ? '#e8eeed' : '#15201f' },
    // the declared categorical ramp (fix-b2-tokens B2-05): this was a
    // third private 8-color list; attachment charts now paint from the
    // same feed as every other non-status series
    color: CATEGORICAL_PALETTE[dark ? 'dark' : 'light'],
  }
  // deep-merge: user wins for any explicitly-set value
  const merged: Record<string, unknown> = { ...tokens, ...opt }
  if (opt.textStyle && typeof opt.textStyle === 'object' && !Array.isArray(opt.textStyle)) {
    merged.textStyle = { ...(tokens.textStyle as object), ...(opt.textStyle as object) }
  }
  return merged
})

/** the EFFECTIVE kind: the MIME-based classify, upgraded to echarts when
 *  the shape-probe found a chart option (accepted or refused) in the loaded text */
const effectiveKind = computed<Kind>(() => {
  if (echartsOption.value || echartsError.value) return 'echarts'
  return kind.value
})

/** closing forgets a failed read, so that reopening asks again (R10) */
function toggle() {
  open.value = !open.value
  if (open.value) ensurePreviewLoaded()
  else textError.value = ''
}

/** the EXPANDED posture (overhaul-test-detail, the Attachments tab's
 *  right plane): mounted open — the same loads toggle() performs, no
 *  click needed. Declared HERE (after the load guards it reads) so
 *  the immediate run never trips their initialization. */
function applyExpanded() {
  open.value = props.expanded
  if (props.expanded) ensurePreviewLoaded()
}
watch(() => props.expanded, applyExpanded, { immediate: true })

/** does this kind have a rendered (non-code) view? drives the source
 * toggle's existence (user round 7) */
const hasRenderedView = computed(() => RENDERED_KINDS.has(effectiveKind.value))

/** syntax toggle visibility (user round 18): ONLY when prism detected
 * a language AND the kind benefits. Plain .txt → never. json → always.
 * csv/html → only in source mode. */
const showSyntaxToggle = computed(() => {
  if (!prismLang.value || tooBigForInline.value) return false
  if (kind.value === 'text') return true // json, python, etc
  if (kind.value === 'html' && sourceMode.value) return true // markup
  if (kind.value === 'csv' && sourceMode.value) return true // csv source
  if (effectiveKind.value === 'echarts' && sourceMode.value) return true // json source
  if (kind.value === 'markdown' && sourceMode.value) return true // md source
  return false
})

/** fullscreen preview (Awesome's expandAttachment → modal): opens the
 *  body-level overlay; materializes the same preview the inline toggle
 *  uses (text fetch / object URL) at full size.
 *
 * THE OPEN STATE IS THE URL on the report (fix-attachment-back, the
 * owner: "In mobile when i open an attachment i want to use back
 * button to close it"): when the host provides the overlay context
 * (only TestRunReportView does — the grammar is the report route's
 * own), `fullscreen` is DERIVED from the `?fs=att:<id>` query rung
 * (S6, §7.4/§7.8 — the grammar is GLOBAL now: the fix-attachment-back
 * hash segment it replaces was the report route's own, but the
 * CHROME_FLAGS rung works on every host, so the provide/inject
 * contract is retired and the chip owns its rung everywhere) — the
 * expand button PUSHES it, hardware Back pops it and the preview
 * closes while the surface stays beneath (same scroll, same
 * selection); the dismissal paths (X, Esc) drop the flag so they
 * leave no history litter; a shared URL reopens the preview on load. */
const overlay = useOverlayRoute()
const fullscreen = computed(
  () => overlay.overlay.value?.kind === 'att' && overlay.overlay.value.key === props.link.id,
)
/** ONE preview per URL: when the same attachment mounts on MORE THAN
 *  ONE chip (the step's inline chip AND the Attachments panel's), the
 *  hash's att= names them all — the first chip in DOM order CLAIMS the
 *  modal (it is body-teleported either way; the claimer is just the
 *  render host) and the rest stay logically open, rendering nothing */
const rendersModal = ref(false)
function claimModal(): boolean {
  if (!attEl.value) return false
  // dataset compare, not an attribute-value selector: ids are server
  // hashes/ULIDs and jsdom has no CSS.escape — the first element in
  // DOM order carrying this id is the claimer
  const first = Array.from(document.querySelectorAll<HTMLElement>('[data-att-id]')).find(
    (el) => el.dataset.attId === props.link.id,
  )
  return first === attEl.value
}
const expandBtn = ref<HTMLSpanElement | null>(null)
/** the loads every open path needs (click, deep link, Forward) — one
 *  implementation, driven by the fullscreen watcher so a URL-driven
 * open loads exactly like a click-driven one */
function ensurePreviewLoaded() {
  // HTML needs both: the text (the source view) and the object URL (the
  // sandboxed render, progressive on multi-MB documents); past the inline
  // cap the text kinds are download-only
  if (['text', 'html', 'csv', 'echarts', 'markdown'].includes(kind.value) && !tooBigForInline.value && !text.value) void loadText()
  // a read under way serves the preview too: a second one would drop the
  // download that waits for the first
  if (kind.value === 'html' && !tooBigForInline.value && !objectUrl.value && !loading.value) void loadObjectUrl()
  if ((kind.value === 'image' || kind.value === 'video') && !objectUrl.value && !loading.value) void loadObjectUrl()
  // the comparison is its two images: no text cap on it
  if (kind.value === 'imagediff' && !textRead.value) void loadText()
}

/** Retry asks again for what failed: the download's bytes, else the shown
 *  preview's */
function retry() {
  // the button leaves with the error: focus stays on the row, never falls to the page
  if (!fullscreen.value) attEl.value?.querySelector<HTMLElement>('button.att-main')?.focus()
  if (failedDownload) {
    void download()
    return
  }
  textError.value = ''
  ensurePreviewLoaded()
}

/** THE COMPARISON (`application/vnd.allure.image.diff`): JSON with the
 *  expected, the actual and the diff picture. Only inline image data is
 *  taken: an address in an uploaded file would be fetched by the reader's
 *  browser. Unreadable without both sides. */
const DATA_IMAGE = /^data:image\/(png|jpe?g|gif|webp|bmp);base64,/i
const imageDiff = computed(() => {
  if (kind.value !== 'imagediff' || !textRead.value) return null
  try {
    const raw = JSON.parse(text.value) as Record<string, unknown> | null
    const picture = (v: unknown) => (typeof v === 'string' && DATA_IMAGE.test(v) ? v : undefined)
    const expected = picture(raw?.expected)
    const actual = picture(raw?.actual)
    if (!expected || !actual) return null
    return { name: name.value, expected, actual, diff: picture(raw?.diff) }
  } catch {
    return null
  }
})

/** THE COMPARISON'S PICTURES ARE NAMED: the package draws them with no
 *  `alt` and takes none as a prop, so each takes the side its source
 *  shows, again whenever the reader changes the view */
type Sides = NonNullable<typeof imageDiff.value>
const sideWatchers = new WeakMap<HTMLElement, MutationObserver>()
function nameSides(el: HTMLElement, sides: Sides) {
  for (const img of el.querySelectorAll('img')) {
    const src = img.getAttribute('src')
    const side = src === sides.actual ? 'actual' : src === sides.expected ? 'expected' : 'difference'
    img.alt = `${sides.name}: ${side}`
  }
}
const vNamedSides: Directive<HTMLElement, Sides> = {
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

/** THE RUNG'S SINGLE WATCHER (the fix-round review's must-fix 1):
 *  claim and effects MERGED IN ONE CALLBACK — as two watchers
 *  (creation order) the claim watcher ran FIRST on close and cleared
 *  rendersModal before the effect watcher could test it, so the
 *  focus return NEVER fired on ANY close path (a regression vs the
 *  old unconditional closeFullscreen — red-proofed in
 *  attachmentBack.spec.ts). The close branch captures wasRendering
 *  BEFORE re-deriving the claim. open → materialize the preview
 *  (click, deep link and Forward all land here); close → the opener
 *  gets focus back (the drawer law §2.6 — Back counts as a close);
 *  focus return rides the RENDER host only (the non-claiming chips
 *  have no visible surface to return from) */
watch(
  fullscreen,
  (shown) => {
    rendersModal.value = shown && claimModal()
    if (shown) ensurePreviewLoaded()
    // the failure it shows closes with it, like the row's, a download's
    // too: a closed row says only a download that failed while closed
    else if (!open.value) textError.value = ''
  },
  { immediate: true },
)

function openFullscreen() {
  overlay.openOverlay('att', props.link.id, expandBtn.value)
}
function closeFullscreen() {
  void overlay.closeOverlay()
}
/** THE CLAIM HAND-OFF (the fix-round review's cheap note): the
 *  claimer unmounting with the rung still open (the reader switches
 *  the detail's tab — the step's chip dies, the panel's survives)
 *  leaves the hash naming att= with NO renderer; the surviving chips
 *  re-claim on the event so the preview never silently vanishes while
 *  the URL still says it is open */
const ATT_RECLAIM_EVENT = 'tor-att-reclaim'
function onAttReclaim(e: Event) {
  if ((e as CustomEvent<string>).detail !== props.link.id) return
  if (fullscreen.value && !rendersModal.value) rendersModal.value = claimModal()
}
onMounted(() => {
  document.addEventListener(ATT_RECLAIM_EVENT, onAttReclaim)
  // a deep-link mount opens the rung BEFORE the chip's element exists
  // (the watcher's immediate run sees attEl null) — settle the claim
  // now: chips mount in DOM order, so the first matching chip wins
  if (fullscreen.value) rendersModal.value = claimModal()
})
onBeforeUnmount(() => {
  seq++
  urlSeq++ // a load still in flight must not mint an object URL after unmount (the review's leak)
  revokeObjectUrl()
})
onUnmounted(() => {
  document.removeEventListener(ATT_RECLAIM_EVENT, onAttReclaim)
  // dispatched AFTER the DOM teardown (unmounted, not beforeUnmount):
  // the survivors' claimModal() query must not find this dead chip's
  // element still in the document
  if (rendersModal.value) {
    document.dispatchEvent(new CustomEvent(ATT_RECLAIM_EVENT, { detail: props.link.id }))
  }
})

/** syntax-highlight switch (Awesome's highlightCode toggle): text kinds
 *  render prism-highlighted by default; off = plain source text */
const highlight = ref(true)

/** THE VERBS' NAMES (fix-narrow-tier-overflow, item 3): every island verb
 *  passes `title` AND `'aria-label'` through its island-props (the house's
 *  pattern: ResultErrorBlock, TracebackView, RunGlobalsFold — the package's
 *  IconButton spreads its rest props onto the button), the text its wrapper
 *  span carried at the tip; the wrapper's own `:title` is gone (one
 *  tooltip). ON THE TIP no verb had a name: axe's `button-name` fired
 *  critical on every mount (2 for a text file, 3 for CSV). The two
 *  state-dependent texts are computed once: the same expression feeds both
 *  keys of both mounts (the row's and the fullscreen header's) */
const switchLabel = computed(() => (sourceMode.value ? 'Rendered view' : 'Source code'))
const syntaxLabel = computed(() => (highlight.value ? `${prismLang.value} highlighted: click for plain text` : 'Plain text: click for syntax highlighting'))

watch(href, () => {
  open.value = false
  text.value = ''
  textError.value = ''
  textRead.value = false
  echartsOption.value = null
  echartsError.value = ''
  sourceMode.value = false
  seq++ // a stale in-flight loadText must not attach the old attachment's text/option to the new href
  urlSeq++ // a stale in-flight load must not attach the old attachment's blob to the new href
  loading.value = false
  revokeObjectUrl()
})

const icon = computed(() => {
  switch (kind.value) {
    case 'image': return 'image'
    case 'video': return 'play-circle'
    case 'imagediff': return 'image'
    case 'text': return 'file'
    case 'missed': return 'x-circle'
    default: return 'download'
  }
})

// --- syntax highlighting (web-awesome's AttachmentCode language map,
// mirrored — the package does not export it; prism-global (loaded by the
// CodeViewer chunk) registers exactly these languages) ---
const LANG_BY_EXT: Record<string, string> = {
  json: 'json', csv: 'csv', md: 'markdown', xml: 'markup', html: 'markup',
  htm: 'markup', js: 'javascript', mjs: 'javascript', ts: 'typescript',
  py: 'python', yml: 'yaml', yaml: 'yaml', css: 'css', java: 'java',
}
const LANG_BY_MIME: Record<string, string> = {
  'application/json': 'json', 'text/json': 'json',
  'text/csv': 'csv', 'text/markdown': 'markdown',
  'text/html': 'markup', 'application/xml': 'markup', 'text/xml': 'markup',
  'text/css': 'css',
  'text/javascript': 'javascript', 'application/javascript': 'javascript',
  'text/typescript': 'typescript', 'application/typescript': 'typescript',
  'text/python': 'python', 'text/x-python': 'python',
}

/** the prism language for this attachment ('' → plain text). CodeViewer
 *  hardcodes language-text on its <pre>, but prism's getLanguage checks
 *  the <code> element's OWN class first — a vnode child carrying
 *  language-<lang> wins the highlight. */
const prismLang = computed(() => {
  // text AND html-in-source-mode get language detection (user round 19:
  // html raw mode should highlight as markup)
  if (kind.value !== 'text' && !(kind.value === 'html' && sourceMode.value) && !(effectiveKind.value === 'echarts' && sourceMode.value)) return ''
  if (effectiveKind.value === 'echarts' && sourceMode.value) return 'json'
  if (kind.value === 'markdown' && sourceMode.value) return 'markdown'
  if (kind.value === 'html') return 'markup'
  const name = props.link.name || props.link.originalFileName || ''
  const ext = (props.link.ext || '').replace('.', '').toLowerCase()
  const byName = /\.([a-z0-9]+)$/i.exec(name)?.[1]?.toLowerCase()
  const mime = (props.link.contentType || '').toLowerCase()
  if (byName && LANG_BY_EXT[byName]) return LANG_BY_EXT[byName]!
  if (ext && LANG_BY_EXT[ext]) return LANG_BY_EXT[ext]!
  if (mime.endsWith('+json')) return 'json'
  if (LANG_BY_MIME[mime]) return LANG_BY_MIME[mime]!
  return ''
})

/** CodeViewer island props: the code vnode carries the language class so
 *  prism (highlightAll on the component's mount) highlights it; the
 *  highlight switch falls back to plain text (Awesome's highlightCode). */
const codeIslandProps = computed(() => ({
  children: ph(
    'code',
    { class: highlight.value && prismLang.value ? `language-${prismLang.value}` : 'language-text' },
    text.value,
  ),
}))

/** the source-view island props, VIEW-AWARE: text kinds highlight their
 * detected language on the raw bytes; html SOURCE renders prettyfied
 * markup (raw when the highlight switch is off); csv source highlights
 * the raw csv */
const sourceIslandProps = computed(() => {
  if (kind.value === 'html') {
    const body = highlight.value ? prettyHtml(text.value) : text.value
    const lang = highlight.value ? 'markup' : 'text'
    return { children: ph('code', { class: `language-${lang}` }, body) }
  }
  return codeIslandProps.value
})

/** the mime type badge (Awesome shows it beside every attachment) */
const mime = computed(() => (props.link.contentType || '').trim())

/** per-project 'allow scripts in HTML attachments' setting (attachment
 *  batch item 5): module-cached — one fetch per project, shared by every
 *  chip. Default OFF (scripts stay blocked in the sandbox). */
const scriptsAllowedCache = new Map<string, boolean>()
async function scriptsAllowedFor(project: string): Promise<boolean> {
  if (scriptsAllowedCache.has(project)) return scriptsAllowedCache.get(project)!
  try {
    const res = await api<{ data?: { key: string; value?: unknown }[] }>(
      `/api/v1/projects/${encodeURIComponent(project)}/settings`,
    )
    const row = (res.data ?? []).find((e: { key: string }) => e.key === 'allow_html_scripts')
    const val = row?.value === true
    scriptsAllowedCache.set(project, val)
    return val
  } catch {
    scriptsAllowedCache.set(project, false)
    return false
  }
}

/** the chip's project context (from the URL — chips render on scoped pages) */
function projectFromUrl(): string {
  const m = window.location.pathname.match(/^\/projects\/([^/]+)/)
  return m ? m[1] : ''
}

/** reactive scripts-allowed state (lazily resolved) */
const scriptsAllowed = ref(false)
const scriptsResolved = ref(false)

onMounted(async () => {
  const p = projectFromUrl()
  if (p && kind.value === 'html') {
    scriptsAllowed.value = await scriptsAllowedFor(p)
  }
  scriptsResolved.value = true
})

/** the sandbox attribute: '' = everything blocked; allow-scripts when the
 *  setting is on (STILL no same-origin — scripts run in the sandbox) */
const sandboxAttr = computed(() => (scriptsAllowed.value ? 'allow-scripts' : ''))

/** human-readable size — binary units like Awesome's filesize(base:2) */
const sizeText = computed(() =>
  kind.value === 'missed' ? '-' : humanBytes(props.link.contentLength ?? 0),
)

/** themed srcdoc: unstyled HTML gets base typography in OUR theme — a
 * raw white default reads wrong in dark (user round 9). Colors AND font
 * sizes are literals: a sandboxed srcdoc iframe can see neither the
 * parent's CSS vars nor its custom-property cascade — `var(--tor-*)`
 * silently fell back to the browser's 16px (ux-overhaul lane E, audit
 * major #9). The palette follows the theme signal; the sizes are
 * RESOLVED from the chip's element at build time, so the preview
 * matches its surround (13px body inside the report's .tor-type-v1
 * scale, 14px on app-scale surfaces), with the app values as
 * pre-mount fallback. */
const htmlSrcDoc = computed(() => {
  const dark = resolvedTheme.value === 'dark'
  const cs = attEl.value ? getComputedStyle(attEl.value) : null
  const bodyPx = cs?.getPropertyValue('--tor-text-sm').trim() || '14px'
  const codePx = cs?.getPropertyValue('--tor-text-xs').trim() || '13px'
  /* light body matches --color-bg-primary (#f6f8f8) so the iframe
   * element's own background never seams against the document paint */
  const palette = dark
    ? 'body{background:#141b1b;color:#e8eeed}a{color:#27ca85}'
    : 'body{background:#f6f8f8;color:#1f2a33}a{color:#046c73}'
  const base =
    `body{font-family:'IBM Plex Sans',system-ui,sans-serif;font-size:${bodyPx};line-height:1.5;padding:10px 12px;margin:0}` +
    'h1,h2,h3,h4{margin:.4em 0 .3em;line-height:1.25}' +
    'h1{font-size:1.5em}h2{font-size:1.3em}h3{font-size:1.15em}h4{font-size:1em}' +
    `code,pre{font-family:'JetBrains Mono',monospace;font-size:${codePx}}` +
    'table{border-collapse:collapse}td,th{border:1px solid currentColor;padding:2px 8px}'
  return `<!doctype html><html><head><meta charset="utf-8"><style>${palette}${base}</style></head><body>${text.value}</body></html>`
})

/** pretty-printed HTML source (user round 9: raw AND prettyfied): a
 * conservative re-indenter — tokenize tags/comments/text, track depth;
 * any structural surprise (unclosed guess) returns the original bytes. */
function prettyHtml(src: string): string {
  const tokens = src.match(/<!--[\s\S]*?-->|<[^>]+>|[^<]+/g)
  if (!tokens) return src
  const out: string[] = []
  let depth = 0
  for (const t of tokens) {
    if (/^<!--/.test(t)) {
      out.push('  '.repeat(depth) + t.trim())
      continue
    }
    if (/^<\/\w/.test(t)) {
      depth = Math.max(0, depth - 1)
      out.push('  '.repeat(depth) + t.trim())
      continue
    }
    if (/^<\w/.test(t)) {
      out.push('  '.repeat(depth) + t.trim())
      if (!/\/>$/.test(t) && !/^<(?:br|img|input|hr|meta|link)\b/i.test(t)) depth++
      continue
    }
    const txt = t.trim()
    if (txt) out.push('  '.repeat(depth) + txt)
  }
  const pretty = out.join('\n')
  return pretty.length > src.length * 3 ? src : pretty
}
</script>

<template>
  <div
    ref="attEl"
    class="att"
    :class="kind"
    :data-att-kind="kind"
    :data-att-id="link.id"
  >
    <!-- the row: [main button: icon+name] [mime] [size] [actions]. The
         actions are SIBLINGS of the main button: never nested buttons.
         download-kind: the main button downloads (authenticated fetch →
         objectURL: review F2: bare hrefs carry no Bearer in keyed mode);
         preview kinds: it toggles the inline preview. -->
    <div
      class="att-row"
      :class="{ missed: kind === 'missed' }"
    >
      <button
        v-if="kind === 'download'"
        class="att-main tor-ring-inset"
        type="button"
        :title="`Download ${name} (${sizeText})`"
        data-testid="att-download"
        @click="download"
      >
        <span
          v-if="index"
          class="att-index tor-nums"
        >{{ index }}</span>
        <TorIcon
          class="att-icon"
          :name="icon"
          :size="16"
        />
        <span class="att-name">{{ name }}</span>
      </button>

      <span
        v-else-if="kind === 'missed'"
        class="att-main missed tor-ring-inset"
        :title="`Attachment pruned from storage (${name})`"
      >
        <TorIcon
          class="att-icon"
          :name="icon"
          :size="16"
        />
        <span class="att-name">{{ name }}</span>
        <span class="att-flag">pruned</span>
      </span>

      <button
        v-else
        class="att-main tor-ring-inset"
        type="button"
        :aria-expanded="open"
        :data-testid="`att-chip-${kind}`"
        @click="toggle"
      >
        <span
          v-if="index"
          class="att-index tor-nums"
        >{{ index }}</span>
        <!-- the expand caret: the SAME chevron the step rows use (user
             round 12) -->
        <span
          class="att-caret"
          aria-hidden="true"
          :class="{ open }"
        >
          <TorIcon
            name="chevron-down"
            :size="16"
          />
        </span>
        <TorIcon
          class="att-icon"
          :name="icon"
          :size="16"
        />
        <span class="att-name">{{ name }}</span>
      </button>

      <!-- the info column: mime + human size (Awesome's TrAttachmentInfo) -->
      <span
        v-if="mime"
        class="att-mime"
        data-testid="att-mime"
      >{{ mime }}</span>
      <span
        class="att-size tor-nums"
        data-testid="att-size"
      >{{ sizeText }}</span>

      <!-- the actions (Awesome's item-buttons): syntax switch, fullscreen,
           download -->
      <span
        v-if="kind !== 'missed'"
        class="att-actions"
      >
        <!-- preview/source toggle (user round 15): eye icon for the
             rendered view (default), code symbol for raw: same slot,
             they swap. ONLY for kinds WITH a rendered view (csv table,
             html preview). text/json/image show nothing here. -->
        <!-- THE VERBS ARE NAMED (fix-narrow-tier-overflow, item 3): every
             island verb passes `title` AND `'aria-label'` through its
             island-props (the house's pattern: the package's IconButton
             spreads its rest props onto the button); the wrapper's own
             `:title` is gone (one tooltip). On the tip no verb had a name:
             axe's button-name fired critical on every mount -->
        <span v-if="hasRenderedView && !tooBigForInline">
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId(sourceMode ? 'report-eye' : 'code-square'), style: 'ghost', size: 's', iconSize: 's', title: switchLabel, 'aria-label': switchLabel, onClick: () => (sourceMode = !sourceMode) }"
          />
        </span>
        <!-- syntax on/off (user round 18): ONLY when a language was
             detected (json, python, etc). Plain .txt → nothing. csv/html
             → only in source mode. -->
        <span v-if="showSyntaxToggle">
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId(highlight ? 'code-square' : 'equal'), style: 'ghost', size: 's', iconSize: 's', isActive: highlight, title: syntaxLabel, 'aria-label': syntaxLabel, onClick: () => (highlight = !highlight) }"
          />
        </span>
        <span
          v-if="kind === 'html' && scriptsResolved"
          :title="scriptsAllowed ? 'Scripts ENABLED in this project: interactive HTML can run' : 'Scripts blocked: the sandbox disables them (enable per-project in Settings)'"
          class="scripts-disclosure"
          :class="{ allowed: scriptsAllowed }"
        >
          <TorIcon
            :name="scriptsAllowed ? 'terminal' : 'shield'"
            :size="12"
          />
        </span>
        <span
          v-if="kind !== 'download'"
          ref="expandBtn"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('fullscreen'), style: 'ghost', size: 's', iconSize: 's', title: `Open ${name} fullscreen`, 'aria-label': `Open ${name} fullscreen`, onClick: openFullscreen }"
          />
        </span>
        <a
          v-if="tabHref"
          class="att-open tor-ring-inset"
          :href="tabHref"
          target="_blank"
          rel="noopener"
          :title="`Open ${name} in a new tab`"
          :aria-label="`Open ${name} in a new tab`"
          data-testid="att-open-tab"
        >
          <TorIcon
            name="external"
            :size="16"
          />
        </a>
        <span v-if="kind !== 'download'">
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('download'), style: 'ghost', size: 's', iconSize: 's', title: `Download ${name} (${sizeText})`, 'aria-label': `Download ${name} (${sizeText})`, onClick: download }"
          />
        </span>
      </span>
    </div>

    <!-- a failed read with no open preview to say it in: the download's -->
    <div
      v-if="textError && !fullscreen && (!open || kind === 'download')"
      class="att-failed"
    >
      <p
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
    </div>

    <!-- the inline preview (the original bug: this now works) -->
    <div
      v-if="open && kind === 'image'"
      class="att-preview"
      data-testid="att-preview-image"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <span
        v-else-if="loading || !objectUrl"
        class="att-loading"
      >loading…</span>
      <img
        v-else
        :src="objectUrl"
        :alt="name"
      >
    </div>
    <div
      v-else-if="open && kind === 'video'"
      class="att-preview"
      data-testid="att-preview-video"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <span
        v-else-if="loading || !objectUrl"
        class="att-loading"
      >loading…</span>
      <video
        v-else
        :src="objectUrl"
        controls
        preload="metadata"
      />
    </div>
    <div
      v-else-if="open && kind === 'imagediff'"
      class="att-preview"
      data-testid="att-preview-imagediff"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <span
        v-else-if="!textRead"
        class="att-loading"
      >loading…</span>
      <PreactIsland
        v-else-if="imageDiff"
        v-named-sides="imageDiff"
        class="att-diff"
        :comp="ImageDiff"
        :island-props="{ diff: imageDiff }"
      />
      <p
        v-else
        class="att-text-err"
      >
        This image comparison cannot be shown: use the download button.
      </p>
    </div>
    <div
      v-else-if="open && kind === 'csv' && !sourceMode"
      class="att-preview att-preview-table"
      data-testid="att-preview-csv"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <p
        v-else-if="tooBigForInline"
        class="att-text-err"
      >
        {{ sizeText }} is too large for inline preview: use the download button.
      </p>
      <table
        v-else-if="csvRows.length"
        class="att-table"
      >
        <tbody>
          <tr
            v-for="(r, ri) in csvRows"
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
        v-if="csvTruncated"
        class="att-table-cap tor-nums"
      >
        showing the first {{ CSV_ROW_CAP }} rows: download for the full file
      </p>
    </div>
    <div
      v-else-if="open && kind === 'html' && !sourceMode"
      class="att-preview att-preview-html"
      data-testid="att-preview-html"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <p
        v-else-if="tooBigForInline"
        class="att-text-err"
      >
        {{ sizeText }} is too large for inline preview: use the download button.
      </p>
      <!-- sandbox with NO allow-* flags: no scripts, no same-origin, no
           navigation: inert by construction while still rendering.
           OBJECT-URL src (not srcdoc): progressive paint on multi-MB
           documents; srcdoc re-serializes the entire HTML as a string
           attribute: slow and blocking. The object URL is RE-TYPED to
           text/html at creation (loadObjectUrl): the serving mime is
           the inert text/plain downgrade, which an iframe renders as
           source (owner round 2026-11-10) -->
      <iframe
        v-else-if="objectUrl || text"
        :src="objectUrl || undefined"
        :srcdoc="objectUrl ? undefined : htmlSrcDoc"
        :sandbox="sandboxAttr"
        :title="name"
        class="att-html-frame"
      />
    </div>
    <div
      v-else-if="open && effectiveKind === 'echarts' && !sourceMode"
      class="att-preview att-preview-echarts"
      data-testid="att-preview-echarts"
    >
      <!-- PROPER STATES (work order): never a silent stuck loading -->
      <p
        v-if="echartsError"
        class="att-text-err"
        role="alert"
        data-testid="echarts-error"
      >
        {{ echartsError }}
      </p>
      <p
        v-else-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <div
        v-else-if="!themedEchartsOption"
        class="att-echarts-loading"
        data-testid="echarts-loading"
      >
        <span
          class="tor-live-dot"
          aria-hidden="true"
        />
        <span>Rendering chart…</span>
      </div>
      <div
        v-else-if="!themedEchartsOption.series && !themedEchartsOption.xAxis && !themedEchartsOption.yAxis"
        class="att-echarts-empty"
        data-testid="echarts-empty"
      >
        <p>No chart data in this attachment</p>
      </div>
      <VChart
        v-else
        :option="themedEchartsOption"
        :theme="chartTheme"
        autoresize
        class="att-echarts-frame"
        @error="echartsError = 'Invalid chart option. Source code and download remain available.'"
      />
    </div>
    <div
      v-else-if="open && kind === 'markdown' && !sourceMode"
      class="att-preview att-preview-md"
      data-testid="att-preview-md"
    >
      <div
        v-if="!text && !textError"
        class="att-echarts-loading"
      >
        <span
          class="tor-live-dot"
          aria-hidden="true"
        />
        <span>Loading…</span>
      </div>
      <p
        v-else-if="textError"
        class="att-text-err"
        role="alert"
      >
        {{ textError }}
      </p>
      <template v-else>
        <PreactIsland
          :comp="MarkdownPreview"
          :island-props="{ attachment: { text: text } }"
        />
      </template>
    </div>
    <div
      v-else-if="open && (kind === 'text' || sourceMode)"
      class="att-preview"
      data-testid="att-preview-text"
    >
      <p
        v-if="textError"
        class="att-text-err"
        role="alert"
      >
        Failed to load attachment: {{ textError }}
      </p>
      <!-- review F1: past the inline cap the preview is download-only —
           never fetch a huge log into a CodeViewer -->
      <p
        v-else-if="tooBigForInline"
        class="att-text-err"
        data-testid="att-too-big"
      >
        {{ sizeText }} is too large for inline preview: use the download chip.
      </p>
      <PreactIsland
        v-else-if="text"
        :key="`code-${highlight}-${sourceMode}`"
        :comp="CodeViewer"
        :island-props="sourceIslandProps"
      />
    </div>

    <!-- the fullscreen preview (S6, §7.8 rung 5): a TorFullscreen
         ARTIFACT over the `?fs=att:<id>` rung — the panel, ×, Esc, the
         layer and the focus return are the primitive's; RENDERED BY
         THE DOM-ORDER CLAIMER ONLY (the same attachment can mount on
         several chips; one URL, one preview) -->
    <div
      v-if="retryable"
      class="att-retry"
    >
      <button
        type="button"
        class="att-retry-btn tor-ring-inset"
        data-testid="att-retry"
        @click="retry"
      >
        <TorIcon
          name="refresh"
          :size="14"
        />
        Retry
      </button>
    </div>

    <TorFullscreen url-key="fs"
      :open="fullscreen && rendersModal"
      :title="name"
      :subtitle="sizeText"
      @close="closeFullscreen"
    >
      <!-- THE HEADER's VERBS take the names and the floor like the row's
           (fix-narrow-tier-overflow, item 3; the fold hazard 3 anticipated:
           on the tip they hit 24 by 24 at EVERY tier, 390 touch included):
           `.att-fs-verb` is the coarse floor's handle in the style block -->
      <template #actions>
        <span
          v-if="hasRenderedView && !tooBigForInline"
          class="att-fs-verb"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId(sourceMode ? 'report-eye' : 'code-square'), style: 'ghost', size: 's', iconSize: 's', title: switchLabel, 'aria-label': switchLabel, onClick: () => (sourceMode = !sourceMode) }"
          />
        </span>
        <span
          v-if="showSyntaxToggle"
          class="att-fs-verb"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId(highlight ? 'code-square' : 'equal'), style: 'ghost', size: 's', iconSize: 's', isActive: highlight, title: syntaxLabel, 'aria-label': syntaxLabel, onClick: () => (highlight = !highlight) }"
          />
        </span>
        <span class="att-fs-verb">
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('download'), style: 'ghost', size: 's', iconSize: 's', title: `Download ${name}`, 'aria-label': `Download ${name}`, onClick: download }"
          />
        </span>
      </template>
      <!-- the testid rides the CONTENT (attrs never fall through
           TorFullscreen's Teleport root; the panel's own id is
           tor-fullscreen) -->
      <div
        class="att-modal-body"
        data-testid="att-modal"
      >
        <div
          v-if="textError"
          class="att-failed"
        >
          <p
            class="att-text-err"
            role="alert"
          >
            Failed to load attachment: {{ textError }}
          </p>
          <button
            v-if="retryable"
            type="button"
            class="att-retry-btn tor-ring-inset"
            @click="retry"
          >
            <TorIcon
              name="refresh"
              :size="14"
            />
            Retry
          </button>
        </div>
        <PreactIsland
          v-else-if="kind === 'imagediff' && imageDiff"
          v-named-sides="imageDiff"
          class="att-diff"
          :comp="ImageDiff"
          :island-props="{ diff: imageDiff }"
        />
        <p
          v-else-if="kind === 'imagediff' && textRead"
          class="att-text-err"
        >
          This image comparison cannot be shown: use the download button.
        </p>
        <span
          v-else-if="kind === 'imagediff'"
          class="att-loading"
        >loading…</span>
        <img
          v-else-if="kind === 'image' && objectUrl"
          :src="objectUrl"
          :alt="name"
        >
        <video
          v-else-if="kind === 'video' && objectUrl"
          :src="objectUrl"
          controls
          preload="metadata"
        />
        <p
          v-else-if="tooBigForInline"
          class="att-text-err"
        >
          {{ sizeText }} is too large for preview: use the download button.
        </p>
        <!-- csv: the TABLE in the dialog too (unless source mode) -->
        <table
          v-else-if="kind === 'csv' && !sourceMode && csvRows.length"
          class="att-table att-modal-table"
        >
          <tbody>
            <tr
              v-for="(r, ri) in csvRows"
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
        <!-- html: the sandboxed RENDER in the dialog too (object-URL
                 src for progressive paint) -->
        <iframe
          v-else-if="kind === 'html' && !sourceMode && (objectUrl || text)"
          :src="objectUrl || undefined"
          :srcdoc="objectUrl ? undefined : htmlSrcDoc"
          :sandbox="sandboxAttr"
          :title="name"
          class="att-html-frame att-modal-html"
        />
        <!-- echarts: refusal alert OR live chart in the dialog too (our kind —
                 att-modal-echarts-frame existed but no branch rendered
                 it, so fullscreen fell through to raw JSON; found by the
                 journey suite's ECharts attachment journey) -->
        <p
          v-else-if="effectiveKind === 'echarts' && !sourceMode && echartsError"
          class="att-text-err"
          role="alert"
          data-testid="echarts-error"
        >
          {{ echartsError }}
        </p>
        <div
          v-else-if="effectiveKind === 'echarts' && !sourceMode && themedEchartsOption"
          class="att-modal-echarts"
        >
          <div class="att-modal-echarts-frame">
            <VChart
              :option="themedEchartsOption"
              :theme="chartTheme"
              autoresize
              style="width: 100%; height: 100%"
              @error="echartsError = 'Invalid chart option. Source code and download remain available.'"
            />
          </div>
        </div>
        <div
          v-else-if="text"
          class="att-modal-code-wrap"
        >
          <PreactIsland
            :key="`modal-code-${highlight}-${sourceMode}`"
            class="att-modal-code"
            :comp="CodeViewer"
            :island-props="sourceIslandProps"
          />
        </div>
        <span
          v-else
          class="att-loading"
        >loading…</span>
      </div>
    </TorFullscreen>
  </div>
</template>

<style scoped>
.att {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
/* Awesome's TrAttachment row: full-width, icon + name + right meta,
 * hairline-separated, 32px tall, hover bg */
.att-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-width: 0;
  min-height: 32px;
  padding: 2px 8px 2px 6px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
}
.att-row:hover {
  background: var(--color-row-bg-hover);
}
.att-main {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  cursor: pointer;
  text-align: left;
  padding: 2px 0;
}
.att-main.missed {
  cursor: default;
  color: var(--color-text-muted);
}
.att-mime {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs); /* measured */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 18ch;
}
.att-actions {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  /* common right edge for 2- and 3-icon clusters (opus #6) */
  margin-left: auto;
}
.att-actions :deep(.preact-island) {
  display: inline-flex;
}
/* the one verb that is a link: the icon buttons' own box */
.att-open {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
}
.att-open:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the 18px icon slot: the class rides TorIcon's island (display:
 * contents — no box of its own, fix-icon-consistency 2.5), so the
 * slot's geometry lives on the glyph — 16px + 1px of air each side;
 * the tone is inherited */
.att-icon {
  color: var(--color-text-muted);
}
.att-icon :deep(svg) {
  display: inline-flex;
  padding: 1px;
  box-sizing: content-box;
}
.att-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-sm); /* measured: 14px sans, not mono */
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.att-size {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs); /* measured */
  white-space: nowrap;
}
/* the 1-based index prefix (measured: 12px, ~60% opacity) */
.att-index {
  flex: none;
  width: 16px;
  text-align: right;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.att-flag {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.att-caret {
  flex: none;
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-muted);
}
.att-caret :deep(.preact-island),
.att-caret :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.att-caret:not(.open) :deep(svg) {
  transform: rotate(-90deg);
}
/* the inline preview: flush with the row's content edge, full pane width
 * (opus #3: the inset floating block read as disconnected) */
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
.att-text-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.att-failed,
.att-retry {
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

/* the fullscreen overlay: body-level fixed (Teleported), outside every
 * scrolling pane (the established dialog pattern). fix-mobile-report:
 * the z MUST clear Naive's overlay stack (the drawer containers start
 * at z-index 2000 and increment per open overlay) — at 1000 the modal
 * opened INVISIBLY BEHIND the compact detail sheet, which is exactly
 * "the screenshot open (fullscreen) doesn't work on mobile" (verified
 * live: modal in DOM, elementFromPoint at its center = the drawer's
 * step row). 3000 sits above every realistic drawer/mask stack while
 * staying under nothing the app renders above it. */
/* the fullscreen preview's content (TorFullscreen owns the panel +
 * scroll container; this styles the artifact itself: wide media, the
 * code wrap, the tables) */
.att-modal-body {
  width: 100%;
  min-height: 0;
  max-height: calc(100vh - 140px);
  overflow: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-3);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  /* the design system's scrollbar (not the raw browser bar) */
  scrollbar-width: thin;
  scrollbar-color: var(--color-border-strong) transparent;
}
.att-modal-body::-webkit-scrollbar {
  width: 8px;
}
.att-modal-body::-webkit-scrollbar-track {
  background: transparent;
}
.att-modal-body::-webkit-scrollbar-thumb {
  background: var(--color-border-strong);
  border-radius: var(--tor-radius-control);
}
.att-modal-body::-webkit-scrollbar-thumb:hover {
  background: var(--color-text-muted);
}
.att-modal-body img,
.att-modal-body video {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  border-radius: var(--tor-radius-control);
}
.att-modal-table {
  align-self: stretch;
}
.att-modal-html {
  flex: 1;
  min-height: 60vh;
}
.att-modal-code-wrap {
  align-self: stretch;
  min-width: 0;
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
.att-loading {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* CSV table view (Awesome's AttachmentTable look): sticky head row,
 * zebra-free, hairline grid, mono cells */
.att-preview-table {
  padding: var(--tor-space-2);
}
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
.att-preview-html {
  padding: var(--tor-space-2);
}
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

/* scripts-blocked/enabled disclosure (attachment batch item 5) */
.scripts-disclosure {
  display: inline-flex;
  align-items: center;
  margin-left: 4px;
  color: var(--color-text-muted);
}
.scripts-disclosure.allowed {
  color: var(--color-intent-primary-text);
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

/* markdown attachment preview */
.att-preview-md {
  max-height: 400px;
  overflow-y: auto;
  padding: var(--tor-space-2) var(--tor-space-3);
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

/* ══ THE FLOOR BY THE POINTER (fix-mobile-report's compact tier, moved
 * onto the pointer's media by fix-narrow-tier-overflow, item 3): the
 * attachment row's controls obey the touch law (≥44px targets — the 24px
 * icon buttons were the owner's unreachable taps once the row sat near the
 * fold). THE FLOOR IS THE POINTER's, NEVER THE WIDTH's (STYLEGUIDE "A11y
 * floors"): standing under (max-width: 640px) it never fired at 820 touch
 * (the sheet) nor at 1024 touch (the plane), where the verbs hit 24 by 24;
 * it also fired at 640 and below with a MOUSE, where the pointer has no
 * floor. Every mount of the chip takes it: the sheet, the plane, the step.
 * The fullscreen header's verbs (`.att-fs-verb`, the same islands) take it
 * too — on the tip they stood 24 by 24 at every tier. A fine pointer at 640
 * and below now reads the verbs 24 by 24 and the row 32 (the width line's
 * floor gone: the pointer's law) ══ */
@media (pointer: coarse) {
  .att-retry-btn {
    min-height: 44px;
  }
  .att-open {
    width: 44px;
    height: 44px;
  }
  .att-row {
    min-height: 44px;
  }
  .att-main {
    min-height: 44px;
  }
  .att-actions {
    gap: 0;
    align-self: stretch;
  }
  .att-actions :deep(button) {
    min-width: 44px;
    min-height: 44px;
  }
  .att-fs-verb :deep(button) {
    min-width: 44px;
    min-height: 44px;
  }
}

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640): the info column trims ══ */
@media (max-width: 640px) {
  .att-mime {
    max-width: 12ch;
  }
}
</style>
