<script setup lang="ts">
/**
 * DetectorPreviewPanel (openspec add-js-detector-runtime, Zone F): the
 * preview diff view of the authoring GUI. One panel, the preview's every
 * lawful answer, each in product words:
 *
 *   ok                 the figures (tried on / grouped together / split
 *                      apart), the headline, the verdict, the sample groups
 *                      with chips that LINK to the result
 *   nondeterministic   THE 422: the result whose two keys disagree, side
 *                      by side ("this script reads something that changes
 *                      with batch order"), the product guidance ALWAYS
 *   rate-limited      THE 429: the Retry-After countdown, then the retry
 *   failed             any other refusal: what happened + what to do next
 *
 * THE THREE ZERO CAUSES (the UX review's fix round; the wire's
 * errorCount / declinedCount / compileError): a preview where NOTHING got
 * a key is one of three different drafts, and each reads in its own
 * words, none of them green:
 *
 *   compile   the server refused the script and nothing ran; its message
 *             and position are a jump back into the editor (the editor
 *             pins the mark: `locate`)
 *   failed    the script ran and failed on every result; the engine's
 *             sentence is quoted WITHOUT its framing, and the throw
 *             site it named is the same jump back into the editor (the
 *             opus re-check's P2: the raw text read
 *             "detector script error (script_error): … (detector:3:9(15))")
 *   declined  the script answered nothing for every result: a lawful
 *             answer with nothing to compare (neutral, never an error)
 *
 * THE LINT'S VERDICT (`clientProblems`): the saved draft's lint marks say
 * the server would refuse the script. The panel says so BEFORE any
 * preview (the gate's reason, on screen) and after every answer; its verb
 * leads to the marks (`problems`). When the server already refused to
 * compile the same script, its block says it once.
 *
 * THE LAWS: counts are tabular through .tor-nums and toLocaleString;
 * result ids render through TorEntityId (RES-<last7>, the full id in the
 * title); status is never color alone (a verdict is a glyph AND a
 * sentence); no em dash; the 12px floor; no sentence said twice (a
 * number rides the figure OR the sentence, never both).
 */
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import type { DetectorCompileError, DetectorPreview } from '@/api/types'
import { errorLine } from '@/lib/errorText'
import { useSpaceNav } from '@/lib/spaceNav'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import {
  COMPILE_HEADLINE,
  MISMATCH_GUIDANCE,
  MISMATCH_HEADLINE,
  PREVIEW_IDLE_COPY,
  PREVIEW_IDLE_NOTHING_COPY,
  baselineCopy,
  clientProblemsCopy,
  declinedAllCopy,
  failedAllCopy,
  locateLineCopy,
  outcomeCopy,
  previewHeadline,
  previewVerdictCopy,
  previewWindowCopy,
  rateLimitedCopy,
  sampleFlag,
  zeroCause,
} from './detectorCopy'
import { compileMessage, runErrorText } from './jsDetectorLint'
import type { PreviewState } from './detectorPreviewPanel.types'

type SampleItem = DetectorPreview['samples'][number]['items'][number]

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./detectorPreviewPanel.types, where every language tool resolves it */
export type { PreviewState } from './detectorPreviewPanel.types'

const props = withDefaults(
  defineProps<{
    state: PreviewState
    /** the draft changed since this answer (the stale law) */
    stale?: boolean
    /** the vantage project: with it, a sample chip links to its result
     *  (every result route hangs off its testrun, which the wire now
     *  carries); without it, the chip copies */
    project?: string
    /** the lint's problem count on the SAVED draft (0 = clean). The panel
     *  says the server would refuse the script, and Activate waits. */
    clientProblems?: number
    /** there is no draft and nothing typed: the shown code is the active
     *  version (after an activation); the idle line says so */
    nothingToPreview?: boolean
  }>(),
  { stale: false, project: undefined, clientProblems: 0, nothingToPreview: false },
)

const emit = defineEmits<{
  retry: []
  /** lead back into the editor: a position the server named (a compile
   *  refusal's, or the line a running script threw from; the editor owns
   *  the document, so it maps the line and column onto it) */
  locate: [at: Pick<DetectorCompileError, 'line' | 'column'>]
  /** lead to the lint list under the editor */
  problems: []
}>()

