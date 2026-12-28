<script setup lang="ts">
/**
 * TracebackView (report-UX slice 5): the ONE traceback renderer — title
 * line (the assert/exception message) + the trace body — used everywhere
 * a traceback appears: the overview failure block, the global/test-body
 * error, inline step errors, and compare cells.
 *
 * - SYNTAX highlighting on all bodies (the CodeViewer language-class
 *   path, detection ported from the retired inline machinery) with a
 *   text/syntax TOGGLE.
 * - ASSERT messages render highlighted WITHOUT a toggle (assertOnly).
 * - MAX-HEIGHT clamp (inline variant) + AUTO-SCROLL TO THE END on open —
 *   tracebacks put the actual error at the bottom.
 * - LINE CLIP (block variant, report-v3 item 3): bodies over
 *   TRACE_CLIP_LINES render clipped with an expanding "…" row — long
 *   traces stop dominating the pane; the fullscreen dialog shows all.
 * - WRAP toggle (item 3): pre-wrap on message + trace, aria-pressed with
 *   the pressed state visible on the control.
 * - DOWNLOAD: client-side Blob (the text is already in the doc — no
 *   server roundtrip). No external raw URL API exists today (noted as a
 *   gap for the reports lane if shareable links are wanted).
 * - ACTIONS placement (item 3): with stripActions=false the strip keeps
 *   only wrap + syntax — download/fullscreen move to the HOST's title
 *   (the error-block title in ComposedResultDetail, next to Copy; the
 *   exposed openFullscreen()/download() are the wiring). The inline
 *   variant keeps its in-body controls.
 */
import { computed, nextTick, ref, watch } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { h as ph } from 'preact'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import { IconButton } from '@allurereport/web-components/core'
import LangIcon from './LangIcon.vue'
import TorIcon, { torAllureId } from '@/components/ui/TorIcon.vue'
import { useOverlayRoute } from '@/composables/useOverlayRoute'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'

const props = withDefaults(
  defineProps<{
    /** the assert/exception message — the title line (rendered highlighted) */
    message?: string
    /** the traceback body */
    trace?: string
    /** block = the standalone failure surface (full chrome); inline = step/compare cells (clamped) */
    variant?: 'block' | 'inline'
    /** assert message only: highlighted, NO toggle, no dialog/download */
    assertOnly?: boolean
    /** testid namespace (defaults: traceback-*) */
    testid?: string
    /** keep download + fullscreen in the strip? false = the HOST owns
     *  them (report-v3 item 3: the error-block title renders them next
     *  to Copy; wrap + syntax stay in the strip) */
    stripActions?: boolean
    /** THE FULLSCREEN RUNG'S KEY (S6, §7.8: `?fs=trace:<key>` — the
     *  result id on a result-scoped mount). Without it (inline compare
     *  cells, step rows) there is no fullscreen affordance at all, so
     *  the flag never dangles */
    fsKey?: string
  }>(),
  { message: '', trace: '', variant: 'block', testid: 'traceback', stripActions: true, fsKey: '' },
)

/** the fullscreen rung (S6): `?fs=trace:<key>` through useOverlayRoute —
 *  Back closes it staying on the surface, the dismissal paths drop the
 *  flag, the shared URL reopens it (the artifact grows from the trace
 *  body's rect) */
const overlay = useOverlayRoute()
const fullscreen = computed(
  () => !!props.fsKey && overlay.overlay.value?.kind === 'trace' && overlay.overlay.value.key === props.fsKey,
)

/** report-v3 item 3: the clip. Block-variant bodies over this many LINES
 *  render clipped behind an expanding "…" row (~15: the pane keeps the
 *  error's own frames + the exception line without a wall of text; the
 *  dialog is the see-everything surface). */
const TRACE_CLIP_LINES = 15

const highlight = ref(true)
const expanded = ref(false)
/** item 3: line-wrap mode (pre-wrap + anywhere-breaking on message and
 *  trace, body and dialog alike) — off by default: code scrolls, prose
 *  wraps */
