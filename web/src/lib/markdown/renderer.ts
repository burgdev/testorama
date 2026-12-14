/**
 * The GFM-subset markdown renderer (openspec fix-case-view, the
 * markdown foundation): a dependency-free, safe-by-construction
 * renderer for every Testorama-authored markdown surface (comments
 * first, defect notes after). Report-surface result descriptions STAY
 * on the Allure MarkdownPreview island (rule 8 parity); this file is
 * the new foundation the house surfaces share.
 *
 * FLAVOR (the owner's ask, 2026-11-21: "gitlab or github flavored
 * markdown ... basic html (like gitlab)"): the GFM block set (ATX
 * headings, fenced code, lists incl. task lists, GFM pipe tables,
 * blockquotes, hr, paragraphs with hard breaks) plus the GFM inline
 * set (emphasis incl. strikethrough, inline code, links, images,
 * autolinked bare URLs) and BASIC INLINE HTML the GitLab way — a tag
 * scanner with a strict allowlist of safe tags/attributes; everything
 * outside the allowlist renders as escaped literal text, never raw.
 *
 * SAFETY MODEL: the output is safe by construction, not by
 * post-sanitizing. Every literal text run and attribute value passes
 * through esc(); every href passes the same scheme allowlist as
 * lib/safeUrl (http/https/mailto, same-origin paths); inline HTML
 * only ever becomes an element when its tag AND every attribute are
 * allowlisted. No user byte is ever copied into the output unescaped.
 * The adversarial suite (web/tests/markdownXss.spec.ts) pins this.
 *
 * CUSTOM RULES: the registry is the RULES array below (inline text
 * rules) plus the URL classifier — new rules (mentions, more entity
 * refs) slot in without touching callers. Today's set: the ULID
 * AUTOLINK (RUN|DFC|SUG|CASE tokens link through the batch resolver)
 * and the URL SHORTENER (a full URL on one of our entity route shapes
 * renders as the short badge; the path is the entity, the origin is
 * dropped for routing).
 */

/** the entity kinds the autolink set knows (LNK waits for a route). */
export type RefKind = 'run' | 'defect' | 'suggestion' | 'case'

/** one custom-rule match inside a literal run. */
interface RuleMatch {
  /** absolute [at, end) span in the run's text */
  at: number
  end: number
  /** the emitted HTML (the rule owns its own escaping) */
  html: string
  /** a ULID-autolink token the component should batch-resolve */
  ref?: string
}

/** a custom inline rule: raw text in, matches out. Code spans, link
 *  labels/targets and raw-HTML tags are never passed through rules. */
interface TextRule {
  name: string
  match(text: string): RuleMatch[]
}

/** what renderMarkdown hands the component beside the HTML. */
export interface MarkdownRender {
  html: string
  /** ULID-autolink tokens found (deduped, unresolved) */
  refs: string[]
  /** attachment: names referenced by images (deduped) */
  attachments: string[]
}

// ── escaping ──────────────────────────────────────────────────────────────

const ESC: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
}

/** the one escape every literal byte passes through. */
function esc(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ESC[c])
}

// ── URL safety (the safeUrl allowlist, restated for the renderer's
//    href sinks — http/https/mailto and same-origin paths; everything
//    else renders as text) ────────────────────────────────────────────────

