/**
 * Runtime environment reader (openspec: add-static-ui).
 *
 * ONE dist artifact, configured per deployment WITHOUT a rebuild:
 * index.html loads /env.js before this bundle, and that file sets
 * window.__TESTORAMA_RUNTIME_ENV__ (see web/public/env.js — the
 * @@PLACEHOLDER@@ pattern, rewritten by the UI container at startup).
 *
 * EMPTY means same-origin — the default for every deployment that does
 * not rewrite env.js, which keeps the UI embedded in the Go binary
 * byte-for-byte in behavior. The reader is deliberately defensive: a
 * value counts only when it is a string starting with http:// or
 * https:// (placeholder text that was never rewritten, hand-edited
 * garbage, non-strings all degrade to same-origin), and trailing
 * slashes are normalized away so `apiBase() + path` concatenation is
 * always well-formed for paths that start with '/'.
 */

/** the subset of window the template sets (all values sanitized below) */
interface RawRuntimeEnv {
  apiUrl?: unknown
  reportUrl?: unknown
}

declare global {
  interface Window {
    __TESTORAMA_RUNTIME_ENV__?: RawRuntimeEnv
  }
}

/** absolute-base sanitizer: http(s) strings only, trailing '/' stripped */
function normalizeBase(value: unknown): string {
  if (typeof value !== 'string') return ''
  const v = value.trim()
  if (!/^https?:\/\//i.test(v)) return ''
  return v.replace(/\/+$/, '')
}

/** raw runtime env (missing file / missing keys → all-empty) */
export function readRuntimeEnv(): { apiUrl: string; reportUrl: string } {
  const raw = typeof window !== 'undefined' ? window.__TESTORAMA_RUNTIME_ENV__ : undefined
  return {
    apiUrl: normalizeBase(raw?.apiUrl),
    reportUrl: normalizeBase(raw?.reportUrl),
  }
}

/** Base for JSON API calls ('' = same-origin — the embedded default). */
export function apiBase(): string {
  return readRuntimeEnv().apiUrl
}

/**
 * Base for report + viewer mount URLs (/testruns/…). Falls back to
 * apiBase(): the mounts are served by the same Testorama server as the
 * API, so a split deployment usually needs only TESTORAMA_API_URL.
 */
export function reportBase(): string {
  const env = readRuntimeEnv()
  return env.reportUrl || env.apiUrl
}
