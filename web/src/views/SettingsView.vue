<script setup lang="ts">
/**
 * Settings — the scope + topic IA (add-settings-inheritance-ux W1, as
 * openspec simplify-settings-sections re-cut it): a SCOPE switch (Project,
 * then Global, in the URL) and, at each, the sections that scope can
 * change and no other, in one fixed order (R1, R2). The list asks the
 * scope and nothing else: who may write a field is decided inside the
 * forms, and the server's answer is final. A section is named by what it
 * holds (R3). "My account" (preferences, tokens, sessions, notifications)
 * is Preferences'.
 *
 * URL: ?scope=global|project + ?project= + ?section=. The address rule is
 * lib/settingsAddress.ts: the section wins over its scope, the retired
 * forms (?tab=, the Space scope, the old section keys) open what holds
 * their content today, and the address is put right by a replace, on every
 * arrival. The project stays in the address at Global (N4).
 *
 * The inheritance seam: global → space → project (explicit beats
 * inherited at every level). Inheritable rows state their source and
 * effective value through InheritableSetting; this view only picks
 * WHICH plane a pane edits.
 *
 * NOTHING IS SAID BEFORE IT IS READ (openspec fix-loading-states, R1):
 * until the project list has answered, its select and the guidance under
 * it say nothing of what it holds ("No projects yet"): a placeholder
 * stands where the section goes, and a first read that failed shows the
 * error state with Retry there.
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
 *
 * THE STRIP (openspec simplify-settings-sections, R9): below 1024 the
 * section list is ONE line that scrolls sideways and never wraps; an edge
 * fades only while more entries lie behind it (useScrollFades), and the open
 * section's entry stands whole, clear of the fade, on arrival, after a pick
 * and after a scope switch (useStripReveal, the report's strip's own). The
 * entries stay navigation: buttons inside this nav, the open one
 * aria-current, never the tab role.
 */
import { computed, nextTick, onMounted, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useShellProject } from '@/lib/shellProject'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { BUILD_SHA, BUILD_TS } from '@/generated/buildInfo'
import { useProjectsStore } from '@/stores/projects'
import { usePageNamesStore } from '@/stores/pageNames'
import { useScrollFades } from '@/composables/useScrollFades'
import { useStripReveal } from '@/composables/useStripReveal'
import ScopeEmptyState from '@/components/settings/ScopeEmptyState.vue'
import { radioKeyNav } from '@/components/settings/rovingRadio'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { resolveSettingsAddress, type SettingsScope, type SettingsSection } from '@/lib/settingsAddress'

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

// widen the generated literals (string, not '' / 'dev'): the committed
// buildInfo default is the falsy literal '' and the truthy branch would
// narrow to never — the generator stamps arbitrary strings at build time
const buildSha: string = BUILD_SHA
const buildTs: string = BUILD_TS

/** the scope switcher's radio order (visual + keyboard share it) */
const SCOPE_OPTIONS: SettingsScope[] = ['project', 'global']
const SCOPE_LABEL: Record<SettingsScope, string> = {
  project: 'Project',
  global: 'Global',
}

/** THE LIST (R1): each section with the scopes that can change it, in the
 *  one order it has at either. The page view's set of known sections
 *  (lib/analytics.ts) and the docs shots' key rule read it here */
const TOPICS: SettingsSection[] = [
  { key: 'general', label: 'General', scopes: ['project'] },
  { key: 'spaces', label: 'Spaces', scopes: ['global'] },
  { key: 'virtual-projects', label: 'Virtual projects', scopes: ['global'] },
  { key: 'reports', label: 'Reports', scopes: ['project'] },
  { key: 'filters', label: 'Filter groups', scopes: ['project'] },
  { key: 'labels', label: 'Labels and properties', scopes: ['project', 'global'] },
  { key: 'defects', label: 'Defect verification', scopes: ['project', 'global'] },
  // add-policy-picker D8: the policy that names detector types (the
  // authoring loop's missing half); a topic of its own, never a
  // sub-anchor of JS detectors (the policy names built-in windows too)
  { key: 'detection-policy', label: 'Detection policy', scopes: ['project'] },
  // every detector route hangs off a project: org and space detectors are
  // listed and edited through any project they apply to
  { key: 'detectors', label: 'JS detectors', scopes: ['project'] },
  { key: 'requirements', label: 'Requirement sources', scopes: ['project', 'global'] },
  { key: 'milestones', label: 'Milestone sources', scopes: ['project', 'global'] },
  { key: 'links', label: 'Link types', scopes: ['global'] },
  { key: 'variables', label: 'Template variables', scopes: ['global'] },
  { key: 'server', label: 'Server', scopes: ['global'] },
]

