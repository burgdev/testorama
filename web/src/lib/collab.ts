/**
 * collab.ts (add-case-collaboration slice 2.x): pure principal helpers
 * for the case-collaboration surfaces. The server decides everything
 * (scopes, author-only edits, exactly-one owner); these mirrors only
 * keep the UI from offering actions the server would refuse — the
 * server's word is final on every click.
 *
 * Actor strings mirror internal/auth Principal.Actor(): "user:<id>",
 * "key:<id>", "admin", "anonymous" — the SAME string the comment rows
 * carry in `author`, so "may I edit this" is an equality check.
 */
import type { MeProfile } from '@/api/types'

/** the caller's actor string ('' when unknown; comment rows compare by
 *  equality against this) */
export function myActor(profile: MeProfile | null): string {
  if (!profile) return ''
  if (profile.user) return `user:${profile.user.id}`
  if ((profile.kind === 'user' || profile.kind === 'key') && profile.id) {
    return `${profile.kind}:${profile.id}`
  }
  if (profile.kind) return profile.kind
  return ''
}

/** comments:write for this project (the editor bundle; admins and the
 *  auth=none anonymous-admin inherit) — gates the composer, member
 *  writes and assign-me */
export function canCollabWrite(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const inProject = profile.projects?.find((p) => p.project === project)
  const scopes = [...(inProject?.scopes ?? []), ...(profile.scopes ?? [])]
  return scopes.includes('comments:write') || scopes.includes('*') || scopes.includes('*:*')
}

/** the maintainer+ marker (comment moderation of other authors' rows):
 *  project-settings:write in this project, or the admin kinds */
export function canModerateCollab(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const inProject = profile.projects?.find((p) => p.project === project)
  const scopes = [...(inProject?.scopes ?? []), ...(profile.scopes ?? [])]
  return scopes.includes('project-settings:write') || scopes.includes('*') || scopes.includes('*:*')
}

/** the user id behind the principal ('' for actor kinds without one —
 *  assign-me needs a real user row to reference) */
export function myUserId(profile: MeProfile | null): string {
  return profile?.user?.id ?? ''
}