const wrap = ref(false)
/** item 3: the clip expander state (block variant) */
const allLines = ref(false)
const bodyEl = ref<HTMLElement | null>(null)

/** block variant (the overview/global failure): the MESSAGE is the toggle
 *  that reveals the trace (Awesome's TrError interaction — pinned by the
 *  composed spec); no message = the trace stands open */
const bodyShown = computed(() => {
  if (props.variant === 'inline') return true
  return expanded.value || !props.message
})

// --- language detection (ported; covers the real payloads: assert +
// exception shapes across ecosystems) ----------------------------------------
const TRACE_STRUCTURAL: [RegExp, string][] = [
  [/^Traceback \(most recent call last\):/m, 'python'],
  [/^\s+at .* in .*:line \d+/m, 'csharp'],
  [/^Unhandled exception\. .*\.cs:\d+/m, 'csharp'],
]
const TRACE_BY_EXT: [RegExp, string][] = [
  [/\.tsx?:\d+(?::\d+)?/m, 'typescript'],
  [/\.jsx?:\d+(?::\d+)?/m, 'javascript'],
  [/\.py:\d+/m, 'python'],
  [/\.go:\d+/m, 'go'],
  [/\.rs:\d+/m, 'rust'],
  [/\.rb:\d+:in /m, 'ruby'],
  [/\.php\(?\d+\)?:/m, 'php'],
  [/\.cs:line \d+/m, 'csharp'],
  [/\.java:\d+/m, 'java'],
  [/\.(?:c|cc|cpp|h|hpp):\d+/m, 'cplusplus'],
  [/\.kt\b[^\n]*:\d+/m, 'kotlin'],
  [/\.swift:\d+:\d+/m, 'swift'],
  [/\.scala:\d+/m, 'scala'],
  [/\.exs?:\d+/m, 'elixir'],
  [/\.pl line \d+/m, 'perl'],
  [/\.[rR]:\d+/m, 'r'],
  [/\.dart:\d+/m, 'dart'],
]

const lang = computed(() => {
  const t = props.trace ?? ''
  if (!t || /<[a-z!/]/i.test(t)) return '' // markup-ish: plain text only
  for (const [re, l] of [...TRACE_STRUCTURAL, ...TRACE_BY_EXT]) if (re.test(t)) return l
  return ''
})

const traceIslandProps = computed(() => ({
  children: ph(
    'code',
    { class: highlight.value && lang.value ? `language-${lang.value}` : 'language-text' },
    renderedTrace.value,
  ),
}))

/** the DIALOG always shows every line (the clip is a body-surface
 *  affordance; fullscreen IS the expansion) */
const fullTraceIslandProps = computed(() => ({
  children: ph(
    'code',
    { class: highlight.value && lang.value ? `language-${lang.value}` : 'language-text' },
    props.trace ?? '',
  ),
}))

/** item 3: the clipped body — block variants over TRACE_CLIP_LINES show
 *  the first TRACE_CLIP_LINES lines until the "…" row expands them */
const traceLines = computed(() => (props.trace ?? '').split('\n'))
const overClip = computed(
  () => props.variant === 'block' && !props.assertOnly && traceLines.value.length > TRACE_CLIP_LINES,
)
const renderedTrace = computed(() =>
  overClip.value && !allLines.value ? traceLines.value.slice(0, TRACE_CLIP_LINES).join('\n') : (props.trace ?? ''),
)
const hiddenLineCount = computed(() => traceLines.value.length - TRACE_CLIP_LINES)
function toggleAllLines() {
  allLines.value = !allLines.value
  // the scroll contract: the actual error sits at the END — expanding
  // lands the viewport on it, not back on frame 1
  if (allLines.value) void scrollToBottom()
}

/** the download payload: message + trace exactly as rendered */
const downloadText = computed(() => {
  const parts = [props.message, props.trace].filter(Boolean)
  return parts.join('\n\n') + '\n'
})

