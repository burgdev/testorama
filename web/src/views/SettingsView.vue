<script setup lang="ts">
/**
 * Settings — the scope + topic IA (add-settings-inheritance-ux W1,
 * replacing the plane-grouped nav): a SCOPE selector (Global / a Space
 * / a Project, all in the URL) and ONE topic list that stays identical
 * at every scope — topics stop moving when you change plane. "My
 * account" (preferences, tokens, sessions, notifications) splits out:
 * it is yours alone and never scope-dependent. Placeholders are gone
 * (every nav entry is a live surface); topics without a surface at the
 * current scope render the ONE consistent empty state
 * (ScopeEmptyState), which teaches where the surface lives and can
 * switch you there.
 *
 * URL: ?scope=global|space|project + ?space=/?project= + ?section=.
 * Legacy: ?tab= (project|user|admin) and the old section keys
 * (runtime, integrations, members, gates, danger) redirect on mount.
 *
 * The inheritance seam: global → space → project (explicit beats
 * inherited at every level). Inheritable rows state their source and
 * effective value through InheritableSetting; this view only picks
 * WHICH plane a pane edits.
 *
 * NOTHING IS SAID BEFORE IT IS READ (openspec fix-loading-states, R1):
 * until the project list or the space list has answered, its select and
 * the guidance under it say nothing of what it holds ("No projects yet",
 * "No spaces visible"): a placeholder stands where the section goes, and
 * a first read that failed shows the error state with Retry there.
 *
 * THE ANATOMY (add-ui-page-anatomy task 4.F, design 1): the page name
 * on TorPageHeader (the h1; the scope sentence its one-line description,
 * the rest behind the "?" trigger), the scope switch under it, the
 * sub-nav and the topic column. Each topic's heading is a
 * TorPaneHeader level 2 rendered by the topic's own component (an h2 at
 * the pane rule, visibly above the row-group labels); its title row
 * carries no inset here (the rule below): the topics are cards, three
 * with a 16px inset of their own, and the heading's first glyph must
 * share the content's x in every one of them. The header owns the
 * space below it, so the page's own gap starts at the scope row.
 */
