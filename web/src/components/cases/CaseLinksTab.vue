<script setup lang="ts">
/**
 * CaseLinksTab (openspec fix-case-view task 4): the case's typed
 * external links — the defects LinksTab's twin on the testcase-owner
 * extlink routes (GET/POST/DELETE/PATCH
 * /projects/{p}/testcases/{case}/extlinks; comments:write posts), minus
 * the tracker plane (the sync mapping is defect-owned in v1). Grouped
 * by the org registry (the same linkIdentity badges), the paste-URL add
 * bar with the type picker, the open/close lifecycle on stateful types.
 */
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { errorText } from '@/lib/errorText'
import { relTime } from '@/lib/format'

import { useToastStore } from '@/stores/toast'
import { groupLinks, type DefectLinkView, type LinkTypeView } from '@/components/defects/links'
import { safeHref } from '@/lib/safeUrl'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  caseId: string
  canWrite: boolean
}>()

const toast = useToastStore()

interface ExtlinksEnvelope {
  data: { links: DefectLinkView[]; types: LinkTypeView[] }
}

const links = ref<DefectLinkView[]>([])
const types = ref<LinkTypeView[]>([])
const loading = ref(false)
const error = ref<ReturnType<typeof errorText> | null>(null)
let seq = 0

async function load() {
  const my = ++seq
  loading.value = true
  error.value = null
  try {
    const env = await api<ExtlinksEnvelope>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/extlinks`,
    )
    if (my !== seq) return
    links.value = env.data?.links ?? []
    types.value = env.data?.types ?? []
  } catch (err) {
    if (my !== seq) return
    error.value = errorText(err)
  } finally {
    if (my === seq) loading.value = false
  }
}

onMounted(() => void load())

const groups = computed(() => groupLinks(links.value, types.value))
const pickerAsButtons = computed(() => types.value.length > 0 && types.value.length <= 5)
const selectedType = ref('')
const addType = computed(() => {
  if (selectedType.value && types.value.some((t) => t.key === selectedType.value)) {
    return selectedType.value
  }
  return types.value[0]?.key ?? 'other'
})

function typeOf(l: DefectLinkView): LinkTypeView | undefined {
  return types.value.find((t) => t.key === l.typeKey)
}

/** THE TYPE GATES THE LIFECYCLE (the defect plane's law, kept here): a
 *  row's state only exists while its TYPE carries it. */
function statefulRow(l: DefectLinkView): boolean {
  return (typeOf(l)?.hasState ?? false) && !!l.state
}

function stateLabel(l: DefectLinkView): string {
  if (!statefulRow(l)) return ''
  if (l.state === 'open' || l.state === 'closed') return l.state
  return l.state ?? ''
}

// --- the add bar -----------------------------------------------------------

const urlDraft = ref('')
const adding = ref(false)
const addError = ref('')

async function addUrl() {
  const url = urlDraft.value.trim()
  if (!url || adding.value) return
  adding.value = true
  addError.value = ''
  try {
    await api(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/extlinks`,
      { method: 'POST', body: { url, type: addType.value } },
    )
    toast.success('Link added')
    urlDraft.value = ''
    await load()
  } catch (err) {
    const { message, guidance } = errorText(err)
    addError.value = guidance ? `${message} ${guidance}` : message
  } finally {
    adding.value = false
  }
}

const stating = ref('')
const busy = ref('')

async function flipState(l: DefectLinkView, state: 'open' | 'closed') {
  if (stating.value || l.readOnly || busy.value) return
  stating.value = l.id
  try {
    await api(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/extlinks/${encodeURIComponent(l.id)}`,
      { method: 'PATCH', body: { state } },
    )
    toast.success(state === 'closed' ? 'Link closed' : 'Link reopened')
    await load()
  } catch (err) {
    toast.error(errorText(err).message)
  } finally {
    stating.value = ''
  }
}

async function remove(l: DefectLinkView) {
  if (busy.value) return
  busy.value = l.id
  try {
    await api(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/extlinks/${encodeURIComponent(l.id)}`,
      { method: 'DELETE' },
    )
    toast.success('Link removed')
    await load()
  } catch (err) {
    toast.error(errorText(err).message)
  } finally {
    busy.value = ''
  }
}
</script>

