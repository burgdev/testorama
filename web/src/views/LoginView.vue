<script setup lang="ts">
/**
 * LoginView (M2): the bcrypt login flow. POST /auth/login with
 * {login, password, session_name?} — the token that comes back exists
 * exactly once and takes the browser's one Bearer slot (the auth store
 * coordinates storage + tor:keychange); then ?next= (or the projects
 * landing) reloads under the new principal.
 *
 * Honest failure states, never an oracle:
 *  - 401 → "login failed" + the server guidance (wrong login/password,
 *    or the account is disabled / has no password)
 *  - 429 → the per-IP login cap, with the Retry-After interval
 *  - 503 login-unavailable → auth=none: login is not active on this
 *    server (the graceful state — the message says how to turn it on)
 * Already signed in? Redirect straight through.
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const login = ref('')
const password = ref('')
const sessionName = ref('')
const busy = ref(false)
/** the honest unavailable state (auth=none) */
const unavailable = ref('')
const error = ref('')

/** probe on mount: sessions answers 401 (plane active) vs 503 (none) */
const planeActive = ref(true)

onMounted(async () => {
  await auth.load()
  if (auth.status === 'user') {
    finish()
    return
  }
  try {
    const { api } = await import('@/api/client')
    await api('/api/v1/auth/sessions')
    planeActive.value = true // 200: already a session (shouldn't reach here)
  } catch (err) {
    const e = err as { status?: number; code?: string; message: string; guidance?: string }
    if (e.status === 503 || e.code === 'login-unavailable') {
      planeActive.value = false
      unavailable.value = e.guidance || e.message
    } else {
      planeActive.value = true // 401 = the door exists, sign in
    }
  }
})

const canSubmit = computed(() => login.value.trim() !== '' && password.value !== '' && !busy.value)

function finish() {
  const next = typeof route.query.next === 'string' ? route.query.next : ''
  router.replace(next && next.startsWith('/') ? next : { name: 'dashboard' })
}

async function submit() {
  if (!canSubmit.value) return
  busy.value = true
  error.value = ''
  try {
    await auth.login(login.value.trim(), password.value, sessionName.value.trim())
    finish()
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="login">
    <div class="panel">
      <div class="brand">
        <img
          src="/logo.svg"
          width="28"
          height="28"
          alt=""
          aria-hidden="true"
        >
        <span>Testorama</span>
      </div>
      <h1>Sign in</h1>

      <template v-if="unavailable">
        <p class="unavailable">
          Login is not active on this server (auth mode <code class="tor-mono">none</code>
          — every visitor is the anonymous admin). To use accounts, restart
          the server with <code class="tor-mono">auth.mode keys</code> (or
          single-admin).
        </p>
        <p
          v-if="unavailable !== ''"
          class="unavailable-detail"
        >
          {{ unavailable }}
        </p>
        <router-link
          class="ghost"
          :to="{ name: 'dashboard' }"
        >
          Continue as anonymous
        </router-link>
      </template>

      <form
        v-else
        class="form"
        @submit.prevent="submit"
      >
        <label class="field">
          <span>Login</span>
          <input
            v-model="login"
            type="text"
            autocomplete="username"
            spellcheck="false"
            data-testid="login-handle"
            @keydown.enter.prevent="submit"
          >
        </label>
        <label class="field">
          <span>Password</span>
          <input
            v-model="password"
            type="password"
            autocomplete="current-password"
            data-testid="login-password"
            @keydown.enter.prevent="submit"
          >
        </label>
        <label class="field optional">
          <span>Device label <em>(optional)</em></span>
          <input
            v-model="sessionName"
            type="text"
            maxlength="64"
            placeholder="ci-laptop"
            data-testid="login-session-name"
            @keydown.enter.prevent="submit"
          >
        </label>
        <p
          v-if="error"
          class="error"
          role="alert"
          data-testid="login-error"
        >
          <TorIcon
            name="alert"
            :size="13"
          />
          {{ error }}
        </p>
        <button
          class="primary"
          type="submit"
          :disabled="!canSubmit"
          data-testid="login-submit"
        >
          {{ busy ? 'Signing in…' : 'Sign in' }}
        </button>
        <p class="hint">
          The session token is stored in this browser only and sent as a
          Bearer credential. Personal API keys live in Settings.
        </p>
      </form>
    </div>
  </section>
</template>

<style scoped>
.login {
  min-height: 100vh;
  min-height: 100dvh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-bg-canvas);
  padding: var(--tor-space-4);
}
.panel {
  width: min(380px, 100%);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane, 12px);
  box-shadow: var(--tor-shadow-sm);
  padding: var(--tor-space-6);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.brand {
  display: flex;
  align-items: center;
  gap: 9px;
  font-weight: 600;
  font-size: 15px;
}
h1 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.form {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.field {
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.field > span {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.field em {
  color: var(--color-text-muted);
  font-style: normal;
}
.field input {
  height: 34px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-base);
}
.field input:focus {
  border-color: var(--color-focus-ring);
  outline: none;
}
.primary {
  height: 34px;
  margin-top: 2px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-base);
  font-weight: 500;
  cursor: pointer;
}
.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.primary:disabled {
  opacity: 0.55;
  cursor: default;
}
.error {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: var(--tor-text-sm);
  color: var(--color-status-failed-text);
}
.unavailable {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  line-height: 1.5;
}
.unavailable code {
  font-size: 12px;
}
.unavailable-detail {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-muted);
}
.hint {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-muted);
  line-height: 1.5;
}
.ghost {
  align-self: flex-start;
  height: 30px;
  padding: 0 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  cursor: pointer;
}
.ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
</style>
