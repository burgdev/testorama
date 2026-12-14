/**
 * useDeferredAction (openspec add-defect-view-refactoring §1.2, slice
 * S2): the T1 engine. The UI applies an action optimistically and HOLDS
 * the request for 6 s; the toast carries Undo, which cancels before
 * anything is sent, so it is a TRUE undo with zero server side effects.
 *
 * Why holding, not a reverse transition: undoing `fixed` by sending
 * `fixed→known` would be a human reopen — it pins verifyExempt for the
 * defect's lifetime and does not restore the mutes `fixed` lifted. A
 * reverse call is therefore not an undo. Holding the request is.
 *
 * Flush triggers (exactly one send, ever):
 *   - the 6 s timeout;
 *   - a second T1 action starting (the previous one queues first);
 *   - any navigation (a router guard, awaited);
 *   - pagehide and component unmount (keepalive fetches — the page is
 *     going away, a normal awaited request may never complete).
 *
 * A failed send REVERTS the optimistic state and toasts the error: the
 * UI never shows a state the server rejected. Sends serialize on one
 * ordered chain, so a second action during an in-flight send waits
 * its turn instead of being dropped.
 *
 * A crash or hard kill inside the hold window loses the action; this is
 * accepted because the toast states what is pending and pagehide covers
 * the navigations (design §6 risk register).
 */
