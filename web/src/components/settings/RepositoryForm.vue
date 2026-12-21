<script setup lang="ts">
/**
 * RepositoryForm (openspec add-project-git-link, design §6.1): the
 * Settings page's Links topic at the project scope — THE PAIR on the
 * project row, set and cleared as a whole.
 *
 *   Provider  the NSelect (GitLab | GitHub); no value when the project
 *             has none
 *   Address   the ONE text field through TorInput
 *   Remove    the labelled act that clears the pair (the emptied
 *             address is NOT removal: a commit with an emptied address
 *             restores the stored value)
 *
 * AUTOSAVE through the Settings family's queue (autosave.ts): the pair
 * saves TOGETHER when either control commits (`change`: blur or Enter;
 * never per keystroke) and both hold a value; an incomplete pair writes
 * nothing and shows no error; a write held behind one in flight
 * composes from the live state and re-checks its gate when it runs.
 * A refused write shows the server's message verbatim in the alert
 * (role="alert"), marks the refused control `aria-invalid` through the
 * house rule in base.css (the address for the address refusals, the
 * provider for the provider ones — the message names its control), and
 * keeps the typed text.
 *
 * Read-only without `canMaintainProject` (collab.ts — the server's
 * project-settings:write mirror): both controls disabled, the remove
 * action absent, the caption `Maintainer role required`; an absent
 * profile fails closed. Tokens only.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { errorText } from '@/lib/errorText'
import { canMaintainProject } from '@/lib/collab'
import { useAuthStore } from '@/stores/auth'
import TorInput from '@/components/ui/TorInput.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useWriteQueue } from './autosave'

const props = defineProps<{ project: string }>()

const auth = useAuthStore()
const queue = useWriteQueue()
const loading = ref(true)
/** the last refused write's message, verbatim (the fields keep their text) */
const saveError = ref('')
/** which control the server refused: '' | 'url' | 'provider' */
const invalidControl = ref<'' | 'url' | 'provider'>('')

/** the stored pair ('' when the project has none) */
const storedUrl = ref('')
const storedProvider = ref('')
/** the editor's working copy */
const url = ref('')
const provider = ref<string | null>(null)

const hasRepo = computed(() => storedUrl.value !== '')
/** fail closed: an absent profile is a read-only section */
const canEdit = computed(() => canMaintainProject(auth.profile, props.project))

const PROVIDERS = [
  { label: 'GitLab', value: 'gitlab' },
  { label: 'GitHub', value: 'github' },
]

async function load(seed = true): Promise<void> {
  if (seed) loading.value = true
  try {
    const res = await api<{ data?: { repo?: { url: string; provider: string } } }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}`,
    )
    const repo = res.data?.repo
    storedUrl.value = repo?.url ?? ''
    storedProvider.value = repo?.provider ?? ''
    if (seed) {
      url.value = storedUrl.value
      provider.value = storedProvider.value || null
    }
  } catch {
    // an unreadable project read leaves the section empty, not broken
    storedUrl.value = ''
    storedProvider.value = ''
  } finally {
    loading.value = false
  }
}

/** the pair is complete: both controls hold a value */
function pairComplete(): boolean {
  return url.value.trim() !== '' && provider.value !== null && provider.value !== ''
}

/** a provider refusal (R12, R13): the message names the provider or the
 *  known host; every other refusal is the address's */
function refusalTargetsProvider(message: string): boolean {
  return message.startsWith('The provider must be') || message.startsWith('The host "')
}

/** either control's commit: one PUT of the pair (autosave's law: the
 *  gate here keeps an incomplete pair from being held; the gate INSIDE
 *  re-checks when the write runs) */
function commit(): void {
  if (!canEdit.value || loading.value || !pairComplete()) return
  queue.run(async () => {
    if (!canEdit.value || !pairComplete()) return
    saveError.value = ''
    invalidControl.value = ''
    try {
      const res = await api<{ data: { url: string; provider: string } }>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/repo`,
        { method: 'PUT', body: { url: url.value, provider: provider.value } },
      )
      // the server's normalized pair is the truth; the field takes it
      storedUrl.value = res.data.url
      storedProvider.value = res.data.provider
      url.value = res.data.url
      provider.value = res.data.provider
    } catch (err) {
      const { message } = errorText(err)
      saveError.value = message
      invalidControl.value = refusalTargetsProvider(message) ? 'provider' : 'url'
    }
  })
}