const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()

// ── what the address opens (derived from the URL: back/forward stays
//    honest, and the first frame already shows the resolved page) ─────

const address = computed(() => resolveSettingsAddress(route.query, TOPICS))
const scopeKind = computed<SettingsScope>(() => ('scope' in address.value ? address.value.scope : 'project'))
const section = computed<string>(() => ('section' in address.value ? address.value.section : 'general'))
/** the sections the scope can change */
const sections = computed(() => TOPICS.filter((s) => s.scopes.includes(scopeKind.value)))

// ── the strip (R9): the section list's fade and its reveal ─────────────

const navEl = ref<HTMLElement | null>(null)
const fade = useScrollFades(navEl)
/** the open entry, brought into view on arrival, after a pick (the
 *  section) and after a scope switch (the list); the strip alone moves */
useStripReveal(
  navEl,
  () => navEl.value?.querySelector<HTMLElement>('[aria-current="page"]') ?? null,
  [() => section.value, () => sections.value.map((s) => s.key).join(' ')],
)

// THE ADDRESS IS PUT RIGHT (N5): without a history entry, on the first
// arrival and on every later one. In setup, ahead of any read: a ?tab=
// link never waits on the API
watch(
  address,
  (next) => {
    // a route that is leaving reads another page's query
    if (route.name !== 'settings') return
    // the personal sections LEFT Settings (add-settings-redesign)
    if ('preferences' in next) router.replace({ name: 'preferences', params: { section: next.preferences } })
    else if (next.replace) router.replace({ query: next.replace })
  },
  { immediate: true },
)

// the server's version is About's, a block of Server (N7)
const version = ref('')
let versionAsked = false
watch(
  () => section.value === 'server',
  async (open) => {
    if (!open || versionAsked) return
    versionAsked = true
    try {
      const st = await api<{ data?: { version?: string } }>('/api/v1/status')
      version.value = st.data?.version ?? ''
    } catch {
      /* status needs admin scope; hide silently */
    }
  },
  { immediate: true },
)

onMounted(() => {
  projects.load()
})

// a Settings page without ?project= edits the project the rail points at
// (refine-shell-and-tables R1); before the listing answers none is named,
// so no section reads a remembered project the listing may not hold
const shellProject = useShellProject()
const projectId = computed(() => {
  const p = route.query.project
  if (typeof p === 'string' && p) return p
  return projects.loaded ? shellProject.value : ''
})

/** the detection policy's focused row (?focus=<type>): read-only page
 *  state, never rewritten on a well-formed arrival */
const focusType = computed<string>(() => {
  const f = route.query.focus
  return typeof f === 'string' && isWellFormedType(f) ? f : ''
})

// the tab's title names the open section (openspec add-page-titles R7)
const pageNames = usePageNamesStore()
watchEffect(() => {
  pageNames.set('settings', TOPICS.find((s) => s.key === section.value)?.label)
})

// ── before the list answers (R1) ─────────────────────────────────────

/** what the select reads while its value is unset: "none" only of a
 *  list that was read */
const projectPlaceholder = computed(() => {
  if (projects.loaded) return 'No projects yet'
  return projects.errorCopy ? 'Projects unavailable' : 'Loading projects…'
})
/** the list the scope's target comes from is still unread: no section and
 *  no guidance can stand */
const targetUnread = computed(() => scopeKind.value === 'project' && !projectId.value && !projects.loaded)
/** that list's failed first read, as the error state's copy */
const targetFailure = computed(() => (targetUnread.value ? projects.errorCopy : null))
function retryTarget() {
  void projects.load(true)
}

// ── URL writers (nav clicks; the derived state above follows) ────────

