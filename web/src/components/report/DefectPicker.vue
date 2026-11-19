<script setup lang="ts">
/**
 * DefectPicker (fix-defect-tab-ux, the owner's report 1 verbatim:
 * "maybe better a dropdown on the left page with the defect where the
 * tests are shown, a click opens then the test on the right"): the
 * report's Defects tab left plane gets a combobox that PICKS the
 * defect whose tests list below it — the master-detail's test list is
 * never covered by an open detail again.
 *
 * Anatomy (the MilestoneCombobox family): a full-width trigger naming
 * the picked defect (state chip + title + this-run occurrences) or
 * the count placeholder, and a popup listbox of this run's defects.
 * Every option keeps the B1A-06 triager affordance: the ↗ opens the
 * defect's own page beside the option, without picking (a real
 * anchor, never a nested button). WAI-ARIA listbox: the popup focus
 * roams ↑/↓/Home/End, Enter/Space picks, Escape closes back to the
 * trigger; the picked option carries aria-selected.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { Defect } from '@/api/types'
import TorIcon from '@/components/TorIcon.vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import { useSpaceNav } from '@/lib/spaceNav'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'

const props = defineProps<{
/** this run's defects (the tab's run-scoped feed, already sorted) */
defects: Defect[]
/** the picked defect's id ('' = none picked yet) */
selectedId: string
/** the project slug, for the ↗ defect-page routes */
project: string
}>()
const emit = defineEmits<{ (e: 'select', d: Defect): void }>()

const { projectParams } = useSpaceNav()

const open = ref(false)
/** the keyboard cursor inside the listbox (-1 = none roamed) */
const cursor = ref(-1)
const triggerEl = ref<HTMLButtonElement | null>(null)
const listEl = ref<HTMLUListElement | null>(null)

const selected = computed(() => props.defects.find((d) => d.id === props.selectedId) ?? null)

function defectRoute(d: Defect) {
  return { name: 'defect-detail', params: { ...projectParams(props.project), defectId: d.id } }
}

function show() {
  open.value = true
  // the cursor starts ON the picked option (roaming continues from
  // the selection, the ARIA listbox guidance)
  cursor.value = Math.max(0, props.defects.findIndex((d) => d.id === props.selectedId))
  void nextTick(() => listEl.value?.focus())
}
function close(focusTrigger = true) {
  open.value = false
  cursor.value = -1
  if (focusTrigger) triggerEl.value?.focus()
}
function toggle() {
  if (open.value) close()
  else show()
}
function move(delta: number) {
  if (!props.defects.length) return
  const next = cursor.value < 0 ? (delta > 0 ? 0 : props.defects.length - 1) : cursor.value + delta
  cursor.value = Math.min(props.defects.length - 1, Math.max(0, next))
  void nextTick(() => listEl.value?.querySelector<HTMLElement>('[data-hi="true"]')?.scrollIntoView({ block: 'nearest' }))
}
function home() {
  cursor.value = 0
}
function end() {
  cursor.value = props.defects.length - 1
}
function pick(d: Defect) {
  emit('select', d)
  close()
}
function onListKeydown(e: KeyboardEvent) {
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    move(1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    move(-1)
  } else if (e.key === 'Home') {
    e.preventDefault()
    home()
  } else if (e.key === 'End') {
    e.preventDefault()
    end()
  } else if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    const opt = props.defects[cursor.value]
    if (opt) pick(opt)
  } else if (e.key === 'Escape') {
    e.preventDefault()
    close()
  } else if (e.key === 'Tab') {
    close(false) // let the tab order carry focus out; no trap
  }
}
/** the ↗ never picks: the anchor is a sibling of the option, so its
 *  click/mousedown must not read as a listbox interaction */
function onOpenMousedown(e: MouseEvent) {
  e.preventDefault() // keep the listbox's focus while the link fires
}

function onDocClick(e: MouseEvent) {
  if (!open.value) return
  const t = e.target as HTMLElement
  if (t.closest('.rp-dpick')) return
  close(false)
}
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))

/** the feed landing or a filter swap while the popup is open: keep
 *  the cursor honest against the new options */
watch(
  () => props.defects,
  () => {
    if (!open.value) return
    const at = props.defects.findIndex((d) => d.id === (props.defects[cursor.value]?.id ?? ''))
    cursor.value = at >= 0 ? at : Math.max(0, props.defects.findIndex((d) => d.id === props.selectedId))
  },
)
</script>

