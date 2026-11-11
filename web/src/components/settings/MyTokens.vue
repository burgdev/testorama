<script setup lang="ts">
/**
 * MyTokens: personal access tokens (M1 User tab). List (never key
 * material — prefix hint, scopes, projects, created/last-used), mint
 * dialog (name + optional scopes/projects; the server caps at YOUR
 * effective scopes and refuses excess naming the scope — that refusal is
 * shown verbatim), the one-time tor_… reveal, revoke with confirm.
 *
 * The MCP endpoint row (add-mcp-oidc): the hosted /mcp URL an agent
 * client configures alongside a token minted here — copyable, with the
 * docs pointer (through the docs link registry, never a raw href).
 * Same-origin by default; split deployments read the
 * rewritten env.js apiBase.
 *
 * auth=none honesty: the server answers 503 login-unavailable in none
 * mode (a minted token would be inert — none mode short-circuits to the
 * anonymous admin principal before any token work). That renders as the
 * quiet guidance state; a real-auth server shows the full flow.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { NModal } from 'naive-ui'
import { api } from '@/api/client'
import { apiBase } from '@/lib/runtimeEnv'
import { DOCS_LINKS } from '@/docs-links'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime, absTime } from '@/lib/format'
import TorIcon from '@/components/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import type { PatToken } from '@/api/types'

const toast = useToastStore()
const tokens = ref<PatToken[]>([])
const loading = ref(true)
/** the honest unavailable state (503 login-unavailable in auth=none) */
const unavailable = ref('')
const loadError = ref('')

const minting = ref(false)
const mintOpen = ref(false)
const mintName = ref('')
const mintScopes = ref('')
const mintProjects = ref('')
/** the one-time secret — shown exactly once, never refetched */
const revealed = ref<{ token: string; name: string } | null>(null)
const copied = ref(false)
/** fix-round minor #4: Done takes focus when the reveal enters — the
 *  one way out is reachable without hunting (NModal auto-focus is
 *  off; Esc and the mask are inert by design, F4 audit #10). Two
 *  idempotent paths: @after-enter (the settled modal in real
 *  browsers) and a watch on the reveal (jsdom never resolves the
 *  modal's transition, so the enter hook alone is unverifiable
 *  there — the watch lands the same focus a tick after mount) */
const revealDoneBtn = ref<HTMLButtonElement | null>(null)
function focusRevealDone() {
  void nextTick(() => revealDoneBtn.value?.focus())
}
watch(revealed, (v) => {
  if (v) focusRevealDone()
})

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: PatToken[] }>('/api/v1/me/tokens')
    tokens.value = res.data ?? []
    unavailable.value = ''
  } catch (err) {
    const msg = (err as { code?: string; status?: number; message: string }).message
    const code = (err as { code?: string }).code
    if (code === 'login-unavailable') {
      unavailable.value = msg
      tokens.value = []
    } else {
      // ux-overhaul F1: message + guidance through the shared helper
      loadError.value = failText('Tokens did not load', err)
    }
  } finally {
    loading.value = false
  }
}

/** the hosted MCP endpoint URL agents configure (Settings row,
 * add-mcp-oidc): same-origin by default, the API origin when a split
 * deployment rewrote env.js. */
const mcpUrl = computed(() => `${apiBase() || window.location.origin}/mcp`)
const mcpCopied = ref(false)

async function copyMcpUrl() {
  try {
    await navigator.clipboard.writeText(mcpUrl.value)
    mcpCopied.value = true
    setTimeout(() => (mcpCopied.value = false), 2000)
  } catch {
    /* clipboard unavailable — the URL stays selectable for manual copy */
  }
}

onMounted(load)

function splitCsv(v: string): string[] {
  return v.split(',').map((s) => s.trim()).filter(Boolean)
}

