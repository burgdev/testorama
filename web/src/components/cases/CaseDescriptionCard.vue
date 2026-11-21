<script setup lang="ts">
/**
 * CaseDescriptionCard (openspec add-case-descriptions-versions, task 2):
 * the case's description block — markdown synced from the last result
 * until a manual edit pins it, rendered through the SHARED foundation
 * (TorMarkdown / TorMarkdownEditor, fix-case-view): this IS the
 * Testorama-authored surface; the renderer rule forbids a second one.
 *
 *   display   TorMarkdown over the raw stored body (safe by
 *             construction; ULID autolinks resolve through the batch
 *             resolver)
 *   edit      TorMarkdownEditor (write/preview), no attachment lane —
 *             the description plane carries text only, so the composer
 *             hides the attach affordances; the byte cap mirrors the
 *             server's 64 KiB law with an honest pre-submit note
 *   pin       the manual edit PINS (later results stop overwriting);
 *             "reset to latest" un-pins and re-syncs — destructive to
 *             the manual text, so it takes the house inline confirm
 *   labels    the use_case-promoted chips (kind asc, value asc) ride
 *             the card header — the curated set, never the churny
 *             result-level flood
 *
 * SSE: case.description.updated for THIS case refreshes the block —
 * unless a local edit is in flight (a collaborator's save never
 * clobbers the open editor).
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, ApiError, storedKey } from '@/api/client'
import type { CaseDescription, CaseRevision } from '@/api/types'
import { absTime, shortDate } from '@/lib/format'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import TorIcon from '@/components/TorIcon.vue'
import TorMarkdown from '@/components/markdown/TorMarkdown.vue'
import TorMarkdownEditor from '@/components/markdown/TorMarkdownEditor.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'

/** the stored-description byte cap (mirrors model.MaxCaseDescriptionBytes:
 *  64 KiB; the server rejects past it with a 400 — the client guard
 *  says the same before the trip) */
const MAX_CASE_DESCRIPTION_BYTES = 64 << 10

const props = defineProps<{
  project: string
  caseId: string
  /** comments:write standing (the editor bundle — the same gate as the
   *  comment composer; the server enforces it regardless) */
  canWrite: boolean
}>()

const emit = defineEmits<{ changed: [] }>()

const toast = useToastStore()
const desc = ref<CaseDescription | null>(null)
const loading = ref(false)
const error = ref('')
/** 404 = the route (or the case) is not there: the card renders
 * NOTHING — an absent surface, never an error wall on the case page
 * (the seam's interim state while the description routes land; once
 * wired, a 404 here means the case itself is gone, and the page's own
 * error state owns that story) */
const absent = ref(false)
let seq = 0

async function load() {
  const mySeq = ++seq
  loading.value = true
  error.value = ''
  try {
    const env = await api<{ data?: CaseDescription }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/description`,
    )
    if (mySeq !== seq) return
    desc.value = env.data ?? null
    absent.value = false
  } catch (err) {
    if (mySeq !== seq) return
    if (err instanceof ApiError && err.status === 404) {
      absent.value = true
      desc.value = null
    } else {
      error.value = failText('The description did not load', err)
    }
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(() => [props.project, props.caseId], () => { desc.value = null; void load() }, { immediate: true })
onBeforeUnmount(() => seq++)

// ── display state ─────────────────────────────────────────────────────────

const pinned = computed(() => desc.value?.pinned ?? false)
const body = computed(() => desc.value?.description ?? '')
const labels = computed(() => desc.value?.labels ?? [])
/** the synced line's quiet date (the DESIGN.md short date — the ledger
 * line grammar; the full time rides the title) */
const sourceLine = computed(() => {
  if (!desc.value || pinned.value) return ''
  if (!desc.value.sourceAt) return 'synced from the latest result'
  return `synced from the latest result · ${shortDate(desc.value.sourceAt)}`
})
const sourceTitle = computed(() => {
  if (!desc.value?.sourceAt) return "The description follows the case's newest result until someone edits it here"
  return `From the case's newest result (${absTime(desc.value.sourceAt)})`
})

// ── edit mode ─────────────────────────────────────────────────────────────

const editing = ref(false)
const draft = ref('')
const saving = ref(false)
const editorEl = ref<HTMLElement | null>(null)
const editTrigger = ref<HTMLButtonElement | null>(null)

function startEdit() {
  draft.value = body.value
  editing.value = true
  void nextTick(() => editorEl.value?.querySelector('textarea')?.focus())
}
function cancelEdit() {
  editing.value = false
  void nextTick(() => editTrigger.value?.focus())
}

/** the byte-length law counts BYTES (the server cap), not UTF-16 code
 *  units — TextEncoder measures what the wire carries */
