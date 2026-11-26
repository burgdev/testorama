/**
 * THE router binding for the layer stack (add-design-system S2,
 * DESIGN.md §2.1 + §7.3): `installLayers(router)`, called ONCE from
 * `main.ts` right after the router exists. This is the ONLY module
 * that connects `ui/layers.ts` (router-free by the tier law, L5) to
 * vue-router.
 *
 * THE BACK GUARD — synchronous, the `history.state.position` delta
 * (§7.3, review M2 + the round-3/4 mechanics corrections). Inside
 * `beforeEach`, `delta = window.history.state?.position -
 * stablePosition`, computed and returned with NO `await` before any
 * return: an awaiting guard leaves Back 1 pending and unreverted, so
 * Back 2's guard misreads its delta as −2, and Back 1's late
 * `NAVIGATION_ABORTED` revert then overlaps Back 2's on vue-router's
 * single `pauseState` slot — one revert's `popstate` leaks through as
 * a new navigation (the exact bug this guard exists to prevent).
 *
 *  - `delta === 0`: a push or replace in progress (the browser entry
 *    has not changed — vue-router writes history after the guards). A
 *    dirty layer blocks a page-changing push with its inline ask; a
 *    query/hash step on the same path passes.
 *  - `delta < 0` (Back, any depth): a dirty layer anywhere asks FIRST
 *    (the same check Forward makes — the opus-review fix round; Back
 *    used to skip URL-backed layers before ever checking dirty). A
 *    dirty URL-backed layer's ask REPLAYS on "Discard" (the traversal
 *    itself closes it); a non-URL layer's does not (the Discard IS
 *    the close — replaying would close a second layer). Otherwise,
 *    with a non-URL-backed layer on top, `closeTopForTraversal()`
 *    closes ONE layer and the guard returns `false` — vue-router then
 *    reverts the URL with its own relative `go(-info.delta)`. One
 *    Back closes one layer, whatever the delta.
 *  - `delta > 0` (Forward): NEVER intercepted while the stack is
 *    clean — Forward means "go to where I was" and behaves like a
 *    route change (the transient close runs in `afterEach`). A dirty
 *    top layer is the one exception: it blocks exactly like a push,
 *    because the transient close would silently discard input.
 *
 * `stablePosition` updates and `closeTransient()` run in `afterEach`
 * **only when `failure === undefined`** (the round-2 truth): vue-router
 * fires `afterEach` for a cancelled Back — after the revert `go()` is
 * issued, before it lands — with the failure set. An unconditional
 * update would fold the cancelled entry into `stablePosition` and
 * blind the next delta; an unconditional transient close would close a
 * SECOND layer for one Back.
 *
 * THE SETTLE FLAG: from a cancelled traversal until its revert has
 * landed (`popstate` observed back at `stablePosition`, or the 500ms
 * cap), `layers.isSettling()` is true. A second Back in that window is
 * one more close (the guard recomputes against the unchanged
 * `stablePosition`).
 *
 * A cancelled traversal is NEVER auto-replayed: on "Discard" the layer
 * closes and the caller replays it through `replayBlockedTraversal()`
 * — wait for `isSettling() === false`, then `router.go(delta)` with
 * the ORIGINAL delta, never a `push` (a push mints a new entry and
 * eats the Back slot the traversal was using; the live offender is the
 * board guard's `discardAndLeave`, which task 6b retires onto this
 * contract). On "Keep editing" nothing moves.
 *
 * GUARD ORDERING (round-3 review): in-component leave guards run
 * BEFORE any global `beforeEach`, so no guard registered ahead of the
 * layer guard may await beyond a microtask (`installLoginDoorGuard`
 * is the one pre-existing, bounded exception — §7.3's exact wording).
 * This module installs as early as `main.ts` can call it.
 */
import type { Router } from 'vue-router'
import {
  askTopDirtyLayer,
  closeTopForTraversal,
  closeTransient,
  ensureShellOutlets,
  setSettling,
  isSettling,
  topDirtyLayer,
} from '@/components/ui/layers'

/** the SETTLE CAP (§7.3): the fallback after which a cancelled
 *  traversal is considered settled even if its popstate was missed */
const SETTLE_MS = 500

let installed = false
let boundRouter: Router | null = null
/** the delta of the most recently blocked traversal (the replay's
 *  input; null while none is outstanding) */
let blockedDelta: number | null = null
let settleTimer: ReturnType<typeof setTimeout> | undefined

/** test/dev introspection: the currently blocked traversal's delta */
export function lastBlockedDelta(): number | null {
  return blockedDelta
}

/** THE 'keep' half of the replay rule (§7.3, the fix round): "Keep
 *  editing" declines the ask — the blocked traversal it answered is
 *  no longer owed. App.vue wires this through layers' keep hook
 *  (setDirtyKeepHook), so a later ✕-initiated Discard (which arms no
 *  replay of its own) can never replay a dead delta. */
export function clearBlockedTraversal(): void {
  blockedDelta = null
}

