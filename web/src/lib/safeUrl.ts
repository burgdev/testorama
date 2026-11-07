/**
 * Safe-URL helper for href/src sinks (openspec add-security-gates
 * §web-hardening "Safe URLs in links", task 8.1 — shipped by the SG-2
 * lane).
 *
 * Every URL Testorama renders is INGESTED test data (link templates,
 * tracker links, executor-published report URLs, result links) and
 * therefore attacker-controllable: `javascript:`/`data:` payloads must
 * render as text, never bind to an href. The eslint rule
 * `tor/safe-url-binding` (web/eslint.config.js) flags raw `:href`/
 * `:src` bindings that skip this helper; call sites render the inert
 * span/text when it returns `undefined` ("rendering text when it
 * returns null" — task 8.2; see the signature note below for why the
 * negative return is undefined).
 *
 * Allowlist (spec: http:, https:, mailto:, the SPA's own relative
 * paths, blob: URLs the SPA created itself):
 *   - `http(s)://…`   absolute external links (reports, trackers)
 *   - `mailto:…`      composes a mail — no navigation, cannot execute
 *   - `blob:…`        blob URLs are origin-scoped by the browser: any
 *                     blob: URL usable in this page was minted by this
 *                     origin (they cannot cross origins)
 *   - `/…`            same-origin root-relative path (the attachment
 *                     viewer URLs the SERVER fabricates, e.g.
 *                     `/testruns/{run}/report/awesome/data/…`) — a
 *                     single `/` only: `//host` is scheme-relative to a
 *                     foreign host, and browsers fold `\` into `/`, so
 *                     `/\host` IS `//host`; any backslash is rejected
 *
 * Everything else — `javascript:`, `data:`, `vbscript:`, `//`, `/\`,
 * percent/entity-encoded variants (`java%73cript:`), opaque strings —
 * returns undefined and renders as plain text.
 */

/**
 * Returns the URL safe to bind to an href/src sink, or undefined when
 * it must render as text. Non-strings (undefined/null/numbers) return
 * undefined so `:href="safeHref(maybe?.url)"` needs no extra guard.
 *
 * The negative return is `undefined`, not `null`: Vue's attr prop types
 * accept `string | undefined` (undefined = the attribute is simply not
 * rendered), so `:href="safeHref(x)"` typechecks without a `??
 * undefined` shim at every call site; `v-if="safeHref(x)"` truthiness is
 * identical.
 */
export function safeHref(u: unknown): string | undefined {
  if (typeof u !== 'string') return undefined
  // URL parsing (WHATWG) strips tab/CR/LF ANYWHERE in the input and
  // leading/trailing whitespace — normalize the same way BEFORE
  // judging, so `jav\tascript:` cannot hide its scheme from the
  // allowlist below (and `ht\ttps://…` passes like the browser reads
  // it). Encoded forms (`java%73cript:`, `%09https:`) never match an
  // allowlist branch: the raw string does not start with an allowed
  // scheme, and we do not decode.
  const norm = u.replace(/[\t\n\r]+/g, '').trim()
  if (!norm) return undefined
  // absolute http(s): the external-report / tracker / result-link class
  if (/^https?:\/\//i.test(norm)) return norm
  // mailto: composes a mail; blob: is same-origin by construction
  if (/^(?:mailto|blob):/i.test(norm)) return norm
  // same-origin root-relative path: single `/`, never `//` (foreign
  // host via scheme-relative) and never `\` anywhere (folded to `/`)
  if (norm.startsWith('/') && !norm.startsWith('//') && !norm.includes('\\')) {
    return norm
  }
  return undefined
}
