<script setup lang="ts">
/**
 * ReDerivePanel (add-analytics-foundations §4 item 1): the Re-derive
 * control with its dry-run preview — "N runs would move, M would be
 * unassigned" FIRST (the action states its consequence), then a
 * bounded, audited apply. The truncated flag never hides: it means
 * "run again to continue" (the keyset walk stops at the change budget
 * / preview cap; every run makes progress).
 *
 * Manual rows are never touched by the walk (engine law) — the copy
 * says so where it matters.
 *
 * THE PLACEMENT (add-ui-page-anatomy, task 2.A1b; the opus UI review's
 * P1-1): this is the BODY of the control, in the page flow under the
 * tabs where the create form sits (inline, never a modal). The trigger
 * (the "Re-derive" button with aria-expanded) is the view's, in the
 * page header's toolbar: a panel inside the toolbar grew the actions
 * cluster and pushed the title down (the h1 dropped 75px at 1440, and
 * at 390 the panel split the actions row). The view flips `open`.
 */
import { computed, ref, watch } from 'vue'
import type { ReDeriveReport } from '@/api/types'
import { reDeriveApply, reDerivePreview } from './api'
import { errorLine } from '@/lib/errorText'
import { reDeriveAppliedLine, reDeriveLine } from './milestones'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = defineProps<{ project: string; open: boolean }>()
const emit = defineEmits<{ (e: 'applied'): void }>()

const preview = ref<ReDeriveReport | null>(null)
const applied = ref<ReDeriveReport | null>(null)
/** message + guidance through the ONE join (fix-round MUST 1: the
 *  old two-ref hand join is gone) */
const error = ref('')

/** what is in flight: previewing | applying | idle — one knob so the
 *  two buttons never race and the copy names the CURRENT action */
const phase = ref<'idle' | 'previewing' | 'applying'>('idle')
const running = computed(() => phase.value !== 'idle')

/** closing (the view's trigger) resets the walk's state; the component
 *  stays mounted, so an apply in flight still lands and reports */
watch(
  () => props.open,
  (v) => {
    if (v) return
    preview.value = null
    applied.value = null
    error.value = ''
    phase.value = 'idle'
  },
)

function clearError() {
  error.value = ''
}

function notMountedCopy(): string {
  return 'The milestones API is not mounted on this server yet (route gap flagged for the server lane).'
}

async function runPreview() {
  if (running.value) return
  phase.value = 'previewing'
  clearError()
  try {
    preview.value = await reDerivePreview(props.project)
  } catch (err) {
    const e = err as { status?: number }
    error.value = e?.status === 404 ? notMountedCopy() : errorLine(err, 'Preview failed')
  } finally {
    phase.value = 'idle'
  }
}

async function runApply() {
  if (!preview.value || running.value) return
  phase.value = 'applying'
  clearError()
  try {
    applied.value = await reDeriveApply(props.project)
    preview.value = null
    emit('applied')
  } catch (err) {
    const e = err as { status?: number }
    error.value = e?.status === 404 ? notMountedCopy() : errorLine(err, 'Apply failed')
  } finally {
    phase.value = 'idle'
  }
}
</script>

<template>
  <div
    v-if="open"
    id="rederive-body"
    class="panel"
    data-testid="rederive-body"
  >
    <p class="lede">
      Re-runs the source rules over every rule-derived run assignment
      (manual assignments always win and are never touched). Preview
      first: the dry run writes nothing.
    </p>

    <button
      type="button"
      class="tor-btn primary small"
      :disabled="running"
      data-testid="rederive-preview"
      @click="runPreview"
    >
      <TorIcon
        name="play"
        :size="14"
      />
      {{ phase === 'previewing' ? 'Walking…' : 'Run dry-run preview' }}
    </button>

    <!-- the preview: consequences first, then the apply. HIDDEN while
         the apply runs (the stale dry-run line must not read as current
         truth mid-write); the applying note below replaces it -->
    <div
      v-if="preview && phase !== 'applying'"
      class="report"
      data-testid="rederive-preview-result"
    >
      <p class="line">
        {{ reDeriveLine(preview) }}
      </p>
      <dl class="nums tor-nums">
        <div><dt>examined</dt><dd>{{ preview.examined }}</dd></div>
        <div><dt>would move</dt><dd>{{ preview.wouldMove }}</dd></div>
        <div><dt>would unassign</dt><dd>{{ preview.wouldUnassign }}</dd></div>
        <div><dt>cap-held</dt><dd>{{ preview.capped }}</dd></div>
        <div><dt>skipped</dt><dd>{{ preview.skipped }}</dd></div>
        <div><dt>truncated</dt><dd>{{ preview.truncated ? 'yes' : 'no' }}</dd></div>
      </dl>
      <p
        v-if="preview.truncated"
        class="note"
      >
        The walk stopped at its bound with rows remaining: apply, then run
        the preview again until it reports a complete pass.
      </p>
      <button
        type="button"
        class="tor-btn primary small"
        :disabled="running"
        data-testid="rederive-apply"
        @click="runApply"
      >
        <TorIcon
          name="check"
          :size="14"
        />
        Apply (bounded, audited)
      </button>
    </div>

    <!-- the applied outcome -->
    <div
      v-if="applied"
      class="report done"
      data-testid="rederive-apply-result"
    >
      <p class="line">
        Applied: {{ reDeriveAppliedLine(applied) }}
      </p>
      <dl class="nums tor-nums">
        <div><dt>examined</dt><dd>{{ applied.examined }}</dd></div>
        <div><dt>moved</dt><dd>{{ applied.wouldMove }}</dd></div>
        <div><dt>unassigned</dt><dd>{{ applied.wouldUnassign }}</dd></div>
        <div><dt>milestones re-filled</dt><dd>{{ applied.milestonesFilled ?? 0 }}</dd></div>
        <div><dt>truncated</dt><dd>{{ applied.truncated ? 'yes' : 'no' }}</dd></div>
      </dl>
      <p
        v-if="applied.truncated"
        class="note"
      >
        The change budget stopped the walk: run Re-derive again to continue.
      </p>
    </div>

    <!-- in-flight apply: named, and the stale preview is gone -->
    <p
      v-if="phase === 'applying'"
      class="note"
      data-testid="rederive-applying"
    >
      Applying: moving the walked runs now; the audit trail records
      the pass.
    </p>

    <p
      v-if="error"
      class="bad"
      role="alert"
      data-testid="rederive-error"
    >
      {{ error }}
    </p>
  </div>
</template>

<style scoped>
/* in the page flow under the tabs (the create form's own box: the
 * raised surface, the subtle border, the card radius); the body's
 * bottom margin is the gap to the rows below */
.panel {
  margin-block-end: var(--tor-space-3);
  padding: var(--tor-space-3);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  max-width: 64ch;
}
.lede {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.report {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.line {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.nums {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-4);
}
.nums div {
  display: flex;
  gap: 6px;
  align-items: baseline;
}
.nums dt {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.nums dd {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
.note {
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.bad {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-intent-danger-text);
}
</style>
