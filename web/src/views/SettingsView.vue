<script setup lang="ts">
/**
 * Settings — the GitHub/GitLab-model IA (add-settings-ux P2): a LEFT
 * settings navbar with section headings, grouped by PLANE (the list is
 * data: global > space > project > user — a future space
 * group slots into PLANES without redesign), and one section pane at a
 * time (?section= deep-links; the old ?tab= redirects).
 *
 * Designed for growth: headings ship now (Notifications, Gates, Members,
 * Danger zone) as honest placeholders — every section that HAS a surface
 * is live; placeholders name their milestone and link nothing.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { BUILD_SHA, BUILD_TS } from '@/generated/buildInfo'
import { useProjectsStore } from '@/stores/projects'
import { useTheme } from '@/composables/useTheme'
import TorIcon from '@/components/TorIcon.vue'

// section components (the M1 surfaces, re-mounted by section)
import ProjectDefaults from '@/components/settings/ProjectDefaults.vue'
import ReportDefaultsForm from '@/components/settings/ReportDefaultsForm.vue'
import MetricsSettingsForm from '@/components/settings/MetricsSettingsForm.vue'
import LabelKindRegistry from '@/components/settings/LabelKindRegistry.vue'
import FilterGroupsEditor from '@/components/settings/FilterGroupsEditor.vue'
import RequirementsSourcesSection from '@/components/settings/RequirementsSourcesSection.vue'
import UserPlane from '@/components/settings/UserPlane.vue'
import MyTokens from '@/components/settings/MyTokens.vue'
import GlobalSettingsSection from '@/components/settings/GlobalSettingsSection.vue'
import TemplateVarsEditor from '@/components/settings/TemplateVarsEditor.vue'
import NotificationsSection from '@/components/settings/NotificationsSection.vue'
import ExportImportCard from '@/components/settings/ExportImportCard.vue'
import SpacesSection from '@/components/settings/SpacesSection.vue'

// widen the generated literals (string, not '' / 'dev'): the committed
// buildInfo default is the falsy literal '' and the truthy branch would
// narrow to never — the generator stamps arbitrary strings at build time
const buildSha: string = BUILD_SHA
const buildTs: string = BUILD_TS

/** the plane list (add-spaces design guard) — drives the nav groups.
 *  Space slots between user and global (resolution: global > space >
 *  project > user — space fills the gap between deployment defaults and
 *  per-project overrides). */
const PLANES = ['project', 'user', 'space', 'global'] as const
type Plane = (typeof PLANES)[number]

interface SectionDef {
  key: string
  label: string
  plane: Plane
  /** placeholder sections name their milestone; no dead links */
  soon?: string
}

const SECTIONS: SectionDef[] = [
  { key: 'general', label: 'General', plane: 'project' },
  { key: 'labels', label: 'Labels and properties', plane: 'project' },
  { key: 'filters', label: 'Filters', plane: 'project' },
  { key: 'requirements', label: 'Requirements', plane: 'project' },
  { key: 'preferences', label: 'My preferences', plane: 'user' },
  { key: 'tokens', label: 'My tokens', plane: 'user' },
  { key: 'spaces', label: 'Spaces', plane: 'space' },
  { key: 'runtime', label: 'Runtime settings', plane: 'global' },
  { key: 'integrations', label: 'Integrations', plane: 'global' },
  { key: 'members', label: 'Members', plane: 'global', soon: 'users & groups land with the admin milestone' },
  { key: 'notifications', label: 'Notifications', plane: 'global' },
  { key: 'gates', label: 'Gates', plane: 'global', soon: 'resolution-policy gates are server-side today; the editor lands with its milestone' },
  { key: 'danger', label: 'Danger zone', plane: 'global', soon: 'nothing on this server is destructively deletable yet: no API to house here' },
]

const PLANE_LABEL: Record<Plane, string> = { project: 'Project', user: 'User', space: 'Space', global: 'Global' }

