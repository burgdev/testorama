<script setup lang="ts">
/**
 * LinksTab (add-defect-typed-links task 4b, the Issues → Links
 * generalization): the defect's typed external links, grouped by the
 * org registry (issue first; closed stay visible, dimmed), the
 * paste-URL add bar with the type picker (buttons when the registry
 * is small, a select when it grows), the open/close lifecycle on
 * manual rows (tracker rows carry read-only state in v1), and the
 * issue-plane actions that stay: the Create-issue tracker picker and
 * the Copy issue text composer dialog (opened here and from the
 * action bar's ⋯).
 *
 * The API is live: GET/POST/DELETE /defects/{id}/extlinks,
 * PATCH /defects/{id}/extlinks/{name} {state}, plus the legacy
 * POST /defects/{id}/issues/create. The view feeds one fetch (links +
 * the registry) to this tab, the rail line and the tab badge (open
 * issue-type links only — the count law).
 */
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import type { DefectLinkView, LinkTypeView } from '@/components/defects/links'
import { groupLinks, linkLabel } from '@/components/defects/links'
import { errorText } from '@/lib/errorText'
import { relTime } from '@/lib/format'

import { useToastStore } from '@/stores/toast'
import { NSelect } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import { safeHref } from '@/lib/safeUrl'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  defectId: string
  /** the view's links feed (one fetch serves this tab, the rail line
   *  and the tab badge) */
  links: DefectLinkView[]
  /** the org's link-type registry in render order (rides the same
   *  envelope — the tab never fetches it alone) */
  types: LinkTypeView[]
  /** the project's tracker definitions (the Create picker's feed) */
  trackerNames: string[]
  /** the id of the in-flight action (disables its row controls) */
  acting?: string
}>()

const emit = defineEmits<{
  /** a link was added, removed or re-stated: the view refetches its feed */
  changed: []
  /** Remove (T1, 6 s undo — the view owns the deferred engine) */
  remove: [link: DefectLinkView]
  /** Create issue ▾ / the picker: file in this tracker */
  create: [tracker: string]
  /** Copy issue text… (the composer dialog opens on the view) */
  compose: []
}>()

const toast = useToastStore()

// --- the registry's rendering model -----------------------------------------

/** the groups in registry order, unknown keys in the trailing Other */
const groups = computed(() => groupLinks(props.links, props.types))

/** buttons-when-room: a small registry renders as toggle buttons in the
 *  add bar; a grown one (> 5) falls back to a select so the bar never
 *  wraps into noise (the ruling's group-by rule). */
const pickerAsButtons = computed(() => props.types.length > 0 && props.types.length <= 5)

const selectedType = ref('')
/** the effective add type: the explicit pick, else the first registry
 *  key (issue in the seed order — the owner's default) */
const addType = computed(() => {
  if (selectedType.value && props.types.some((t) => t.key === selectedType.value)) {
    return selectedType.value
  }
  return props.types[0]?.key ?? 'other'
})

function typeOf(l: DefectLinkView): LinkTypeView | undefined {
  return props.types.find((t) => t.key === l.typeKey)
}

// --- the paste-URL add bar ----------------------------------------------------

const urlDraft = ref('')
const adding = ref(false)
const addError = ref('')

