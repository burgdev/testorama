<script setup lang="ts">
/**
 * LoginView (M2): the bcrypt login flow. POST /auth/login with
 * {login, password, session_name?} — the token that comes back exists
 * exactly once and takes the browser's one Bearer slot (the auth store
 * coordinates storage + tor:keychange); then ?next= (or the projects
 * landing) reloads under the new principal.
 *
 * OIDC single sign-on (add-mcp-oidc, add-sso-onboarding): when the
 * server has an issuer configured, /login is the SSO FRONT DOOR. Full
 * page loads are 302ed into the OIDC flow by the server; SPA-side
 * navigations pass through the router's login door guard
 * (router/loginDoor.ts) on the same signal. This view therefore
 * renders on three surfaces only: the callback landing (?sso=ok, the
 * SPA claims the httpOnly session cookie into its Bearer slot, or
 * ?sso=err&reason=…, an honest message per reason; the server maps
 * every failure to a reason slug), the local-form hatch (?local=1,
 * honored while local password logins exist, which the same signal
 * guarantees), and servers with SSO off, where the password door is
 * the only door. The "Continue with single sign-on" button stays a
 * live door on every rendered surface; it navigates to
 * /auth/oidc/login and the IdP round-trip lands back here with ?sso=…
 *
 * Honest failure states, never an oracle:
 *  - 401 → the page's OWN two sentences, chosen by the status and never
 *    by the server's prose (on this form a 401 has one meaning: a wrong
 *    login or password, or a disabled account, or one without a
 *    password; the text never says which). Every other failure keeps
 *    the server's message and guidance
 *  - 429 → the per-IP login cap, with the Retry-After interval
 *  - 503 login-unavailable → auth=none: login is not active on this
 *    server (the graceful state — the message says how to turn it on)
 * Already signed in? Redirect straight through.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { errorStatus, errorText } from '@/lib/errorText'
import { api, storeKey } from '@/api/client'
import { ssoStatus } from '@/lib/ssoDoor'
import { markSsoReturnLanded } from '@/lib/refusedSession'
import { apiBase } from '@/lib/runtimeEnv'
import type { LoginResponse } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const login = ref('')
const password = ref('')
const sessionName = ref('')
const busy = ref(false)
/** the login plane is absent (auth=none): the graceful state */
const planeActive = ref(true)
const error = ref('')
/** ux-overhaul F1: the server's what-to-do sentence, when it sent one */
const errorGuidance = ref('')

/** the OIDC door: present only when the server has an issuer configured */
const oidcConfigured = ref(false)
const oidcIssuer = ref('')
const ssoError = ref('')
const ssoErrorGuidance = ref('')
const ssoBusy = ref(false)

/** the password door's refusal (a 401), in the form's words: the server's
 *  own sentence serves its other clients and stays as it is */
const REFUSED = {
  message: 'Login or password is wrong',
  guidance: 'If they are right, the account may be disabled or have no password. Ask an admin.',
}

/** honest per-reason copy for the callback's outcome (the server maps
 *  every failure to a slug; unknown slugs fall back to the generic) */
const SSO_REASONS: Record<string, string> = {
  state: 'The sign-in round-trip could not be verified (state mismatch or replay). Start the sign-in again.',
  exchange: 'The single sign-on issuer refused the sign-in code. Start the sign-in again.',
  'no-account': 'No Testorama account is available for your single sign-on identity. Ask an admin.',
  'email-unverified': 'The issuer reports your email as unverified. Verify it there, then sign in again.',
  idp: 'The single sign-on issuer reported an error. Try again or contact the operator.',
}

/** the issuer host for the door's hint line (never the full URL) */
const oidcHost = computed(() => {
  try {
    return oidcIssuer.value ? new URL(oidcIssuer.value).host : ''
  } catch {
    return ''
  }
})

function nextPath(): string {
  const n = typeof route.query.next === 'string' ? route.query.next : ''
  return n.startsWith('/') && !n.startsWith('//') ? n : ''
}

/** navigate the browser into the OIDC flow (full page: the IdP owns
 *  the next two screens); the callback returns to /login?sso=… */
function startSso() {
  if (ssoBusy.value) return
  const base = apiBase() || window.location.origin
  const next = nextPath()
  const q = next ? `?next=${encodeURIComponent(next)}` : ''
  // concat (not interpolation): ${q} is a QUERY suffix — the UI-paths
  // lexer would read a trailing ${…} as a path segment and flag
  // /oidc/login/* as golden drift (it_ui_paths_golden_test.go)
  window.location.href = `${base}/api/v1/auth/oidc/login` + q
}

