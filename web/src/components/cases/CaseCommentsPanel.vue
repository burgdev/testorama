<script setup lang="ts">
/**
 * CaseCommentsPanel (add-case-collaboration slice 2.1): the case's
 * comment thread — markdown bodies through the design system's
 * MarkdownPreview island (the same renderer descriptions use), attachment
 * chips (bytes fetched through the API client so Bearer auth travels),
 * the honest deleted placeholder, author-only edit, author-or-maintainer
 * delete, and live SSE append (case.comment.* on the project topic
 * refreshes the thread; the composer's own post refetches anyway, so the
 * SSE lane only matters for OTHER editors' comments).
 *
 * Thread shape: oldest first. Deep threads page newest-first server-side
 * ("load earlier" walks backward).
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, apiBlob, storedKey } from '@/api/client'
import type { CommentAttachment, CommentItem, ListEnvelope } from '@/api/types'
import { ATTACHMENT_IMAGE_MIMES } from '@/lib/attachmentTypes'
import { humanBytes, relTime } from '@/lib/format'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import { PreactIsland } from '@/lib/preactIsland'
import { MarkdownPreview } from '@allurereport/web-components'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const PAGE = 30

const props = defineProps<{
  project: string
  caseId: string
  canWrite: boolean
  canModerate: boolean
  myActor: string
}>()

const toast = useToastStore()
const comments = ref<CommentItem[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref<Error | null>(null)
let seq = 0

/** newest-first page walk; renders oldest-first (thread order) */
async function load(earlier = false) {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    const offset = earlier ? comments.value.length : 0
    const env = await api<ListEnvelope<CommentItem>>(
      `/api/v1/projects/${props.project}/testcases/${props.caseId}/comments`,
      { params: { limit: PAGE, offset, order: 'desc' } },
    )
    if (mySeq !== seq) return
    const page = env.data ?? []
    comments.value = earlier ? [...page.reverse(), ...comments.value] : page.reverse()
    total.value = env.page?.total ?? comments.value.length
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err as Error
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

// the case watcher lives after the per-case transient refs it resets
// (editing/rowBusy/preview) — see the attachments section.
onBeforeUnmount(() => seq++)

const hasEarlier = computed(() => comments.value.length < total.value)
const thread = computed(() => comments.value)

// --- composer ----------------------------------------------------------------
const draft = ref('')
const files = ref<File[]>([])
const posting = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const MAX_FILES = 5
const MAX_FILE_BYTES = 4 << 20

function pickFiles(ev: Event) {
  const input = ev.target as HTMLInputElement
  const picked = [...(input.files ?? [])].filter((f) => f.size <= MAX_FILE_BYTES)
  const rejected = (input.files?.length ?? 0) - picked.length
  if (rejected > 0) toast.error(`${rejected} file${rejected === 1 ? '' : 's'} over 4 MiB skipped (cap: 4 MiB each)`)
  files.value = [...files.value, ...picked].slice(0, MAX_FILES)
  input.value = ''
}

function dropFile(i: number) {
  files.value = files.value.filter((_, idx) => idx !== i)
}

function toB64(b: ArrayBuffer): string {
  let bin = ''
  const bytes = new Uint8Array(b)
  const chunk = 0x8000
  for (let i = 0; i < bytes.length; i += chunk) {
    bin += String.fromCharCode(...bytes.subarray(i, i + chunk))
  }
  return btoa(bin)
}

async function post() {
  const body = draft.value.trim()
  if (!body) {
    toast.error('A comment needs a body')
    return
  }
  if (posting.value) return
  posting.value = true
  try {
    const attachments: { name: string; mime?: string; data: string }[] = []
    for (const f of files.value) {
      attachments.push({
        name: f.name,
        mime: f.type || undefined,
        data: toB64(await f.arrayBuffer()),
      })
    }
    await api(`/api/v1/projects/${props.project}/testcases/${props.caseId}/comments`, {
      method: 'POST',
      body: { body, attachments },
    })
    draft.value = ''
    files.value = []
    await load()
  } catch (err) {
    toast.error(failText('Comment not posted', err))
  } finally {
    posting.value = false
  }
}

// --- per-row actions -----------------------------------------------------------
const editing = ref<string | null>(null)
const editDraft = ref('')
const rowBusy = ref<string | null>(null)

const mayEdit = (c: CommentItem) => props.canWrite && !c.deleted && c.author === props.myActor
const mayDelete = (c: CommentItem) =>
  props.canWrite && !c.deleted && (c.author === props.myActor || props.canModerate)

function startEdit(c: CommentItem) {
  editing.value = c.id
  editDraft.value = c.body
}

async function saveEdit(c: CommentItem) {
  const body = editDraft.value.trim()
  if (!body) {
    toast.error('A comment needs a body')
    return
  }
  if (rowBusy.value) return
  rowBusy.value = c.id
  try {
    await api(`/api/v1/projects/${props.project}/testcases/${props.caseId}/comments/${c.id}`, {
      method: 'PATCH',
      body: { body },
    })
    editing.value = null
    await load()
  } catch (err) {
    toast.error(failText('Comment not saved', err))
  } finally {
    rowBusy.value = null
  }
}

async function remove(c: CommentItem) {
  if (rowBusy.value) return
  rowBusy.value = c.id
  try {
    await api(`/api/v1/projects/${props.project}/testcases/${props.caseId}/comments/${c.id}`, {
      method: 'DELETE',
    })
    toast.success('Comment deleted')
    await load()
  } catch (err) {
    toast.error(failText('Comment not deleted', err))
  } finally {
    rowBusy.value = null
  }
}

// --- attachments: bytes through the API client (Bearer travels); the
// AttachmentChip law (report slice 2; sonnet review fix): NEVER
// window.open a blob URL — a script-bearing SVG opened top-level loads
// in the APP origin, where the served attachment CSP cannot follow the
// blob. Images (svg included) render through <img>, where SVG scripts
// never execute; every other kind downloads via an anchor click. Object
// URLs revoke on change/close/unmount. ---
const opening = ref('')
const previewUrl = ref('')
const previewName = ref('')
const previewAt = ref('') // the comment hosting the open preview
let urlSeq = 0

function isImageMime(a: CommentAttachment): boolean {
  const m = (a.mime ?? '').trim().toLowerCase()
  if (ATTACHMENT_IMAGE_MIMES.has(m)) return true
  // undeclared mime: only well-known image EXTENSIONS inline (the same
  // conservative fallback AttachmentChip uses — inert beats clever)
  if (!m || !/^[a-z0-9.+-]+\/[a-z0-9.+-]+$/i.test(m)) {
    return /\.(png|jpe?g|gif|webp|bmp|svg|tiff?)$/i.test(a.name)
  }
  return false
}

function revokePreview() {
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
  previewUrl.value = ''
  previewName.value = ''
  previewAt.value = ''
}

async function openAttachment(c: CommentItem, a: CommentAttachment) {
  if (opening.value) return
  const my = ++urlSeq
  opening.value = a.hash
  try {
    const blob = await apiBlob(
      `/api/v1/projects/${props.project}/testcases/${props.caseId}/comments/${c.id}/attachments/${encodeURIComponent(a.hash)}`,
    )
    if (my !== urlSeq) return
    if (isImageMime(a)) {
      // <img> context: SVG scripts never execute (the house law)
      revokePreview()
      previewUrl.value = URL.createObjectURL(blob)
      previewName.value = a.name
      previewAt.value = c.id
    } else {
      // download via anchor: no top-level navigation, no window.open
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = a.name || 'attachment'
      anchor.click()
      setTimeout(() => URL.revokeObjectURL(url), 60_000)
    }
  } catch (err) {
    if (my === urlSeq) toast.error(failText('Attachment did not open', err))
  } finally {
    if (my === urlSeq) opening.value = ''
  }
}

// the case switch resets EVERY per-case transient (sonnet review fix):
// comments, the open edit box, a busy row, and any open preview — a
// dangling edit must not leak onto the next case's rows.
watch(
  () => [props.project, props.caseId],
  () => {
    comments.value = []
    editing.value = null
    rowBusy.value = null
    revokePreview()
    void load()
  },
  { immediate: true },
)

// --- live: other editors' comments append without a reload ----------------------
const live = useLiveStore()
let unsub: (() => void) | null = null
let settleTimer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  unsub = live.subscribe(
    {
      topics: [`project.${props.project}`],
      onEvent: (ev) => {
        if (!ev.event.startsWith('case.comment.')) return
        if (ev.data.caseId !== props.caseId) return
        // skip our own just-posted comment (the post already refetched)
        if (ev.event === 'case.comment.created' && ev.data.author === props.myActor && freshlyPosted()) return
        if (settleTimer) clearTimeout(settleTimer)
        settleTimer = setTimeout(() => void load(), 250)
      },
    },
    { apiKey: () => storedKey() },
  )
})

