<script setup lang="ts">
/**
 * NotificationsSection (M6): own subscriptions (the self plane — the
 * principal IS the resource) + the channel-plugin registry. Each rule:
 * which event, to which channel, optionally filtered by project + a
 * predicate over the event payload, digest-batched, quiet-hours-gated.
 * The admin plane (/notifications) is the M3-members surface — not here.
 *
 * Below 1024 the table is ROWS (openspec fix-touch-floors-settings, lot 4,
 * R1, R2: 601 px wide in a 390 phone, and 601 in 428 at 820): `tor-tbl-rows
 * tor-tbl-rows-early` wears base.css's shared rule, the event on
 * a first line, each other column on a line with its word, the verbs last. The roles
 * are WRITTEN here (table, rowgroup, row, columnheader, cell): a changed
 * display can drop them, and the head row is hidden from the eye alone.
 * Each cell says which it is (`tor-cell-name`, `tor-cell-fact` with its
 * column's word in `data-word`, `tor-cell-verbs`: two verbs, a last line
 * of their own). The verbs carry the floor (R3): the band on Mute, the
 * band and 44 wide on Delete, the band on Subscribe; the verbs' line has
 * the room the shared rule gives it. From 1024 the table follows its own
 * room too (openspec fix-settings-small-defects, R4, R6): the section's
 * body names the container `tbl-room` (613 px wide in 452 at 1024), and
 * base.css's third block draws the same rows while it has less than 664 px.
 */
import { nextTick, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'
import TorSection from '@/components/ui/TorSection.vue'
import { NSelect } from 'naive-ui'
import type { DigestMode, NotificationChannel, NotificationEventType, NotificationSubscription } from '@/api/types'

const toast = useToastStore()

const subs = ref<NotificationSubscription[]>([])
const channels = ref<NotificationChannel[]>([])
const loading = ref(true)
const loadError = ref('')

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [list, ch] = await Promise.all([
      api<{ data?: NotificationSubscription[] }>('/api/v1/me/notifications'),
      api<{ data?: NotificationChannel[] }>('/api/v1/me/notifications/channels'),
    ])
    subs.value = list.data ?? []
    channels.value = ch.data ?? []
  } catch (err) {
    // ux-overhaul F1: message + guidance through the shared helper
    loadError.value = failText('Notifications did not load', err)
  } finally {
    loading.value = false
  }
}
onMounted(load)

// --- create form ---
const showForm = ref(false)
const fEvent = ref<NotificationEventType>('testrun.finished')
const fChannel = ref('')
const fProject = ref('')
const fRecipient = ref('')
const fPredicate = ref('')
const fDigest = ref<DigestMode>('immediate')
const creating = ref(false)

const EVENT_TYPES: NotificationEventType[] = [
  'testrun.finished', 'defect.created', 'defect.updated',
  'defect.state_changed', 'schedule.failed', 'gate.outcome',
  'case.comment.created', 'case.comment.edited', 'case.comment.deleted', '*',
]
const DIGESTS: DigestMode[] = ['immediate', 'per-run', 'daily']

async function create() {
  if (!fChannel.value) {
    toast.error('Pick a channel')
    return
  }
  creating.value = true
  try {
    const body: Record<string, unknown> = {
      eventType: fEvent.value,
      channel: fChannel.value,
      projectId: fProject.value.trim(),
      recipient: fRecipient.value.trim(),
      predicate: fPredicate.value.trim(),
      digest: fDigest.value,
    }
    const res = await api<{ data?: NotificationSubscription }>('/api/v1/me/notifications', { method: 'POST', body })
    if (res.data) subs.value.unshift(res.data)
    showForm.value = false
    toast.success('Subscription created')
  } catch (err) {
    toast.error(failText('Subscription not created', err))
  } finally {
    creating.value = false
  }
}

async function toggleMute(s: NotificationSubscription) {
  try {
    const res = await api<{ data?: NotificationSubscription }>(`/api/v1/me/notifications/${encodeURIComponent(s.id)}`, {
      method: 'PUT',
      body: { muted: !s.muted },
    })
    const i = subs.value.findIndex((x) => x.id === s.id)
    if (i >= 0 && res.data) subs.value[i] = res.data
  } catch (err) {
    toast.error(failText('Subscription not saved', err))
  }
}

async function remove(s: NotificationSubscription) {
  actingId.value = s.id
  try {
    await api(`/api/v1/me/notifications/${encodeURIComponent(s.id)}`, { method: 'DELETE' })
    subs.value = subs.value.filter((x) => x.id !== s.id)
    toast.success('Subscription deleted')
  } catch (err) {
    toast.error(failText('Subscription not deleted', err))
  } finally {
    actingId.value = ''
    confirmingId.value = ''
  }
}

