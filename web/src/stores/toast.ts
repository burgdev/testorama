/** Minimal toast bus: message + kind, auto-expire. Rendered once in App. */
import { defineStore } from 'pinia'

export interface Toast {
  id: number
  kind: 'error' | 'success' | 'info'
  text: string
}

let nextId = 1

export const useToastStore = defineStore('toast', {
  state: () => ({ toasts: [] as Toast[] }),
  actions: {
    push(kind: Toast['kind'], text: string) {
      const id = nextId++
      this.toasts.push({ id, kind, text })
      setTimeout(() => this.dismiss(id), kind === 'error' ? 6000 : 3500)
    },
    error(text: string) {
      this.push('error', text)
    },
    success(text: string) {
      this.push('success', text)
    },
    info(text: string) {
      this.push('info', text)
    },
    dismiss(id: number) {
      this.toasts = this.toasts.filter((t) => t.id !== id)
    },
  },
})