const draftBytes = computed(() => new TextEncoder().encode(draft.value).length)
const overCap = computed(() => draftBytes.value > MAX_CASE_DESCRIPTION_BYTES)
const dirty = computed(() => editing.value && draft.value !== body.value)

async function save() {
  if (!editing.value || saving.value) return
  if (overCap.value) {
    toast.error(`The description exceeds ${MAX_CASE_DESCRIPTION_BYTES >> 10} KiB: shorten it before saving`)
    return
  }
  saving.value = true
  try {
    const env = await api<{ data?: CaseRevision }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/description`,
      { method: 'PUT', body: { description: draft.value } },
    )
    const rev = env.data
    editing.value = false
    toast.success(
      rev?.number
        ? `Description saved · revision ${rev.number}${rev?.tag ? ` · tagged ${rev.tag}` : ''} (pinned: later results will not overwrite it)`
        : 'Description saved (pinned: later results will not overwrite it)',
    )
    await load()
    emit('changed')
  } catch (err) {
    toast.error(failText('The description was not saved', err))
  } finally {
    saving.value = false
  }
}

// ── reset to latest (the un-pin) ──────────────────────────────────────────

const confirmReset = ref(false)
const resetTrigger = ref<HTMLButtonElement | null>(null)
const resetting = ref(false)

function cancelReset() {
  confirmReset.value = false
  void nextTick(() => resetTrigger.value?.focus())
}

async function resetToLatest() {
  resetting.value = true
  try {
    await api(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/description/reset`,
      { method: 'POST' },
    )
    confirmReset.value = false
    toast.success('Description reset: it follows the latest result again')
    await load()
    emit('changed')
  } catch (err) {
    toast.error(failText('The reset failed', err))
  } finally {
    resetting.value = false
  }
}

// ── live: another writer's save refreshes the block ──────────────────────

const live = useLiveStore()
let unsub: (() => void) | null = null
let settleTimer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  unsub = live.subscribe(
    {
      topics: [`project.${props.project}`],
      onEvent: (ev) => {
        if (ev.event !== 'case.description.updated') return
        if (ev.data.caseId !== props.caseId) return
        if (editing.value) return // never clobber an open editor
        if (settleTimer) clearTimeout(settleTimer)
        settleTimer = setTimeout(() => void load(), 250)
      },
    },
    { apiKey: () => storedKey() },
  )
})
onBeforeUnmount(() => {
  unsub?.()
  unsub = null
  if (settleTimer) clearTimeout(settleTimer)
})
</script>