/** an emptied address restores the stored value (removal is the button) */
function commitAddress(): void {
  if (url.value.trim() === '' && hasRepo.value) {
    url.value = storedUrl.value
    return
  }
  commit()
}

/** the labelled act: DELETE clears the pair (the server answers 204 for
 *  a project without one too — no second guessing here) */
async function remove(): Promise<void> {
  if (!canEdit.value) return
  saveError.value = ''
  invalidControl.value = ''
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/repo`, { method: 'DELETE' })
    storedUrl.value = ''
    storedProvider.value = ''
    url.value = ''
    provider.value = null
  } catch (err) {
    saveError.value = errorText(err).message
  }
}

onMounted(() => load())
watch(() => props.project, () => load())
</script>

<template>
  <section
    class="repo-card"
    data-testid="repo-form"
    aria-labelledby="repo-form-title"
  >
    <TorPaneHeader
      id="repo-form-title"
      title="Repository"
      :level="2"
    />
    <p class="hint">
      Link every test run's commit, branch and merge request to this project's repository.
      Paste the repository's web address and pick its provider; each change saves at once.
    </p>

    <p
      v-if="loading"
      class="hint"
      data-testid="repo-loading"
    >
      Loading…
    </p>
    <template v-else>
      <div class="field">
        <label
          class="field-label"
          for="repo-provider"
        >Provider</label>
        <NSelect
          v-model:value="provider"
          :options="PROVIDERS"
          :disabled="!canEdit"
          placeholder="Pick a provider"
          size="small"
          :aria-invalid="invalidControl === 'provider' ? 'true' : undefined"
          aria-label="Provider"
          data-testid="repo-provider"
          @update:value="commit"
        />
      </div>

      <div class="field">
        <label
          class="field-label"
          for="repo-url"
        >Repository address</label>
        <TorInput
          id="repo-url"
          v-model="url"
          class="tor-mono"
          placeholder="https://git.example.com/team/project"
          :disabled="!canEdit"
          :aria-invalid="invalidControl === 'url' ? 'true' : undefined"
          data-testid="repo-url"
          @change="commitAddress"
        />
      </div>

      <p
        v-if="saveError"
        class="save-error"
        role="alert"
        data-testid="repo-save-error"
      >
        {{ saveError }}
      </p>

      <div
        v-if="canEdit && hasRepo"
        class="actions"
      >
        <button
          type="button"
          class="quiet"
          data-testid="repo-remove"
          @click="remove"
        >
          Remove repository
        </button>
      </div>
      <p
        v-else-if="!canEdit"
        class="hint"
        data-testid="repo-readonly"
      >
        Maintainer role required
      </p>
    </template>
  </section>
</template>

<style scoped>
.repo-card {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  box-shadow: var(--tor-shadow-sm);
}
.hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 68ch;
}
.field {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  max-width: 34rem;
}
.field-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.save-error {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-intent-danger-text);
  max-width: 68ch;
}
.actions {
  display: flex;
}
.quiet {
  border: none;
  background: none;
  padding: 0;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  cursor: pointer;
  text-decoration: underline;
  text-underline-offset: 2px;
}
.quiet:hover {
  color: var(--color-text-secondary);
}
.quiet:focus-visible {
  outline: var(--tor-focus-width) solid var(--color-focus-ring);
  outline-offset: var(--tor-focus-offset);
}
</style>
