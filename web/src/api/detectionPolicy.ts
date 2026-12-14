/**
 * The detection policy reads (openspec add-policy-picker, Zone W task 7;
 * design.md §3): the two project-scoped GETs behind project-settings:read.
 *
 *   GET /api/v1/projects/{project}/detection-policy
 *       the effective policy with per-field provenance (the resolver's
 *       walk, the planes it applied, the corrupt ones it ignored, the
 *       registry's vocabulary, the bounds the form mirrors, and for a
 *       legacy layer the rewrite recipe)
 *   GET /api/v1/projects/{project}/detection-policy/candidates?plane=project
 *       every live detectors row the PLANE may name, regardless of the
 *       caller's authorship, plus the kill switch as the read saw it
 *
 * Both ride `api()`: a refusal throws the client's ApiError (status, code,
 * message, guidance), a network failure the client's `network` error. The
 * SAVE and the CLEAR are not here: they go through the project settings
 * endpoints the sibling forms already use (PUT /settings with
 * `{ values: { fingerprint_policy } }` and DELETE
 * /settings/fingerprint_policy), whose save-time hook stays the one
 * validator.
 */
import { api } from './client'
import type { DetectionCandidatesRead, DetectionPolicyRead } from './types'

const basePath = (project: string): string => `/api/v1/projects/${encodeURIComponent(project)}/detection-policy`

/** the effective policy with per-field provenance */
export async function getDetectionPolicy(project: string): Promise<DetectionPolicyRead> {
  const out = await api<{ data: DetectionPolicyRead }>(basePath(project))
  return out.data
}

/** the candidates a plane may name (this change serves the project
 *  plane only; the server answers 400 bad-plane for any other) */
export async function listPolicyCandidates(project: string, plane: 'project' = 'project'): Promise<DetectionCandidatesRead> {
  return api<DetectionCandidatesRead>(`${basePath(project)}/candidates`, { params: { plane } })
}
