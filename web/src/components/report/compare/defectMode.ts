/**
 * defectMode (openspec fix-compare-unified, opus M1+M4+S1): the pure
 * layer of DEFECT mode — the rail is the defect's occurrences (case ×
 * run, rendered by the existing CaseRunGroups), the diff reads
 * message → trace → steps (message first: it is the defect signal),
 * and PairHeader's line 2 carries BOTH test names (base muted, target
 * primary) plus the defect's fingerprint — the two sides are
 * legitimately different tests, and the header says so.
 */
import type { CaseRunGroup, CaseRunRow, Defect } from '@/api/types'
import type { PairLineChip } from './compareModes'
import { defectTransition } from '@/components/defects/compare/caseRunsView'

/** the pair pane's transition: base status vs the row's (the
 * case-runs wire's body class decides content-changed when carried) */
export function defectPairMeta(base: CaseRunRow | undefined, row: CaseRunRow): { transition: ReturnType<typeof defectTransition>; changed: boolean } {
  return {
    transition: defectTransition(base?.status, row),
    changed: row.body != null && row.body !== 'same',
  }
}

/** M4's defect line 2: the BASE case's name muted, the TARGET's
 * primary, then the defect's fingerprint chip — three facts, one line */
export function defectPairLine(defect: Defect | null, baseName: string, targetName: string): PairLineChip[] {
  const out: PairLineChip[] = []
  if (baseName) out.push({ kind: 'muted', text: baseName, title: 'the base occurrence\'s test' })
  if (baseName && targetName) out.push({ kind: 'muted', text: '→' })
  if (targetName) out.push({ kind: 'plain', text: targetName, title: 'the target occurrence\'s test' })
  if (defect?.fingerprint) {
    out.push({ kind: 'muted', text: `fingerprint ${defect.fingerprint}`, title: `defect ${defect.id}` })
  }
  return out
}

/** the case name of a row (the group header it lives under) */
export function caseNameOf(groups: CaseRunGroup[], rid: string): string {
  for (const g of groups) if (g.runs.some((r) => r.rid === rid)) return g.caseName
  return ''
}

/** the walk's visible order (CaseRunGroups' tree walk, minus the base
 * row — the pager never steps onto a no-op compare) */
export function defectWalkRows(flatRows: CaseRunRow[], baseRid: string): CaseRunRow[] {
  return flatRows.filter((r) => r.rid !== baseRid)
}
