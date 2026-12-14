<script lang="ts">
/**
 * TorIcon: THE icon path — one registry, two sources (DESIGN.md
 * §Iconography; openspec fix-icon-consistency).
 *
 * THE LAW LINE (the icon audit's, verbatim): "One path (TorIcon), one
 * stroke (1.5px non-scaling, full opacity; muted is a color token), one
 * ladder (12/14/16/20/24), one glyph per concept; Allure wins where it
 * has the concept and the surface is report-shaped or the concept is
 * Allure's; Lucide carries the rest; a pair is one source unless
 * measured equal (chevron-left, recorded)."
 *
 * The registry maps every concept name to EITHER an allureIcons id
 * (rendered through the package's own SvgIcon via PreactIsland —
 * allure-parity law: Allure's exact icons, never hand-rolled
 * approximations) or a Lucide component for the concepts the ~85-icon
 * allure set has no glyph for. Every entry below lists which side of
 * that split it is on, so the next icon decision has a precedent next
 * to it. One icon per concept: if a concept is here, views use THIS
 * name — never a unicode glyph, never a direct Lucide import, never a
 * literal `allureIcons.*` id (design-system law L24: both packages are
 * imported HERE alone; L25: every literal name resolves, every size
 * sits on the ladder).
 *
 * What differs from raw SvgIcon and why: TorIcon sizes the glyph
 * through the icon ladder tokens (SvgIcon's own named sizes are
 * 12/16/20/24/32), hides the island wrapper from layout (display:
 * contents) so the SVG is the flex item exactly like the Lucide path,
 * repairs the four viewBox-less glyphs — and, THE POINT OF THIS
 * CHANGE, makes the stroke law TRUE instead of assumed. The vendored
 * set is NOT uniformly 1.5px: measured at the sizes the app uses,
 * twelve glyphs ignored the stroke rule (the file, the folder, the
 * bar-chart square, maximize / minimize, the alert ring — at 56%
 * opacity —, help, the 16-grid eye, monitor, info, minus) and read
 * greyed-out beside their neighbours. The rule at the bottom of this
 * file normalizes every line glyph; the filled marks are exempt BY NAME
 * (ALLURE_FILL).
 */
import { allureIcons } from '@allurereport/web-components/core'