async function mint() {
  const name = mintName.value.trim()
  if (!name) return
  minting.value = true
  try {
    const res = await api<{ data: PatToken; token: string }>('/api/v1/me/tokens', {
      method: 'POST',
      body: {
        name,
        scopes: splitCsv(mintScopes.value),
        projects: splitCsv(mintProjects.value),
      },
    })
    tokens.value.unshift(res.data)
    mintOpen.value = false
    revealed.value = { token: res.token, name: res.data.name }
    copied.value = false
    mintName.value = ''
    mintScopes.value = ''
    mintProjects.value = ''
  } catch (err) {
    // the server names the excess scope / foreign project — show it verbatim
    toast.error(failText('Token not minted', err))
  } finally {
    minting.value = false
  }
}

async function copySecret() {
  if (!revealed.value) return
  try {
    await navigator.clipboard.writeText(revealed.value.token)
    copied.value = true
    setTimeout(() => (copied.value = false), 2000)
  } catch {
    /* clipboard unavailable — the token stays visible for manual copy */
  }
}

async function revoke(t: PatToken) {
  acting.value = t.id
  try {
    await api(`/api/v1/me/tokens/${encodeURIComponent(t.id)}`, { method: 'DELETE' })
    tokens.value = tokens.value.filter((x) => x.id !== t.id)
    toast.success(`"${t.name}" revoked`)
  } catch (err) {
    toast.error(failText('Token not revoked', err))
  } finally {
    acting.value = ''
    confirmingId.value = ''
  }
}

// --- revoke: the house T2 inline confirm (ux-overhaul F4 — no
//     window.confirm anywhere); the strip sits in place under the row
const confirmingId = ref('')
const acting = ref('')

// fix-round MUST 3: the trash trigger is v-if'd away while the strip
// is open (the strip's open focuses only the verb), so a cancel used
// to leave focus on <body> — capture the row triggers by ref and hand
// focus back after the strip unmounts
const revokeTriggers = new Map<string, HTMLButtonElement>()
function setRevokeTrigger(id: string) {
  return (el: unknown) => {
    if (el) revokeTriggers.set(id, el as HTMLButtonElement)
    else revokeTriggers.delete(id)
  }
}
function cancelRevoke(id: string) {
  confirmingId.value = ''
  void nextTick(() => revokeTriggers.get(id)?.focus())
}

