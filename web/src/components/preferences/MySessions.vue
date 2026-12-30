<script setup lang="ts">
/**
 * MySessions: this account's login sessions (M2). List (device label,
 * created, last-used, expiry) with revoke — "sign out everywhere" is
 * row-by-row honesty, no bulk magic. The CURRENT session is marked and
 * never revoked here (Sign out in the header owns that).
 *
 * Expires reads forward (openspec fix-settings-small-defects, R9): a
 * session still good says when it ends ("in 1d"), never "just now"; one
 * that ended reads as a past time does. The full date rides the title.
 *
 * auth=none honesty: 503 login-unavailable renders the quiet guidance
 * state (the surface belongs to login accounts).
 *
 * The table fits at every width, so it stays a table (openspec
 * fix-touch-floors-settings, R2): in a section under 320 px wide its time
 * columns wrap, since their words ("28d ago", "11mo ago") are wider there
 * than the room. It carries its own floor
 * (R3): under a coarse pointer its rows stand 45 tall (44 and the
 * hairline, as `TorListRow` stands), so the band of one row's Revoke
 * never reaches the next row's, and Revoke stands 44 wide by its box
 * beside nothing to press. A fine pointer keeps every box.
 */
import { nextTick, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime, relTimeUntil, absTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import TorSection from '@/components/ui/TorSection.vue'
import type { SessionInfo } from '@/api/types'

const toast = useToastStore()
const sessions = ref<SessionInfo[]>([])
const loading = ref(true)
const unavailable = ref('')
const loadError = ref('')

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: SessionInfo[] }>('/api/v1/auth/sessions')
    sessions.value = res.data ?? []
    unavailable.value = ''
  } catch (err) {
    const e = err as { code?: string; message: string }
    if (e.code === 'login-unavailable') {
      unavailable.value = e.message
      sessions.value = []
    } else {
      // ux-overhaul F1: message + guidance through the shared helper
      loadError.value = failText('Sessions did not load', err)
    }
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- revoke: the house T2 inline confirm (ux-overhaul F4 — no
//     native confirm anywhere); the strip sits in place under the row
const confirmingId = ref('')
const acting = ref('')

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

/** the strip's consequence sentence (what the revoke does) */
function revokeCopy(s: SessionInfo): string {
  return `Devices using "${s.name || 'unnamed device'}" sign out immediately. The current session is revoked from the header menu, not here.`
}

async function revoke(s: SessionInfo) {
  acting.value = s.id
  try {
    await api(`/api/v1/auth/sessions/${encodeURIComponent(s.id)}`, { method: 'DELETE' })
    sessions.value = sessions.value.filter((x) => x.id !== s.id)
    toast.success('Session revoked')
  } catch (err) {
    toast.error(failText('Session not revoked', err))
  } finally {
    acting.value = ''
    confirmingId.value = ''
  }
}
</script>

<template>
  <TorSection
    class="card"
    title="My sessions"
  >
    <p class="hint">
      Login sessions for this account: revoke any device you no longer
      trust. Signing out (the header menu) ends the current one.
    </p>

    <p
      v-if="loading"
      class="state"
      aria-busy="true"
    >
      Loading sessions…
    </p>
    <div
      v-else-if="unavailable"
      class="quiet"
      data-testid="sessions-unavailable"
    >
      <TorIcon
        name="help"
        :size="14"
      />
      <p>Sessions belong to login accounts. {{ unavailable }}</p>
    </div>
    <p
      v-else-if="loadError"
      class="state bad"
      role="alert"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!sessions.length"
      class="state"
    >
      No sessions yet.
    </p>

    <table
      v-else
      class="tbl"
    >
      <thead>
        <tr>
          <th>Device</th>
          <th>Created</th>
          <th>Last used</th>
          <th>Expires</th>
          <th>Revoke</th>
        </tr>
      </thead>
      <tbody>
        <template
          v-for="s in sessions"
          :key="s.id"
        >
          <tr>
            <td class="namecell">
              {{ s.name || 'unnamed device' }}
            </td>
            <td class="act">
              <span :title="absTime(s.created_at)">{{ relTime(s.created_at) }}</span>
            </td>
            <td class="act">
              <span v-if="s.last_used_at"><span :title="absTime(s.last_used_at)">{{ relTime(s.last_used_at) }}</span></span>
              <span
                v-else
                class="sub"
              >never</span>
            </td>
            <td class="act">
              <span :title="absTime(s.expires_at)">{{ relTimeUntil(s.expires_at) }}</span>
            </td>
            <td class="rm">
              <button
                v-if="confirmingId !== s.id"
                :ref="setRowTrigger(s.id)"
                class="iconbtn tor-hit"
                type="button"
                :aria-label="`Revoke session ${s.name || 'unnamed device'}`"
                :data-testid="`session-revoke-${s.id}`"
                :disabled="acting === s.id"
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
          >
            <td :colspan="5">
              <ConsequenceStrip
                :label="`Revoke session ${s.name || 'unnamed device'}`"
                :copy="revokeCopy(s)"
                verb="Revoke"
                :busy="acting === s.id"
                :testid="`session-confirm-${s.id}`"
                :verb-testid="`session-confirm-verb-${s.id}`"
                @confirm="revoke(s)"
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
/* the card's rows keep their rhythm inside the section's body */
.card :deep(.tor-section-body) {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  container-type: inline-size;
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
.quiet {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  color: var(--color-text-muted);
}
.quiet p {
  margin: 0;
  font-size: var(--tor-text-sm);
}
.quiet :deep(svg) {
  flex: none;
  margin-top: 2px;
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
.namecell {
  font-weight: 500;
}
.act {
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.sub {
  color: var(--color-text-muted);
}
.rm {
  width: 36px;
  text-align: right;
}
.confirm-row > td {
  padding: var(--tor-space-1) 0 var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* five columns and a 44 px verb need 320 px with the times on one line (298
   stood in a 264 section at a 320 window): under that the times wrap and
   the last column gives up its trailing padding, which holds nothing. A
   wider section, a 390 phone's 334 among them, keeps one line */
@container (width < 320px) {
  .act {
    white-space: normal;
  }
  th:last-child,
  .rm {
    padding-right: 0;
  }
}
/* the floor under a finger (openspec fix-touch-floors-settings, lot 4,
   R3): the rows 45 tall, the icon 44 wide by its box beside nothing to
   press (W), its height kept; the band is `tor-hit`'s. A fine pointer
   keeps the 40 px rows and the 24 px box */
@media (pointer: coarse) {
  td {
    height: 45px;
    vertical-align: middle;
  }
  .iconbtn {
    min-width: 44px;
    justify-content: center;
  }
}
</style>
