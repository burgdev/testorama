<script setup lang="ts">
/**
 * TorIcon: one icon per concept (DESIGN.md iconography — "Primary:
 * allureIcons; Fallback: Lucide for concepts allureIcons lacks").
 *
 * The registry maps every concept name to EITHER an allureIcons id
 * (rendered through the package's own SvgIcon via PreactIsland —
 * allure-parity law: Allure's exact icons, never hand-rolled
 * approximations) or a Lucide component for the concepts the ~85-icon
 * allure set has no glyph for. Every entry below lists which side of
 * that split it is on, so the next icon decision has a precedent next
 * to it. One icon per concept: if a concept is here, views use THIS
 * name — never a unicode glyph, never a direct Lucide import (the
 * registry indirection keeps every icon decision in this one file).
 *
 * What differs from raw SvgIcon and why: TorIcon pins the pixel size
 * through an inline style (our type/density scale uses 10–20px steps;
 * SvgIcon's named sizes are 12/16/20/24/32) and hides the island
 * wrapper from layout (display: contents) so the SVG is the flex item,
 * exactly like the Lucide path before it.
 */
import { computed, type Component } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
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
  Activity,
  ChevronsLeft,
  ChevronsRight,
  Download,
  Gauge,
  Terminal,
  TextWrap,
  BellOff,
  Milestone,
  GitCompareArrows,
  Grid3x3,
  Boxes,
} from 'lucide-vue-next'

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
  dot: allureIcons.lineShapesDotCircle,
  refresh: allureIcons.lineArrowsRefreshCcw1,
  alert: allureIcons.lineAlertsAlertCircle,
  regressed: allureIcons.lineAlertsRegressed,
  help: allureIcons.lineGeneralHelpCircle,
  eye: allureIcons.lineGeneralEye,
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
  github: allureIcons.github,
  gitlab: allureIcons.gitlab,
}

/**
 * Lucide fallback side: concepts with NO allureIcons glyph. Verified
 * against the 3.22.1 set: no plain download (only download-CLOUD), no
 * chevron-LEFT (down/right/up only), no kebab/ellipsis, no trash, no
 * pencil, no star, no tag, no filter, no users, no pin, no lock, no
 * activity pulse, no double-chevron left/right, no text-wrap. Pairs
 * that must stay one visual language within a surface (grid vs rows,
 * star vs star-off, pin vs pin-off) stay Lucide as a unit.
 */
const LUCIDE: Record<string, Component> = {
  radio: Radio,
  shield: ShieldCheck,
  download: Download,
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
  activity: Activity,
  'chevrons-left': ChevronsLeft,
  'chevrons-right': ChevronsRight,
  'bell-off': BellOff,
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
}

const REGISTRY: Record<string, Component | string> = { ...ALLURE, ...LUCIDE }

/** viewBox REPAIR (fix-nav-selectors, the measured icon-grid defect): a
 * few icons in the vendored set ship NO viewBox on their svg wrapper
 * (line-files-folder, line-files-file-2, line-alerts-alert-circle,
 * line-general-eye — verified against the package bundle): without one,
 * a `width: 13px` svg draws in RAW coordinate units, so only the
 * top-left 13×13 of a 24-grid path survives — the folder was literally
 * clipped at every size we render it (the owner's "the Project Icon
 * does not look good"). SvgIcon spreads our props onto the svg AFTER
 * its defaults, so a patch here wins; the drawings all live on the
 * standard 24 grid. Remove an entry only after re-checking the bundle
 * (grep the icon id in dist/*.js for `viewBox:`). */
const ALLURE_VIEWBOX_PATCH: Record<string, string> = {
  [allureIcons.lineFilesFolder]: '0 0 24 24',
  [allureIcons.lineFilesFile2]: '0 0 24 24',
  [allureIcons.lineAlertsAlertCircle]: '0 0 24 24',
  [allureIcons.lineGeneralEye]: '0 0 24 24',
}

const props = withDefaults(defineProps<{ name: string; size?: number }>(), { size: 16 })

const entry = computed(() => REGISTRY[props.name])
const isAllure = computed(() => typeof entry.value === 'string')

/** SvgIcon island props: the svg is sized by inline style (pixel-perfect
 * for every step of our density scale; SvgIcon's own named sizes are
 * 12/16/20/24/32 only) and flexes like the Lucide path always did. */
const islandProps = computed(() => ({
  id: entry.value as string,
  viewBox: ALLURE_VIEWBOX_PATCH[entry.value as string],
  style: { width: `${props.size}px`, height: `${props.size}px`, flex: 'none' },
  'aria-hidden': 'true',
}))
</script>

<template>
  <PreactIsland
    v-if="isAllure"
    class="tor-icon-allure"
    :comp="SvgIcon"
    :island-props="islandProps"
  />
  <component
    :is="entry"
    v-else-if="entry"
    :size="size"
    :stroke-width="1.5"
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
.tor-icon-missing {
  display: inline-block;
  width: 1em;
  color: var(--color-icon-muted);
}
</style>