/** the strip's consequence sentence (what the revoke does) */
function revokeCopy(t: PatToken): string {
  return `Clients using "${t.name}" stop working immediately. The full token is never shown again.`
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="tk-h"
  >
    <header class="head">
      <div>
        <h2 id="tk-h">
          My tokens
        </h2>
        <p class="hint">
          Personal access tokens are API keys capped at your own effective
          scopes at mint. The secret is shown exactly once.
        </p>
      </div>
      <button
        v-if="!unavailable"
        class="primary"
        type="button"
        data-testid="pat-mint-open"
        @click="mintOpen = true"
      >
        <TorIcon
          name="plus"
          :size="13"
        />
        Mint token
      </button>
    </header>

    <!-- the MCP endpoint row: what an agent client needs besides a
         token — the hosted /mcp URL (copy button, docs pointer) -->
    <div
      v-if="!unavailable"
      class="mcprow"
      data-testid="mcp-url-row"
    >
      <div class="mcp-label">
        <TorIcon
          name="plug"
          :size="14"
        />
        <span>MCP endpoint</span>
      </div>
      <code
        class="mcp-url tor-mono"
        data-testid="mcp-url"
      >{{ mcpUrl }}</code>
      <button
        class="ghost"
        type="button"
        :aria-label="`Copy ${mcpUrl}`"
        data-testid="mcp-url-copy"
        @click="copyMcpUrl"
      >
        {{ mcpCopied ? 'Copied' : 'Copy' }}
      </button>
    </div>
    <p
      v-if="!unavailable"
      class="mcp-hint"
    >
      Point MCP clients (Claude, Cursor, pi…) at this URL with a token from
      below, or with your single sign-on session when the server has one
      configured. See the <a :href="DOCS_LINKS.myTokensMcp">agent guide</a>.
    </p>

    <p
      v-if="loading"
      class="state"
    >
      Loading tokens…
    </p>
    <div
      v-else-if="unavailable"
      class="quiet"
      data-testid="pat-unavailable"
    >
      <TorIcon
        name="help"
        :size="14"
      />
      <p>
        Personal tokens need a login session.
        {{ unavailable }}
      </p>
    </div>
    <p
      v-else-if="loadError"
      class="state bad"
      role="alert"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!tokens.length"
      class="state"
    >
      No personal tokens yet.
    </p>

    <table
      v-else
      class="tbl"
    >
      <thead>
        <tr>
          <th>Name</th>
          <th>Prefix</th>
          <th>Scopes</th>
          <th>Projects</th>
          <th>Activity</th>
          <th><span class="tor-sr">Revoke</span></th>
        </tr>
      </thead>
      <tbody>
        <template
          v-for="t in tokens"
          :key="t.id"
        >
          <tr>
            <td class="tname">
              {{ t.name }}
            </td>
            <td class="tor-mono pfx">
              {{ t.prefix }}…
            </td>
            <td class="scopes">
              <code
                v-for="s in t.scopes"
                :key="s"
                class="scope tor-mono"
              >{{ s }}</code>
              <span
                v-if="!t.scopes?.length"
                class="sub"
              >all mine</span>
            </td>
            <td class="scopes">
              <span v-if="!t.projects?.length">all my projects</span>
              <code
                v-for="p in t.projects"
                :key="p"
                class="scope tor-mono"
              >{{ p }}</code>
            </td>
            <td class="act">
              <span :title="absTime(t.created_at)">created {{ relTime(t.created_at) }}</span>
              <span v-if="t.last_used_at">· used {{ relTime(t.last_used_at) }}</span>
              <span v-if="t.expires_at">· expires {{ absTime(t.expires_at) }}</span>
            </td>
            <td class="rm">
              <button
                v-if="confirmingId !== t.id"
                :ref="setRevokeTrigger(t.id)"
                class="iconbtn"
                type="button"
                title="Revoke"
                :aria-label="`Revoke ${t.name}`"
                :data-testid="`pat-revoke-${t.id}`"
                :disabled="acting === t.id"
                @click="confirmingId = t.id"
              >
                <TorIcon
                  name="trash"
                  :size="13"
                />
              </button>
            </td>
          </tr>
          <tr
            v-if="confirmingId === t.id"
            class="confirm-row"
          >
            <td :colspan="6">
              <ConsequenceStrip
                :label="`Revoke ${t.name}`"
                :copy="revokeCopy(t)"
                verb="Revoke"
                :busy="acting === t.id"
                :testid="`pat-confirm-${t.id}`"
                :verb-testid="`pat-confirm-verb-${t.id}`"
                @confirm="revoke(t)"
                @cancel="cancelRevoke(t.id)"
              />
            </td>
          </tr>
        </template>
      </tbody>
    </table>

    <!-- mint dialog -->
    <NModal
      :show="mintOpen"
      @update:show="(v: boolean) => (mintOpen = v)"
    >
      <div
        class="dialog"
        role="dialog"
        aria-label="Mint token"
        data-testid="pat-mint-dialog"
      >
        <header class="dialog-head">
          <h3>Mint a personal token</h3>
          <button
            class="iconbtn"
            type="button"
            aria-label="Close"
            @click="mintOpen = false"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </header>
        <div class="dialog-body">
          <label class="field">
            <span>Name <em>(required)</em></span>
            <input
              v-model="mintName"
              type="text"
              maxlength="64"
              placeholder="ci-laptop, testo-mcp…"
              data-testid="pat-mint-name"
            >
          </label>
          <label class="field">
            <span>Scopes <em>(comma-separated, empty = everything I can do)</em></span>
            <input
              v-model="mintScopes"
              class="tor-mono"
              type="text"
              placeholder="read:*, defects:write"
            >
            <small>Scoped beyond your own access, the mint is refused naming the scope.</small>
          </label>
          <label class="field">
            <span>Projects <em>(comma-separated, empty = all my projects)</em></span>
            <input
              v-model="mintProjects"
              class="tor-mono"
              type="text"
              placeholder="alpha, beta"
            >
          </label>
        </div>
        <footer class="dialog-foot">
          <button
            class="ghost"
            type="button"
            @click="mintOpen = false"
          >
            Cancel
          </button>
          <button
            class="primary"
            type="button"
            :disabled="minting || !mintName.trim()"
            data-testid="pat-mint-submit"
            @click="mint"
          >
            {{ minting ? 'Minting…' : 'Mint' }}
          </button>
        </footer>
      </div>
    </NModal>

    <!-- the one-time reveal: NON-DISMISSABLE (ux-overhaul F4, audit
         #10: Esc or a mask click used to close it and lose the secret —
         the token is shown exactly once, so Done is the only way out).
         Done takes focus on entry (fix-round minor #4) -->
    <NModal
      :show="!!revealed"
      :mask-closable="false"
      :close-on-esc="false"
      :auto-focus="false"
      @after-enter="focusRevealDone"
    >
      <div
        class="dialog"
        role="dialog"
        aria-label="Token minted"
        data-testid="pat-reveal"
      >
        <header class="dialog-head">
          <h3>Token minted</h3>
        </header>
        <div class="dialog-body">
          <p class="onetime">
            This is the only time the full token is shown: store it now.
          </p>
          <div class="secretrow">
            <code class="secret tor-mono">{{ revealed?.token }}</code>
            <button
              class="ghost"
              type="button"
              @click="copySecret"
            >
              {{ copied ? 'Copied' : 'Copy' }}
            </button>
          </div>
        </div>
        <footer class="dialog-foot">
          <button
            ref="revealDoneBtn"
            class="primary"
            type="button"
            data-testid="pat-reveal-done"
            @click="revealed = null"
          >
            Done
          </button>
        </footer>
      </div>
    </NModal>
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

/* the MCP endpoint row: a quiet strip (canvas background, hairline
   border) between the head and the table — label + mono URL + copy */
.mcprow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 7px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
}
.mcp-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.mcp-url {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.mcp-hint {
  margin: -4px 0 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.mcp-hint a {
  color: var(--color-link-text);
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
.tname {
  font-weight: 500;
}
.pfx {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.scopes {
  max-width: 200px;
}
.scope {
  display: inline-block;
  margin: 0 4px 2px 0;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 17px;
  color: var(--color-text-secondary);
}
.sub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.act {
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rm {
  width: 36px;
  text-align: right;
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
.dialog {
  width: min(480px, calc(100vw - 32px));
  display: flex;
  flex-direction: column;
  border-radius: var(--tor-radius-popover, 8px);
  border: 1px solid var(--color-border-default);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.dialog-head {
  display: flex;
  align-items: center;
  padding: var(--tor-space-4) var(--tor-space-5);
  border-bottom: 1px solid var(--color-border-subtle);
}
.dialog-head h3 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  flex: 1;
}
.dialog-body {
  padding: var(--tor-space-4) var(--tor-space-5);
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
  height: 30px;
  padding: 0 9px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.field input:focus {
  border-color: var(--color-focus-ring);
  outline: none;
}
.field small {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.dialog-foot {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3) var(--tor-space-5);
  border-top: 1px solid var(--color-border-subtle);
}
.primary,
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 14px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.primary {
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
.ghost:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.onetime {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-intent-warning-text);
}
.secretrow {
  display: flex;
  gap: var(--tor-space-2);
  align-items: center;
}
.secret {
  flex: 1;
  padding: 8px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
</style>