const headingId = `dpp-samples-${useId().replace(/[^a-zA-Z0-9-]/g, '')}`
const { projectParams } = useSpaceNav()

/** how many groups show before "Show N more" */
const GROUP_LIMIT = 6
const ITEM_LIMIT = 3
const shown = ref(GROUP_LIMIT)

/** a refusal's one line: the message, then the guidance as its own
 *  sentence (the house join, in script: template whitespace between an
 *  interpolation and a <template> is dropped) */
const failedLine = computed(() => (props.state.kind === 'failed' ? errorLine(props.state, 'The preview did not run.') : ''))

const preview = computed(() => (props.state.kind === 'ok' || props.state.kind === 'nondeterministic' ? props.state.preview : null))
/** the ordered pass is the reading copy: a clean preview's shuffled pass
 * agreed on every key */
const groups = computed(() => (preview.value?.samples ?? []).filter((g) => g.pass === 'ordered'))
const visibleGroups = computed(() => groups.value.slice(0, shown.value))

/** which of the three zero causes this answer is (null: some result got a
 *  key, or nothing was tried) */
const cause = computed(() => {
  const p = preview.value
  return p && props.state.kind === 'ok' ? zeroCause(p) : null
})
/** the keyed results' answer: the figures and the green verdict */
const keyed = computed(() => preview.value !== null && cause.value === null && (preview.value?.n ?? 0) > 0)

/** the compile verdict's reader-facing message (the engine's prose alone) */
const compileText = computed(() => {
  const ce = preview.value?.compileError
  return ce ? `${compileMessage(ce)} (line ${ce.line}, column ${ce.column})` : ''
})

/** the failed verdict's quote: the engine's sentence for the first result
 *  that failed, read (`runErrorText`): without the engine's framing and
 *  stack frame; the throw site, when one was named, is the jump's */
const failure = computed(() => {
  const raw = preview.value?.firstError
  return raw ? runErrorText(raw) : null
})

/** the failed verdict's jump: the throw site the engine named (the same
 *  trip the compile refusal's button makes) */
function locateFailure(): void {
  const at = failure.value?.position
  if (at) emit('locate', { line: at.line, column: at.col })
}

/** the lint's note: while the saved draft has problems and the answer on
 *  screen speaks for it (not stale). Before any preview, and after every
 *  answer, except while a run is in flight and when the server's own
 *  block already refused the same script. */
const showProblems = computed(() => {
  if (props.stale || props.clientProblems <= 0) return false
  if (props.state.kind === 'running') return false
  return cause.value !== 'compile'
})

// ── the 429's countdown ─────────────────────────────────────────────
const remaining = ref(0)
let timer: ReturnType<typeof setInterval> | undefined

function stopCountdown(): void {
  if (timer) clearInterval(timer)
  timer = undefined
}

function startCountdown(seconds: number): void {
  stopCountdown()
  remaining.value = Math.max(0, Math.ceil(seconds))
  timer = setInterval(() => {
    remaining.value = Math.max(0, remaining.value - 1)
    if (remaining.value === 0) stopCountdown()
  }, 1000)
}

watch(
  () => (props.state.kind === 'rate-limited' ? props.state.retryAfter : null),
  (seconds) => {
    if (seconds === null) stopCountdown()
    else startCountdown(seconds)
  },
  { immediate: true },
)

watch(
  () => preview.value,
  () => {
    shown.value = GROUP_LIMIT
  },
)

onBeforeUnmount(stopCountdown)

function itemOverflow(count: number, items: SampleItem[]): number {
  return Math.max(0, count - Math.min(items.length, ITEM_LIMIT))
}

/** where a sample member's chip leads: the result, selected in its
 *  testrun's report (the report's own deep-link law: #<result id>). No
 *  project, or a member without its testrun: undefined (the chip copies). */
function resultTo(item: SampleItem): RouteLocationRaw | undefined {
  if (!props.project || !item.testrunId) return undefined
  return {
    name: 'testrun-report',
    params: { ...projectParams(props.project), testrunId: item.testrunId },
    hash: `#${item.resultId}`,
  }
}
</script>