export function safeSchemeHref(raw: string): string | null {
  const u = raw.replace(/[\t\n\r]+/g, '').trim()
  if (/^https?:\/\//i.test(u)) return u
  if (/^mailto:/i.test(u)) return u
  if (u.startsWith('/') && !u.startsWith('//') && !u.includes('\\')) return u
  return null
}

// ── the identity laws (short badges are the LAST 7, never a front cut) ──

const SHORT_TAIL = 7

/** the badge for a bare entity token: prefix + last 7, uppercased. */
export function refToken(kind: RefKind, tail: string): string {
  return `${kindPrefix(kind)}-${tail.toUpperCase()}`
}

function kindPrefix(kind: RefKind): string {
  switch (kind) {
    case 'run':
      return 'RUN'
    case 'defect':
      return 'DFC'
    case 'suggestion':
      return 'SUG'
    case 'case':
      return 'CASE'
  }
}

/** the router-link anchor a resolved ref renders with; the component
 *  rewrites href/title after the batch resolver answers (unresolved
 *  tokens stay plain chips — no fabricated links). */
function refAnchor(token: string, kind: RefKind): string {
  return `<a class="tor-md-ref" data-ref="${esc(token)}" data-kind="${kind}">${esc(token)}</a>`
}

// ── RULE 1: the ULID autolink ────────────────────────────────────────────
// (RUN|DFC|SUG|CASE)-XXXXXXX — 7 tail chars, [0-9A-Za-z] case-insensitive,
// on word boundaries so an 8-char tail or a longer id renders as plain
// text (never a half-link); the badge uppercases per the display law.

const REF_RE = /(?:^|[^0-9A-Za-z-])((?:run|dfc|sug|case)-([0-9A-Za-z]{7}))(?![0-9A-Za-z-])/gi

const TOKEN_KIND: Record<string, RefKind> = {
  RUN: 'run',
  DFC: 'defect',
  SUG: 'suggestion',
  CASE: 'case',
}

const ulidAutolink: TextRule = {
  name: 'ulid-autolink',
  match(text) {
    const out: RuleMatch[] = []
    for (const m of text.matchAll(REF_RE)) {
      const token = m[1]
      const tail = m[2]
      const kind = TOKEN_KIND[token.slice(0, token.indexOf('-')).toUpperCase()]
      if (!kind) continue
      const at = m.index! + m[0].indexOf(token)
      const display = refToken(kind, tail)
      out.push({ at, end: at + token.length, html: refAnchor(display, kind), ref: display })
    }
    return out
  },
}

// ── RULE 2: the URL shortener ────────────────────────────────────────────
// A full URL whose PATH matches one of our entity route shapes renders as
// the SHORT badge (RUN-XXXXXXX, deep-link hashes preserved) with the full
// URL in the tooltip; the origin is dropped for routing (the path is the
// entity). Foreign origins included; non-entity URLs pass through to the
// ordinary bare-URL autolink below.

/** the entity route shapes the shortener knows (space-scoped and the
 *  legacy flat form). The space+project segments are captured — the
 *  badge routes into the link's OWN project, never the viewer's
 *  current one (the review's cross-project fix). */
const ENTITY_PATH_RE =
  /^\/(?:spaces\/([^/]+)\/projects\/([^/]+)|projects\/([^/]+))\/(testruns|testcases|defects)\/([A-Za-z0-9_-]+)(\/report)?$/

export interface ShortenedUrl {
  kind: RefKind
  id: string
  badge: string
  href: string
  hash: string
  /** the link's OWN scope (fix #4): '' space = the legacy flat path (the
   *  component falls back to the viewer's current space) */
  space: string
  project: string
}

/** classify a URL for the shortener; null when it is not an entity route. */
export function classifyEntityUrl(raw: string): ShortenedUrl | null {
  let url: URL
  try {
    url = new URL(raw)
  } catch {
    return null
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') return null
  const m = ENTITY_PATH_RE.exec(url.pathname)
  if (!m) return null
  const [, space, proj, flatProj, seg, id, rest] = m
  // the bare run path and /report both route to the report; any deeper
  // segment (compare, external/…) is not a shortener shape
  if (rest !== undefined && rest !== '/report') return null
  const kind: RefKind | null =
    seg === 'testruns' ? 'run' : seg === 'defects' ? 'defect' : seg === 'testcases' ? 'case' : null
  if (!kind) return null
  if (id.length < SHORT_TAIL) return null
  const badge = refToken(kind, id.slice(-SHORT_TAIL))
  const hash = url.hash || ''
  return { kind, id, badge, href: raw, hash, space: space ?? '', project: proj ?? flatProj ?? '' }
}

const BARE_URL_RE = /(?:^|[^0-9A-Za-z"'(])(https?:\/\/[^\s<>"')\]]+)/g

const urlShortener: TextRule = {
  name: 'url-shortener',
  match(text) {
    const out: RuleMatch[] = []
    for (const m of text.matchAll(BARE_URL_RE)) {
      const url = m[1]
      const at = m.index! + m[0].indexOf(url)
      const short = classifyEntityUrl(url)
      if (!short) continue
      // NO raw href here (the review's fix): a foreign-origin badge must
      // never open the foreign origin from an internal-looking chip —
      // TorMarkdown binds the router-resolved internal path; the full
      // URL rides the title
      out.push({
        at,
        end: at + url.length,
        html:
          `<a class="tor-md-ref tor-md-ref-url" data-kind="${short.kind}" ` +
          `data-params-id="${esc(short.id)}" data-space="${esc(short.space)}" ` +
          `data-entity-project="${esc(short.project)}" title="${esc(url)}" ` +
          `data-hash="${esc(short.hash)}" data-tor-link="internal">${esc(short.badge)}${esc(short.hash)}</a>`,
      })
    }
    return out
  },
}

/** the rule registry: every Testorama-authored surface renders through
 *  this list; a new rule is an entry here, never a caller change. */
const RULES: TextRule[] = [ulidAutolink, urlShortener]

// ── the bare-URL autolink (GFM): runs AFTER the custom rules; whatever
//    they did not claim becomes an ordinary external link ────────────────

const autolink: TextRule = {
  name: 'autolink',
  match(text) {
    const out: RuleMatch[] = []
    for (const m of text.matchAll(BARE_URL_RE)) {
      const url = m[1]
      const at = m.index! + m[0].indexOf(url)
      const href = safeSchemeHref(url)
      if (!href) continue
      out.push({
        at,
        end: at + url.length,
        html: `<a href="${esc(href)}" data-tor-link="external">${esc(url)}</a>`,
      })
    }
    return out
  },
}

// ── inline HTML: the allowlist scanner (basic html, the GitLab way) ─────

/** tags the scanner may emit; every other tag renders as escaped text. */
const HTML_TAGS = new Set([
  'a', 'abbr', 'b', 'br', 'code', 'del', 'em', 'i', 'ins', 'kbd', 'mark',
  's', 'samp', 'small', 'span', 'strong', 'sub', 'sup', 'u', 'var',
])
/** attributes per allowed tag; values are escaped, hrefs scheme-checked. */
const HTML_ATTRS: Record<string, Set<string>> = {
  a: new Set(['href', 'title']),
  abbr: new Set(['title']),
}
const VOID_TAGS = new Set(['br'])

interface HtmlTag {
  at: number
  end: number
  html: string
}

/** try to read one allowlisted tag at text[at] ('<'); null when the
 *  text there is not an allowed tag (the caller escapes it instead —
 *  disallowed markup stays VISIBLE as literal text, GitLab-style). */
function scanHtmlTag(text: string, at: number): HtmlTag | null {
  if (text[at] !== '<') return null
  const rest = text.slice(at)
  const close = /^<\/\s*([a-zA-Z][a-zA-Z0-9]*)\s*>/.exec(rest)
  if (close) {
    const tag = close[1].toLowerCase()
    if (!HTML_TAGS.has(tag)) return null
    return { at, end: at + close[0].length, html: `</${tag}>` }
  }
  const open = /^<([a-zA-Z][a-zA-Z0-9]*)\b/.exec(rest)
  if (!open) return null
  const tag = open[1].toLowerCase()
  if (!HTML_TAGS.has(tag)) return null
  // scan attributes up to '>' or '/>'
  let i = at + open[0].length
  let attrs = ''
  for (;;) {
    const ws = /^[ \t\n]*/.exec(text.slice(i))
    i += ws![0].length
    if (text[i] === '>') return { at, end: i + 1, html: `<${tag}${attrs}>` }
    if (text[i] === '/' && text[i + 1] === '>') {
      if (!VOID_TAGS.has(tag)) return null // only void tags may self-close
      return { at, end: i + 2, html: `<${tag}${attrs}>` }
    }
    const attr = /^([a-zA-Z-]+)\s*=\s*("([^"]*)"|'([^']*)'|[^\s>]+)/.exec(text.slice(i))
    if (!attr) return null // malformed: escape the whole thing
    const name = attr[1].toLowerCase()
    const value = attr[3] ?? attr[4] ?? attr[2] ?? ''
    i += attr[0].length
    if ((HTML_ATTRS[tag] ?? new Set<string>()).has(name)) {
      if (name === 'href') {
        const href = safeSchemeHref(value)
        if (href !== null) attrs += ` href="${esc(href)}" data-tor-link="external"`
      } else {
        attrs += ` ${name}="${esc(value)}"`
      }
    }
  }
}

// ── the inline parser ────────────────────────────────────────────────────

interface Ctx {
  refs: Set<string>
  attachments: Set<string>
}

/** parse one inline text into HTML. order: code spans, raw-HTML tags,
 *  images, links, then the literal walk (custom rules + autolinks +
 *  emphasis); literal runs are escaped at emit, rule output trusted. */
function inline(src: string, ctx: Ctx): string {
  let out = ''
  let i = 0
  while (i < src.length) {
    const ch = src[i]

    // code spans: `…` (a multi-backtick fence supports embedded singles)
    if (ch === '`') {
      const fence = /^(`+)/.exec(src.slice(i))![1]
      const closeAt = src.indexOf(fence, i + fence.length)
      if (closeAt !== -1) {
        const code = src.slice(i + fence.length, closeAt).replace(/^ | $/g, '')
        out += `<code>${esc(code)}</code>`
        i = closeAt + fence.length
        continue
      }
    }

    // raw inline HTML (allowlisted only; anything else falls to the
    // literal escape — the '<' is never dropped, GitLab-style)
    if (ch === '<') {
      const tag = scanHtmlTag(src, i)
      if (tag) {
        out += tag.html
        i = tag.end
        continue
      }
    }

    // images: ![alt](url "title")
    if (ch === '!' && src[i + 1] === '[') {
      const img = readLink(src, i + 1)
      if (img) {
        out += renderImage(img.label, img.url, img.title, ctx)
        i = img.end
        continue
      }
    }

    // links: [label](url "title") — the label parses recursively
    if (ch === '[') {
      const link = readLink(src, i)
      if (link) {
        const inner = inline(link.label, ctx)
        out += renderLink(inner, link.url, link.title)
        i = link.end
        continue
      }
    }

    // a literal run until the next special char, with emphasis pairing
    const next = findSpecial(src, i + 1)
    out += withEmphasis(src.slice(i, next), ctx)
    i = next
  }
  return out
}

const SPECIAL = new Set(['`', '<', '!', '['])

function findSpecial(text: string, from: number): number {
  for (let j = from; j < text.length; j++) {
    if (SPECIAL.has(text[j])) return j
  }
  return text.length
}

interface LinkParts {
  label: string
  url: string
  title: string
  end: number
}

/** read [label](url "title") at at (at === '['); null when malformed. */
function readLink(text: string, at: number): LinkParts | null {
  if (text[at] !== '[') return null
  let depth = 1
  let j = at + 1
  while (j < text.length && depth > 0) {
    if (text[j] === '\\') j++
    else if (text[j] === '[') depth++
    else if (text[j] === ']') depth--
    j++
  }
  if (depth !== 0 || text[j] !== '(') return null
  const label = text.slice(at + 1, j - 1)
  // the URL balances one level of parens (CommonMark): a scripted
  // alert call stays whole — the base class EXCLUDES parens so they
  // only pair up balanced
  const m = /^\(([^)\s(]*(?:\([^)\s]*\)[^)\s(]*)*)(?:\s+"([^"]*)")?\)/.exec(text.slice(j))
  if (!m) return null
  return { label, url: m[1], title: m[2] ?? '', end: j + m[0].length }
}

/** the image rules (spec 3c): attachment: refs render through the blob
 *  plane (the component resolves data-att); EXTERNAL images render as
 *  links (the CSP img-src 'self' data: blob: forbids them); unsafe
 *  schemes render as the alt text only. */
function renderImage(alt: string, url: string, title: string, ctx: Ctx): string {
  if (url.startsWith('attachment:')) {
    const name = url.slice('attachment:'.length)
    // the name only ever matches against the comment's attachment list;
    // control chars and quotes are stripped so it cannot smuggle markup
    const safeName = name.replace(/[\t\n\r"']/g, '').slice(0, 256)
    ctx.attachments.add(safeName)
    const t = title ? ` title="${esc(title)}"` : ''
    return `<img class="tor-md-image" data-att="${esc(safeName)}" alt="${esc(alt)}"${t} loading="lazy">`
  }
  const href = safeSchemeHref(url)
  if (href === null) return esc(alt)
  // external image: a link, never an <img src> (the CSP forbids it)
  return (
    `<a class="tor-md-imagelink" href="${esc(href)}" data-tor-link="external" ` +
    `title="${esc(title || alt || url)}">${esc(alt || 'image')} ` +
    `<span class="tor-md-imagelink-url tor-mono">${esc(shortUrlText(href))}</span></a>`
  )
}

function renderLink(inner: string, url: string, title: string): string {
  if (url.startsWith('attachment:')) {
    // a plain link to an attachment has no byte URL at render time;
    // render the label with the attachment name as quiet meta
    const name = url.slice('attachment:'.length).replace(/[\t\n\r"']/g, '').slice(0, 256)
    return `${inner} <span class="tor-md-attref tor-mono">${esc(name)}</span>`
  }
  const href = safeSchemeHref(url)
  if (href === null) return inner // unsafe scheme: the label text only
  const t = title ? ` title="${esc(title)}"` : ''
  const short = classifyEntityUrl(href)
  if (short) {
    return (
      `<a class="tor-md-ref tor-md-ref-url" data-kind="${short.kind}" ` +
      `data-params-id="${esc(short.id)}" data-space="${esc(short.space)}" ` +
      `data-entity-project="${esc(short.project)}" data-tor-link="internal"` +
      `${t}>${inner}</a>`
    )
  }
  return `<a href="${esc(href)}"${t} data-tor-link="external">${inner}</a>`
}

/** the visible text for an external-image link: a compact URL. */
function shortUrlText(url: string): string {
  try {
    const u = new URL(url)
    return `${u.host}${u.pathname.length > 28 ? u.pathname.slice(0, 25) + '…' : u.pathname}`
  } catch {
    return url
  }
}

// ── emphasis: paired markers over a literal run ─────────────────────────
// The pair search runs on RAW text (before escaping); inner content
// recurses through the same literal pipeline (rules + escape), so
// `**see RUN-ABC123**` renders strong + the autolink.

const EMPH_PAIR_RE = /(\*\*\*|___|\*\*|__|~~|\*)(?=\S)([\s\S]*?\S)\1/

/** the escape placeholder: backslash-escaped punctuation is masked to
 *  this single char before emphasis pairing (so `\\*not em\\*` never
 *  pairs); rawIndex maps positions back to the raw run. */
const ESCAPE_SENTINEL = '\u0001'

function maskEscapes(run: string): string {
  let out = ''
  for (let j = 0; j < run.length; j++) {
    if (run[j] === '\\' && j + 1 < run.length && /[\\`*_{}[\]()#+\-.!>~|]/.test(run[j + 1])) {
      out += ESCAPE_SENTINEL
      j++
    } else out += run[j]
  }
  return out
}

function withEmphasis(run: string, ctx: Ctx): string {
  const masked = maskEscapes(run)
  const m = EMPH_PAIR_RE.exec(masked)
  if (!m) return literal(run, ctx)
  const mk = m[1]
  const innerMasked = m[2]
  // '_ ' never pairs intra-word (snake_case stays literal)
  if ((mk === '_' || mk === '___' || mk === '__') && m.index > 0 && /[0-9A-Za-z]/.test(masked[m.index - 1])) {
    // skip this false pair: emit up to and including the marker, recurse
    const cut = rawIndex(run, masked, m.index + mk.length)
    return (
      literal(run.slice(0, cut), ctx) +
      withEmphasis(run.slice(cut), ctx)
    )
  }
  const tag =
    mk === '~~' ? ['<del>', '</del>'] :
    mk === '***' || mk === '___' ? ['<strong><em>', '</em></strong>'] :
    mk === '**' || mk === '__' ? ['<strong>', '</strong>'] :
    ['<em>', '</em>']
  // map the masked match positions back onto the RAW run: everything
  // before the marker, the inner span (re-masked for recursion), and the
  // tail — offsets shift by one per escaped char inside each span
  const rawMkAt = rawIndex(run, masked, m.index)
  const rawInnerEnd = rawIndex(run, masked, m.index + mk.length + innerMasked.length)
  return (
    literal(run.slice(0, rawMkAt), ctx) +
    tag[0] +
    withEmphasis(run.slice(rawMkAt + mk.length, rawInnerEnd), ctx) +
    tag[1] +
    withEmphasis(run.slice(rawInnerEnd + mk.length), ctx)
  )
}

/** map a masked-text index back to the raw run's index (each sentinel
 *  consumed 2 raw chars). */
function rawIndex(run: string, masked: string, at: number): number {
  let raw = 0
  for (let j = 0; j < at && j < masked.length; j++) {
    if (masked[j] === ESCAPE_SENTINEL) raw += 2
    else raw += 1
    if (raw > run.length) break
  }
  // skip any raw chars the sentinel consumed beyond the walk (the
  // sentinel stands for exactly 2 chars; the walk above is exact)
  return Math.min(raw, run.length)
}

/** run the rule set over one literal segment, escaping everything
 *  between the matches (earliest match wins; ties break longest). */
/** decode one numeric entity SAFELY: out-of-range (above U+10FFFF),
 *  and NUL code points have no character — they clamp to U+FFFD
 *  (String.fromCodePoint would THROW on the raw value and blank the
 *  whole comment — the review's entity-RangeError fix). */
function safeCodePoint(cp: number): string {
  if (!Number.isFinite(cp) || cp < 1 || cp > 0x10ffff) return '\uFFFD'
  return String.fromCodePoint(cp)
}

function literal(seg: string, ctx: Ctx): string {
  // hard break: two+ spaces before a newline render as <br /> (the
  // rule patterns never span a newline, so splitting is safe)
  const parts = seg.split(/ {2,}\n/)
  if (parts.length > 1) return parts.map((p) => literal(p, ctx)).join('<br />')
  let out = ''
  let i = 0
  while (i < seg.length) {
    // HTML entities in the SOURCE are text characters, not markup:
    // decode the recognized set to its char (CommonMark), then escape —
    // `x &lt; y` renders as `x &lt; y`, never `&amp;lt;`
    if (seg[i] === '&') {
      const ent = /^&(amp|lt|gt|quot|apos|nbsp|#x[0-9a-f]{1,6}|#[0-9]{1,7});/i.exec(seg.slice(i))
      if (ent) {
        const name = ent[1].toLowerCase()
        const ch = name.startsWith('#')
          ? safeCodePoint(parseInt(name[1] === 'x' || name[1] === 'X' ? name.slice(2) : name.slice(1), name[1] === 'x' || name[1] === 'X' ? 16 : 10))
          : { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'", nbsp: '\u00a0' }[name as 'amp']
        if (ch !== undefined) {
          out += esc(ch)
          i += ent[0].length
          continue
        }
      }
    }
    // backslash escape: \X (punctuation) renders X
    if (seg[i] === '\\' && i + 1 < seg.length && /[\\`*_{}[\]()#+\-.!>~|]/.test(seg[i + 1])) {
      out += esc(seg[i + 1])
      i += 2
      continue
    }
    // the earliest match across the registry (+ the plain autolink)
    let best: RuleMatch | null = null
    for (const rule of [...RULES, autolink]) {
      for (const m of rule.match(seg)) {
        if (m.at < i || m.end <= m.at) continue
        if (!best || m.at < best.at || (m.at === best.at && m.end > best.end)) best = m
      }
    }
    if (best) {
      out += best.html
      if (best.ref) ctx.refs.add(best.ref)
      i = best.end
    } else {
      out += esc(seg[i])
      i++
    }
  }
  return out
}

// ── block parsing ────────────────────────────────────────────────────────

/** the block nesting cap (the review's stack-overflow fix): 16000
 *  blockquote markers overflow the parser's recursion long before the
 *  16 KiB body cap. Past MAX_NESTING the remaining lines render FLAT
 *  (paragraphs through the inline pass — no further structural
 *  recursion): the deep-nesting payload degrades visibly, the comment
 *  never disappears. 32 is far beyond anything real prose nests. */
const MAX_NESTING = 32

/** render markdown to safe HTML + the component's resolution sets. */
export function renderMarkdown(src: string): MarkdownRender {
  const ctx: Ctx = { refs: new Set(), attachments: new Set() }
  const lines = src.replace(/\r\n?/g, '\n').split('\n')
  const html = blocks(lines, ctx, 0)
  return { html, refs: [...ctx.refs], attachments: [...ctx.attachments] }
}

function blocks(lines: string[], ctx: Ctx, depth: number): string {
  if (depth >= MAX_NESTING) {
    // flat: every remaining line is a paragraph through the inline
    // pass (escaped, rules applied) — content stays, recursion stops
    return lines
      .filter((l) => l.trim())
      .map((l) => `<p>${inline(l, ctx)}</p>`)
      .join('')
  }
  const out: string[] = []
  let i = 0
  while (i < lines.length) {
    const line = lines[i]

    // blank
    if (!line.trim()) {
      i++
      continue
    }

    // fenced code
    const fence = /^ {0,3}(`{3,}|~{3,})\s*(\S*)\s*$/.exec(line)
    if (fence) {
      const marker = fence[1][0].repeat(3)
      const lang = fence[2].replace(/[^a-zA-Z0-9_+-]/g, '').slice(0, 32)
      const body: string[] = []
      i++
      while (i < lines.length && !lines[i].trimStart().startsWith(marker)) {
        body.push(lines[i])
        i++
      }
      i++ // the closing fence (or EOF — an unclosed fence still renders)
      const cls = lang
        ? ` class="tor-md-code tor-md-lang-${esc(lang)}"`
        : ' class="tor-md-code"'
      out.push(`<pre><code${cls}>${esc(body.join('\n'))}</code></pre>`)
      continue
    }

    // ATX heading
    const head = /^ {0,3}(#{1,6})\s+(.*?)\s*#*\s*$/.exec(line)
    if (head) {
      const level = head[1].length
      out.push(`<h${level}>${inline(head[2], ctx)}</h${level}>`)
      i++
      continue
    }

    // hr
    if (/^ {0,3}((?:\* *){3,}|(?:- *){3,}|(?:_ *){3,})$/.test(line)) {
      out.push('<hr>')
      i++
      continue
    }

    // blockquote
    if (/^ {0,3}>/.test(line)) {
      const quoted: string[] = []
      while (i < lines.length && /^ {0,3}>/.test(lines[i])) {
        quoted.push(lines[i].replace(/^ {0,3}> ?/, ''))
        i++
      }
      out.push(`<blockquote>${blocks(quoted, ctx, depth + 1)}</blockquote>`)
      continue
    }

    // list
    if (/^ {0,3}(?:[-*+]|\d{1,9}[.)])\s+/.test(line)) {
      const [listHtml, next] = parseList(lines, i, ctx, depth)
      out.push(listHtml)
      i = next
      continue
    }

    // GFM table: a header row + a delimiter row
    const table = parseTable(lines, i, ctx)
    if (table) {
      out.push(table.html)
      i = table.next
      continue
    }

    // paragraph: until a blank or another block starter
    const para: string[] = [line]
    i++
    while (
      i < lines.length &&
      lines[i].trim() &&
      !/^ {0,3}(?:#{1,6}\s|>|`{3,}|~{3,}|(?:[-*+]|\d{1,9}[.)])\s)/.test(lines[i]) &&
      !isTableStart(lines, i)
    ) {
      para.push(lines[i])
      i++
    }
    out.push(`<p>${inline(para.join('\n'), ctx)}</p>`)
  }
  return out.join('')
}

function isTableStart(lines: string[], i: number): boolean {
  return parseTable(lines, i, { refs: new Set(), attachments: new Set() }) !== null
}

function splitRow(row: string): string[] {
  let s = row.trim()
  if (s.startsWith('|')) s = s.slice(1)
  if (s.endsWith('|') && !s.endsWith('\\|')) s = s.slice(0, -1)
  const cells: string[] = []
  let cur = ''
  for (let j = 0; j < s.length; j++) {
    if (s[j] === '\\' && s[j + 1] === '|') {
      cur += '|'
      j++
    } else if (s[j] === '|') {
      cells.push(cur.trim())
      cur = ''
    } else cur += s[j]
  }
  cells.push(cur.trim())
  return cells
}

function parseTable(lines: string[], i: number, ctx: Ctx): { html: string; next: number } | null {
  const row = lines[i] ?? ''
  const delim = lines[i + 1] ?? ''
  if (!row.includes('|')) return null
  if (!/^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$/.test(delim)) return null
  const header = splitRow(row)
  const dcells = splitRow(delim)
  if (dcells.length !== header.length || header.length === 0) return null
  const aligns = dcells.map((d) => {
    const l = d.startsWith(':')
    const r = d.endsWith(':')
    return l && r ? 'center' : r ? 'right' : l ? 'left' : ''
  })
  let j = i + 2
  const rows: string[][] = []
  while (j < lines.length && lines[j].trim() && lines[j].includes('|')) {
    rows.push(splitRow(lines[j]))
    j++
  }
  let html = '<table><thead><tr>'
  header.forEach((h, c) => {
    const a = aligns[c] ? ` style="text-align:${aligns[c]}"` : ''
    html += `<th${a}>${inline(h, ctx)}</th>`
  })
  html += '</tr></thead>'
  if (rows.length) {
    html += '<tbody>'
    for (const r of rows) {
      html += '<tr>'
      for (let c = 0; c < header.length; c++) {
        const a = aligns[c] ? ` style="text-align:${aligns[c]}"` : ''
        html += `<td${a}>${inline(r[c] ?? '', ctx)}</td>`
      }
      html += '</tr>'
    }
    html += '</tbody>'
  }
  html += '</table>'
  return { html, next: j }
}

/** parse a (possibly nested) list starting at lines[i]; nesting folds
 *  two-plus-space indented markers into the parent item's lines. */
function parseList(lines: string[], i: number, ctx: Ctx, depth: number): [string, number] {
  const items: { lines: string[]; task: string }[] = []
  let ordered = false
  let start = 1
  let j = i
  let first = true
  for (;;) {
    const m = /^(\s*)([-*+]|\d{1,9}[.)])\s+(.*)$/.exec(lines[j] ?? '')
    if (!m) break
    const indent = m[1].length
    if (indent >= 2 && items.length > 0) {
      // nested marker: fold into the open item (the blocks pass recurses)
      items[items.length - 1].lines.push('  ' + m[2] + ' ' + m[3])
    } else {
      // a root marker (or an indented one with nothing open yet — the
      // blocks loop can land here directly): a top-level item; the loop
      // MUST always consume at least one line or blocks() never advances
      if (first) {
        ordered = /\d/.test(m[2])
        if (ordered) start = parseInt(m[2], 10)
        first = false
      }
      items.push({ lines: [m[3]], task: '' })
    }
    j++
  }
  const tag = ordered ? 'ol' : 'ul'
  const startAttr = ordered && start !== 1 ? ` start="${start}"` : ''
  let html = `<${tag}${startAttr}>`
  for (const item of items) {
    const task = /^\[([ xX])\]\s+/.exec(item.lines[0] ?? '')
    if (task) {
      const checked = task[1].toLowerCase() === 'x'
      const rest = [item.lines[0].slice(task[0].length), ...item.lines.slice(1)]
      html += `<li class="tor-md-task"><input type="checkbox" disabled${checked ? ' checked' : ''}> ${renderItem(rest, ctx, depth)}</li>`
    } else {
      html += `<li>${renderItem(item.lines, ctx, depth)}</li>`
    }
  }
  return [html + `</${tag}>`, j]
}

/** a TIGHT item (no blank lines) renders inline — the paragraph wrapper
 *  belongs to loose lists only; nested markers keep their own blocks. */
function renderItem(lines: string[], ctx: Ctx, depth: number): string {
  const hasBlocks = lines.slice(1).some((l) =>
    /^\s{0,3}(?:#{1,6}\s|>|`{3,}|~{3,}|(?:[-*+]|\d{1,9}[.)])\s)/.test(l) ||
    /^\s*\|/.test(l),
  )
  if (lines.length === 1 && !hasBlocks) return inline(lines[0], ctx)
  return blocks(lines, ctx, depth + 1)
}