const route = useRoute()
const router = useRouter()
const { mode, set } = useTheme()
const projects = useProjectsStore()

const sectionKeys = new Set(SECTIONS.map((s) => s.key))

/** old ?tab= plane links map to a representative section (compat) */
const TAB_FALLBACK: Record<string, string> = {
  project: 'general',
  user: 'preferences',
  admin: 'runtime',
}

function initialSection(): string {
  const q = route.query
  if (typeof q.section === 'string' && sectionKeys.has(q.section)) return q.section
  if (typeof q.tab === 'string' && TAB_FALLBACK[q.tab]) return TAB_FALLBACK[q.tab]
  return 'general'
}

const section = ref(initialSection())
const active = computed(() => SECTIONS.find((s) => s.key === section.value) ?? SECTIONS[0])
const activePlane = computed(() => active.value.plane)

watch(section, (s) => {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (v !== undefined && v !== '' && k !== 'section' && k !== 'tab') q[k] = String(v)
  }
  q.section = s
  router.replace({ query: q })
})

const projectParam = computed(() => (route.query.project as string) || '')
const initialProject = computed(() => projectParam.value || projects.items[0]?.id || '')

const version = ref('')

onMounted(async () => {
  projects.load()
  try {
    const st = await api<{ data?: { version?: string } }>('/api/v1/status')
    version.value = st.data?.version ?? ''
  } catch {
    /* status needs admin scope; hide silently */
  }
})

function switchProject(id: string | null) {
  if (!id) return
  router.replace({ query: { ...route.query, project: id } })
}
</script>

