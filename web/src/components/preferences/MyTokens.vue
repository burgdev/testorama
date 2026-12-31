<script setup lang="ts">
/**
 * MyTokens: personal access tokens (M1 User tab). List (never key
 * material — prefix hint, scopes, projects, created/last-used), mint
 * dialog (name + optional scopes/projects; the server caps at YOUR
 * effective scopes and refuses excess naming the scope — that refusal is
 * shown verbatim), the one-time tor_… reveal, revoke with confirm.
 * S7: both dialogs ride TorDialog (the layer stack owns Esc, focus and
 * the inert set); the reveal declares a DIRTY guard (§7.3) so Esc, Back
 * or a mask tap never silently drops the one-time secret — the inline
 * ask interposes, Done is the clean way out (it takes focus on entry
 * through TorDialog's autofocus pass). Copy is TorCopyButton (the
 * layer-aware clipboard works inside the open dialog over plain http).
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
 *
 * Below 1024 the table is ROWS (openspec fix-touch-floors-settings, lot 4,
 * R1, R2; 781 px wide in a 390 phone's 334): `tor-tbl-rows
 * tor-tbl-rows-early` wears base.css's shared rule, the token's name with its
 * verb on a first line, each other column on a line with its word. THE
 * EARLY TIER, NOT THE 640 ONE the design first gave it ("428, in 428"):
 * read with its own rows (a name of five words, three scopes, two
 * projects, three dates) the table stood 781 px wide at 820, its Activity
 * column's three dates on one line; given room to wrap, about 460 px at its
 * columns' minimums (the prefix one word, the widest scope one chip), the
 * Activity column 54 wide on eleven lines; the rows read it whole. The
 * roles are WRITTEN here (table, rowgroup, row, columnheader, cell): a
 * changed display can drop them, and the head row is hidden from the eye
 * alone. Each cell says which it is (`tor-cell-name`, `tor-cell-fact` with
 * its column's word in `data-word`, `tor-cell-verb`). The lot's floors
 * (R3, R5): the band on Mint token, on the dialogs' verbs and on the
 * "agent guide" link, which is a block of its own and gets 12 px under its
 * paragraph; the band and 44 wide on Revoke. A fine pointer keeps every
 * box. From 1024 the table follows its own room too (openspec
 * fix-settings-small-defects, R4 to R6): the section's body names the
 * container `tbl-room` (781 px wide in 452 at 1024), base.css's third block
 * draws the same rows while it has less than 664 px, and this sheet's tier
 * rules repeat under it. The Activity cell's three dates wrap between each
 * other, with a gap, at every width (R5).
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { apiBase } from '@/lib/runtimeEnv'
import { docsHref } from '@/docs-links'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime, absTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import TorSection from '@/components/ui/TorSection.vue'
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
/** the one-time secret — shown exactly once, never refetched; while
 * it is set the reveal dialog is DIRTY (§7.3): Esc/Back/mask show the
 * inline ask instead of losing it (TorDialog focuses Done on open via
 * its autofocus pass — the one way out is reachable without hunting) */
