/**
 * THE live-entity composable (add-design-system S-L, DESIGN.md §8.5
 * row 3): what happens when the entity OPEN in detail changes under
 * the user (a defect re-triaged while its page is open).
 *
 * THE DIRTY LAW'S COUSIN: a live update arriving while the user has
 * UNSAVED EDITS never overwrites the form. The surface gets the
 * inline conflict banner instead ("This defect changed. Reload ·
 * Keep editing" — RefreshStaleNote's `conflict` variant), and the
 * choice is the user's:
 *  - `reload()` — take the fresh truth (the host's applier runs, its
 *    edit state resets), then the quiet "Updated just now" line arms;
 *  - `keepEditing()` — the edits win; the banner goes and the
 *    pending snapshot is dropped (the eventual save reconciles; a
 *    LATER arrival re-arms the banner — a new change is new news).
 *
 * With NO unsaved edits the update applies in place (§8.5 row 1: the
 * status capsule crossfades — the host keys its crossfade on
 * `updateSeq`) plus the QUIET LINE in the detail header,
 * "Updated just now · Show changes", dwelling 6s (re-armed by every
 * later update; `showChanges()` dismisses it — the host may scroll to
 * or highlight what changed, its call).
 *
 * TRANSPORT-AGNOSTIC: the host owns how it LEARNS of the change (an
 * SSE frame, a polling true-up, a background refetch). It calls
 * `apply(applier)` once it has the FRESHER snapshot in hand; this
 * composable owns the where-is-the-user state machine so the open
 * defect, an open case and the report's entity surfaces cannot drift.
 */
import { onBeforeUnmount, ref, type Ref } from 'vue'

export interface UseLiveEntityOptions {
  /** the host's unsaved-edit probe (true = the user is editing) */
  dirty: () => boolean
  /** the quiet line's dwell in ms (default 6000, §8.5) */
  quietMs?: number
}

export interface UseLiveEntity {
  /** the quiet "Updated just now · Show changes" line is showing */
  updatedJustNow: Ref<boolean>
  /** bumped on every in-place application — hosts key capsule
   *  crossfades / row flashes on it */
  updateSeq: Ref<number>
  /** the unsaved-edit conflict banner is showing (L.5) */
  conflict: Ref<boolean>
  /** a fresher truth arrived for the open entity: apply now, or arm
   *  the conflict banner when the user is dirty (never overwrite) */
  apply: (applier: () => void) => void
  /** the banner's "Reload": run the LATEST pending update, clear */
  reload: () => void
  /** the banner's "Keep editing": the edits win, banner clears */
  keepEditing: () => void
  /** the quiet line's "Show changes" link: dismiss the line */
  showChanges: () => void
}

export function useLiveEntity(opts: UseLiveEntityOptions): UseLiveEntity {
  const quietMs = opts.quietMs ?? 6000
  const updatedJustNow = ref(false)
  const updateSeq = ref(0)
  const conflict = ref(false)
  let pendingApply: (() => void) | null = null
  let quietTimer: ReturnType<typeof setTimeout> | null = null

  function armQuietLine(): void {
    updatedJustNow.value = true
    if (quietTimer) clearTimeout(quietTimer)
    quietTimer = setTimeout(() => {
      quietTimer = null
      updatedJustNow.value = false
    }, quietMs)
  }

  function runApplier(applier: () => void): void {
    applier()
    updateSeq.value++
    armQuietLine()
  }

  function apply(applier: () => void): void {
    if (opts.dirty()) {
      // NEVER overwrite unsaved edits: hold the freshest applier and
      // show the banner (a second arrival while dirty just swaps the
      // pending applier — reload runs the LATEST truth)
      pendingApply = applier
      conflict.value = true
      return
    }
    // clean hands end any lingering ask: a stale banner (the user
    // saved or discarded since it armed) is superseded by the fresh
    // truth that is about to apply — the ask dies, the update lands
    conflict.value = false
    pendingApply = null
    runApplier(applier)
  }

  function reload(): void {
    if (!conflict.value) return
    conflict.value = false
    const run = pendingApply
    pendingApply = null
    if (run) runApplier(run)
  }

  function keepEditing(): void {
    conflict.value = false
    pendingApply = null
  }

  function showChanges(): void {
    updatedJustNow.value = false
  }

  onBeforeUnmount(() => {
    if (quietTimer) clearTimeout(quietTimer)
    quietTimer = null
    pendingApply = null
    conflict.value = false
    updatedJustNow.value = false
  })

  return { updatedJustNow, updateSeq, conflict, apply, reload, keepEditing, showChanges }
}