async function addUrl() {
  const url = urlDraft.value.trim()
  if (!url || adding.value) return
  adding.value = true
  addError.value = ''
  try {
    await api(`/api/v1/projects/${props.project}/defects/${props.defectId}/extlinks`, {
      method: 'POST',
      body: { url, type: addType.value },
    })
    toast.success('Link added.')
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

// --- the open/close lifecycle (the owner's closed-button ask) -----------------

const stating = ref('')

async function flipState(l: DefectLinkView, state: 'open' | 'closed') {
  if (stating.value || l.readOnly) return
  stating.value = l.id
  try {
    await api(
      `/api/v1/projects/${props.project}/defects/${props.defectId}/extlinks/${l.id}`,
      { method: 'PATCH', body: { state } },
    )
    toast.success(state === 'closed' ? 'Link closed.' : 'Link reopened.')
    emit('changed')
  } catch (err) {
    const { message, guidance } = errorText(err)
    toast.error(guidance ? `${message} ${guidance}` : message)
  } finally {
    stating.value = ''
  }
}

// --- row meta ------------------------------------------------------------------

/** the tracker glyph beside the type icon: only issue-plane rows carry
 *  one (github/gitlab from the parse; tracker rows carry their def) */
function trackerGlyph(l: DefectLinkView): string {
  if (l.tracker === 'github' || l.tracker === 'gitlab') return l.tracker
  return ''
}

function sourceLabel(l: DefectLinkView): string {
  return l.source === 'tracker' ? 'synced' : 'manual'
}

/** THE TYPE GATES THE LIFECYLOCLE (review must-fix's UI guard): a
 *  row's state only exists while its TYPE carries the lifecycle — a
 *  re-typed row (or a registry PUT flipping hasState off under live
 *  rows) renders with NO state word, NO dimming and no reopen trap,
 *  whatever stale bytes the wire carried. */
function statefulRow(l: DefectLinkView): boolean {
  return (typeOf(l)?.hasState ?? false) && l.state !== ''
}

/** the honest state word: our lifecycle vocabulary, or the tracker's
 *  raw state verbatim (read-only, still information) */
function stateLabel(l: DefectLinkView): string {
  if (!statefulRow(l)) return ''
  if (l.state === 'open') return 'open'
  if (l.state === 'closed') return 'closed'
  return l.state || ''
}

/** NSelect's option model for the grown-registry picker */
const typeOptions = computed(() =>
  props.types.map((t) => ({ label: t.label, value: t.key })))

const firstTrackerName = computed(() => props.trackerNames[0] ?? '')
</script>

<template>
  <div
    class="lks"
    data-testid="links-tab"
  >
    <!-- the add bar: paste a URL, pick its type, create in a tracker, copy the text -->
    <div class="lks-bar">
      <form
        class="lks-add"
        @submit.prevent="addUrl"
      >
        <input
          v-model="urlDraft"
          class="lks-input"
          type="text"
          :placeholder="`Paste a URL to link as ${types.find((t) => t.key === addType)?.label ?? 'a link'}`"
          aria-label="Paste a URL to link it"
          data-testid="links-url-input"
          :disabled="adding"
        >
        <div
          v-if="pickerAsButtons"
          class="lks-types"
          role="group"
          aria-label="Link type"
          data-testid="links-type-buttons"
        >
          <button
            v-for="t in types"
            :key="t.key"
            class="lks-typebtn tor-hit"
            type="button"
            :class="{ on: t.key === addType }"
            :aria-pressed="t.key === addType"
            :data-testid="`links-type-${t.key}`"
            :disabled="adding"
            @click="selectedType = t.key"
          >
            <TorIcon
              :name="t.icon"
              :size="12"
            />{{ t.label }}
          </button>
        </div>
        <NSelect
          v-else
          class="lks-select"
          :value="addType"
          :options="typeOptions"
          size="small"
          data-testid="links-type-select"
          aria-label="Link type"
          style="width: 150px"
          :disabled="adding"
          @update:value="(v: string | null) => (selectedType = v ?? '')"
        />
        <button
          class="btn primary tor-hit"
          type="submit"
          :disabled="!urlDraft.trim() || adding"
          data-testid="links-url-add"
        >
          {{ adding ? 'Linking…' : 'Link' }}
        </button>
      </form>
      <details
        v-if="trackerNames.length"
        class="lks-menu"
        data-testid="links-create-menu"
      >
        <summary class="btn ghost menu-btn tor-hit">
          Create issue <span
            class="caret"
            aria-hidden="true"
          ><TorIcon
            name="chevron-down"
            :size="12"
          /></span>
        </summary>
        <div class="lks-menu-list">
          <button
            v-for="t in trackerNames"
            :key="t"
            class="btn ghost menu-item"
            type="button"
            :data-testid="`links-create-${t}`"
            @click="emit('create', t)"
          >
            Create in {{ t }}
          </button>
        </div>
      </details>
      <button
        class="btn ghost tor-hit"
        type="button"
        data-testid="links-compose"
        @click="emit('compose')"
      >
        Copy issue text…
      </button>
    </div>
    <p
      v-if="addError"
      class="lks-err"
      data-testid="links-add-error"
    >
      Link failed: {{ addError }}
      <button
        class="lks-dismiss tor-hit"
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

    <!-- the grouped list: registry order, closed rows stay visible -->
    <div
      v-if="groups.length"
      class="lks-groups"
      data-testid="links-list"
    >
      <section
        v-for="g in groups"
        :key="g.type.key"
        class="lks-group"
        :data-testid="`links-group-${g.type.key}`"
        :aria-label="`${g.type.label} links`"
      >
        <h4 class="lks-group-head">
          <TorIcon
            :name="g.type.icon"
            :size="14"
          />
          <span class="lks-group-label">{{ g.type.label }}</span>
          <span class="lks-group-count">{{ g.links.length }}</span>
        </h4>
        <ul class="lks-list">
          <li
            v-for="l in g.links"
            :key="l.id"
            class="lks-row"
            :class="{ closed: statefulRow(l) && l.state === 'closed' }"
            :data-testid="`link-row-${l.id}`"
            :title="l.id"
          >
            <span class="lks-glyphs">
              <TorIcon
                class="lks-typeglyph"
                :name="typeOf(l)?.icon ?? 'link'"
                :size="14"
              />
              <TorIcon
                v-if="trackerGlyph(l)"
                class="lks-trackerglyph"
                :name="trackerGlyph(l)"
                :size="12"
                :title="l.tracker"
              />
            </span>
            <span class="lks-main">
              <a
                v-if="safeHref(l.url)"
                class="lks-ref tor-mono tor-hit"
                :href="safeHref(l.url)"
                target="_blank"
                rel="noopener noreferrer"
                :title="l.title || l.url"
              >{{ linkLabel(l) }}<span
                v-if="l.title && l.ref"
                class="lks-title"
              > · {{ l.title }}</span></a>
              <span
                v-else
                class="lks-ref tor-mono tor-hit"
                :title="l.title || l.url"
              >{{ linkLabel(l) }}<span
                v-if="l.title && l.ref"
                class="lks-title"
              > · {{ l.title }}</span></span>
              <span class="lks-meta">
                {{ sourceLabel(l) }}<template v-if="stateLabel(l)">
                  · <span
                    class="lks-state"
                    :class="{ isclosed: l.state === 'closed' }"
                  >{{ stateLabel(l) }}</span>
                </template>
                <template v-if="l.addedBy"> · {{ l.addedBy }}</template> · {{ relTime(l.addedAt) }} · <span
                  class="tor-mono"
                  :title="l.id"
                >{{ shortId('link', l.id) }}</span>
              </span>
            </span>
            <span class="lks-actions">
              <button
                v-if="(typeOf(l)?.hasState ?? false) && !l.readOnly && l.state !== 'closed'"
                class="lks-iconbtn tor-hit"
                type="button"
                :disabled="stating === l.id || acting === l.id"
                title="Mark this link closed (it stays visible, dimmed)"
                aria-label="Mark this link closed"
                :data-testid="`link-close-${l.id}`"
                @click="flipState(l, 'closed')"
              ><TorIcon
                name="check"
                :size="14"
              /></button>
              <button
                v-if="(typeOf(l)?.hasState ?? false) && !l.readOnly && l.state === 'closed'"
                class="lks-iconbtn tor-hit"
                type="button"
                :disabled="stating === l.id || acting === l.id"
                title="Reopen this link"
                aria-label="Reopen this link"
                :data-testid="`link-reopen-${l.id}`"
                @click="flipState(l, 'open')"
              ><TorIcon
                name="refresh"
                :size="14"
              /></button>
              <a
                v-if="safeHref(l.url)"
                class="lks-iconbtn tor-hit"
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
                class="lks-iconbtn tor-hit"
                type="button"
                :disabled="acting === l.id"
                title="Remove this link (undo holds 6 seconds)"
                aria-label="Remove this link"
                :data-testid="`link-remove-${l.id}`"
                @click="emit('remove', l)"
              ><TorIcon
                name="x"
                :size="14"
              /></button>
            </span>
          </li>
        </ul>
      </section>
    </div>

    <!-- the empty state on TorEmptyState (add-ui-page-anatomy task 2.B,
         D12/L35: the paragraph was the root's only child); it teaches:
         the add bar above is the teal action. The testid stays -->
    <TorEmptyState
      v-else
      class="lks-empty"
      data-testid="links-empty"
      title="No links yet"
      :hint="firstTrackerName ? `Paste a URL, or create an issue in ${firstTrackerName}.` : 'Paste a URL.'"
    />
  </div>
</template>

<style scoped>
.lks {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.lks-bar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.lks-add {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
  min-width: min(340px, 100%);
  flex-wrap: wrap;
}
.lks-input {
  flex: 1;
  min-width: 180px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.lks-input::placeholder {
  color: var(--color-text-muted);
}
.lks-types {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
}
.lks-typebtn {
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
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.lks-typebtn:hover:not(:disabled) {
  color: var(--color-text-primary);
}
.lks-typebtn.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.lks-select {
  width: 150px;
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
.lks-menu {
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
.lks-menu-list {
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
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.lks-menu-list .btn {
  justify-content: flex-start;
  border: 0;
  width: 100%;
}
.lks-err {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  margin: 0;
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-sm);
}
.lks-dismiss {
  border: 0;
  background: none;
  color: inherit;
  font-size: var(--tor-text-base);
  line-height: 1;
  cursor: pointer;
}
/* the grouped list */
.lks-group {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.lks-group-head {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 2px;
  color: var(--color-text-secondary);
  /* the R12 head law: sm 600, sentence case, no tracking — never
   * uppercase small caps */
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.lks-group-count {
  color: var(--color-text-muted);
  font-weight: 400;
}
.lks-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.lks-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  min-width: 0;
}
.lks-row:hover {
  background: var(--color-control-bg-hover);
}
/* the closed-button ask: closed stays visible, dimmed — never hidden */
.lks-row.closed {
  opacity: 0.55;
}
.lks-row.closed .lks-ref {
  color: var(--color-text-secondary);
}
.lks-glyphs {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex: none;
  width: 20px;
  justify-content: center;
}
.lks-typeglyph {
  color: var(--color-text-secondary);
  flex: none;
}
.lks-trackerglyph {
  color: var(--color-text-muted);
  flex: none;
}
.lks-main {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  flex: 1;
}
.lks-ref {
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
a.lks-ref:hover {
  text-decoration: underline;
}
.lks-title {
  color: var(--color-text-primary);
  font-family: var(--tor-font-ui);
}
.lks-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.lks-state {
  font-weight: 500;
}
.lks-state.isclosed {
  color: var(--color-text-secondary);
}
.lks-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: none;
}
.lks-iconbtn {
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
.lks-iconbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.lks-iconbtn:disabled {
  opacity: 0.5;
  cursor: default;
}
/* the empty state */
/* the empty state is TorEmptyState's (its own padding, watermark and
 * copy rules): the host adds nothing */
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* wrapped rows of the field, the type chips and the verbs stand far
   * enough apart that no band takes a neighbour's tap */
  .lks-add {
    row-gap: var(--tor-space-3);
  }
  .lks-bar {
    row-gap: var(--tor-space-4);
  }
  .lks-iconbtn {
    min-width: 44px;
  }
  /* the tracker menu's verbs are stacked rows: the box is the floor */
  .lks-menu-list .btn {
    min-height: 44px;
  }
}
</style>