const revealed = ref<{ token: string; name: string } | null>(null)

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
//     native confirm anywhere); the strip sits in place under the row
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
  <TorSection
    class="card"
    title="My tokens"
  >
    <template #aside>
      <button
        v-if="!unavailable"
        class="primary tor-hit"
        type="button"
        data-testid="pat-mint-open"
        @click="mintOpen = true"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Mint token
      </button>
    </template>
    <p class="hint">
      Personal access tokens are API keys capped at your own effective
      scopes at mint. The secret is shown exactly once.
    </p>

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
      <TorCopyButton
        :text="mcpUrl"
        aria-label="Copy MCP endpoint URL"
        data-testid="mcp-url-copy"
      />
    </div>
    <p
      v-if="!unavailable"
      class="mcp-hint"
    >
      Point MCP clients (Claude, Cursor, pi…) at this URL with a token from
      below, or with your single sign-on session when the server has one
      configured. See the <a
        :href="docsHref('myTokensMcp')"
        class="tor-hit"
        target="_blank"
        rel="noopener noreferrer"
      >agent guide</a>.
    </p>

    <p
      v-if="loading"
      class="state"
      aria-busy="true"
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
      class="tbl tor-tbl-rows tor-tbl-rows-early"
      role="table"
    >
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader">Name</th>
          <th role="columnheader">Prefix</th>
          <th role="columnheader">Scopes</th>
          <th role="columnheader">Projects</th>
          <th role="columnheader">Activity</th>
          <th role="columnheader"><span class="tor-sr">Revoke</span></th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <template
          v-for="t in tokens"
          :key="t.id"
        >
          <tr role="row">
            <td
              class="tname tor-cell-name"
              role="cell"
            >
              {{ t.name }}
            </td>
            <td
              class="tor-mono pfx tor-cell-fact"
              data-word="Prefix"
              role="cell"
            >
              {{ t.prefix }}…
            </td>
            <td
              class="scopes tor-cell-fact"
              data-word="Scopes"
              role="cell"
            >
              <span class="chips">
                <code
                  v-for="s in t.scopes"
                  :key="s"
                  class="scope tor-mono"
                >{{ s }}</code>
                <span
                  v-if="!t.scopes?.length"
                  class="sub"
                >all mine</span>
              </span>
            </td>
            <td
              class="scopes tor-cell-fact"
              data-word="Projects"
              role="cell"
            >
              <span class="chips">
                <span v-if="!t.projects?.length">all my projects</span>
                <code
                  v-for="p in t.projects"
                  :key="p"
                  class="scope tor-mono"
                >{{ p }}</code>
              </span>
            </td>
            <td
              class="act tor-cell-fact"
              data-word="Activity"
              role="cell"
            >
              <span class="flow">
                <span :title="absTime(t.created_at)">created {{ relTime(t.created_at) }}</span>
                <span v-if="t.last_used_at">· used {{ relTime(t.last_used_at) }}</span>
                <span v-if="t.expires_at">· expires {{ absTime(t.expires_at) }}</span>
              </span>
            </td>
            <td
              class="rm tor-cell-verb"
              role="cell"
            >
              <button
                v-if="confirmingId !== t.id"
                :ref="setRevokeTrigger(t.id)"
                class="iconbtn tor-hit"
                type="button"
                title="Revoke"
                :aria-label="`Revoke ${t.name}`"
                :data-testid="`pat-revoke-${t.id}`"
                :disabled="acting === t.id"
                @click="confirmingId = t.id"
              >
                <TorIcon
                  name="trash"
                  :size="14"
                />
              </button>
            </td>
          </tr>
          <tr
            v-if="confirmingId === t.id"
            class="confirm-row"
            role="row"
          >
            <td
              :colspan="6"
              role="cell"
            >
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

    <!-- mint dialog (TorDialog: transient by type — §7.4's ladder row
         for acting on a form; the stack owns Esc, focus and the mask) -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --> <!-- L19: the marker rides the tag line -->
    <TorDialog transient :open="mintOpen"
               title="Mint a personal token"
               :width="480"
               data-testid="pat-mint-dialog"
               @update:open="(v: boolean) => (mintOpen = v)"
    >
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
      <template #footer>
        <button
          class="ghost tor-hit"
          type="button"
          @click="mintOpen = false"
        >
          Cancel
        </button>
        <button
          class="primary tor-hit"
          type="button"
          :disabled="minting || !mintName.trim()"
          data-testid="pat-mint-submit"
          @click="mint"
        >
          {{ minting ? 'Minting…' : 'Mint' }}
        </button>
      </template>
    </TorDialog>

    <!-- the one-time reveal: TorDialog with a DIRTY guard (§7.3) — Esc,
         Back or a mask tap never drop the secret silently: the inline
         ask interposes ("Keep editing" declines) and Done is the clean
         way out. Done takes focus on entry (TorDialog's autofocus pass) -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --> <!-- L19: the marker rides the tag line -->
    <TorDialog transient :open="!!revealed"
               title="Token minted"
               :width="480"
               data-testid="pat-reveal"
               :dirty="() => !!revealed"
               dirty-label="The token is shown only once: close without saving it?"
               @update:open="(v: boolean) => { if (!v) revealed = null }"
    >
      <p class="onetime">
        This is the only time the full token is shown: store it now.
      </p>
      <div class="secretrow">
        <code class="secret tor-mono">{{ revealed?.token }}</code>
        <TorCopyButton
          :text="revealed?.token ?? ''"
          aria-label="Copy the token"
        />
      </div>
      <template #footer>
        <button
          class="primary tor-hit"
          type="button"
          autofocus
          data-testid="pat-reveal-done"
          @click="revealed = null"
        >
          Done
        </button>
      </template>
    </TorDialog>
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
  /* inline-block (audit S-C5, fix-audit-cluster-1): the floor sizes
   * block boxes — a bare inline link in the hint sentence stays 17px;
   * the two-word label makes the flow identical at fine pointers */
  display: inline-block;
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
/* the three dates wrap BETWEEN each other, with a gap (openspec
   fix-settings-small-defects, R5): the flow is a wrapping flex box at every
   width, each date one item, so the dot never glues itself to the word
   before it and Revoke stays in sight from 664 px of room. A date breaks
   inside itself only where its lane is narrower than the date (a phone of
   320, in the rows, where the cell wraps anywhere) */
.flow {
  display: flex;
  flex-wrap: wrap;
  column-gap: var(--tor-space-1);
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
}
.field small {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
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
/* the floor under a finger (openspec fix-touch-floors-settings, lot 4,
   R3 and R5). The "agent guide" link is laid out as a block of its own,
   so the walk reads it as a control: it takes the band, and its paragraph
   12 px of room under it, so the band never reaches the table's first
   verb. Revoke stands 44 wide by its box beside nothing to press (W),
   its height kept; the band is `tor-hit`'s. A fine pointer keeps every
   box. THE BLOCKS STAND LAST: the base rules they override (`.iconbtn`,
   `.scopes`) stand above, and at equal weight the later wins */
@media (pointer: coarse) {
  .mcp-hint {
    margin-bottom: var(--tor-space-3);
  }
  .iconbtn {
    min-width: 44px;
    justify-content: center;
  }
}
/* the row layout (below 1024): a fact's lane is the row's width, never
   the 200 px a table's Scopes cell was capped at; and the chips stand in
   ONE wrapper, the lane's single item, so a chip that does not fit wraps
   WHOLE under the first (each chip its own item would shrink and break
   letter by letter: the lane's `overflow-wrap: anywhere`); the Activity
   cell's three dates flow in one wrapper for the same reason. The wrappers
   are plain inline above the tier, where the table lays the cells out */
@media (max-width: 1023px) {
  .scopes {
    max-width: none;
  }
  .tor-cell-fact > .chips,
  .tor-cell-fact > .flow {
    flex: 1 1 0;
  }
  .tor-cell-fact > .chips {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 2px 4px;
  }
  .chips .scope {
    flex: none;
    margin: 0;
  }
}
/* the same from 1024 where the card has less than 664 px of room (openspec
   fix-settings-small-defects, R6): CSS cannot join a window's condition with
   a container's, so the declarations repeat, as base.css's do; a unit cell
   holds the two blocks equal (settingsTableRows.spec.ts) */
@media (min-width: 1024px) {
  @container tbl-room (width < 664px) {
    .scopes {
      max-width: none;
    }
    .tor-cell-fact > .chips,
    .tor-cell-fact > .flow {
      flex: 1 1 0;
    }
    .tor-cell-fact > .chips {
      display: flex;
      flex-wrap: wrap;
      align-items: baseline;
      gap: 2px 4px;
    }
    .chips .scope {
      flex: none;
      margin: 0;
    }
  }
}
</style>
