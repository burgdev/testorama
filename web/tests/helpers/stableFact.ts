/**
 * The stable-fact wait (openspec fix-web-red-set, design 2; the test
 * strategy's law: no oracle waits on a transient state).
 *
 * A spec reads a fact the mounted component ITSELF publishes (a toast
 * in the store the mount installed, a mock's call count after the
 * component's settle, an element's attribute) after WAITING for it,
 * never at an instant behind a fixed number of flushes and never after
 * a fixed sleep. The clock bounds how long the fact is awaited and is
 * never the oracle: a widened bound is never the fix of a red, and a
 * red here means the product did not publish the fact.
 *
 * Three shapes, one per cause of a flake:
 *
 *   waitForFact(what, probe)   a fact behind a request the component
 *                              resolves: the probe is the assertion,
 *                              polled to the one bound; on timeout the
 *                              failure names the fact and the last value
 *                              the probe read
 *   piniaOf(w) / toastsOf(w)   a store the mounted component reads is
 *                              read back, and written, through the
 *                              mount's OWN Pinia, never through a store
 *                              resolved against whatever Pinia is active
 *                              at the moment (under load it was another
 *                              instance, and no wait could ever see the
 *                              fact)
 *   pastOwnTimer(ms)           a fact behind the component's OWN timer
 *                              (a debounce, a cadence): the spec
 *                              installs the fake clock BEFORE the action,
 *                              advances by the product's constant once
 *                              (its source line cited in the spec),
 *                              flushes, and reads ONCE
 *
 * Every converted spec is proven by two mutants: the publication
 * removed turns the spec red naming the fact; the publication held
 * back (behind one macrotask) leaves the spec green, and the same copy
 * with the wait removed (the early read restored) red.
 */
import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { vi } from 'vitest'
import { getActivePinia, setActivePinia, type Pinia } from 'pinia'
import { useToastStore, type Toast } from '@/stores/toast'

/**
 * THE BOUND of every wait: how long a fact may take to be published.
 *
 * THE QUIET MEASUREMENT (2026-11-30, load average 5 at the start and 3
 * at the end): the slowest converted fact, the detection policy form's
 * save (its PUT resolving, the form re-rendering on `saving`, then the
 * toast store's push; DetectionPolicyForm.vue:381), read 10.2 ms after
 * the click (median) and 16.5 ms (worst) over 11 runs; the case header's
 * assign PUT read 1.9 ms (median) and 4.9 ms (worst) over 11 runs; the
 * pattern save's toast under 0.1 ms. THE MULTIPLE: this bound is about
 * 120 times the worst quiet reading. On the loaded box (load average 16
 * to 33, the same day) the same facts read 218 ms (median) and 431 ms
 * (worst), which the bound still covers about 4.6 times. THE FACT IT
 * PROVES: the component PUBLISHED the fact (a removed push times out
 * red, naming it), where a fixed flush or a 1700 ms sleep proved only
 * the clock. Never widen it to make a red green: a red here is a fact
 * the product did not publish.
 */
export const FACT_BOUND_MS = 2000
/** the poll's step, in ms: the probe runs about every step of the bound */
const FACT_POLL_MS = 20

/**
 * Wait for a fact the mounted component publishes, then let the spec's
 * assertion follow. `what` names the fact in the failure ("the toast
 * store carries ..."); `probe` is the assertion on it, run every
 * FACT_POLL_MS until it passes or the bound ends. On timeout the failure
 * names the fact and the last value the probe read (the assertion's own
 * message).
 *
 * Under a fake clock vitest's waitFor moves the fake clock forward by
 * the poll step on every probe, so a wait moves fake time by at most
 * the bound; a fact behind the component's OWN timer takes pastOwnTimer,
 * never this wait.
 */
export async function waitForFact(what: string, probe: () => void | Promise<void>): Promise<void> {
  try {
    await vi.waitFor(probe, { timeout: FACT_BOUND_MS, interval: FACT_POLL_MS })
  } catch (err) {
    const last = err instanceof Error ? err.message : String(err)
    throw new Error(`waitForFact timed out after ${FACT_BOUND_MS} ms: ${what}. Last read: ${last}`, { cause: err })
  }
}

/**
 * The mount's own Pinia instance: the one the wrapper's app context
 * installed (`global.plugins`). A store the mounted component reads is
 * read back, and written, through this instance.
 */
export function piniaOf(w: VueWrapper): Pinia {
  const pinia = w.vm.$.appContext.config.globalProperties.$pinia as Pinia | undefined
  if (!pinia) throw new Error('piniaOf: the mount installed no Pinia; pass it in global.plugins')
  return pinia
}

/** the toast store's toasts, read through the mount's own Pinia */
export function toastsOf(w: VueWrapper): Toast[] {
  return useToastStore(piniaOf(w)).toasts
}

/**
 * Drain every live toast and cancel every armed auto-dismissal timer
 * belonging to `target`'s Pinia (openspec fix-defects-inert-keys-toast).
 *
 * `useToastStore.push` arms a `setTimeout(() => this.dismiss(id), ttl)`
 * that `wrapper.unmount()` never clears (Pinia's `install` registers no
 * unmount hook). When an orphaned timeout fires in a later cell, Pinia's
 * action wrapper calls `setActivePinia` with the dead cell's Pinia,
 * hijacking global `activePinia`. Call this in `afterEach` (after
 * unmounting wrappers and before `vi.useRealTimers()`) for every Pinia
 * a cell created.
 *
 * Point-in-time sweep: only toasts already present are dismissed; any
 * push after `drainToasts` arms its own timer normally. Uses public
 * `Pinia` API only (`pinia.state.value`) and preserves the caller's
 * active Pinia.
 */
export function drainToasts(target: VueWrapper | Pinia): void {
  const pinia = 'state' in target ? target : piniaOf(target)
  if (!('toast' in pinia.state.value)) return
  const prev = getActivePinia()
  const store = useToastStore(pinia)
  for (const t of [...store.toasts]) store.dismiss(t.id)
  store.queue = []
  if (prev !== pinia) setActivePinia(prev)
}

/**
 * Pass the component's OWN timer (a debounce, a cadence) of
 * `durationMs`: the fake clock advances by the duration plus one tick
 * (the product's constant, its source line cited in the spec), the
 * promises flush, and ONE read follows. Install the fake clock BEFORE
 * the action that arms the timer, never after it: a timer armed on the
 * real clock is not moved by any advance, and the component's own
 * clear of it cannot reach it once the clock is faked.
 */
export async function pastOwnTimer(durationMs: number): Promise<void> {
  if (!vi.isFakeTimers()) throw new Error('pastOwnTimer: install the fake clock (vi.useFakeTimers()) before the action, never after it')
  await vi.advanceTimersByTimeAsync(durationMs + 1)
  await flushPromises()
}