/** client-side Blob download — the text is already in the doc */
function download() {
  const blob = new Blob([downloadText.value], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  const slug = (props.message ?? 'traceback')
    .split('\n')[0]
    .replace(/[^A-Za-z0-9._-]+/g, '-')
    .slice(0, 60)
    .toLowerCase() || 'traceback'
  a.href = url
  a.download = `${slug}.txt`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

/** AUTO-SCROLL TO THE END: the actual error sits at the bottom of a
 *  traceback — an opened body lands the viewport there, not frame 1 */
async function scrollToBottom(el: HTMLElement | null = bodyEl.value) {
  await nextTick()
  if (el) el.scrollTop = el.scrollHeight
}

watch([fullscreen, expanded], ([fs]) => {
  if (fs) void scrollToBottom()
})

const clamped = computed(() => props.variant === 'inline' && !expanded.value && (props.trace?.length ?? 0) > 0)

/** exposed for tests + the item-3 host wiring: the island buttons carry
 * the real handlers in strip mounts; with stripActions=false the HOST
 * title buttons call these (download itself is Blob + anchor + revoke) */
function openFullscreen() {
  if (props.fsKey) overlay.openOverlay('trace', props.fsKey, bodyEl.value)
}
defineExpose({ download, openFullscreen })
</script>

<template>
  <div
    class="tbv"
    :class="`tbv-${variant}`"
    :data-testid="testid"
  >
    <!-- the title line: the assert/exception kind — always highlighted.
         BLOCK: doubles as the trace toggle (the pinned interaction);
         the chevron rides LEFT (ux-overhaul P2: the toggle glyph
         belongs at the row's reading edge, where every other expand
         affordance in the report lives), rotating open/closed. -->
    <button
      v-if="props.message"
      type="button"
      class="tbv-message tbv-message-btn tor-hit"
      :class="{ 'tbv-wrap': wrap }"
      :aria-expanded="props.trace ? bodyShown : undefined"
      :data-testid="`${testid}-message`"
      @click="props.trace && props.variant === 'block' && ((expanded = !expanded), scrollToBottom())"
    >
      <span
        v-if="props.trace && props.variant === 'block' && !props.assertOnly"
        class="tbv-message-chev"
        :class="{ open: bodyShown }"
        aria-hidden="true"
      ><TorIcon
        name="chevron-right"
        :size="12"
      /></span>
      <PreactIsland
        :comp="CodeViewer"
        :island-props="{ code: props.message }"
      />
      <span
        v-if="props.trace && props.variant === 'block' && !props.assertOnly"
        class="tbv-message-hint"
      >{{ bodyShown ? 'hide trace' : 'show trace' }}</span>
    </button>

    <!-- the body strip: language glyph + label + the actions (the
         established err-trace-head pattern) -->
    <div
      v-if="props.trace && !props.assertOnly"
      class="tbv-strip"
    >
      <LangIcon
        v-if="lang"
        :lang="lang"
        :size="12"
      />
      <span class="tbv-strip-label">Stack trace<template v-if="lang"> · {{ lang }}</template></span>
      <span class="tbv-strip-actions">
        <button
          v-if="props.variant === 'inline' && clamped"
          class="ghost tor-hit"
          type="button"
          :data-testid="`${testid}-more`"
          @click="expanded = true; scrollToBottom()"
        >
          Show more
        </button>
        <!-- item 3: the wrap toggle — aria-pressed carries the state, the
             pressed look tints the control (label + title say which) -->
        <button
          class="ghost tgl tor-hit"
          type="button"
          :aria-pressed="wrap"
          :title="wrap ? 'Line wrap on: click to unwrap' : 'Line wrap off: click to wrap long lines'"
          :data-testid="`${testid}-wrap`"
          @click="wrap = !wrap"
        >
          <TorIcon
            name="text-wrap"
            :size="12"
          />
          <span>Wrap</span>
        </button>
        <span
          :title="highlight ? 'Syntax highlight on: click for plain text' : 'Plain text: click for syntax highlight'"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('code-square'), style: 'ghost', size: 's', iconSize: 's', className: 'tor-hit tbv-hit', isActive: highlight, title: highlight ? 'Syntax highlight on: click for plain text' : 'Plain text: click for syntax highlight', 'aria-label': highlight ? 'Toggle syntax highlighting, currently on' : 'Toggle syntax highlighting, currently off', onClick: () => (highlight = !highlight) }"
          />
        </span>
        <span
          v-if="stripActions"
          title="Download (message + trace)"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('download'), style: 'ghost', size: 's', iconSize: 's', className: 'tor-hit tbv-hit', title: 'Download (message + trace)', 'aria-label': 'Download traceback', onClick: download }"
          />
        </span>
        <span
          v-if="variant === 'block' && stripActions && fsKey"
          title="Open fullscreen"
        >
          <PreactIsland
            :comp="IconButton"
            :island-props="{ icon: torAllureId('fullscreen'), style: 'ghost', size: 's', iconSize: 's', className: 'tor-hit tbv-hit', title: 'Open fullscreen', 'aria-label': 'Open traceback fullscreen', onClick: () => openFullscreen() }"
          />
        </span>
      </span>
    </div>

    <!-- the trace body (block: revealed by the message toggle). The clip
         (item 3): over TRACE_CLIP_LINES the body renders the head + the
         "…" expander row; the dialog shows everything -->
    <div
      v-if="props.trace && bodyShown"
      ref="bodyEl"
      class="tbv-body"
      :class="{ clamped, 'tbv-wrap': wrap }"
      :data-testid="`${testid}-body`"
    >
      <!-- keyed by the rendered content: a clip expand/collapse (or any
           content change) re-mounts the island — CodeViewer's prism pass
           runs on mount and its external DOM mutation defeats preact's
           text diff, so a fresh mount is the honest repaint -->
      <PreactIsland
        :key="renderedTrace"
        :comp="CodeViewer"
        :island-props="traceIslandProps"
      />
      <button
        v-if="overClip"
        type="button"
        class="tbv-clip tor-ring-inset"
        :aria-expanded="allLines"
        :title="allLines ? 'Collapse to the clipped lines' : `Show all ${traceLines.length} lines`"
        :data-testid="`${testid}-clip`"
        @click="toggleAllLines"
      >
        {{ allLines ? 'show less' : `… ${hiddenLineCount} more lines` }}
      </button>
    </div>

    <!-- fullscreen (S6, §7.8 rung 5): a TorFullscreen artifact over the
         `?fs=trace:<key>` rung — Back closes it staying on the surface,
         X/Esc drop the flag, the shared URL reopens it; the body opens
         AT THE END (the error line), per the scroll contract -->
    <TorFullscreen url-key="fs"
      :open="fullscreen"
      title="Traceback"
      @close="overlay.closeOverlay()"
    >
      <template #actions>
        <PreactIsland
          :comp="IconButton"
          :island-props="{ icon: torAllureId('download'), style: 'ghost', size: 's', iconSize: 's', className: 'tor-hit tbv-hit', title: 'Download (message + trace)', 'aria-label': 'Download traceback', onClick: download }"
        />
      </template>
      <div
        class="tbv-full-body"
        :class="{ 'tbv-wrap': wrap }"
        data-testid="traceback-dialog-body"
      >
        <div
          v-if="props.message"
          class="tbv-message"
        >
          <PreactIsland
            :comp="CodeViewer"
            :island-props="{ code: props.message }"
          />
        </div>
        <!-- the DIALOG is the expansion surface: every line, no clip -->
        <PreactIsland
          :comp="CodeViewer"
          :island-props="fullTraceIslandProps"
        />
      </div>
    </TorFullscreen>
  </div>
