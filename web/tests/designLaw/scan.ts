/**
 * THE design-system law scanner (add-design-system S2, DESIGN.md
 * §4.3): the shared scan engine behind `designSystemLaw.spec.ts` (the
 * ratchet over the real tree) and `designSystemLaw.fixtures.spec.ts`
 * (the two-sided honesty test — every law flags a violating fixture
 * and passes a clean one, so a scan that over- or under-matches fails
 * before it gates anyone).
 *
 * Pure functions over a `files` map (path → content): no fs in the
 * laws themselves, so the fixtures spec can feed synthetic pairs.
 * THE GRAMMARS ARE THE SPEC (§4.3's table, the round-2/3 widenings):
 * changing one is a spec change, not a refactor.
 *
 * THE WAIVER (review M5): a matching line with `design-law-ok L<n>:
 * <reason of at least 12 chars>` on the SAME or the PREVIOUS line is
 * waived — counted, never listed; the counts live in the owning
 * slice's `known/<slice>.json` "waivers" key and the test sums them.
 */
import type { LawId } from './laws'

export type Files = Map<string, string>

/** a violation entry: file (repo-relative, web/-prefixed) + line */
export interface Violation {
  file: string
  line: number
  text: string
}

/** strip the waiver comment forms (// · /* · <!--) and test the
 *  `design-law-ok L<n>: reason(>=12 chars)` marker */
const WAIVER_RE = /design-law-ok\s+L(\d+)\s*:\s*(.{12,})/

/** waiver-filter override: `runLaw(law, files, false)` counts EVERY
 *  match (the raw set); the difference against the filtered run is the
 *  EXACT waived count — no duplicated grammars to drift */
let ignoreWaivers = false

function lineIsWaived(lines: string[], idx: number, law: LawId): boolean {
  if (ignoreWaivers) return false
  const lawN = Number(law.slice(1))
  for (const i of [idx, idx - 1]) {
    if (i < 0) continue
    const m = WAIVER_RE.exec(lines[i]!)
    if (m && Number(m[1]) === lawN) return true
  }
  return false
}

/** scan one file's lines with a per-line matcher; returns violations
 *  (waivers filtered by the caller through `withoutWaived`) */
function scanLines(file: string, content: string, law: LawId, match: (line: string) => boolean): Violation[] {
  const out: Violation[] = []
  const lines = content.split('\n')
  lines.forEach((text, i) => {
    if (match(text) && !lineIsWaived(lines, i, law)) out.push({ file, line: i + 1, text: text.trim() })
  })
  return out
}

/** map a law's regex over the whole corpus (per-line) */
function scanRegex(files: Files, law: LawId, re: RegExp, include: (file: string) => boolean): Violation[] {
  const out: Violation[] = []
  for (const [file, content] of files) {
    if (!include(file)) continue
    out.push(...scanLines(file, content, law, (line) => re.test(line)))
  }
  return out
}

/** the web/src-relative path kinds */
const isVue = (f: string) => f.endsWith('.vue')
const isTs = (f: string) => f.endsWith('.ts')
const isCss = (f: string) => f.endsWith('.css')
const src = (f: string) => f.startsWith('web/src/')

// ── the grammars (§4.3's table — the law text, verbatim intent) ──────

/** L2's id-like receiver: `id`, `ids`, `\w+Id`, `\w+_id`, `\w+Ids`,
 *  with an optional `?`/`!` marker before or after an optional
 *  `.value` (a Vue ref unwrap) */
const ID_LIKE = String.raw`(?:id|ids|\w+Id|\w+_id|\w+Ids)`
const VALUE = String.raw`[?!]?(?:(?:\.value)[?!]?)?`
const CUT = String.raw`\.(?:slice|substring|substr)\(\s*0\s*,`

/** L2 direct: `resultId.slice(0, 8)` · `row.caseId?.slice(0,10)` ·
 *  `caseId.value.slice(0, 10)` · `s.defectId!.slice(0, 10)` */
export const L2_DIRECT = new RegExp(String.raw`\b${ID_LIKE}${VALUE}${CUT}`)
/** L2 paren: `(suggestion.defectId || '').slice(0, 10)` ·
 *  `(row?.caseId ?? '').slice(0, 8)` — a dotted path whose segments
 *  may end in optional chaining (`(?:\w+\??\.)*`, round-3 review) */
