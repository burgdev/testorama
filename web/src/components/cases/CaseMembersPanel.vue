<script setup lang="ts">
/**
 * CaseMembersPanel (add-case-collaboration slice 2.1/2.2): the
 * responsibility surface of one case — owner (exactly one, optional),
 * reviewers and watchers. "Assign me" is the one-click self-assign; role
 * changes and removals ride PUT/DELETE members; a second owner refuses
 * server-side (409 with guidance) and the toast carries that guidance
 * verbatim. The empty state stays empty: no owner is a legal state.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api, storedKey } from '@/api/client'
import type { CaseMemberItem, CaseMemberRole } from '@/api/types'
import { relTime } from '@/lib/format'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = defineProps<{
  project: string
  caseId: string
  canWrite: boolean
  myUserId: string
}>()
const emit = defineEmits<{ changed: [] }>()

const toast = useToastStore()
const members = ref<CaseMemberItem[]>([])
const loading = ref(false)
const error = ref<Error | null>(null)
const busy = ref(false)
let seq = 0

async function load() {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    const env = await api<{ data: CaseMemberItem[] }>(
      `/api/v1/projects/${props.project}/testcases/${props.caseId}/members`,
    )
    if (mySeq !== seq) return
    members.value = env.data ?? []
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err as Error
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(() => [props.project, props.caseId], () => void load(), { immediate: true })
onBeforeUnmount(() => seq++)

// --- derived rows ---------------------------------------------------------
const owner = computed(() => members.value.find((m) => m.role === 'owner') ?? null)
const others = computed(() => members.value.filter((m) => m.role !== 'owner'))

const iAmOwner = computed(() => !!owner.value && owner.value.userId === props.myUserId)
const canAssignMe = computed(() => props.canWrite && !!props.myUserId && !iAmOwner.value)

/** the role select's OPTIONS are menu items: sentence case (the copy
 *  law, STYLEGUIDE "Sentence case for every label, button, heading, tab,
 *  menu item"); the values stay the API's words, and a member's role
 *  shown as a fact in the row stays the lowercase word */
const ROLE_OPTIONS = [
  { label: 'Reviewer', value: 'reviewer' },
  { label: 'Watcher', value: 'watcher' },
  { label: 'Owner', value: 'owner' },
]

// --- actions --------------------------------------------------------------
async function assignMe() {
  await putMember(props.myUserId, 'owner', 'You are now the owner')
}

async function putMember(userId: string, role: CaseMemberRole, okMsg: string) {
  if (!userId || busy.value) return
  busy.value = true
  try {
    await api(
      `/api/v1/projects/${props.project}/testcases/${props.caseId}/members/${encodeURIComponent(userId)}`,
      {
        method: 'PUT',
        body: { role },
      },
    )
    toast.success(okMsg)
    await load()
    emit('changed')
  } catch (err) {
    toast.error(failText('Membership not saved', err))
  } finally {
    busy.value = false
  }
}

function roleLabel(role: string): string {
  return role === 'owner' ? 'the owner' : `a ${role}`
}

async function removeMember(m: CaseMemberItem) {
  if (busy.value) return
  busy.value = true
  try {
    await api(
      `/api/v1/projects/${props.project}/testcases/${props.caseId}/members/${encodeURIComponent(m.userId)}`,
      {
        method: 'DELETE',
      },
    )
    toast.success(`${m.displayName || m.userId} removed`)
    await load()
    emit('changed')
  } catch (err) {
    toast.error(failText('Member not removed', err))
  } finally {
    busy.value = false
  }
}

// --- add-member form --------------------------------------------------------
const addId = ref('')
const addRole = ref<CaseMemberRole>('reviewer')

async function addMember() {
  const id = addId.value.trim()
  if (!id) {
    toast.error('Enter a user id')
    return
  }
  await putMember(id, addRole.value, `${id} is now ${roleLabel(addRole.value)}`)
  addId.value = ''
}