/** ?sso=ok: exchange the httpOnly session cookie for the Bearer slot
 *  (same-origin POST), then proceed exactly like a password login. */
async function claimSso() {
  ssoBusy.value = true
  ssoError.value = ''
  ssoErrorGuidance.value = ''
  try {
    const res = await api<LoginResponse>('/api/v1/auth/oidc/session', { method: 'POST' })
    // The SSO session is the httpOnly cookie (add-security-gates 8.8);
    // the claim fills the Bearer slot only when the server still hands
    // one out — cookie mode keeps the slot empty and rides the cookie.
    if (res.token) storeKey(res.token)
    window.dispatchEvent(new CustomEvent('tor:keychange'))
    await auth.load()
    finish()
  } catch (err) {
    const c = errorText(err)
    ssoError.value = c.message
    ssoErrorGuidance.value = c.guidance ?? ''
    ssoBusy.value = false
  }
}

onMounted(async () => {
  // THE LOOP GUARD'S FLAG (openspec fix-report-viewer-session-cookie,
  // design §4): THIS page load arrived through the provider's return
  // (?sso=ok), so its budget of one automatic SSO redirect is SPENT —
  // the pre-return document spent it. Marked FIRST, before the auth
  // probe below: a LIVE session finishes the login view without ever
  // reaching claimSso (the early exit below), and the flag must be set
  // either way — the landing is the signal, not the claim. A later 401
  // in this document then never performs a second automatic pass: the
  // shell shows the refused-session state (or the honest door when the
  // session is dead), never the loop.
  if (typeof route.query.sso === 'string' && route.query.sso === 'ok') {
    markSsoReturnLanded()
  }
  await auth.load()
  if (auth.status === 'user') {
    finish()
    return
  }
  if (auth.status === 'anonymous') {
    // /me already answered kind=anonymous: the login plane is OFF (auth
    // mode none). The sessions probe below would only add a console 503
    // on load (full UI review LOG-1) — its guidance is the paragraph's
    // own instruction restated, so the probe fires for nobody here.
    planeActive.value = false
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
    } else {
      planeActive.value = true // 401 = the door exists, sign in
    }
  }
  if (planeActive.value) {
    // The shared SSO signal (lib/ssoDoor): best-effort by contract, so
    // OFF servers answer configured=false and a broken probe never
    // blocks the password door. Page-session cached: the router guard's
    // probe and this one are a single request.
    const status = await ssoStatus()
    oidcConfigured.value = status.configured
    oidcIssuer.value = status.issuer ?? ''
    const sso = typeof route.query.sso === 'string' ? route.query.sso : ''
    if (sso === 'ok') {
      await claimSso()
    } else if (sso === 'err') {
      const reason = typeof route.query.reason === 'string' ? route.query.reason : ''
      ssoError.value = SSO_REASONS[reason] ?? SSO_REASONS.idp
    }
  }
})

const canSubmit = computed(() => login.value.trim() !== '' && password.value !== '' && !busy.value)

/** Macrotask-scoped guard for Chromium's native trailing <form> submit after
 *  an unprevented composing Enter: cleared via setTimeout(..., 0) (never
 *  queueMicrotask, since submit fires after microtasks) and on unmount. */
let imeSubmitGuard = false
let imeSubmitTimer: ReturnType<typeof setTimeout> | null = null

onBeforeUnmount(() => {
  if (imeSubmitTimer !== null) {
    clearTimeout(imeSubmitTimer)
    imeSubmitTimer = null
  }
})

function onInputEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) {
    imeSubmitGuard = true
    if (imeSubmitTimer !== null) clearTimeout(imeSubmitTimer)
    imeSubmitTimer = setTimeout(() => {
      imeSubmitGuard = false
      imeSubmitTimer = null
    }, 0)
    return
  }
  e.preventDefault()
  void submit()
}

function onFormSubmit() {
  if (imeSubmitGuard) return
  void submit()
}

function finish() {
  const next = typeof route.query.next === 'string' ? route.query.next : ''
  router.replace(next && next.startsWith('/') ? next : { name: 'dashboard' })
}

