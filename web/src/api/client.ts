/**
 * Typed fetch wrapper for the Testorama API.
 *
 * - Key auth: Authorization: Bearer <key> when a key is stored (spec 08;
 *   demo/auth=none mode works keyless).
 * - Errors normalized to ApiError (status, code, message, guidance) so
 *   views can render "what happened + what to do next" without try/catch
 *   archaeology.
 * - 401 is surfaced as an `unauthorized` window event; App.vue reacts by
 *   routing to Settings for key entry (once, not per request).
 */
import type { ApiErrorBody } from './types'
import { apiBase } from '@/lib/runtimeEnv'

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly guidance?: string
  /** the refusal's correlation id, whole as the server sent it (the
   *  viewer mounts' 401s carry one; the 5xx writer's shape) — quoted
   *  on the refused-session state, never invented */
  readonly correlationId?: string

  constructor(status: number, code: string, message: string, guidance?: string, correlationId?: string) {
    super(message)
    this.status = status
    this.code = code
    this.guidance = guidance
    this.correlationId = correlationId
  }
}

// Bearer-slot storage decision (add-security-gates 8.12, cookie-session
// slice): MEMORY ONLY. The browser session credential is the httpOnly
// __Host-session cookie (sent via credentials: 'include') — no session
// token may live in localStorage, sessionStorage or any script-readable
// place, so the one Bearer slot (a PAT/admin key entered in Settings, or
// a bearer-mode session token) lives in a module variable for the page
// session. The cost — re-entering a key after reload — is the spec's
// accepted trade-off (bearer mode already re-logins on reload by
// design; cookie sessions survive reloads via the cookie). The legacy
// localStorage key is DELETED on first load (the announced one-time
// migration: upgrading logs keyed users out once).
const KEY_STORAGE = 'testorama.apiKey'

// The one in-memory Bearer slot. Module scope = page-session lifetime.
let memoryKey = ''

// One-time migration: remove the legacy localStorage key on load. Runs
// once at module evaluation; failures (private mode) are inert.
try {
  localStorage.removeItem(KEY_STORAGE)
} catch {
  /* storage unavailable — nothing to migrate */
}

export function storedKey(): string {
  return memoryKey
}

export function storeKey(key: string): void {
  memoryKey = key ?? ''
}

export interface ApiOptions {
  method?: string
  /** repeated query params (e.g. the results order chain `order=start:asc&
   *  order=seq:asc`) pass an ARRAY value — appended, not set */
  params?: Record<string, string | number | undefined | (string | number)[]>
  body?: unknown
  signal?: AbortSignal
  /** raw body (Blob/ArrayBuffer/string) with an explicit content type —
   *  the space-icon upload lane (fix-nav-selectors): bypasses the JSON
   *  encoding entirely; contentType is REQUIRED with it */
  rawBody?: BodyInit
  contentType?: string
  /** a read-only tap on the raw Response (fix-report-overview item 6):
   *  called as soon as fetch resolves, before the ok check — the
   *  report cache reads Cache-Control to detect finished-run data; it
   *  must never read the body or mutate the response */
  onResponse?: (resp: Response) => void
  /** the fetch cache mode (add-pin-to-cli-and-ui): 'no-store' bypasses
   *  the BROWSER's HTTP cache — a read-after-write whose write changed
   *  a server-stamped max-age answer (the finished-run detail under the
   *  retention pin) would otherwise serve the pre-write body for the
   *  stamp's whole window. Undefined = the browser's default. */
  cache?: RequestCache
}

/** the request URL builder (fix-report-overview item 6): path +
 *  params resolved against the runtime base — exported so the report
 *  cache can mint the EXACT cache key a request will use (array
 *  params append, scalars set, undefined/empty skip — one law). */
export function buildUrl(path: string, params?: ApiOptions['params']): URL {
  const url = new URL(apiBase() + path, window.location.origin)
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      if (Array.isArray(v)) {
        for (const item of v) {
          if (item !== undefined && item !== '') url.searchParams.append(k, String(item))
        }
      } else if (v !== undefined && v !== '') {
        url.searchParams.set(k, String(v))
      }
    }
  }
  return url
}

