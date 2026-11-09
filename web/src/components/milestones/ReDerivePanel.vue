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
 */
import { computed, ref } from 'vue'
import type { ReDeriveReport } from '@/api/types'
import { reDeriveApply, reDerivePreview } from './api'
import { reDeriveAppliedLine, reDeriveLine } from './milestones'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{ project: string }>()
const emit = defineEmits<{ (e: 'applied'): void }>()

const open = ref(false)
const preview = ref<ReDeriveReport | null>(null)
const applied = ref<ReDeriveReport | null>(null)
const error = ref('')
const guidance = ref('')

/** what is in flight: previewing | applying | idle — one knob so the
 *  two buttons never race and the copy names the CURRENT action */
const phase = ref<'idle' | 'previewing' | 'applying'>('idle')
const running = computed(() => phase.value !== 'idle')

function toggle() {
  open.value = !open.value
  if (!open.value) {
    preview.value = null
    applied.value = null
    error.value = ''
    guidance.value = ''
    phase.value = 'idle'
  }
}

function clearError() {
  error.value = ''
  guidance.value = ''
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
    const e = err as { message?: string; guidance?: string; status?: number }
    if (e?.status === 404) {
      error.value = notMountedCopy()
    } else {
      error.value = e?.message ?? 'Preview failed'
      guidance.value = e?.guidance ?? ''
    }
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
    const e = err as { message?: string; guidance?: string; status?: number }
    if (e?.status === 404) {
      error.value = notMountedCopy()
    } else {
      error.value = e?.message ?? 'Apply failed'
      guidance.value = e?.guidance ?? ''
    }
  } finally {
    phase.value = 'idle'
  }
}
</script>

<template>
  <div
    class="rederive"
    data-testid="rederive-panel"
  >
    <button
      type="button"
      class="ghost small"
      :aria-expanded="open"
      data-testid="rederive-toggle"
      @click="toggle"
    >
      <TorIcon
        name="refresh"
        :size="13"
      />
      Re-derive
    </button>

    <div
      v-if="open"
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
        class="primary small"
        :disabled="running"
        data-testid="rederive-preview"
        @click="runPreview"
      >
        <TorIcon
          name="play"
          :size="13"
        />
        {{ phase === 'previewing' ? 'Walking…' : 'Run dry-run preview' }}
      </button>

      <!-- the preview: consequences first, then the apply. HIDDEN while
           the apply runs (the stale dry-run line must not read as current
           truth mid-write) — the applying note below replaces it -->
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
          class="primary small"
          :disabled="running"
          data-testid="rederive-apply"
          @click="runApply"
        >
          <TorIcon
            name="check"
            :size="13"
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
        Applying: moving the walked runs now — the audit trail records
        the pass.
      </p>

      <p
        v-if="error"
        class="bad"
        role="alert"
        data-testid="rederive-error"
      >
        {{ error }}<template v-if="guidance">
          {{ guidance }}
        </template>
      </p>
    </div>
  </div>
</template>

<style scoped>
.rederive {
  position: relative;
}
.panel {
  margin-top: var(--tor-space-2);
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
  font-weight: 600;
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
