<script setup lang="ts">
/**
 * ProfilePasswordSection (add-settings-redesign §4.1 — NEW): the
 * Account group's Profile & password screen. The display name is
 * read-only this slice (no self-service profile API exists — the admin
 * lane owns renames); the change-password form drives the existing
 * PUT /me/password (which also signs out every OTHER session — the
 * form says so).
 */
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import { errorLine } from '@/lib/errorText'
import { EMPTY_VALUE } from '@/lib/format'
import { useAuthStore } from '@/stores/auth'
import SettingRow from './SettingRow.vue'
import TorSection from '@/components/ui/TorSection.vue'

const auth = useAuthStore()
const user = computed(() => auth.profile?.user ?? null)

const current = ref('')
const next = ref('')
const repeat = ref('')
const busy = ref(false)
const error = ref('')
const done = ref(false)

const mismatch = computed(() => !!next.value && next.value !== repeat.value)
const canSubmit = computed(
  () => !!current.value && next.value.length >= 8 && !mismatch.value && !busy.value,
)

async function changePassword() {
  if (!canSubmit.value) return
  busy.value = true
  error.value = ''
  done.value = false
  try {
    await api('/api/v1/me/password', {
      method: 'PUT',
      body: { current_password: current.value, new_password: next.value },
    })
    done.value = true
    current.value = ''
    next.value = ''
    repeat.value = ''
  } catch (err) {
    error.value = errorLine(err, 'The password change failed')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section
    class="profile"
    aria-label="Profile & password"
  >
    <div class="rows">
      <SettingRow
        label="Login"
        help="Your sign-in name."
      >
        <span class="value">{{ user?.login ?? EMPTY_VALUE }}</span>
      </SettingRow>
      <SettingRow
        label="Display name"
        help="Shown on your comments and activity. An administrator can change it."
      >
        <span class="value">{{ user?.display_name || user?.login || EMPTY_VALUE }}</span>
      </SettingRow>
      <SettingRow
        label="Email"
        help="Where notifications address you."
      >
        <span class="value">{{ user?.email || EMPTY_VALUE }}</span>
      </SettingRow>
    </div>

    <form
      class="pw-form"
      @submit.prevent="changePassword"
    >
      <!-- the sub-section's heading: TorSection (the element and its rule swap
           from the hand h3 at the pane size; the form's own commit stays) -->
      <TorSection title="Change password">
        <div class="fields">
          <label>
            <span>Current password</span>
            <input
              v-model="current"
              type="password"
              autocomplete="current-password"
              data-testid="pref-pw-current"
            >
          </label>
          <label>
            <span>New password (8+ characters)</span>
            <input
              v-model="next"
              type="password"
              autocomplete="new-password"
              data-testid="pref-pw-new"
            >
          </label>
          <label>
            <span>Repeat new password</span>
            <input
              v-model="repeat"
              type="password"
              autocomplete="new-password"
              data-testid="pref-pw-repeat"
            >
          </label>
        </div>
        <p
          v-if="mismatch"
          class="field-error"
        >
          The new passwords do not match.
        </p>
        <p
          v-if="error"
          class="field-error"
          role="alert"
        >
          {{ error }}
        </p>
        <p
          v-if="done"
          class="field-ok"
        >
          Password changed. Other sessions were signed out.
        </p>
        <div class="actions">
          <button
            type="submit"
            class="tor-btn primary"
            :disabled="!canSubmit"
            data-testid="pref-pw-submit"
          >
            {{ busy ? 'Changing…' : 'Change password' }}
          </button>
        </div>
      </TorSection>
    </form>
  </section>
</template>

<style scoped>
.profile {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-5);
}
.section-desc {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 65ch;
}
.value {
  font-size: var(--tor-text-base);
  color: var(--color-text-primary);
}
.pw-form {
  padding-top: var(--tor-space-4);
  border-top: 1px solid var(--color-border-subtle);
  max-width: 420px;
}
/* the form's rows keep their rhythm inside the section's body */
.pw-form :deep(.tor-section-body) {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.fields {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.fields label {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.fields input {
  height: var(--tor-control-h);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  padding: 0 var(--tor-space-3);
  font-size: var(--tor-text-sm);
}
/* S-C3 #7 THE HEX-FALLBACK BUG (audit cluster 2): the same unbound
 * `--color-status-failed` token as ConnectionDataSection — the raw
 * raw fallback hex rendered in both themes. The error reads the intent token
 * (7.18 dark on the same fill), the ok line the passed -text role.
 * Gated by L23. */
.field-error {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-intent-danger-text);
}
.field-ok {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-status-passed-text);
}
.actions {
  display: flex;
  gap: var(--tor-space-3);
}
.primary:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
