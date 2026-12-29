/**
 * ONE LOADING LINE (openspec fix-loading-states, U5; ruling R8).
 *
 * Every Vue template under src is parsed by Vue's own compiler and read for
 * its loading lines: the text an element draws, and every string its
 * interpolations choose from. A line that ends with the ellipsis starts with
 * a capital, and no element that draws one draws a live dot: the dot says
 * live, and a part that waits is not live. What the scan lets through is
 * named below, each with its reason.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join, relative } from 'node:path'
import { parse } from 'vue/compiler-sfc'

const SRC = join(import.meta.dirname, '..', 'src')

/** the node types of @vue/compiler-core's parsed template */
const ELEMENT = 1
const TEXT = 2
const INTERPOLATION = 5

interface Node {
  type: number
  tag?: string
  content?: string | { content: string }
  children?: Node[]
  props?: Array<{ type: number; name: string; value?: { content: string } }>
  loc: { start: { line: number } }
}

const files = (dir: string): string[] =>
  readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
    e.isDirectory() ? files(join(dir, e.name)) : e.name.endsWith('.vue') ? [join(dir, e.name)] : [],
  )

function templateOf(path: string): Node[] {
  const { descriptor } = parse(readFileSync(path, 'utf8'), { filename: path })
  return ((descriptor.template?.ast as unknown as Node | undefined)?.children ?? []) as Node[]
}

/** every element of a template, with the elements above it */
function* elements(nodes: Node[], above: Node[] = []): Generator<{ el: Node; above: Node[] }> {
  for (const n of nodes) {
    if (n.type !== ELEMENT) continue
    yield { el: n, above }
    yield* elements(n.children ?? [], [...above, n])
  }
}

const literals = (code: string): string[] =>
  [...code.matchAll(/'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|`((?:[^`\\]|\\.)*)`/g)].map((m) => m[1] ?? m[2] ?? m[3] ?? '')

/** the line an element draws itself: its text, an interpolation as {} */
const lineOf = (el: Node): string =>
  (el.children ?? [])
    .map((c) => (c.type === TEXT ? (c.content as string) : c.type === INTERPOLATION ? '{}' : ''))
    .join('')
    .replace(/\s+/g, ' ')
    .trim()

/** the strings an element's own interpolations choose from */
const chosenBy = (el: Node): string[] =>
  (el.children ?? []).flatMap((c) => (c.type === INTERPOLATION ? literals((c.content as { content: string }).content) : []))

const ellipsis = /(…|\.\.\.)$/

/** what may start in lower case: each a named reason */
const LOWER_ALLOWED: RegExp[] = [
  /** the progress of a list's walk, in its count line or under its rows */
  /^loading \{\} of \{\} (runs|cases)…$/,
  /** a button's word while its own action runs: nothing is being read */
  /^(creating|saving)…$/,
  /** the filter's menu item that adds the typed value: a verb, not a wait */
  /^add “\{\}”…$/,
]

const lowerCased = (line: string): boolean =>
  /^[a-z]/.test(line) && (ellipsis.test(line) || /^(loading|resolving|gathering|pairing|deriving|suggesting|rendering)\b/.test(line)) && !LOWER_ALLOWED.some((a) => a.test(line))

const isDot = (n: Node): boolean =>
  n.type === ELEMENT &&
  (n.tag === 'TorLiveDot' || !!n.props?.some((p) => p.name === 'class' && /(^|\s)tor-live-dot(\s|$)/.test(p.value?.content ?? '')))

/** does the element or anything inside it draw a line that ends in "…" */
const waitsInside = (el: Node): boolean =>
  ellipsis.test(lineOf(el)) || chosenBy(el).some((s) => ellipsis.test(s)) || (el.children ?? []).some((c) => c.type === ELEMENT && waitsInside(c))

const scan = () => {
  const lower: string[] = []
  const dotted: string[] = []
  for (const path of files(SRC)) {
    const at = relative(SRC, path)
    for (const { el } of elements(templateOf(path))) {
      const where = `${at}:${el.loc.start.line}`
      for (const line of [lineOf(el), ...chosenBy(el)]) {
        if (lowerCased(line)) lower.push(`${where} ${line}`)
      }
      if ((el.children ?? []).some(isDot) && waitsInside(el)) dotted.push(where)
    }
  }
  return { lower, dotted }
}

/** the lines this change swept, each as its file draws it */
const SWEPT: Array<[string, string]> = [
  ['components/defects/DefectCasesSection.vue', 'Loading cases…'],
  ['components/defects/IssueComposer.vue', 'Loading the sections…'],
  ['components/defects/IssueComposer.vue', 'Rendering the preview…'],
  ['components/defects/RegistryLane.vue', 'Loading linked cases…'],
  ['components/defects/compare/DefectComparePicker.vue', "Loading the defect's runs…"],
  ['components/defects/runs/RunsRow.vue', 'Loading the failure text…'],
  ['components/defects/runs/RunsSurface.vue', 'Loading test runs…'],
  ['components/defects/tabs/ActivityTab.vue', 'Loading the triage log…'],
  ['components/defects/tabs/OverviewTab.vue', 'Loading the latest failure…'],
  ['components/defects/tabs/OverviewTab.vue', 'Loading the run timeline…'],
  ['components/defects/tabs/OverviewTab.vue', 'Loading the occurrences…'],
  ['components/filter/TorFilterValueStep.vue', 'Suggesting values…'],
  ['components/dashboards/WidgetRenderer.vue', 'Loading the widget…'],
  ['components/report/ReportViewer.vue', 'Loading report…'],
  ['components/report/RunGlobalsFold.vue', 'Loading the full body…'],
  ['components/report/compare/AttachmentPairView.vue', 'Loading screenshots…'],
  ['components/report/compare/AttachmentPairView.vue', 'Loading text…'],
  ['components/report/compare/ChangeList.vue', 'Loading more…'],
  ['components/report/compare/PairDiffPane.vue', 'Loading both sides…'],
  ['components/runs/TestRunGroupedList.vue', 'Loading runs…'],
  ['views/CompareModeView.vue', "Loading the test's attempts…"],
  ['views/CompareModeView.vue', 'Loading parameter variants…'],
  ['views/CompareModeView.vue', 'Gathering the case runs…'],
  ['views/CompareResultsView.vue', 'Loading both result docs…'],
  ['views/ReportCompareView.vue', 'Loading the results…'],
  ['views/ReportCompareView.vue', 'Resolving the result…'],
  ['views/ReportExternalView.vue', 'Loading result…'],
  ['views/TestRunCompareView.vue', 'Loading more pages…'],
]

const isBusy = (el: Node): boolean =>
  !!el.props?.some((p) => (p.type === 6 ? p.name === 'aria-busy' : p.name === 'bind' && (p as unknown as { arg?: { content: string } }).arg?.content === 'aria-busy'))

describe('one loading line (U5)', () => {
  it('no loading line in a template starts in lower case', () => {
    expect(scan().lower).toEqual([])
  })

  it('no element that draws a loading line draws a live dot', () => {
    expect(scan().dotted).toEqual([])
  })

  it.each(SWEPT)('%s draws "%s" on a busy element', (file, sentence) => {
    const drawing = [...elements(templateOf(join(SRC, file)))].filter(
      ({ el }) => lineOf(el) === sentence || chosenBy(el).includes(sentence),
    )
    expect(drawing.length, 'the sentence is drawn').toBeGreaterThan(0)
    for (const { el, above } of drawing) {
      expect([el, ...above].some(isBusy), `line ${el.loc.start.line} stands on a busy element`).toBe(true)
    }
  })
})
