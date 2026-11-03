<script setup lang="ts">
/**
 * Settings — the three-plane surface (M1): Project · User · Admin.
 * The backend has one settings model with precedence user > project >
 * global > built-in; this page is that model made visible. Each tab owns
 * exactly one API plane, each with its own export/import (the API ships
 * one schema-versioned document per plane).
 *
 * ?tab= deep-links (the DefectsView ?tab pattern); ?project= scopes the
 * Project tab (arriving from a project keeps its context). The About
 * block stays under the tabs — server facts are plane-independent.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import { useProjectsStore } from '@/stores/projects'
import { useTheme } from '@/composables/useTheme'
import TorIcon from '@/components/TorIcon.vue'
import ProjectPlane from '@/components/settings/ProjectPlane.vue'
import UserPlane from '@/components/settings/UserPlane.vue'
import AdminPlane from '@/components/settings/AdminPlane.vue'

const TABS = [
  { key: 'project', label: 'Project', hint: 'Label kinds, filter groups, requirements, report and metrics defaults' },
  { key: 'user', label: 'User', hint: 'My preferences, appearance, connection, personal tokens' },
  { key: 'admin', label: 'Admin', hint: 'Runtime settings, template variables, users and groups' },
] as const

type Tab = (typeof TABS)[number]['key']

const route = useRoute()
const router = useRouter()
const { mode, set } = useTheme()
const projects = useProjectsStore()

const tab = ref<Tab>(validTab(route.query.tab) ?? 'project')
const projectParam = computed(() => (route.query.project as string) || '')

function validTab(v: unknown): Tab | null {
  return typeof v === 'string' && TABS.some((t) => t.key === v) ? (v as Tab) : null
}

watch(tab, (t) => {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (v !== undefined && v !== '' && k !== 'tab') q[k] = String(v)
  }
  if (t !== 'project') q.tab = t
  router.replace({ query: q })
})

/** the Project tab's project context: ?project= wins, else first project */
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
</script>

<template>
  <section class="settings">
    <header class="head">
      <h1 class="title">
        Settings
      </h1>
      <p class="sub">
        Three planes, one model: user overrides project, project overrides global.
      </p>
    </header>

    <div
      class="tabbar"
      role="tablist"
      aria-label="Settings planes"
    >
      <button
        v-for="t in TABS"
        :key="t.key"
        class="tab"
        type="button"
        role="tab"
        :aria-selected="tab === t.key"
        :class="{ on: tab === t.key }"
        :data-testid="`settings-tab-${t.key}`"
        :title="t.hint"
        @click="tab = t.key"
      >
        <TorIcon
          :name="t.key === 'project' ? 'projects' : t.key === 'user' ? 'user' : 'settings'"
          :size="14"
        />
        {{ t.label }}
      </button>
    </div>

    <ProjectPlane
      v-if="tab === 'project'"
      :project="initialProject"
      :projects="projects.items.map((p) => p.id)"
      @project="(id: string) => router.replace({ query: { ...route.query, project: id } })"
    />
    <UserPlane
      v-else-if="tab === 'user'"
      :theme-mode="mode"
      @set-theme="set"
    />
    <AdminPlane v-else />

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

<style scoped>
.settings {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  max-width: 920px;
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
.tabbar {
  display: flex;
  gap: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 7px 14px 9px;
  border: none;
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-base);
  cursor: pointer;
}
.tab:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
  border-radius: var(--tor-radius-control) var(--tor-radius-control) 0 0;
}
.tab.on {
  color: var(--color-nav-item-text-active);
  border-bottom-color: var(--color-nav-item-text-active);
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
</style>