let postedAt = 0
function freshlyPosted(): boolean {
  return Date.now() - postedAt < 4000
}

const postWrapper = async () => {
  postedAt = Date.now()
  await post()
}

onBeforeUnmount(() => {
  unsub?.()
  unsub = null
  if (settleTimer) clearTimeout(settleTimer)
  revokePreview()
})
</script>

<template>
  <section
    class="comments"
    aria-label="Case comments"
    data-testid="case-comments"
  >
    <header class="head">
      <h2 class="card-title">
        Comments <span class="tor-nums">{{ total }}</span>
      </h2>
      <button
        v-if="hasEarlier"
        class="ghost"
        type="button"
        :disabled="loading"
        @click="load(true)"
      >
        load earlier ({{ total - comments.length }} more)
      </button>
    </header>

    <p
      v-if="error"
      class="merror"
    >
      {{ error.message }}
      <button
        class="ghost"
        type="button"
        @click="load()"
      >
        retry
      </button>
    </p>

    <EmptyState
      v-else-if="!thread.length && !loading"
      title="No comments yet"
      :hint="canWrite ? 'Note what you see: flakiness, suspects, fixes in flight.' : 'Editors note what they see: flakiness, suspects, fixes in flight.'"
    />

    <ol
      v-if="thread.length"
      class="thread"
    >
      <li
        v-for="c in thread"
        :key="c.id"
        class="crow"
        :class="{ deleted: c.deleted }"
        :data-comment="c.id"
      >
        <div class="chead">
          <span class="cauthor">{{ c.authorName || c.author }}</span>
          <span class="cwhen tor-nums">{{ relTime(c.createdAt) }}</span>
          <span
            v-if="c.edited"
            class="cbadge"
            :title="c.editedAt ? `edited ${relTime(c.editedAt)}` : 'edited'"
          >edited</span>
          <span class="cspacer" />
          <template v-if="!c.deleted">
            <button
              v-if="mayEdit(c)"
              class="cact"
              type="button"
              title="edit (author only)"
              @click="startEdit(c)"
            >
              <TorIcon
                name="pencil"
                :size="12"
              />
            </button>
            <button
              v-if="mayDelete(c)"
              class="cact"
              type="button"
              title="delete"
              @click="remove(c)"
            >
              <TorIcon
                name="trash"
                :size="12"
              />
            </button>
          </template>
        </div>

        <p
          v-if="c.deleted"
          class="cbody deleted-note"
        >
          deleted{{ c.deletedBy ? ` by ${c.deletedBy}` : '' }}
          <span class="tor-nums">{{ relTime(c.deletedAt ?? c.createdAt) }}</span>
        </p>
        <template v-else-if="editing === c.id">
          <textarea
            v-model="editDraft"
            class="cedit"
            rows="4"
            data-testid="comment-edit-box"
            @keydown.escape.prevent="editing = null"
          />
          <div class="cedit-actions">
            <button
              class="caction primary"
              type="button"
              :disabled="rowBusy === c.id"
              @click="saveEdit(c)"
            >
              save
            </button>
            <button
              class="caction"
              type="button"
              @click="editing = null"
            >
              cancel
            </button>
          </div>
        </template>
        <div
          v-else
          class="cbody"
          data-testid="comment-body"
        >
          <PreactIsland
            :comp="MarkdownPreview"
            :island-props="{ attachment: { text: c.body } }"
          />
        </div>

        <ul
          v-if="!c.deleted && c.attachments.length"
          class="catts"
        >
          <li
            v-for="a in c.attachments"
            :key="a.hash"
          >
            <button
              class="catt"
              type="button"
              :class="{ missing: a.missing, open: opening === a.hash }"
              :disabled="a.missing || opening === a.hash"
              :title="a.missing ? 'the blob is pruned or missing (never fabricated)' : `${a.name} · ${humanBytes(a.size)}`"
              @click="openAttachment(c, a)"
            >
              <TorIcon
                name="image"
                :size="12"
              />
              {{ a.name }}
              <span class="tor-nums">{{ humanBytes(a.size) }}</span>
              <span
                v-if="a.missing"
                class="catt-miss"
              >missing</span>
            </button>
          </li>
        </ul>

        <!-- inline preview (the AttachmentChip law): images render in the
             <img> context — SVG scripts never execute; no top-level blob
             navigation, ever -->
        <div
          v-if="previewUrl && previewAt === c.id"
          class="catt-preview"
          data-testid="comment-attachment-preview"
        >
          <div class="catt-preview-head">
            <span class="tor-mono catt-preview-name">{{ previewName }}</span>
            <button
              class="catt-close"
              type="button"
              @click="revokePreview"
            >
              close
            </button>
          </div>
          <img
            :src="previewUrl"
            :alt="previewName"
            class="catt-img"
          >
        </div>
      </li>
    </ol>

    <form
      v-if="canWrite"
      class="composer"
      data-testid="comment-composer"
      @submit.prevent="postWrapper"
    >
      <textarea
        v-model="draft"
        class="cinput"
        rows="3"
        placeholder="write a note (markdown, screenshots welcome)"
        aria-label="New comment (markdown)"
        data-testid="comment-input"
        @keydown.ctrl.enter.prevent="postWrapper"
      />
      <div
        v-if="files.length"
        class="cfiles"
      >
        <span
          v-for="(f, i) in files"
          :key="f.name + i"
          class="cfile"
        >
          {{ f.name }} <span class="tor-nums">{{ humanBytes(f.size) }}</span>
          <button
            class="cfile-x"
            type="button"
            title="drop attachment"
            @click="dropFile(i)"
          >
            <TorIcon
              name="x"
              :size="11"
            />
          </button>
        </span>
      </div>
      <div class="composer-row">
        <button
          class="caction"
          type="button"
          :disabled="files.length >= 5"
          @click="fileInput?.click()"
        >
          attach ({{ files.length }}/5)
        </button>
        <input
          ref="fileInput"
          type="file"
          multiple
          class="sr-only tor-sr"
          accept="image/*,text/*,.log,.json,.txt,.har"
          @change="pickFiles"
        >
        <span class="cspacer" />
        <span class="chint">Ctrl+Enter posts</span>
        <button
          class="caction primary"
          type="submit"
          :disabled="posting"
          data-testid="comment-post"
        >
          {{ posting ? 'posting…' : 'comment' }}
        </button>
      </div>
    </form>
    <p
      v-else
      class="mnote"
    >
      Viewers are read-only here; editors and above comment.
    </p>
  </section>
