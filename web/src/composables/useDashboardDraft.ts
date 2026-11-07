/**
 * useDashboardDraft (add-dashboard-refactoring §3.3/§3.4, slice C): the
 * edit-mode draft + the undo/redo history. ONE home for the working
 * copy so the grid editor, config panel, and settings panel share state
 * without prop-drilling mutations.
 *
 * Undo model: SNAPSHOT checkpoints. Every semantic mutation boundary
 * (a drag/resize end, a keyboard nudge, an add/remove/duplicate, a
 * committed config or settings change) calls checkpoint() FIRST — the
 * pre-mutation JSON lands on the undo stack (cap 50, §3.3) — then the
 * caller mutates draft.value directly. undo() pops the stack (current
 * state moves to redo), redo() reverses it. Snapshots are whole-doc
 * JSON: simple, and the doc is capped at 256 KiB by the server anyway.
 */
import { computed, ref } from 'vue'
import { migrateDoc } from '@/lib/dashboardLayout'
import type { DashboardDoc } from '@/api/types'

/** the draft-history cap (design 3.3: 50 ops) */
export const HISTORY_CAP = 50

/** safe deep clone (parse-of-stringify; the fallback returns the source
 *  on a non-serializable doc rather than throwing mid-edit) */
function clone<T>(v: T): T {
  try {
    return JSON.parse(JSON.stringify(v)) as T
  } catch {
    return v
  }
}

/** safe snapshot restore (undo/redo): a corrupt history entry leaves
 *  the draft untouched instead of crashing the editor */
function restore(snapshot: string, fallback: DashboardDoc): DashboardDoc {
  try {
    return JSON.parse(snapshot) as DashboardDoc
  } catch {
    return fallback
  }
}

/** a live-region announcement queued by grid mutations (§3.3 a11y) */
export interface DraftAnnouncement {
  id: number
  text: string
}

export function useDashboardDraft(source: DashboardDoc) {
  /** the working copy — v2 from the first frame (§3.1: edit saves v2);
   *  edits never touch the stored doc until Save */
  const draft = ref<DashboardDoc>(clone(migrateDoc(source)))
  const original = JSON.stringify(draft.value)

  const undoStack = ref<string[]>([])
  const redoStack = ref<string[]>([])
  const announcement = ref<DraftAnnouncement | null>(null)
  let announceSeq = 0

  const dirty = computed(() => JSON.stringify(draft.value) !== original)
  const canUndo = computed(() => undoStack.value.length > 0)
  const canRedo = computed(() => redoStack.value.length > 0)

  /**
   * checkpoint(label) — push the CURRENT state onto the undo stack
   * BEFORE the caller mutates the draft. Called at semantic boundaries
   * only (never per keystroke: text inputs checkpoint on change/blur).
   */
  function checkpoint() {
    undoStack.value.push(JSON.stringify(draft.value))
    if (undoStack.value.length > HISTORY_CAP) undoStack.value.splice(0, undoStack.value.length - HISTORY_CAP)
    redoStack.value = []
  }

  function announce(text: string) {
    announcement.value = { id: ++announceSeq, text }
  }

  function undo(): boolean {
    const prev = undoStack.value.pop()
    if (prev === undefined) return false
    redoStack.value.push(JSON.stringify(draft.value))
    draft.value = restore(prev, draft.value)
    announce('Change undone')
    return true
  }

  function redo(): boolean {
    const next = redoStack.value.pop()
    if (next === undefined) return false
    undoStack.value.push(JSON.stringify(draft.value))
    draft.value = restore(next, draft.value)
    announce('Change redone')
    return true
  }

  /** Save-time normalization (the same contract the old builder had):
   *  trim names/titles, drop empty optional strings, keep version 2. */
  function normalized(): DashboardDoc {
    const out = clone(draft.value) as DashboardDoc
    out.version = 2
    out.name = out.name.trim()
    for (const w of out.widgets) {
      w.title = (w.title ?? '').trim()
      w.query.filters = (w.query.filters ?? '').trim() || undefined
      w.query.groupBy = (w.query.groupBy ?? '').trim() || undefined
      w.query.metric = (w.query.metric ?? '').trim() || undefined
    }
    if (out.filters) {
      out.filters.pinned = (out.filters.pinned ?? '').trim() || undefined
      out.filters.vars = out.filters.vars?.filter((v) => v.key.trim()) ?? []
      if (!out.filters.vars.length) delete out.filters.vars
      if (!out.filters.pinned && !out.filters.vars?.length && !out.filters.time) delete out.filters
    }
    if (!out.refresh) delete out.refresh
    return out
  }

  return {
    draft,
    dirty,
    canUndo,
    canRedo,
    announcement,
    checkpoint,
    announce,
    undo,
    redo,
    normalized,
  }
}

export type DashboardDraft = ReturnType<typeof useDashboardDraft>