<template>
  <section class="settings">
    <header class="head">
      <h1 class="title">
        Settings
      </h1>
      <p class="sub">
        Planes resolve global → space → project → user; every control
        states its plane.
      </p>
    </header>

    <div class="layout">
      <!-- the LEFT settings navbar: sections grouped by plane (GitHub model) -->
      <nav
        class="settings-nav"
        aria-label="Settings sections"
      >
        <template
          v-for="plane in PLANES"
          :key="plane"
        >
          <div class="nav-group">
            {{ PLANE_LABEL[plane] }}
          </div>
          <ul>
            <li
              v-for="s in SECTIONS.filter((x) => x.plane === plane)"
              :key="s.key"
            >
              <!-- SOON items are HONESTLY INERT (ux-overhaul P2): they
                   are not sections yet — no button affordance, no click,
                   no dead-end pane; the pill + tooltip carry the plan -->
              <span
                v-if="s.soon"
                class="nav-item soon"
                :data-testid="`settings-nav-${s.key}`"
                :title="`planned: ${s.soon}`"
                aria-disabled="true"
              >
                <span class="nav-item-label">{{ s.label }}</span>
                <span class="nav-soon">soon</span>
              </span>
              <button
                v-else
                class="nav-item"
                type="button"
                :class="{ on: section === s.key }"
                :aria-current="section === s.key ? 'page' : undefined"
                :data-testid="`settings-nav-${s.key}`"
                @click="section = s.key"
              >
                <span class="nav-item-label">{{ s.label }}</span>
              </button>
            </li>
          </ul>
        </template>
      </nav>

      <!-- the section pane -->
      <div class="settings-body">
        <!-- PROJECT sections carry the project selector -->
        <div
          v-if="activePlane === 'project'"
          class="projectrow"
        >
          <label
            id="proj-lbl"
            class="proj-label"
          >Project</label>
          <NSelect
            :value="initialProject || null"
            :options="projects.items.map((p) => ({ label: p.id, value: p.id }))"
            :disabled="!projects.items.length"
            placeholder="No projects yet"
            data-testid="settings-project-select"
            style="width: 240px"
            aria-labelledby="proj-lbl"
            @update:value="switchProject"
          />
        </div>

        <!-- ── General ───────────────────────────────────────── -->
        <template v-if="active.key === 'general'">
          <ProjectDefaults
            v-if="initialProject"
            :key="`pd-${initialProject}`"
            :project="initialProject"
          />
          <ReportDefaultsForm
            v-if="initialProject"
            :key="`rd-${initialProject}`"
            :project="initialProject"
          />
          <MetricsSettingsForm
            v-if="initialProject"
            :key="`mx-${initialProject}`"
            :project="initialProject"
          />
          <ExportImportCard
            v-if="initialProject"
            :export-path="`/api/v1/projects/${encodeURIComponent(initialProject)}/settings/export`"
            :import-path="`/api/v1/projects/${encodeURIComponent(initialProject)}/settings/import`"
            :file-base="initialProject"
            plane-label="Project"
          />
          <p
            v-else
            class="noproject"
          >
            No projects yet: ingest a first testrun to create one.
          </p>
        </template>

        <!-- ── Labels and properties ─────────────────────────── -->
        <template v-else-if="active.key === 'labels'">
          <LabelKindRegistry
            v-if="initialProject"
            :key="`lk-${initialProject}`"
            :project="initialProject"
          />
        </template>

        <!-- ── Filters ───────────────────────────────────────── -->
        <template v-else-if="active.key === 'filters'">
          <FilterGroupsEditor
            v-if="initialProject"
            :key="`fg-${initialProject}`"
            :project="initialProject"
          />
        </template>

        <!-- ── Requirements ──────────────────────────────────── -->
        <template v-else-if="active.key === 'requirements'">
          <RequirementsSourcesSection
            v-if="initialProject"
            :key="`rq-${initialProject}`"
            :project="initialProject"
          />
        </template>

        <!-- ── User plane ────────────────────────────────────── -->
        <UserPlane
          v-else-if="active.key === 'preferences'"
          :theme-mode="mode"
          @set-theme="set"
        />
        <MyTokens v-else-if="active.key === 'tokens'" />

        <!-- Space plane: spaces admin (add-spaces) -->
        <SpacesSection v-else-if="active.key === 'spaces'" />

        <!-- ── Global plane ──────────────────────────────────── -->
        <template v-else-if="active.key === 'runtime'">
          <GlobalSettingsSection />
          <ExportImportCard
            export-path="/api/v1/settings/export"
            import-path="/api/v1/settings/import"
            file-base="global"
            plane-label="Global"
          />
        </template>
        <TemplateVarsEditor v-else-if="active.key === 'integrations'" />
        <NotificationsSection v-else-if="active.key === 'notifications'" />

        <!-- placeholders (designed for growth; honest, no dead links) -->
        <div
          v-else-if="active.soon"
          class="sooncard"
          :data-testid="`settings-soon-${active.key}`"
        >
          <TorIcon
            name="help"
            :size="16"
          />
          <div>
            <h2>{{ active.label }}</h2>
            <p>{{ active.soon }}.</p>
          </div>
        </div>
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
  gap: var(--tor-space-4);
  max-width: 1080px;
}
.head {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.sub {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.layout {
  display: grid;
  grid-template-columns: 220px 1fr;
  gap: var(--tor-space-6);
  align-items: start;
}

/* the left nav: plane groups + sections */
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
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--color-text-muted);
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
.nav-item.soon .nav-item-label {
  color: var(--color-text-muted);
}
.nav-soon {
  flex: none;
  padding: 0 6px;
  border: 1px dashed var(--color-border-default);
  border-radius: 999px;
  font-size: 10px;
  line-height: 14px;
  color: var(--color-text-muted);
}

.settings-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  min-width: 0;
}
.projectrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.proj-label {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.noproject {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  padding: var(--tor-space-6) 0;
}
.sooncard {
  display: flex;
  gap: 10px;
  padding: var(--tor-space-6);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
  color: var(--color-text-muted);
}
.sooncard h2 {
  margin: 0 0 4px;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.sooncard p {
  margin: 0;
  font-size: var(--tor-text-sm);
}
.about {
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
@media (max-width: 860px) {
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
}
</style>
