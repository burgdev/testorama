<script setup lang="ts">
/**
 * THE text field (the design-system follow-up of 2026-11-26 — the
 * Esc-in-a-filled-field law, DESIGN.md §7.3's filter law made TRUE):
 * the single-line text entry every form reaches for, and the ONE
 * field the layer stack's Esc exception holds for.
 *
 * THE LAW (§7.3, the filter law): a filled field clears itself on the
 * first Esc; the layer it sits in stays open; the next Esc is the
 * stack's (it closes the layer, or asks a dirty one). An EMPTY field's
 * Esc is the stack's from the first press. Before this primitive the
 * stack granted that first Esc to EVERY filled text entry on the
 * assumption the entry clears itself — and no house field ever did, so
 * in every filled field of every dialog Esc did nothing at all (measured
 * live: twice from a filled name field — nothing, the name not cleared).
 * The exception now keys on an OPT-IN, `data-tor-esc-self`, and this
 * primitive is what makes its premise true: it wears the attribute and
 * it clears.
 *
 * HOW THE TWO OWNERS SHARE THE KEY (L15 — one Esc owner per layer; the
 * stack in ui/layers.ts closes, this field clears, and neither does
 * the other's work): the stack's listener is capture-phase on window,
 * so it sees the key FIRST and, finding an opted-in entry with a value,
 * leaves it alone (not consumed, not prevented). The key then reaches
 * this element's own keydown: the clear happens here and the event is
 * marked consumed (`preventDefault()`), which is the contract every
 * legacy bubbling handler (the board's exitBare, the key registry's
 * zen exit) reads as "not mine". One Esc, one effect.
 *
 * THE LOOK is the ONE control grammar (the settings inputs' field
 * surface, DetectorEditor's `.det-input`, TorInlineForm's `.tor-iff-in`,
 * TorCodeEditor's theme): the control fill, the default border, the
 * control radius, text-sm. The border steps to the strong token while
 * focused — the composite field's pattern — and the ring is base.css's
 * global `:focus-visible` (L14: this file declares no ring). On a
 * coarse pointer base.css's field floor grows the box to 44px on its
 * own (the element IS a native input).
 *
 * THE LAW IS FOR FIELDS THAT CAN BE EDITED (the UI review's P0): the
 * clear is a WRITE to the model, and a read-only or disabled field may
 * not write — so it never wears the opt-in and its Esc is the layer
 * stack's from the first press, like an empty field's. (At the landing
 * Esc emptied a read-only v-model field — "RUN-2S4RW67" → "" — and a
 * read-only field without two-way binding still announced "Cleared".)
 *
 * ATTRS FALL THROUGH to the input (single root): `data-testid`,
 * `aria-*`, `name`, `autocomplete`, `autofocus`, `maxlength`,
 * `inputmode`, a host's `class` (`tor-mono`). A host's own `@keydown`
 * / `@focus` listeners merge with ours.
 */
import { computed, nextTick, ref } from 'vue'
import { announce, ESC_SELF_ATTR } from '@/components/ui/layers'
import type { TorInputType } from '@/components/ui/torInput.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./torInput.types, where every language tool resolves it */
export type { TorInputType } from '@/components/ui/torInput.types'

const props = withDefaults(
  defineProps<{
    /** the value (v-model) */
    modelValue?: string
    type?: TorInputType
    placeholder?: string
    disabled?: boolean
    readonly?: boolean
    /** the Esc-clear law's opt-OUT (default on): a field whose value
     *  must survive Esc — a one-time token reveal, a search a host
     *  clears its own way — passes `false`, drops the opt-in, and its
     *  filled Esc is the stack's like any raw field's */
    escClear?: boolean
  }>(),
  { modelValue: undefined, type: 'text', placeholder: undefined, disabled: false, readonly: false, escClear: true },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  input: [ev: Event]
  /** the Esc-clear ran (the value is now empty) */
  clear: []
}>()

const el = ref<HTMLInputElement | null>(null)

/** the field handles its own first Esc ONLY while it can be edited:
 *  `escClear` on, not read-only, not disabled. Everything else — the
 *  opt-out, a read-only token reveal, a disabled field — is the
 *  stack's from the first press, like any raw field (the UI review's
 *  P0: read-only means "selectable, not editable", and a key that
 *  rewrites the model breaks that promise) */
const escSelf = computed(() => props.escClear && !props.readonly && !props.disabled)

function onInput(ev: Event): void {
  emit('update:modelValue', (ev.target as HTMLInputElement).value)
  emit('input', ev)
}

/** THE CLEAR: the first Esc on a filled, EDITABLE field. Empty fields
 *  return the key untouched (the stack's close); an already-consumed key
 *  is never re-handled; an IME's Esc belongs to the IME; a field that
 *  cannot be edited never clears. */
function onKeydown(ev: KeyboardEvent): void {
  if (ev.key !== 'Escape' || ev.defaultPrevented || ev.isComposing || !escSelf.value) return
  const input = ev.target as HTMLInputElement
  if (input.value === '') return
  // CONSUMED: the clear is this Esc's whole effect (the L15 contract)
  ev.preventDefault()
  input.value = ''
  emit('update:modelValue', '')
  emit('clear')
  // a programmatic value change is silent to a screen reader; the one
  // polite announce target says what the key did
  announce('Cleared')
  // the model is the source of truth: once the host has answered the
  // update, the DOM shows exactly the model (a host that declines the
  // clear keeps its value on screen — never a field that reads empty
  // while the form still holds text)
  void nextTick(() => {
    if (el.value && el.value.value !== (props.modelValue ?? '')) el.value.value = props.modelValue ?? ''
  })
}

defineExpose({
  focus: (): void => el.value?.focus(),
  blur: (): void => el.value?.blur(),
})
</script>

<template>
  <input
    ref="el"
    class="tor-input"
    :type="type"
    :value="modelValue ?? ''"
    :placeholder="placeholder"
    :disabled="disabled"
    :readonly="readonly"
    :aria-disabled="disabled ? 'true' : undefined"
    v-bind="{ [ESC_SELF_ATTR]: escSelf ? '' : undefined }"
    @input="onInput"
    @keydown="onKeydown"
  >
</template>

<style scoped>
/* the UA input font reset at ZERO specificity (the UI review's P2-1): as
   a plain scoped rule — `.tor-input[data-v-…]`, (0,2,0) — `font: inherit`
   outranked every host class, and the global `.tor-mono` (0,1,0) never
   applied: the "Monospace (a host class)" field rendered in the body
   font. `:where()` keeps the reset (author rules beat the UA sheet at any
   specificity) while any single-class host rule wins the family; the
   size is the field's own, set in its block below */
:where(.tor-input) {
  font: inherit;
}
.tor-input {
  width: 100%;
  min-width: 0;
  height: 28px;
  padding: 0 var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
/* the composite field's focused border (the filter bar's pattern);
 * the RING is the global :focus-visible rule — none is declared here */
.tor-input:focus {
  border-color: var(--color-border-strong);
}
/* on the control fill, quiet text is SECONDARY (L21, the muted-on-fill law) */
.tor-input::placeholder {
  color: var(--color-text-secondary);
}
/* read-only text (the off state's View): the surface behind, no entry
 * border; never opacity (L22) */
.tor-input:disabled {
  border-color: transparent;
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
  cursor: not-allowed;
}
</style>