/** allureIcons side: the concept exists in the package's icon set */
const ALLURE: Record<string, string> = {
  list: allureIcons.lineGeneralChecklist3,
  check: allureIcons.lineGeneralCheck,
  minus: allureIcons.lineGeneralMinusCircle,
  file: allureIcons.lineFilesFile2,
  settings: allureIcons.lineGeneralSettings1,
  sun: allureIcons.lineShapesSun,
  moon: allureIcons.lineShapesMoon,
  monitor: allureIcons.lineShapesThemeAuto,
  search: allureIcons.lineGeneralSearchMd,
  x: allureIcons.lineGeneralXClose,
  'chevron-down': allureIcons.lineArrowsChevronDown,
  'chevron-right': allureIcons.lineArrowsChevronRight,
  'chevron-up': allureIcons.lineArrowsChevronUp,
  external: allureIcons.lineGeneralLinkExternal,
  back: allureIcons.lineArrowsArrowLeft,
  // `dot` (lineShapesDotCircle) was REMOVED (fix round, the opus
  // review P1-1): the comparison-base mark wore the defect-OPEN source
  // — no registry name outside the lifecycle set may map to the five
  // lifecycle SVG sources (glyphLaw 8 pins it by SOURCE, not name)
  refresh: allureIcons.lineArrowsRefreshCcw1,
  alert: allureIcons.lineAlertsAlertCircle,
  regressed: allureIcons.lineAlertsRegressed,
  help: allureIcons.lineGeneralHelpCircle,
  // THE EYE PAIR IS ONE SOURCE (fix-icon-consistency F3, the pair-unit
  // rule): the settings toggle flips eye ↔ eye-off on click, and
  // Allure's eye (a heavier iris, authored on the 16 grid) beside
  // Lucide's eye-off was two languages in one control. `eye` is Lucide
  // now (the LUCIDE map below); REPORT surfaces keep Allure's eye under
  // `report-eye` — the parity oracle (the attachment chip's
  // rendered/source toggle, the shared-fixture toggle).
  'report-eye': allureIcons.lineGeneralEye,
  image: allureIcons.lineImagesImage,
  projects: allureIcons.lineFilesFolder,
  charts: allureIcons.lineChartsBarChartSquare,
  sort: allureIcons.lineArrowsSwitchVertical1,
  'sort-up': allureIcons.lineArrowsSortLineAsc,
  'sort-down': allureIcons.lineArrowsSortLineDesc,
  fullscreen: allureIcons.lineLayoutsMaximize2,
  'exit-fullscreen': allureIcons.lineLayoutsMinimize2,
  grip: allureIcons.draggable,
  copy: allureIcons.lineGeneralCopy3,
  home: allureIcons.lineGeneralHomeLine,
  clock: allureIcons.lineTimeClockStopwatch,
  key: allureIcons.lineSecurityKey,
  info: allureIcons.lineGeneralInfoCircle,
  link: allureIcons.lineGeneralLink1,
  // DOWNLOAD IS THE CLOUD (fix-icon-consistency F3): one concept, one
  // glyph. The report's attachment surfaces already wore Allure's
  // download cloud (the parity oracle); the chrome's Lucide tray arrow
  // was the second glyph for the same concept — it moved here.
  download: allureIcons.lineGeneralDownloadCloud,
  github: allureIcons.github,
  gitlab: allureIcons.gitlab,
  // DEFECT LIFECYCLE (fix-defect-icon-system DESIGN §2a): the circle
  // grammar's backbone is Allure's own triage set — the 1:1 mapping
  // the root DESIGN.md §Iconography promises ("line-alerts-regressed /
  // -fixed / -malfunctioned / -new map 1:1 to our defect kinds").
  // Ring = phase (outline active / filled settled), inner mark =
  // which state; the RESERVED defect-*/suggestion* names live only in
  // lib/glyphs.ts (pin: tests/glyphLaw.spec.ts). All five ship their
  // own viewBox 0 0 24 24 (re-sliced in the 3.22.1 bundle — no
  // ALLURE_VIEWBOX_PATCH entry needed). The five SOURCES are exclusive
  // to these five names: no other registry name may alias them — the
  // old `dot` → lineShapesDotCircle leak is why (glyphLaw 8, fix round;
  // the ONE recorded exception is the status-* report aliases below).
  'defect-new': allureIcons.lineAlertsNew, // circle + plus: newly found
  'defect-open': allureIcons.lineShapesDotCircle, // circle + dot: held
  'defect-fixed': allureIcons.lineAlertsFixed, // outline circle + check
  'defect-closed': allureIcons.solidCheckCircle, // filled disc + check
  'defect-invalid': allureIcons.solidMinusCircle, // filled disc + minus
  // THE OWNER'S RULING (2026-11-22, "Bug" — the shield-with-check read
  // "verified"): the Defects ENTITY glyph is Allure's own bug — the
  // same glyph the report prints for defects, so the section icon
  // says "defect" (fix-defect-icon-system 1c). The `bug` concept moves
  // from the Lucide fallback to the allure side (allureIcons first:
  // lineDevBug2 IS the bug noun); the link-icons palette keeps the
  // name and follows the shape.
  bug: allureIcons.lineDevBug2,
  // THE NAMED BYPASSES (fix-icon-consistency 1.2): every glyph below
  // was rendered before as a literal `allureIcons.*` id through a raw
  // SvgIcon island — the third path that skipped the viewBox repair,
  // the pixel sizing and the stroke rule (~128 references in 28 files;
  // three surfaces drew CUT OFF). Each now has a registry name.
  flaky: allureIcons.lineIconBomb2, // Allure's flaky mark (parity: the tree marker)
  attachment: allureIcons.lineFilesFileAttachment2,
  'code-square': allureIcons.lineDevCodeSquare,
  'play-circle': allureIcons.lineHelpersPlayCircle,
  'x-circle': allureIcons.lineGeneralXCircle,
  equal: allureIcons.lineGeneralEqual,
  timeline: allureIcons.lineChartsTimeline,
  flag: allureIcons.lineHelpersFlag,
  'corner-down-right': allureIcons.lineArrowsCornerDownRight,
  columns: allureIcons.lineLayoutsColumns2,
  'layout-top': allureIcons.lineLayoutsLayoutTop,
  // the severity pair (TrSeverity parity, ComposedResultDetail): the
  // double chevrons bracket the single ones — one family, one source
  'chevron-up-double': allureIcons.lineArrowsChevronUpDouble,
  'chevron-down-double': allureIcons.lineArrowsChevronDownDouble,
  // REPORT-EXCEPTION ALIASES (fix-icon-consistency F3): the run
  // report's status-TRANSITION quick filter wears Allure's own
  // status-change marks (DESIGN.md's report-surface exception). They
  // are named here so the exception is explicit and TESTED: glyphLaw 8
  // lists them beside the lifecycle names whose source they share —
  // `status-new` and `status-fixed` ARE the defect-new / defect-fixed
  // sources, worn on a report surface under their own names. Never use
  // them off a report surface (the circle grammar stays the
  // lifecycle's).
  'status-new': allureIcons.lineAlertsNew,
  'status-fixed': allureIcons.lineAlertsFixed,
  'status-regressed': allureIcons.lineAlertsRegressed,
  'status-malfunctioned': allureIcons.lineAlertsMalfunctioned,
}

