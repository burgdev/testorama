<script setup lang="ts">
/**
 * Saved filters: apply (chips sync via URL), favorite toggle, save current,
 * rename + delete. CRUD through /api/v1/projects/{p}/filters (spec 04);
 * validated RSQL on save — server errors surface as toasts.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { SavedFilter } from '@/api/types'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useFocusTrap } from '@/composables/useFocusTrap'
import TorIcon from './TorIcon.vue'

const props = defineProps<{ filter: string }>()
const emit = defineEmits<{
  /** one event per apply: the parent patches {filter, saved} in a single
   *  navigation so neither half clobbers the other (see TestRunsView). */
  apply: [filter: SavedFilter]
}>()

const route = useRoute()
const toast = useToastStore()
const open = ref(false)
const rootEl = ref<HTMLElement | null>(null)
const panelEl = ref<HTMLElement | null>(null)

// ux-overhaul F3 (the overlay half of major #10): the panel runs the
// focus-trap contract — focus lands inside on open, Tab wraps, Esc and
// a click outside close, focus returns to the trigger
const { rememberTrigger, focusPanel, restoreTrigger, trapTab } = useFocusTrap({
  panel: panelEl,
  active: () => open.value,
  onEscape: () => close(),
})

function openPanel() {
  rememberTrigger()
  open.value = true
  void focusPanel()
}

function close() {
  open.value = false
  restoreTrigger()
}

/** click-outside closes (the panel is a popover, not a modal) */
function onDocPointerdown(e: PointerEvent) {
  if (!open.value) return
  if (!rootEl.value?.contains(e.target as Node)) close()
}
onMounted(() => document.addEventListener('pointerdown', onDocPointerdown))
onBeforeUnmount(() => document.removeEventListener('pointerdown', onDocPointerdown))
const filters = ref<SavedFilter[]>([])
const loading = ref(false)
const saving = ref(false)
const newName = ref('')
const renaming = ref<SavedFilter | null>(null)
const renameValue = ref('')

const project = computed(() => (route.params.project as string) ?? '')

async function load() {
  loading.value = true
  try {
    const env = await api<{ data: SavedFilter[] }>(`/api/v1/projects/${project.value}/filters`)
    filters.value = env.data
  } catch (err) {
    toast.error(failText('Saved filters are unavailable', err))
  } finally {
    loading.value = false
  }
}
onMounted(load)

function apply(f: SavedFilter) {
  emit('apply', f)
  close()
}

async function save() {
  const name = newName.value.trim()
  if (!name || !props.filter.trim()) return
  saving.value = true
  try {
    await api(`/api/v1/projects/${project.value}/filters`, {
      method: 'POST',
      body: { name, filter: props.filter, favorite: false },
    })
    newName.value = ''
    toast.success(`Saved filter "${name}"`)
    await load()
  } catch (err) {
    toast.error(failText('Filter not saved', err))
  } finally {
    saving.value = false
  }
}

async function toggleFav(f: SavedFilter) {
  try {
    await api(`/api/v1/projects/${project.value}/filters/${f.id}`, {
      method: 'PUT',
      body: { favorite: !f.favorite },
    })
    f.favorite = !f.favorite
  } catch (err) {
    toast.error(failText('Filter not updated', err))
  }
}

async function remove(f: SavedFilter) {
  try {
    await api(`/api/v1/projects/${project.value}/filters/${f.id}`, { method: 'DELETE' })
    filters.value = filters.value.filter((x) => x.id !== f.id)
  } catch (err) {
    toast.error(failText('Filter not deleted', err))
  }
}

function startRename(f: SavedFilter) {
  renaming.value = f
  renameValue.value = f.name
}

async function commitRename() {
  const f = renaming.value
  if (!f) return
  const name = renameValue.value.trim()
  renaming.value = null
  if (!name || name === f.name) return
  try {
    await api(`/api/v1/projects/${project.value}/filters/${f.id}`, {
      method: 'PUT',
      body: { name },
    })
    f.name = name
  } catch (err) {
    toast.error(failText('Filter not renamed', err))
  }
}

const ordered = computed(() => {
  const favs = filters.value.filter((f) => f.favorite)
  const rest = filters.value.filter((f) => !f.favorite)
  return [...favs, ...rest]
})
</script>