</template>

<style scoped>
.tbv {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.tbv-message {
  min-width: 0;
}
/* the toggle row: [chevron] [highlighted message] [hint] — chevron at
 * the LEFT reading edge (ux-overhaul P2), hint trails inline */
.tbv-message-btn {
  display: flex;
  align-items: baseline;
  gap: 6px;
  border: 0;
  background: none;
  padding: 0;
  margin: 0;
  text-align: left;
  cursor: pointer;
  width: 100%;
  min-width: 0;
  border-radius: var(--tor-radius-control);
  font: inherit;
  color: inherit;
}
.tbv-message-btn:hover {
  background: color-mix(in oklab, var(--color-bg-primary) 50%, transparent);
}
/* audit S-C2 (fix-audit-cluster-1): the highlighted message island is
 * a FLEX ITEM of the toggle button — flex min-width:auto held it at
 * the longest code line's width (the 390 cells measured scrollWidth
 * 669), overflowing every overflow:visible ancestor. It shrinks to
 * the button's width now; the pre's own overflow:auto (the hosts'
 * slab rules) scrolls the code INSIDE it, per the per-pane law. */
.tbv-message-btn :deep(.preact-island) {
  min-width: 0;
}
.tbv-message-chev {
  flex: none;
  align-self: center;
  display: inline-flex;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.tbv-message-chev.open {
  transform: rotate(90deg);
}
.tbv-message-hint {
  flex: none;
  align-self: center;
  margin-left: auto;
  padding-right: 8px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
@media (prefers-reduced-motion: reduce) {
  .tbv-message-chev {
    transition: none;
  }
}
/* the trace body: block variant grows, inline clamps + scrolls */
.tbv-body {
  min-width: 0;
  overflow: auto;
}
.tbv-body.clamped {
  max-height: 220px;
  -webkit-mask-image: linear-gradient(to bottom, black 82%, transparent 100%);
  mask-image: linear-gradient(to bottom, black 82%, transparent 100%);
}
.tbv-strip {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.tbv-strip-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  flex: 1;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tbv-strip-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: none;
}
/* THE COARSE FLOOR (fix-a11y-floors-and-popovers, design 5, R7 + R8): the
 * parity IconButtons (syntax, download, fullscreen) keep their 24px
 * visual; the hit extension is drawn by the package's OWN <button> — the
 * className rides the island props, so the ::before is the button's hit
 * box (a pseudo on the island's wrapper span would take the tap away
 * from the button). .tor-hit's band is 44 tall and as wide as the
 * control; icon-only square triggers stand 44 WIDE too (R8), so this
 * rule's inset reaches 10px past each side of the 24px box. The strip's
 * actions part by the same 20px under the coarse rule, so neighbours'
 * bands touch and never overlap (a later sibling would otherwise win
 * the overlap). Wrap, a text control, wears the plain .tor-hit. Fine
 * pointers get nothing. */
@media (pointer: coarse) {
  .tbv-strip-actions {
    gap: 20px;
  }
  .tbv-strip-actions :deep(.tbv-hit)::before {
    inset: -10px;
  }
}
.ghost {
  height: 24px;
  padding: 0 10px;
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
/* item 3: the wrap toggle — a LABELED pressed state (aria-pressed + the
 * accent tint) so the control says what it does to the lines right now */
.tgl {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.tgl[aria-pressed='true'] {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
/* item 3: wrap mode — pre-wrap + anywhere-breaking on the code surfaces
 * (message, body, dialog); off = horizontal scroll, the code default */
.tbv-wrap :deep(pre),
.tbv-wrap :deep(code) {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
/* item 3: the "…" expander row — the continuation edge of the clipped
 * slab (dashed hairline, mono, quiet; the whole row is the click) */
.tbv-clip {
  display: block;
  width: 100%;
  border: 0;
  border-top: 1px dashed var(--color-border-subtle);
  background: none;
  padding: 4px 8px;
  margin-top: 2px;
  font: inherit;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-align: center;
  cursor: pointer;
}
.tbv-clip:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
/* the fullscreen body's content (TorFullscreen owns the panel, the
 * header and the ×): the code slab reads on the page surface, opens
 * scrolled to the error line */
.tbv-full-body {
  width: min(860px, 100%);
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
/* fix-touch-floors, lot 2: room for the bands around the strip (the
 * message's above, the trace's first control below), and the "more
 * lines" row, a control, stands 44 tall (R10, X) */
@media (pointer: coarse) {
  .tbv-strip {
    margin-block: var(--tor-space-3);
  }
  .tbv-clip {
    min-height: 44px;
  }
}
</style>