import { computed, nextTick, onMounted, ref, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { useShellProject } from '@/lib/shellProject'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { BUILD_SHA, BUILD_TS } from '@/generated/buildInfo'
import { useProjectsStore } from '@/stores/projects'
import { usePageNamesStore } from '@/stores/pageNames'
import ScopeEmptyState from '@/components/settings/ScopeEmptyState.vue'
import { radioKeyNav } from '@/components/settings/rovingRadio'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import { failureKind, loadFailureCopy } from '@/lib/errorText'

// section components (re-mounted by section + scope target)
import ReportDefaultsForm from '@/components/settings/ReportDefaultsForm.vue'
import MetricsSettingsForm from '@/components/settings/MetricsSettingsForm.vue'
import ResolutionPolicyForm from '@/components/settings/ResolutionPolicyForm.vue'
import LabelKindRegistry from '@/components/settings/LabelKindRegistry.vue'
import DetectorsSection from '@/components/detectors/DetectorsSection.vue'
import CaseVersionLabelForm from '@/components/settings/CaseVersionLabelForm.vue'
import PropertyTypeRegistry from '@/components/settings/PropertyTypeRegistry.vue'
import FilterGroupsEditor from '@/components/settings/FilterGroupsEditor.vue'
import RequirementsSourcesSection from '@/components/settings/RequirementsSourcesSection.vue'
import GlobalRequirementsSources from '@/components/settings/GlobalRequirementsSources.vue'
import MilestoneSourcesCard from '@/components/analytics/MilestoneSourcesCard.vue'
import GlobalSettingsSection from '@/components/settings/GlobalSettingsSection.vue'
import TemplateVarsEditor from '@/components/settings/TemplateVarsEditor.vue'
import LinkTypesEditor from '@/components/settings/LinkTypesEditor.vue'
import RepositoryForm from '@/components/settings/RepositoryForm.vue'
import ExportImportCard from '@/components/settings/ExportImportCard.vue'
import SpacesSection from '@/components/settings/SpacesSection.vue'
import VirtualProjectsSection from '@/components/settings/VirtualProjectsSection.vue'
import DetectionPolicyForm from '@/components/settings/DetectionPolicyForm.vue'
import { isWellFormedType } from '@/components/settings/detectionPolicy'
import type { SpaceRecord } from '@/api/types'

// widen the generated literals (string, not '' / 'dev'): the committed
// buildInfo default is the falsy literal '' and the truthy branch would
// narrow to never — the generator stamps arbitrary strings at build time
const buildSha: string = BUILD_SHA
const buildTs: string = BUILD_TS

type ScopeKind = 'global' | 'space' | 'project'

/** the scope switcher's radio order (visual + keyboard share it) */
const SCOPE_OPTIONS: ScopeKind[] = ['global', 'space', 'project']
const SCOPE_LABEL: Record<ScopeKind, string> = {
  global: 'Global',
  space: 'Space',
  project: 'Project',
}

interface SectionDef {
  key: string
  label: string
}

/** the topic list — IDENTICAL at every scope (the audit's P1 fix:
 *  navigation sorted by plane forced a plane hunt before every task) */
const TOPICS: SectionDef[] = [
  { key: 'general', label: 'General' },
  { key: 'defects', label: 'Defects' },
  { key: 'detectors', label: 'Detectors' },
  // add-policy-picker D8: the policy that names detector types (the
  // authoring loop's missing half); a topic of its own, never a
  // sub-anchor of Detectors (the policy names built-in windows too)
  { key: 'detection-policy', label: 'Detection policy' },
  { key: 'links', label: 'Links' },
  { key: 'labels', label: 'Labels and properties' },
  { key: 'filters', label: 'Filters' },
  { key: 'requirements', label: 'Requirements' },
  { key: 'milestones', label: 'Milestones' },
  { key: 'variables', label: 'Variables' },
  { key: 'spaces', label: 'Spaces' },
  { key: 'virtual-projects', label: 'Virtual projects' },
]

/** My account moved OUT (add-settings-redesign §4.1): preferences,
 *  tokens, sessions and notifications live at /preferences/<section>
 *  now — every legacy ?section= link redirects there in
 *  normalizeLegacyQuery (the personal home carries no scope) */
const MY_ACCOUNT: SectionDef[] = []

const ALL_SECTIONS = [...TOPICS, ...MY_ACCOUNT]
const sectionKeys = new Set(ALL_SECTIONS.map((s) => s.key))

/** legacy ?tab= plane links → section */
const TAB_SECTION: Record<string, string> = {
  project: 'general',
  user: 'preferences',
  admin: 'general',
}
/** retired section keys → their Preferences home (§4.3's first rung;
 *  the rest of the redirect table is R3's) */
const PREFERENCES_REDIRECT: Record<string, string> = {
  preferences: 'appearance',
  tokens: 'tokens',
  sessions: 'sessions',
  notifications: 'notifications',
}
/** retired section keys → their home (placeholders removed, Integrations
 *  renamed Variables, Runtime folded into General at global scope) */
const SECTION_REMAP: Record<string, string> = {
  runtime: 'general',
  integrations: 'variables',
  members: 'general',
  gates: 'general',
  danger: 'general',
}

const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()

// ── scope state (derived from the URL: back/forward stays honest) ────

const scopeKind = computed<ScopeKind>(() => {
  const s = route.query.scope
  if (s === 'global' || s === 'space') return s
  // legacy ?tab=admin renders global instantly (the URL redirect follows)
  if (route.query.tab === 'admin') return 'global'
  return 'project'
})

const spaces = ref<SpaceRecord[]>([])
/** the space list has answered (a refusal is an answer: none visible) */
const spacesRead = ref(false)
const spacesFailure = ref<unknown>(null)
const version = ref('')

/** the space picker list: admin-scoped today (P9: the read moves to
 *  project-read with the /resolved API); a refusal degrades the Space
 *  scope to its guidance state, never an error wall. A server or network
 *  failure is no answer: it is the error state's */
async function readSpaces() {
  spacesFailure.value = null
  try {
    const res = await api<{ data?: SpaceRecord[] }>('/api/v1/admin/spaces')
    spaces.value = res.data ?? []
    spacesRead.value = true
  } catch (err) {
    const kind = failureKind(err)
    if (kind === 'server' || kind === 'network') spacesFailure.value = err
    else spacesRead.value = true
  }
}

onMounted(async () => {
  // the legacy redirect is synchronous and FIRST: a ?tab= link must
  // never wait on the API calls below (review round: redirect timing)
  normalizeLegacyQuery()
  projects.load()
  await readSpaces()
  try {
    const st = await api<{ data?: { version?: string } }>('/api/v1/status')
    version.value = st.data?.version ?? ''
  } catch {
    /* status needs admin scope; hide silently */
  }
})

/** one-time redirect of legacy links (?tab=, retired ?section= keys) */
function normalizeLegacyQuery() {
  const q = route.query
  const tab = typeof q.tab === 'string' ? q.tab : ''
  const rawSection = typeof q.section === 'string' ? q.section : ''
  const rawScope = typeof q.scope === 'string' ? q.scope : ''
  const validScope = ['global', 'space', 'project'].includes(rawScope) ? rawScope : ''
  let scope = validScope
  if (tab === 'admin') scope = 'global'
  let section = SECTION_REMAP[rawSection] ?? rawSection
  // the personal sections LEFT Settings (add-settings-redesign): a
  // legacy link lands on its /preferences home — replace, no history
  const prefsTarget = PREFERENCES_REDIRECT[section]
  if (prefsTarget) {
    router.replace({ name: 'preferences', params: { section: prefsTarget } })
    return
  }
  // the tab fallback applies ONLY when no valid section rides the link
  // (review round: ?tab=project&section=labels kept labels, not general)
  if (!sectionKeys.has(section) && tab && TAB_SECTION[tab]) {
    const tabTarget = PREFERENCES_REDIRECT[TAB_SECTION[tab]]
    if (tabTarget) {
      router.replace({ name: 'preferences', params: { section: tabTarget } })
      return
    }
    section = TAB_SECTION[tab]
  }
  if (!sectionKeys.has(section)) section = ''
  // the detection policy's deep link names a row by TYPE (?focus=js:p.x,
  // a window, a plugin type); a malformed focus is junk and is dropped
  // from the URL by the same replace (add-policy-picker D8), so the
  // editor never sees it and no note is shown for it
  const rawFocus = typeof q.focus === 'string' ? q.focus : ''
  const junkFocus = section === 'detection-policy' && rawFocus !== '' && !isWellFormedType(rawFocus)
  const needsRedirect =
    Boolean(tab) ||
    (section !== '' && section !== rawSection) ||
    (scope !== rawScope) || // covers the tab=admin scope hop and junk scopes
    junkFocus
  if (!needsRedirect) return
  const next = new Map<string, string>()
  for (const [k, v] of Object.entries(q)) {
    if (v === undefined || v === '' || !isSafeQueryKey(k) || ['tab', 'section', 'scope'].includes(k)) continue
    if (junkFocus && k === 'focus') continue
    next.set(k, String(v))
  }
  if (scope) next.set('scope', scope)
  if (section) next.set('section', section)
  router.replace({ query: Object.fromEntries(next) })
}

// a Settings page without ?project= edits the project the rail points at
// (refine-shell-and-tables R1); before the listing answers none is named,
// so no section reads a remembered project the listing may not hold
const shellProject = useShellProject()
const projectId = computed(() => {
  const p = route.query.project
  if (typeof p === 'string' && p) return p
  return projects.loaded ? shellProject.value : ''
})

const spaceId = computed(() => {
  const s = route.query.space
  if (typeof s === 'string' && s) return s
  return spaces.value[0]?.id ?? ''
})

/** the detection policy's focused row (?focus=<type>): read-only page
 *  state, never rewritten on a well-formed arrival */
const focusType = computed<string>(() => {
  const f = route.query.focus
  return typeof f === 'string' && isWellFormedType(f) ? f : ''
})

const section = computed<string>(() => {
  const raw = typeof route.query.section === 'string' ? route.query.section : ''
  const s = SECTION_REMAP[raw] ?? raw
  if (sectionKeys.has(s)) return s
  // legacy ?tab= links render their home section instantly
  const tab = typeof route.query.tab === 'string' ? route.query.tab : ''
  const viaTab = tab ? TAB_SECTION[tab] : ''
  if (viaTab && sectionKeys.has(viaTab)) return viaTab
  return 'general'
})

// the tab's title names the open section (openspec add-page-titles R7)
const pageNames = usePageNamesStore()
watchEffect(() => {
  pageNames.set('settings', ALL_SECTIONS.find((s) => s.key === section.value)?.label)
})

// ── before the lists answer (R1) ─────────────────────────────────────

/** what the selects read while their value is unset: "none" only of a
 *  list that was read */
const projectPlaceholder = computed(() => {
  if (projects.loaded) return 'No projects yet'
  return projects.errorCopy ? 'Projects unavailable' : 'Loading projects…'
})
const spacePlaceholder = computed(() => {
  if (spacesRead.value) return 'No spaces visible'
  return spacesFailure.value ? 'Spaces unavailable' : 'Loading spaces…'
})
/** the list the scope's target comes from is still unread: no section and
 *  no guidance can stand */
const targetUnread = computed(() => {
  if (scopeKind.value === 'project') return !projectId.value && !projects.loaded
  return scopeKind.value === 'space' && !spaceId.value && !spacesRead.value
})
/** that list's failed first read, as the error state's copy */
const targetFailure = computed(() => {
  if (!targetUnread.value) return null
  if (scopeKind.value === 'project') return projects.errorCopy
  return spacesFailure.value ? loadFailureCopy(spacesFailure.value, 'Spaces unavailable') : null
})
function retryTarget() {
  if (scopeKind.value === 'project') void projects.load(true)
  else void readSpaces()
}

/** the topic-group caption: the current scope in one glance */
const scopeCaption = computed(() => {
  if (scopeKind.value === 'global') return 'Global'
  if (scopeKind.value === 'space') {
    const sp = spaces.value.find((x) => x.id === spaceId.value)
    return sp ? `Space · ${sp.name}` : 'Space'
  }
  const p = projects.items.find((x) => x.id === projectId.value)
  return p ? `Project · ${p.name || p.id}` : 'Project'
})

// ── URL writers (nav clicks; the derived state above follows) ────────

function baseQuery(): Record<string, string> {
  const q: Record<string, string> = { section: section.value }
  if (scopeKind.value === 'space' && spaceId.value) {
    q.scope = 'space'
    q.space = spaceId.value
  } else if (scopeKind.value === 'global') {
    q.scope = 'global'
  } else {
    q.scope = 'project'
  }
  if (scopeKind.value === 'project' && projectId.value) q.project = projectId.value
  return q
}

function goSection(key: string) {
  // PUSH, not replace: every section is a history entry — Back walks
  // the sections you visited instead of exiting Settings (review round)
  router.push({ query: { ...baseQuery(), section: key } })
}

function goScope(kind: ScopeKind, id?: string) {
  const q: Record<string, string> = { section: section.value, scope: kind }
  if (kind === 'space' && id) q.space = id
  if (kind === 'project' && id) q.project = id
  router.push({ query: q })
}

function switchProject(id: string | null) {
  if (id) goScope('project', id)
}

function switchSpace(id: string | null) {
  if (id) goScope('space', id)
}

/** one scope pick from click OR keyboard: the id args ride along */
function pickScope(kind: ScopeKind) {
  goScope(kind, kind === 'space' ? spaceId.value || undefined : kind === 'project' ? projectId.value || undefined : undefined)
}

const scopeRowEl = ref<HTMLElement | null>(null)

/** the WAI-ARIA radio keyboard on the scope switcher: arrows cycle,
 *  Home/End jump, selection follows focus (roving tabindex in the
 *  template: the checked scope is the tab stop) */
function onScopeKey(e: KeyboardEvent) {
  const next = radioKeyNav(
    e.key,
    SCOPE_OPTIONS.map((value) => ({ value })),
    scopeKind.value,
  )
  if (next === undefined || next === scopeKind.value) return
  e.preventDefault()
  pickScope(next)
  nextTick(() => scopeRowEl.value?.querySelector<HTMLButtonElement>(`[data-scope="${next}"]`)?.focus())
}

/** ScopeEmptyState actions land here: one router write, the section kept */
function onEmptyNavigate(query: Record<string, string>) {
  router.push({ query: { section: section.value, ...query } })
}
</script>

<template>
  <section class="settings">
    <TorPageHeader title="Settings">
      <template #description>
        A project uses its own value, then its space's, then the global one.
      </template>
    </TorPageHeader>

    <!-- the SCOPE SWITCHER: what these settings apply to -->
    <div
      ref="scopeRowEl"
      class="scoperow"
      role="radiogroup"
      aria-label="Settings scope"
      @keydown="onScopeKey"
    >
      <button
        v-for="opt in SCOPE_OPTIONS"
        :key="opt"
        type="button"
        role="radio"
        class="scopebtn tor-hit"
        :class="{ on: scopeKind === opt }"
        :aria-checked="scopeKind === opt"
        :tabindex="scopeKind === opt ? 0 : -1"
        :data-scope="opt"
        :data-testid="`settings-scope-${opt}`"
        @click="pickScope(opt)"
      >
        {{ SCOPE_LABEL[opt] }}
      </button>

      <NSelect
        v-if="scopeKind === 'space'"
        :value="spaceId || null"
        :options="spaces.map((s) => ({ label: s.name, value: s.id }))"
        :disabled="!spaces.length"
        :placeholder="spacePlaceholder"
        :aria-busy="!spacesRead && !spacesFailure"
        data-testid="settings-space-select"
        class="scopesel"
        aria-label="Space"
        @update:value="switchSpace"
      />
      <NSelect
        v-if="scopeKind === 'project'"
        :value="projectId || null"
        :options="projects.items.map((p) => ({ label: p.name || p.id, value: p.id }))"
        :disabled="!projects.items.length"
        :placeholder="projectPlaceholder"
        :aria-busy="!projects.loaded && !projects.errorCopy"
        data-testid="settings-project-select"
        class="scopesel"
        aria-label="Project"
        @update:value="switchProject"
      />
    </div>

    <div class="layout">
      <!-- the LEFT settings navbar: topics (same at every scope) + My account -->
      <nav
        class="settings-nav"
        aria-label="Settings sections"
      >
        <div class="nav-group">
          {{ scopeCaption }}
        </div>
        <ul>
          <li
            v-for="s in TOPICS"
            :key="s.key"
          >
            <button
              class="nav-item tor-ring-inset"
              type="button"
              :class="{ on: section === s.key }"
              :aria-current="section === s.key ? 'page' : undefined"
              :data-testid="`settings-nav-${s.key}`"
              @click="goSection(s.key)"
            >
              <span class="nav-item-label">{{ s.label }}</span>
            </button>
          </li>
        </ul>
        <div
          v-if="MY_ACCOUNT.length"
          class="nav-group"
        >
          My account
        </div>
        <ul v-if="MY_ACCOUNT.length">
          <li
            v-for="s in MY_ACCOUNT"
            :key="s.key"
          >
            <button
              class="nav-item tor-ring-inset"
              type="button"
              :class="{ on: section === s.key }"
              :aria-current="section === s.key ? 'page' : undefined"
              :data-testid="`settings-nav-${s.key}`"
              @click="goSection(s.key)"
            >
              <span class="nav-item-label">{{ s.label }}</span>
            </button>
          </li>
        </ul>
      </nav>

      <!-- the section pane -->
      <div class="settings-body">
        <!-- the scope's target is not read yet: its failed read, else a
             placeholder; never a word of what the list holds (R1) -->
        <TorErrorState
          v-if="targetFailure"
          :message="targetFailure.message"
          :guidance="targetFailure.guidance"
          :correlation-id="targetFailure.correlationId"
          @retry="retryTarget"
        />
        <TorSkeleton
          v-else-if="targetUnread"
          shape="lines"
        />
        <!-- scope targets missing: the honest guidance FIRST -->
        <ScopeEmptyState
          v-else-if="scopeKind === 'project' && !projectId"
          title="No projects yet"
          body="Upload a first test run to create a project, or change the global settings."
          :action="{ label: 'Open global settings', query: { scope: 'global' } }"
          @navigate="onEmptyNavigate"
        />
        <ScopeEmptyState
          v-else-if="scopeKind === 'space' && !spaceId"
          title="No space selected"
          body="Spaces need an admin key to list, or none exist yet. Create one from global settings."
          :action="{ label: 'Manage spaces at the global scope', query: { scope: 'global', section: 'spaces' } }"
          @navigate="onEmptyNavigate"
        />

        <!-- ── General ───────────────────────────────────────── -->
        <template v-else-if="section === 'general'">
          <template v-if="scopeKind === 'global'">
            <GlobalSettingsSection />
            <ExportImportCard
              export-path="/api/v1/settings/export"
              import-path="/api/v1/settings/import"
              file-base="global"
              plane-label="Global"
            />
          </template>
          <ScopeEmptyState
            v-else-if="scopeKind === 'space'"
            title="No space-level general settings yet"
            body="Spaces don't have their own general settings yet. Projects inherit from the global settings."
            :action="{ label: 'Open global settings', query: { scope: 'global', section: 'general' } }"
            @navigate="onEmptyNavigate"
          />
          <template v-else>
            <ReportDefaultsForm
              :key="`rd-${projectId}`"
              :project="projectId"
            />
            <MetricsSettingsForm
              :key="`mx-${projectId}`"
              :project="projectId"
            />
            <ExportImportCard
              :export-path="`/api/v1/projects/${encodeURIComponent(projectId)}/settings/export`"
              :import-path="`/api/v1/projects/${encodeURIComponent(projectId)}/settings/import`"
              :file-base="projectId"
              plane-label="Project"
            />
          </template>
        </template>

        <!-- ── Defects ─────────────────────────────────────── -->
        <template v-else-if="section === 'defects'">
          <ResolutionPolicyForm
            v-if="scopeKind === 'global'"
            key="rp-global"
            scope="global"
          />
          <ResolutionPolicyForm
            v-else-if="scopeKind === 'project'"
            :key="`rp-${projectId}`"
            scope="project"
            :project="projectId"
          />
          <ScopeEmptyState
            v-else
            title="No space-level defect policies yet"
            body="Defect verification resolves global to project to the defect itself; spaces have no policies of their own yet."
            :action="{ label: 'Open a project', query: { scope: 'project', section: 'defects' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Detectors (add-js-detector-runtime): the JS detector authoring
             surface. Every route hangs off a project (the vantage): org and
             space detectors are reached through any project they apply to,
             so the topic is live at the project scope only ──────── -->
        <template v-else-if="section === 'detectors'">
          <DetectorsSection
            v-if="scopeKind === 'project' && projectId"
            :key="`det-${projectId}`"
            :project="projectId"
          />
          <ScopeEmptyState
            v-else
            title="Detectors are written from a project"
            body="Org and space detectors have no page of their own: they are listed and edited through any project they apply to."
            :action="{ label: 'Open a project', query: { scope: 'project', section: 'detectors' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Detection policy (add-policy-picker): the project's
             fingerprint_policy as a form. The editor ships at the PROJECT
             plane only (D7): the instance plane rejects every js:* and is
             written today only through the generic instance editor; no
             web client exists for the space or org settings endpoints.
             Both say so through the ONE empty state ──────────── -->
        <template v-else-if="section === 'detection-policy'">
          <DetectionPolicyForm
            v-if="scopeKind === 'project' && projectId"
            :key="`dp-${projectId}`"
            :project="projectId"
            :focus="focusType"
          />
          <ScopeEmptyState
            v-else-if="scopeKind === 'global'"
            title="The detection policy is edited per project"
            body="The server-wide policy is an operator setting (the triage.fingerprint row under General on this scope). It never names JS detectors. Projects inherit it; set a project's policy to override."
            :action="{ label: 'Open a project', query: { scope: 'project', section: 'detection-policy' } }"
            @navigate="onEmptyNavigate"
          />
          <ScopeEmptyState
            v-else
            title="No space-level detection policy editor yet"
            body="A space can carry a detection policy through the admin API, but this screen does not edit it yet. Projects in the space inherit it."
            :action="{ label: 'Open a project', query: { scope: 'project', section: 'detection-policy' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Links (add-defect-typed-links): the org-wide type
             registry every defect and case link groups by. At the
             project scope the topic opens with the project's own
             Repository section (add-project-git-link, design §6.1)
             ahead of the standing guidance. ─────── -->
        <template v-else-if="section === 'links'">
          <LinkTypesEditor v-if="scopeKind === 'global'" />
          <template v-else-if="scopeKind === 'project' && projectId">
            <RepositoryForm
              :key="`repo-${projectId}`"
              :project="projectId"
            />
            <ScopeEmptyState
              title="Link types are org-wide"
              body="Every project's defects and cases share one link-type registry; there are no per-project overrides yet."
              :action="{ label: 'Manage link types at the global scope', query: { scope: 'global', section: 'links' } }"
              @navigate="onEmptyNavigate"
            />
          </template>
          <ScopeEmptyState
            v-else
            title="Link types are org-wide"
            body="Every project's defects and cases share one link-type registry; there are no per-project overrides yet."
            :action="{ label: 'Manage link types at the global scope', query: { scope: 'global', section: 'links' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Labels and properties ─────────────────────────── -->
        <template v-else-if="section === 'labels'">
          <template v-if="scopeKind === 'project'">
            <!-- the case version label (add-case-descriptions-versions):
                 which key tags case revisions; project > global -->
            <CaseVersionLabelForm
              :key="`cvl-${projectId}`"
              scope="project"
              :project="projectId"
            />
            <LabelKindRegistry
              :key="`lk-${projectId}`"
              :project="projectId"
            />
            <!-- value types (add-analytics-foundations §4): the typed
                 dimension registry — inferred types + confidence + the
                 confirm override + the derived-group regex editor -->
            <PropertyTypeRegistry
              :key="`pt-${projectId}`"
              :project="projectId"
            />
          </template>
          <template v-else-if="scopeKind === 'global'">
            <!-- the version label is the one labels-domain key that
                 lives ABOVE projects (projects override it) -->
            <CaseVersionLabelForm
              key="cvl-global"
              scope="global"
            />
            <ScopeEmptyState
              title="The kind registry lives at the project scope"
              body="Which label kinds exist and where each is offered is defined per project; the case version label above is the one labels-domain key every project inherits until it overrides it."
              :action="{ label: 'Open a project', query: { scope: 'project', section: 'labels' } }"
              @navigate="onEmptyNavigate"
            />
          </template>
          <ScopeEmptyState
            v-else
            title="No space-level label settings"
            body="Label kinds and the case version label stack global to project only; the space plane carries no label settings."
            :action="{ label: 'Open global label settings', query: { scope: 'global', section: 'labels' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Filters ───────────────────────────────────────── -->
        <template v-else-if="section === 'filters'">
          <FilterGroupsEditor
            v-if="scopeKind === 'project'"
            :key="`fg-${projectId}`"
            :project="projectId"
          />
          <ScopeEmptyState
            v-else
            title="Filter groups live at the project scope"
            body="Saved filter groups belong to one project; every project curates its own."
            :action="{ label: 'Open a project', query: { scope: 'project', section: 'filters' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Requirements ──────────────────────────────────── -->
        <template v-else-if="section === 'requirements'">
          <RequirementsSourcesSection
            v-if="scopeKind === 'project'"
            :key="`rq-${projectId}`"
            :project="projectId"
          />
          <GlobalRequirementsSources v-else-if="scopeKind === 'global'" />
          <ScopeEmptyState
            v-else
            title="No space-level sources yet"
            body="Spaces don't have their own source lists yet. The base list is global and projects add their own."
            :action="{ label: 'Open global sources', query: { scope: 'global', section: 'requirements' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Milestones (add-analytics-foundations §4): the source-rules
             editor (the requirement-sources pattern) + the auto-create
             setting at the project scope; the global base list at the
             global scope ─────────────────────────────────────── -->
        <template v-else-if="section === 'milestones'">
          <MilestoneSourcesCard
            v-if="scopeKind === 'project' && projectId"
            :key="`ms-${projectId}`"
            :project="projectId"
            scope="project"
          />
          <MilestoneSourcesCard
            v-else-if="scopeKind === 'global'"
            key="ms-global"
            project=""
            scope="global"
          />
          <ScopeEmptyState
            v-else
            title="No space-level milestone sources yet"
            body="Milestone source rules stack global to project only; the space plane carries no milestone settings."
            :action="{ label: 'Open a project', query: { scope: 'project', section: 'milestones' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Variables ─────────────────────────────────────── -->
        <template v-else-if="section === 'variables'">
          <TemplateVarsEditor v-if="scopeKind === 'global'" />
          <ScopeEmptyState
            v-else
            title="Variables are deployment-wide"
            body="{var.*} template variables are set once for the whole server; every project reads the same list."
            :action="{ label: 'Open global variables', query: { scope: 'global', section: 'variables' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Spaces ────────────────────────────────────────── -->
        <template v-else-if="section === 'spaces'">
          <SpacesSection v-if="scopeKind === 'global'" />
          <ScopeEmptyState
            v-else
            title="Spaces are managed at the global scope"
            body="Creating, renaming, and assigning projects to spaces is an admin task on the global plane."
            :action="{ label: 'Manage spaces at the global scope', query: { scope: 'global', section: 'spaces' } }"
            @navigate="onEmptyNavigate"
          />
        </template>

        <!-- ── Virtual projects (add-space-scope: space-bound views) ── -->
        <template v-else-if="section === 'virtual-projects'">
          <VirtualProjectsSection v-if="scopeKind === 'global'" />
          <ScopeEmptyState
            v-else
            title="Virtual projects are managed at the global scope"
            body="A virtual project is an instance-level combined view; its members are picked from one space on the global plane."
            :action="{ label: 'Manage virtual projects at the global scope', query: { scope: 'global', section: 'virtual-projects' } }"
            @navigate="onEmptyNavigate"
          />
        </template>
      </div>
    </div>

    <footer class="about">
      <dl>
        <dt>Product</dt>
        <dd>Testorama</dd>
        <template v-if="version">
          <dt>Server version</dt>
          <dd class="tor-mono">
            {{ version }}
          </dd>
        </template>
        <!-- UI build stamp (add-test-strategy layer 4): compare against the
             server version above — a stale UI stamp means the binary embeds
             an old dist (stale-serving at a glance) -->
        <dt>UI build</dt>
        <dd
          class="tor-mono"
          data-testid="about-ui-build"
        >
          {{ buildSha }}<template v-if="buildTs">
            · built {{ buildTs.replace('T', ' ').replace('Z', ' UTC') }}
          </template>
        </dd>
        <dt>API</dt>
        <dd>
          <a
            class="tor-hit"
            href="/api/v1/health"
            target="_blank"
            rel="noopener noreferrer"
          >/api/v1/health</a>
        </dd>
      </dl>
    </footer>
  </section>
</template>

<script lang="ts">
export default { name: 'SettingsView' }
</script>

<style scoped>
.settings {
  display: flex;
  flex-direction: column;
  /* the page header owns the space below it (TorPageHeader's own
     margin-block-end); the rows under the scope row keep their gap */
  gap: 0;
  max-width: 1080px;
}

/* the scope switcher: segmented control + the which-one select */
.scoperow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
/* the which-one select: the desktop width, CAPPED so no raw width can
 * push past the column (fix-mobile-prefs-settings: the inline 220px
 * left dead space at 390 — and any future pane narrowing overflows) */
.scopesel {
  width: 220px;
  max-width: 100%;
}
.scopebtn {
  padding: 5px 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out),
    border-color var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.scopebtn + .scopebtn {
  margin-left: -1px; /* shared borders: one segmented strip */
}
.scopebtn:hover:not(.on) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.scopebtn.on {
  background: var(--color-nav-item-bg-active);
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.scopebtn:focus-visible {
  
  
  z-index: 1;
}

.layout {
  display: grid;
  grid-template-columns: 220px 1fr;
  gap: var(--tor-space-6);
  align-items: start;
  margin-top: var(--tor-space-4);
}

/* THE TOPIC HEADS (TorPaneHeader level 2, rendered by each topic
   component) carry `inset="none"`: a topic is a card, three of them with
   a 16px inset of their own, so the head is neither hung nor padded, the
   h2's first glyph and the rows below share one x in every topic, and
   the heading sits where the hand h2 did. The primitive's own prop since
   the anatomy's closeout (task 5); until then this file zeroed the title
   row through :deep */

/* the left nav: the scope caption + topics, then My account */
.settings-nav {
  position: sticky;
  top: var(--tor-space-4);
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-height: calc(100vh - 120px);
  overflow-y: auto;
}
.nav-group {
  display: flex;
  align-items: baseline;
  gap: 6px;
  padding: var(--tor-space-3) 10px 4px;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.settings-nav ul {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  padding: 6px 10px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  cursor: pointer;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.nav-item:hover {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}
.nav-item.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}

.settings-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  min-width: 0;
}

.about {
  border-top: 1px solid var(--color-border-subtle);
  margin-top: var(--tor-space-4);
  padding-top: var(--tor-space-4);
}
.about dl {
  margin: 0;
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 4px var(--tor-space-4);
  font-size: var(--tor-text-sm);
}
.about dt {
  color: var(--color-text-muted);
}
.about dd {
  margin: 0;
}
/* the health endpoint link (audit S-C5): inline-block so the
 * coarse-pointer floor sizes its box — a bare inline link in the dd
 * stays 18px tall; the nowrap code span makes the flow identical at
 * fine pointers */
.about dd a {
  display: inline-block;
}
/* the tier line (Block 0 R1, lib/viewport.ts) — was 860px */
@media (max-width: 1023px) {
  .layout {
    grid-template-columns: 1fr;
  }
  .settings-nav {
    position: static;
    max-height: none;
    flex-direction: row;
    flex-wrap: wrap;
    gap: 2px;
  }
  .nav-group {
    width: 100%;
  }
  /* the topic list becomes content-sized chips (fix-mobile-prefs-
   * settings: the ul stayed a COLUMN + .nav-item's width:100% stacked
   * all ten topics full-width — a ten-row wall of scroll between the
   * scope row and the pane at every compact width) */
  .settings-nav ul {
    flex-direction: row;
    flex-wrap: wrap;
    gap: var(--tor-space-1);
  }
  .nav-item {
    width: auto;
  }
}
/* the phone tier: the rail becomes the horizontal scroller the
 * sibling PreferencesView ratified (its cited @media block) — one row
 * of nowrap topics scrolling sideways above the pane; the scope
 * caption hides like the prefs rail's eyebrows (the scope pills in
 * the row above already say which plane is active) */
@media (max-width: 640px) {
  .settings-nav {
    flex-wrap: nowrap;
    overflow-x: auto;
  }
  .nav-group {
    display: none;
  }
  .settings-nav ul {
    flex-wrap: nowrap;
  }
  .nav-item {
    flex-shrink: 0;
    white-space: nowrap;
  }
  /* the which-one select takes its own full-width line (the wrap
   * pattern again — no dead column beside a 220px control) */
  .scopesel {
    flex-basis: 100%;
  }
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the sections are tabs: the box is the floor */
  .nav-item {
    min-height: 44px;
  }
}
</style>