async function submit() {
  if (!canSubmit.value) return
  busy.value = true
  error.value = ''
  errorGuidance.value = ''
  try {
    await auth.login(login.value.trim(), password.value, sessionName.value.trim())
    finish()
  } catch (err) {
    const c = errorStatus(err) === 401 ? REFUSED : errorText(err)
    error.value = c.message
    errorGuidance.value = c.guidance ?? ''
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

      <template v-if="!planeActive">
        <p class="unavailable">
          Login is not active on this server (auth mode <code class="tor-mono">none</code>:
          every visitor is the anonymous admin). To use accounts, restart
          the server with <code class="tor-mono">auth.mode keys</code> (or
          single-admin).
        </p>
        <router-link
          class="ghost tor-hit"
          :to="{ name: 'dashboard' }"
        >
          Continue as anonymous
        </router-link>
      </template>

      <form
        v-else
        class="form"
        @submit.prevent="onFormSubmit"
      >
        <label class="field">
          <span>Login</span>
          <input
            v-model="login"
            type="text"
            autocomplete="username"
            spellcheck="false"
            data-testid="login-handle"
            @keydown.enter="onInputEnter"
          >
        </label>
        <label class="field">
          <span>Password</span>
          <input
            v-model="password"
            type="password"
            autocomplete="current-password"
            data-testid="login-password"
            @keydown.enter="onInputEnter"
          >
        </label>
        <label class="field optional">
          <span>Device name <em>(optional)</em></span>
          <input
            v-model="sessionName"
            type="text"
            maxlength="64"
            placeholder="Work laptop"
            data-testid="login-session-name"
            @keydown.enter="onInputEnter"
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
            :size="14"
          />
          {{ error }}
        </p>
        <p
          v-if="errorGuidance"
          class="error hintline"
          data-testid="login-error-guidance"
        >
          {{ errorGuidance }}
        </p>
        <button
          class="primary tor-hit"
          type="submit"
          :disabled="!canSubmit"
          data-testid="login-submit"
        >
          {{ busy ? 'Signing in…' : 'Sign in' }}
        </button>
      </form>

      <!-- the OIDC door (add-mcp-oidc): rendered only when the server
           configured an issuer. In the redirect world this view renders
           via the ?sso=… landing, the ?local=1 hatch, or with SSO off;
           on every one of those surfaces the button stays a live door
           to the same flow start the server's front door uses -->
      <template v-if="oidcConfigured">
        <div
          class="divider"
          role="separator"
          aria-label="or"
        >
          <span>or</span>
        </div>
        <button
          class="ghost sso tor-hit"
          type="button"
          :disabled="ssoBusy"
          data-testid="login-oidc-button"
          @click="startSso"
        >
          {{ ssoBusy ? 'Completing sign-in…' : 'Continue with single sign-on' }}
        </button>
        <p
          v-if="oidcHost"
          class="hint"
        >
          Single sign-on through <span class="tor-mono">{{ oidcHost }}</span>.
        </p>
        <p
          v-if="ssoError"
          class="error"
          role="alert"
          data-testid="login-sso-error"
        >
          <TorIcon
            name="alert"
            :size="14"
          />
          {{ ssoError }}
        </p>
        <p
          v-if="ssoErrorGuidance"
          class="error hintline"
          data-testid="login-sso-error-guidance"
        >
          {{ ssoErrorGuidance }}
        </p>
      </template>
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
  border-radius: var(--tor-radius-pane);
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
  font-size: var(--tor-text-md);
}
h1 {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
  letter-spacing: var(--tor-tracking-tight);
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
/* S6b (L14): the local focus outline retired — the global
 * :focus-visible ring owns focus indication */
.field input:focus {
  border-color: var(--color-focus-ring);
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
  color: var(--color-intent-danger-text);
}
/* the what-to-do sentence under an error: same family, quieter */
.error.hintline {
  margin-top: -4px;
  padding-left: 20px;
  color: var(--color-text-muted);
}
.unavailable {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  line-height: 1.5;
}
.unavailable code {
  font-size: var(--tor-text-xs);
}
.hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-xs);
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

/* the OIDC door: full-width secondary button under a hairline divider
   (on every surface where this view renders, both doors are live) */
.ghost.sso {
  align-self: stretch;
  justify-content: center;
  height: 34px;
  font-size: var(--tor-text-base);
}
.ghost.sso:focus-visible {
  border-color: var(--color-focus-ring);
}
.divider {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.divider::before,
.divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--color-border-subtle);
}
</style>
