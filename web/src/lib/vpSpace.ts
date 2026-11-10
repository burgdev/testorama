/**
 * vpSpace (openspec add-space-scope, the owner ruling 2026-11-09:
 * "virtual projects are space bound"): name one virtual project's
 * space honestly.
 *
 * The wire CARRIES the binding now (the space-bound server slice):
 * spaceId + spaceName ride the admin CRUD rows AND the public
 * projects listing, stamped on every write and re-stamped when a
 * member moves spaces. vpSpaceOf prefers that REAL field; the member
 * derivation below survives as the OLD-SERVER tolerance, taken only
 * when the field is absent (a server from before the slice, or a row
 * it does not stamp: ungrouped or grandfathered mixed, which the wire
 * deliberately does not distinguish):
 *
 *   every known member in ONE space -> that space
 *   members across several spaces   -> mixed (a grandfathered
 *                                      cross-space virtual project;
 *                                      not writable through this UI)
 *   no member in any space          -> none (all ungrouped, or no
 *                                      member id the index knows)
 *
 * When the wire field exists the mixed-guess NEVER applies: a stamped
 * binding is the truth (a stamped empty value means ungrouped), so
 * 'Mixed' can appear only on the no-field fallback path.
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

/** the space binding a virtual-project row carries on the wire
 *  (admin CRUD + the public listing; absent/empty = not stamped) */
export interface VpWireSpace {
  spaceId?: string | null
  spaceName?: string | null
}

/** vpSpaceOf: the wire field first. A stamped spaceId is the binding,
 *  full stop (never the member-derived mixed-guess). Only when the
 *  field is absent does the member derivation speak (old-server
 *  tolerance; the only path that can yield 'mixed'). */
export function vpSpaceOf(
  vp: VpWireSpace & { members?: readonly string[] | null },
  projectIndex: ReadonlyMap<string, { spaceId?: string; spaceName?: string }>,
): VpSpace {
  const sid = vp.spaceId ?? ''
  if (sid) return { kind: 'space', spaceId: sid, spaceName: vp.spaceName || sid }
  return deriveVpSpace(vp.members ?? [], projectIndex)
}

/**
 * deriveVpSpace: the pure member rule over a member id list and a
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
