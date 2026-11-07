<script setup lang="ts">
/**
 * TorIcon: one icon per concept (DESIGN.md iconography).
 * Primary source is allureIcons from @allurereport/web-components;
 * that package (3.22.x) does not yet ship its icon set as importable
 * SVGs, so the wrapper maps to Lucide (the documented fallback) today.
 * The registry indirection keeps every icon decision in one file: when
 * allureIcons become importable, entries move here without touching views.
 */
import { computed, type Component } from 'vue'
import {
  ListChecks,
  Radio,
  ShieldCheck,
  Check,
  FileText,
  Settings,
  Sun,
  Moon,
  Monitor,
  Search,
  X,
  ChevronDown,
  ChevronRight,
  Download,
  Save,
  Star,
  StarOff,
  Trash2,
  Pencil,
  ExternalLink,
  Pause,
  Play,
  Layers,
  ArrowLeft,
  CircleDot,
  RefreshCw,
  TriangleAlert,
  CircleHelp,
  Eye,
  Image as ImageIcon,
  BellOff,
  FolderOpen,
  User,
  Gauge,
  ChartColumn,
  Terminal,
  Plus,
  ArrowUpDown,
  ArrowUp,
  ArrowDown,
  Maximize,
  Minimize,
  GripVertical,
  EllipsisVertical,
  ChevronLeft,
  ChevronUp,
  Tag,
  Link2,
  Plug,
  LayoutGrid,
  Rows3,
  Database,
  Copy,
  Users,
  House,
  Pin,
  PinOff,
  Lock,
  Clock3,
  Funnel,
  ChartPie,
  Activity,
  ChevronsLeft,
  ChevronsRight,
} from 'lucide-vue-next'

const REGISTRY: Record<string, Component> = {
  list: ListChecks,
  radio: Radio,
  shield: ShieldCheck,
  check: Check,
  file: FileText,
  settings: Settings,
  sun: Sun,
  moon: Moon,
  monitor: Monitor,
  search: Search,
  x: X,
  'chevron-down': ChevronDown,
  'chevron-right': ChevronRight,
  download: Download,
  save: Save,
  star: Star,
  'star-off': StarOff,
  trash: Trash2,
  pencil: Pencil,
  external: ExternalLink,
  pause: Pause,
  play: Play,
  layers: Layers,
  back: ArrowLeft,
  dot: CircleDot,
  refresh: RefreshCw,
  alert: TriangleAlert,
  help: CircleHelp,
  eye: Eye,
  image: ImageIcon,
  'bell-off': BellOff,
  projects: FolderOpen,
  charts: ChartColumn,
  user: User,
  gauge: Gauge,
  terminal: Terminal,
  plus: Plus,
  sort: ArrowUpDown,
  'sort-up': ArrowUp,
  'sort-down': ArrowDown,
  fullscreen: Maximize,
  'exit-fullscreen': Minimize,
  grip: GripVertical,
  more: EllipsisVertical,
  'chevron-left': ChevronLeft,
  'chevron-up': ChevronUp,
  tag: Tag,
  link: Link2,
  plug: Plug,
  grid: LayoutGrid,
  rows: Rows3,
  database: Database,
  copy: Copy,
  users: Users,
  home: House,
  pin: Pin,
  'pin-off': PinOff,
  lock: Lock,
  clock: Clock3,
  filter: Funnel,
  pie: ChartPie,
  activity: Activity,
  'chevrons-left': ChevronsLeft,
  'chevrons-right': ChevronsRight,
}

const props = withDefaults(defineProps<{ name: string; size?: number }>(), { size: 16 })

const icon = computed(() => REGISTRY[props.name])
</script>

<template>
  <component
    :is="icon"
    v-if="icon"
    :size="size"
    :stroke-width="1.75"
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
.tor-icon-missing {
  display: inline-block;
  width: 1em;
  color: var(--color-icon-muted);
}
</style>