/** true once installLayers ran (guards against a second install
 *  double-registering the hooks) */
export function layersInstalled(): boolean {
  return installed
}

/** await the settle window's end (the replay rule's first half) */
export async function whenSettled(): Promise<void> {
  while (isSettling()) {
    await new Promise((resolve) => setTimeout(resolve, 16))
  }
}

/** Bind the layer stack to the router. main.ts calls this once, after
 *  `createRouter` (the router module itself is OUT of this change's
 *  zone — the install lives here so it never edits it). */
export function installLayers(router: Router): void {
  if (installed) return
  installed = true
  boundRouter = router

  // the shell outlets exist before the app mounts: ToastStack's
  // Teleport needs #tor-toasts, TorCopyButton needs #tor-live
  ensureShellOutlets()

  let stablePosition = readPosition()

  function readPosition(): number {
    const pos = (window.history.state as { position?: number } | null)?.position
    return typeof pos === 'number' ? pos : 0
  }

  function markSettling(): void {
    setSettling(true)
    clearTimeout(settleTimer)
    settleTimer = setTimeout(() => setSettling(false), SETTLE_MS)
  }

  router.beforeEach((to, from) => {
    // SYNCHRONOUS (§7.3): no await before any return.
    const delta = readPosition() - stablePosition
    if (delta < 0) {
      // Back (any depth, including a long-press history jump)
      const outcome = closeTopForTraversal()
      if (outcome.handled) {
        // Only a dirty URL-backed layer's ask owes a replay: the
        // traversal itself is what closes it, so its "Discard"
        // re-issues the Back. A closed layer or a non-URL dirty ask
        // does NOT (the close was the Back's whole effect; replaying
        // go(delta) after that Discard would close ANOTHER layer —
        // opus-review should-fix 10).
        blockedDelta = outcome.replay ? delta : null
        markSettling()
        return false
      }
      return true
    }
    if (delta > 0) {
      // Forward: passes a clean stack (the transient close runs in
      // afterEach); a dirty layer blocks it like a push — no
      // traversal silently discards input
      if (topDirtyLayer()) {
        // a Forward's Discard REPLAYS the traversal (the blocked delta
        // below is what closes the layer) — the ask must say so, or a
        // URL-backed owner would close through its host and race the
        // replay with a second navigation (layers' dirtyAskReplayOwed)
        askTopDirtyLayer(true)
        blockedDelta = delta
        markSettling()
        return false
      }
      return true
    }
    // delta === 0 — push or replace. A dirty layer blocks a
    // PAGE-changing push (a different path or route); query/hash steps
    // on the same path (a selection step, a filter replace, the
    // styleguide's own ?s= writers) never unmount the layer's host and
    // pass — blocking them would ambush background replaces. No
    // settle window here: a cancelled push has no revert to wait for
    // (the opus-review minor — the 500ms window was dead time).
    if (topDirtyLayer() && pageLeaves(to, from)) {
      // nothing owed, ON PURPOSE (the fix round's P1): this branch writes
      // `blockedDelta = null` below, and the stack's `dirtyAskReplayOwed`
      // is the same fact seen by the owner — the two are written
      // together. Even when the ask re-shows one a Back armed, its
      // Discard is the host's close: there is no traversal to replay
      askTopDirtyLayer()
      blockedDelta = null // a push has no traversal to replay
      return false
    }
    return true
  })

  router.afterEach((_to, _from, failure) => {
    if (failure !== undefined) {
      // a cancelled navigation (our own false, or a superseded one):
      // stablePosition stays put (the entry was never confirmed) and
      // NO transient close — one Back must close one layer
      return
    }
    stablePosition = readPosition()
    clearTimeout(settleTimer)
    setSettling(false)
    closeTransient()
  })

  // the settle observation: the cancelled traversal's revert lands as
  // a popstate vue-router swallows — we only watch for history to be
  // back AT stablePosition, which ends the window early
  window.addEventListener('popstate', () => {
    if (isSettling() && readPosition() === stablePosition) {
      clearTimeout(settleTimer)
      setSettling(false)
    }
  })
}

/** true when the navigation leaves the current page (a different path
 *  or route name — the push a dirty layer blocks) */
function pageLeaves(to: { path: string; name?: unknown }, from: { path: string; name?: unknown }): boolean {
  return to.path !== from.path || to.name !== from.name
}

/** THE replay rule (§7.3): on "Discard" — after the layer closed —
 *  re-issue the blocked TRAVERSAL with its original delta. Waits for
 *  the settle window to end first (the cancelled traversal's own
 *  revert must land; two navigations would share vue-router's single
 *  pauseState slot), then `router.go(delta)` — NEVER a push, which
 *  mints a new entry and eats the Back slot the traversal was using.
 *  A no-op when nothing is blocked (or the block was a push). */
export async function replayBlockedTraversal(): Promise<boolean> {
  const delta = blockedDelta
  blockedDelta = null
  const router = boundRouter
  if (delta == null || delta === 0 || !router) return false
  await whenSettled()
  router.go(delta)
  return true
}