// --- live: membership changes anywhere refresh the panel --------------------
const live = useLiveStore()
let unsub: (() => void) | null = null
let settleTimer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  unsub = live.subscribe(
    {
      topics: [`project.${props.project}`],
      onEvent: (ev) => {
        if (!ev.event.startsWith('case.member.')) return
        if (ev.data.caseId !== props.caseId) return
        // a burst (demote + re-own) settles into ONE refetch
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
    class="members"
    aria-label="Case members"
    data-testid="case-members"
  >
    <div class="owner-row">
      <!-- the muted caps form is the licensed .tor-eyebrow (design 3,
           L32: no hand copy of it in A2's reach) -->
      <span class="tor-eyebrow owner-label">Owner</span>
      <template v-if="owner">
        <span
          class="owner-name"
          :title="`owner since ${relTime(owner.addedAt)}`"
        >{{ owner.displayName || owner.userId }}</span>
        <span
          v-if="owner.login"
          class="owner-login tor-mono"
        >{{ owner.login }}</span>
      </template>
      <span
        v-else
        class="owner-empty"
      >no owner</span>
      <button
        v-if="canAssignMe"
        class="assign-me tor-hit"
        type="button"
        data-testid="assign-me"
        :disabled="busy"
        @click="assignMe"
      >
        <TorIcon
          name="user"
          :size="14"
        />
        Assign me
      </button>
    </div>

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

    <ul
      v-else-if="others.length"
      class="mlist"
    >
      <li
        v-for="m in others"
        :key="m.userId"
        class="mrow"
        :data-member="m.userId"
      >
        <span class="mname">{{ m.displayName || m.userId }}<span
          v-if="m.login"
          class="mlogin tor-mono"
        >&nbsp;{{ m.login }}</span></span>
        <NSelect
          v-if="canWrite"
          class="mrole"
          size="tiny"
          :value="m.role"
          :options="ROLE_OPTIONS"
          :disabled="busy"
          :aria-label="`role of ${m.displayName || m.userId}`"
          data-testid="case-member-role"
          @update:value="(v: string) => putMember(m.userId, v as CaseMemberRole, `${m.displayName || m.userId} is now ${roleLabel(v)}`)"
        />
        <span
          v-else
          class="mrole-static"
        >{{ m.role }}</span>
        <button
          v-if="canWrite"
          class="mremove tor-hit"
          type="button"
          :disabled="busy"
          :title="`remove ${m.displayName || m.userId}`"
          @click="removeMember(m)"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </li>
    </ul>
    <p
      v-else-if="!loading"
      class="mnote"
    >
      No reviewers or watchers yet.
    </p>

    <form
      v-if="canWrite"
      class="madd"
      data-testid="member-add-form"
      @submit.prevent="addMember"
    >
      <input
        v-model="addId"
        type="text"
        class="minput tor-mono"
        placeholder="User id"
        aria-label="User id"
      >
      <NSelect
        class="mrole"
        size="small"
        :value="addRole"
        :options="ROLE_OPTIONS.filter((o) => o.value !== 'owner' || !owner)"
        aria-label="role"
        @update:value="(v: string) => (addRole = v as CaseMemberRole)"
      />
      <button
        class="madd-btn tor-hit"
        type="submit"
        :disabled="busy"
      >
        Add member
      </button>
    </form>
  </section>
</template>

<style scoped>
.members {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.owner-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.owner-label {
  margin-right: var(--tor-space-1);
}
.owner-name {
  font-weight: 500;
  color: var(--color-text-primary);
}
.owner-login {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.owner-empty {
  color: var(--color-text-muted);
  font-style: italic;
}
.assign-me {
  display: inline-flex;
  align-items: center;
  gap: 5px;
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
.assign-me:hover:not(:disabled),
.assign-me:focus-visible {
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
  background: var(--color-accent-bg-subtle);
}
.assign-me:disabled {
  opacity: 0.5;
  cursor: default;
}
.mlist {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.mrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 5px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.mrow:last-child {
  border-bottom: 0;
}
.mname {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.mlogin {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.mrole {
  width: 108px;
  flex: none;
}
.mrole-static {
  display: inline-flex;
  align-items: center;
  padding: 0 8px;
  height: 26px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.mremove {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  padding: 2px;
  border-radius: var(--tor-radius-control);
}
.mremove:hover:not(:disabled),
.mremove:focus-visible {
  /* destructive-action hover: intent danger (E fix round, review minor #2) */
  color: var(--color-intent-danger-text);
  background: var(--color-control-bg-hover);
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
  color: inherit;
  text-decoration: underline;
  cursor: pointer;
  font: inherit;
  font-size: inherit;
}
.madd {
  display: flex;
  gap: var(--tor-space-2);
  align-items: center;
  flex-wrap: wrap;
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
.minput {
  flex: 1;
  min-width: 160px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
}
.madd-btn {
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
.madd-btn:hover:not(:disabled),
.madd-btn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.madd-btn:disabled {
  opacity: 0.5;
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* one floor and more from row to row: the role select's and the cross's
   * bands end inside their own row */
  .mrow {
    padding-block: var(--tor-space-3);
  }
  .mremove {
    min-width: 44px;
    justify-content: center;
  }
}
</style>
