<script setup lang="ts">
/**
 * TagLabelPopup (openspec add-report-refinements, item 11): the
 * tooltip-style action popup behind every tag/label value chip in the
 * report — click a chip, get its actions.
 *
 *   Copy     always (the chip's raw text — the former hover-revealed
 *            copy button on label values moved IN here)
 *   Filter   only where a search token is offered (the two-panel report
 *            passes one; the token composes into the report's existing
 *            search-bar token parser — key:value grammar)
 *
 * Keyboard (the rp-pop menu vocabulary): ↑/↓/Home/End roam the items,
 * Escape closes and returns focus to the chip, Enter/Space click
 * natively — the items are plain buttons. Extensible by design: the
 * actions render from a list, so future entries (hide, link, …) slot
 * in without touching the hosts.
 */
import { computed, onBeforeUnmount, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import { copyText } from '@/lib/clipboard'

const props = defineProps<{
  /** the chip's own text — the Copy payload */
  text: string
  /** the Filter action's search token (key:value); absent/empty hides it */
  token?: string
  /** the ANCHOR chip element (fix round): its pointerdown is the host
   *  toggle's own event, never an outside-close — without this the
   *  capture-phase handler closed on pointerdown and the host's click
   *  re-opened: the same chip could never toggle the popup shut */
  anchor?: HTMLElement | null
}>()
const emit = defineEmits<{ filter: [token: string]; close: [] }>()

interface Action {
  key: 'copy' | 'filter'
  label: string
  icon: string
  /** the icon island (allureIcons for both — one icon language here) */
  hint: string
}

const actions = computed<Action[]>(() => {
  const list: Action[] = [
    { key: 'copy', label: 'Copy', icon: allureIcons.lineGeneralCopy3, hint: `Copy ${props.text}` },
  ]
  if (props.token) {
    list.push({
      key: 'filter',
      label: 'Filter',
      icon: allureIcons.lineGeneralSearchMd,
      hint: `Filter the report by ${props.token}`,
    })
  }
  return list
})

const copied = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

/** L3: the ONE clipboard (lib/clipboard — the layer-aware execCommand
 *  fallback covers insecure origins, the reason this file hand-rolled
 *  its own two-path copy) */
async function doCopy(): Promise<void> {
  const ok = await copyText(props.text)
  if (ok) {
    copied.value = true
    clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => (copied.value = false), 1800)
  }
}

function run(a: Action) {
  if (a.key === 'copy') void doCopy()
  else if (a.key === 'filter' && props.token) {
    emit('filter', props.token)
    emit('close') // the filter lands in the search bar — the popup is done
  }
}

const rootEl = ref<HTMLElement | null>(null)

/** WAI-ARIA menu keys: ↑/↓ roam, Home/End jump, Escape closes (the
 *  host returns focus to the chip); Enter/Space click natively. */
function onKeydown(e: KeyboardEvent) {
  const items = Array.from(rootEl.value?.querySelectorAll<HTMLButtonElement>('.tlp-item:not([disabled])') ?? [])
  const idx = items.indexOf(document.activeElement as HTMLButtonElement)
  const move = (to: number) => {
    e.preventDefault()
    items[Math.max(0, Math.min(items.length - 1, to))]?.focus()
  }
  if (e.key === 'ArrowDown') move(idx < 0 ? 0 : idx + 1)
  else if (e.key === 'ArrowUp') move(idx < 0 ? items.length - 1 : idx - 1)
  else if (e.key === 'Home') move(0)
  else if (e.key === 'End') move(items.length - 1)
  // Esc/outside are the layer stack's through the host's TorPopover
}

onBeforeUnmount(() => {
  clearTimeout(copiedTimer)
})
</script>

<template>
  <div
    ref="rootEl"
    class="tlp"
    data-testid="tag-label-popup"
    @keydown="onKeydown"
  >
    <p
      class="tlp-text tor-mono"
      :title="text"
    >
      {{ text }}
    </p>
    <button
      v-for="a in actions"
      :key="a.key"
      type="button"
      class="tlp-item tor-ring-inset"
      role="menuitem"
      :title="a.hint"
      :data-testid="`tlp-${a.key}`"
      @click="run(a)"
    >
      <PreactIsland
        :comp="SvgIcon"
        :island-props="{ id: a.key === 'copy' && copied ? allureIcons.lineGeneralCheck : a.icon, size: 'xs' }"
      />
      <span class="tlp-label">{{ a.label }}</span>
      <span
        v-if="a.key === 'copy' && copied"
        class="tlp-check"
        aria-hidden="true"
      >copied</span>
    </button>
  </div>
</template>

<style scoped>
/* the rp-pop vocabulary (the report's inline menus): overlay surface,
 * popover radius, overlay shadow — reads as the same menu language as
 * the tags/transition/sort popovers in the filter cluster */
/* the menu CONTENT (S6: the host's TorPopover owns the surface and
 * the positioning) */
.tlp {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 148px;
  margin: calc(var(--tor-space-2) * -1); /* eat the panel's padding */
  text-align: left;
}
.tlp-text {
  margin: 2px 4px 4px;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.tlp-item {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: none;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  padding: 5px 8px;
  cursor: pointer;
}
.tlp-item:hover {
  background: var(--color-control-bg-hover);
}
.tlp-label {
  flex: 1;
}
.tlp-check {
  color: var(--color-intent-success-text);
  font-size: var(--tor-text-2xs);
}
</style>