import { onBeforeUnmount, ref, type InjectionKey, type Ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import { apiBase } from '@/lib/runtimeEnv'
import { useToastStore } from '@/stores/toast'

/** the hold window: how long a T1 action waits for Undo */
export const T1_HOLD_MS = 6000

export interface DeferredRequest {
  method: string
  path: string
  body?: unknown
}

export interface DeferredAction {
  /** identifies the action instance (guards double-flush) */
  key: string
  request: DeferredRequest
  /** the optimistic state change; runs immediately */
  apply: () => void
  /** rolls the optimistic change back (Undo); never touches the server */
  revert: () => void
  /** the toast copy: what happened, e.g. '"login 500s" marked fixed.' */
  toast: string
  kind?: 'success' | 'info'
  /** runs after the request actually lands (reload lanes) */
  onDone?: () => void
}

export interface DeferredActionEngine {
  pending: Ref<DeferredAction | null>
  /** apply optimistically, hold the request, toast with Undo */
  defer: (action: DeferredAction) => void
  /** cancel the pending action: revert local state, send NOTHING */
  undo: () => boolean
  /** send the pending request now (idempotent: one send, ever) */
  flush: () => Promise<void>
  /** wire the route-leave + pagehide flushes; call once from setup */
  install: () => void
}

/** the injection key: the defects shell provides ONE engine per view so
 *  a second T1 action anywhere flushes the first (§1.2) */
export const DEFERRED_ACTION_KEY: InjectionKey<DeferredActionEngine> = Symbol('tor-deferred-action')

/** the pagehide/unmount bearer: read straight from storage — the
 *  keepalive path must never depend on the api client module (it runs
 *  while the page is tearing down, and partial client mocks in specs
 *  would turn a lifeboat into a crash). KEY_STORAGE mirrors
 *  api/client.ts and must stay in sync with it. */
function bearerKey(): string {
  try {
    return localStorage.getItem('testorama.apiKey') ?? ''
  } catch {
    return ''
  }
}

/** a pagehide/unmount send: same URL/headers as api() (absolute, per
 *  the client's request()), keepalive so the browser finishes it after
 *  the page goes away — and it can NEVER reject unhandled (the page is
 *  going away; a sinking lifeboat must not capsize the unmount) */
function keepaliveSend(req: DeferredRequest): void {
  const headers: Record<string, string> = {}
  const key = bearerKey()
  if (key) headers['Authorization'] = `Bearer ${key}`
  if (req.body !== undefined) headers['Content-Type'] = 'application/json'
  try {
    const url = new URL(apiBase() + req.path, window.location.origin).href
    void fetch(url, {
      method: req.method,
      headers,
      body: req.body !== undefined ? JSON.stringify(req.body) : undefined,
      keepalive: true,
      // Cookie sessions must survive the page going away: once
      // apiBase() points the send CROSS-origin (the same-site split:
      // ui.example.com → api.example.com), fetch's default
      // credentials 'same-origin' mode would silently DROP the
      // __Host-session cookie and lose the deferred commit — so the
      // lifeboat sends credentials exactly like the api client's
      // request() (client.ts: credentials: 'include').
      credentials: 'include',
    }).catch(() => {
      /* fire-and-forget by design: the page is going away */
    })
  } catch {
    /* the page is going away; nothing left to tell */
  }
}

export function useDeferredAction(holdMs: number = T1_HOLD_MS): DeferredActionEngine {
  const toast = useToastStore()
  const pending = ref<DeferredAction | null>(null)
  let timer: ReturnType<typeof setTimeout> | null = null
  let toastId: number | null = null
  /** the ordered send chain: sends SERIALIZE (a second T1 never
   *  overtakes the first) and a failed send rolls back + toasts
   *  WITHOUT dropping whatever queues behind it */
  let chain: Promise<void> = Promise.resolve()

  function clearTimer() {
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
  }

  function dismissToast() {
    if (toastId !== null) {
      toast.dismiss(toastId)
      toastId = null
    }
  }

  /** takes the pending action out (timer cleared, Undo toast dead) */
  function take(): DeferredAction | null {
    const action = pending.value
    if (!action) return null
    pending.value = null
    clearTimer()
    dismissToast()
    return action
  }

  async function runSend(action: DeferredAction): Promise<void> {
    try {
      await api(action.request.path, { method: action.request.method, body: action.request.body })
      action.onDone?.()
    } catch (err) {
      // the optimistic state must never outlive a rejected send: the
      // UI rolls back to what the server still believes, loudly.
      // Known wrinkle (reviewer, low priority, documented not changed):
      // if a LATER action B applied optimistically before this failure
      // surfaced, this revert stomps B's local state — B's own send is
      // already queued behind this one on the chain and its onDone
      // reload restores the truth, so the window self-corrects.
      action.revert()
      toast.error(`${action.toast.replace(/\.$/, '')} failed: ${(err as Error).message}`)
    }
  }

  /** queues a send on the ordered chain (never dropped, never reordered) */
  function enqueue(action: DeferredAction): void {
    chain = chain.then(() => runSend(action))
  }

  async function flush(): Promise<void> {
    const action = take()
    if (action) enqueue(action)
    await chain // awaited: navigation guards wait for every queued send
  }

  function undo(): boolean {
    const action = take()
    if (!action) return false
    action.revert()
    return true
  }

  function defer(action: DeferredAction): void {
    const prev = take()
    if (prev) enqueue(prev) // a second T1 action flushes the first (§1.2)
    action.apply()
    pending.value = action
    clearTimer()
    timer = setTimeout(() => void flush(), holdMs)
    toast.push(action.kind ?? 'success', action.toast, {
      label: 'Undo',
      run: () => {
        undo()
      },
    })
    const last = toast.toasts[toast.toasts.length - 1]
    toastId = last ? last.id : null
  }

  function onPageHide() {
    // the page is GENUINELY going away: this send cannot wait for the
    // chain (its microtasks may never run), so it fires now and may
    // overtake an in-flight send on the wire. Accepted race — the
    // window is the same as a hard kill inside the hold (design §6
    // risk register); the server's state machine rejects an
    // out-of-order move and the next load shows the truth.
    const action = take()
    if (action) keepaliveSend(action.request)
  }

  function install(): void {
    // navigation flushes (awaited: the move waits for the send). Any
    // navigation counts — a pending action is never lost on a move,
    // even within the defects routes (opening the detail flushes too).
    // Guarded: the engine also runs under stubbed routers in specs.
    // SAFETY: the vue-router mock in some specs returns a stub without
    // beforeEach; the optional chain keeps the guard registration a
    // no-op there (the type assertion exists only because the real
    // Router type always declares beforeEach).
    const router = useRouter() as unknown as {
      beforeEach?: (guard: () => Promise<boolean>) => () => void
    }
    let unregister: (() => void) | undefined
    if (typeof router?.beforeEach === 'function') {
      unregister = router.beforeEach(async () => {
        await flush()
        return true
      })
    }
    window.addEventListener('pagehide', onPageHide)
    onBeforeUnmount(() => {
      // a pending action is NEVER discarded on unmount — and never
      // OVERTAKES an in-flight chain send: the page is still alive
      // here, so the keepalive send QUEUES behind it (the server sees
      // the actions in the order the UI promised them; firing now
      // would let mark-fixed overtake an in-flight acknowledge, hit
      // the state machine's 409 and lose the move)
      const action = take()
      if (action) chain = chain.then(() => keepaliveSend(action.request))
      unregister?.()
      window.removeEventListener('pagehide', onPageHide)
    })
  }

  return { pending, defer, undo, flush, install }
}