/** THE FILL EXEMPTS (fix-icon-consistency F1): the glyphs drawn as
 *  FILLED marks — the stroke rule must not touch them. A filled disc
 *  or dot has no stroke to normalize, and the status discs' inner
 *  marks are authored at their own 1px weight on purpose (their optical
 *  weight beside the filled ring). BY NAME: an exempt name whose glyph
 *  later becomes a line drawing leaves this list in the same edit. */
const ALLURE_FILL = new Set([
  'grip', // six filled dots (drag handles)
  'defect-closed', // filled disc + 1px check
  'defect-invalid', // filled disc + 1px minus
  'github', // filled brand mark
  'gitlab', // filled brand mark
])

/** viewBox REPAIR (fix-nav-selectors, then fix-nav-polish): a few
 * icons in the vendored set ship NO viewBox on their svg wrapper —
 * without one, a `width: 18px` svg draws in RAW coordinate units, so
 * only the top-left 18×18 of the path survives. SvgIcon spreads our
 * props onto the svg AFTER its defaults, so a patch here wins.
 *
 * THE UNDEFINED KILLER (fix-nav-polish, the owner's "icons are
 * cutoff"): passing `viewBox: undefined` for the UNPATCHED icons
 * overwrote the vendored default through the same spread, preact
 * dropped the attribute, and the icon rendered with NO viewBox at
 * all — settings, the charts glyph (rail + the top-nav Dashboard
 * crumb), the theme icons, the filter chevrons and the space
 * chevron all drew clipped to raw coordinate units. The props now
 * carry the viewBox key ONLY when a patch exists.
 *
 * THE GRIDS (verified against the 3.22.1 bundle by slicing each
 * map entry): exactly four icons ship no viewBox — folder and
 * file-2 draw on the 24 grid, alert-circle and eye draw on the 16
 * grid (patching them to 24 rendered them at 67% of their intended
 * size — fixed here). Remove or change an entry only after
 * re-slicing the bundle entries (per-entry, not a window grep). */
const ALLURE_VIEWBOX_PATCH: Record<string, string> = {
  [allureIcons.lineFilesFolder]: '0 0 24 24',
  [allureIcons.lineFilesFile2]: '0 0 24 24',
  [allureIcons.lineAlertsAlertCircle]: '0 0 16 16',
  [allureIcons.lineGeneralEye]: '0 0 16 16',
  // flag ships no viewBox and draws to 14.67 on the 16 grid: without the
  // patch the 12 / 14 rungs clip it (fix-icon-consistency fix round 1)
  [allureIcons.lineHelpersFlag]: '0 0 16 16',
}

/** The Allure COMPONENT icon id behind a registry name — for Allure's
 *  own components that take an icon id (IconButton, ArrowButton). The
 *  id comes from the registry, never a literal `allureIcons.*` (law
 *  L24). A Lucide-side or unknown name has no Allure id: '' renders the
 *  component's text-only form (L25 fails the SITE at the gate, so this
 *  never ships). It and `TorIconSize` STAY named exports of this file,
 *  unlike those of the other SFCs (fix-micro-2026-12-06 item 14): it
 *  reads the registry, L24 names this file as the one icon path, and
 *  torIconRegistry.spec.ts reads the ladder's declaration in it. */
export function torAllureId(name: string): string {
  const id = ALLURE[name]
  return typeof id === 'string' ? id : ''
}

/** the icon ladder (DESIGN.md §Iconography, the --tor-icon-* tokens):
 *  xs 12 · s 14 · m 16 · l 20 · xl 24 — typed, so an off-ladder size is
 *  a compile error, not a review note. */
