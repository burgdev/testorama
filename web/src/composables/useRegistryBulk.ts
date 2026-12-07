/**
 * useRegistryBulk (fix-defect-surfaces-2, the owner's refinement 2:
 * "In a testrun I should also be able to merge, delete and mute
 * defects (with checkboxes, same as with the main defect view)"): the
 * ONE bulk-action engine every registry-bearing surface mounts — the
 * main defects view AND the run report's Defects tab. Extracted from
 * DefectsView's own handlers verbatim (the T1/T2 tier laws, the
 * optimistic states, the toasts); the CALLER supplies its feeds
 * (rows, queue), its selection, its acting ref, its deferred engine
 * and its refetch — the logic never forks.
 *
 * "Delete" in the owner's words is the registry's own destructive
 * verb: the INVALID transition ("closed as not a defect") — the same
 * action the main view's bulk bar carries; there is no hard-delete
 * endpoint (defects close, they never vanish: occurrences and history
 * stay auditable).
 */
import { ref, type Ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'

import { useToastStore } from '@/stores/toast'
// pi-lens-ignore: typescript(2614), typescript -- the LSP cascade misfires here: MuteDefectCases.vue exports MuteCaseRow and vue-tsc -b passes this file
import type { MuteCaseRow } from '@/components/defects/MuteDefectCases.vue'
import type { DeferredActionEngine } from '@/composables/useDeferredAction'
import type { UnifiedRow } from '@/components/defects/registryRows'
import { shortId } from '@/lib/entityId'

const PAST_TENSE: Record<string, string> = {
  known: 'acknowledged',
  fixed: 'marked fixed',
  verified: 'verified',
  invalid: 'invalidated',
}

export interface RegistryBulkOptions {
  /** the project slug (a getter: the surface may switch projects) */
  project: () => string
  /** the filtered unified rows (the transition targets read them) */
  rows: () => UnifiedRow[]
  /** the caller's selection (shared with the lane's checkboxes) */
  selectedIds: Ref<Set<string>>
  /** the caller's in-flight action id (disables controls) */
  acting: Ref<string>
  /** the T1 engine (optimistic + hold + Undo under the threshold) */
  deferred: DeferredActionEngine
  /** the caller's queue feed (the queue-bulk optimistic apply) */
  queue: Ref<{ id: string }[]>
  /** the queue's whole-set total (the badge follows the optimistic apply) */
  queueTotal: Ref<number>
  /** refetch everything the actions touched */
  refetch: () => unknown
  /** "open the list" toast action target (chips → open) */
  openOpenList: () => void
}

export function useRegistryBulk(o: RegistryBulkOptions) {
  const toast = useToastStore()

  /** SELECTION MODE (openspec unify-defects-runs-anatomy, Q5): a phone
   *  has no hover, so the per-row checkbox (revealed on hover, focus or
   *  a first checked row) had no way in: the first single-row selection
   *  went through "select all shown" and unticking. The pane head's
   *  SELECT verb enters this mode: every row's checkbox is revealed, a
   *  tap on a row toggles its selection and never opens it, the bulk bar
   *  renders from zero selected (its verbs disabled at zero) with a
   *  Done verb, and Esc leaves it (the Esc ladder's last rung). Never a
   *  long press: the laws ask for a tap and a keyboard equivalent of
   *  every hover affordance. The flag is the host's: it outlives a
   *  selection and dies with Done or Esc */
  const selecting = ref(false)

  /** a bulk transition rides the T1 engine when below the threshold
   *  (the lane's strip already confirmed the T2 cases): optimistic
   *  state move, hold, Undo restores every row. The T2-confirmed path
   *  sends at once (a strip confirmation IS the commit: no undo after
   *  it). */
  function bulkTransition(to: string, immediate = false) {
    const targets = o.rows().filter((r) => o.selectedIds.value.has(r.id) && r.kind === 'defect')
    if (!targets.length) return
    const ids = targets.map((r) => r.id)
    const n = ids.length
    const before = new Map(targets.map((r) => [r.id, r.defect!.state] as const))
    const selection = new Set(o.selectedIds.value)
    const run = async () => {
      try {
        const res = await api<{ data: { applied: number; failed: number } }>(
          `/api/v1/projects/${o.project()}/defects/bulk`,
          { method: 'POST', body: { ids, action: 'transition', to } },
        )
        const { applied, failed } = res.data
        if (failed)
          toast.push('error', `${applied} ${PAST_TENSE[to] ?? to}. ${failed} could not move: open the list`, {
            label: 'Open the list',
            run: o.openOpenList,
          })
      } catch (err) {
        toast.error(failText('Bulk action failed', err))
      }
      void o.refetch()
    }
    if (immediate) {
      for (const r of targets) r.defect!.state = to
      o.selectedIds.value = new Set()
      void run()
      return
    }
    o.deferred.defer({
      key: `bulk-${to}-${Date.now()}`,
      request: {
        method: 'POST',
        path: `/api/v1/projects/${o.project()}/defects/bulk`,
        body: { ids, action: 'transition', to },
      },
      apply: () => {
        for (const r of targets) r.defect!.state = to
        o.selectedIds.value = new Set()
      },
      revert: () => {
        for (const r of targets) r.defect!.state = before.get(r.id) ?? r.defect!.state
        o.selectedIds.value = selection
      },
      toast: `${n} defect${n === 1 ? '' : 's'} ${PAST_TENSE[to] ?? to}.`,
      onDone: () => void o.refetch(),
    })
  }

  /** the server's {applied, failed} answer (§1.3 Bulk): counts only */
  async function bulkCategory(category: string) {
    const ids = [...o.selectedIds.value]
    if (!ids.length) return
    o.acting.value = 'bulk'
    try {
      const res = await api<{ data: { applied: number; failed: number } }>(
        `/api/v1/projects/${o.project()}/defects/bulk`,
        { method: 'POST', body: { ids, action: 'category', category } },
      )
      const { applied, failed } = res.data
      if (applied) toast.success(`${applied} defect${applied === 1 ? '' : 's'} moved to ${category}.`)
      if (failed) toast.error(`${failed} could not move.`)
      o.selectedIds.value = new Set()
      void o.refetch()
    } catch (err) {
      toast.error(failText('Category change failed', err))
    } finally {
      o.acting.value = ''
    }
  }

  /** the registry MERGE verb: N selected defects, one survivor; each
   *  non-survivor merges through the ATOMIC endpoint */
  async function bulkMerge(survivorId: string, sourceIds: string[]) {
    if (!sourceIds.length) return
    o.acting.value = 'bulk'
    const survivorTitle = o.rows().find((r) => r.id === survivorId)?.defect?.title ?? survivorId
    let merged = 0
    let notBroadened = 0
    let failed = 0
    for (const id of sourceIds) {
      try {
        const res = await api<{ data: { broadened?: boolean } }>(
          `/api/v1/projects/${o.project()}/defects/${id}/merge`,
          { method: 'POST', body: { into: survivorId, note: `registry bulk merge into ${survivorId}` } },
        )
        merged++
        if (!res.data.broadened) notBroadened++
      } catch {
        failed++
      }
    }
    o.selectedIds.value = new Set()
    const tail = failed ? ` ${failed} could not merge: open the list.` : ''
    if (notBroadened) {
      toast.info(
        `Merged ${merged} defect${merged === 1 ? '' : 's'} into "${survivorTitle}": occurrences carried. ${notBroadened} re-entered triage (no single pattern covers both shapes honestly) and may open suggestions for a human.${tail}`,
      )
    } else {
      toast.success(
        `Merged ${merged} defect${merged === 1 ? '' : 's'} into "${survivorTitle}": occurrences carried, the pattern keeps them attached.${tail}`,
      )
    }
    o.acting.value = ''
    void o.refetch()
  }

  /** queue Merge: every selected medium-tier suggestion confirms as
   *  the one-click merge (attach + case link into its candidate) */
  async function queueMergeMany(ids: string[]) {
    if (!ids.length) return
    o.acting.value = 'bulk'
    let merged = 0
    let failed = 0
    for (const id of ids) {
      try {
        await api(`/api/v1/projects/${o.project()}/triage/queue/${id}/confirm`, {
          method: 'POST',
          body: { note: 'merged from the registry bulk merge: attach + case link' },
        })
        merged++
      } catch {
        failed++
      }
    }
    o.selectedIds.value = new Set()
    const tail = failed ? ` ${failed} could not merge: open the queue.` : ''
    toast.success(
      `Merged ${merged} suggestion${merged === 1 ? '' : 's'}: occurrences attached, cases linked. No fingerprint was rewritten.${tail}`,
    )
    o.acting.value = ''
    void o.refetch()
  }

  /** queue bulk (confirm/dismiss): T1 optimistic over the queue feed */
  function queueBulk(action: 'confirm' | 'dismiss', ids: string[], until?: number) {
    const n = ids.length
    if (!n) return
    const prev = o.queue.value
    const prevTotal = o.queueTotal.value
    o.deferred.defer({
      key: `queue-bulk-${action}-${Date.now()}`,
      request: {
        method: 'POST',
        path: `/api/v1/projects/${o.project()}/triage/queue/bulk`,
        body: until ? { ids, action, until } : { ids, action },
      },
      apply: () => {
        o.queue.value = prev.filter((x) => !ids.includes(x.id)) as typeof prev
        o.queueTotal.value = Math.max(0, o.queueTotal.value - n)
      },
      revert: () => {
        o.queue.value = prev
        o.queueTotal.value = prevTotal
      },
      toast: `${n} suggestion${n === 1 ? '' : 's'} ${action === 'confirm' ? 'confirmed' : 'dismissed'}.`,
      onDone: () => void o.refetch(),
    })
  }

  // the bulk Mute cases strip: the union of the selected defects' linked cases
  const bulkMuteCases = ref<MuteCaseRow[] | null>(null)
  const bulkMuteLoading = ref(false)

  async function openBulkMute() {
    const ids = [...o.selectedIds.value]
    if (!ids.length) return
    bulkMuteLoading.value = true
    const union = new Map<string, MuteCaseRow>()
    await Promise.allSettled(
      ids.map(async (id) => {
        try {
          const res = await api<{ data: { links: { caseId: string; fullName: string }[] } }>(
            `/api/v1/projects/${o.project()}/defects/${id}`,
          )
          for (const l of res.data.links)
            union.set(l.caseId, { caseId: l.caseId, fullName: l.fullName || shortId('case', l.caseId) })
        } catch {
          /* a closed defect may have emptied; the rest still mute */
        }
        return undefined
      }),
    )
    bulkMuteLoading.value = false
    if (!union.size) {
      toast.info('The selected defects have no linked cases.')
      return
    }
    bulkMuteCases.value = [...union.values()]
  }

  function onBulkMuteDone() {
    bulkMuteCases.value = null
    void o.refetch()
  }

  return {
    bulkTransition,
    bulkCategory,
    bulkMerge,
    queueMergeMany,
    queueBulk,
    openBulkMute,
    onBulkMuteDone,
    bulkMuteCases,
    bulkMuteLoading,
    selecting,
  }
}
