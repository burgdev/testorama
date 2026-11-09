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
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'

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

/** copy with the legacy fallback: navigator.clipboard is undefined on
 *  insecure origins (http://host:port) — execCommand works there (the
 *  same two-path copy the old label button used) */
async function doCopy(): Promise<void> {
  let ok = false
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(props.text)
      ok = true
    }
  } catch {
    ok = false
  }
  if (!ok) {
    const ta = document.createElement('textarea')
    ta.value = props.text
    ta.style.position = 'fixed'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    try {
      ok = document.execCommand('copy')
    } catch {
      ok = false
    }
    ta.remove()
  }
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
  else if (e.key === 'Escape') {
    e.preventDefault()
    emit('close')
  }
}

/** click/pointer outside closes (capture-phase: the opening click's own
 *  pointerdown already happened before mount — only later ones land).
 *  The ANCHOR is exempt (fix round): its pointerdown rides through to
 *  the host's click handler, which owns the toggle-closed decision */
function onDocPointerdown(e: PointerEvent) {
  const target = e.target as Node | null
  if (!target) return
  if (rootEl.value?.contains(target)) return
  if (props.anchor?.contains(target)) return
  emit('close')
}

onMounted(() => {
  document.addEventListener('pointerdown', onDocPointerdown, true)
  // the menu pattern: opening moves focus to the first item
  void nextTick(() => rootEl.value?.querySelector<HTMLButtonElement>('.tlp-item:not([disabled])')?.focus())
})
onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocPointerdown, true)
  clearTimeout(copiedTimer)
})
</script>

<template>
  <div
    ref="rootEl"
    class="tlp"
    role="menu"
    :aria-label="`Actions for ${text}`"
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
      class="tlp-item"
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
.tlp {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 40;
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 148px;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay, 0 8px 24px rgb(0 0 0 / 0.16));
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
.tlp-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.tlp-label {
  flex: 1;
}
.tlp-check {
  color: var(--color-intent-success-text);
  font-size: var(--tor-text-2xs);
}
</style>