// --- delete: the house T2 inline confirm (ux-overhaul F4 — no
//     native confirm anywhere); the strip sits in place under the row
const confirmingId = ref('')
const actingId = ref('')

// fix-round MUST 3 (the ConsequenceStrip cancel class): the row trigger
// is v-if'd away while the strip is open, so a cancel dropped focus on
// <body> — capture the triggers by ref and hand focus back after the
// strip unmounts
const rowTriggers = new Map<string, HTMLButtonElement>()
function setRowTrigger(key: string) {
  return (el: unknown) => {
    if (el) rowTriggers.set(key, el as HTMLButtonElement)
    else rowTriggers.delete(key)
  }
}
function cancelConfirm(key: string) {
  confirmingId.value = ''
  void nextTick(() => rowTriggers.get(key)?.focus())
}

/** the strip's consequence sentence (what the delete does) */
function removeCopy(s: NotificationSubscription): string {
  return `The ${s.eventType} subscription to ${channelName(s.channel)} stops delivering: events it covered are no longer routed to that channel.`
}

const channelName = (id: string) => channels.value.find((c) => c.id === id)?.name ?? id
</script>

<template>
  <TorSection
    class="card"
    title="My notifications"
  >
    <template #aside>
      <button
        class="primary tor-hit"
        type="button"
        data-testid="notif-create-open"
        @click="showForm = !showForm"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Subscribe
      </button>
    </template>
    <p class="hint">
      Routing rules for events you care about: which event type, to
      which channel, optionally scoped by project and filtered by a
      payload predicate, digest-batched with quiet hours.
    </p>

    <!-- channel plugins -->
    <p
      v-if="channels.length"
      class="channels"
    >
      <span class="ch-label">Channels: </span>
      <code
        v-for="c in channels"
        :key="c.id"
        class="ch-chip tor-mono"
        :title="(c.eventTypes ?? []).join(', ')"
      >{{ channelName(c.id) }}</code>
    </p>
    <p
      v-else
      class="state"
    >
      No channel plugins are running: a plugin with event capability must be enabled to route notifications.
    </p>

    <!-- create form (I3, audit cluster 2): the ONE inline-form
         primitive — the well, labels, hints and the field fills are
         its contract (R0-a/R0-b at the root), never a local copy -->
    <TorInlineForm
      v-if="showForm"
      data-testid="notif-form"
    >
      <label class="tor-iff-field">
        <span>Event type</span>
        <NSelect
          :value="fEvent"
          :options="EVENT_TYPES.map((e) => ({ label: e, value: e }))"
          size="small"
          data-testid="notif-event"
          @update:value="(v: string) => (fEvent = v as NotificationEventType)"
        />
      </label>
      <label class="tor-iff-field">
        <span>Channel</span>
        <NSelect
          :value="fChannel || null"
          :options="channels.map((c) => ({ label: channelName(c.id), value: c.id }))"
          size="small"
          placeholder="choose…"
          data-testid="notif-channel"
          @update:value="(v: string) => (fChannel = v)"
        />
      </label>
      <label class="tor-iff-field">
        <span>Project scope <em>(empty = all)</em></span>
        <input
          v-model="fProject"
          class="tor-iff-in tor-mono"
          type="text"
          placeholder="demo"
        >
      </label>
      <label class="tor-iff-field">
        <span>Recipient <em>(the channel interprets it)</em></span>
        <input
          v-model="fRecipient"
          class="tor-iff-in tor-mono"
          type="text"
          placeholder="me@example.com"
        >
      </label>
      <label class="tor-iff-field">
        <span>Predicate <em>(field op value; empty = all)</em></span>
        <input
          v-model="fPredicate"
          class="tor-iff-in tor-mono"
          type="text"
          placeholder="verdict != passed"
        >
      </label>
      <label class="tor-iff-field">
        <span>Digest</span>
        <NSelect
          :value="fDigest"
          :options="DIGESTS.map((d) => ({ label: d, value: d }))"
          size="small"
          data-testid="notif-digest"
          @update:value="(v: string) => (fDigest = v as DigestMode)"
        />
      </label>
      <template #actions>
        <button
          class="primary tor-hit"
          type="button"
          :disabled="creating || !fChannel"
          data-testid="notif-create"
          @click="create"
        >
          {{ creating ? 'Creating…' : 'Subscribe' }}
        </button>
      </template>
    </TorInlineForm>

    <p
      v-if="loading"
      class="state"
      aria-busy="true"
    >
      Loading subscriptions…
    </p>
    <p
      v-else-if="loadError"
      class="state bad"
      role="alert"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!subs.length"
      class="state"
    >
      No subscriptions yet.
    </p>

    <table
      v-else
      class="tbl tor-tbl-rows tor-tbl-rows-early"
      role="table"
    >
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader">Event</th>
          <th role="columnheader">Channel</th>
          <th role="columnheader">Scope</th>
          <th role="columnheader">Predicate</th>
          <th role="columnheader">Digest</th>
          <th role="columnheader">Updated</th>
          <th role="columnheader">Actions</th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <template
          v-for="s in subs"
          :key="s.id"
        >
          <tr
            :class="{ muted: s.muted, 'tor-row-off': s.muted }"
            role="row"
          >
            <td
              class="tor-mono ev tor-cell-name"
              role="cell"
            >
              {{ s.eventType }}
            </td>
            <td
              class="tor-cell-fact"
              data-word="Channel"
              role="cell"
            >
              {{ channelName(s.channel) }}
            </td>
            <td
              class="tor-mono scope tor-cell-fact"
              data-word="Scope"
              role="cell"
            >
              {{ s.projectId || 'all' }}
            </td>
            <td
              class="tor-mono pred tor-cell-fact"
              data-word="Predicate"
              role="cell"
            >
              {{ s.predicate || '·' }}
            </td>
            <td
              class="tor-cell-fact"
              data-word="Digest"
              role="cell"
            >
              {{ s.digest }}
            </td>
            <td
              class="upd tor-cell-fact"
              data-word="Updated"
              role="cell"
            >
              {{ relTime(s.updatedAt) }}
            </td>
            <td
              class="acts tor-cell-verbs"
              role="cell"
            >
              <button
                class="ghost small tor-hit"
                type="button"
                :data-testid="`notif-mute-${s.id}`"
                @click="toggleMute(s)"
              >
                {{ s.muted ? 'Unmute' : 'Mute' }}
              </button>
              <button
                v-if="confirmingId !== s.id"
                :ref="setRowTrigger(s.id)"
                class="iconbtn tor-hit"
                type="button"
                :aria-label="`Delete ${s.eventType}`"
                :data-testid="`notif-delete-${s.id}`"
                :disabled="actingId === s.id"
                @click="confirmingId = s.id"
              >
                <TorIcon
                  name="trash"
                  :size="14"
                />
              </button>
            </td>
          </tr>
          <tr
            v-if="confirmingId === s.id"
            class="confirm-row"
            role="row"
          >
            <td
              :colspan="7"
              role="cell"
            >
              <ConsequenceStrip
                :label="`Delete ${s.eventType} subscription`"
                :copy="removeCopy(s)"
                verb="Delete"
                :busy="actingId === s.id"
                :testid="`notif-confirm-${s.id}`"
                :verb-testid="`notif-confirm-verb-${s.id}`"
                @confirm="remove(s)"
                @cancel="cancelConfirm(s.id)"
              />
            </td>
          </tr>
        </template>
      </tbody>
    </table>
  </TorSection>