/** one history entry: every switch and every pick is a PUSH, so Back walks
 *  the sections you visited instead of exiting Settings. THE PROJECT STAYS
 *  in the address at Global (N4): the one the address names, else, on the
 *  way out of Project, the one being edited */
function open(scope: SettingsScope, key: string, project?: string) {
  const q: Record<string, string> = { section: key, scope }
  const named = typeof route.query.project === 'string' ? route.query.project : ''
  const kept = project || named || (scopeKind.value === 'project' ? projectId.value : '')
  if (kept) q.project = kept
  router.push({ query: q })
}

function goSection(key: string) {
  open(scopeKind.value, key)
}

function switchProject(id: string | null) {
  if (id) open('project', section.value, id)
}

/** one scope pick from click OR keyboard (R7): the open section stays if
 *  the new scope has it, else the new scope's first opens */
function pickScope(kind: SettingsScope) {
  const offered = TOPICS.filter((s) => s.scopes.includes(kind))
  open(kind, (offered.find((s) => s.key === section.value) ?? offered[0]!).key)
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
      <!-- the LEFT settings navbar: the sections the scope can change (R2);
           the switch above says which scope, so no caption (R8). Below 1024
           it is the strip: one line, the fade at an edge that holds more -->
      <nav
        ref="navEl"
        class="settings-nav"
        aria-label="Settings sections"
        :data-scroll="fade"
      >
        <ul>
          <li
            v-for="s in sections"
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
        <!-- the one page without a form: a server without projects, at the
             project scope. Its action is a scope switch (R7, N10) -->
        <ScopeEmptyState
          v-else-if="scopeKind === 'project' && !projectId"
          title="No projects yet"
          body="Upload a first test run to create a project, or change the global settings."
          :action="{ label: 'Open global settings', query: { scope: 'global' } }"
          @navigate="pickScope('global')"
        />

        <!-- ── General: the project's repository, its export ─────── -->
        <template v-else-if="section === 'general'">
          <RepositoryForm
            :key="`repo-${projectId}`"
            :project="projectId"
          />
          <ExportImportCard
            :export-path="`/api/v1/projects/${encodeURIComponent(projectId)}/settings/export`"
            :import-path="`/api/v1/projects/${encodeURIComponent(projectId)}/settings/import`"
            :file-base="projectId"
            plane-label="Project"
          />
        </template>

        <!-- ── Spaces (global) ───────────────────────────────── -->
        <SpacesSection v-else-if="section === 'spaces'" />

        <!-- ── Virtual projects (global; add-space-scope) ────── -->
        <VirtualProjectsSection v-else-if="section === 'virtual-projects'" />

        <!-- ── Reports ───────────────────────────────────────── -->
        <template v-else-if="section === 'reports'">
          <ReportDefaultsForm
            :key="`rd-${projectId}`"
            :project="projectId"
          />
          <MetricsSettingsForm
            :key="`mx-${projectId}`"
            :project="projectId"
          />
        </template>

        <!-- ── Filter groups ─────────────────────────────────── -->
        <FilterGroupsEditor
          v-else-if="section === 'filters'"
          :key="`fg-${projectId}`"
          :project="projectId"
        />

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
          <!-- the version label is the one labels-domain key that lives
               ABOVE projects (projects override it) -->
          <CaseVersionLabelForm
            v-else
            key="cvl-global"
            scope="global"
          />
        </template>

        <!-- ── Defect verification ───────────────────────────── -->
        <template v-else-if="section === 'defects'">
          <ResolutionPolicyForm
            v-if="scopeKind === 'global'"
            key="rp-global"
            scope="global"
          />
          <ResolutionPolicyForm
            v-else
            :key="`rp-${projectId}`"
            scope="project"
            :project="projectId"
          />
        </template>

        <!-- ── Detection policy (add-policy-picker): the project's
             fingerprint_policy as a form, at the PROJECT plane only (D7) -->
        <DetectionPolicyForm
          v-else-if="section === 'detection-policy'"
          :key="`dp-${projectId}`"
          :project="projectId"
          :focus="focusType"
        />

        <!-- ── JS detectors (add-js-detector-runtime) ────────── -->
        <DetectorsSection
          v-else-if="section === 'detectors'"
          :key="`det-${projectId}`"
          :project="projectId"
        />

        <!-- ── Requirement sources ───────────────────────────── -->
        <template v-else-if="section === 'requirements'">
          <RequirementsSourcesSection
            v-if="scopeKind === 'project'"
            :key="`rq-${projectId}`"
            :project="projectId"
          />
          <GlobalRequirementsSources v-else />
        </template>

        <!-- ── Milestone sources (add-analytics-foundations §4): the
             source-rules editor (the requirement-sources pattern) + the
             auto-create setting at the project scope; the global base list
             at the global scope ──────────────────────────────── -->
        <template v-else-if="section === 'milestones'">
          <MilestoneSourcesCard
            v-if="scopeKind === 'project'"
            :key="`ms-${projectId}`"
            :project="projectId"
            scope="project"
          />
          <MilestoneSourcesCard
            v-else
            key="ms-global"
            project=""
            scope="global"
          />
        </template>

        <!-- ── Link types (global; add-defect-typed-links): the org-wide
             type registry every defect and case link groups by ─── -->
        <LinkTypesEditor v-else-if="section === 'links'" />

        <!-- ── Template variables (global) ───────────────────── -->
        <TemplateVarsEditor v-else-if="section === 'variables'" />

        <!-- ── Server: runtime settings, its export, About ───── -->
        <template v-else-if="section === 'server'">
          <GlobalSettingsSection />
          <ExportImportCard
            export-path="/api/v1/settings/export"
            import-path="/api/v1/settings/import"
            file-base="global"
            plane-label="Global"
          />
          <section
            class="about"
            aria-labelledby="about-h"
            data-testid="settings-about"
          >
            <TorPaneHeader
              id="about-h"
              :level="2"
              inset="none"
              title="About"
            />
            <dl>
              <dt>Product</dt>
              <dd>Testorama</dd>
              <template v-if="version">
                <dt>Server version</dt>
                <dd class="tor-mono">
                  {{ version }}
                </dd>
              </template>
              <!-- UI build stamp (add-test-strategy layer 4): compare against
                   the server version above — a stale UI stamp means the binary
                   embeds an old dist (stale-serving at a glance) -->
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
          </section>
        </template>
      </div>
    </div>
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

/* the left nav: the sections of the scope */
.settings-nav {
  position: sticky;
  top: var(--tor-space-4);
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-height: calc(100vh - 120px);
  overflow-y: auto;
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

/* About, Server's third block: the rule above it parts it from the two
   cards of settings */
.about {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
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
  /* THE STRIP (R9): one line that scrolls sideways and never wraps, its bar
   * hidden; the entries keep their own width. The strip clips what stands
   * above and below it, so each entry's 44 px stays whole inside it (the
   * coarse-pointer floor below) */
  .settings-nav {
    position: static;
    max-height: none;
    flex-direction: row;
    flex-wrap: nowrap;
    overflow-x: auto;
    scroll-padding-inline: var(--tor-space-6);
    scrollbar-width: none;
    gap: 2px;
  }
  .settings-nav::-webkit-scrollbar {
    display: none;
  }
  /* the overflow affordance: an edge fades only while more entries lie
   * behind it (useScrollFades keys data-scroll to the live position); the
   * mask's 24px is the reveal's FADE_PX, so the open entry stands clear */
  .settings-nav[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent 0, #fff 24px);
  }
  .settings-nav[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent 0, #fff 24px);
  }
  .settings-nav[data-scroll='middle'] {
    mask-image:
      linear-gradient(to right, transparent 0, #fff 24px),
      linear-gradient(to left, transparent 0, #fff 24px);
    mask-composite: intersect;
    -webkit-mask-composite: source-in;
  }
  .settings-nav ul {
    flex-direction: row;
    flex-wrap: nowrap;
    gap: var(--tor-space-1);
  }
  .nav-item {
    width: auto;
    flex-shrink: 0;
    white-space: nowrap;
  }
}
/* the phone tier: the which-one select takes its own full-width line (the
 * wrap pattern again — no dead column beside a 220px control) */
@media (max-width: 640px) {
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
