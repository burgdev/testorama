<script setup lang="ts">
/**
 * NotificationsSection (M6): own subscriptions (the self plane — the
 * principal IS the resource) + the channel-plugin registry. Each rule:
 * which event, to which channel, optionally filtered by project + a
 * predicate over the event payload, digest-batched, quiet-hours-gated.
 * The admin plane (/notifications) is the M3-members surface — not here.
 */
import { nextTick, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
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
  <section
    class="card"
    aria-labelledby="ns-h"
  >
    <header class="head">
      <div>
        <h2 id="ns-h">
          My notifications
        </h2>
        <p class="hint">
          Routing rules for events you care about: which event type, to
          which channel, optionally scoped by project and filtered by a
          payload predicate, digest-batched with quiet hours.
        </p>
      </div>
      <button
        class="primary"
        type="button"
        data-testid="notif-create-open"
        @click="showForm = !showForm"
      >
        <TorIcon
          name="plus"
          :size="13"
        />
        Subscribe
      </button>
    </header>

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

    <!-- create form -->
    <div
      v-if="showForm"
      class="form"
      data-testid="notif-form"
    >
      <label class="f">
        <span>Event type</span>
        <NSelect
          :value="fEvent"
          :options="EVENT_TYPES.map((e) => ({ label: e, value: e }))"
          size="small"
          data-testid="notif-event"
          @update:value="(v: string) => (fEvent = v as NotificationEventType)"
        />
      </label>
      <label class="f">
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
      <label class="f">
        <span>Project scope <em>(empty = all)</em></span>
        <input
          v-model="fProject"
          class="in tor-mono"
          type="text"
          placeholder="demo"
        >
      </label>
      <label class="f">
        <span>Recipient <em>(the channel interprets it)</em></span>
        <input
          v-model="fRecipient"
          class="in tor-mono"
          type="text"
          placeholder="me@example.com"
        >
      </label>
      <label class="f">
        <span>Predicate <em>(field op value; empty = all)</em></span>
        <input
          v-model="fPredicate"
          class="in tor-mono"
          type="text"
          placeholder="verdict != passed"
        >
      </label>
      <label class="f">
        <span>Digest</span>
        <NSelect
          :value="fDigest"
          :options="DIGESTS.map((d) => ({ label: d, value: d }))"
          size="small"
          data-testid="notif-digest"
          @update:value="(v: string) => (fDigest = v as DigestMode)"
        />
      </label>
      <div class="form-actions">
        <button
          class="primary"
          type="button"
          :disabled="creating || !fChannel"
          data-testid="notif-create"
          @click="create"
        >
          {{ creating ? 'Creating…' : 'Subscribe' }}
        </button>
      </div>
    </div>

    <p
      v-if="loading"
      class="state"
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
      class="tbl"
    >
      <thead>
        <tr>
          <th>Event</th>
          <th>Channel</th>
          <th>Scope</th>
          <th>Predicate</th>
          <th>Digest</th>
          <th>Updated</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <template
          v-for="s in subs"
          :key="s.id"
        >
          <tr
            :class="{ muted: s.muted }"
          >
            <td class="tor-mono ev">
              {{ s.eventType }}
            </td>
            <td>{{ channelName(s.channel) }}</td>
            <td class="tor-mono scope">
              {{ s.projectId || 'all' }}
            </td>
            <td class="tor-mono pred">
              {{ s.predicate || '·' }}
            </td>
            <td>{{ s.digest }}</td>
            <td class="upd">
              {{ relTime(s.updatedAt) }}
            </td>
            <td class="acts">
              <button
                class="ghost small"
                type="button"
                :data-testid="`notif-mute-${s.id}`"
                @click="toggleMute(s)"
              >
                {{ s.muted ? 'Unmute' : 'Mute' }}
              </button>
              <button
                v-if="confirmingId !== s.id"
                :ref="setRowTrigger(s.id)"
                class="iconbtn"
                type="button"
                :aria-label="`Delete ${s.eventType}`"
                :data-testid="`notif-delete-${s.id}`"
                :disabled="actingId === s.id"
                @click="confirmingId = s.id"
              >
                <TorIcon
                  name="trash"
                  :size="13"
                />
              </button>
            </td>
          </tr>
          <tr
            v-if="confirmingId === s.id"
            class="confirm-row"
          >
            <td :colspan="7">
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
  </section>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
}
.head > div {
  flex: 1;
}
.head h2 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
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
.form {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-control-bg);
}
.f {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.f > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.f em {
  font-style: normal;
  opacity: 0.7;
}
.in {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.form-actions {
  grid-column: 1 / -1;
  display: flex;
  justify-content: flex-end;
}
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
tr.muted {
  opacity: 0.5;
}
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
</style>