<template>
  <div
    class="dpp"
    data-testid="detector-preview-panel"
    :data-state="state.kind"
    :data-cause="cause ?? undefined"
  >
    <!-- IDLE: what the preview will do (or why there is nothing to run) -->
    <p
      v-if="state.kind === 'idle'"
      class="dpp-idle"
      data-testid="detector-preview-idle"
    >
      {{ nothingToPreview ? PREVIEW_IDLE_NOTHING_COPY : PREVIEW_IDLE_COPY }}
    </p>

    <p
      v-else-if="state.kind === 'running'"
      class="dpp-idle"
      aria-busy="true"
      data-testid="detector-preview-running"
    >
      Running the preview…
    </p>

    <!-- THE 429: the countdown, then the retry -->
    <div
      v-else-if="state.kind === 'rate-limited'"
      class="dpp-note"
      role="status"
      data-testid="detector-preview-rate-limited"
    >
      <p class="dpp-note-text">
        {{ rateLimitedCopy(state.retryAfter) }}
      </p>
      <button
        type="button"
        class="tor-btn ghost small tor-ring-inset"
        :disabled="remaining > 0"
        data-testid="detector-preview-retry"
        @click="emit('retry')"
      >
        {{ remaining > 0 ? `Retry in ${remaining}s` : 'Retry now' }}
      </button>
    </div>

    <!-- any other refusal: what happened + what to do next -->
    <div
      v-else-if="state.kind === 'failed'"
      class="dpp-note dpp-failed"
      role="alert"
      data-testid="detector-preview-failed"
    >
      <TorIcon
        name="alert"
        :size="14"
      />
      <p class="dpp-note-text">
        {{ failedLine }}
      </p>
    </div>

    <!-- THE ANSWER. THE 422 leads with the two keys: counts would only beg
         the question of which pass they describe. -->
    <template v-else>
      <div
        v-if="state.kind === 'nondeterministic'"
        class="dpp-mismatch"
        role="alert"
        data-testid="detector-preview-mismatch"
      >
        <p class="dpp-verdict bad">
          <TorIcon
            name="alert"
            :size="14"
          />
          <span>{{ MISMATCH_HEADLINE }}</span>
        </p>
        <dl
          v-if="preview?.mismatch"
          class="dpp-pair"
        >
          <div class="dpp-pair-row">
            <dt>Result</dt>
            <dd>
              <TorEntityId
                :id="preview.mismatch.resultId"
                class="tor-hit"
                kind="result"
                :action="resultTo(preview.mismatch) ? 'link' : 'copy'"
                :to="resultTo(preview.mismatch)"
                target="_blank"
                rel="noopener noreferrer"
              />
            </dd>
          </div>
          <div class="dpp-pair-row">
            <dt>Key in the order they failed</dt>
            <dd>
              <code class="tor-mono dpp-key">{{ preview.mismatch.orderedKey }}</code>
            </dd>
          </div>
          <div class="dpp-pair-row">
            <dt>Key when shuffled</dt>
            <dd>
              <code class="tor-mono dpp-key">{{ preview.mismatch.shuffledKey }}</code>
            </dd>
          </div>
        </dl>
        <p class="dpp-guidance">
          {{ MISMATCH_GUIDANCE }}
        </p>
      </div>

      <template v-if="preview && state.kind === 'ok'">
        <!-- THE COMPILE REFUSAL: the server's words and where, a jump back
             into the editor. Nothing ran, so there are no figures. -->
        <div
          v-if="cause === 'compile' && preview.compileError"
          class="dpp-verdict bad"
          role="alert"
          data-testid="detector-preview-verdict"
        >
          <TorIcon
            name="alert"
            :size="14"
          />
          <div class="dpp-verdict-body">
            <p
              class="dpp-verdict-text"
              data-testid="detector-preview-headline"
            >
              {{ COMPILE_HEADLINE }}
            </p>
            <button
              type="button"
              class="dpp-locate tor-ring-inset tor-hit"
              data-testid="detector-preview-compile-locate"
              @click="emit('locate', preview.compileError)"
            >
              <TorIcon
                name="target"
                :size="12"
              />
              <span>{{ compileText }}</span>
            </button>
          </div>
        </div>

        <!-- NOTHING GOT A KEY: failed on every result, or declined every
             one. Never green. The sentence carries the count. -->
        <div
          v-else-if="cause"
          class="dpp-verdict"
          :class="cause === 'declined' ? 'neutral' : 'bad'"
          :role="cause === 'declined' ? 'status' : 'alert'"
          data-testid="detector-preview-verdict"
        >
          <TorIcon
            :name="cause === 'declined' ? 'info' : 'alert'"
            :size="14"
          />
          <div class="dpp-verdict-body">
            <p
              class="dpp-verdict-text"
              data-testid="detector-preview-headline"
            >
              {{ cause === 'declined' ? declinedAllCopy(preview) : failedAllCopy(preview) }}
            </p>
            <pre
              v-if="cause !== 'declined' && failure"
              class="dpp-first-error tor-mono"
              data-testid="detector-preview-first-error"
            >{{ failure.message }}</pre>
            <!-- the throw site the engine named: the same jump back into
                 the editor the compile refusal has (the quote stays the
                 engine's words; the position is said once, here) -->
            <button
              v-if="cause !== 'declined' && failure?.position"
              type="button"
              class="dpp-locate tor-ring-inset tor-hit"
              data-testid="detector-preview-failed-locate"
              @click="locateFailure()"
            >
              <TorIcon
                name="target"
                :size="12"
              />
              <span>{{ locateLineCopy(failure.position.line, failure.position.col) }}</span>
            </button>
          </div>
        </div>

        <!-- SOMETHING GOT A KEY (the figures, what they mean, the verdict),
             or NOTHING WAS TRIED (one sentence, nothing promised) -->
        <template v-else>
          <p
            class="dpp-headline tor-nums"
            data-testid="detector-preview-headline"
          >
            {{ previewHeadline(preview) }}
          </p>
          <template v-if="keyed">
            <p
              class="dpp-verdict good"
              role="status"
              data-testid="detector-preview-verdict"
            >
              <TorIcon
                name="check"
                :size="14"
              />
              <span>{{ previewVerdictCopy(preview) }}</span>
            </p>
            <div
              class="dpp-figures"
              data-testid="detector-preview-figures"
            >
              <div class="dpp-fig">
                <span class="dpp-fig-name">Tried on</span>
                <span class="dpp-fig-num tor-nums">{{ preview.n.toLocaleString() }}</span>
              </div>
              <div
                class="dpp-fig"
                :class="{ quiet: preview.mergeCount === 0 }"
              >
                <span class="dpp-fig-name">Grouped together</span>
                <span class="dpp-fig-num tor-nums">{{ preview.mergeCount.toLocaleString() }}</span>
              </div>
              <div
                v-if="preview.baseline === 'active'"
                class="dpp-fig"
                :class="{ quiet: preview.splitCount === 0 }"
              >
                <span class="dpp-fig-name">Split apart</span>
                <span class="dpp-fig-num tor-nums">{{ preview.splitCount.toLocaleString() }}</span>
              </div>
            </div>
            <p class="dpp-fact">
              {{ baselineCopy(preview) }}
            </p>
            <p class="dpp-fact">
              {{ previewWindowCopy() }}
            </p>
            <p
              v-if="outcomeCopy(preview)"
              class="dpp-fact"
              data-testid="detector-preview-outcome"
            >
              {{ outcomeCopy(preview) }}
            </p>
          </template>
        </template>
      </template>

      <p
        v-if="stale"
        class="dpp-stale"
        data-testid="detector-preview-stale"
      >
        The draft changed since this preview.
      </p>
    </template>

    <!-- THE LINT'S VERDICT on the saved draft: before any preview and
         after every answer (never while a run is in flight). The server
         would refuse this script; the verb leads to the marks -->
    <div
      v-if="showProblems"
      class="dpp-verdict bad dpp-problems"
      data-testid="detector-preview-problems"
    >
      <TorIcon
        name="alert"
        :size="14"
      />
      <div class="dpp-verdict-body">
        <p class="dpp-verdict-text">
          {{ clientProblemsCopy(clientProblems) }}
        </p>
        <button
          type="button"
          class="dpp-locate tor-ring-inset tor-hit"
          data-testid="detector-preview-problems-locate"
          @click="emit('problems')"
        >
          <TorIcon
            name="target"
            :size="12"
          />
          <span>Go to the problems</span>
        </button>
      </div>
    </div>

    <!-- THE SAMPLES: the ordered pass's groups (a clean preview's shuffled
         pass agreed on every key); a chip opens its result in a new tab,
         so the author's editor stays as it is -->
    <section
      v-if="preview && cause === null && visibleGroups.length"
      class="dpp-samples"
      :aria-labelledby="headingId"
    >
      <h4
        :id="headingId"
        class="dpp-sub"
      >
        Sample groups
      </h4>
      <ul class="dpp-groups">
        <li
          v-for="g in visibleGroups"
          :key="g.key"
          class="dpp-group"
          data-testid="detector-preview-group"
        >
          <span
            class="dpp-group-count tor-nums"
            :title="`${g.count.toLocaleString()} results share this key`"
          >{{ g.count.toLocaleString() }}</span>
          <code
            class="dpp-group-key tor-mono"
            :title="g.key"
          >{{ g.key }}</code>
          <span
            v-if="sampleFlag(g)"
            class="dpp-group-flag"
          >{{ sampleFlag(g) }}</span>
          <ul
            v-if="g.items.length"
            class="dpp-items"
          >
            <li
              v-for="item in g.items.slice(0, ITEM_LIMIT)"
              :key="item.resultId"
            >
              <TorEntityId
                :id="item.resultId"
                class="tor-hit"
                kind="result"
                :action="resultTo(item) ? 'link' : 'copy'"
                :to="resultTo(item)"
                target="_blank"
                rel="noopener noreferrer"
              />
            </li>
            <li
              v-if="itemOverflow(g.count, g.items) > 0"
              class="dpp-more tor-nums"
            >
              +{{ itemOverflow(g.count, g.items).toLocaleString() }} more
            </li>
          </ul>
        </li>
      </ul>
      <button
        v-if="groups.length > shown"
        type="button"
        class="tor-btn ghost small tor-ring-inset dpp-more-groups"
        data-testid="detector-preview-more-groups"
        @click="shown += GROUP_LIMIT"
      >
        Show {{ (groups.length - shown).toLocaleString() }} more group{{ groups.length - shown === 1 ? '' : 's' }}
      </button>
    </section>
  </div>