<template>
  <div
    ref="rootEl"
    class="savedfilters"
  >
    <button
      class="trigger"
      type="button"
      :aria-expanded="open"
      aria-haspopup="true"
      data-testid="saved-filters-trigger"
      @click="open ? close() : openPanel()"
    >
      <TorIcon
        name="star"
        :size="13"
      />
      <span>Saved</span>
      <TorIcon
        name="chevron-down"
        :size="12"
      />
    </button>
    <div
      v-if="open"
      ref="panelEl"
      class="panel"
      role="dialog"
      aria-label="Saved filters"
      tabindex="-1"
      data-testid="saved-filters-panel"
      @keydown.tab="trapTab"
    >
      <div class="save-row">
        <input
          v-model="newName"
          class="name-input"
          type="text"
          placeholder="Name this filter"
          aria-label="Name this filter"
          maxlength="80"
          :disabled="!filter.trim()"
          @keydown.enter.prevent="save"
        >
        <button
          class="save-btn"
          type="button"
          aria-label="Save this filter"
          title="Save this filter"
          data-testid="saved-filters-save"
          :disabled="!newName.trim() || !filter.trim() || saving"
          @click="save"
        >
          <TorIcon
            name="save"
            :size="13"
          />
        </button>
      </div>
      <p
        v-if="!filter.trim()"
        class="hint"
      >
        Set a filter first, then save it here.
      </p>
      <ul
        v-if="ordered.length"
        class="list"
      >
        <li
          v-for="f in ordered"
          :key="f.id"
          class="item"
        >
          <button
            class="fav"
            type="button"
            :aria-label="f.favorite ? 'Unfavorite' : 'Favorite'"
            :title="f.favorite ? 'Unfavorite' : 'Favorite'"
            @click="toggleFav(f)"
          >
            <TorIcon
              :name="f.favorite ? 'star' : 'star-off'"
              :size="13"
            />
          </button>
          <template v-if="renaming?.id === f.id">
            <input
              v-model="renameValue"
              class="name-input rename"
              type="text"
              maxlength="80"
              @keydown.enter.prevent="commitRename"
              @blur="commitRename"
            >
          </template>
          <template v-else>
            <button
              class="apply"
              type="button"
              :title="f.filter"
              @click="apply(f)"
            >
              <span class="apply-name">{{ f.name }}</span>
              <span class="apply-filter tor-mono">{{ f.filter }}</span>
            </button>
            <button
              class="rowbtn"
              type="button"
              aria-label="Rename"
              @click="startRename(f)"
            >
              <TorIcon
                name="pencil"
                :size="13"
              />
            </button>
          </template>
          <button
            class="rowbtn danger"
            type="button"
            :aria-label="`Delete ${f.name}`"
            @click="remove(f)"
          >
            <TorIcon
              name="trash"
              :size="13"
            />
          </button>
        </li>
      </ul>
      <p
        v-else-if="!loading"
        class="hint"
      >
        No saved filters yet.
      </p>
      <button
        class="close"
        type="button"
        @click="close"
      >
        Close
      </button>
    </div>
  </div>
</template>

<style scoped>
.savedfilters {
  position: relative;
}
.trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.trigger:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.panel:focus {
  outline: none;
}
.panel {
  position: absolute;
  z-index: 30;
  top: calc(100% + 6px);
  left: 0;
  width: 360px;
  max-width: calc(100vw - 48px);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-md);
  padding: var(--tor-space-3);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.save-row {
  display: flex;
  gap: var(--tor-space-2);
}
.name-input {
  flex: 1;
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.name-input:disabled {
  opacity: 0.5;
}
.save-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  cursor: pointer;
}
.save-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-height: 280px;
  overflow: auto;
}
.item {
  display: flex;
  align-items: center;
  gap: 4px;
}
.fav,
.rowbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
}
.fav:hover,
.rowbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.fav[aria-label='Unfavorite'],
.fav.on {
  color: var(--color-intent-primary-text);
}
.rowbtn.danger:hover {
  color: var(--color-intent-danger-text);
}
.apply {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1px;
  padding: 4px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  text-align: left;
  cursor: pointer;
}
.apply:hover {
  background: var(--color-control-bg-hover);
}
.apply-name {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.apply-filter {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.close {
  align-self: flex-end;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  cursor: pointer;
  padding: 2px 4px;
}
.close:hover {
  color: var(--color-text-primary);
}
</style>