<template>
  <div
    class="lt"
    data-testid="case-links-tab"
  >
    <p
      v-if="error"
      class="lt-note"
    >
      {{ error.message }}
      <button
        class="ghost tor-hit"
        type="button"
        @click="load()"
      >
        Retry
      </button>
    </p>
    <template v-else>
      <form
        v-if="canWrite"
        class="lt-add"
        data-testid="case-links-add"
        @submit.prevent="addUrl"
      >
        <input
          v-model="urlDraft"
          class="lt-input"
          type="text"
          placeholder="Paste a URL to link (issue, spec, chat, dashboard)"
          aria-label="Paste a URL to link it"
          data-testid="case-links-url"
          :disabled="adding"
        >
        <div
          v-if="pickerAsButtons"
          class="lt-types"
          role="group"
          aria-label="Link type"
        >
          <button
            v-for="t in types"
            :key="t.key"
            class="lt-typebtn tor-hit"
            type="button"
            :class="{ on: t.key === addType }"
            :aria-pressed="t.key === addType"
            :disabled="adding"
            @click="selectedType = t.key"
          >
            <TorIcon
              :name="t.icon"
              :size="12"
            />{{ t.label }}
          </button>
        </div>
        <button
          class="lt-btn primary tor-hit"
          type="submit"
          :disabled="!urlDraft.trim() || adding"
          data-testid="case-links-add-btn"
        >
          {{ adding ? 'Linking…' : 'Link' }}
        </button>
      </form>
      <p
        v-if="addError"
        class="lt-err"
      >
        Link failed: {{ addError }}
      </p>

      <div
        v-if="groups.length"
        class="lt-groups"
        data-testid="case-links-list"
      >
        <section
          v-for="g in groups"
          :key="g.type.key"
          class="lt-group"
          :aria-label="`${g.type.label} links`"
        >
          <h4 class="lt-group-head">
            <TorIcon
              :name="g.type.icon"
              :size="14"
            />
            <span>{{ g.type.label }}</span>
            <span class="lt-group-count tor-nums">{{ g.links.length }}</span>
          </h4>
          <ul class="lt-list">
            <li
              v-for="l in g.links"
              :key="l.id"
              class="lt-row"
              :class="{ closed: statefulRow(l) && l.state === 'closed' }"
              :data-testid="`case-link-${l.id}`"
            >
              <TorIcon
                class="lt-typeglyph"
                :name="typeOf(l)?.icon ?? 'link'"
                :size="14"
              />
              <span class="lt-main">
                <a
                  v-if="safeHref(l.url)"
                  class="lt-ref tor-mono tor-hit"
                  :href="safeHref(l.url)"
                  target="_blank"
                  rel="noopener noreferrer"
                  :title="l.title || l.url"
                >{{ l.ref || l.url }}<span
                  v-if="l.title && l.ref"
                  class="lt-title"
                > · {{ l.title }}</span></a>
                <span
                  v-else
                  class="lt-ref tor-mono tor-hit"
                  :title="l.title || l.url"
                >{{ l.url }}</span>
                <span class="lt-meta">
                  <template v-if="stateLabel(l)">{{ stateLabel(l) }} · </template>
                  <template v-if="l.addedBy">{{ l.addedBy }} · </template>{{ relTime(l.addedAt) }} · <span
                    class="tor-mono"
                    :title="l.id"
                  >{{ shortId('link', l.id) }}</span>
                </span>
              </span>
              <span
                v-if="canWrite"
                class="lt-actions"
              >
                <button
                  v-if="(typeOf(l)?.hasState ?? false) && !l.readOnly && l.state !== 'closed'"
                  class="lt-iconbtn tor-hit"
                  type="button"
                  :disabled="stating === l.id || busy === l.id"
                  title="Mark this link closed (it stays visible, dimmed)"
                  aria-label="Mark this link closed"
                  @click="flipState(l, 'closed')"
                ><TorIcon
                  name="check"
                  :size="14"
                /></button>
                <button
                  v-if="(typeOf(l)?.hasState ?? false) && !l.readOnly && l.state === 'closed'"
                  class="lt-iconbtn tor-hit"
                  type="button"
                  :disabled="stating === l.id || busy === l.id"
                  title="Reopen this link"
                  aria-label="Reopen this link"
                  @click="flipState(l, 'open')"
                ><TorIcon
                  name="refresh"
                  :size="14"
                /></button>
                <a
                  v-if="safeHref(l.url)"
                  class="lt-iconbtn tor-hit"
                  :href="safeHref(l.url)"
                  target="_blank"
                  rel="noopener noreferrer"
                  title="Open the link in a new tab"
                  aria-label="Open the link in a new tab"
                ><TorIcon
                  name="external"
                  :size="14"
                /></a>
                <button
                  class="lt-iconbtn tor-hit"
                  type="button"
                  :disabled="busy === l.id"
                  title="Remove this link"
                  aria-label="Remove this link"
                  :data-testid="`case-link-remove-${l.id}`"
                  @click="remove(l)"
                ><TorIcon
                  name="x"
                  :size="14"
                /></button>
              </span>
            </li>
          </ul>
        </section>
      </div>
      <!-- the empty state is TorEmptyState (add-ui-page-anatomy task
           3.A2, L35's sole-content prong, design 3): the pane's one
           state, its testid kept -->
      <TorEmptyState
        v-else-if="!loading"
        title="No links yet"
        :hint="canWrite ? 'Paste a URL above to link an issue, spec or chat thread to this case.' : undefined"
        data-testid="case-links-empty"
      />
    </template>
  </div>
</template>

<style scoped>
.lt {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.lt-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.lt-add {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.lt-input {
  flex: 1;
  min-width: 200px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.lt-input::placeholder {
  color: var(--color-text-muted);
}
.lt-types {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
}
.lt-typebtn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;
  padding: 0 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
  cursor: pointer;
}
.lt-typebtn:hover:not(:disabled) {
  color: var(--color-text-primary);
}
.lt-typebtn.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.lt-btn {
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
.lt-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.lt-btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.lt-btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.lt-err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-sm);
}
.lt-group-head {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 2px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
.lt-group-count {
  color: var(--color-text-muted);
  font-weight: 400;
}
.lt-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.lt-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  min-width: 0;
}
.lt-row:hover {
  background: var(--color-control-bg-hover);
}
.lt-row.closed {
  opacity: 0.55;
}
.lt-typeglyph {
  color: var(--color-text-secondary);
  flex: none;
}
.lt-main {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  flex: 1;
}
.lt-ref {
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
a.lt-ref:hover {
  text-decoration: underline;
}
.lt-title {
  color: var(--color-text-primary);
  font-family: var(--tor-font-ui);
}
.lt-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.lt-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: none;
}
.lt-iconbtn {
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
.lt-iconbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.lt-iconbtn:disabled {
  opacity: 0.5;
  cursor: default;
}
.ghost {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-link-text);
  text-decoration: underline;
  cursor: pointer;
  font: inherit;
  font-size: inherit;
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* a wrapped add row keeps the chips' bands off the field */
  .lt-add {
    row-gap: var(--tor-space-3);
  }
  .lt-iconbtn {
    min-width: 44px;
  }
}
</style>
