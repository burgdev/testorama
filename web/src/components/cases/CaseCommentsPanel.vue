<script setup lang="ts">
/**
 * CaseCommentsPanel (openspec fix-case-view task 2): the REDESIGNED
 * comment surface — GitLab-style one-level THREADS (root + replies),
 * the markdown foundation's editor (write/preview, paste/drop image
 * refs uploaded WITH the comment, 5x4MiB cap) and renderer (GFM +
 * ULID autolinks + the URL shortener), the honest deleted placeholder
 * (replies stay under it), collapse per thread, live SSE append.
 *
 * Paging: the server pages ROOTS (order=desc newest-first for the
 * walk); every reply of a paged root rides with it — "load earlier"
 * advances the root offset. PATCH-edit rewrites the body only (no
 * attachment adds — the editor's attach plane is off in edit mode).
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, storedKey } from '@/api/client'
import type { CommentAttachment, CommentItem, ListEnvelope } from '@/api/types'
import { humanBytes, relTime } from '@/lib/format'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import TorMarkdown from '@/components/markdown/TorMarkdown.vue'
import TorMarkdownEditor from '@/components/markdown/TorMarkdownEditor.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorSection from '@/components/ui/TorSection.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const PAGE = 30

const props = defineProps<{
  project: string
  caseId: string
  canWrite: boolean
  canModerate: boolean
  myActor: string
}>()

const toast = useToastStore()
const rows = ref<CommentItem[]>([])
const total = ref(0)
const totalRoots = ref(0)
const loading = ref(false)
const error = ref<Error | null>(null)
let seq = 0

/** newest-first ROOT pages (replies ride); renders oldest-first */
async function load(earlier = false) {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    const offset = earlier ? rootCount.value : 0
    const env = await api<
      ListEnvelope<CommentItem> & { page?: { total?: number; roots?: number } }
    >(
      `/api/v1/projects/${props.project}/testcases/${props.caseId}/comments`,
      { params: { limit: PAGE, offset, order: 'desc' } },
    )
    if (mySeq !== seq) return
    const page = env.data ?? []
    rows.value = earlier ? [...page.reverse(), ...rows.value] : page.reverse()
    total.value = env.page?.total ?? rows.value.length
    totalRoots.value = env.page?.roots ?? rows.value.filter((r) => !r.parentId).length
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err as Error
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

const rootCount = computed(() => rows.value.filter((r) => !r.parentId).length)
const hasEarlier = computed(() => rootCount.value < totalRoots.value)

interface Thread {
  root: CommentItem
  replies: CommentItem[]
}

/** the thread model: roots in feed order, replies under their root. A
 *  reply whose root is missing from the page (server contract says it
 *  rides, but honesty first) renders as its own root-level row. */
const threads = computed<Thread[]>(() => {
  const roots: CommentItem[] = []
  const byParent = new Map<string, CommentItem[]>()
  for (const c of rows.value) {
    if (c.parentId) {
      const list = byParent.get(c.parentId) ?? []
      list.push(c)
      byParent.set(c.parentId, list)
    } else {
      roots.push(c)
    }
  }
  return roots.map((root) => ({ root, replies: byParent.get(root.id) ?? [] }))
})

// --- the root composer -----------------------------------------------------

const rootBody = defineModel<string>({ default: '' })
const rootFiles = defineModel<File[]>('files', { default: () => [] })
const posting = ref(false)
let postedAt = 0

async function post(body: string, files: File[], parentId: string): Promise<boolean> {
  const text = body.trim()
  if (!text) {
    toast.error('A comment needs a body')
    return false
  }
  if (posting.value) return false
  posting.value = true
  try {
    const attachments: { name: string; mime?: string; data: string }[] = []
    for (const f of files) {
      attachments.push({
        name: f.name,
        mime: f.type || undefined,
        data: toB64(await f.arrayBuffer()),
      })
    }
    await api(`/api/v1/projects/${props.project}/testcases/${props.caseId}/comments`, {
      method: 'POST',
      body: { body: text, parentId: parentId || undefined, attachments },
    })
    postedAt = Date.now()
    return true
  } catch (err) {
    toast.error(failText('Comment not posted', err))
    return false
  } finally {
    posting.value = false
  }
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

async function postRoot() {
  if (await post(rootBody.value, rootFiles.value, '')) {
    rootBody.value = ''
    rootFiles.value = []
    await load()
  }
}

// --- replies ----------------------------------------------------------------

const replyOpen = ref<string | null>(null)
const replyBody = ref('')
const replyFiles = ref<File[]>([])

function toggleReply(rootId: string) {
  if (replyOpen.value === rootId) {
    replyOpen.value = null
  } else {
    replyOpen.value = rootId
    replyBody.value = ''
    replyFiles.value = []
  }
}

async function postReply(rootId: string) {
  if (await post(replyBody.value, replyFiles.value, rootId)) {
    replyOpen.value = null
    await load()
  }
}

// --- collapse -----------------------------------------------------------------

const collapsed = ref<Set<string>>(new Set())
function toggleCollapse(id: string) {
  const next = new Set(collapsed.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  collapsed.value = next
}

// --- edit / delete -----------------------------------------------------------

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

/** attachments the body does not reference inline still render as chips */
function chipAttachments(c: CommentItem): CommentAttachment[] {
  return c.attachments.filter((a) => !c.body.includes(`attachment:${a.name}`))
}

// --- the case switch resets every per-case transient --------------------------

watch(
  () => [props.project, props.caseId],
  () => {
    rows.value = []
    editing.value = null
    replyOpen.value = null
    rowBusy.value = null
    collapsed.value = new Set()
    void load()
  },
  { immediate: true },
)
onBeforeUnmount(() => seq++)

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
        if (ev.event === 'case.comment.created' && ev.data.author === props.myActor && freshlyPosted()) return
        if (settleTimer) clearTimeout(settleTimer)
        settleTimer = setTimeout(() => void load(), 250)
      },
    },
    { apiKey: () => storedKey() },
  )
})

