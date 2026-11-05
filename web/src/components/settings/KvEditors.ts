/**
 * Small single-purpose KV value editors shared by the settings planes
 * (ProjectDefaults + UserPlane preferences). "not set" placeholders
 * become a dashed set-button; committing fires only when the value
 * actually changed — no no-op writes.
 *
 * Render functions, NOT template strings: the production build uses
 * runtime-only Vue (no compiler) — a template-string component renders
 * nothing in prod while appearing fine under vitest (critic round 1,
 * BLOCKER 3). Never reintroduce `template:` here.
 */
/* eslint-disable vue/one-component-per-file -- two tiny sibling editors, one concern */
import { defineComponent, h, ref } from 'vue'

const IN_CLASS = 'in'

export const StringEditor = defineComponent({
  name: 'KvStringEditor',
  props: {
    modelValue: { type: String, default: '' },
    placeholder: { type: String, default: '' },
    aria: { type: String, default: '' },
    testid: { type: String, default: '' },
  },
  emits: { save: (_v: string) => true },
  setup(props, { emit }) {
    const draft = ref(props.modelValue)
    const editing = ref(false)
    function commit() {
      editing.value = false
      if (draft.value !== props.modelValue) emit('save', draft.value)
    }
    function cancel() {
      draft.value = props.modelValue
      editing.value = false
    }
    return () => {
      if (editing.value || props.modelValue) {
        return h('input', {
          class: IN_CLASS,
          type: 'text',
          maxlength: 128,
          value: draft.value,
          placeholder: props.placeholder,
          'aria-label': props.aria,
          'data-testid': props.testid || undefined,
          onInput: (e: Event) => (draft.value = (e.target as HTMLInputElement).value),
          onKeydown: (e: KeyboardEvent) => {
            if (e.key === 'Enter') { e.preventDefault(); commit() }
            if (e.key === 'Escape') { e.preventDefault(); cancel() }
          },
          onBlur: commit,
          onFocus: () => (editing.value = true),
        })
      }
      return h(
        'button',
        { type: 'button', class: 'setbtn tor-ghost-chip', 'aria-label': props.aria, onClick: () => (editing.value = true) },
        props.placeholder,
      )
    }
  },
})

export const ColumnsEditor = defineComponent({
  name: 'KvColumnsEditor',
  props: {
    modelValue: { type: Array as () => string[] | null, default: null },
    placeholder: { type: String, default: 'not set' },
    aria: { type: String, default: 'Table columns value' },
  },
  emits: { save: (_v: string[]) => true },
  setup(props, { emit }) {
    const draft = ref(props.modelValue ? props.modelValue.join(', ') : '')
    const editing = ref(false)
    function commit() {
      editing.value = false
      const cols = draft.value.split(',').map((s) => s.trim()).filter(Boolean)
      if (cols.join(', ') !== (props.modelValue ?? []).join(', ')) emit('save', cols)
    }
    function cancel() {
      draft.value = props.modelValue ? props.modelValue.join(', ') : ''
      editing.value = false
    }
    return () => {
      if (editing.value || (props.modelValue?.length ?? 0) > 0) {
        return h('input', {
          class: `${IN_CLASS} wide tor-mono`,
          type: 'text',
          value: draft.value,
          placeholder: 'column ids, comma-separated',
          'aria-label': props.aria,
          onInput: (e: Event) => (draft.value = (e.target as HTMLInputElement).value),
          onKeydown: (e: KeyboardEvent) => {
            if (e.key === 'Enter') { e.preventDefault(); commit() }
            if (e.key === 'Escape') { e.preventDefault(); cancel() }
          },
          onBlur: commit,
          onFocus: () => (editing.value = true),
        })
      }
      return h(
        'button',
        { type: 'button', class: 'setbtn tor-ghost-chip', 'aria-label': props.aria, onClick: () => (editing.value = true) },
        props.placeholder,
      )
    }
  },
})