export type TorIconSize = 12 | 14 | 16 | 20 | 24
</script>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon } from '@allurereport/web-components/core'
import {
  Radio,
  ShieldCheck,
  Save,
  Star,
  StarOff,
  Trash2,
  Pencil,
  Pause,
  Play,
  Layers,
  Plus,
  EllipsisVertical,
  ChevronLeft,
  Tag,
  Plug,
  LayoutGrid,
  Rows3,
  Database,
  Users,
  User,
  Pin,
  PinOff,
  Lock,
  Bookmark,
  Funnel,
  ChartPie,
  ChartNoAxesCombined,
  Activity,
  ChevronsLeft,
  ChevronsRight,
  Eye,
  EyeOff,
  Gauge,
  Terminal,
  TextWrap,
  BellOff,
  Milestone,
  GitCompareArrows,
  Grid3x3,
  Boxes,
  Parentheses,
  ClipboardCheck,
  GitBranch,
  GitPullRequest,
  FileText,
  CodeXml,
  MessageSquare,
  Package,
  Rocket,
  BookOpen,
  ListChecks,
  FlaskConical,
  Compass,
  Hash,
  Paperclip,
  Wrench,
  Zap,
  Network,
  Target,
  CircleDot,
  Video,
  Camera,
  Ruler,
  Beaker,
  Bold,
  Italic,
  Strikethrough,
  TextQuote,
  Reply,
  Split,
  CircleDashed,
  CircleOff,
  Sigma,
  History,
  Minus,
} from 'lucide-vue-next'

/**
 * Lucide fallback side: concepts with NO allureIcons glyph. Verified
 * against the 3.22.1 set: no chevron-LEFT (down/right/up only), no
 * kebab/ellipsis, no trash, no pencil, no star, no tag, no filter, no
 * users, no pin, no lock, no activity pulse, no double-chevron
 * left/right, no text-wrap, no history, no bare minus (only the
 * minus-CIRCLE — the circle family the lifecycle grammar reserves).
 * (The download moved to the allure side: Allure's cloud is the
 * concept.) Pairs that must stay one visual language within a surface
 * (grid vs rows, star vs star-off, pin vs pin-off, eye vs eye-off)
 * stay Lucide as a unit.
 */