function freshlyPosted(): boolean {
  return Date.now() - postedAt < 4000
}

onBeforeUnmount(() => {
  unsub?.()
  unsub = null
  if (settleTimer) clearTimeout(settleTimer)
})
</script>

<template>
  <!-- THE SECTION on TorSection (add-ui-page-anatomy task 3.A2, D7):
       one heading case, the thread count as the muted badge after the
       label, the "load earlier" pager as the aside action; plain (a
       thread under its heading, no unit to frame) -->
  <TorSection
    class="comments"
    title="Comments"
    :count="total"
    data-testid="case-comments"
  >
    <template #aside>
      <button
        v-if="hasEarlier"
        class="ghost tor-hit"
        type="button"
        :disabled="loading"
        data-testid="comments-load-earlier"
        @click="load(true)"
      >
        Load earlier ({{ totalRoots - rootCount }} more)
      </button>
    </template>

    <p
      v-if="error"
      class="merror"
    >
      {{ error.message }}
      <button
        class="ghost tor-hit"
        type="button"
        @click="load()"
      >
        Retry
      </button>
    </p>

    <!-- the root composer: GitLab's top placement -->
    <TorMarkdownEditor
      v-if="canWrite"
      v-model="rootBody"
      v-model:files="rootFiles"
      :project="project"
      placeholder="write a note (markdown, screenshots welcome; RUN-… and DFC-… tokens link)"
      label="New comment"
      testid="comment-composer"
      @submit="postRoot"
    >
      <template #actions>
        <button
          class="caction primary tor-hit"
          type="button"
          :disabled="posting || !rootBody.trim()"
          data-testid="comment-post"
          @click="postRoot"
        >
          {{ posting ? 'Posting…' : 'Comment' }}
        </button>
      </template>
    </TorMarkdownEditor>
    <p
      v-else
      class="mnote"
    >
      Viewers are read-only here; editors and above comment.
    </p>

    <TorEmptyState
      v-if="!threads.length && !loading && !error"
      title="No comments yet"
      :hint="canWrite ? 'Note what you see: flakiness, suspects, fixes in flight.' : 'Editors note what they see: flakiness, suspects, fixes in flight.'"
    />

    <ol
      v-if="threads.length"
      class="feed"
    >
      <li
        v-for="t in threads"
        :key="t.root.id"
        class="thread"
        :data-thread="t.root.id"
      >
        <!-- the root row -->
        <article
          class="crow root"
          :class="{ deleted: t.root.deleted }"
          :data-comment="t.root.id"
        >
          <button
            v-if="t.replies.length"
            class="chev tor-hit-square"
            type="button"
            :aria-expanded="!collapsed.has(t.root.id)"
            :aria-label="collapsed.has(t.root.id) ? `Expand ${t.replies.length} replies` : `Collapse ${t.replies.length} replies`"
            :data-testid="`thread-collapse-${t.root.id}`"
            @click="toggleCollapse(t.root.id)"
          >
            <TorIcon
              name="chevron-down"
              :size="14"
              :class="{ folded: collapsed.has(t.root.id) }"
            />
          </button>
          <div class="cbody-col">
            <div class="chead">
              <span class="cauthor">{{ t.root.authorName || t.root.author }}</span>
              <span class="cwhen tor-nums">{{ relTime(t.root.createdAt) }}</span>
              <span
                v-if="t.root.edited"
                class="cbadge"
                :title="t.root.editedAt ? `edited ${relTime(t.root.editedAt)}` : 'edited'"
              >edited</span>
              <span class="cspacer" />
              <template v-if="!t.root.deleted">
                <button
                  v-if="mayEdit(t.root)"
                  class="cact tor-hit"
                  type="button"
                  title="edit (author only)"
                  @click="startEdit(t.root)"
                >
                  <TorIcon
                    name="pencil"
                    :size="12"
                  />
                </button>
                <button
                  v-if="mayDelete(t.root)"
                  class="cact tor-hit"
                  type="button"
                  title="delete"
                  @click="remove(t.root)"
                >
                  <TorIcon
                    name="trash"
                    :size="12"
                  />
                </button>
              </template>
            </div>

            <p
              v-if="t.root.deleted"
              class="cbody deleted-note"
            >
              deleted{{ t.root.deletedBy ? ` by ${t.root.deletedBy}` : '' }}
              <span class="tor-nums">{{ relTime(t.root.deletedAt ?? t.root.createdAt) }}</span>
            </p>
            <TorMarkdownEditor
              v-else-if="editing === t.root.id"
              v-model="editDraft"
              :project="project"
              :can-attach="false"
              label="Edit comment"
              :rows="4"
              testid="comment-edit"
              @submit="saveEdit(t.root)"
            >
              <template #actions>
                <button
                  class="caction primary tor-hit"
                  type="button"
                  :disabled="rowBusy === t.root.id"
                  data-testid="comment-edit-save"
                  @click="saveEdit(t.root)"
                >
                  Save
                </button>
                <button
                  class="caction tor-hit"
                  type="button"
                  @click="editing = null"
                >
                  Cancel
                </button>
              </template>
            </TorMarkdownEditor>
            <TorMarkdown
              v-else
              class="cbody"
              :body="t.root.body"
              :project="project"
              :case-id="caseId"
              :comment-id="t.root.id"
              :attachments="t.root.attachments"
            />

            <!-- attachments the body does not inline render as chips -->
            <div
              v-if="!t.root.deleted && chipAttachments(t.root).length"
              class="catts"
            >
              <span
                v-for="a in chipAttachments(t.root)"
                :key="a.hash"
                class="catt"
                :class="{ missing: a.missing }"
                :title="a.missing ? 'the blob is pruned or missing (never fabricated)' : `${a.name} · ${humanBytes(a.size)}`"
              >{{ a.name }} <span
                v-if="a.missing"
                class="catt-miss"
              >missing</span></span>
            </div>

            <button
              v-if="canWrite && !t.root.deleted && replyOpen !== t.root.id && !collapsed.has(t.root.id)"
              class="reply-btn tor-hit"
              type="button"
              :data-testid="`thread-reply-${t.root.id}`"
              @click="toggleReply(t.root.id)"
            >
              <TorIcon
                name="reply"
                :size="12"
              />
              Reply
            </button>

            <!-- the reply composer, open on this root -->
            <TorMarkdownEditor
              v-if="canWrite && replyOpen === t.root.id"
              v-model="replyBody"
              v-model:files="replyFiles"
              :project="project"
              placeholder="reply in this thread"
              :label="`Reply to ${t.root.authorName || t.root.author}`"
              :rows="3"
              :testid="`reply-editor-${t.root.id}`"
              @submit="postReply(t.root.id)"
            >
              <template #actions>
                <button
                  class="caction primary tor-hit"
                  type="button"
                  :disabled="posting || !replyBody.trim()"
                  :data-testid="`reply-post-${t.root.id}`"
                  @click="postReply(t.root.id)"
                >
                  Reply
                </button>
                <button
                  class="caction tor-hit"
                  type="button"
                  @click="replyOpen = null"
                >
                  Cancel
                </button>
              </template>
            </TorMarkdownEditor>
          </div>
        </article>

        <!-- the replies: one nesting level, indented under the root -->
        <ol
          v-if="t.replies.length && !collapsed.has(t.root.id)"
          class="replies"
        >
          <li
            v-for="r in t.replies"
            :key="r.id"
          >
            <article
              class="crow reply"
              :class="{ deleted: r.deleted }"
              :data-comment="r.id"
            >
              <div class="chead">
                <span class="cauthor">{{ r.authorName || r.author }}</span>
                <span class="cwhen tor-nums">{{ relTime(r.createdAt) }}</span>
                <span
                  v-if="r.edited"
                  class="cbadge"
                >edited</span>
                <span class="cspacer" />
                <template v-if="!r.deleted">
                  <button
                    v-if="mayEdit(r)"
                    class="cact tor-hit"
                    type="button"
                    title="edit (author only)"
                    @click="startEdit(r)"
                  >
                    <TorIcon
                      name="pencil"
                      :size="12"
                    />
                  </button>
                  <button
                    v-if="mayDelete(r)"
                    class="cact tor-hit"
                    type="button"
                    title="delete"
                    @click="remove(r)"
                  >
                    <TorIcon
                      name="trash"
                      :size="12"
                    />
                  </button>
                </template>
              </div>
              <p
                v-if="r.deleted"
                class="cbody deleted-note"
              >
                deleted{{ r.deletedBy ? ` by ${r.deletedBy}` : '' }}
                <span class="tor-nums">{{ relTime(r.deletedAt ?? r.createdAt) }}</span>
              </p>
              <TorMarkdownEditor
                v-else-if="editing === r.id"
                v-model="editDraft"
                :project="project"
                :can-attach="false"
                label="Edit reply"
                :rows="3"
                testid="comment-edit"
                @submit="saveEdit(r)"
              >
                <template #actions>
                  <button
                    class="caction primary tor-hit"
                    type="button"
                    :disabled="rowBusy === r.id"
                    data-testid="comment-edit-save"
                    @click="saveEdit(r)"
                  >
                    Save
                  </button>
                  <button
                    class="caction tor-hit"
                    type="button"
                    @click="editing = null"
                  >
                    Cancel
                  </button>
                </template>
              </TorMarkdownEditor>
              <TorMarkdown
                v-else
                class="cbody"
                :body="r.body"
                :project="project"
                :case-id="caseId"
                :comment-id="r.id"
                :attachments="r.attachments"
              />
              <div
                v-if="!r.deleted && chipAttachments(r).length"
                class="catts"
              >
                <span
                  v-for="a in chipAttachments(r)"
                  :key="a.hash"
                  class="catt"
                  :class="{ missing: a.missing }"
                  :title="a.missing ? 'the blob is pruned or missing' : `${a.name} · ${humanBytes(a.size)}`"
                >{{ a.name }}</span>
              </div>
            </article>
          </li>
        </ol>

        <!-- the collapsed summary line -->
        <button
          v-if="t.replies.length && collapsed.has(t.root.id)"
          class="collapsed-line tor-hit"
          type="button"
          @click="toggleCollapse(t.root.id)"
        >
          <TorIcon
            name="chevron-right"
            :size="12"
          />
          {{ t.replies.length }} repl{{ t.replies.length === 1 ? 'y' : 'ies' }} folded
        </button>
      </li>
    </ol>
  </TorSection>
