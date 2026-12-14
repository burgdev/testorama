/**
 * The ONE error-copy helper (ux-overhaul lane F, major #6): every
 * fetch-failure surface renders through `errorText` so a server error
 * never loses its `guidance` (the "what to do next" sentence the API
 * contract attaches to refusals — spec 08's ApiError carries it; the
 * audit found it dropped in ~100 toasts and every error state).
 *
 * Three shapes, one source:
 *
 *   errorText(err)             → { message, guidance }  (ErrorState props,
 *                               inline error refs, view load errors)
 *   errorLine(err, 'Did not X') → "<message>. <Guidance>." (inline
 *                               one-line error refs — the join lives
 *                               here, never a hand-rolled mash)
 *   failText('Not saved', err) → "Not saved: <message>. <guidance>"
 *                               (toast.error one-liners)
 *
 * Copy law (DESIGN.md): errors say WHAT HAPPENED + WHAT TO DO NEXT.
 * The `what` prefix stays with the caller (it names the operation);
 * this helper owns the message + guidance composition so the join is
 * consistent everywhere (never a mashed "cannot delete X milestones
 * are assigned" and never a doubled period).
 *
 * Outages (major #6's second half): a network-level failure arrives as
 * ApiError(0, 'network', 'Testorama is unreachable', 'Check the server
 * is running and reload.') — duck-typed here so lib/ never imports the
 * api layer (the api layer already depends on lib/).
 */

export interface ErrorCopy {
  /** what happened: the server's message, never empty */
  message: string
  /** what to do next: the server's guidance, when it sent one */
  guidance?: string
}

/** the duck-typed ApiError shape ({ status, code, message, guidance }) */
interface ErrorLike {
  message?: unknown
  guidance?: unknown
  status?: unknown
}

/** Extract message + guidance from any thrown value. Never throws. */
export function errorText(err: unknown): ErrorCopy {
  if (err == null) return { message: 'Something went wrong' }
  if (typeof err === 'string') {
    const message = err.trim()
    return message ? { message } : { message: 'Something went wrong' }
  }
  const e = err as ErrorLike
  const raw = typeof e.message === 'string' ? e.message.trim() : ''
  const guidance = typeof e.guidance === 'string' ? e.guidance.trim() : ''
  return {
    message: raw || 'Something went wrong',
    guidance: guidance || undefined,
  }
}

/** one sentence, never a mashed join: "X. Do Y." — the guidance
 *  opens a new sentence, so its first letter capitalizes. TECHNICAL
 *  FIRST TOKENS (fix-round minor #5): a guidance that opens with
 *  "/api/…", "read:write", "snake_case", "v2" is an identifier, not
 *  prose — capitalizing mangles it, so the skip-set is / : _ digits */
function lineCopy({ message, guidance }: ErrorCopy): string {
  if (!guidance) return message
  const punctuated = /[.!?]$/.test(message) ? message : `${message}.`
  const firstToken = guidance.split(/\s/, 1)[0] ?? ''
  const technical = /[/:_\d]/.test(firstToken)
  const sentence = technical ? guidance : guidance.charAt(0).toUpperCase() + guidance.slice(1)
  const closed = /[.!?]$/.test(sentence) ? sentence : `${sentence}.`
  return `${punctuated} ${closed}`
}

/** the `what`-prefixed toast line: "<what>: <message>. <guidance>." */
function joinCopy(what: string, copy: ErrorCopy): string {
  return `${what}: ${lineCopy(copy)}`
}

/**
 * The toast one-liner: `toast.error(failText('Not saved', err))`.
 * `what` names the operation that failed ("Not saved", "Census did not
 * load"); the message and any guidance follow in one sentence.
 */
export function failText(what: string, err: unknown): string {
  return joinCopy(what, errorText(err))
}

/**
 * The HTTP status of a failed fetch, when it carried one (C2,
 * fix-one-shell): `errorStatus(err) === 404` is the missing-resource
 * signal — ResourceState derives its not-found branch from it (a 404
 * gets a back link, never a Retry button; retrying a missing resource
 * is pointless). Network-level failures carry status 0, strings and
 * plain Errors carry null.
 */
export function errorStatus(err: unknown): number | null {
  if (err == null || typeof err !== 'object') return null
  const s = (err as ErrorLike).status
  return typeof s === 'number' && Number.isFinite(s) ? s : null
}

/** The inline-error one-liner (fix-round MUST 1): `errRef.value =
 * errorLine(err, 'Did not load')` — the same never-mashed join as
 * failText without the operation prefix (the surrounding surface
 * already names it). `fallback` replaces the honest default only when
 * the error carried no message of its own.
 */
export function errorLine(err: unknown, fallback = 'Something went wrong'): string {
  const c = errorText(err)
  if (c.message === 'Something went wrong') c.message = fallback
  return lineCopy(c)
}