</template>

<style scoped>
.comments {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--tor-space-3);
}
.card-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.thread {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.crow {
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.crow + .crow {
  margin-top: var(--tor-space-2);
}
.crow.deleted {
  background: var(--color-bg-canvas);
}
.chead {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.cauthor {
  font-weight: 500;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.cwhen {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.cbadge {
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.cspacer {
  flex: 1;
}
.cact {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  padding: 3px;
  border-radius: var(--tor-radius-control);
}
.cact:hover:not(:disabled),
.cact:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.cbody {
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.cbody :deep(p) {
  margin: 0 0 0.4em;
}
.cbody :deep(p:last-child) {
  margin-bottom: 0;
}
.deleted-note {
  color: var(--color-text-muted);
  font-style: italic;
}
.catts {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.catt {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.catt:hover:not(:disabled),
.catt:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.catt:disabled {
  cursor: default;
  opacity: 0.7;
}
.catt .tor-nums {
  color: var(--color-text-muted);
}
.catt-miss {
  /* ux-overhaul intent law: 'missing' is an error mark (the attachment
   * is absent), not a test-result status — intent danger, never a status
   * hue (E fix round, review minor #2) */
  color: var(--color-intent-danger-text);
  font-weight: 500;
}
/* inline preview (the AttachmentChip law): images only, <img> context */
.catt-preview {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  padding: var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.catt-preview-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.catt-preview-name {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.catt-close {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-link-text);
  text-decoration: underline;
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  padding: 2px 4px;
}
.catt-img {
  max-width: 100%;
  max-height: 420px;
  object-fit: contain;
  align-self: center;
  border-radius: var(--tor-radius-control);
}
.composer {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.cinput,
.cedit {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  resize: vertical;
}
.cinput:focus-visible,
.cedit:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.cedit {
  margin-top: var(--tor-space-1);
}
.cedit-actions,
.composer-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.caction {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.caction:hover:not(:disabled),
.caction:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.caction.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.caction:disabled {
  opacity: 0.5;
  cursor: default;
}
.cfiles {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.cfile {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.cfile .tor-nums {
  color: var(--color-text-muted);
}
.cfile-x {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  display: inline-flex;
  padding: 1px;
}
.cfile-x:hover {
  /* destructive-action hover: intent danger (E fix round, review minor #2) */
  color: var(--color-intent-danger-text);
}
.chint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.mnote,
.merror {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.merror {
  color: var(--color-intent-danger-text);
}
.ghost {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-link-text);
  text-decoration: underline;
  cursor: pointer;
  font: inherit;
  font-size: inherit;
}
.ghost:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