async function request(path: string, opts: ApiOptions = {}): Promise<Response> {
  // Base comes from runtime env (add-static-ui): '' = same-origin
  // (the embedded default); a rewritten /env.js points split
  // deployments at the API origin without a rebuild.
  const url = buildUrl(path, opts.params)
  const headers: Record<string, string> = {}
  const key = storedKey()
  if (key) headers['Authorization'] = `Bearer ${key}`
  if (opts.rawBody !== undefined) {
    headers['Content-Type'] = opts.contentType ?? 'application/octet-stream'
    return fetch(url, {
      method: opts.method ?? 'GET',
      headers,
      body: opts.rawBody,
      signal: opts.signal,
      cache: opts.cache,
      credentials: 'include',
    })
  }
  if (opts.body !== undefined) headers['Content-Type'] = 'application/json'
  return fetch(url, {
    method: opts.method ?? 'GET',
    headers,
    body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
    signal: opts.signal,
    cache: opts.cache,
    // Cookie sessions (add-security-gates 8.12): the httpOnly
    // __Host-session cookie rides every request — same-origin by
    // default, cross-origin only where the server's UI-origin allowlist
    // answers credentialed CORS.
    credentials: 'include',
  })
}

/** GET/POST/PUT/DELETE returning parsed JSON; throws ApiError on !ok. */
export async function api<T>(path: string, opts: ApiOptions = {}): Promise<T> {
  let resp: Response
  try {
    resp = await request(path, opts)
  } catch (err) {
    if ((err as Error).name === 'AbortError') throw err
    throw new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.')
  }
  opts.onResponse?.(resp)
  if (!resp.ok) {
    let body: ApiErrorBody | undefined
    try {
      body = (await resp.json()) as ApiErrorBody
    } catch {
      /* non-JSON error body */
    }
    if (resp.status === 401) {
      // The loop guard's seam (openspec fix-report-viewer-session-cookie):
      // the event carries the REFUSAL's own correlation id, whole as the
      // body sent it, so the refused-session state quotes the 401's id —
      // never one the SPA invents. detail stays optional: every other
      // 401 (no id in the body) dispatches the same event shape as
      // before.
      window.dispatchEvent(new CustomEvent('tor:unauthorized', {
        detail: body?.correlation_id !== undefined ? { correlationId: body.correlation_id } : undefined,
      }))
    }
    throw new ApiError(
      resp.status,
      body?.error ?? `http-${resp.status}`,
      body?.message ?? `Request failed with status ${resp.status}`,
      body?.guidance,
      body?.correlation_id,
    )
  }
  // 204 No Content (delete lanes, finish): an empty body is a SUCCESS —
  // resp.json() on it throws SyntaxError and callers reported "Not
  // deleted" while the server HAD deleted (the dashboard row that never
  // leaves the list; caught by the journey suite's fetch guard round).
  if (resp.status === 204) return undefined as T
  return (await resp.json()) as T
}

/** GET returning a Blob (CSV download with auth headers). */
export async function apiBlob(path: string, opts: ApiOptions = {}): Promise<Blob> {
  const resp = await request(path, opts)
  if (!resp.ok) {
    let body: ApiErrorBody | undefined
    try {
      body = (await resp.json()) as ApiErrorBody
    } catch {
      /* non-JSON error body */
    }
    if (resp.status === 401) {
      window.dispatchEvent(new CustomEvent('tor:unauthorized', {
        detail: body?.correlation_id !== undefined ? { correlationId: body.correlation_id } : undefined,
      }))
    }
    throw new ApiError(resp.status, body?.error ?? `http-${resp.status}`, body?.message ?? 'download failed', body?.guidance, body?.correlation_id)
  }
  return resp.blob()
}

/** Trigger a browser download of a URL with auth (fetch → object URL). */
export async function downloadUrl(path: string, filename: string): Promise<void> {
  const blob = await apiBlob(path)
  const objUrl = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = objUrl
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(objUrl)
}
