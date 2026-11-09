/**
 * Safe-URL helper for href/src sinks (openspec add-security-gates
 * §web-hardening "Safe URLs in links", task 8.1 — shipped by the SG-2
 * lane) and redirect targets (§web-hardening "No open redirects", the
 * 8.1 second half + the 8.3 App.vue surface — landed in this lane's
 * follow-up sitting).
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

/** browser-parity normalization (WHATWG URL parsing): tab/CR/LF are
 *  stripped ANYWHERE and the ends are trimmed. Judge only AFTER this,
 *  so `jav\tascript:` cannot hide its scheme from safeHref's allowlist
 *  and `/\t/evil` cannot hide its `//` from safeNext's path gate
 *  (encoded forms like `java%73cript:` still never match an allowlist
 *  branch: we do not decode). */
function normalizeUrl(u: string): string {
  return u.replace(/[\t\n\r]+/g, '').trim()
}

/** the path class both helpers admit: root-relative with a SINGLE
 *  leading `/` — never `//` (scheme-relative to a foreign host) and
 *  never `\` anywhere (browsers fold backslashes into slashes, so
 *  `/\host` IS `//host`). */
function sameOriginPath(p: string): boolean {
  return p.startsWith('/') && !p.startsWith('//') && !p.includes('\\')
}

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
  // normalize the way the browser does BEFORE judging — see
  // normalizeUrl
  const norm = normalizeUrl(u)
  if (!norm) return undefined
  // absolute http(s): the external-report / tracker / result-link class
  if (/^https?:\/\//i.test(norm)) return norm
  // mailto: composes a mail; blob: is same-origin by construction
  if (/^(?:mailto|blob):/i.test(norm)) return norm
  // same-origin root-relative path
  if (sameOriginPath(norm)) return norm
  return undefined
}

/**
 * Returns the path safe to REDIRECT to (the post-login `next` and
 * every other redirect target), or undefined when the caller must
 * fall back to the landing page.
 *
 * Accepted: the SPA's own root-relative paths ONLY (single leading
 * `/`). Rejected: everything else — `//host` (scheme-relative = a
 * foreign origin), `/\host` (folded to `//host` by the browser),
 * absolute `http(s)://…` URLs (even same-origin-looking ones: a
 * redirect target is a path, never a full URL) and every scheme
 * (`javascript:`, `data:`, and `mailto:` too — allowed for hrefs,
 * never a redirect target). */
export function safeNext(u: unknown): string | undefined {
  if (typeof u !== 'string') return undefined
  const norm = normalizeUrl(u)
  if (!norm) return undefined
  return sameOriginPath(norm) ? norm : undefined
}
