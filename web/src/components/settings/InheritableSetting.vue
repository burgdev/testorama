<script setup lang="ts">
/**
 * InheritableSetting (add-settings-inheritance-ux W2/W3): ONE reusable
 * row for every setting that can inherit — the explicit source selector
 * replaces the old unlock-then-edit two-step (the Override pattern is
 * retired: the selector IS the state; Manual shows the editor
 * immediately).
 *
 * Modes (scope-dependent):
 *   project: Inherit (from the space when the project has one; the
 *            label names the nearest layer that would answer) +
 *            optionally "Inherit from global" (pinned: explicitly skips
 *            the space plane; needs the server /source write, gated by
 *            `pinnable`) + Manual.
 *   space:   Inherit (from global) + Manual.
 *   global:  no selector — the global plane is the root (plain editor).
 *
 * `layers` is the resolution chain for THIS key, outermost first, the
 * current scope's own layer last. Every label and the effective preview
 * derive from that data — the preview names the layer that ACTUALLY
 * wins under the selected mode (the audit's wrong-fallback-tooltip fix:
 * the chain is data, never a hardcoded trio). The full chain expands
 * under the preview line (every layer's would-be value, winner marked).
 *
 * Persistence stays with the parent: mode changes emit update:mode,
 * dropping this scope's override emits reset. The editor is a slot.
 *
 * UNDER A COARSE POINTER (openspec fix-touch-floors-settings, lot 2): the
 * selector's segments and the chain verb are 24 and 20 px tall and keep
 * their boxes; each wears the house's band (`tor-hit`), and the row's own
 * gap grows to 20 px, so the band of a segment on a short first line never
 * reaches the chain verb's band under it (a band never takes a neighbour's
 * tap). The forms slotted in here (the case version label, the defect
 * policy, the detection policy's chain) carry their own floors.
 */
import { computed, nextTick, ref } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { radioKeyNav, type RovingOption } from './rovingRadio'
import type { InheritLayer, InheritMode, InheritScope } from './inheritable'

const props = withDefaults(
  defineProps<{
    /** the setting definition: key + human label */
    def: { key: string; label: string; hint?: string }
    /** the plane being edited */
    scope: InheritScope
    /** the persisted mode (the parent owns writes) */
    mode: InheritMode
    /** the resolution chain, outermost first, current scope's layer LAST */
    layers: InheritLayer[]
    /** write permission gates the selector (read-only preview stays) */
    canEdit?: boolean
    /** offer the pinned to-global mode (needs the /source write; A2) */
    pinnable?: boolean
  }>(),
  { canEdit: true, pinnable: false },
)

const emit = defineEmits<{ 'update:mode': [mode: InheritMode]; reset: [] }>()

const PLANE_WORD: Record<InheritLayer['plane'], string> = {
  global: 'global',
  space: 'the space',
  org: 'the org',
  project: 'this project',
  default: 'the built-in default',
}

/** layers strictly ABOVE the edited scope (inherit candidates) */
const above = computed(() => props.layers.slice(0, -1))
/** the edited scope's own layer (last by contract) */
const own = computed(() => props.layers[props.layers.length - 1])

const hasSpace = computed(() => above.value.some((l) => l.plane === 'space'))

/** nearest SET layer walking outward from just above this scope. A
 *  layer whose value the resolver skipped never answers (its row stays
 *  on screen as the plane's contribution; the winner is the plane the
 *  read names; add-policy-picker §10 item 7) */
function nearest(from: InheritLayer[]): InheritLayer | undefined {
  for (let i = from.length - 1; i >= 0; i--) {
    if (from[i]!.set && !from[i]!.skipped) return from[i]!
  }
  return from[0] // nothing set anywhere: the outermost (built-in) layer names the state
}

/** the layer that answers under each mode */
const winner = computed<InheritLayer | undefined>(() => {
  if (props.mode === 'manual') return own.value?.inheritsWhenEmpty ? nearest(above.value) : own.value
  if (props.mode === 'pinned') {
    return nearest(above.value.filter((l) => l.plane !== 'space'))
  }
  return nearest(above.value)
})

