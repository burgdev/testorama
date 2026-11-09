<script setup lang="ts">
/**
 * IssuesTab (DETAIL V2 §3.3, F5): the defect's issue links — the list
 * (tracker glyph, ref, title, source, state, addedBy · when, open +
 * Remove with undo), the paste-URL add bar, the Create issue tracker
 * picker, and the Copy issue text composer dialog (opened here and
 * from the action bar's ⋯ — the owner asked for a dialog there).
 *
 * The API is live: GET/POST/DELETE /defects/{id}/issues,
 * POST /defects/{id}/issues/create, GET /defects/{id}/issue-draft.
 * On a create 409 the tracker config guidance surfaces in the view's
 * strip slot (one honest line, never a silent nothing).
 */
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import type { DefectIssueView } from '@/components/defects/issues'
import { errorText } from '@/lib/errorText'
import { relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'
import { safeHref } from '@/lib/safeUrl'

const props = defineProps<{
  project: string
  defectId: string
  /** the view's issues feed (one fetch serves this tab, the rail line
   *  and the tab badge) */
  issues: DefectIssueView[]
  /** the project's tracker definitions (the Create picker's feed) */
  trackerNames: string[]
  /** the id of the in-flight action (disables its row controls) */
  acting?: string
}>()

const emit = defineEmits<{
  /** a link was added or removed: the view refetches its issues feed */
  changed: []
  /** Remove (T1, 6 s undo — the view owns the deferred engine) */
  remove: [issue: DefectIssueView]
  /** Create issue ▾ / the picker: file in this tracker */
  create: [tracker: string]
  /** Copy issue text… (the composer dialog opens on the view) */
  compose: []
}>()

const toast = useToastStore()

// --- the paste-URL add bar --------------------------------------------------------

const urlDraft = ref('')
const adding = ref(false)
const addError = ref('')

async function addUrl() {
  const url = urlDraft.value.trim()
  if (!url || adding.value) return
  adding.value = true
  addError.value = ''
  try {
    await api(`/api/v1/projects/${props.project}/defects/${props.defectId}/issues`, {
      method: 'POST',
      body: { url },
    })
    toast.success('Issue linked.')
    urlDraft.value = ''
    emit('changed')
  } catch (err) {
    // guidance rides along (errorText): the add bar's one honest line
    const { message, guidance } = errorText(err)
    addError.value = guidance ? `${message} ${guidance}` : message
  } finally {
    adding.value = false
  }
}

// --- the list ---------------------------------------------------------------------

function trackerIcon(tracker: string): string {
  if (tracker === 'github' || tracker === 'gitlab') return tracker
  return 'link'
}

function sourceLabel(i: DefectIssueView): string {
  return i.source === 'tracker' ? 'created' : 'manual'
}

const firstTrackerName = computed(() => props.trackerNames[0] ?? '')
</script>

<template>
  <div
    class="iss"
    data-testid="issues-tab"
  >
    <!-- the add bar: paste a URL, create in a tracker, copy the text -->
    <div class="iss-bar">
      <form
        class="iss-add"
        @submit.prevent="addUrl"
      >
        <input
          v-model="urlDraft"
          class="iss-input"
          type="text"
          placeholder="Paste an issue URL"
          aria-label="Paste an issue URL to link it"
          data-testid="issues-url-input"
          :disabled="adding"
        >
        <button
          class="btn primary"
          type="submit"
          :disabled="!urlDraft.trim() || adding"
          data-testid="issues-url-add"
        >
          {{ adding ? 'Linking…' : 'Link issue' }}
        </button>
      </form>
      <details
        v-if="trackerNames.length"
        class="iss-menu"
        data-testid="issues-create-menu"
      >
        <summary class="btn ghost menu-btn">
          Create issue <span
            class="caret"
            aria-hidden="true"
          ><TorIcon
            name="chevron-down"
            :size="11"
          /></span>
        </summary>
        <div class="iss-menu-list">
          <button
            v-for="t in trackerNames"
            :key="t"
            class="btn ghost menu-item"
            type="button"
            :data-testid="`issues-create-${t}`"
            @click="emit('create', t)"
          >
            Create in {{ t }}
          </button>
        </div>
      </details>
      <button
        class="btn ghost"
        type="button"
        data-testid="issues-compose"
        @click="emit('compose')"
      >
        Copy issue text…
      </button>
    </div>
    <p
      v-if="addError"
      class="iss-err"
      data-testid="issues-add-error"
    >
      Link failed: {{ addError }}
      <button
        class="iss-dismiss"
        type="button"
        aria-label="Dismiss the error"
        @click="addError = ''"
      >
        <TorIcon
          name="x"
          :size="12"
        />
      </button>
    </p>

    <!-- the list -->
    <ul
      v-if="issues.length"
      class="iss-list"
      data-testid="issues-list"
    >
      <li
        v-for="i in issues"
        :key="i.id"
        class="iss-row"
        :data-testid="`issue-row-${i.id}`"
      >
        <TorIcon
          class="iss-glyph"
          :name="trackerIcon(i.tracker)"
          :size="14"
        />
        <span class="iss-main">
          <a
            v-if="safeHref(i.url)"
            class="iss-ref tor-mono"
            :href="safeHref(i.url)"
            target="_blank"
            rel="noopener noreferrer"
            :title="i.title || i.url"
          >{{ i.issueRef || i.url }}<span
            v-if="i.title"
            class="iss-title"
          > · {{ i.title }}</span></a>
          <span
            v-else
            class="iss-ref tor-mono"
            :title="i.title || i.url"
          >{{ i.issueRef || i.url }}<span
            v-if="i.title"
            class="iss-title"
          > · {{ i.title }}</span></span>
          <span class="iss-meta">
            {{ sourceLabel(i) }}<template v-if="i.state"> · {{ i.state }}</template>
            <template v-if="i.addedBy"> · {{ i.addedBy }}</template> · {{ relTime(i.addedAt) }}
          </span>
        </span>
        <span class="iss-actions">
          <a
            v-if="safeHref(i.url)"
            class="iss-iconbtn"
            :href="safeHref(i.url)"
            target="_blank"
            rel="noopener noreferrer"
            title="Open the issue in its tracker"
            aria-label="Open the issue in its tracker"
          ><TorIcon
            name="external"
            :size="13"
          /></a>
          <button
            class="iss-iconbtn"
            type="button"
            :disabled="acting === i.id"
            title="Remove this link (undo holds 6 seconds)"
            aria-label="Remove this issue link"
            :data-testid="`issue-remove-${i.id}`"
            @click="emit('remove', i)"
          ><TorIcon
            name="x"
            :size="13"
          /></button>
        </span>
      </li>
    </ul>

    <!-- the empty state (teaches; the add bar above is the teal action) -->
    <div
      v-else
      class="iss-empty"
      data-testid="issues-empty"
    >
      <p class="iss-empty-line">
        No issues linked. Paste a URL<template v-if="firstTrackerName">
          , or create one in {{ firstTrackerName }}
        </template>.
      </p>
    </div>
  </div>
</template>

<style scoped>
.iss {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding-bottom: var(--tor-space-4);
  min-width: 0;
}
.iss-bar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.iss-add {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
  min-width: min(340px, 100%);
}
.iss-input {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.iss-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.iss-input::placeholder {
  color: var(--color-text-muted);
}
.btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.btn.ghost {
  background: none;
}
.iss-menu {
  position: relative;
}
.menu-btn {
  list-style: none;
  display: inline-flex;
  align-items: center;
}
.menu-btn::-webkit-details-marker {
  display: none;
}
.caret {
  color: var(--color-text-muted);
}
.iss-menu-list {
  position: absolute;
  left: 0;
  top: calc(100% + 4px);
  z-index: 20;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 180px;
  padding: 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, var(--tor-radius-control));
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.iss-menu-list .btn {
  justify-content: flex-start;
  border: 0;
  width: 100%;
}
.iss-err {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  margin: 0;
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-sm);
}
.iss-dismiss {
  border: 0;
  background: none;
  color: inherit;
  font-size: var(--tor-text-base);
  line-height: 1;
  cursor: pointer;
}
/* the list */
.iss-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.iss-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  min-width: 0;
}
.iss-row:hover {
  background: var(--color-control-bg-hover);
}
.iss-glyph {
  color: var(--color-text-secondary);
  flex: none;
}
.iss-main {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  flex: 1;
}
.iss-ref {
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
a.iss-ref:hover {
  text-decoration: underline;
}
.iss-title {
  color: var(--color-text-primary);
  font-family: var(--tor-font-ui);
}
.iss-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.iss-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: none;
}
.iss-iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
  text-decoration: none;
}
.iss-iconbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.iss-iconbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.iss-iconbtn:disabled {
  opacity: 0.5;
  cursor: default;
}
/* the empty state */
.iss-empty {
  padding: var(--tor-space-4) 0;
}
.iss-empty-line {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>