</template>

<style scoped>
/* the card is the TorSection (the heading is the primitive's: its head
   owns the room under it, so the card's own flex gap is gone) */
.card {
  min-width: 0;
}
/* the card's rows keep their rhythm inside the section's body; the body is
   the table's ROOM too (openspec fix-settings-small-defects, R4, R6): it
   names the container `tbl-room`, and from 1024, while it has less than
   664 px, base.css's third block draws the table as rows */
.card :deep(.tor-section-body) {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  container: tbl-room / inline-size;
}
.hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 68ch;
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-intent-danger-text);
}
.channels {
  margin: 0;
  display: flex;
  gap: 6px;
  align-items: center;
  flex-wrap: wrap;
}
.ch-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.ch-chip {
  padding: 0 7px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 18px;
  color: var(--color-text-secondary);
}
/* the form's well/labels/fills live on TorInlineForm (I3, audit
 * cluster 2) — the duplicated .form/.f/.in/em blocks are gone */
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 7px 8px 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: top;
}
/* a muted subscription is quiet by its ink, never by opacity (openspec
 * fix-settings-small-defects, R1): the row wears base.css's `tor-row-off`
 * and its words take the muted ink; "Unmute" stays as live as "Mute" */
.ev {
  font-size: var(--tor-text-xs);
}
.scope,
.pred {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.upd {
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.acts {
  text-align: right;
  white-space: nowrap;
}
.confirm-row > td {
  padding: var(--tor-space-1) 0 var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
.primary,
.ghost {
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.primary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.primary:disabled {
  opacity: 0.55;
  cursor: default;
}
.ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ghost.small {
  height: 24px;
  padding: 0 10px;
  font-size: var(--tor-text-xs);
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  margin-left: 6px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  vertical-align: middle;
}
.iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the floor under a finger (openspec fix-touch-floors-settings, R3: W):
   the icon stands 44 wide by its box beside nothing to press, its height
   kept; the band is `tor-hit`'s. A fine pointer keeps the 24 px box */
@media (pointer: coarse) {
  .iconbtn {
    min-width: 44px;
    justify-content: center;
  }
}
</style>