function fmt(layer: InheritLayer | undefined): string {
  if (!layer || !layer.set) return 'not set'
  if (layer.display !== undefined) return layer.display
  const v = layer.value
  if (Array.isArray(v)) return v.length ? v.join(', ') : 'empty list'
  if (v === null || v === undefined) return 'not set'
  return String(v)
}

/** Manual with nothing chosen: the inherited answer speaks, in plain words */
const emptyManual = computed(() => props.mode === 'manual' && Boolean(own.value?.inheritsWhenEmpty))
// ONE phrase for the unset answer, in both modes (Manual with nothing chosen, and Inherit when
// the walk ends on the built-in default's empty choice): the text font, "the built-in default", no "from"
const nothingInherited = computed(() => {
  const w = winner.value
  const empty = !w || (w.plane === 'default' && (w.value === '' || w.value === undefined || w.value === null) && !w.name)
  if (emptyManual.value) return empty
  return props.mode === 'inherit' && Boolean(w) && w!.plane === 'default' && w!.value === ''
})
const effText = computed(() => (nothingInherited.value ? 'the built-in default' : fmt(winner.value)))
const effName = computed(() => (winner.value?.name ?? PLANE_WORD[winner.value?.plane ?? 'default']))

/** the inherit segment's label: names the layer it follows (structural
 *  at space scope: always global; the preview carries the live target) */
const inheritLabel = computed(() => {
  if (props.scope === 'space') return 'Inherit from global'
  if (props.scope === 'project' && hasSpace.value) return 'Inherit from space'
  const target = nearest(above.value)
  if (target?.plane === 'global') return 'Inherit from global'
  return 'Inherit'
})

/** the Inherit title's `via` clause enumerates the planes ABOVE this
 *  scope that are actually present in the chain (innermost first), never
 *  a hardcoded trio (add-policy-picker D7: a chain with an org layer
 *  reads "the space, then the org, then global, then"); the base layer
 *  is the tail the sentence names itself */
const VIA_WORD: Record<InheritLayer['plane'], string> = { ...PLANE_WORD, space: 'the space' }
const inheritTitle = computed(() => {
  const target = nearest(above.value)
  const viaPlanes = above.value
    .filter((l) => l.plane !== 'default')
    .reverse()
    .map((l) => VIA_WORD[l.plane])
  const via = viaPlanes.length ? `${viaPlanes.join(', then ')}, then ` : ''
  return `Unset here: ${via}the built-in default answers (${fmt(target)})`
})

/** chain list rows, innermost-last like the visual stack */
const chainRows = computed(() =>
  props.layers.map((l) => ({
    name: l.name ?? PLANE_WORD[l.plane],
    value: fmt(l),
    set: Boolean(l.set),
    wins: l === winner.value,
  })),
)

const chainOpen = defineModel<boolean>('chainOpen', { default: false })

function pick(mode: InheritMode) {
  if (!props.canEdit || mode === props.mode) return
  if (mode === 'inherit') emit('reset')
  else emit('update:mode', mode)
}

/** the selector's options (data-driven: the pin only exists when offered) */
const segOptions = computed<RovingOption<InheritMode>[]>(() => {
  const opts: RovingOption<InheritMode>[] = [{ value: 'inherit' }]
  if (props.scope === 'project' && props.pinnable) opts.push({ value: 'pinned' })
  opts.push({ value: 'manual' })
  return opts
})

/** the roving tab stop: an off-contract mode (a pinned without the pin
 *  offered) still roves from a real option */
const rovingMode = computed<InheritMode>(() =>
  segOptions.value.some((o) => o.value === props.mode) ? props.mode : 'inherit')

const selectorEl = ref<HTMLElement | null>(null)

/** the WAI-ARIA radio keyboard: arrows cycle, Home/End jump, selection
 *  follows focus (focus moves to the newly checked segment) */