export const L2_PAREN = new RegExp(
  String.raw`\(\s*(?:\w+\??\.)*${ID_LIKE}${VALUE}\s*(?:\|\||\?\?)\s*['"]{2}\s*\)\s*${CUT}`,
)

// ── the laws ─────────────────────────────────────────────────────────

type Law = (files: Files) => Violation[]

export const LAW_SCANS: Record<LawId, Law> = {
  /** L1 — the id format lives in one file */
  L1: (files) =>
    scanRegex(files, 'L1', /\((?:RUN|DFC|CASE|SUG|LNK|CREV|RES)-\$\{/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/entityId.ts'),

  /** L2 — no front cuts (the widened receiver grammar) */
  L2: (files) => {
    const include = (f: string) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/entityId.ts'
    return [...scanRegex(files, 'L2', L2_DIRECT, include), ...scanRegex(files, 'L2', L2_PAREN, include)]
  },

  /** L3 — one clipboard */
  L3: (files) =>
    scanRegex(files, 'L3', /navigator\.clipboard|execCommand\(\s*['"]copy/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/clipboard.ts'),

  /** L4 — one outside-click engine (document AND window, review S-fix) */
  L4: (files) =>
    scanRegex(
      files,
      'L4',
      /(?:document|window)\.addEventListener\(\s*['"](?:click|pointerdown|mousedown|touchstart)['"]/,
      (f) => src(f) && (isVue(f) || isTs(f)) && !f.startsWith('web/src/components/ui/'),
    ),

  /** L5 — the tier law: ui/ imports only from the §2.1 allowlist */
  L5: (files) => {
    const out: Violation[] = []
    const ROOT_GENERICS = new Set([
      'TorIcon',
      'EmptyState',
      'ErrorState',
      'ResourceState',
      'LoadingSkeleton',
      'StatusChip',
      'StatusLabel',
      'CounterBar',
      'DetailSheet',
    ])
    const REPORT_GENERICS = new Set(['StatusLetter', 'SplitDivider', 'CollapsibleSection'])
    for (const [file, content] of files) {
      if (!file.startsWith('web/src/components/ui/') || !(isVue(file) || isTs(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        // BOTH import forms: named (`import { X } from …`) and default
        // (`import X from …` — a default import of a banned module is
        // the same tier violation)
        const named = /^\s*import\s+(?:type\s+)?\{([^}]*)\}\s+from\s+['"]([^'"]+)['"]/.exec(text)
        const def = /^\s*import\s+(?:type\s+)?(\w+)\s+from\s+['"]([^'"]+)['"]/.exec(text)
        const m = named ?? def
        if (!m) return
        const names = named ? named[1]!.split(',').map((s) => s.trim().replace(/^type\s+/, '')).filter(Boolean) : [def![1]!]
        const from = m[2]!
        let bad: string | null = null
        if (from === 'vue' || from === 'naive-ui') {
          bad = null
        } else if (from === 'vue-router') {
          const ok = names.every((n) => n === 'RouterLink' || n === 'RouteLocationRaw')
          if (!ok) bad = `vue-router import outside RouterLink/RouteLocationRaw: ${names.join(', ')}`
        } else if (from.startsWith('@/lib/') || from.startsWith('@/styles/')) {
          bad = null
        } else if (from.startsWith('@/components/ui/')) {
          bad = null
        } else if (from.startsWith('@/components/report/')) {
          const name = from.split('/').pop()!.replace(/\.vue$/, '')
          if (!REPORT_GENERICS.has(name)) bad = `non-generic report import: ${from}`
        } else if (from.startsWith('@/components/')) {
          const name = from.split('/').pop()!.replace(/\.vue$/, '')
          if (!ROOT_GENERICS.has(name)) bad = `root component outside the §2.4 shelf: ${from}`
        } else if (from.startsWith('@/api/') || from.startsWith('@/stores') || from.startsWith('@/views') || from.startsWith('@/router')) {
          bad = `tier violation: ${from}`
        } else if (from.startsWith('@/') || from.startsWith('.') || from.startsWith('../')) {
          bad = `unlisted import: ${from}`
        }
        if (bad && !lineIsWaived(lines, i, 'L5')) out.push({ file, line: i + 1, text: bad })
      })
    }
    return out
  },

  /** L6 — one null mark */
  L6: (files) =>
    scanRegex(files, 'L6', /['"]—['"]/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/format.ts'),

  /** L7 — one tone map (the dead hex fallback form) */
  L7: (files) =>
    scanRegex(files, 'L7', /--tor-status-unstable-text,\s*#/, (f) => src(f) && (isVue(f) || isTs(f) || isCss(f))),

  /** L8 — breakpoints 640 / 1023 only */
  L8: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const m = /@media\s*\(\s*(min-|max-)?width\s*:\s*(\d+(?:\.\d+)?)px/.exec(text)
        if (!m) return
        const n = Number(m[2])
        // 640 and 1023 are the house set; the min-width equivalents of
        // the SAME breakpoints (641, 1024) are the same walls spelled
        // from the other side — allowed
        if (![640, 641, 1023, 1024].includes(n) && !lineIsWaived(lines, i, 'L8')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L9 — the inventory: every ui/<Name>.vue has a section AND a
   *  chapter, STYLEGUIDE.md links it; sections import no api/stores */
  L9: (files) => {
    const out: Violation[] = []
    const styleguide = files.get('web/STYLEGUIDE.md') ?? ''
    for (const file of files.keys()) {
      const m = /^web\/src\/components\/ui\/(\w+)\.vue$/.exec(file)
      if (!m) continue
      const name = m[1]!
      const section = `web/src/views/styleguide/sections/${name}.vue`
      const chapter = `web/styleguide/${name}.md`
      if (!files.has(section)) out.push({ file, line: 1, text: `missing section ${section}` })
      if (!files.has(chapter)) out.push({ file, line: 1, text: `missing chapter ${chapter}` })
      if (!styleguide.includes(`styleguide/${name}.md`)) out.push({ file, line: 1, text: `STYLEGUIDE.md does not link ${chapter}` })
    }
    for (const [file, content] of files) {
      if (!file.startsWith('web/src/views/styleguide/sections/')) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        if (/from\s+['"]@\/(?:api|stores)\//.test(text) && !lineIsWaived(lines, i, 'L9')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L10 — motion through tokens (raw cubic-bezier / raw durations in
   *  transition/animation, outside tokens.css/base.css) */
  L10: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      if (file === 'web/src/styles/tokens.css' || file === 'web/src/styles/base.css') continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        if (!/\b(?:transition|animation)\s*:/.test(text)) return
        // strip var(...) tokens: what remains is raw
        const stripped = text.replace(/var\(--[a-z0-9-]+\)/g, 'TOKEN')
        if (/cubic-bezier\(/.test(stripped) || /(?:^|[\s,])(-?\d+(?:\.\d+)?)(ms|s)\b/.test(stripped)) {
          if (!lineIsWaived(lines, i, 'L10')) out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L11 — no layout animation (`all` included: it silently animates
   *  layout properties added later) */
  L11: (files) => {
    const out: Violation[] = []
    const BANNED = /(?:^|[\s,])(all|width|height|max-height|top|left|right|bottom|inset|margin|padding|grid-template)(?:\s|,|;|$|\))/ 
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const m = /^\s*(?:transition|transition-property|animation)\s*:\s*([^;]+)/.exec(text)
        if (!m) return
        const value = m[1]!.trim()
        // a bare duration means `all`
        if (/^-?\d+(?:\.\d+)?m?s\b/.test(value) || BANNED.test(value.replace(/var\(--[a-z0-9-]+\)/g, 'T'))) {
          if (!lineIsWaived(lines, i, 'L11')) out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L12 — one keyframe set (base.css) */
  L12: (files) =>
    scanRegex(files, 'L12', /@keyframes\b/, (f) => src(f) && (isVue(f) || isCss(f)) && f !== 'web/src/styles/base.css'),

  /** L13 — the type ladder (weights 400/500/600; tracking tokens or 0) */
  L13: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      if (file === 'web/src/styles/tokens.css') continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const w = /font-weight\s*:\s*(\d{3})/.exec(text)
        if (w && !['400', '500', '600'].includes(w[1]!) && !lineIsWaived(lines, i, 'L13')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
        const ls = /letter-spacing\s*:\s*([^;]+)/.exec(text)
        if (ls) {
          const v = ls[1]!.trim()
          const ok = /^var\(--tor-tracking-(?:caps|tight)\)$/.test(v) || /^-?0(?:\.0+)?(?:px|em|rem)?$/.test(v) || v === 'normal'
          if (!ok && !lineIsWaived(lines, i, 'L13')) out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L14 — one focus ring (no focus outline/box-shadow outside
   *  base.css; no .tor-row-on box-shadow outside base.css) */
  L14: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      if (file === 'web/src/styles/base.css') continue
      const lines = content.split('\n')
      let inFocusRule = false
      let inRowOnRule = false
      lines.forEach((text, i) => {
        if (/\{[^}]*$/.test(text) || /\{$/.test(text)) {
          inFocusRule = /:focus(-visible)?\b/.test(text)
          inRowOnRule = /\.tor-row-on/.test(text)
        }
        if (text.includes('}')) {
          inFocusRule = false
          inRowOnRule = false
        }
        const declares = /(?:^|\s)(outline|outline-offset|box-shadow)\s*:/.test(text)
        if (declares && (inFocusRule || (inRowOnRule && /box-shadow\s*:/.test(text))) && !lineIsWaived(lines, i, 'L14')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L15 — one Esc/key owner */
  L15: (files) =>
    scanRegex(
      files,
      'L15',
      /(?:window|document)\.addEventListener\(\s*['"]keydown['"]/,
      (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/components/ui/layers.ts' && f !== 'web/src/components/ui/keys.ts',
    ),

  /** L16 — one modal engine */
  L16: (files) =>
    scanRegex(files, 'L16', /<(?:NModal|NDrawer)\b/, (f) => src(f) && isVue(f) && !f.startsWith('web/src/components/ui/')),

  /** L17 — one containment */
  L17: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isTs(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const trap = /import\s+\{[^}]*useFocusTrap/.test(text)
        const dialog =
          /role="dialog"/.test(text) &&
          !file.startsWith('web/src/components/ui/') &&
          !file.startsWith('web/src/components/entity/')
        if ((trap || dialog) && !lineIsWaived(lines, i, 'L17')) out.push({ file, line: i + 1, text: text.trim() })
      })
    }
    return out
  },

  /** L18 — no native dialogs */
  L18: (files) =>
    scanRegex(files, 'L18', /window\.confirm|\balert\s*\(|\bprompt\s*\(/, (f) => src(f) && (isVue(f) || isTs(f))),

  /** L19 — open state declared (TorSheet/TorFullscreen bind the URL;
   *  TorDialog is transient by type) */
  L19: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !isVue(file)) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const sheet = /^\s*<(TorSheet|TorFullscreen)\b/.exec(text)
        if (sheet && !/url-key|route-bound/.test(text) && !lineIsWaived(lines, i, 'L19')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
        if (/^\s*<TorDialog\b/.test(text) && !/transient/.test(text) && !lineIsWaived(lines, i, 'L19')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L20 — one chrome-off spelling (the flag builder owns the writes) */
  L20: (files) =>
    scanRegex(files, 'L20', /(?:nav|full|zen)\s*:\s*['"](?:0|1)['"]/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/chromeFlags.ts'),
}

/** every law id, in order */
export { LAW_IDS } from './laws'

/** run one law; group violations per file */
export function violationsOf(law: LawId, files: Files): Map<string, Violation[]> {
  const map = new Map<string, Violation[]>()
  for (const v of LAW_SCANS[law]!(files)) {
    const list = map.get(v.file) ?? []
    list.push(v)
    map.set(v.file, list)
  }
  return map
}

/** run a law with the waiver filter on (violations) or off (every
 *  raw match) — the exactness mechanism behind the counts */
export function runLaw(law: LawId, files: Files, waiveFilter = true): Violation[] {
  const prev = ignoreWaivers
  ignoreWaivers = !waiveFilter
  try {
    return LAW_SCANS[law]!(files)
  } finally {
    ignoreWaivers = prev
  }
}

/** THE exact waived count: every raw match minus the surviving
 *  violations (the same matchers, the same lines — no second grammar) */
export function waivedCountOf(law: LawId, files: Files): number {
  return runLaw(law, files, false).length - runLaw(law, files, true).length
}