<template>
  <section
    v-if="!absent"
    class="desc"
    aria-label="Case description"
    data-testid="case-description"
  >
    <header class="dhead">
      <div class="dhead-main">
        <h2 class="card-title">
          Description
          <span
            v-if="desc?.revisionCount"
            class="revcount tor-nums"
            :title="`${desc.revisionCount} manual revision${desc.revisionCount === 1 ? '' : 's'} (Activity tab)`"
          >{{ desc.revisionCount }}</span>
        </h2>
        <!-- the pin state: synced (quiet) vs pinned (the manual chip) -->
        <p
          v-if="pinned"
          class="dstate pinned"
          data-testid="case-description-pinned"
        >
          <TorIcon
            name="pin"
            :size="12"
          />
          manual edit · later results do not overwrite
        </p>
        <p
          v-else-if="sourceLine"
          class="dstate"
          :title="sourceTitle"
          data-testid="case-description-synced"
        >
          {{ sourceLine }}
        </p>
        <p
          v-else-if="error"
          class="dstate bad"
          role="alert"
          data-testid="case-description-error"
        >
          {{ error }}
          <button
            class="linkbtn"
            type="button"
            @click="load()"
          >
            retry
          </button>
        </p>
      </div>
      <div
        v-if="canWrite && !editing && !error"
        class="dactions"
      >
        <button
          ref="editTrigger"
          class="action"
          type="button"
          data-testid="case-description-edit"
          @click="startEdit"
        >
          <TorIcon
            name="pencil"
            :size="13"
          />
          Edit
        </button>
        <button
          v-if="pinned && !confirmReset"
          ref="resetTrigger"
          class="action quiet"
          type="button"
          title="Un-pin: the description follows the case's newest result again"
          data-testid="case-description-reset"
          @click="confirmReset = true"
        >
          <TorIcon
            name="refresh"
            :size="13"
          />
          Reset to latest
        </button>
      </div>
    </header>

    <!-- the reset confirm sits in place (the house T2 inline confirm) -->
    <ConsequenceStrip
      v-if="confirmReset"
      class="dconfirm"
      label="Reset the description to the latest result"
      copy="The manual text is replaced by the case's newest result description (empty when that result carries none) and the case follows results again. The manual revision stays in the Activity history."
      verb="Reset to latest"
      :busy="resetting"
      testid="case-description-reset-confirm"
      verb-testid="case-description-reset-confirm-verb"
      @confirm="resetToLatest()"
      @cancel="cancelReset()"
    />

    <!-- the promoted label chips: only the use_case-curated kinds -->
    <ul
      v-if="labels.length"
      class="labels"
      aria-label="Case labels"
      data-testid="case-labels"
    >
      <li
        v-for="l in labels"
        :key="`${l.name}:${l.value}`"
        class="lchip"
        :title="`${l.name}: ${l.value}`"
        :data-kind="l.name"
      >
        <span class="lkind tor-mono">{{ l.name }}</span>
        <span class="lval">{{ l.value }}</span>
      </li>
    </ul>

    <!-- the body: the shared renderer, never a second one -->
    <div
      v-if="editing"
      ref="editorEl"
      class="editor"
      data-testid="case-description-editor"
    >
      <TorMarkdownEditor
        v-model="draft"
        :project="project"
        :can-attach="false"
        :rows="12"
        label="Case description"
        testid="case-description-md"
        placeholder="What this test case covers, how to run it, what to watch (markdown)"
        @submit="save()"
      >
        <template #actions>
          <button
            class="action quiet"
            type="button"
            :disabled="saving"
            data-testid="case-description-cancel"
            @click="cancelEdit()"
          >
            Cancel
          </button>
          <button
            class="action primary"
            type="button"
            :disabled="saving || overCap || !dirty"
            data-testid="case-description-save"
            @click="save()"
          >
            {{ saving ? 'Saving…' : 'Save' }}
          </button>
        </template>
      </TorMarkdownEditor>
      <p
        v-if="overCap"
        class="capnote"
        role="alert"
        data-testid="case-description-cap"
      >
        {{ (draftBytes >> 10) }} KiB exceeds the {{ MAX_CASE_DESCRIPTION_BYTES >> 10 }} KiB cap: the server will refuse it. Shorten the description.
      </p>
    </div>
    <template v-else-if="body.trim()">
      <TorMarkdown
        :body="body"
        :project="project"
        class="dbody"
      />
    </template>
    <p
      v-else-if="!error && !loading && desc"
      class="dempty"
      data-testid="case-description-empty"
    >
      No description yet<span v-if="!pinned">: the case's newest result carries none</span>.
    </p>
    <LoadingSkeleton
      v-else-if="loading && !desc"
      :rows="3"
    />
  </section>
</template>

<script lang="ts">
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
export default { name: 'CaseDescriptionCard', components: { LoadingSkeleton } }
</script>

<style scoped>
.desc {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  box-shadow: var(--tor-shadow-sm);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dhead {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.dhead-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.card-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  display: flex;
  align-items: baseline;
  gap: 6px;
}
/* the manual-revision count riding the title (the quiet-ledger grammar) */
.revcount {
  font-size: var(--tor-text-2xs);
  font-weight: 400;
  text-transform: none;
  letter-spacing: 0;
  color: var(--color-text-muted);
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-pill);
  line-height: 14px;
}
.dstate {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
/* pinned is a STATE WORTH SEEING: the accent-subtle chip, not loud */
.dstate.pinned {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  padding: 1px 8px;
  width: fit-content;
}
.dstate.bad {
  color: var(--color-intent-danger-text);
}
.dstate.bad .linkbtn,
.linkbtn {
  border: 0;
  background: none;
  padding: 0;
  color: var(--color-link-text);
  text-decoration: underline;
  font: inherit;
  font-size: inherit;
  cursor: pointer;
}
.linkbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dactions {
  display: flex;
  gap: var(--tor-space-2);
}
.action {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.action:hover:not(:disabled),
.action:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.action:disabled {
  opacity: 0.5;
  cursor: default;
}
.action.quiet {
  border-color: transparent;
  background: none;
}
.action.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.action:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dconfirm {
  max-width: 72ch;
}
/* the promoted label chips: quiet kind: value pairs (status colors are
 * reserved for status — labels never wear them) */
.labels {
  list-style: none;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 0;
  padding: 0;
}
.lchip {
  display: inline-flex;
  align-items: baseline;
  gap: 5px;
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  font-size: var(--tor-text-2xs);
  line-height: 18px;
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.lkind {
  color: var(--color-text-muted);
  text-transform: lowercase;
}
.lval {
  color: var(--color-text-secondary);
  font-weight: 500;
}
.dbody {
  margin-top: var(--tor-space-1);
}
.dempty {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.editor {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.capnote {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
</style>