<template>
  <div class="rp-dpick">
    <!-- the trigger: names the picked defect (the feed's landing
         auto-picks the first), or the run's defect count as the
         placeholder — the FEED's first load is the parent's skeleton
         block, the trigger itself never renders half-loaded -->
    <button
      ref="triggerEl"
      type="button"
      class="rp-dpick-trigger"
      :aria-expanded="open"
      aria-haspopup="listbox"
      :title="selected
        ? `${selected.title} (${selected.state}, ${selected.occurrences} occurrences in this run's scope) — the tests with this defect in this run list below; open the dropdown to pick another`
        : `Pick one of this run's ${defects.length} defects — its tests in this run list below`"
      data-testid="run-defect-picker"
      @click="toggle"
      @keydown.arrow-down.prevent="show"
    >
      <PreactIsland
        class="rp-dpick-ico"
        :comp="SvgIcon"
        :island-props="{ id: allureIcons.lineDevBug2, size: 's' }"
      />
      <template v-if="selected">
        <!-- PARITY (task 4): the registry's own state glyph — the same
             icon + tone vocabulary as the defects view, never a local
             pill that drifts from it -->
        <DefectStatusGlyph :status="selected.state" />
        <span class="rp-dpick-name">{{ selected.title }}</span>
        <span class="rp-dpick-count tor-nums">{{ selected.occurrences }}×</span>
      </template>
      <span
        v-else
        class="rp-dpick-name dim"
      >{{ defects.length ? `Select a defect (${defects.length} in this run)` : 'No defects in this run' }}</span>
      <TorIcon
        class="rp-dpick-caret"
        name="chevron-down"
        :size="12"
      />
    </button>

    <!-- the popup listbox: this run's defects, the picked one
         aria-selected, every option keeping its ↗ defect-page link -->
    <div
      v-if="open"
      class="rp-dpick-pop"
      data-testid="run-defect-picker-pop"
    >
      <p class="rp-dpick-hint">
        Defects with occurrences in this run
      </p>
      <ul
        ref="listEl"
        class="rp-dpick-list"
        role="listbox"
        aria-label="This run's defects"
        tabindex="-1"
        @keydown="onListKeydown"
      >
        <li
          v-for="(d, i) in defects"
          :key="d.id"
        >
          <button
            type="button"
            class="rp-defect-row rp-dpick-opt"
            :class="{ sel: selectedId === d.id, hi: i === cursor }"
            role="option"
            :aria-selected="selectedId === d.id"
            :data-hi="i === cursor ? 'true' : 'false'"
            :data-testid="`run-defect-row-${d.id}`"
            :title="`${d.title}\n${d.occurrences} occurrences in this run's scope; pick it to list its tests below`"
            @mouseenter="cursor = i"
            @click="pick(d)"
          >
            <!-- PARITY (task 4): the same glyph in every option row -->
            <DefectStatusGlyph :status="d.state" />
            <span class="rp-dpick-name">{{ d.title }}</span>
            <span class="rp-dpick-count tor-nums">{{ d.occurrences }}×</span>
          </button>
          <router-link
            class="rp-defect-open"
            :to="defectRoute(d)"
            :title="`Open ${d.title} in Defects`"
            :aria-label="`Open defect ${d.title} in Defects`"
            :data-testid="`run-defect-open-${d.id}`"
            @mousedown="onOpenMousedown"
          ><TorIcon
            name="external"
            :size="12"
          /></router-link>
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.rp-dpick {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.rp-dpick-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 30px;
  padding: 3px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
  min-width: 0;
}
.rp-dpick-trigger:hover,
.rp-dpick-trigger:focus-visible {
  border-color: var(--color-border-strong);
}
.rp-dpick-trigger:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rp-dpick-ico {
  flex: none;
  color: var(--color-text-muted);
}
.rp-dpick-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rp-dpick-name.dim {
  color: var(--color-text-muted);
}
.rp-dpick-count {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.rp-dpick-caret {
  flex: none;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.rp-dpick-trigger[aria-expanded='true'] .rp-dpick-caret {
  transform: rotate(180deg);
}
/* the popup: the rp-pop family styling, scoped here */
.rp-dpick-pop {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  z-index: 30;
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay, 0 8px 24px rgb(0 0 0 / 0.16));
}
.rp-dpick-hint {
  margin: 2px 4px 4px;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
.rp-dpick-list {
  list-style: none;
  margin: 0;
  padding: 0;
  max-height: 42vh;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rp-dpick-list li {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
}
.rp-dpick-list:focus {
  outline: none;
}
.rp-dpick-opt {
  flex: 1;
}
.rp-dpick-opt.hi {
  background: var(--color-control-bg-hover);
}
</style>