function onSelectorKey(e: KeyboardEvent) {
  if (!props.canEdit) return
  const next = radioKeyNav(e.key, segOptions.value, rovingMode.value)
  if (next === undefined || next === rovingMode.value) return
  e.preventDefault()
  pick(next)
  nextTick(() => selectorEl.value?.querySelector<HTMLButtonElement>(`[data-seg="${next}"]`)?.focus())
}

/** manual at global scope: no selector at all (the root plane) */
const showSelector = computed(() => props.scope !== 'global')
</script>

<template>
  <div
    class="inheritable"
    :data-testid="`inheritable-${def.key}`"
  >
    <div class="inh-main">
      <div class="inh-label">
        <!-- the stored key is for the few who script: the name's tooltip,
             never a line of its own -->
        <span
          class="inh-name"
          :title="def.key"
        >{{ def.label }}</span>
        <span
          v-if="def.hint"
          class="inh-hint"
        >{{ def.hint }}</span>
      </div>

      <div
        v-if="showSelector"
        ref="selectorEl"
        class="inh-selector"
        role="radiogroup"
        :aria-label="`${def.label} source`"
        @keydown="onSelectorKey"
      >
        <button
          type="button"
          role="radio"
          class="seg tor-hit"
          :class="{ on: mode === 'inherit' }"
          :aria-checked="mode === 'inherit'"
          :tabindex="rovingMode === 'inherit' ? 0 : -1"
          :disabled="!canEdit"
          :title="inheritTitle"
          data-seg="inherit"
          :data-testid="`inherit-mode-${def.key}`"
          @click="pick('inherit')"
        >
          <TorIcon
            name="link"
            :size="12"
          />
          {{ inheritLabel }}
        </button>
        <button
          v-if="scope === 'project' && pinnable"
          type="button"
          role="radio"
          class="seg tor-hit"
          :class="{ on: mode === 'pinned' }"
          :aria-checked="mode === 'pinned'"
          :tabindex="rovingMode === 'pinned' ? 0 : -1"
          :disabled="!canEdit"
          title="Pinned: this project skips the space plane and follows global directly"
          data-seg="pinned"
          :data-testid="`pin-mode-${def.key}`"
          @click="pick('pinned')"
        >
          <TorIcon
            name="link"
            :size="12"
          />
          Inherit from global
        </button>
        <button
          type="button"
          role="radio"
          class="seg tor-hit"
          :class="{ on: mode === 'manual' }"
          :aria-checked="mode === 'manual'"
          :tabindex="rovingMode === 'manual' ? 0 : -1"
          :disabled="!canEdit"
          data-seg="manual"
          :data-testid="`manual-mode-${def.key}`"
          @click="pick('manual')"
        >
          Manual
        </button>
      </div>
    </div>

    <!-- the effective preview: names the layer that wins under the
         selected mode (never a guessed fallback) -->
    <p
      class="inh-eff"
      :data-testid="`inherit-eff-${def.key}`"
    >
      <!-- the icon rides INSIDE the value's own wrapping box: a long value wraps beside it, never leaves it alone on a line -->
      <span class="eff-main">
        <TorIcon
          name="link"
          :size="12"
          class="eff-ic"
        />
        <!-- OPTIONAL override of the VALUE text (scoped: the text and whether
             it is set in the mono face). A consumer that states more about the
             value than a string can say renders it here, in the value's own
             place (the detection policy splices plugin state chips in); every
             other consumer gets the fallback, the plain value -->
        <slot
          name="value"
          :text="effText"
          :mono="!emptyManual && !nothingInherited"
        >
          <span
            class="eff-val"
            :class="{ 'tor-mono': !emptyManual && !nothingInherited }"
          >{{ effText }}</span>
        </slot>
      </span>
      <span
        v-if="!nothingInherited"
        class="eff-from"
      >from {{ effName }}</span>
      <button
        type="button"
        class="chain-toggle tor-hit"
        :aria-expanded="chainOpen"
        :data-testid="`inherit-chain-${def.key}`"
        @click="chainOpen = !chainOpen"
      >
        {{ chainOpen ? 'hide layers' : 'all layers' }}
      </button>
    </p>

    <!-- OPTIONAL: read-only notes under the provenance line (the detection
         policy's plugin state notes). Nothing for every other consumer -->
    <slot name="notes" />

    <!-- the full chain: every layer's would-be value, the winner marked -->
    <ul
      v-if="chainOpen"
      class="inh-chain"
      :data-testid="`inherit-chainlist-${def.key}`"
    >
      <li
        v-for="row in chainRows"
        :key="row.name"
        class="chain-row"
        :class="{ wins: row.wins }"
      >
        <TorIcon
          v-if="row.wins"
          name="check"
          :size="12"
          class="win-ic"
        />
        <span class="chain-name">{{ row.name }}</span>
        <span class="chain-val tor-mono">{{ row.value }}</span>
      </li>
    </ul>

    <!-- manual mode shows the editor immediately (no unlock step) -->
    <div
      v-if="mode === 'manual' || scope === 'global'"
      class="inh-editor"
      :aria-label="`${def.label} editor`"
    >
      <slot />
    </div>
  </div>
</template>

<style scoped>
.inheritable {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.inh-main {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--tor-space-4);
  flex-wrap: wrap;
}
.inh-label {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}
.inh-name {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
}
.inh-hint {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  max-width: 60ch;
}

/* the segmented source selector — same vocabulary as the Appearance
   theme toggle (one segmented control shape across the settings plane) */
.inh-selector {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
}
.seg {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 10px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.seg:hover:not(:disabled) {
  color: var(--color-text-primary);
}
.seg.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.seg:disabled {
  opacity: 0.55;
  cursor: default;
}

/* the effective preview line */
.inh-eff {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px 6px;
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.eff-main {
  flex: 0 1 auto;
  min-width: 0;
}
.eff-ic {
  display: inline-block;
  vertical-align: -2px;
  margin-right: 6px;
  color: var(--color-text-muted);
}
.eff-val {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.eff-from {
  white-space: nowrap;
}
.chain-toggle {
  border: none;
  background: none;
  padding: 0 0 0 4px;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  white-space: nowrap;
}
.chain-toggle:hover {
  text-decoration: underline;
}
.chain-toggle:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}

/* the expanded chain: every layer, the winner marked (never color
   alone: the check icon + "wins" weight carry it). The reveal eases in
   (opacity/transform only — never layout props; 0ms under
   reduced-motion via the motion tokens) */
.inh-chain {
  list-style: none;
  margin: 0;
  padding: 6px 10px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-width: 52ch;
  animation: tor-rise-in var(--tor-motion-base) var(--tor-ease-out);
}
/* audit cluster 2 (R0-a): the chain rows sit in the .inh-chain
 * control-bg well — secondary is the fill tier (L21) */
.chain-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.chain-row .win-ic {
  align-self: center;
  color: var(--color-intent-primary-text);
}
.chain-row.wins {
  color: var(--color-text-secondary);
}
.chain-row.wins .chain-name {
  font-weight: 500;
}
.chain-name {
  flex: none;
  min-width: 12ch;
}
.chain-val {
  overflow-wrap: anywhere;
}
.chain-row.wins .chain-val {
  color: var(--color-text-primary);
}

.inh-editor {
  padding-top: var(--tor-space-1);
}

/* the floor's room (openspec fix-touch-floors-settings, lot 2): under a
 * coarse pointer the rows stand 20 px apart. A segment's band reaches 10 px
 * past its 24 px paint and the chain verb's 12 px past its 20 px: at the
 * 8 px gap, on a first line without a hint, the verb's band under it cuts
 * the segment's hit (42 by arithmetic); at 20 every band stays inside its
 * own row's room. The bands themselves are `tor-hit`'s (base.css); nothing
 * moves under a fine pointer */
@media (pointer: coarse) {
  .inheritable {
    gap: 20px;
  }
}
</style>