</template>

<style scoped>
.dpp {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.dpp-idle,
.dpp-fact,
.dpp-headline,
.dpp-stale,
.dpp-guidance,
.dpp-note-text,
.dpp-verdict-text {
  margin: 0;
  line-height: var(--tor-lh-body);
}
.dpp-idle,
.dpp-fact,
.dpp-guidance {
  color: var(--color-text-secondary);
}
.dpp-headline {
  font-weight: 500;
}
/* THE FIGURES: the stat anatomy of TorStatusCount (name above at the
   content floor in secondary ink, the count bold and tabular), with no
   disc: merge and split are data, not statuses */
.dpp-figures {
  display: flex;
  gap: var(--tor-space-5);
  flex-wrap: wrap;
}
.dpp-fig {
  display: inline-flex;
  flex-direction: column;
  gap: 4px;
  flex: none;
}
.dpp-fig-name {
  /* THE 12px FLOOR (measured live at 12px; the UX review's pin): the
     content-floor token, never a smaller value */
  font-size: var(--tor-text-min);
  line-height: 1.2;
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.dpp-fig-num {
  font-size: var(--tor-text-md);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.dpp-fig.quiet .dpp-fig-num {
  font-weight: 400;
  color: var(--color-text-secondary);
}
.dpp-stale {
  color: var(--color-text-secondary);
}
/* the verdict: a glyph AND a sentence (status never color alone) */
.dpp-verdict {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-1-5);
  padding: var(--tor-space-1-5) var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.dpp-verdict.good {
  border-color: var(--color-intent-success-border);
}
.dpp-verdict.bad {
  border-color: var(--color-intent-danger-border);
}
.dpp-verdict.neutral {
  border-color: var(--color-border-default);
}
.dpp-verdict :deep(svg) {
  flex: none;
  margin-top: 3px;
}
.dpp-verdict.good :deep(svg) {
  color: var(--color-intent-success-text);
}
.dpp-verdict.bad :deep(svg) {
  color: var(--color-intent-danger-text);
}
.dpp-verdict.neutral :deep(svg) {
  color: var(--color-text-secondary);
}
.dpp-verdict-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1-5);
  min-width: 0;
}
/* a jump back into the editor: the engine's words and where */
.dpp-locate {
  display: inline-flex;
  align-items: baseline;
  gap: var(--tor-space-1-5);
  max-width: 100%;
  padding: 2px var(--tor-space-1-5);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-intent-danger-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  text-align: left;
  overflow-wrap: anywhere;
  cursor: pointer;
}
.dpp-locate:hover {
  background: var(--color-control-bg-hover);
}
.dpp-locate :deep(svg) {
  flex: none;
  align-self: center;
}
/* the script's own error: the engine's words, quoted, in the mono face */
.dpp-first-error {
  margin: 0;
  max-height: 7em;
  overflow: auto;
  padding: var(--tor-space-1-5) var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font-size: var(--tor-text-min);
  line-height: var(--tor-lh-body);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
/* THE 422's PAIR: the two keys, one under the other, in the mono face */
.dpp-mismatch {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dpp-pair {
  margin: 0;
  /* ONE grid for the whole pair: the three values share a left edge (a
     grid per row left each value under a label of its own width) */
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  gap: var(--tor-space-1-5) var(--tor-space-3);
  align-items: baseline;
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
}
.dpp-pair-row {
  display: contents;
}
.dpp-pair-row dt {
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
}
.dpp-pair-row dd {
  margin: 0;
  min-width: 0;
}
.dpp-key {
  display: inline-block;
  max-width: 100%;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  font-size: var(--tor-text-min);
  color: var(--color-text-primary);
}
/* THE 429 and the other refusals: a quiet note with its verb */
.dpp-note {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.dpp-failed {
  flex-direction: row;
  align-items: flex-start;
}
.dpp-failed :deep(svg) {
  flex: none;
  margin-top: 3px;
  color: var(--color-intent-danger-text);
}
/* THE SAMPLES */
.dpp-samples {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1-5);
}
.dpp-sub {
  margin: 0;
  font-size: var(--tor-text-min);
  font-weight: 500;
  color: var(--color-text-secondary);
}
.dpp-groups,
.dpp-items {
  list-style: none;
  margin: 0;
  padding: 0;
}
.dpp-groups {
  display: flex;
  flex-direction: column;
}
.dpp-group {
  display: grid;
  grid-template-columns: auto 1fr auto;
  grid-template-areas:
    'count key flag'
    'items items items';
  gap: 2px var(--tor-space-2);
  align-items: baseline;
  padding: var(--tor-space-1-5) 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.dpp-group-count {
  grid-area: count;
  font-weight: 600;
  color: var(--color-text-primary);
}
.dpp-group-key {
  grid-area: key;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-min);
  color: var(--color-text-primary);
}
.dpp-group-flag {
  grid-area: flag;
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.dpp-items {
  grid-area: items;
  display: flex;
  flex-wrap: wrap;
  gap: 2px var(--tor-space-2);
}
.dpp-items > li {
  display: inline-flex;
}
.dpp-more {
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
}
.dpp-more-groups {
  align-self: flex-start;
}
/* THE FLOOR (openspec fix-touch-floors-settings, R3): a band over "Go to
   line" keeps off the quoted error above it, and "Show more groups" off the
   last group's result links (their band reaches 13px under the line) */
@media (pointer: coarse) {
  .dpp-first-error + .dpp-locate {
    margin-top: var(--tor-space-1-5);
  }
  .dpp-more-groups {
    margin-top: var(--tor-space-3);
  }
}
</style>
