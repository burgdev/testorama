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

// --- the copy by failure KIND (fix-alpha3-key-and-error-contract) ---------------
//
// The two projects-list states wore ONE literal hint whatever the failure
// ("Check the server is reachable and your API key is valid (Settings)."),
// so a 500 told the reader to fix their key. The copy is by kind now —
// the journey guard's law (`isDesignedAbort`: by failure KIND, never by
// prose) is the precedent — and this helper owns the composition:
//
//   network (status 0), auth (401/403)  → today's hint, verbatim
//   server (5xx)                        → "server error (<status>)" in the
//                                         title, the correlation id the
//                                         server sent shown whole, never
//                                         the key hint
//   client (other 4xx)                  → the server's own message and guidance
//   unknown (no status)                 → the message; a guidance the thrown
//                                         value carries, verbatim; never an
//                                         invented hint
//
// THE CORRELATION ID IS PROSE TODAY: the wire carries it only inside the
// opaque 500's sentence (`internal error; quote correlation id <id> when
// reporting this` — three writers, one sentence, pinned at both ends:
// this grammar and the Go pins). It is read there, by that phrase, and
// shown AS SENT: the server's log key, never re-cut or re-cased (a wire
// field is the queued contract; read first when it lands).

/** today's reachability hint — the literal the two projects-list states
 *  wore; kept verbatim for the network and auth kinds */
export const REACHABILITY_HINT = 'Check the server is reachable and your API key is valid (Settings).'

/** a 5xx that carried a correlation id: what to do next is to quote it */
export const QUOTE_ID_HINT = 'Quote the correlation id when reporting this.'

/** a 5xx that carried neither an id nor a guidance (a proxy's 502, a
 *  non-JSON error body): what to do next is never dropped */
export const RETRY_AND_REPORT_HINT =
  'Retry in a moment. If the error stays, report it to whoever runs this Testorama.'

export type FailureKind = 'network' | 'auth' | 'server' | 'client' | 'unknown'

/** The failure KIND of a thrown value, by the HTTP status it carries:
 *  `network` (0), `auth` (401, 403), `server` (500 and up), `client` (any
 *  other 4xx), `unknown` (no status: a string, a plain Error, null). */
export function failureKind(err: unknown): FailureKind {
  const status = errorStatus(err)
  if (status === null) return 'unknown'
  if (status === 0) return 'network'
  if (status === 401 || status === 403) return 'auth'
  if (status >= 500) return 'server'
  if (status >= 400) return 'client'
  return 'unknown'
}

/** the three writers' shared sentence, read by its phrase; the id is
 *  alphanumeric (today twelve lowercase hex of ids.New()[:12]) and is
 *  returned untouched */
const CORRELATION_ID = /correlation id ([0-9A-Za-z]{8,64})\b/

/** The correlation id a failed request's message carries, as the server
 *  sent it; undefined when the message names none. */
export function correlationIdOf(err: unknown): string | undefined {
  const m = CORRELATION_ID.exec(errorText(err).message)
  return m ? m[1] : undefined
}

export interface FailureCopy extends ErrorCopy {
  /** the correlation id to show whole, when the failure carried one */
  correlationId?: string
}

/** The copy of a failed LOAD, by failure kind — `TorErrorState`'s props.
 *  `what` names the operation ("Projects unavailable"); the message, the
 *  hint and the id line follow the kind table above. */
export function loadFailureCopy(err: unknown, what: string): FailureCopy {
  const c = errorText(err)
  switch (failureKind(err)) {
    case 'network':
    case 'auth':
      return { message: `${what}: ${c.message}`, guidance: REACHABILITY_HINT }
    case 'server': {
      const correlationId = correlationIdOf(err)
      const guidance = correlationId ? QUOTE_ID_HINT : c.guidance ?? RETRY_AND_REPORT_HINT
      return {
        message: `${what}: server error (${errorStatus(err)})`,
        guidance,
        ...(correlationId ? { correlationId } : {}),
      }
    }
    case 'client':
      return { message: `${what}: ${c.message}`, guidance: c.guidance }
    case 'unknown':
    default:
      // a thrown value that brings guidance is the code's own voice (a
      // feed's, a parser's): kept in its own words, as the client kind
      // keeps the server's; no status wears no INVENTED hint
      return c.guidance
        ? { message: `${what}: ${c.message}`, guidance: c.guidance }
        : { message: `${what}: ${c.message}` }
  }
}