const LUCIDE: Record<string, Component> = {
  radio: Radio,
  shield: ShieldCheck,
  save: Save,
  star: Star,
  'star-off': StarOff,
  trash: Trash2,
  pencil: Pencil,
  pause: Pause,
  play: Play,
  layers: Layers,
  plus: Plus,
  more: EllipsisVertical,
  'chevron-left': ChevronLeft,
  tag: Tag,
  plug: Plug,
  grid: LayoutGrid,
  rows: Rows3,
  ungroup: Parentheses,
  database: Database,
  users: Users,
  user: User,
  pin: Pin,
  'pin-off': PinOff,
  lock: Lock,
  // FILTER UNIFICATION (fix-filter-unification): the named-token mark
  // (a saved filter never reads as a field) — allureIcons has no
  // bookmark concept, Lucide Bookmark is concept-exact
  bookmark: Bookmark,
  filter: Funnel,
  pie: ChartPie,
  // THE CHART-FORM TRIGGER (fix-dashboards-band-row, ruling G): the
  // dashboards' form switch is a chart's FORM to pick, one glyph for
  // every form — Lucide's combined chart (five bars under a trend line).
  // A package glyph registered by name under the icon laws: Allure has
  // no chart-form concept, so Lucide carries it; never a custom icon,
  // never an entity's mark (`charts` is the Dashboards entity's) and
  // never a widget type's (`pie`, `activity`, `gauge`, `rows` are the
  // builder palette's). Imported HERE alone (DESIGN.md "One path", L24).
  'chart-form': ChartNoAxesCombined,
  activity: Activity,
  'chevrons-left': ChevronsLeft,
  'chevrons-right': ChevronsRight,
  'bell-off': BellOff,
  // THE EYE PAIR (fix-icon-consistency F3): Lucide's Eye beside its own
  // EyeOff — one source for a pair that flips on click; the settings
  // property toggle is the surface. Allure's eye stays on REPORT
  // surfaces as `report-eye` (the ALLURE map above).
  eye: Eye,
  'eye-off': EyeOff,
  gauge: Gauge,
  terminal: Terminal,
  'text-wrap': TextWrap,
  // MILESTONES (fix-one-shell, the audit's M10): allureIcons has no
  // milestone/signpost concept (checked: only lineHelpersFlag, which is
  // the flag/marker concept) - Lucide's Milestone is the concept-exact
  // glyph, so the concept lives on the fallback side
  milestone: Milestone,
  // COMPARE (fix-compare-unified, opus M6): allureIcons has no compare
  // concept (checked: the ~85-icon set's closest, line-general-equal,
  // is the severity 'normal' glyph; line-arrows-switch-vertical-1 is
  // the SORT concept) - Lucide's git-compare-arrows is the ONE compare
  // affordance glyph every per-row compare entry renders (CompareButton)
  compare: GitCompareArrows,
  // MATRIX GRID (fix-compare-unified, opus M5): the test detail's
  // Matrix tab gets its own glyph - switch-vertical collides with the
  // SORT concepts that keep it (one icon per concept); allureIcons has
  // no grid/matrix concept, Lucide grid-3x3 is the concept-exact one
  'matrix-grid': Grid3x3,
  // SPACES (add-spaces-first-class): the rail's space selector concept —
  // allureIcons has no container/box concept (checked: the ~85-icon set's
  // folder glyph is the PROJECTS concept, already taken) - Lucide's Boxes
  // is the concept-exact "one space holds many projects" glyph
  boxes: Boxes,
  // LINK ICONS PALETTE (add-defect-typed-links): the ~24 curated
  // concepts link types (and link_templates icons) may name — each is
  // the most concept-exact glyph for its noun; the palette export at
  // the bottom is the single list the pickers read. Lucide side (no
  // allureIcons glyph for any of these: checked against the 3.22.1 set
  // — its icon vocabulary is UI-chrome shaped, not domain-noun shaped;
  // the ONE exception, `bug`, moved to the allure side above — the
  // owner's 2026-11-22 entity ruling, lineDevBug2 is the bug noun).
  'clipboard-check': ClipboardCheck,
  'git-branch': GitBranch,
  'git-pr': GitPullRequest,
  'file-text': FileText,
  code: CodeXml,
  'message-square': MessageSquare,
  package: Package,
  rocket: Rocket,
  'book-open': BookOpen,
  'list-checks': ListChecks,
  flask: FlaskConical,
  compass: Compass,
  hash: Hash,
  paperclip: Paperclip,
  wrench: Wrench,
  zap: Zap,
  // Lucide Network — the sitemap/hierarchy concept (no Sitemap export
  // in 0.552)
  sitemap: Network,
  target: Target,
  'circle-dot': CircleDot,
  video: Video,
  camera: Camera,
  ruler: Ruler,
  beaker: Beaker,
  // MARKDOWN EDITOR + THREADS (fix-case-view): the write/preview
  // toolbar's formatting concepts and the thread verbs — none has an
  // allureIcons glyph (the set is UI-chrome shaped, checked 3.22.1)
  bold: Bold,
  italic: Italic,
  strikethrough: Strikethrough,
  quote: TextQuote,
  reply: Reply,
  split: Split,
  // DEFECT LIFECYCLE, candidate half (fix-defect-icon-system §2a): the
  // circle grammar's candidate ring — allureIcons has no dashed or
  // broken circle concept (checked the 3.22.1 set: only solid
  // lineShapesDotCircle / line-alerts-* triage circles), so Lucide
  // carries both: `suggestion` (a dashed ring: a candidate, not yet a
  // defect) and `suggestion-dismissed` (a broken ring: the dismissed
  // candidate). The RESERVED suggestion* names live only in
  // lib/glyphs.ts (pin: tests/glyphLaw.spec.ts).
  suggestion: CircleDashed,
  'suggestion-dismissed': CircleOff,
  // THE TOTAL GLYPH (fix-report-overview DESIGN §2a): Lucide Sigma —
  // "sum of everything" in every spreadsheet the users know. No
  // allure sum glyph exists (all ~85 checked); NOT a circle on purpose
  // — the circle family is reserved for states (fix-defect-icon-system
  // §2a), and every status mark beside it is a disc, so the absence of
  // the disc is itself the "not a status" signal. Ink: text-secondary,
  // never a fill; the house 1.5px stroke like every other line glyph
  // (the status DISCS are the fill-exempt 1px exception, ALLURE_FILL).
  total: Sigma,
  // THE TWO LUCIDE ADDS (fix-icon-consistency 1.2): a revision is not a
  // retry — `history` is the case-REVISION mark (TorEntityId; `refresh`
  // stays the reload action and Allure's retry marker); `minus-bare` is
  // the bare "skipped" match-state mark (RunsRow) — the circled minus
  // (`minus`) is the circle family the lifecycle grammar reserves.
  history: History,
  'minus-bare': Minus,
}

