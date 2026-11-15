<script setup lang="ts">
/**
 * TextCompare (openspec add-report-v3, C1 — specs/compare "text:
 * TextCompare (jsdiff, unified/side-by-side, chars/words/lines)"):
 * the text-diff view, REBUILDING the vendored Awesome report's
 * TestResultDiff anatomy (internal `ic` component, vendored app
 * bundle — the anatomy was extracted from the shipped source):
 *
 *   toolbar  "View mode: [Unified | Side by Side]"
 *            "Compare by: [chars | words | lines]"
 *            defaults: unified + lines (their useState seeds)
 *   columns  side-by-side = the base PLAIN on the left, the tinted
 *            chunk stream on the right ("expected" | chunked "actual")
 *
 * Divergences, all noted per the parity law (custom only for what
 * Allure lacks, or honest fixes):
 *   - vocabulary: Base/Current instead of Expected/Actual (the
 *     compare page's sides; the same relabel ImageCompare's i18n does)
 *   - unified: we render the interleaved chunk stream (context +
 *     removed + added, the standard unified read); the bundle prepends
 *     the whole plain base above the chunks — same tinting semantics,
 *     but it doubles every byte of a large log for no information
 *   - jsdiff: the SAME library family the Awesome app bundles (their
 *     rc map = diffChars/diffWords/diffLines); we import the package
 *     directly (diff@9, BSD-3 — the add-security-gates-noted addition)
 *
 * The chunk stream renders through the package's CodeViewer (pre +
 * prism) exactly like their implementation; tinting uses our status
 * tokens (removed = failed subtle, added = passed subtle) with a
 * leading +/- glyph so color is never the only signal.
 */
import { computed, ref } from 'vue'
import { h as ph } from 'preact'
import type { Change } from 'diff'
import { diffChars, diffLines, diffWords } from 'diff'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import { PreactIsland } from '@/lib/preactIsland'
const props = withDefaults(
  defineProps<{
    base: string
    current: string
    testid?: string
  }>(),
  { testid: 'text-compare' },
)

type ViewMode = 'unified' | 'side-by-side'
type CompareBy = 'chars' | 'words' | 'lines'

/** Allure's TestResultDiff defaults: unified view, line granularity */
const viewMode = ref<ViewMode>('unified')
const compareBy = ref<CompareBy>('lines')

/** the rc map from the vendored bundle, verbatim semantics: chars →
 *  diffChars, words → diffWords, lines → diffLines. Dispatched through
 *  a switch so each call resolves its own concrete overload (a union
 *  of the three signatures does not type-check). */
function runDiff(by: CompareBy, a: string, b: string): Change[] {
  switch (by) {
    case 'chars':
      return diffChars(a, b)
    case 'words':
      return diffWords(a, b)
    case 'lines':
      return diffLines(a, b)
  }
}

const chunks = computed<Change[]>(() => runDiff(compareBy.value, props.base, props.current))
const changedCount = computed(() => chunks.value.filter((c) => c.added || c.removed).length)
const identical = computed(() => props.base === props.current)

/** the tinted chunk stream as preact children (CodeViewer hosts raw
 *  children — the same shape the Awesome app passes) */
const chunkChildren = computed(() =>
  chunks.value.map((c, i) =>
    ph('div', { key: i, class: ['tc-chunk', c.added ? 'tc-added' : '', c.removed ? 'tc-removed' : ''].filter(Boolean).join(' ') }, (c.added ? '+ ' : c.removed ? '- ' : '  ') + c.value),
  ),
)

/** the plain base column (their `code` prop usage) */
const baseIslandProps = computed(() => ({ children: ph('code', { class: 'language-text' }, props.base) }))
const streamIslandProps = computed(() => ({ children: chunkChildren.value }))
</script>

<template>
  <div
    class="tc"
    :data-testid="testid"
  >
    <div class="tc-toolbar">
      <div class="tc-group">
        <span class="tc-group-label">View mode</span>
        <div
          class="tc-seg"
          role="group"
          aria-label="Diff view mode"
        >
          <button
            v-for="m in ['unified', 'side-by-side'] as const"
            :key="m"
            type="button"
            class="tc-seg-btn"
            :aria-pressed="viewMode === m"
            :data-testid="`${testid}-mode-${m}`"
            @click="viewMode = m"
          >
            {{ m === 'unified' ? 'Unified' : 'Side by side' }}
          </button>
        </div>
      </div>
      <div class="tc-group">
        <span class="tc-group-label">Compare by</span>
        <div
          class="tc-seg"
          role="group"
          aria-label="Diff granularity"
        >
          <button
            v-for="g in ['chars', 'words', 'lines'] as const"
            :key="g"
            type="button"
            class="tc-seg-btn"
            :aria-pressed="compareBy === g"
            :data-testid="`${testid}-by-${g}`"
            @click="compareBy = g"
          >
            {{ g }}
          </button>
        </div>
      </div>
      <span
        v-if="identical"
        class="tc-same"
      >= identical</span>
      <span
        v-else-if="changedCount"
        class="tc-changed tor-nums"
      >{{ changedCount }} changed part{{ changedCount === 1 ? '' : 's' }}</span>
    </div>

    <!-- side-by-side: base plain | the tinted chunk stream (the anatomy) -->
    <div
      v-if="viewMode === 'side-by-side'"
      class="tc-cols"
    >
      <div class="tc-col">
        <p class="tc-col-label">
          Base
        </p>
        <PreactIsland
          class="tc-code"
          :comp="CodeViewer"
          :island-props="baseIslandProps"
        />
      </div>
      <div class="tc-col">
        <p class="tc-col-label">
          Current
        </p>
        <PreactIsland
          class="tc-code"
          :comp="CodeViewer"
          :island-props="streamIslandProps"
        />
      </div>
    </div>

    <!-- unified: the interleaved stream (context + removed + added) -->
    <PreactIsland
      v-else
      class="tc-code tc-unified"
      :comp="CodeViewer"
      :island-props="streamIslandProps"
    />
  </div>
</template>

<style scoped>
.tc {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-3);
}
.tc-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-3);
}
.tc-group {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.tc-group-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.tc-seg {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.tc-seg-btn {
  border: 0;
  background: none;
  padding: 2px 10px;
  min-height: 24px;
  font-family: inherit;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.tc-seg-btn + .tc-seg-btn {
  border-left: 1px solid var(--color-border-default);
}
.tc-seg-btn:hover {
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
}
.tc-seg-btn[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 600;
}
.tc-seg-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* sameness is a muted text mark (never green — that hue is a status) */
.tc-same {
  margin-left: auto;
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
.tc-changed {
  margin-left: auto;
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-pill);
  padding: 1px 8px;
}
.tc-cols {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--tor-space-2);
  min-width: 0;
}
.tc-col {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.tc-col + .tc-col {
  padding-left: var(--tor-space-2);
  border-left: 1px solid var(--color-border-subtle);
}
.tc-col-label {
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}
.tc-code {
  min-width: 0;
}
</style>

<!-- UNscoped on purpose: the chunk rows render inside the preact
     island subtree, which Vue's scoped attributes never reach. Class
     names are tc--namespaced so the global reach stays harmless. -->
<style>
.tc-chunk {
  white-space: pre-wrap;
  word-break: break-word;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  line-height: 1.5;
  padding: 0 4px;
  border-radius: var(--tor-radius-control);
}
.tc-chunk.tc-added {
  background: var(--color-status-passed-bg-subtle);
}
.tc-chunk.tc-removed {
  background: var(--color-status-failed-bg-subtle);
}
</style>
