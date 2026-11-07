/** Minimal toast bus: message + kind, auto-expire, optional action.
 * Rendered once in App (ToastStack). An action (e.g. the Delete-with-
 * Undo contract, add-dashboard-refactoring §3.3) renders as a button in
 * the toast and keeps the toast alive a little longer so it is
 * clickable. */
import { defineStore } from 'pinia'

export interface ToastAction {
  label: string
  run: () => void
}

export interface Toast {
  id: number
  kind: 'error' | 'success' | 'info'
  text: string
  action?: ToastAction
}

let nextId = 1

export const useToastStore = defineStore('toast', {
  state: () => ({ toasts: [] as Toast[] }),
  actions: {
    push(kind: Toast['kind'], text: string, action?: ToastAction) {
      const id = nextId++
      this.toasts.push({ id, kind, text, action })
      // an actionable toast lives longer (the click needs a fair window)
      const ttl = kind === 'error' ? 6000 : action ? 8000 : 3500
      setTimeout(() => this.dismiss(id), ttl)
    },
    error(text: string) {
      this.push('error', text)
    },
    success(text: string, action?: ToastAction) {
      this.push('success', text, action)
    },
    info(text: string, action?: ToastAction) {
      this.push('info', text, action)
    },
    /** run the toast's action and dismiss it (the button's handler) */
    runAction(id: number) {
      const t = this.toasts.find((x) => x.id === id)
      if (!t?.action) return
      t.action.run()
      this.dismiss(id)
    },
    dismiss(id: number) {
      this.toasts = this.toasts.filter((t) => t.id !== id)
    },
  },
})