</template>

<style scoped>
.comments {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.feed {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
/* THE THREAD LAW (fix-mobile-defects-comments, the owner's report:
 * a reply rendered as a SIDE-BY-SIDE column, clipped at the viewport
 * edge): the thread is a COLUMN — the root row first, the replies
 * indented BELOW it (one level, the GitLab nesting), full-width at
 * every tier. Never a flex-row beside the root. */
.thread {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.chev {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  flex: none;
  border-radius: var(--tor-radius-control);
}
.chev:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
:deep(.chev .folded) {
  transform: rotate(-90deg);
}
.cbody-col {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.crow {
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
/* the root row carries the collapse chevron BESIDE its content (the
 * GitLab rail read — the landed column stack put it above the head);
 * replies and edit cards keep the plain column */
.crow.root {
  flex-direction: row;
  align-items: flex-start;
  gap: 2px;
}
.crow.deleted {
  background: var(--color-bg-canvas);
}
.replies {
  list-style: none;
  margin: 0;
  /* the one nesting level reads as the thread's rail — a border +
     inset, never a colored side-stripe (the ban); the inset rides
     under the root's chevron column (28px + the card's side padding)
     so the rail and the toggle read as one spine at every width */
  margin-left: 28px;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  border-left: 1px solid var(--color-border-subtle);
  padding-left: var(--tor-space-3);
}
.collapsed-line {
  appearance: none;
  border: 0;
  background: none;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin: 0 0 0 28px;
  padding: 2px 6px;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
  border-radius: var(--tor-radius-control);
}
.collapsed-line:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.chead {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.cauthor {
  font-weight: 500;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  /* a long name yields before the timestamp does (the owner's
   * report: the timestamp wrapped mid-phrase) */
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cwhen {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  /* "2h ago" is one phrase: it never breaks across lines */
  white-space: nowrap;
  flex: none;
}
.cbadge {
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
  flex: none;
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
  flex: none;
}
.cact:hover:not(:disabled),
.cact:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.cbody {
  font-size: var(--tor-text-sm);
}
.deleted-note {
  color: var(--color-text-muted);
  font-style: italic;
}
.reply-btn {
  appearance: none;
  border: 0;
  background: none;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px 2px 4px;
  align-self: flex-start;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
  border-radius: var(--tor-radius-control);
}
.reply-btn:hover,
.reply-btn:focus-visible {
  color: var(--color-link-text);
  background: var(--color-control-bg-hover);
}
.catts {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.catt {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 24px;
  padding: 0 10px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
}
.catt.missing {
  opacity: 0.75;
}
.catt-miss {
  color: var(--color-intent-danger-text);
  font-weight: 500;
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
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the two icons sit side by side: each stands 44 wide under its band */
  .cact {
    min-width: 44px;
    justify-content: center;
  }
}
</style>
