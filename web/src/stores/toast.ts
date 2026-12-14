/** Minimal toast bus: message + kind, auto-expire, optional action.
 * Rendered once in App (ToastStack). An action (e.g. the Delete-with-
 * Undo contract, add-dashboard-refactoring §3.3) renders as a button in
 * the toast and keeps the toast alive a little longer so it is
 * clickable.
 *
 * S-L (add-design-system §8.5, the off-screen row): LIVE-ORIGIN
 * toasts — "their testrun finished", a mention — coalesce to AT MOST
 * ONE PER SOURCE PER 5s: pushes with the same `source` inside the
 * window MERGE into the showing toast, its count ticks and its text
 * is rebuilt ("3 testruns finished" — the caller's `textFor(count)`
 * pluralizes), and the expiry re-arms so the merged toast lives its
 * full TTL from the LAST bump. The window slides from the last bump
 * (a burst coalesces fully; a slow trickle keeps one live counter,
 * and a fresh toast appears once the old one expired 5s+ after its
 * last bump — the recorded reading of "one per 5s").
 *
 * Plain `push()` (no source) is UNCHANGED: immediate, never
 * coalesced — the ~20 existing call sites keep their contract.
 *
 * THE ZEN QUEUE (§8.5 + §7.6): while zen is active the user chose a
 * chrome-free surface — live toasts QUEUE instead of showing
 * (`setZen(true)`; ToastStack syncs it from the route) and REPLAY on
 * exit, batch-coalesced per source (a long zen session with 50
 * finishes replays as ONE "50 testruns finished", not 50 toasts).
 * Toasts already visible when zen begins are left to expire — they
 * were announced; pulling them back is churn. The queue is capped
 * (MAX_QUEUE; the OLDEST whole groups drop — a quiet zen session
 * never grows memory). */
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
  /** S-L: the live-origin source key this toast coalesces by */
  source?: string
  /** S-L: how many pushes this toast has merged (drives textFor) */
  count?: number
  /** S-L: the last coalescing bump (epoch ms) — the window slides */
  at?: number
}

/** a zen-queued live toast: the final text is rebuilt on every merge
 *  so replay needs no callbacks in state */
interface QueuedToast {
  source: string
  kind: Toast['kind']
  text: string
  count: number
  action?: ToastAction
}

/** how long a coalescing window stays open after the last bump */
const COALESCE_WINDOW_MS = 5000
/** the zen queue cap: distinct-source groups, oldest dropped first */
const MAX_QUEUE = 40

let nextId = 1
/** dismissal timers by toast id (module scope: functions/timers are
 *  not store state; a bump must re-arm its toast's timer) */
const timers = new Map<number, ReturnType<typeof setTimeout>>()

function ttlOf(kind: Toast['kind'], action?: ToastAction): number {
  // an actionable toast lives longer (the click needs a fair window)
  return kind === 'error' ? 6000 : action ? 8000 : 3500
}

export const useToastStore = defineStore('toast', {
  state: () => ({
    toasts: [] as Toast[],
    queue: [] as QueuedToast[],
    /** S-L: zen is active — live toasts queue instead of showing */
    zen: false,
  }),
  actions: {
    /** arm/disarm the zen queue; exiting REPLAYS the queue, batched
     *  per source (ToastStack owns the sync, reading the route) */
    setZen(on: boolean) {
      const was = this.zen
      this.zen = on
      if (was && !on) this.replayQueue()
    },

    /** the coalesced live-origin push (§8.5: one per source per 5s) */
    pushLive(source: string, textFor: (count: number) => string, kind: Toast['kind'] = 'info', action?: ToastAction) {
      if (this.zen) {
        this.enqueue(source, textFor, kind, action)
        return
      }
      const now = Date.now()
      // merge into the showing toast from this source while it is
      // alive AND inside the window (sliding from its last bump —
      // `at` is the bump time, not creation). Several same-source
      // toasts can coexist once windows expired; the LATEST one owns
      // the open window — an expired-window toast never absorbs a
      // fresh push (that would silently drop the new event)
      const open = [...this.toasts]
        .reverse()
        .find((t) => t.source === source && now - (t.at ?? 0) < COALESCE_WINDOW_MS)
      if (open) {
        open.count = (open.count ?? 1) + 1
        open.text = textFor(open.count)
        open.at = now
        this.rearm(open.id, ttlOf(open.kind, open.action))
        return
      }
      const id = nextId++
      this.toasts.push({ id, kind, text: textFor(1), action, source, count: 1, at: now })
      this.rearm(id, ttlOf(kind, action))
    },

    enqueue(source: string, textFor: (count: number) => string, kind: Toast['kind'], action?: ToastAction) {
      const held = this.queue.find((q) => q.source === source)
      if (held) {
        held.count += 1
        held.text = textFor(held.count)
        held.kind = kind
        return
      }
      this.queue.push({ source, kind, text: textFor(1), count: 1, action })
      if (this.queue.length > MAX_QUEUE) this.queue.splice(0, this.queue.length - MAX_QUEUE)
    },

    /** zen exit: replay the queue — each source as ONE toast with its
     *  coalesced text (re-entering zen mid-replay re-queues the rest;
     *  the replay re-checks `this.zen` per group) */
    replayQueue() {
      const groups = this.queue
      this.queue = []
      for (const g of groups) {
        if (this.zen) {
          this.queue.push(g)
          continue
        }
        const id = nextId++
        this.toasts.push({ id, kind: g.kind, text: g.text, action: g.action, source: g.source, count: g.count, at: Date.now() })
        this.rearm(id, ttlOf(g.kind, g.action))
      }
    },

    /** (re)arm a toast's dismissal timer — a bump extends its life */
    rearm(id: number, ttl: number) {
      const old = timers.get(id)
      if (old) clearTimeout(old)
      timers.set(
        id,
        setTimeout(() => this.dismiss(id), ttl),
      )
    },

    push(kind: Toast['kind'], text: string, action?: ToastAction) {
      const id = nextId++
      this.toasts.push({ id, kind, text, action })
      // an actionable toast lives longer (the click needs a fair window)
      this.rearm(id, ttlOf(kind, action))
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
      const timer = timers.get(id)
      if (timer) {
        clearTimeout(timer)
        timers.delete(id)
      }
    },
  },
})