const REGISTRY: Record<string, Component | string> = { ...ALLURE, ...LUCIDE }

/** the ladder rung → its token (tokens.css, THE ICON LADDER) */
const SIZE_TOKEN: Record<TorIconSize, string> = {
  12: 'var(--tor-icon-xs)',
  14: 'var(--tor-icon-s)',
  16: 'var(--tor-icon-m)',
  20: 'var(--tor-icon-l)',
  24: 'var(--tor-icon-xl)',
}

const props = withDefaults(defineProps<{ name: string; size?: TorIconSize }>(), { size: 16 })

const entry = computed(() => REGISTRY[props.name])
const isAllure = computed(() => typeof entry.value === 'string')
/** a filled Allure mark: outside the stroke rule (ALLURE_FILL) */
const isFill = computed(() => isAllure.value && ALLURE_FILL.has(props.name))

/** SvgIcon island props: the svg is sized by the ladder token through
 * an inline style (pixel-perfect for every rung; SvgIcon's own named
 * sizes are 12/16/20/24/32 only) and flexes like the Lucide path
 * always did. The viewBox key rides ONLY when a patch exists — an
 * explicit undefined would overwrite SvgIcon's own default through the
 * props spread and preact then drops the attribute (the cut-off bug). */
const islandProps = computed(() => {
  const box = SIZE_TOKEN[props.size]
  const p: Record<string, unknown> = {
    id: entry.value as string,
    style: { width: box, height: box, flex: 'none' },
    'aria-hidden': 'true',
  }
  const vb = ALLURE_VIEWBOX_PATCH[entry.value as string]
  if (vb) p.viewBox = vb
  return p
})
</script>

<template>
  <PreactIsland
    v-if="isAllure"
    class="tor-icon-allure"
    :class="isFill ? 'tor-icon-allure-fill' : 'tor-icon-allure-line'"
    :comp="SvgIcon"
    :island-props="islandProps"
  />
  <component
    :is="entry"
    v-else-if="entry"
    :size="size"
    :stroke-width="1.5"
    :absolute-stroke-width="true"
    aria-hidden="true"
    style="flex: none"
  />
  <span
    v-else
    :aria-label="name"
    role="img"
    class="tor-icon-missing"
  >•</span>
</template>

<style scoped>
/* the PreactIsland wrapper must not participate in layout — the SVG
 * inside is the flex item, exactly like the Lucide path above */
.tor-icon-allure {
  display: contents;
}
/* SvgIcon's own class sets display:block, which would drop the glyph
 * onto its own line in text-flow parents (`Verdict <icon/>`, link +
 * icon). The Lucide path was inline — restore that. Flex parents are
 * unaffected (flex items are blockified either way). */
.tor-icon-allure :deep(svg) {
  display: inline;
}
/* THE STROKE LAW (fix-icon-consistency F1; the audit's measurements in
 * _work/icon-audit/measure.json): the vendored line glyphs are NOT one
 * weight — twelve ship WITHOUT `vector-effect: non-scaling-stroke`
 * (their authored 1.5 units scale with the box: 0.75px at 12, 1.0px at
 * 16), four of those bake `stroke-opacity: .7` and the alert ring `.56`
 * (Allure's own "secondary" decoration), and help / info / minus /
 * x-circle ship no stroke-width at all. Beside the solid 1.5px rest of
 * the set they read greyed-out — the inconsistency the owner saw (the
 * rail's Dashboards beside Runs and Cases). A CSS declaration beats a
 * presentation attribute, so ONE rule makes every line glyph draw the
 * house stroke at every rung: 1.5 CSS px (non-scaling), full opacity.
 * A muted look is a COLOR decision (`--color-icon-muted` on the text),
 * never a property baked into the SVG.
 *
 * The selector reaches the drawn shapes only — the direct children of
 * the svg or of its `<g clip-path>` wrapper — and deliberately NOT the
 * path inside `<clipPath>` (the clip geometry is not a stroke target).
 * The fill exempts (ALLURE_FILL) carry the `-fill` class and never
 * match. */
.tor-icon-allure-line :deep(:is(svg, g) > :is(path, circle, ellipse, line, rect, polyline, polygon)) {
  vector-effect: non-scaling-stroke;
  stroke-width: 1.5;
  stroke-opacity: 1;
}
.tor-icon-missing {
  display: inline-block;
  width: 1em;
  color: var(--color-icon-muted);
}
</style>
