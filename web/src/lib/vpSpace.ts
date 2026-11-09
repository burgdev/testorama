/**
 * vpSpace (openspec add-space-scope, the owner ruling 2026-11-09:
 * "virtual projects are space bound"): derive one virtual project's
 * space from its member projects, honestly.
 *
 * The wire carries NO space field on a virtual project yet (the
 * projects listing merges virtual rows with kind + the effective
 * member COUNT only; the binding column and the write-path validation
 * are the server lane's). Until the server field lands, the space is
 * DERIVED from the members:
 *
 *   every known member in ONE space -> that space
 *   members across several spaces   -> mixed (a grandfathered
 *                                      cross-space virtual project;
 *                                      not writable through this UI)
 *   no member in any space          -> none (all ungrouped, or no
 *                                      member id the index knows)
 *
 * Honesty laws: a member id the index does not carry (a project since
 * deleted, or invisible to this viewer) contributes NOTHING (absence is
 * not evidence of ungrouped); a KNOWN member without a space breaks
 * the one-space binding exactly like a second space does.
 */

/** the derivation result for one virtual project's member set */
export type VpSpace =
  | { kind: 'space'; spaceId: string; spaceName: string }
  | { kind: 'mixed' }
  | { kind: 'none' }

/**
 * deriveVpSpace: the pure rule above over a member id list and a
 * project index (id -> { spaceId, spaceName }; spaceId '' = ungrouped).
 */
export function deriveVpSpace(
  memberIds: readonly string[],
  projectIndex: ReadonlyMap<string, { spaceId?: string; spaceName?: string }>,
): VpSpace {
  const spaces = new Map<string, string>() // spaceId -> spaceName
  for (const id of memberIds) {
    const p = projectIndex.get(id)
    if (!p) continue // unknown member: no evidence either way
    const sid = p.spaceId ?? ''
    if (sid !== '' && !spaces.has(sid)) spaces.set(sid, p.spaceName || sid)
    if (sid === '') spaces.set('', '') // ungrouped breaks the binding
  }
  if (spaces.size === 0) return { kind: 'none' }
  if (spaces.size > 1) return { kind: 'mixed' } // 2+ spaces, or space(s) + ungrouped
  const [[spaceId, spaceName]] = [...spaces]
  if (spaceId === '') return { kind: 'none' } // every known member is ungrouped
  return { kind: 'space', spaceId, spaceName }
}

/** the one-line label for chips, card meta and list rows:
 *  the space's name, 'Mixed', or 'No space' */
export function vpSpaceLabel(v: VpSpace): string {
  if (v.kind === 'space') return v.spaceName
  if (v.kind === 'mixed') return 'Mixed'
  return 'No space'
}
